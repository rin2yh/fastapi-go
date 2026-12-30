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
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 79191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY + 106664
	hb = m.G16
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, aY+106044, c)
	a = m.M
f:
	gZ = m.G1
	Fn1193(m, gZ+79160, 365, gZ+2429)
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
	Fn1193(m, gD+79160, f, gD+2429)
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
	Fn1193(m, bX+79160, 367, bX+2429)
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
	g7 = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, bn, g6+79191)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aW + 79191
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW + 106664
	g8 = m.G16
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, aW+106044, c+32)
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
	Fn1193(m, gO+79160, aA, gO+2429)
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
func Fn2406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, kb, b, eA, cA, eB, do, eC, dp, eD, dq, eE, dr, kc, kd, ds int32
	var eF, dt, eG, du, eH, cB, ke, kf, kg, dv, kh, ki, eI, eJ, dw, dx int32
	var kj, dy, dz, aQ, aR, kk, kl, km, kn, eK, d, eL, ak, D, ko, kp int32
	var eM, kq, kr, eN, e, eO, eP, eQ, ks, kt, ku, dA, b8, dB, f, eR int32
	var kv, eS, kw, eT, kx, ky, E, eU, kz, kA, eV, eW, eX, eY, eZ, cC int32
	var kB, e0, kC, dC, cD, cE, cF, e1, cG, g, b9, af, al, kD, kE, e2 int32
	var kF, dD, e3, dE, e4, e5, dF, dG, e6, e7, kG, kH, kI, e8, e9, kJ int32
	var fa, kK, fb, kL, kM, F, kN, kO, kP, fc, fd, fe, kQ, dH, cH, ff int32
	var cI, fg, fh, I, p, cJ, fi, fj, fk, kR, dI, kS, ca, fl, fm, kT int32
	var kU, kV, fn, i, kW, fo, kX, fp, kY, kZ, A, am, cb, q, ax, k0 int32
	var fq, k1, fr, k2, k3, G, dJ, aS, fs, k4, k5, ft, fu, fv, cK, cc int32
	var k6, fw, cL, k7, dK, cM, cN, cO, fx, cP, cd, x, J, ay, k8, k9 int32
	var fy, la, dL, fz, dM, fA, dN, fB, dO, fC, fD, lb, lc, ld, fE, fF int32
	var fG, fH, le, lf, fI, az, fJ, dP, dQ, fK, fL, fM, fN, fO, fP, aT int32
	var ce, fQ, an, fR, fS, fT, fU, fV, fW, fX, fY, aU, fZ, cQ, f0, lg int32
	var lh, f1, f2, h, f3, f4, f5, f6, li, dR, lj, cf, f7, f8, lk, ll int32
	var lm, f9, y, ln, ga, lo, gb, lp, lq, j, cR, dS, cS, lr, ls, lt int32
	var lu, gc, gd, dT, ge, aA, gf, lv, dU, gg, lw, lx, H, ly, gh, lz int32
	var gi, lA, lB, k, dV, lC, lD, lE, lF, gj, gk, gl, gm, aB, gn, lG int32
	var dW, gp, lH, lI, K, lJ, gq, lK, gr, lL, lM, l, gs, lN, lO, lP int32
	var lQ, gt, gu, gv, aC, gw, lR, dX, gx, lS, lT, ao, lU, lV, dY, dZ int32
	var gy, gz, gA, gB, cg, aV, gC, gD, gE, aD, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, lW, d0, lX, d1, gQ, gR, cT, ch, ci, lY, lZ int32
	var l4, d2, gS, l5, gT, gU, v, gV, B, gW, l6, l7, gX, gY, gZ, g0 int32
	var g1, cU, d3, l8, g2, d4, d5, C, cV, aE, L, l9, ma, g3, mb, d6 int32
	var g4, d7, g5, d8, g6, d9, g7, g8, mc, md, me, g9, ha, hb, hc, cW int32
	var hd, he, ea, cj, hf, w, hg, hh, aW, ck, mf, mg, mh, hi, mi, eb int32
	var mj, cl, hj, hk, mk, ml, mm, hl, hm, ag, aX, hn, mn, mo, mp, ec int32
	var ed, ho, hp, hq, hr, hs, aY, cm, ht, mq, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, aw, mr, ee, ms, ef, hD, hE, cX, hF, ap, aq, ar, as int32
	var hG, cY, hH, at, r, s, c, t, n, mt, mu, mv, mw, mx, my, u int32
	var hI, hJ, au, eg, hK, hL, mz, mA, z, hM, hN, hO, mB, mC, hP, hQ int32
	var ah, mD, eh, mE, ei, hR, hS, cZ, hT, hU, hV, ej, hW, hX, hY, hZ int32
	var mF, mG, aZ, c0, c1, c2, c3, c4, c5, c6, h0, h1, h2, mH, mI, mJ int32
	var h3, h4, mK, mL, h5, h6, h7, mM, mN, h8, mO, mP, mQ, a0, mR, mS int32
	var a1, h9, ia, ib, ic, id, mT, mU, mV, ie, ig, ih, ii, ij, ik, il int32
	var im, in, c7, ek, el, em, en, eo, ep, eq, er, es, et, eu, io, ip int32
	var iq, ai, cn, co, cp, cq, cr, cs, ct, cu, ir, N, O, P, Q, R int32
	var S, T, U, V, W, is, ev, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int32
	var cv, iS, o, iT, iU, iV, iW, c8, X, Y, Z, aa, ab, ac, ad, ae int32
	var iX, iY, iZ, c9, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, je, jf, jg, jh, ji, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, aj, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, jj, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, jk, jl, aF, aG, da, aH int32
	var aI, aJ, db, dc, dd, de, df, dg, aK, aL, aM, aN, aO, aP, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, bP, bQ, bR, bS, bT, bU, bV, ew, ex, ey, jI, jJ int32
	var jK, jL, jM, bW, bX, bY, bZ, b0, b1, b2, jN, b3, av, b4, cw, b5 int32
	var b6, b7, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, dh, jY, jZ, di int32
	var j0, j1, dj, j2, j3, cx, dk, mW, mX, mY, dl, j4, j5, dm, j6, j7 int32
	var dn, j8, j9, ka, cy, cz int32
	var mZ, m0 int64
	_, _ = kg, mY
	ez = 0
	kb = m.G0
	b = kb - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	eA = m.G1
	mZ = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = m0
	if l3 == ez {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cA < 0 {
		goto m
	}
	if cA == 0 {
		goto ak
	}
	eB = l1 + l2<<2
	switch l2 {
	case 0:
		goto bk
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	cB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cB + 64444
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB + 29040
	ke = m.G16
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, cB+106044, b)
	a = m.M
n:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dm == 0 {
		goto x
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < j6 {
		goto x
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = j7
	if j7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
x:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dn == 0 {
		goto y
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < j8 {
		goto y
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = j9
	if j9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
y:
	ka = m.G1
	Fn2266(m, ka+64085, 335, ka+777)
	a = m.M
	cy = 0
	cz = b
o:
	m.G0 = cz + 96
	return cy
m:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dl == 0 {
		goto n
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < j4 {
		goto n
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = j5
	if j5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dk + 64444
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dk + 29040
	mW = m.G16
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.Env.PyErr_Format(m, mX, dk+106044, b+32)
	a = m.M
	goto m
bn:
	cx = aR + 2
	goto f
bo:
	cx = aR + 3
	goto f
bp:
	cx = l2 + dx
	goto f
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eL + 1
bq:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ko = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ko)+87)))
	if kp&16 == 0 {
		goto br
	}
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eM + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	eN = 0
	e = m.Env.PyObject_VectorcallMethod(m, kr, b+80, int32(-2147483646), eN)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eO {
		goto an
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eP
	if eP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	if e != 0 {
		goto bt
	}
	ew = d
	ex = eN
	ey = 340
ao:
	jI = ew
	jJ = ex
	jK = ey
	jL = 0
bu:
	jM = 0
	bW = b
	bX = jM
	bY = jI
	bZ = jJ
	b0 = jK
	b1 = jL
	b2 = jM
g:
	jN = m.G1
	Fn2266(m, jN+64085, b0, jN+777)
	a = m.M
	b3 = 0
	av = bW
	b4 = bX
	cw = bY
	b5 = bZ
	b6 = b1
	b7 = b2
ap:
	if b5 == 0 {
		goto z
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jO {
		goto z
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jP
	if jP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
z:
	if b6 == 0 {
		goto A
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jQ {
		goto A
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jR
	if jR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
A:
	if b4 == 0 {
		goto B
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jS {
		goto B
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jT
	if jT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
B:
	if b7 == 0 {
		goto C
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jU {
		goto C
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jV
	if jV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
C:
	jW = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jW {
		goto aq
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jX
	if jX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aq:
	dh = *(*int32)(unsafe.Add(a, uint32(av)+64))
	if dh == 0 {
		goto D
	}
	jY = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jY {
		goto D
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jZ
	if jZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
D:
	di = *(*int32)(unsafe.Add(a, uint32(av)+68))
	if di == 0 {
		goto E
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < j0 {
		goto E
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = j1
	if j1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
E:
	dj = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if dj == 0 {
		cy = b3
		cz = av
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < j2 {
		cy = b3
		cz = av
		goto o
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = j3
	if j3 != 0 {
		cy = b3
		cz = av
		goto o
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	cy = b3
	cz = av
	goto o
ar:
	eI = 3
	eJ = l2 & eI
	if eJ == eI {
		dz = l2
		goto bv
	}
	dw = b + 64 + l2<<2
	dx = 0
bw:
	kj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if kj == 0 {
		goto bp
	}
	dy = dx + 1
	if eJ^dy != 3 {
		dw = dw + 4
		dx = dy
		goto bw
	}
	dz = l2 + dy
bv:
	if uint32(l2) < 3 {
		goto p
	}
	aQ = b + 64 + dz<<2
	aR = dz
bx:
	kk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if kk == 0 {
		cx = aR
		goto f
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if kl != 0 {
		goto by
	}
	cx = aR + 1
	goto f
bk:
	dv = 0
	kh = m.G1
	ki = Fn2356(m, l3, eB, b+80, dv, b+64, l2, cA, kh+64444, dv)
	a = m.M
	if ki < dv {
		goto m
	}
	goto ar
ak:
	if l2 != 3 {
		goto bm
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	eF = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < eF {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = eF + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eG {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eG + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eH + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = du
	goto p
al:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	eE = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < eE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = eE + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = 0
	kc = m.G1
	kd = Fn2356(m, l3, eB, b+80, dr, b+64, l2, cA, kc+64444, dr)
	a = m.M
	if kd < dr {
		goto m
	}
	if 2 < uint32(l2) {
		goto p
	}
	goto ar
am:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < eD {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = eD + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	goto al
bl:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < eC {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = eC + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = do
	goto am
by:
	km = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if km == 0 {
		goto bn
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	if kn == 0 {
		goto bo
	}
	eK = aR + 4
	if eK != 3 {
		aQ = aQ + 16
		aR = eK
		goto bx
	}
	goto p
c:
	bW = bP
	bX = bU
	bY = bQ
	bZ = bR
	b0 = bS
	b1 = bT
	b2 = bV
	goto g
q:
	if aK == 0 {
		goto F
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jm {
		goto F
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jn
	if jn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
F:
	if aI == 0 {
		goto G
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jo {
		goto G
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jp
	if jp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	if aP == 0 {
		goto H
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jq {
		goto H
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jr
	if jr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	if aO == 0 {
		goto I
	}
	js = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < js {
		goto I
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jt
	if jt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if aN == 0 {
		goto J
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ju {
		goto J
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jv
	if jv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jw {
		goto K
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jx
	if jx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aJ == 0 {
		goto L
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jy {
		goto L
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jz
	if jz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	if aF == 0 {
		goto M
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jA {
		goto M
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jB
	if jB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
M:
	if aH == 0 {
		goto N
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jC {
		goto N
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jD
	if jD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	if aL == 0 {
		goto O
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jE {
		goto O
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jF
	if jF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
O:
	if aG == 0 {
		goto P
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jG {
		goto P
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jH
	if jH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	bP = da
	bQ = db
	bR = dc
	bS = dd
	bT = de
	bU = df
	bV = dg
	goto c
r:
	jk = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jk {
		aF = bw
		aG = bx
		da = by
		aH = bz
		aI = bA
		aJ = bB
		db = bC
		dc = bD
		dd = bE
		de = bF
		df = bG
		dg = bH
		aK = bJ
		aL = bK
		aM = bL
		aN = bM
		aO = bN
		aP = bO
		goto q
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jl
	if jl != 0 {
		aF = bw
		aG = bx
		da = by
		aH = bz
		aI = bA
		aJ = bB
		db = bC
		dc = bD
		dd = bE
		de = bF
		df = bG
		dg = bH
		aK = bJ
		aL = bK
		aM = bL
		aN = bM
		aO = bN
		aP = bO
		goto q
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	aF = bw
	aG = bx
	da = by
	aH = bz
	aI = bA
	aJ = bB
	db = bC
	dc = bD
	dd = bE
	de = bF
	df = bG
	dg = bH
	aK = bJ
	aL = bK
	aM = bL
	aN = bM
	aO = bN
	aP = bO
	goto q
d:
	jj = 0
	bw = bl
	bx = bm
	by = b
	bz = bn
	bA = bo
	bB = bp
	bC = d
	bD = e
	bE = bq
	bF = f
	bG = p
	bH = jj
	bI = g
	bJ = jj
	bK = br
	bL = bs
	bM = bt
	bN = bu
	bO = bv
	goto r
as:
	aj = 0
	bl = aj
	bm = aj
	bn = aj
	bo = aj
	bp = aj
	bq = 343
	br = aj
	bs = aj
	bt = aj
	bu = aj
	bv = aj
	goto d
h:
	if be == 0 {
		aF = a2
		aG = a3
		da = a4
		aH = a5
		aI = a6
		aJ = a7
		db = a8
		dc = a9
		dd = ba
		de = bb
		df = bc
		dg = bd
		aK = bf
		aL = bg
		aM = bh
		aN = bi
		aO = bj
		aP = bk
		goto q
	}
	bw = a2
	bx = a3
	by = a4
	bz = a5
	bA = a6
	bB = a7
	bC = a8
	bD = a9
	bE = ba
	bF = bb
	bG = bc
	bH = bd
	bI = be
	bJ = bf
	bK = bg
	bL = bh
	bM = bi
	bN = bj
	bO = bk
	goto r
at:
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
	a2 = i1
	a3 = i2
	a4 = b
	a5 = i3
	a6 = i4
	a7 = i5
	a8 = i7
	a9 = i8
	ba = i9
	bb = ja
	bc = jb
	bd = jc
	be = jd
	bf = i6
	bg = je
	bh = jf
	bi = jg
	bj = jh
	bk = ji
	goto h
a:
	iX = *(*int32)(unsafe.Add(a, uint32(X)))
	if iX <= 1073741823 {
		goto bF
	}
	iY = 0
	a2 = Y
	a3 = Z
	a4 = b
	a5 = aa
	a6 = i
	a7 = ab
	a8 = d
	a9 = e
	ba = ac
	bb = f
	bc = p
	bd = iY
	be = g
	bf = iY
	bg = ad
	bh = x
	bi = ae
	bj = q
	bk = A
	goto h
au:
	c8 = 0
	X = h
	Y = c8
	Z = iU
	aa = c8
	ab = c8
	ac = iV
	ad = c8
	ae = iW
	goto a
av:
	iT = 0
	iU = iT
	iV = 344
	iW = iT
	goto au
bG:
	iS = is + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iS
	o = 0
	if iS != 0 {
		a2 = o
		a3 = o
		a4 = b
		a5 = o
		a6 = O
		a7 = o
		a8 = Q
		a9 = R
		ba = S
		bb = T
		bc = U
		bd = V
		be = W
		bf = P
		bg = o
		bh = o
		bi = o
		bj = o
		bk = o
		goto h
	}
	i0 = N
	i1 = o
	i2 = o
	i3 = o
	i4 = O
	i5 = o
	i6 = P
	i7 = Q
	i8 = R
	i9 = S
	ja = T
	jb = U
	jc = V
	jd = W
	je = o
	jf = o
	jg = o
	jh = o
	ji = o
	goto at
aw:
	cv = 0
	a2 = cv
	a3 = cv
	a4 = b
	a5 = cv
	a6 = iF
	a7 = cv
	a8 = iG
	a9 = iH
	ba = iI
	bb = iJ
	bc = iK
	bd = iL
	be = iM
	bf = iN
	bg = cv
	bh = iO
	bi = iP
	bj = iQ
	bk = iR
	goto h
ax:
	iF = it
	iG = iu
	iH = iv
	iI = iw
	iJ = ix
	iK = iy
	iL = iz
	iM = iA
	iN = iB
	iO = 0
	iP = iC
	iQ = iD
	iR = iE
	goto aw
b:
	is = *(*int32)(unsafe.Add(a, uint32(N)))
	if is <= 1073741823 {
		goto bG
	}
	ev = 0
	it = O
	iu = Q
	iv = R
	iw = S
	ix = T
	iy = U
	iz = V
	iA = W
	iB = P
	iC = ev
	iD = ev
	iE = ev
	goto ax
i:
	ir = 0
	N = cn
	O = ir
	P = ir
	Q = co
	R = cp
	S = cq
	T = cr
	U = cs
	V = ct
	W = cu
	goto b
ay:
	ai = 0
	bw = ai
	bx = ai
	by = b
	bz = ai
	bA = ai
	bB = io
	bC = r
	bD = s
	bE = ip
	bF = c
	bG = t
	bH = n
	bI = iq
	bJ = ai
	bK = ai
	bL = ai
	bM = ai
	bN = ai
	bO = ai
	goto r
Q:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	N = ek
	O = em
	P = en
	Q = eo
	R = ep
	S = eq
	T = er
	U = es
	V = et
	W = eu
	goto b
bH:
	ik = *(*int32)(unsafe.Add(a, uint32(z)))
	if ik <= 1073741823 {
		goto bI
	}
	il = 0
	N = u
	O = il
	P = il
	Q = r
	R = s
	S = 359
	T = c
	U = t
	V = n
	W = c
	goto b
bJ:
	h0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < h0 {
		goto az
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = h1
	if h1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	h2 = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[21])))
	mJ = m.Env.PyObject_SetItem(m, ak, mI, aZ)
	a = m.M
	if h2 <= mJ {
		goto bK
	}
	io = h2
	ip = 359
	iq = aZ
	goto ay
s:
	cn = c0
	co = c1
	cp = c2
	cq = c3
	cr = c4
	cs = c5
	ct = c6
	cu = 0
	goto i
aA:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[22])))
	mv = m.Env.PyObject_SetItem(m, ak, mu, c)
	a = m.M
	if 0 <= mv {
		goto bL
	}
	bP = b
	bQ = r
	bR = s
	bS = 357
	bT = c
	bU = t
	bV = n
	goto c
br:
	ci = 0
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[23])))
	l4 = m.Env.PyObject_HasAttrWithError(m, d, lZ)
	a = m.M
	switch l4 + 1 {
	case 0:
		bW = b
		bX = ci
		bY = d
		bZ = ci
		b0 = 351
		b1 = ci
		b2 = ci
		goto g
	case 1:
		goto bM
	default:
		v = d
	}
bN:
	gV = 0
	B = m.Env.PyList_New(m, gV)
	a = m.M
	if B != 0 {
		goto bO
	}
	ew = v
	ex = gV
	ey = 353
	goto ao
bt:
	eQ = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[24])))
	ku = m.Env.PyObject_SetItem(m, ak, kt, e)
	a = m.M
	if !(eQ <= ku) {
		dA = 0
		c0 = e
		c1 = d
		c2 = eQ
		c3 = 340
		c4 = dA
		c5 = dA
		c6 = dA
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
	if b8 == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	dB = 0
	f = m.Env.PyList_New(m, dB)
	a = m.M
	if f == 0 {
		eR = 0
		bW = b
		bX = dB
		bY = d
		bZ = e
		b0 = 341
		b1 = eR
		b2 = eR
		goto g
	}
	kv = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[25])))
	kw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if eT == 0 {
		goto bP
	}
	kx = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, e, eS)
	a = m.M
	E = kx
bQ:
	if E != 0 {
		goto bR
	}
	bW = b
	bX = dB
	bY = d
	bZ = e
	b0 = 342
	b1 = f
	b2 = 0
	goto g
bP:
	ky = m.Env.PyObject_GetAttr(m, e, eS)
	a = m.M
	E = ky
	goto bQ
bR:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kz = m.G11
	if eU == kz {
		goto bS
	}
	kA = m.G13
	if eU != kA {
		goto bT
	}
bS:
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	if eV <= 1073741823 {
		goto bU
	}
	cG = 0
	g = E
	b9 = 0
S:
	af = 0
	al = cG
T:
	if b9 != 0 {
		goto bV
	}
	kD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kE = m.G11
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kD != kE {
		goto bW
	}
	if e2 <= al {
		goto t
	}
	kF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(kF+al<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if e3 < 1073741824 {
		e5 = e3
		dF = dD
		goto aB
	}
	dG = dD
aC:
	p = dG
	cJ = al + 1
bX:
	if af == 0 {
		goto U
	}
	fi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fi {
		goto U
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fj
	if fj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	fk = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[26])))
	dI = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[27])))
	kS = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, kR, dI, kS)
	a = m.M
	if ca == 0 {
		goto bY
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		i = ca
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
	i = ca
aD:
	kW = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[28])))
	kX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fp == 0 {
		goto bZ
	}
	kY = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, p, fo)
	a = m.M
	A = kY
b0:
	if A != 0 {
		goto b1
	}
	am = 0
	bl = am
	bm = am
	bn = am
	bo = i
	bp = am
	bq = 343
	br = am
	bs = am
	bt = am
	bu = am
	bv = am
	goto d
aE:
	if 1073741823 < dC {
		cG = cD
		g = cE
		b9 = cF
		goto S
	}
	e1 = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e1
	if e1 != 0 {
		cG = cD
		g = cE
		b9 = cF
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	cG = cD
	g = cE
	b9 = cF
	goto S
bT:
	eY = 342
	eZ = 0
	cC = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if cC != 0 {
		goto b2
	}
	c0 = E
	c1 = d
	c2 = e
	c3 = eY
	c4 = f
	c5 = eZ
	c6 = 0
	goto s
bU:
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = eW
	eX = 0
	dC = eW
	cD = eX
	cE = E
	cF = eX
	goto aE
b2:
	kB = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(kB)+112))
	if e0 == 0 {
		cn = E
		co = d
		cp = e
		cq = eY
		cr = f
		cs = eZ
		ct = 0
		cu = cC
		goto i
	}
	kC = *(*int32)(unsafe.Add(a, uint32(E)))
	dC = kC
	cD = -1
	cE = cC
	cF = e0
	goto aE
aF:
	I = 0
	bw = I
	bx = I
	by = b
	bz = I
	bA = I
	bB = I
	bC = d
	bD = e
	bE = fg
	bF = f
	bG = af
	bH = I
	bI = fh
	bJ = I
	bK = I
	bL = I
	bM = I
	bN = I
	bO = I
	goto r
t:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aG:
	kJ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[29])))
	kK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fb == 0 {
		goto b3
	}
	kL = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, e, fa)
	a = m.M
	F = kL
b4:
	if F != 0 {
		goto b5
	}
	bW = b
	bX = af
	bY = d
	bZ = e
	b0 = 348
	b1 = f
	b2 = 0
	goto g
bV:
	e6 = m.T0[b9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if e6 != 0 {
		p = e6
		cJ = al
		goto bX
	}
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto t
	}
	kG = m.G15
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = Fn2288(m, e7, kH)
	a = m.M
	if kI != 0 {
		goto b6
	}
	fg = 342
	fh = g
	goto aF
aB:
	*(*int32)(unsafe.Add(a, uint32(dF))) = e5 + 1
	dG = dF
	goto aC
bW:
	if e2 <= al {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g+16+al<<2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < e4 {
		dG = dE
		goto aC
	}
	e5 = e4
	dF = dE
	goto aB
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
b3:
	kM = m.Env.PyObject_GetAttr(m, e, fa)
	a = m.M
	F = kM
	goto b4
b5:
	kN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kO = m.G11
	if kN != kO {
		goto aH
	}
	kP = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, F)
	a = m.M
	if kP == 0 {
		goto aH
	}
	fc = *(*int32)(unsafe.Add(a, uint32(F)))
	if fc <= 1073741823 {
		goto b7
	}
	cI = F
V:
	r = d
	s = e
	c = f
	t = af
	n = cI
	goto aA
aI:
	if 1073741823 < dH {
		cI = cH
		goto V
	}
	ff = dH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ff
	if ff != 0 {
		cI = cH
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	cI = cH
	goto V
aH:
	fe = m.Env.PySequence_List(m, F)
	a = m.M
	if fe != 0 {
		goto b8
	}
	fg = 348
	fh = F
	goto aF
b7:
	fd = fc + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = fd
	dH = fd
	cH = F
	goto aI
b8:
	kQ = *(*int32)(unsafe.Add(a, uint32(F)))
	dH = kQ
	cH = fe
	goto aI
bY:
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto b9
	}
	kT = m.G20
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, fm, kU)
	a = m.M
	if kV == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	fn = Fn2273(m, dI)
	a = m.M
	if fn == 0 {
		goto as
	}
	i = fn
	goto aD
bZ:
	kZ = m.Env.PyObject_GetAttr(m, p, fo)
	a = m.M
	A = kZ
	goto b0
b1:
	cb = 0
	q = m.Env.PyList_New(m, cb)
	a = m.M
	if q == 0 {
		ax = 0
		bl = ax
		bm = ax
		bn = ax
		bo = i
		bp = cb
		bq = 344
		br = ax
		bs = ax
		bt = ax
		bu = ax
		bv = A
		goto d
	}
	k0 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[30])))
	k1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if fr == 0 {
		goto ca
	}
	k2 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, p, fq)
	a = m.M
	G = k2
cb:
	dJ = 347
	if G != 0 {
		goto cc
	}
	aS = 0
	bl = aS
	bm = aS
	bn = aS
	bo = i
	bp = cb
	bq = dJ
	br = aS
	bs = aS
	bt = aS
	bu = q
	bv = A
	goto d
ca:
	k3 = m.Env.PyObject_GetAttr(m, p, fq)
	a = m.M
	G = k3
	goto cb
cc:
	fs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k4 = m.G11
	if fs == k4 {
		goto cd
	}
	k5 = m.G13
	if fs != k5 {
		goto ce
	}
cd:
	ft = *(*int32)(unsafe.Add(a, uint32(G)))
	if ft <= 1073741823 {
		goto cf
	}
	cP = 0
	cd = 0
	x = G
W:
	J = 0
	ay = cP
cg:
	if cd != 0 {
		goto ch
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k9 = m.G11
	fy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if k8 != k9 {
		goto ci
	}
	if fy <= ay {
		goto u
	}
	la = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(la+ay<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(dL)))
	if fz < 1073741824 {
		dN = dL
		fB = fz
		goto aJ
	}
	dO = dL
aK:
	h = dO
	f3 = ay + 1
cj:
	if J == 0 {
		goto X
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f4 {
		goto X
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f5
	if f5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	f6 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[26])))
	dR = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[31])))
	lj = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, li, dR, lj)
	a = m.M
	if cf == 0 {
		goto ck
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < f7 {
		y = cf
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = f7 + 1
	y = cf
aL:
	ln = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[28])))
	lo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if gb == 0 {
		goto cl
	}
	lp = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, h, ga)
	a = m.M
	j = lp
cm:
	cR = 344
	dS = 0
	if j != 0 {
		goto cn
	}
	cS = 0
	X = h
	Y = cS
	Z = cS
	aa = cS
	ab = y
	ac = cR
	ad = cS
	ae = dS
	goto a
aM:
	if 1073741823 < dK {
		cP = cM
		cd = cN
		x = cO
		goto W
	}
	fx = dK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fx
	if fx != 0 {
		cP = cM
		cd = cN
		x = cO
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	cP = cM
	cd = cN
	x = cO
	goto W
ce:
	cK = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if cK != 0 {
		goto co
	}
	cc = 0
	bl = cc
	bm = cc
	bn = cc
	bo = i
	bp = cb
	bq = dJ
	br = cc
	bs = cc
	bt = G
	bu = q
	bv = A
	goto d
cf:
	fu = ft + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = fu
	fv = 0
	dK = fu
	cM = fv
	cN = fv
	cO = G
	goto aM
co:
	k6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if fw == 0 {
		cL = 0
		bl = cL
		bm = cL
		bn = cL
		bo = i
		bp = cb
		bq = dJ
		br = cL
		bs = cK
		bt = G
		bu = q
		bv = A
		goto d
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(G)))
	dK = k7
	cM = -1
	cN = fw
	cO = cK
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	fQ = 0
	an = Fn2257(m, ce, fP, fO, fQ)
	a = m.M
	if aT == fQ {
		goto Y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fR {
		goto Y
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fS
	if fS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Y:
	fT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fT {
		goto aO
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	fV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fV {
		goto aP
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fW
	if fW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aP:
	fX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fX {
		goto aQ
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fY
	if fY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aQ:
	if an != 0 {
		goto cp
	}
	aU = 0
	it = aU
	iu = d
	iv = e
	iw = 343
	ix = f
	iy = p
	iz = aU
	iA = g
	iB = aU
	iC = aU
	iD = aU
	iE = aU
	goto ax
cq:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < fK {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = fK + 1
cr:
	fL = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < fL {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = fL + 1
cs:
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		goto aR
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aR:
	fO = 3
	fP = b + 80
	aT = dQ
	ce = dP
	goto aN
ct:
	fI = 347
	az = 0
	if J != 0 {
		X = J
		Y = az
		Z = az
		aa = az
		ab = az
		ac = fI
		ad = az
		ae = az
		goto a
	}
	fJ = 0
	iF = i
	iG = d
	iH = e
	iI = fI
	iJ = f
	iK = p
	iL = fJ
	iM = g
	iN = fJ
	iO = x
	iP = az
	iQ = q
	iR = A
	goto aw
u:
	fE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fE {
		goto aS
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fF
	if fF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	if J == 0 {
		goto Z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fG {
		goto Z
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fH
	if fH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	le = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lf = m.G32
	if le == lf {
		goto cq
	}
	fO = -2147483646
	fP = b + 84
	aT = 0
	ce = i
	goto aN
ch:
	fC = m.T0[cd].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if fC != 0 {
		h = fC
		f3 = ay
		goto cj
	}
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto u
	}
	lb = m.G15
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = Fn2288(m, fD, lc)
	a = m.M
	if ld == 0 {
		goto ct
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aJ:
	*(*int32)(unsafe.Add(a, uint32(dN))) = fB + 1
	dO = dN
	goto aK
ci:
	if fy <= ay {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(x+16+ay<<2)))
	fA = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < fA {
		dO = dM
		goto aK
	}
	dN = dM
	fB = fA
	goto aJ
cp:
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fZ <= cQ {
		goto aT
	}
	if cQ <= fZ>>1 {
		goto aT
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f0 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cQ + 1
	lg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(lg+cQ<<2))) = an
cv:
	f1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f1 {
		af = p
		al = cJ
		goto T
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f2
	if f2 != 0 {
		af = p
		al = cJ
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	af = p
	al = cJ
	goto T
aT:
	lh = m.Env.PyList_Append(m, f, an)
	a = m.M
	if lh != -1 {
		goto cv
	}
	cn = an
	co = d
	cp = e
	cq = 343
	cr = f
	cs = p
	ct = 0
	cu = g
	goto i
ck:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto cw
	}
	lk = m.G20
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, f8, ll)
	a = m.M
	if lm == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	f9 = Fn2273(m, dR)
	a = m.M
	if f9 == 0 {
		goto av
	}
	y = f9
	goto aL
cl:
	lq = m.Env.PyObject_GetAttr(m, h, ga)
	a = m.M
	j = lq
	goto cm
cn:
	lr = m.G26
	if j == lr {
		goto aU
	}
	ls = m.G14
	if j == ls {
		goto aU
	}
	lt = m.G5
	if j != lt {
		goto cx
	}
aU:
	lu = m.G26
	ge = base.B2i32(j == lu)
cy:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if ge != 0 {
		goto cz
	}
	if 1073741823 < aA {
		goto aV
	}
	gf = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aV:
	lv = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[32])))
	gg = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gg {
		H = dU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gg + 1
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[32])))
	H = lx
j:
	ly = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[33])))
	lz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gi == 0 {
		goto cA
	}
	lA = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, h, gh)
	a = m.M
	k = lA
cB:
	if k != 0 {
		goto cC
	}
	dV = 0
	X = h
	Y = H
	Z = dV
	aa = dV
	ab = y
	ac = 345
	ad = dV
	ae = dS
	goto a
cx:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gc <= gd {
		ge = gd
		goto cy
	}
	dT = 0
	X = h
	Y = dT
	Z = gc
	aa = j
	ab = y
	ac = cR
	ad = dT
	ae = dT
	goto a
cz:
	if 1073741823 < aA {
		H = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 1
	if aA == 1073741823 {
		H = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		H = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	H = j
	goto j
cA:
	lB = m.Env.PyObject_GetAttr(m, h, gh)
	a = m.M
	k = lB
	goto cB
cC:
	lC = m.G26
	if k == lC {
		goto aW
	}
	lD = m.G14
	if k == lD {
		goto aW
	}
	lE = m.G5
	if k != lE {
		goto cD
	}
aW:
	lF = m.G26
	gm = base.B2i32(k == lF)
cE:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if gm != 0 {
		goto cF
	}
	if 1073741823 < aB {
		goto aX
	}
	gn = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gn
	if gn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	lG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[32])))
	gp = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < gp {
		K = dW
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = gp + 1
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[32])))
	K = lI
k:
	lJ = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[34])))
	lK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if gr == 0 {
		goto cG
	}
	lL = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, h, gq)
	a = m.M
	l = lL
cH:
	if l != 0 {
		goto cI
	}
	gs = 0
	X = h
	Y = H
	Z = gs
	aa = K
	ab = y
	ac = 346
	ad = gs
	ae = dS
	goto a
cD:
	gj = 0
	gk = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gj <= gk {
		gm = gk
		goto cE
	}
	gl = 0
	X = h
	Y = H
	Z = gj
	aa = gl
	ab = y
	ac = 345
	ad = k
	ae = gl
	goto a
cF:
	if 1073741823 < aB {
		K = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
	if aB == 1073741823 {
		K = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		K = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	K = k
	goto k
cG:
	lM = m.Env.PyObject_GetAttr(m, h, gq)
	a = m.M
	l = lM
	goto cH
cI:
	lN = m.G26
	if l == lN {
		goto aY
	}
	lO = m.G14
	if l == lO {
		goto aY
	}
	lP = m.G5
	if l != lP {
		goto cJ
	}
aY:
	lQ = m.G26
	gv = base.B2i32(l == lQ)
cK:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if gv != 0 {
		goto cL
	}
	if 1073741823 < aC {
		goto aZ
	}
	gw = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	lR = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[32])))
	gx = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gx {
		ao = dX
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = gx + 1
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[32])))
	ao = lT
l:
	lU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lV = m.G32
	if lU == lV {
		goto cM
	}
	cg = y
	aV = 0
	gC = b + 80 | 4
	gD = -2147483645
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	gE = 0
	aD = Fn2257(m, cg, gC, gD, gE)
	a = m.M
	if aV == gE {
		goto aa
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gF {
		goto aa
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gG
	if gG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aa:
	gH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gH {
		goto a0
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gI
	if gI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	gJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gJ {
		goto a1
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gK
	if gK != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a1:
	gL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gL {
		goto a2
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gM
	if gM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a2:
	gN = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gN {
		goto a3
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gO
	if gO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
a3:
	gP = 0
	if aD != 0 {
		goto cO
	}
	iU = gP
	iV = cR
	iW = 0
	goto au
cJ:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if gt <= gu {
		gv = gu
		goto cK
	}
	X = h
	Y = H
	Z = l
	aa = K
	ab = y
	ac = 346
	ad = 0
	ae = gt
	goto a
cL:
	if 1073741823 < aC {
		ao = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
	if aC == 1073741823 {
		ao = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		ao = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ao = l
	goto l
cM:
	dY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gy {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gy + 1
cP:
	gz = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gz {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = gz + 1
cQ:
	gA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gA {
		goto a4
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gB
	if gB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a4:
	cg = dY
	aV = dZ
	gC = b + 80
	gD = 4
	goto cN
cO:
	lW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lW <= d0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d0 + 1
	lX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(lX+d0<<2))) = aD
	cT = 0
ab:
	ch = 0
	if cT == ch {
		J = h
		ay = f3
		goto cg
	}
	X = h
	Y = ch
	Z = gP
	aa = ch
	ab = ch
	ac = cR
	ad = ch
	ae = aD
	goto a
cR:
	d1 = m.Env.PyList_Append(m, q, aD)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gQ {
		cT = d1
		goto ab
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gR
	if gR != 0 {
		cT = d1
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	cT = d1
	goto ab
bM:
	d2 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d2 == 0 {
		ew = d
		ex = ci
		ey = 352
		goto ao
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gS {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gS + 1
cS:
	l5 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto a5
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gU
	if gU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	v = d2
	goto bN
bO:
	gW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l6 = m.G11
	if gW == l6 {
		goto cT
	}
	l7 = m.G13
	if gW != l7 {
		goto cU
	}
cT:
	gX = 0
	gY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gY {
		d5 = gX
		C = v
		cV = gX
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gY + 1
	gZ = 0
	d5 = gZ
	C = v
	cV = gZ
a6:
	aE = d5
	L = 0
cV:
	if cV != 0 {
		goto cW
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ma = m.G11
	g3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if l9 != ma {
		goto cX
	}
	if g3 <= aE {
		goto v
	}
	mb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(mb+aE<<2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if g4 < 1073741824 {
		d8 = d6
		g6 = g4
		goto a7
	}
	d9 = d6
a8:
	hf = aE + 1
	w = d9
cY:
	if L == 0 {
		goto ac
	}
	hg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hg {
		goto ac
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hh
	if hh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	aW = 353
	ck = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[25])))
	mh = m.Env.PyObject_HasAttrWithError(m, w, mg)
	a = m.M
	switch mh + 1 {
	case 0:
		ap = w
		aq = ck
		ar = ck
		as = aW
		goto e
	case 1:
		goto cZ
	default:
	}
	hm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hm {
		aw = w
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hm + 1
	aw = w
a9:
	mr = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if mr <= ee {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ee + 1
	ms = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(ms+ee<<2))) = aw
	cX = 0
ad:
	hF = 0
	if cX == hF {
		aE = hf
		L = w
		goto cV
	}
	ap = w
	aq = aw
	ar = hF
	as = aW
e:
	hG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if hG <= 1073741823 {
		goto c1
	}
	cY = 0
	N = B
	O = aq
	P = ar
	Q = v
	R = cY
	S = as
	T = cY
	U = cY
	V = cY
	W = C
	goto b
cU:
	g0 = 355
	g1 = 0
	cU = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if cU == 0 {
		d3 = 0
		c0 = B
		c1 = v
		c2 = g1
		c3 = g0
		c4 = d3
		c5 = d3
		c6 = d3
		goto s
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(l8)+112))
	if g2 != 0 {
		d5 = -1
		C = cU
		cV = g2
		goto a6
	}
	d4 = 0
	cn = B
	co = v
	cp = g1
	cq = g0
	cr = d4
	cs = d4
	ct = d4
	cu = cU
	goto i
c2:
	he = 355
	ea = 0
	if L != 0 {
		ap = L
		aq = ea
		ar = ea
		as = he
		goto e
	}
	cj = 0
	N = B
	O = cj
	P = ea
	Q = v
	R = cj
	S = he
	T = cj
	U = cj
	V = cj
	W = C
	goto b
v:
	g9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g9 {
		goto ba
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ha
	if ha != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ba:
	if L == 0 {
		goto ae
	}
	hb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hb {
		goto ae
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hc
	if hc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	cW = 0
	hd = m.Env.PyList_New(m, cW)
	a = m.M
	if hd == cW {
		goto c3
	}
	r = v
	s = cW
	c = B
	t = 0
	n = hd
	goto aA
cW:
	g7 = m.T0[cV].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if g7 != 0 {
		hf = aE
		w = g7
		goto cY
	}
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto v
	}
	mc = m.G15
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = Fn2288(m, g8, md)
	a = m.M
	if me == 0 {
		goto c2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
a7:
	*(*int32)(unsafe.Add(a, uint32(d8))) = g6 + 1
	d9 = d8
	goto a8
cX:
	if g3 <= aE {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(C+16+aE<<2)))
	g5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g5 {
		d9 = d7
		goto a8
	}
	d8 = d7
	g6 = g5
	goto a7
c3:
	jI = v
	jJ = cW
	jK = 356
	jL = B
	goto bu
af:
	aX = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aX == 0 {
		ap = w
		aq = ck
		ar = ag
		as = aW
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hn {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hn + 1
c4:
	mn = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(mn))) = w
	mo = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mp = m.G32
	if mo == mp {
		goto c5
	}
	hs = -2147483646
	aY = 0
	cm = ag
	ht = b + 84
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	hu = 0
	hv = Fn2257(m, cm, ht, hs, hu)
	a = m.M
	if aY == hu {
		goto ag
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hw {
		goto ag
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hx
	if hx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ag:
	hy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hy {
		goto bb
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hz
	if hz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bb:
	hA = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hA {
		goto bc
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hB
	if hB != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bc:
	if hv != 0 {
		aw = hv
		goto a9
	}
	hC = 0
	ap = w
	aq = hC
	ar = hC
	as = aW
	goto e
cZ:
	hi = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[26])))
	eb = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[27])))
	mj = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, mi, eb, mj)
	a = m.M
	if cl == 0 {
		goto c7
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hj {
		ag = cl
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = hj + 1
	ag = cl
	goto af
c7:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto bd
	}
	mk = m.G20
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, hk, ml)
	a = m.M
	if mm != 0 {
		goto c8
	}
	ap = w
	aq = ck
	ar = 0
	as = aW
	goto e
bd:
	hl = Fn2273(m, eb)
	a = m.M
	if hl != 0 {
		ag = hl
		goto af
	}
	ap = w
	aq = ck
	ar = 0
	as = aW
	goto e
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
c5:
	ec = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ho {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = ho + 1
c9:
	hp = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hp {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hp + 1
da:
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hq {
		goto be
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hr
	if hr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
be:
	hs = 3
	aY = ed
	cm = ec
	ht = b + 80
	goto c6
c0:
	ef = m.Env.PyList_Append(m, B, aw)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		cX = ef
		goto ad
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		cX = ef
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	cX = ef
	goto ad
c1:
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hH
	at = 0
	if hH == at {
		ek = B
		el = ap
		em = aq
		en = ar
		eo = v
		ep = at
		eq = as
		er = at
		es = at
		et = at
		eu = C
		goto Q
	}
	N = B
	O = aq
	P = ar
	Q = v
	R = at
	S = as
	T = at
	U = at
	V = at
	W = C
	goto b
bL:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[35])))
	my = m.Env.PyObject_SetItem(m, ak, mx, n)
	a = m.M
	if !(0 <= my) {
		bP = b
		bQ = r
		bR = s
		bS = 358
		bT = c
		bU = t
		bV = n
		goto c
	}
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u == 0 {
		bP = b
		bQ = r
		bR = s
		bS = 359
		bT = c
		bU = t
		bV = n
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hI + 1
db:
	hJ = 0
	au = hJ
	eg = hJ
	hK = -1
dc:
	hL = hK + 1
	mz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mz <= hL {
		goto dd
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(mA+eg)))
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hM + 1
de:
	if au == 0 {
		goto ah
	}
	hN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hN {
		goto ah
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hO
	if hO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ah:
	mB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mC = m.G33
	if mB != mC {
		goto df
	}
	hP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hP {
		ah = z
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hP + 1
	ah = z
bf:
	mD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if mD <= eh {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eh + 1
	mE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(mE+eh<<2))) = ah
	cZ = 0
ai:
	if cZ == 0 {
		au = z
		eg = eg + 4
		hK = hL
		goto dc
	}
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	if hT <= 1073741823 {
		goto dh
	}
	N = u
	O = ah
	P = 0
	Q = r
	R = s
	S = 359
	T = c
	U = t
	V = n
	W = c
	goto b
dd:
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hW {
		goto bg
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hX
	if hX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bg:
	if au == 0 {
		goto aj
	}
	hY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hY {
		goto aj
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hZ
	if hZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aj:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[36])))
	aZ = m.Env.PyUnicode_Join(m, mG, u)
	a = m.M
	if aZ != 0 {
		goto bJ
	}
	c0 = u
	c1 = r
	c2 = s
	c3 = 359
	c4 = c
	c5 = t
	c6 = n
	goto s
df:
	hQ = m.Env.PyObject_Str(m, z)
	a = m.M
	if hQ == 0 {
		goto bH
	}
	ah = hQ
	goto bf
dg:
	ei = m.Env.PyList_Append(m, u, ah)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hR {
		cZ = ei
		goto ai
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hS
	if hS != 0 {
		cZ = ei
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	cZ = ei
	goto ai
dh:
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hU
	hV = 359
	ej = 0
	if hU == ej {
		ek = u
		el = z
		em = ah
		en = ej
		eo = r
		ep = s
		eq = hV
		er = c
		es = t
		et = n
		eu = c
		goto Q
	}
	N = u
	O = ah
	P = ej
	Q = r
	R = s
	S = hV
	T = c
	U = t
	V = n
	W = c
	goto b
bK:
	h3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h3 {
		goto bh
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h4
	if h4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bh:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[24])))
	h5 = m.Env.PySequence_Contains(m, ak, mL)
	a = m.M
	if !(0 <= h5) {
		bP = b
		bQ = r
		bR = s
		bS = 360
		bT = c
		bU = t
		bV = n
		goto c
	}
	if h5 != 0 {
		goto w
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h6 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = h6 + 1
di:
	h7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mM = m.G9
	mN = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[21])))
	if h7 == mM {
		goto dj
	}
	mO = m.G10
	if h7 != mO {
		goto dk
	}
dj:
	mP = Fn2392(m, ak, h8)
	a = m.M
	a0 = mP
dl:
	if a0 != 0 {
		goto dm
	}
	cn = D
	co = r
	cp = s
	cq = 361
	cr = c
	cs = t
	ct = n
	cu = 0
	goto i
w:
	ih = m.G5
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	if ii <= 1073741823 {
		goto dn
	}
	b3 = ih
	av = b
	b4 = t
	cw = r
	b5 = s
	b6 = c
	b7 = n
	goto ap
dk:
	mQ = m.Env.PyObject_GetItem(m, ak, h8)
	a = m.M
	a0 = mQ
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	a1 = m.Env.PyObject_VectorcallMethod(m, mS, b+80, int32(-2147483646), int32(0))
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h9 {
		goto bi
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ia
	if ia != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bi:
	ib = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ib {
		goto bj
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ic
	if ic != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bj:
	if a1 == 0 {
		bP = b
		bQ = r
		bR = s
		bS = 361
		bT = c
		bU = t
		bV = n
		goto c
	}
	id = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[24])))
	mV = m.Env.PyObject_SetItem(m, ak, mU, a1)
	a = m.M
	if !(id <= mV) {
		io = id
		ip = 361
		iq = a1
		goto ay
	}
	ie = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ie {
		goto w
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ig
	if ig != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto w
dn:
	ij = m.G5
	*(*int32)(unsafe.Add(a, uint32(ij))) = ii + 1
	b3 = ij
	av = b
	b4 = t
	cw = r
	b5 = s
	b6 = c
	b7 = n
	goto ap
bI:
	im = ik + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = im
	in = 359
	c7 = 0
	if im != 0 {
		N = u
		O = c7
		P = c7
		Q = r
		R = s
		S = in
		T = c
		U = t
		V = n
		W = c
		goto b
	}
	ek = u
	el = z
	em = c7
	en = c7
	eo = r
	ep = s
	eq = in
	er = c
	es = t
	et = n
	eu = c
	goto Q
bF:
	iZ = iX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iZ
	c9 = 0
	if iZ != 0 {
		a2 = Y
		a3 = Z
		a4 = b
		a5 = aa
		a6 = i
		a7 = ab
		a8 = d
		a9 = e
		ba = ac
		bb = f
		bc = p
		bd = c9
		be = g
		bf = c9
		bg = ad
		bh = x
		bi = ae
		bj = q
		bk = A
		goto h
	}
	i0 = X
	i1 = Y
	i2 = Z
	i3 = aa
	i4 = i
	i5 = ab
	i6 = c9
	i7 = d
	i8 = e
	i9 = ac
	ja = f
	jb = p
	jc = c9
	jd = g
	je = ad
	jf = x
	jg = ae
	jh = q
	ji = A
	goto at
}
func Fn2734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, cd, b, at, X, Y, au, Z, av, aa, aw, ab, ce, cf, ax, cg int32
	var ay, ch, az, ac, aA, ci, aB, cj, aC, ad, ck, H, cl, cm, cn, I int32
	var aD, aE, J, aF, aG, K, aH, ae, af, ag, aI, co, aJ, cp, aK, ah int32
	var cq, aL, cr, aM, d, L, N, aN, aO, cs, ct, i, cu, cv, c, r int32
	var aP, aQ, cw, cx, aR, cy, aS, cz, o, cA, aT, aU, aV, cB, cC, cD int32
	var O, aW, aX, P, aY, aZ, a0, cE, ai, cF, a1, cG, cH, a2, a3, aj int32
	var Q, a4, k, a5, cI, ak, cJ, s, a6, a7, cK, cL, cM, a8, g, cN int32
	var cO, al, am, a9, ba, bb, bc, p, t, bd, be, bf, f, bg, bh, bi int32
	var bj, bk, cP, cQ, u, v, bl, bm, an, ao, bn, bo, R, j, h, S int32
	var cR, cS, l, bp, e, bq, br, bs, bt, bu, bv, bw, bx, by, bz, cT int32
	var n, bA, cU, cV, T, bB, bC, bD, bE, bF, w, x, y, z, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, cW, cX, bO, bP, bQ, bR, bS, bT, bU, A int32
	var B, bV, ap, aq, ar, as, bW, bX, C, D, bY, bZ, b0, b1, b2, b3 int32
	var b4, q, E, b5, b6, U, b7, b8, V, b9, ca, W, cb, cc, F int32
	var cY, cZ int64
	_, _, _ = cn, cA, cD
	G = 0
	cd = m.G0
	b = cd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	at = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	if l3 == G {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto f
	}
	if X == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 24162
	cA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto S
	}
	aT = o + 7696
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 1 {
		goto U
	}
	aU = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	if l2 < 1 {
		goto W
	}
	aV = o + 29040
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	cB = m.G16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, o+106044, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	a0 = m.G1
	Fn2591(m, a0+24140, 202, a0+2886)
	a = m.M
	F = 0
c:
	m.G0 = b + 96
	return F
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		F = q
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		F = q
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		F = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = q
	goto c
z:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if D == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	q = bX
	E = bY
	goto i
n:
	bW = m.G1
	Fn2591(m, bW+24140, ap, bW+2886)
	a = m.M
	bX = 0
	C = aq
	D = ar
	bY = as
	goto z
o:
	bV = 0
	ap = 212
	aq = bV
	ar = bV
	as = k
	goto n
a:
	ap = A
	aq = B
	ar = f
	as = k
	goto n
Y:
	A = 215
	B = e
	goto a
Z:
	bU = m.G1
	Fn2591(m, bU+24140, 210, bU+2886)
	a = m.M
	q = 0
	E = d
	goto i
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bT = m.G1
	Fn2591(m, bT+24140, 210, bT+2886)
	a = m.M
	q = 0
	E = d
	goto i
d:
	a5 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[41])))
	ak = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[42])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ak, cJ)
	a = m.M
	if s == 0 {
		goto ab
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		g = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a6 + 1
	g = s
C:
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cO = m.G32
	if cN == cO {
		goto ac
	}
	p = 0
	t = g
	bd = b + 84
	be = -2147483648
ad:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	f = Fn2583(m, t, bd, be)
	a = m.M
	if p == bf {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto p
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if f == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G32
	if cP == cQ {
		goto af
	}
	R = b + 80 | 4
	j = c
	h = 0
	S = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	cR = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	cS = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[43])))
	if l == 0 {
		bx = j
		by = h
		goto ag
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bp + 1
ah:
	e = m.Env.PyObject_Vectorcall(m, j, R, S, l)
	a = m.M
	if h == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if e != 0 {
		goto ai
	}
	bw = 0
	bx = bw
	by = bw
ag:
	w = 213
	x = 0
	y = bx
	z = by
aj:
	if y == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if z == 0 {
		A = w
		B = x
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		A = w
		B = x
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		A = w
		B = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = w
	B = x
	goto a
G:
	if 1073741823 < aj {
		k = Q
		goto d
	}
	a4 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		k = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = Q
	goto d
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 <= 1073741823 {
		goto al
	}
	k = d
	goto d
H:
	cF = m.G5
	if ai != 0 {
		goto am
	}
	a1 = 0
	ap = 211
	aq = a1
	ar = a1
	as = cF
	goto n
an:
	cE = m.Env.PyObject_GetAttr(m, N, aR)
	a = m.M
	ai = cE
	goto H
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
ao:
	aO = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[40])))
	i = Fn2580(m, ct, b+80, 1)
	a = m.M
	if i == 0 {
		goto Z
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[39])))
	c = Fn2581(m, i, cv)
	a = m.M
	if c == 0 {
		goto aa
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto I
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	cw = m.G5
	if d != cw {
		goto ak
	}
	cx = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[44])))
	cy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aS == 0 {
		goto an
	}
	cz = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, N, aR)
	a = m.M
	ai = cz
	goto H
u:
	switch l2 + -1 {
	case 0:
		ae = G
		af = 0
		goto J
	case 1:
		aG = G
		goto K
	case 2:
		goto ap
	default:
		goto R
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
v:
	ab = 0
	ce = m.G1
	cf = Fn2694(m, l3, l1+l2<<2, b+80, ab, b+64, l2, X, ce+24162, ab)
	a = m.M
	if cf < ab {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax != 0 {
		ac = ax
		goto aq
	}
	cg = m.G14
	ay = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ay {
		goto ar
	}
	ch = m.G14
	*(*int32)(unsafe.Add(a, uint32(ch))) = ay + 1
ar:
	az = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	ac = az
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		ad = aA
		goto as
	}
	ci = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aB {
		goto at
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB + 1
at:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	ad = aC
as:
	if l2 != 0 {
		d = ad
		L = ac
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ck != 0 {
		d = ad
		L = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 24162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 106664
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, H+106044, b+32)
	a = m.M
	goto f
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto v
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto w
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto x
J:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	if af != 0 {
		ah = af
		goto ay
	}
	co = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aJ {
		goto az
	}
	cp = m.G14
	*(*int32)(unsafe.Add(a, uint32(cp))) = aJ + 1
az:
	aK = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	ah = aK
ay:
	if ae != 0 {
		d = ae
		L = ah
		goto e
	}
	cq = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aL {
		goto aA
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aL + 1
aA:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	d = aM
	L = ah
	goto e
K:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	ae = aG
	af = K
	goto J
ap:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aG = J
	goto K
S:
	aT = o + 8377
	goto T
U:
	aU = 1
	goto V
W:
	aV = o + 106664
	goto X
am:
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aj = cH
	Q = ai
	goto G
al:
	a3 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	aj = a3
	Q = d
	goto G
ab:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aD
	}
	cK = m.G20
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, a7, cL)
	a = m.M
	if cM == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a8 = Fn2594(m, ak)
	a = m.M
	if a8 == 0 {
		goto o
	}
	g = a8
	goto C
ac:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	p = am
	t = al
	bd = b + 80
	be = 1
	goto ad
af:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bl + 1
aG:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bm + 1
aH:
	an = 2
	ao = b + 80
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		R = ao
		j = u
		h = v
		S = an
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		R = ao
		j = u
		h = v
		S = an
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = ao
	j = u
	h = v
	S = an
	goto q
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
M:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bM + 1
aJ:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	bO = m.Env.PyObject_VectorcallMethod(m, cX, b+80, int32(-2147483647), bN)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if bO == 0 {
		goto Y
	}
	bX = bO
	C = e
	D = f
	bY = k
	goto z
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	cT = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[46])))
	if n == 0 {
		bF = e
		goto aL
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bA + 1
aM:
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[47])))
	T = m.Env.PyObject_VectorcallMethod(m, cV, b+80, int32(-2147483646), n)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if T != 0 {
		goto aI
	}
	bF = 0
aL:
	w = 214
	x = e
	y = bF
	z = 0
	goto aj
}
func Fn5570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g4, b, an, g5, bz, g6, g7, g8, cw, g9, aN, cx, B, cy, ha, aO int32
	var cz, C, cA, hb, aP, cB, D, cC, hc, cD, hd, cE, n, cF, he, cG int32
	var hf, cH, O, cI, hg, cJ, hh, cK, P, x, E, cL, cM, hi, hj, hk int32
	var hl, hm, ao, cN, cO, bA, hn, ho, hp, hq, bB, cP, hr, bC, hs, ap int32
	var cQ, cR, ht, hu, hv, cS, bD, cT, bE, aQ, hw, hx, hy, Q, hz, cU int32
	var hA, cV, hB, hC, F, cW, cX, cY, hD, hE, bF, bG, cZ, c0, c1, c2 int32
	var c3, aq, aa, c4, c5, c, c6, c7, c8, c9, da, db, dc, bH, hF, hG int32
	var hH, hI, dd, de, df, dg, hJ, hK, dh, aR, di, dj, dk, dl, bI, hL int32
	var dm, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, aS, v, bJ, hX int32
	var dn, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, aT, do, t, bK int32
	var h9, dp, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, aU, w, bL int32
	var im, dq, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, ar, R, bM int32
	var iy, dr, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, as, S, ab int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, ds, dt, at, au, av int32
	var aw, du, dv, dw, dx, dy, ac, ad, ae, dz, dA, aV, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, iV, dM, iW, iX, iY, iZ, dN, i0, i1 int32
	var dO, i2, dP, dQ, dR, dS, T, dT, dU, i3, i4, bN, bO, dV, dW, i5 int32
	var aW, aX, ax, bP, bQ, dX, d, dY, dZ, bR, bS, e, f, i6, i7, i8 int32
	var i9, ja, bT, d0, jb, d1, bU, d2, jc, d3, d4, jd, bV, je, bW, d5 int32
	var jf, bX, jg, jh, bY, d6, d7, bZ, d8, ji, aY, d9, ea, jj, jk, jl int32
	var jm, eb, ec, ed, b0, jn, ee, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, aZ, G, ef, jz, jA, eg, jB, eh, af, ei, ej, ek, el, em int32
	var b1, en, eo, ag, jC, jD, ep, b2, eq, er, jE, jF, jG, jH, es, et int32
	var eu, ev, jI, b3, jJ, ay, ew, ex, jK, jL, jM, ey, y, ez, jN, b4 int32
	var jO, az, eA, eB, jP, jQ, jR, eC, U, ah, eD, eE, eF, q, eG, eH int32
	var eI, eJ, b5, jS, eK, eL, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, a0, j4, b6, a1, eM, z, eN, j5, j6, j7, eO, ai, eP, eQ, eR int32
	var eS, eT, eU, b7, eV, eW, j8, j9, eX, b8, eY, eZ, e0, ka, b9, kb int32
	var aA, e1, e2, kc, kd, ke, e3, H, kf, kg, ca, cb, e4, e5, e6, e7 int32
	var aB, aj, e8, e9, kh, fa, fb, fc, fd, fe, a2, a3, ff, fg, fh, fi int32
	var u, ki, kj, fj, cc, fk, cd, fl, fm, fn, ce, fo, kk, o, fp, fq int32
	var fr, p, fs, ft, fu, kl, a4, km, aC, fv, fw, kn, ko, kp, kq, kr int32
	var ks, fx, kt, ku, kv, kw, kx, V, ak, r, aD, fy, fz, cf, ky, cg int32
	var fA, fB, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, aE, kK, ch int32
	var W, fC, fD, kL, a5, kM, aF, fE, fF, kN, kO, kP, kQ, kR, kS, fG int32
	var kT, kU, kV, kW, kX, fH, X, fI, kY, a6, kZ, aG, fJ, fK, k0, k1 int32
	var k2, k3, k4, k5, fL, k6, k7, k8, k9, la, Y, ci, al, fM, fN, fO int32
	var fP, s, fQ, fR, fS, fT, cj, lb, fU, fV, lc, ld, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, a7, ln, a8, ck, fW, A, fX, lo, lp, fY, fZ int32
	var lq, lr, f0, f1, f2, f3, f4, am, f5, f6, f7, f8, f9, ga, gb, cl int32
	var gc, gd, cm, cn, aH, co, cp, cq, cr, ge, gf, I, J, K, L, N int32
	var a9, ba, bb, cs, ct, cu, cv, gg, h, i, g, j, k, l, bc, gh int32
	var gi, gj, gk, bd, Z, be, bf, bg, bh, gl, gm, gn, gp, gq, aI, aJ int32
	var aK, aL, gr, gs, bi, gt, gu, gv, gw, gx, gy, bj, gz, gA, bk, gB int32
	var gC, bl, gD, gE, bm, gF, gG, bn, gH, gI, bo, gJ, gK, bp, gL, gM int32
	var bq, gN, gO, br, gP, gQ, bs, gR, gS, bt, gT, gU, bu, gV, gW, bv int32
	var gX, gY, bw, gZ, g0, bx, g1, g2, g3, aM int32
	var by, ls, lt, lu, lv int64
	_, _, _, _, _, _, _, _, _, _ = hm, hq, hy, iY, ks, kx, kS, kX, k5, la
	g4 = m.G0
	b = g4 - 272
	m.G0 = b
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	an = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g5
	ls = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lv
	if l3 == 0 {
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz < 0 {
		goto c
	}
	if bz == 0 {
		goto U
	}
	if l2 != 0 {
		goto V
	}
	g6 = m.G1
	g7 = Fn5564(m, l3, l1+l2<<2, b+208, b+128, 0, bz, g6+52467)
	a = m.M
	if -1 < g7 {
		goto bf
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ao = g8
bg:
	if ao == 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cN {
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cO
	if cO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
c:
	br = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if br == 0 {
		goto m
	}
	gP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gP {
		goto m
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gQ
	if gQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
m:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bs == 0 {
		goto n
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gR {
		goto n
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gS
	if gS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
n:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bt == 0 {
		goto o
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gT {
		goto o
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gU
	if gU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bu == 0 {
		goto p
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gV {
		goto p
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gW
	if gW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
p:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bv == 0 {
		goto q
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gX {
		goto q
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gY
	if gY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bw == 0 {
		goto r
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gZ {
		goto r
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g0
	if g0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bx == 0 {
		goto s
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < g1 {
		goto s
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = g2
	if g2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
s:
	g3 = m.G1
	Fn5524(m, g3+52446, 40, g3+2186)
	a = m.M
	aM = 0
d:
	m.G0 = b + 272
	return aM
W:
	if aI == 0 {
		goto t
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gr {
		goto t
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gs
	if gs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
t:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bi == 0 {
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gt {
		goto u
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gu
	if gu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
u:
	if aK == 0 {
		goto v
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gv {
		goto v
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gw
	if gw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if aL == 0 {
		goto w
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gx {
		goto w
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gy
	if gy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bj == 0 {
		goto x
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gz {
		goto x
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gA
	if gA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
x:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bk == 0 {
		goto y
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gB {
		goto y
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gC
	if gC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
y:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bl == 0 {
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gD {
		goto z
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gE
	if gE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
z:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bm == 0 {
		goto A
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gF {
		goto A
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gG
	if gG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
A:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bn == 0 {
		goto B
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gH {
		goto B
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gI
	if gI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
B:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bo == 0 {
		goto C
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gJ {
		goto C
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gK
	if gK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
C:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bp == 0 {
		goto D
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gL {
		goto D
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gM
	if gM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bq == 0 {
		aM = aJ
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gN {
		aM = aJ
		goto d
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gO
	if gO != 0 {
		aM = aJ
		goto d
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aM = aJ
	goto d
e:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bh == 0 {
		goto E
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gl {
		goto E
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gm
	if gm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
E:
	if Z == 0 {
		goto F
	}
	gn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gn {
		goto F
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gp
	if gp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	gq = m.G1
	Fn5524(m, gq+52446, bg, gq+2186)
	a = m.M
	aI = bd
	aJ = 0
	aK = be
	aL = bf
	goto W
X:
	hz = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[53])))
	hA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if cV == 0 {
		goto bh
	}
	hB = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, Q, cU)
	a = m.M
	F = hB
bi:
	if F != 0 {
		goto bj
	}
	cW = 0
	db = cW
	dc = cW
bk:
	bH = 0
	h = bH
	i = db
	g = dc
	j = bH
	k = bH
	l = 148
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bc == 0 {
		goto G
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gh {
		goto G
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gi
	if gi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
G:
	if g == 0 {
		goto H
	}
	gj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gj {
		goto H
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gk
	if gk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bd = h
	Z = i
	be = k
	bf = j
	bg = l
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ + 52467
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ + 29040
	hw = m.G16
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, aQ+106044, b+16)
	a = m.M
	goto c
bl:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bB
	cP = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[54])))
	bC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[55])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if ap == bB {
		goto bm
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cQ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ap
	Q = ap
	goto X
U:
	if l2 != 0 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 52467
	hn = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hn
	ho = m.G16
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bA+96156, b)
	a = m.M
	goto c
bf:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cw != 0 {
		B = cw
		goto bo
	}
	g9 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[57])))
	cx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cx {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cx + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	B = aN
bo:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cy != 0 {
		C = cy
		goto bq
	}
	ha = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[58])))
	cz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cz + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	C = aO
bq:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cA != 0 {
		D = cA
		goto bs
	}
	hb = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[59])))
	cB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cB {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cB + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	D = aP
bs:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cC != 0 {
		n = cC
		goto bu
	}
	hc = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < cD {
		goto bv
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = cD + 1
bv:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	n = cE
bu:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cF != 0 {
		O = cF
		goto bw
	}
	he = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < cG {
		goto bx
	}
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(hf))) = cG + 1
bx:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cH
	O = cH
bw:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cI != 0 {
		P = cI
		goto by
	}
	hg = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < cJ {
		goto bz
	}
	hh = m.G5
	*(*int32)(unsafe.Add(a, uint32(hh))) = cJ + 1
bz:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	P = cK
by:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x != 0 {
		goto bA
	}
	cL = b + 208
bB:
	cM = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cL)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM + 52467
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	hk = m.G16
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, cM+96156, b+48)
	a = m.M
	ao = x
	goto bg
bA:
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if E != 0 {
		goto bl
	}
	cL = b + 208 | 4
	goto bB
bm:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto Y
	}
	ht = m.G20
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cR, hu)
	a = m.M
	if hv != 0 {
		goto bC
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = cS
bD:
	bE = 0
	bd = bE
	Z = cT
	be = bE
	bf = bE
	bg = 148
	goto e
Y:
	bD = Fn5565(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bD
	if bD != 0 {
		Q = bD
		goto X
	}
	cT = 0
	goto bD
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bh:
	hC = m.Env.PyObject_GetAttr(m, Q, cU)
	a = m.M
	F = hC
	goto bi
bE:
	hF = m.G26
	if P == hF {
		goto Z
	}
	hG = m.G14
	if P == hG {
		goto Z
	}
	hH = m.G5
	if P != hH {
		goto bF
	}
Z:
	hI = m.G26
	df = base.B2i32(P == hI)
bG:
	if df == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dg + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	dh = 0
	aR = m.Env.PyObject_VectorcallMethod(m, hK, b+208, int32(-2147483646), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aa
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aR != 0 {
		goto bI
	}
	a9 = c
	ba = dh
	bb = 150
I:
	cs = a9
	ct = ba
	cu = 0
	cv = bb
ab:
	gg = 0
	h = cs
	i = ct
	g = cu
	j = gg
	k = gg
	l = cv
	goto a
bj:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		goto ac
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hE = m.G32
	if hD == hE {
		goto bJ
	}
	c3 = b + 212
	aq = F
	aa = 0
	c4 = -2147483648
bK:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aa
	c = Fn5544(m, aq, c3, c4)
	a = m.M
	if aa == c5 {
		goto J
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto ad
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ad:
	da = 0
	if c != 0 {
		goto bE
	}
	db = 0
	dc = da
	goto bk
bJ:
	bF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cZ + 1
bL:
	c0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < c0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = c0 + 1
bM:
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto ae
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c2
	if c2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	c3 = b + 208
	aq = bF
	aa = bG
	c4 = 1
	goto bK
bF:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if dd <= de {
		df = de
		goto bG
	}
	a9 = c
	ba = dd
	bb = 149
	goto I
f:
	bI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hL = m.G33
	if bI != hL {
		goto bN
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		v = C
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dm + 1
	v = C
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hX = m.G33
	if bJ != hX {
		goto bO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dn {
		t = D
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dn + 1
	t = D
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h9 = m.G33
	if bK != h9 {
		goto bP
	}
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dp {
		w = E
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dp + 1
	w = E
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	im = m.G33
	if bL != im {
		goto bQ
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dq + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = B
	R = B
bS:
	bM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iy = m.G33
	if bM != iy {
		goto bT
	}
	dr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dr {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dr + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = x
	S = x
bV:
	ab = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = t
	iQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
	iR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = w
	iS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = R
	iT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = S
	iU = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ds = iT + (iS + (iR + iQ)) + iU + 445
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	at = 25
	au = 31
	av = 2
	aw = 7
	du = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(R)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dy = Fn5571(m, b+208, 11, ds, dt<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dt)>>(uint(av)%32))&aw|(du<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(du)>>(uint(av)%32))&aw)|(dv<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dv)>>(uint(av)%32))&aw)|(dw<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dw)>>(uint(av)%32))&aw)|(dx<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dx)>>(uint(av)%32))&aw))
	a = m.M
	if dy != 0 {
		goto bW
	}
	ac = w
	ad = t
	ae = 152
g:
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	aV = 0
	if ac != 0 {
		cn = aV
		aH = ac
		co = aV
		cp = aV
		cq = ad
		cr = ae
		goto K
	}
	cs = c
	ct = aV
	cu = ad
	cv = ae
	goto ab
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dk {
		goto f
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dl
	if dl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto f
bN:
	hM = m.G27
	if bI != hM {
		goto bX
	}
	hN = m.G27
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+44))
	hP = m.T0[hO].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	aS = hP
aj:
	if aS != 0 {
		v = aS
		goto af
	}
	cs = c
	ct = 0
	cu = da
	cv = 157
	goto ab
bX:
	hQ = m.G25
	if bI == hQ {
		hR = m.G25
		hS = *(*int32)(unsafe.Add(a, uint32(hR)+44))
		hT = m.T0[hS].(func(*base.Module, int32) int32)(m, C)
		a = m.M
		aS = hT
		goto aj
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[67])))
	hW = m.Env.PyObject_Format(m, C, hV)
	a = m.M
	aS = hW
	goto aj
b:
	h = c
	i = I
	g = J
	j = L
	k = K
	l = N
	goto a
K:
	ge = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ge {
		goto ak
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gf
	if gf != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	I = cn
	J = cq
	K = co
	L = cp
	N = cr
	goto b
bW:
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		goto an
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dH {
		goto ao
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dI
	if dI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dJ {
		goto ap
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dK
	if dK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dy
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dL
	iV = m.G5
	if c != iV {
		goto bY
	}
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dM + 21148
	iW = m.G4
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, dM+106304, b+64)
	a = m.M
	iZ = m.G5
	dX = iZ
bZ:
	a9 = dX
	ba = 0
	bb = 171
	goto I
bO:
	hY = m.G27
	if bJ != hY {
		goto b0
	}
	hZ = m.G27
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+44))
	h1 = m.T0[h0].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	aT = h1
aq:
	if aT != 0 {
		t = aT
		goto ag
	}
	do = 0
	ac = do
	ad = do
	ae = 158
	goto g
b0:
	h2 = m.G25
	if bJ == h2 {
		h3 = m.G25
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
		h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		aT = h5
		goto aq
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[67])))
	h8 = m.Env.PyObject_Format(m, D, h7)
	a = m.M
	aT = h8
	goto aq
bP:
	ia = m.G27
	if bK != ia {
		goto b1
	}
	ib = m.G27
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+44))
	id = m.T0[ic].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	aU = id
ar:
	if aU != 0 {
		w = aU
		goto ah
	}
	ac = 0
	ad = t
	ae = 159
	goto g
b1:
	ie = m.G25
	if bK == ie {
		ig = m.G25
		ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
		ii = m.T0[ih].(func(*base.Module, int32) int32)(m, E)
		a = m.M
		aU = ii
		goto ar
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[67])))
	il = m.Env.PyObject_Format(m, E, ik)
	a = m.M
	aU = il
	goto ar
bQ:
	in = m.G27
	if bL != in {
		goto b2
	}
	io = m.G27
	ip = *(*int32)(unsafe.Add(a, uint32(io)+44))
	iq = m.T0[ip].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ar = iq
as:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ar
	if ar != 0 {
		R = ar
		goto bS
	}
	ac = w
	ad = t
	ae = 164
	goto g
b2:
	ir = m.G25
	if bL == ir {
		is = m.G25
		it = *(*int32)(unsafe.Add(a, uint32(is)+44))
		iu = m.T0[it].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ar = iu
		goto as
	}
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[67])))
	ix = m.Env.PyObject_Format(m, B, iw)
	a = m.M
	ar = ix
	goto as
bT:
	iz = m.G27
	if bM != iz {
		goto b3
	}
	iA = m.G27
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+44))
	iC = m.T0[iB].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	as = iC
at:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
	if as != 0 {
		S = as
		goto bV
	}
	ac = w
	ad = t
	ae = 168
	goto g
b3:
	iD = m.G25
	if bM == iD {
		iE = m.G25
		iF = *(*int32)(unsafe.Add(a, uint32(iE)+44))
		iG = m.T0[iF].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		as = iG
		goto at
	}
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[67])))
	iJ = m.Env.PyObject_Format(m, x, iI)
	a = m.M
	as = iJ
	goto at
au:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bR
	bS = b + 168
	e = bR
	f = bR
L:
	if dY == 0 {
		goto b4
	}
	i6 = m.Env.PyDict_Size(m, d)
	a = m.M
	if dZ == i6 {
		goto b5
	}
	i7 = m.G1
	i8 = m.G6
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	m.Env.PyErr_SetString(m, i9, i7+48936)
	a = m.M
	aY = -1
M:
	switch aY + 1 {
	case 0:
		h = c
		i = d
		g = 0
		j = e
		k = f
		l = 171
		goto a
	case 1:
		goto N
	default:
	}
av:
	o = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if f == 0 {
		goto O
	}
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fp {
		goto O
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fq
	if fq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fr
	p = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if e == fr {
		goto P
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		goto P
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ft
	if ft != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	fu = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[54])))
	a4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[68])))
	km = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, kl, a4, km)
	a = m.M
	if aC == 0 {
		goto b6
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fv {
		V = aC
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fv + 1
	V = aC
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	r = Fn5544(m, V, bS, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r
	aD = 172
	if r == ak {
		I = d
		J = ak
		K = o
		L = p
		N = aD
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fy {
		goto ax
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fz
	if fz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	cf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ky = m.G33
	if cf != ky {
		goto b7
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		fB = cg
		goto b8
	}
	fA = cg + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = fA
	fB = fA
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	ch = fB
	W = r
b9:
	if 1073741823 < ch {
		goto ay
	}
	fC = ch + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fC
	if fC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	fD = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[54])))
	a5 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[68])))
	kM = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, kL, a5, kM)
	a = m.M
	if aF == 0 {
		goto ca
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fE {
		X = aF
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fE + 1
	X = aF
az:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = X
	fI = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[54])))
	a6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[69])))
	kZ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, kY, a6, kZ)
	a = m.M
	if aG == 0 {
		goto cb
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fJ {
		Y = aG
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fJ + 1
	Y = aG
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ci
	al = Fn5544(m, Y, bS, -2147483647)
	a = m.M
	if al == ci {
		cm = Y
		goto Q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fM {
		goto aB
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fN
	if fN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fO
	fP = 172
	s = Fn5544(m, X, bS, -2147483647)
	a = m.M
	if s == fO {
		I = d
		J = al
		K = o
		L = p
		N = fP
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fQ {
		goto aC
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fR
	if fR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fS {
		goto aD
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lb = m.G33
	if cj != lb {
		goto cc
	}
	fU = *(*int32)(unsafe.Add(a, uint32(s)))
	if fU <= 1073741823 {
		goto cd
	}
	A = s
R:
	fX = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lp
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = W
	fY = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A
	fZ = 4
	lq = *(*int32)(unsafe.Add(a, uint32(W)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	f1 = 25
	f2 = 31
	f3 = 2
	f4 = 7
	am = Fn5571(m, b+176, fZ, lq+lr+fZ, f0<<(uint(f1)%32)>>(uint(f2)%32)+int32(uint32(f0)>>(uint(f3)%32))&f4|(fY<<(uint(f1)%32)>>(uint(f2)%32)+int32(uint32(fY)>>(uint(f3)%32))&f4))
	a = m.M
	if am == 0 {
		I = d
		J = A
		K = o
		L = p
		N = fP
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f5 {
		goto aE
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f6
	if f6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	f9 = Fn5573(m, b+260, am)
	a = m.M
	if f9 == 0 {
		cm = am
		goto Q
	}
	ga = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ga {
		goto aG
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gb
	if gb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f9
	gc = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gc {
		e = p
		f = o
		goto L
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gd
	if gd != 0 {
		e = p
		f = o
		goto L
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	e = p
	f = o
	goto L
aH:
	d = T
	dY = 0
	dZ = dS
	goto au
bY:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i0 = m.G9
	i1 = m.G1
	if dN == i0 {
		goto ce
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[72])))
	i2 = m.G10
	if dN != i2 {
		goto cf
	}
ce:
	dP = m.Env.PyDict_Size(m, c)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dQ <= 1073741823 {
		goto cg
	}
	ax = c
	bP = 1
	bQ = dP
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ax
	if ax != 0 {
		d = ax
		dY = bP
		dZ = bQ
		goto au
	}
	dX = c
	goto bZ
cf:
	if dO == 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dS = 0
	T = m.Env.PyObject_VectorcallMethod(m, dO, b+176, int32(-2147483647), dS)
	a = m.M
	if T != 0 {
		goto ci
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dT
	a9 = c
	ba = dT
	bb = 171
	goto I
cg:
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ + dR
	ax = c
	bP = dR
	bQ = dP
	goto aI
h:
	ax = aW
	bP = aX
	bQ = 0
	goto aI
ch:
	i5 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aW = i5
	aX = 0
	goto h
ci:
	dU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i3 = m.G13
	if dU == i3 {
		goto aH
	}
	i4 = m.G11
	if dU == i4 {
		goto aH
	}
	bN = m.Env.PyObject_GetIter(m, T)
	a = m.M
	bO = 0
	dV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dV {
		aW = bN
		aX = bO
		goto h
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dW
	if dW != 0 {
		aW = bN
		aX = bO
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	aW = bN
	aX = bO
	goto h
cj:
	cn = d
	aH = cm
	co = o
	cp = p
	cq = ci
	cr = 172
	goto K
i:
	ki = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki)+87)))
	if kj&4 == 0 {
		goto ck
	}
	fj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if fj != 2 {
		goto cl
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fk {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fk + 1
cm:
	cd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fl {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fl + 1
cn:
	fm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fm {
		goto aJ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fn
	if fn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cc
	goto av
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto aK
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	if ea != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	jj = m.G26
	if n == jj {
		goto aL
	}
	jk = m.G14
	if n == jk {
		goto aL
	}
	jl = m.G5
	if n != jl {
		goto co
	}
aL:
	jm = m.G26
	ed = base.B2i32(n == jm)
cp:
	if ed == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jn = m.G33
	if b0 != jn {
		goto cq
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ee {
		G = n
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ee + 1
	G = n
aM:
	ef = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	eg = 175
	jB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(G)+16))
	af = Fn5571(m, b+164, 3, jB+47, eh<<25>>31+int32(uint32(eh)>>2)&7)
	a = m.M
	if af != 0 {
		goto cr
	}
	h = c
	i = G
	g = 0
	j = e
	k = f
	l = eg
	goto a
b4:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jd = m.G13
	if d4 != jd {
		goto cs
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	je = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if je <= bV {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bV + 1
	bW = *(*int32)(unsafe.Add(a, uint32(d+16+bV<<2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if d5 < 1073741824 {
		d7 = d5
		bZ = bW
		goto aN
	}
	u = bW
	goto i
b5:
	ja = m.Env.PyDict_Next(m, d, b+204, b+164, b+264)
	a = m.M
	if ja == 0 {
		aY = 0
		goto M
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < d0 {
		d1 = bT
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d0 + 1
	jb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d1 = jb
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d1
	bU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d2 {
		d3 = bU
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d2 + 1
	jc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d3 = jc
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d3
	aY = 1
	goto M
cv:
	d8 = m.Env.PyIter_Next(m, d)
	a = m.M
	if d8 != 0 {
		u = d8
		goto i
	}
	ji = Fn5572(m)
	a = m.M
	aY = ji
	goto M
aN:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d7 + 1
	u = bZ
	goto i
cs:
	jf = m.G11
	if d4 != jf {
		goto cv
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	jg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jg <= bX {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bX + 1
	jh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(jh+bX<<2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= d6 {
		u = bY
		goto i
	}
	d7 = d6
	bZ = bY
	goto aN
aO:
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 186
	goto a
aP:
	cn = ff
	aH = fg
	co = f
	cp = e
	cq = fh
	cr = fi
	goto K
aQ:
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 194
	goto a
k:
	h = c
	i = a2
	g = 0
	j = e
	k = f
	l = a3
	goto a
co:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eb <= ec {
		ed = ec
		goto cp
	}
	a2 = eb
	a3 = 174
	goto k
j:
	ag = 0
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[75])))
	ep = Fn5573(m, b+260, jD)
	a = m.M
	if ep != 0 {
		goto cw
	}
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 177
	goto a
cq:
	jo = m.G27
	if b0 != jo {
		goto cx
	}
	jp = m.G27
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+44))
	jr = m.T0[jq].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aZ = jr
aR:
	if aZ != 0 {
		G = aZ
		goto aM
	}
	a2 = 0
	a3 = 175
	goto k
cx:
	js = m.G25
	if b0 == js {
		jt = m.G25
		ju = *(*int32)(unsafe.Add(a, uint32(jt)+44))
		jv = m.T0[ju].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aZ = jv
		goto aR
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[67])))
	jy = m.Env.PyObject_Format(m, n, jx)
	a = m.M
	aZ = jy
	goto aR
cr:
	ei = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ei {
		goto aS
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	if ej != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	ek = Fn5573(m, b+260, af)
	a = m.M
	if ek == 0 {
		h = c
		i = 0
		g = af
		j = e
		k = f
		l = eg
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto aT
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = em
	if em != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aT:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	en = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < en {
		goto j
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = eo
	if eo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto j
cw:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eq {
		goto aU
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = er
	if er != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aU:
	jE = m.G26
	if O == jE {
		goto aV
	}
	jF = m.G14
	if O == jF {
		goto aV
	}
	jG = m.G5
	if O != jG {
		goto cy
	}
aV:
	jH = m.G26
	eu = base.B2i32(O == jH)
cz:
	if eu == 0 {
		goto l
	}
	ev = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[54])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[68])))
	jJ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, jI, b3, jJ)
	a = m.M
	if ay == 0 {
		goto cA
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ew {
		y = ay
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ew + 1
	y = ay
aW:
	ez = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[54])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[69])))
	jO = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jN, b4, jO)
	a = m.M
	if az == 0 {
		goto cB
	}
	eA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eA {
		U = az
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eA + 1
	U = az
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	ah = Fn5544(m, U, b+268, -2147483647)
	a = m.M
	if ah != 0 {
		goto cC
	}
	h = c
	i = y
	g = U
	j = e
	k = f
	l = 186
	goto a
cy:
	es = 0
	et = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if es <= et {
		eu = et
		goto cz
	}
	a2 = es
	a3 = 184
	goto k
l:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[76])))
	eX = Fn5573(m, b+260, j9)
	a = m.M
	if eX != 0 {
		goto cD
	}
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 189
	goto a
cA:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto cE
	}
	jK = m.G20
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, ex, jL)
	a = m.M
	if jM == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	ey = Fn5565(m, b3)
	a = m.M
	if ey == 0 {
		goto aO
	}
	y = ey
	goto aW
cB:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aY
	}
	jP = m.G20
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, eB, jQ)
	a = m.M
	if jR != 0 {
		goto cF
	}
	h = c
	i = y
	g = ag
	j = e
	k = f
	l = 186
	goto a
aY:
	eC = Fn5565(m, b4)
	a = m.M
	if eC != 0 {
		U = eC
		goto aX
	}
	h = c
	i = y
	g = ag
	j = e
	k = f
	l = 186
	goto a
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cC:
	eD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eD {
		goto aZ
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eE
	if eE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ah
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eF
	q = Fn5544(m, y, b+268, -2147483647)
	a = m.M
	if q == 0 {
		ff = y
		fg = ah
		fh = eF
		fi = 186
		goto aP
	}
	eG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eG {
		goto a0
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eH
	if eH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a0:
	eI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eI {
		goto a1
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eJ
	if eJ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a1:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jS = m.G33
	if b5 != jS {
		goto cG
	}
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if eK <= 1073741823 {
		goto cH
	}
	z = q
S:
	eN = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	j7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ai = Fn5571(m, b+164, 3, j7+32, eO<<25>>31+int32(uint32(eO)>>2)&7)
	a = m.M
	if ai != 0 {
		goto cI
	}
	eP = 0
	ff = eP
	fg = z
	fh = eP
	fi = 185
	goto aP
a2:
	if 1073741823 < b6 {
		z = a1
		goto S
	}
	eM = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		z = a1
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = a1
	goto S
cG:
	jT = m.G27
	if b5 != jT {
		goto cJ
	}
	jU = m.G27
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+44))
	jW = m.T0[jV].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	a0 = jW
a3:
	if a0 != 0 {
		goto cK
	}
	h = c
	i = 0
	g = q
	j = e
	k = f
	l = 186
	goto a
cH:
	eL = eK + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	b6 = eL
	a1 = q
	goto a2
cJ:
	jX = m.G25
	if b5 == jX {
		jY = m.G25
		jZ = *(*int32)(unsafe.Add(a, uint32(jY)+44))
		j0 = m.T0[jZ].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		a0 = j0
		goto a3
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[67])))
	j3 = m.Env.PyObject_Format(m, q, j2)
	a = m.M
	a0 = j3
	goto a3
cK:
	j4 = *(*int32)(unsafe.Add(a, uint32(q)))
	b6 = j4
	a1 = a0
	goto a2
cI:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto a4
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eR
	if eR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a4:
	eS = Fn5573(m, b+260, ai)
	a = m.M
	if eS == 0 {
		h = c
		i = 0
		g = ai
		j = e
		k = f
		l = 185
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eT {
		goto a5
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eU
	if eU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a5:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eS
	eV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eV {
		goto l
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = eW
	if eW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto l
cD:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eY {
		goto a6
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eZ
	if eZ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a6:
	e0 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[54])))
	b9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[79])))
	kb = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ka, b9, kb)
	a = m.M
	if aA == 0 {
		goto cL
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e1 {
		H = aA
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = e1 + 1
	H = aA
a7:
	kf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kg = m.G32
	if kf == kg {
		goto cM
	}
	aB = H
	aj = 0
	e8 = -2147483647
	e9 = b + 268
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aj
	kh = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = kh
	fa = Fn5544(m, aB, e9, e8)
	a = m.M
	if aj == 0 {
		goto T
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fb {
		goto T
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fc
	if fc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	fd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fd {
		goto a8
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fe
	if fe != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a8:
	if fa == 0 {
		goto cO
	}
	aI = c
	aJ = fa
	aK = f
	aL = e
	goto W
cL:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cP
	}
	kc = m.G20
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, e2, kd)
	a = m.M
	if ke == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	e3 = Fn5565(m, b9)
	a = m.M
	if e3 == 0 {
		goto aQ
	}
	H = e3
	goto a7
cM:
	ca = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < e4 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = e4 + 1
cQ:
	e5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < e5 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = e5 + 1
cR:
	e6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e6 {
		goto a9
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e7
	if e7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a9:
	aB = ca
	aj = cb
	e8 = 2
	e9 = b + 264
	goto cN
cO:
	a2 = 0
	a3 = 194
	goto k
ck:
	kk = Fn5575(m, u, b+252, b+256)
	a = m.M
	if kk == 0 {
		goto av
	}
	h = c
	i = d
	g = 0
	j = e
	k = f
	l = 171
	goto a
cl:
	ce = 0
	fo = 171
	if fj < ce {
		h = c
		i = d
		g = ce
		j = e
		k = f
		l = fo
		goto a
	}
	Fn5574(m, u)
	a = m.M
	h = c
	i = d
	g = ce
	j = e
	k = f
	l = fo
	goto a
b6:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cS
	}
	kn = m.G20
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, fw, ko)
	a = m.M
	if kp == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[80])))
	ks = m.Env.PyObject_GetOptionalAttr(m, kr, a4, b+164)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fx != 0 {
		V = fx
		goto aw
	}
	kt = m.Env.PyErr_Occurred(m)
	a = m.M
	if kt != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	ku = m.G1
	kv = m.G17
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, ku+77078, b+80)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	bd = c
	Z = d
	be = o
	bf = p
	bg = 172
	goto e
b7:
	kz = m.G27
	if cf != kz {
		goto cT
	}
	kA = m.G27
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+44))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	aE = kC
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aE
	if aE != 0 {
		goto cU
	}
	bd = c
	Z = d
	be = o
	bf = p
	bg = 172
	goto e
cT:
	kD = m.G25
	if cf == kD {
		kE = m.G25
		kF = *(*int32)(unsafe.Add(a, uint32(kE)+44))
		kG = m.T0[kF].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		aE = kG
		goto bb
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[67])))
	kJ = m.Env.PyObject_Format(m, r, kI)
	a = m.M
	aE = kJ
	goto bb
cU:
	kK = *(*int32)(unsafe.Add(a, uint32(r)))
	ch = kK
	W = aE
	goto b9
ca:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto cV
	}
	kN = m.G20
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, fF, kO)
	a = m.M
	if kP == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[80])))
	kS = m.Env.PyObject_GetOptionalAttr(m, kR, a5, b+164)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fG != 0 {
		X = fG
		goto az
	}
	kT = m.Env.PyErr_Occurred(m)
	a = m.M
	if kT != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	kU = m.G1
	kV = m.G17
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, kU+77078, b+96)
	a = m.M
bc:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fH
	I = d
	J = fH
	K = o
	L = p
	N = aD
	goto b
cb:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto cW
	}
	k0 = m.G20
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_GivenExceptionMatches(m, fK, k1)
	a = m.M
	if k2 == 0 {
		I = d
		J = ak
		K = o
		L = p
		N = aD
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[80])))
	k5 = m.Env.PyObject_GetOptionalAttr(m, k4, a6, b+164)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fL != 0 {
		Y = fL
		goto aA
	}
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 != 0 {
		I = d
		J = ak
		K = o
		L = p
		N = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	k7 = m.G1
	k8 = m.G17
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_Format(m, k9, k7+77078, b+112)
	a = m.M
	I = d
	J = ak
	K = o
	L = p
	N = aD
	goto b
Q:
	goto cj
bd:
	if 1073741823 < ck {
		A = a8
		goto R
	}
	fW = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fW
	if fW != 0 {
		A = a8
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	A = a8
	goto R
cc:
	lc = m.G27
	if cj != lc {
		goto cX
	}
	ld = m.G27
	le = *(*int32)(unsafe.Add(a, uint32(ld)+44))
	lf = m.T0[le].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	a7 = lf
be:
	if a7 == 0 {
		cm = s
		goto Q
	}
	ln = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = a7
	ck = ln
	goto bd
cd:
	fV = fU + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fV
	a8 = s
	ck = fV
	goto bd
cX:
	lg = m.G25
	if cj == lg {
		lh = m.G25
		li = *(*int32)(unsafe.Add(a, uint32(lh)+44))
		lj = m.T0[li].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		a7 = lj
		goto be
	}
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[67])))
	lm = m.Env.PyObject_Format(m, s, ll)
	a = m.M
	a7 = lm
	goto be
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
	Fn6255(m, g9+64972, c, g9+2714)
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
	kK = m.Env.PyErr_Format(m, kJ, kH+55209, b+32)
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
	fY = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[82])))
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
	j9 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[84])))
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
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[85])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[86])))
	bV = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[87])))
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
	j3 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j3
	ac = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[89])))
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
	jF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[86])))
	bR = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[90])))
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
	eu = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[91])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iZ
	Y = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[89])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[93])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[94])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[86])))
	by = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[87])))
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
	h3 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3
	S = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[89])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[87])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hV
	Q = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[89])))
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
	av = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[96])))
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
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[94])))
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
	m.Env.PyErr_SetString(m, hg, he+67737)
	a = m.M
	c = cc
	goto a
ci:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hh = m.G9
	hi = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[81])))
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
	au = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[97])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[91])))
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
	ig = m.Env.PyErr_Format(m, ie, ic+106128, b)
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
	dK = 29040
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ + dK
	ih = m.G34
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, dJ+55209, b+16)
	a = m.M
	c = dI
	goto a
cJ:
	dK = 106664
	goto cK
cE:
	ik = m.G1
	dO = 0
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(il)+112))
	T = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if T == 0 {
		b9 = ik + 29040
		ca = 0
		bj = dO
		goto v
	}
	im = m.G1
	ao = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ao == 0 {
		b9 = im + 106664
		ca = 1
		bj = dO
		goto v
	}
	in = m.G1
	aE = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aE == 0 {
		b9 = in + 29040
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
	aF = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[92])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[91])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[98])))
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
	iQ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[99])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[100])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[91])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[98])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[99])))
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
	jS = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jT
	aa = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[89])))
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
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[93])))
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
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[102])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[103])))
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
	gr = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[82])))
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
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[83])))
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
	af = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[104])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[105])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[106])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[107])))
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
func Fn10432(m *base.Module, l0 int32) int32 {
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
	cy = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[108])))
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
	m.Env.PyErr_SetString(m, hn, hl+105481)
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
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[108]))) = l0
	bi = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[109]))) = bi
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
	cD = m.Env.PyImport_AddModuleRef(m, cC+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[110]))) = cD
	if cD == 0 {
		bh = A
		goto h
	}
	cE = m.G1
	cF = m.Env.PyImport_AddModuleRef(m, cE+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[111]))) = cF
	if cF == 0 {
		bh = A
		goto h
	}
	cG = 0
	bM = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[108])))
	hp = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[110])))
	hq = m.Env.PyObject_SetAttrString(m, ho, bM+87812, hp)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bO + 79757
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO + 57452
	cI = b + 80
	hs = m.Env.PyOS_snprintf(m, cI, int32(200), bO+78831, b+cH)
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
	he = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[108])))
	if he == 0 {
		goto aP
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[109])))
	if aL^1|base.B2i32(mf == 0) != 0 {
		bL = he
		goto aQ
	}
	cw = m.G1
	Fn10443(m, cw+79752, aK, cw+3392)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[108])))
	if hf == 0 {
		goto e
	}
	bL = hf
aQ:
	mg = m.G1
	*(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[108]))) = 0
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
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[112]))) = cJ
	if cJ == bQ {
		i = bQ
		j = A
		goto b
	}
	bR = 0
	cK = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, cK+106664, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[113]))) = cL
	if cL == bR {
		i = bR
		j = A
		goto b
	}
	bS = 0
	cM = m.G1
	cN = m.Env.PyUnicode_FromStringAndSize(m, cM+106664, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[114]))) = cN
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
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv+591824+bU))))
	ar = cP
	bj = hw | 65280
	aa = bU + 1
aU:
	if bj&1 == 0 {
		goto aV
	}
	hx = m.G1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx+591824+aa))))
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
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC+591520+bn))))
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
	cS = hz + 591824 + aa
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
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA+591824+aa+2))))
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
	m.Env.PyErr_SetString(m, mc, ma+77335)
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
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[115]))) = c0
	if c0 == 0 {
		goto w
	}
	hH = m.G1
	c1 = m.Env.PyBytes_FromStringAndSize(m, b2+32, int32(270))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[116]))) = c1
	if c1 == 0 {
		goto w
	}
	hI = m.G1
	c2 = m.Env.PyBytes_FromStringAndSize(m, b2+302, int32(87))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[117]))) = c2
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
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+1012900+b3)))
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
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[118]))) = c7
	if c7 == b4 {
		i = b4
		j = c5
		goto b
	}
	c8 = 1
	hN = m.G1
	c9 = m.Env.PyLong_FromLong(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[119]))) = c9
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
	dc = Fn10433(m, 0, db+870944, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[120]))) = dc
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
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[120])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[121])))
	if hV == 0 {
		goto H
	}
	dg = 0
	b5 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[108])))
	hX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[122])))
	hY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[123])))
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
	*(*int32)(unsafe.Add(a, uint32(hF+1012900+bn+112))) = bp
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
	h1 = m.Env.PyDict_GetItemString(m, b6, h0+79757)
	a = m.M
	if h1 != 0 {
		goto ba
	}
	dh = 0
	di = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[108])))
	h3 = m.Env.PyDict_SetItemString(m, b6, di+79757, h2)
	a = m.M
	if h3 < dh {
		Z = dh
		goto f
	}
ba:
	n = m.G1
	b7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))) = n + 1013300
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128]))) = n + 1013264
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129]))) = n + 1013224
	dj = 0
	h4 = Fn10434(m)
	a = m.M
	if h4 < dj {
		Z = dj
		goto f
	}
	dk = 0
	h5 = Fn10435(m)
	a = m.M
	if h5 < dk {
		Z = dk
		goto f
	}
	b8 = 0
	f = 1
	h6 = Fn10436(m)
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
	Fn10447(m, aP, l7, l8, l9)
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
	Fn10447(m, aW, l4, l5, l6)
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
	h7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ia
	as = Fn10437(m, b+80, 4)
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
	ib = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[109])))
	ic = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[134])))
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
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[135])))
	ac = Fn10438(m, ig, ab, ab, ab, ab)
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
	ih = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[109])))
	ii = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[135])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[136])))
	ae = Fn10438(m, il, ad, ad, ad, ad)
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
	im = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[109])))
	in = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[136])))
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
	Fn10439(m, aP, b+76, b+68, b+64)
	a = m.M
	B = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[137])))
	af = Fn10438(m, iq, B, B, B, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	if af == B {
		goto M
	}
	dA = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[109])))
	is = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[138])))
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
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[138])))
	C = Fn10440(m, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	dD = 23
	if C == 0 {
		gJ = dD
		goto I
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[139])))
	dG = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[122])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[138])))
	D = Fn10440(m, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	dL = 24
	if D == 0 {
		t = b9
		u = dL
		goto c
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[140])))
	dO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[141])))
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
	Fn10439(m, at, b+60, b+56, b+52)
	a = m.M
	ca = 0
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[142])))
	E = Fn10440(m, iF)
	a = m.M
	if E == ca {
		aU = ca
		aV = ca
		goto n
	}
	iG = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[143])))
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
	Fn10431(m, aV)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn10431(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd
	jl = m.G17
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = Fn10442(m, at, jm)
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
	Fn10447(m, at, jo, jp, jq)
	a = m.M
bl:
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[138])))
	aw = Fn10440(m, js)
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
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[136])))
	K = Fn10440(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if K == 0 {
		t = bw
		u = bv
		goto c
	}
	jv = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[144])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[139])))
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
	Fn10431(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	jD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10431(m, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	jE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10431(m, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
bo:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10439(m, aW, b+64, b+68, b+76)
	a = m.M
	L = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[145])))
	ah = Fn10438(m, jG, L, L, L, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == L {
		goto T
	}
	eD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[109])))
	jI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[146])))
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
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[146])))
	N = Fn10440(m, jL)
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
	Fn10447(m, ay, l1, l2, l3)
	a = m.M
	gD = 0
	a5 = gD
	a6 = 43
	a7 = gD
	goto l
V:
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[146])))
	W = Fn10440(m, k7)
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
	fW = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[147])))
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
	lc = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[109])))
	ld = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[147])))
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
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[146])))
	X = Fn10440(m, lg)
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
	f3 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[148])))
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
	ll = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[109])))
	lm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[148])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lo
	h = 1
	lp = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[138])))
	lq = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[149])))
	ao = Fn10438(m, lp, b+80, h, lq, h)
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
	ga = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[130])))
	aC = Fn10445(m, ao, ga)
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
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[109])))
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
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[132])))
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[140])))
	lx = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[109])))
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[150])))
	ap = Fn10448(m, a2+870896, lv, lw, lx, ly)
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
	lA = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[109])))
	lB = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[132])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[131])))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[140])))
	lF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[109])))
	lG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[151])))
	Y = Fn10448(m, a3+870912, lD, lE, lF, lG)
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
	co = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = co
	gm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gm + 1
bv:
	cp = 0
	gn = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[109])))
	lK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[131])))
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
	lM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[109])))
	lN = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[153])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[133])))
	lQ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[140])))
	lR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[109])))
	lS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[154])))
	aq = Fn10448(m, a4+870928, lP, lQ, lR, lS)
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
	lU = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[109])))
	lV = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[133])))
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
	lX = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[109])))
	lY = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[155])))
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
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[146])))
	aA = Fn10440(m, kT)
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
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[136])))
	V = Fn10440(m, kV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	if V == 0 {
		r = bE
		s = bD
		goto d
	}
	kW = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[144])))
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
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[156])))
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
	Fn10431(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10431(m, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10431(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	goto V
m:
	Fn10431(m, a0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	Fn10431(m, q)
	a = m.M
	Fn10431(m, q)
	a = m.M
	Fn10431(m, q)
	a = m.M
	Fn10431(m, q)
	a = m.M
	Fn10431(m, q)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10431(m, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	kL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10431(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	kM = m.G17
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = Fn10442(m, ay, kN)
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
	Fn10447(m, ay, kP, kQ, kR)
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
	Fn10447(m, at, kH, kI, kJ)
	a = m.M
	t = 0
	u = 26
	goto c
M:
	Fn10431(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iV = m.G3
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = Fn10442(m, aP, iW)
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
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[157])))
	G = Fn10441(m, F, iL)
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
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[138])))
	o = Fn10440(m, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	if o == 0 {
		aU = 0
		aV = G
		goto n
	}
	iO = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[142])))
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
	Fn10431(m, iS)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	iT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10431(m, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	iU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10431(m, iU)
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
	Fn10443(m, aR+79757, 16, aR+3392)
	a = m.M
	Fn10444(m, aP, b+48, b+44, b+72)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[158])))
	d6 = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[159])))
	H = Fn10438(m, iZ, b+80, d6, i0, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	cc = 18
	if H == 0 {
		t = B
		u = cc
		goto c
	}
	i1 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[138])))
	au = Fn10445(m, H, d7)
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
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[109])))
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
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[138])))
	I = Fn10440(m, i6)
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
	ef = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[160])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[136])))
	av = Fn10440(m, jc)
	a = m.M
	if av == 0 {
		a8 = J
		a9 = aS
		ba = 0
		bb = bs
		goto k
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[135])))
	aT = Fn10440(m, je)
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
	bt = Fn10446(m, J, b+84, -2147483646)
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
	Fn10431(m, jf)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	jg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10431(m, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = er
	jh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10431(m, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10447(m, aP, ji, jj, jk)
	a = m.M
	goto bo
bm:
	jy = m.Env.PyObject_GetAttr(m, K, ev)
	a = m.M
	ag = jy
	goto bn
T:
	l = 0
	Fn10431(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	Fn10431(m, l)
	a = m.M
	Fn10431(m, l)
	a = m.M
	Fn10431(m, l)
	a = m.M
	Fn10431(m, l)
	a = m.M
	Fn10431(m, l)
	a = m.M
	Fn10431(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	Fn10431(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	kb = m.G3
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = Fn10442(m, aW, kc)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[156])))
	eK = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[122])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[146])))
	O = Fn10440(m, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	eP = 41
	if O == 0 {
		r = ce
		s = eP
		goto d
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[140])))
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[141])))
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
	Fn10439(m, ay, b+52, b+56, b+60)
	a = m.M
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[142])))
	P = Fn10440(m, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	eX = 0
	if P == eX {
		a0 = eX
		goto m
	}
	jW = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[143])))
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
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[161])))
	ai = Fn10441(m, Q, j1)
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
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[146])))
	p = Fn10440(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	e5 = 0
	if p == e5 {
		a0 = e5
		goto m
	}
	j4 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[142])))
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
	Fn10431(m, j8)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10431(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	ka = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10431(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	goto ag
bE:
	aY = m.G1
	Fn10443(m, aY+79757, 34, aY+3392)
	a = m.M
	Fn10444(m, aW, b+44, b+48, b+72)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[158])))
	fd = 1
	kg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[159])))
	R = Fn10438(m, kf, b+80, fd, kg, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	cg = 36
	if R == 0 {
		r = L
		s = cg
		goto d
	}
	kh = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[146])))
	az = Fn10445(m, R, fe)
	a = m.M
	if az == 0 {
		fE = L
		fF = cg
		fG = R
		goto al
	}
	ff = 0
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[109])))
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
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[146])))
	S = Fn10440(m, km)
	a = m.M
	if S == bz {
		r = bz
		s = by
		goto d
	}
	kn = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[162])))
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
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[138])))
	aZ = Fn10440(m, ks)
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
	bA = Fn10446(m, aj, b+84, -2147483647)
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
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[146])))
	T = Fn10440(m, ku)
	a = m.M
	if T == 0 {
		r = bB
		s = ch
		goto d
	}
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[138])))
	U = Fn10440(m, kw)
	a = m.M
	if U == 0 {
		fE = bB
		fF = ch
		fG = T
		goto al
	}
	kx = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[146])))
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
	Fn10431(m, kB)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fD
	kC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10431(m, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fD
	kD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10431(m, kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10447(m, aW, kE, kF, kG)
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
	m.Env.PyErr_SetString(m, mk, mi+79752)
	a = m.M
	goto e
aR:
	hi = 0
	goto aS
}
func Fn12021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, iC, b, iD, cb, cc, de, iE, iF, al, bq, iG, iH, iI, br, df int32
	var am, a3, an, bs, iJ, iK, iL, dg, dh, di, e, cd, g, ce, dj, iM int32
	var iN, dk, dl, bt, dm, iO, dn, do, d, dp, cf, cg, f, q, iP, iQ int32
	var dq, iR, ch, dr, ci, ds, dt, cj, bu, ck, du, iS, iT, iU, dv, dw int32
	var aM, dx, l, dy, dz, dA, iV, dB, dC, bv, iW, dD, iX, cl, iY, a4 int32
	var dE, dF, iZ, i0, i1, dG, K, i2, i3, cm, cn, dH, dI, dJ, dK, aN int32
	var a5, dL, dM, i4, dN, dO, dP, dQ, ao, co, C, dR, i5, i6, dS, dT int32
	var dU, bw, i7, dV, dW, i8, cp, bx, by, bz, dX, bA, a6, n, dY, o int32
	var L, p, i9, ja, dZ, jb, cq, d0, cr, d1, cs, d2, bB, ct, d3, jc int32
	var jd, je, d4, d5, r, bC, d6, jf, jg, d7, d8, cu, d9, jh, ea, cv int32
	var eb, ec, a7, ji, jj, jk, jl, cw, ed, ee, jm, jn, jo, bD, ef, cx int32
	var eg, cy, eh, ei, u, ej, ek, cz, jp, cA, ap, el, em, en, eo, jq int32
	var jr, js, ep, eq, N, er, es, aO, et, eu, ev, ew, jt, cB, ju, a8 int32
	var ex, ey, jv, jw, jx, ez, O, jy, jz, bE, cC, eA, eB, eC, eD, eE int32
	var a9, eF, eG, jA, bF, eH, eI, eJ, eK, eL, ba, jB, eM, eN, eO, eP int32
	var jC, jD, jE, aP, aQ, eQ, eR, jF, cD, jG, bb, eS, eT, jH, jI, jJ int32
	var eU, D, cE, eV, jK, jL, bG, cF, eW, eX, eY, eZ, bc, e0, e1, e2 int32
	var e3, bH, e4, e5, cG, e6, e7, e8, e9, fa, fb, fc, c, E, fd, fe int32
	var ff, jM, cH, jN, bd, fg, fh, jO, jP, jQ, cI, be, cJ, fi, fj, fk int32
	var fl, fm, jR, P, fn, jS, fo, jT, fp, jU, jV, aa, cK, cL, fq, fr int32
	var jW, fs, jX, ft, jY, jZ, aq, fu, fv, fw, fx, fy, fz, j0, bf, fA int32
	var fB, j1, j2, cM, aR, bI, j3, j4, j5, fC, v, fD, fE, fF, j6, bJ int32
	var fG, j7, fH, ar, j8, bg, j9, ka, kb, cN, kc, kd, fI, ke, fJ, kf int32
	var kg, as, cO, kh, fK, ki, fL, kj, kk, at, bK, fM, fN, fO, fP, fQ int32
	var fR, fS, kl, Q, fT, km, fU, kn, fV, ko, kp, au, cP, fW, fX, kq int32
	var fY, kr, fZ, ks, kt, av, f0, f1, f2, f3, f4, f5, f6, ab, ku, bh int32
	var bL, kv, kw, kx, f7, w, f8, f9, ga, ky, bM, gb, kz, gc, aw, kA int32
	var bN, kB, kC, kD, gd, ac, ge, gf, gg, kE, kF, gh, kG, kH, gi, gj int32
	var gk, gl, gm, aS, gn, gp, gq, gr, gs, cQ, kI, kJ, aT, gt, gu, gv int32
	var bi, gw, gx, gy, gz, bj, kK, cR, ax, kL, gA, cS, gB, cT, gC, kM int32
	var ay, az, aA, kN, gD, kO, gE, kP, kQ, F, gF, bO, gG, kR, kS, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, kT, bP, kU, kV, kW, cU, gQ, kX int32
	var gR, kY, kZ, aB, gS, k0, gT, gU, k1, cV, k2, k3, gV, k4, R, gW int32
	var k5, gX, k6, gY, k7, k8, aC, cW, cX, gZ, g0, k9, g1, la, g2, lb int32
	var lc, aD, g3, g4, g5, g6, g7, g8, ld, bk, g9, ha, le, hb, lf, bl int32
	var lg, lh, li, cY, lj, aE, cZ, bQ, hc, hd, he, lk, bR, hf, ll, hg int32
	var ad, lm, bS, ln, lo, lp, hh, ae, hi, hj, hk, lq, lr, hl, hm, ls int32
	var lt, hn, ho, hp, hq, hr, bm, hs, ht, hu, hv, hw, lu, lv, aU, hx int32
	var hy, bn, hz, hA, hB, hC, hD, hE, hF, hG, c0, c1, c2, c3, c4, c5 int32
	var c6, hH, aF, hI, hJ, hK, lw, lx, hL, ly, lz, hM, hN, hO, hP, hQ int32
	var aV, hR, hS, hT, hU, hV, c7, lA, lB, aW, hW, hX, hY, bo, hZ, h0 int32
	var h1, h2, c8, c9, da, G, H, I, h3, aX, aY, aZ, h4, a0, a1, a2 int32
	var h5, h, i, j, k, db, S, T, U, V, W, X, Y, Z, h6, h7 int32
	var bT, bU, bV, bW, bX, bY, bZ, h8, h9, ia, b0, af, ag, ah, ai, aj int32
	var ak, ib, x, y, z, J, A, B, s, t, b1, ic, id, ie, ig, ih int32
	var ii, b2, ij, ik, b3, il, im, in, dc, b4, b5, b6, b7, b8, b9, io int32
	var ip, aG, aH, aI, aJ, aK, aL, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, ca, iA, iB, bp int32
	var lC int64
	_, _, _, _, _ = iI, iL, jl, jo, jE
	dd = 0
	iC = m.G0
	b = iC - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	iD = m.G1
	lC = *(*int64)(unsafe.Add(a, uint32(iD)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lC
	if l3 == dd {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb < 0 {
		goto f
	}
	if cb == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs + 24938
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs + 106664
	iJ = m.G16
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bs+106044, b+48)
	a = m.M
f:
	h8 = m.G1
	Fn11761(m, h8+24928, 301, h8+1278)
	a = m.M
	bp = 0
j:
	m.G0 = b + 144
	return bp
k:
	if aJ == 0 {
		goto o
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iq {
		goto o
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ir
	if ir != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
o:
	if aK == 0 {
		goto p
	}
	is = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < is {
		goto p
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = it
	if it != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	if aI == 0 {
		goto q
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iu {
		goto q
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iv
	if iv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	if aG == 0 {
		goto r
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iw {
		goto r
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ix
	if ix != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	if aL == 0 {
		goto s
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iy {
		goto s
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iz
	if iz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
s:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ca == 0 {
		bp = aH
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iA {
		bp = aH
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iB
	if iB != 0 {
		bp = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	bp = aH
	goto j
P:
	io = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < io {
		aG = b4
		aH = b5
		aI = b6
		aJ = b7
		aK = b8
		aL = b9
		goto k
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ip
	if ip != 0 {
		aG = b4
		aH = b5
		aI = b6
		aJ = b7
		aK = b8
		aL = b9
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aG = b4
	aH = b5
	aI = b6
	aJ = b7
	aK = b8
	aL = b9
	goto k
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b1 == 0 {
		goto t
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ic {
		goto t
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = id
	if id != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ie {
		goto u
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ig
	if ig != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	ih = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ih {
		goto v
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ii
	if ii != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b2 == 0 {
		goto w
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ij {
		goto w
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ik
	if ik != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b3 == 0 {
		goto x
	}
	il = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < il {
		goto x
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = im
	if im != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	in = m.G1
	Fn11761(m, in+24928, J, in+1278)
	a = m.M
	dc = 0
	if an == dc {
		aG = x
		aH = dc
		aI = y
		aJ = z
		aK = A
		aL = B
		goto k
	}
	b4 = x
	b5 = dc
	b6 = y
	b7 = z
	b8 = A
	b9 = B
	goto P
e:
	ib = 0
	x = af
	y = ag
	z = ah
	J = ai
	A = aj
	B = ak
	s = ib
	t = ib
	goto b
Q:
	b0 = 0
	af = b0
	ag = b0
	ah = h9
	ai = ia
	aj = b0
	ak = b0
	goto e
bb:
	di = 0
	e = m.Env.PyList_New(m, di)
	a = m.M
	if e != 0 {
		goto bc
	}
	h9 = di
	ia = 320
	goto Q
bd:
	if al == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dg {
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dh
	if dh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	an = m.Env.PyList_New(m, a3)
	a = m.M
	if an != 0 {
		goto bb
	}
	h9 = a3
	ia = 319
	goto Q
N:
	if l2 != 1 {
		goto ba
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	df = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < df {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = df + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	am = br
	goto y
O:
	iE = m.G1
	iF = Fn11947(m, l3, l1+l2<<2, b+112, b+100, l2, cb, iE+24938)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if iF < 0 {
		goto bd
	}
	if l2 != 0 {
		am = al
		goto y
	}
	if al != 0 {
		am = al
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq + 24938
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bq + 106664
	iG = m.G16
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_Format(m, iH, bq+106044, b+80)
	a = m.M
	goto f
a9:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	de = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < de {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = de + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	goto O
bc:
	cd = 0
	g = m.Env.PyList_New(m, cd)
	a = m.M
	if g == 0 {
		ce = 0
		af = ce
		ag = cd
		ah = e
		ai = 321
		aj = ce
		ak = ce
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	iM = m.G11
	if dj == iM {
		goto bg
	}
	iN = m.G13
	if dj != iN {
		goto bh
	}
bg:
	dk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dk {
		dl = 0
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dk + 1
	dl = 0
bi:
	d = am
	dp = 0
	cf = dl
bj:
	cg = b + 116
	f = 0
	q = dp
d:
	if cf != 0 {
		goto bk
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G11
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iP != iQ {
		goto bl
	}
	if dq <= q {
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(iR+q<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dr < 1073741824 {
		dt = dr
		cj = ch
		goto R
	}
	bu = ch
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	c = bu
	E = q + 1
bm:
	if f == 0 {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ff = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[164])))
	cH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[165])))
	jN = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jM, cH, jN)
	a = m.M
	if bd == 0 {
		goto bn
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	be = bd
bp:
	cJ = 0
	fi = m.Env.PyObject_IsInstance(m, c, be)
	a = m.M
	if fi != -1 {
		goto bq
	}
	h = cJ
	i = c
	j = d
	k = 325
a:
	db = 0
	S = h
	T = i
	U = j
	V = e
	W = k
	X = db
	Y = db
	Z = db
g:
	h6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h6 {
		bT = S
		bU = T
		bV = V
		bW = W
		bX = X
		bY = Y
		bZ = Z
		goto A
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = h7
	if h7 != 0 {
		bT = S
		bU = T
		bV = V
		bW = W
		bX = X
		bY = Y
		bZ = Z
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	bT = S
	bU = T
	bV = V
	bW = W
	bX = X
	bY = Y
	bZ = Z
A:
	x = bT
	y = bU
	z = bV
	J = bW
	A = g
	B = bX
	s = bY
	t = bZ
	goto b
bh:
	bt = m.Env.PyObject_GetIter(m, am)
	a = m.M
	if bt == 0 {
		dm = 0
		af = dm
		ag = cd
		ah = e
		ai = 324
		aj = g
		ak = dm
		goto e
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(iO)+112))
	if dn != 0 {
		d = bt
		dp = -1
		cf = dn
		goto bj
	}
	do = 0
	h = do
	i = do
	j = bt
	k = 324
	goto a
h:
	h5 = 0
	S = a0
	T = c
	U = d
	V = e
	W = a1
	X = h5
	Y = a2
	Z = h5
	goto g
i:
	h4 = 0
	S = aX
	T = c
	U = d
	V = e
	W = aY
	X = h4
	Y = h4
	Z = aZ
	goto g
c:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = h3
	aX = h3
	aY = H
	aZ = I
	goto i
B:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	G = c9
	H = da
	I = 0
	goto c
T:
	hI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hI {
		goto U
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hJ
	if hJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
U:
	hK = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	hL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	ly = *(*int32)(unsafe.Add(a, uint32(v)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	hN = 25
	hO = 31
	hP = 2
	hQ = 7
	aV = Fn11991(m, b+112, 4, ly+lz+33, hM<<(uint(hN)%32)>>(uint(hO)%32)+int32(uint32(hM)>>(uint(hP)%32))&hQ|(hL<<(uint(hN)%32)>>(uint(hO)%32)+int32(uint32(hL)>>(uint(hP)%32))&hQ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	hR = 327
	if aV == 0 {
		aX = aR
		aY = hR
		aZ = v
		goto i
	}
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hS {
		goto V
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hT
	if hT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	hU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hU {
		goto W
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hV
	if hV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	lA = m.G16
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	aW = Fn11754(m, lB, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	hW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hW {
		goto X
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hX
	if hX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
X:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hY
	if aW == hY {
		h = c7
		i = c
		j = d
		k = hR
		goto a
	}
	bo = 0
	Fn11795(m, aW, bo, bo, bo)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if hZ <= 1073741823 {
		goto br
	}
	G = b + 140
	H = 327
	I = bo
	goto c
Y:
	hH = 0
	if c2 != 0 {
		S = c0
		T = c1
		U = c2
		V = c3
		W = c4
		X = c5
		Y = hH
		Z = c6
		goto g
	}
	bT = c0
	bU = c1
	bV = c3
	bW = c4
	bX = c5
	bY = hH
	bZ = c6
	goto A
Z:
	Fn11955(m, bj, aA, ay, az)
	a = m.M
	c0 = 0
	c1 = c
	c2 = d
	c3 = e
	c4 = hF
	c5 = bP
	c6 = hG
	goto Y
aa:
	hF = hE
	hG = 0
	goto Z
bs:
	hB = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hB
	hC = b + 140
	hD = 340
	if hB == 0 {
		c8 = aU
		c9 = hC
		da = hD
		goto B
	}
	G = hC
	H = hD
	I = bn
	goto c
ab:
	h = 0
	i = c
	j = d
	k = hA
	goto a
ac:
	cZ = 341
	bQ = 0
	hc = -1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	he = hd + hc
	if uint32(hd) <= uint32(he) {
		goto bt
	}
	lk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(lk+he<<2)))
	hf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hf {
		hg = bR
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hf + 1
	ad = bR
bu:
	if ad == 0 {
		h = bQ
		i = c
		j = d
		k = cZ
		goto a
	}
	lm = m.G1
	bS = m.Env.PyObject_Str(m, ad)
	a = m.M
	if bS == 0 {
		aX = bQ
		aY = cZ
		aZ = ad
		goto i
	}
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[168])))
	lo = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	lp = m.G33
	if lo == lp {
		ae = bS
		goto bv
	}
	hh = Fn11948(m, bS, ln)
	a = m.M
	if hh == 0 {
		aX = bQ
		aY = cZ
		aZ = ad
		goto i
	}
	ae = hh
bv:
	hi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hi {
		goto ae
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hj
	if hj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	hk = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	hl = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	hm = 340
	ls = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ho = 25
	hp = 31
	hq = 2
	hr = 7
	bm = Fn11991(m, b+112, 4, ls+lt+33, hn<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hn)>>(uint(hq)%32))&hr|(hl<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hl)>>(uint(hq)%32))&hr))
	a = m.M
	if bm == 0 {
		a0 = bQ
		a1 = hm
		a2 = ae
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hs {
		goto af
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ht
	if ht != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hu {
		goto ag
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hv
	if hv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	lu = m.G16
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	aU = Fn11754(m, lv, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	hx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hx {
		goto ah
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hy
	if hy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ah:
	if aU == 0 {
		hA = hm
		goto ab
	}
	bn = 0
	Fn11795(m, aU, bn, bn, bn)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if hz <= 1073741823 {
		goto bs
	}
	G = b + 140
	H = 340
	I = bn
	goto c
bw:
	h = 0
	i = c
	j = d
	k = 342
	goto a
ai:
	h = 0
	i = f
	j = fb
	k = fc
	goto a
l:
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	aM = m.Env.PySet_New(m, e)
	a = m.M
	if aM != 0 {
		goto bx
	}
	dx = 0
	af = dx
	ag = f
	ah = e
	ai = 345
	aj = g
	ak = dx
	goto e
bk:
	ck = m.T0[cf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	if ck != 0 {
		c = ck
		E = q
		goto bm
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto l
	}
	iS = m.G15
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = Fn11784(m, du, iT)
	a = m.M
	if iU != 0 {
		goto by
	}
	fb = d
	fc = 324
	goto ai
R:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dt + 1
	bu = cj
	goto S
bl:
	if dq <= q {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ds {
		bu = ci
		goto S
	}
	dt = ds
	cj = ci
	goto R
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bx:
	l = m.Env.PySequence_List(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	if l == 0 {
		fb = aM
		fc = 345
		goto ai
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	dA = 0
	iV = m.Env.PyList_Sort(m, l)
	a = m.M
	if !(dA <= iV) {
		af = dA
		ag = f
		ah = e
		ai = 345
		aj = g
		ak = 0
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	iW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iW == bv {
		aP = bv
		aQ = bv
		goto m
	}
	dD = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[164])))
	cl = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[169])))
	iY = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, iX, cl, iY)
	a = m.M
	if a4 == 0 {
		goto bz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dE {
		K = a4
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dE + 1
	K = a4
am:
	i2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i3 = m.G32
	if i2 == i3 {
		goto bA
	}
	aN = 0
	a5 = K
	dL = -2147483647
	dM = cg
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	i4 = Fn11754(m, a5, dM, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i4
	if aN == 0 {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
an:
	ao = 349
	co = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C == co {
		goto ao
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i5 = m.G11
	if dR == i5 {
		goto bC
	}
	i6 = m.G13
	if dR != i6 {
		goto bD
	}
bC:
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if dS <= 1073741823 {
		goto bE
	}
	bA = 0
	a6 = 0
	n = C
D:
	dY = 0
	o = dY
	L = bA
	p = dY
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if a6 != 0 {
		goto bF
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ja = m.G11
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i9 != ja {
		goto bG
	}
	if dZ <= L {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(jb+L<<2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if d0 < 1073741824 {
		cs = cq
		d2 = d0
		goto ap
	}
	bB = cq
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	r = bB
	bC = L + 1
bH:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jf = m.G13
	if d6 == jf {
		goto bI
	}
	jg = m.G11
	if d6 != jg {
		goto bJ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d7 != 2 {
		a7 = d7
		goto ar
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d9 {
		ea = d8
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d9 + 1
	jh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ea = jh
bK:
	cv = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eb + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cy = cu
as:
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	N = cy
F:
	if o == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto H
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto H
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ev
	ew = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[164])))
	cB = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[170])))
	ju = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cB, ju)
	a = m.M
	if a8 == ev {
		goto bM
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ex {
		O = a8
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ex + 1
	O = a8
au:
	jy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jz = m.G32
	if jy == jz {
		goto bN
	}
	eE = 0
	a9 = O
	eF = cg
	eG = -2147483646
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	jA = Fn11754(m, a9, eF, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jA
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bF == 0 {
		goto I
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eJ {
		goto av
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eK
	if eK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
av:
	eL = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ba == eL {
		goto aw
	}
	jB = m.Env.PyList_Extend(m, an, ba)
	a = m.M
	if jB == -1 {
		goto aw
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eM {
		o = N
		L = bC
		p = aO
		goto E
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eN
	if eN != 0 {
		o = N
		L = bC
		p = aO
		goto E
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	o = N
	L = bC
	p = aO
	goto E
ax:
	fa = 0
	af = fa
	ag = f
	ah = l
	ai = 349
	aj = g
	ak = fa
	goto e
ao:
	af = co
	ag = f
	ah = l
	ai = ao
	aj = g
	ak = 0
	goto e
ay:
	c0 = o
	c1 = f
	c2 = ap
	c3 = l
	c4 = 349
	c5 = p
	c6 = n
	goto Y
az:
	x = N
	y = f
	z = l
	J = 350
	A = g
	B = aO
	s = 0
	t = n
	goto b
aw:
	x = N
	y = f
	z = l
	J = 350
	A = g
	B = aO
	s = eL
	t = n
	goto b
m:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eQ
	eR = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[164])))
	cD = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[171])))
	jG = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, jF, cD, jG)
	a = m.M
	if bb == eQ {
		goto bP
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eS {
		D = bb
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eS + 1
	D = bb
aA:
	cE = m.Env.PyNumber_Add(m, an, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	if cE != 0 {
		goto bQ
	}
	eV = 0
	S = aP
	T = f
	U = D
	V = l
	W = 352
	X = aQ
	Y = eV
	Z = eV
	goto g
bz:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto bR
	}
	iZ = m.G20
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, dF, i0)
	a = m.M
	if i1 == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dG = Fn11768(m, cl)
	a = m.M
	if dG == 0 {
		goto ax
	}
	K = dG
	goto am
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dI + 1
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dJ {
		goto aB
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	if dK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	aN = cn
	a5 = cm
	dL = 2
	dM = b + 112
	goto bB
aC:
	if 1073741823 < cp {
		bA = bx
		a6 = by
		n = bz
		goto D
	}
	dX = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		bA = bx
		a6 = by
		n = bz
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bA = bx
	a6 = by
	n = bz
	goto D
bD:
	bw = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if bw == 0 {
		goto ao
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(i7)+112))
	if dV != 0 {
		goto bU
	}
	dW = 0
	x = co
	y = f
	z = l
	J = ao
	A = g
	B = dW
	s = dW
	t = bw
	goto b
bE:
	dT = dS + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	dU = 0
	cp = dT
	bx = dU
	by = dU
	bz = C
	goto aC
bU:
	i8 = *(*int32)(unsafe.Add(a, uint32(C)))
	cp = i8
	bx = -1
	by = dV
	bz = bw
	goto aC
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	eO = m.G1
	if ap != 0 {
		goto bW
	}
	eP = 29040
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eO + eP
	jC = m.G34
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, eO+55209, b+32)
	a = m.M
	goto ay
n:
	d4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d4 {
		aP = o
		aQ = p
		goto m
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d5
	if d5 != 0 {
		aP = o
		aQ = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aP = o
	aQ = p
	goto m
bF:
	ct = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	if ct != 0 {
		r = ct
		bC = L
		goto bH
	}
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto n
	}
	jc = m.G15
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = Fn11784(m, d3, jd)
	a = m.M
	if je != 0 {
		goto bY
	}
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(cs))) = d2 + 1
	bB = cs
	goto aq
bG:
	if dZ <= L {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n+16+L<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d1 {
		bB = cr
		goto aq
	}
	cs = cr
	d2 = d1
	goto ap
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
bJ:
	u = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if u != 0 {
		goto bZ
	}
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
b0:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ef + 1
b1:
	cx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	eg = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eg {
		cy = bD
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eg + 1
	cy = bD
	goto as
ar:
	if a7 < 3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ji = m.G1
	jj = m.G34
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, ji+106128, b)
	a = m.M
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
bI:
	ec = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ec == 2 {
		goto b0
	}
	a7 = ec
	goto ar
b2:
	cw = 0
	if a7 < cw {
		x = o
		y = f
		z = l
		J = ao
		A = g
		B = p
		s = cw
		t = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	ed = m.G1
	if a7 == 1 {
		goto b3
	}
	ee = 29040
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed + ee
	jm = m.G34
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, ed+55209, b+16)
	a = m.M
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = cw
	t = n
	goto b
b3:
	ee = 106664
	goto b4
bZ:
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto aD
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	jp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(jp)+112))
	ap = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ap == cz {
		em = cz
		goto b5
	}
	el = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	if el != 0 {
		goto b6
	}
	em = 1
b5:
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < en {
		goto aE
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eo
	if eo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	jq = Fn12022(m)
	a = m.M
	if jq == 0 {
		goto bV
	}
	goto ay
b6:
	jr = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	js = Fn12023(m, jr, 2)
	a = m.M
	if !(0 <= js) {
		S = o
		T = f
		U = ap
		V = l
		W = 349
		X = p
		Y = u
		Z = n
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		N = ap
		goto F
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		N = ap
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	N = ap
	goto F
bM:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto b7
	}
	jv = m.G20
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, ey, jw)
	a = m.M
	if jx == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	ez = Fn11768(m, cB)
	a = m.M
	if ez == 0 {
		goto az
	}
	O = ez
	goto au
bN:
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	cC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eA + 1
b8:
	eB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eB + 1
b9:
	eC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	eE = bE
	a9 = cC
	eF = b + 112
	eG = 3
	goto bO
bW:
	eP = 106664
	goto bX
J:
	af = aP
	ag = f
	ah = l
	ai = 352
	aj = g
	ak = aQ
	goto e
bP:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto ca
	}
	jH = m.G20
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, eT, jI)
	a = m.M
	if jJ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	eU = Fn11768(m, cD)
	a = m.M
	if eU == 0 {
		goto J
	}
	D = eU
	goto aA
bQ:
	jK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jL = m.G32
	if jK == jL {
		goto cb
	}
	bc = D
	e0 = 0
	e1 = -2147483647
	e2 = cg
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	e3 = Fn11754(m, bc, e2, e1)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bH == 0 {
		goto K
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e4 {
		goto K
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = e5
	if e5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aH:
	if e3 != 0 {
		b4 = aP
		b5 = e3
		b6 = f
		b7 = l
		b8 = g
		b9 = aQ
		goto P
	}
	goto J
cb:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bG
	cF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eW {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eW + 1
cd:
	eX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eX {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = eX + 1
ce:
	eY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aI:
	bc = cF
	e0 = bG
	e1 = 2
	e2 = b + 112
	goto cc
bn:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto aJ
	}
	jO = m.G20
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, fh, jP)
	a = m.M
	if jQ != 0 {
		goto cf
	}
	G = b + 140
	H = 325
	I = 0
	goto c
aJ:
	cI = Fn11768(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cI
	if cI != 0 {
		be = cI
		goto bp
	}
	h = 0
	i = c
	j = d
	k = 325
	goto a
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bq:
	fj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fj {
		goto aK
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fk
	if fk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aK:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fl
	if fi == fl {
		goto cg
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fm != 0 {
		goto ch
	}
	bf = 0
ci:
	fA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fA <= bf {
		goto aL
	}
	if bf <= fA>>1 {
		goto aL
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fB + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j1+bf<<2))) = c
	f = c
	q = E
	goto d
cg:
	kd = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[172])))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if fJ == 0 {
		goto ck
	}
	kf = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, c, fI)
	a = m.M
	as = kf
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	cO = 330
	if as == 0 {
		h = cJ
		i = c
		j = d
		k = cO
		goto a
	}
	kh = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[173])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fL == 0 {
		goto cm
	}
	kj = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, c, fK)
	a = m.M
	at = kj
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	if at == 0 {
		h = cJ
		i = c
		j = d
		k = cO
		goto a
	}
	bK = 0
	fM = Fn11990(m, as, at)
	a = m.M
	if fM < bK {
		h = bK
		i = c
		j = d
		k = cO
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fN {
		goto aM
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fO
	if fO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fR
	if fM == fR {
		goto co
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fS == 0 {
		goto aO
	}
	kl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(kl+fS<<2+-4)))
	fT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fT {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fT + 1
cp:
	km = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	kn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fV == 0 {
		goto cq
	}
	ko = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, Q, fU)
	a = m.M
	au = ko
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	cP = 331
	if au == 0 {
		h = bK
		i = c
		j = d
		k = cP
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fW {
		goto aP
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fX
	if fX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	kq = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[174])))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if fZ == 0 {
		goto cs
	}
	ks = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, c, fY)
	a = m.M
	av = ks
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	if av == 0 {
		h = bK
		i = c
		j = d
		k = cP
		goto a
	}
	f0 = 0
	f1 = Fn11968(m, au, av)
	a = m.M
	if f1 < f0 {
		h = f0
		i = c
		j = d
		k = cP
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f2 {
		goto aQ
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f3
	if f3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f4 {
		goto aR
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f5
	if f5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f6
	if f1 == f6 {
		goto aO
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	ku = m.G1
	bh = 333
	bL = m.Env.PyObject_Str(m, c)
	a = m.M
	if bL == ab {
		h = ab
		i = c
		j = d
		k = bh
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[168])))
	kw = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	kx = m.G33
	if kw == kx {
		w = bL
		goto cu
	}
	f7 = Fn11948(m, bL, kv)
	a = m.M
	if f7 == 0 {
		h = ab
		i = c
		j = d
		k = bh
		goto a
	}
	w = f7
cu:
	f8 = -1
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = f9 + f8
	if uint32(f9) <= uint32(ga) {
		goto cv
	}
	ky = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(ky+ga<<2)))
	gb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gb {
		gc = bM
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gb + 1
	aw = bM
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	if aw == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	kA = m.G1
	bN = m.Env.PyObject_Str(m, aw)
	a = m.M
	if bN == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[168])))
	kC = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	kD = m.G33
	if kC == kD {
		ac = bN
		goto cx
	}
	gd = Fn11948(m, bN, kB)
	a = m.M
	if gd == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	ac = gd
cx:
	ge = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ge {
		goto aT
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gf
	if gf != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aT:
	gg = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	gh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	kG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	gj = 25
	gk = 31
	gl = 2
	gm = 7
	aS = Fn11991(m, b+112, 4, kG+kH+33, gi<<(uint(gj)%32)>>(uint(gk)%32)+int32(uint32(gi)>>(uint(gl)%32))&gm|(gh<<(uint(gj)%32)>>(uint(gk)%32)+int32(uint32(gh)>>(uint(gl)%32))&gm))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	gn = 332
	if aS != 0 {
		goto cy
	}
	S = ab
	T = c
	U = d
	V = e
	W = gn
	X = 0
	Y = w
	Z = ac
	goto g
aL:
	kc = m.Env.PyList_Append(m, e, c)
	a = m.M
	if kc != -1 {
		f = c
		q = E
		goto d
	}
	h = 0
	i = c
	j = d
	k = 329
	goto a
cz:
	j2 = m.G1
	cM = 328
	aR = 0
	bI = m.Env.PyObject_Str(m, c)
	a = m.M
	if bI == aR {
		h = aR
		i = c
		j = d
		k = cM
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[168])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	j5 = m.G33
	if j4 == j5 {
		v = bI
		goto cA
	}
	fC = Fn11948(m, bI, j3)
	a = m.M
	if fC == 0 {
		h = aR
		i = c
		j = d
		k = cM
		goto a
	}
	v = fC
cA:
	fD = -1
	fE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fF = fE + fD
	if uint32(fE) <= uint32(fF) {
		goto cB
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(j6+fF<<2)))
	fG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fG {
		fH = bJ
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fG + 1
	ar = bJ
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	if ar == 0 {
		aX = aR
		aY = cM
		aZ = v
		goto i
	}
	j8 = m.G1
	bg = m.Env.PyObject_Str(m, ar)
	a = m.M
	if bg != 0 {
		goto cD
	}
	G = b + 132
	H = 328
	I = v
	goto c
ch:
	jR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(jR+fm<<2+-4)))
	fn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fn {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fn + 1
cE:
	jS = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	jT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if fp == 0 {
		goto cF
	}
	jU = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, P, fo)
	a = m.M
	aa = jU
cG:
	cK = 326
	cL = 0
	if aa == cL {
		h = cL
		i = c
		j = d
		k = cK
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto aV
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	jW = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[174])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if ft == 0 {
		goto cH
	}
	jY = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, c, fs)
	a = m.M
	aq = jY
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	if aq == 0 {
		a0 = cL
		a1 = cK
		a2 = aa
		goto h
	}
	fu = 0
	fv = Fn11968(m, aa, aq)
	a = m.M
	if fv < fu {
		a0 = fu
		a1 = cK
		a2 = aa
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fw {
		goto aW
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	if fx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aW:
	fy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fy {
		goto aX
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fz
	if fz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if fv != 0 {
		goto cz
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = j0
	goto ci
cF:
	jV = m.Env.PyObject_GetAttr(m, P, fo)
	a = m.M
	aa = jV
	goto cG
cH:
	jZ = m.Env.PyObject_GetAttr(m, c, fs)
	a = m.M
	aq = jZ
	goto cI
aU:
	ar = fH
	goto cC
cB:
	j7 = Fn12025(m, e, fD)
	a = m.M
	fH = j7
	goto aU
cD:
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[168])))
	ka = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	kb = m.G33
	if ka == kb {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
		aF = bg
		goto T
	}
	cN = Fn11948(m, bg, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	if cN != 0 {
		aF = cN
		goto T
	}
	aX = aR
	aY = 328
	aZ = v
	goto i
ck:
	kg = m.Env.PyObject_GetAttr(m, c, fI)
	a = m.M
	as = kg
	goto cl
cm:
	kk = m.Env.PyObject_GetAttr(m, c, fK)
	a = m.M
	at = kk
	goto cn
co:
	gV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gV != 0 {
		goto cJ
	}
	bk = 0
cK:
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if g9 <= bk {
		goto aY
	}
	if bk <= g9>>1 {
		goto aY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk + 1
	le = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(le+bk<<2))) = c
	f = c
	q = E
	goto d
aO:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	cR = kK
cM:
	ax = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ax == 0 {
		goto cN
	}
	kL = m.G5
	if ax != kL {
		goto cO
	}
cN:
	gA = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if gA != 0 {
		cR = gA
		goto cM
	}
	cS = 0
	ay = cS
	az = cS
	aA = cS
cP:
	kN = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[175])))
	kO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gE == 0 {
		goto cQ
	}
	kP = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, c, gD)
	a = m.M
	F = kP
cR:
	if F == 0 {
		goto aZ
	}
	gF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gF <= bO {
		goto a0
	}
	if bO <= gF>>1 {
		goto a0
	}
	gG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gG {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gG + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bO + 1
	kR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(kR+bO<<2))) = F
cT:
	gH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gH {
		goto a1
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gI
	if gI != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a1:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gJ
	if aA == gJ {
		goto L
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gK {
		goto L
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gL
	if gL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
L:
	if ay == 0 {
		goto M
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gM {
		goto M
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gN
	if gN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	if az == 0 {
		f = c
		q = E
		goto d
	}
	gO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gO {
		f = c
		q = E
		goto d
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gP
	if gP != 0 {
		f = c
		q = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	f = c
	q = E
	goto d
cq:
	kp = m.Env.PyObject_GetAttr(m, Q, fU)
	a = m.M
	au = kp
	goto cr
cs:
	kt = m.Env.PyObject_GetAttr(m, c, fY)
	a = m.M
	av = kt
	goto ct
aS:
	aw = gc
	goto cw
cv:
	kz = Fn12025(m, e, f8)
	a = m.M
	gc = kz
	goto aS
cy:
	gp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gp {
		goto a2
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gq
	if gq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto a3
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	kI = m.G16
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	aT = Fn11754(m, kJ, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	gt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gt {
		goto a4
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gu
	if gu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a4:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gv
	if aT == gv {
		h = cQ
		i = c
		j = d
		k = gn
		goto a
	}
	bi = 0
	Fn11795(m, aT, bi, bi, bi)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if !(gw <= 1073741823) {
		G = b + 136
		H = 332
		I = bi
		goto c
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gx
	gy = b + 136
	gz = 332
	if gx == 0 {
		c8 = aT
		c9 = gy
		da = gz
		goto B
	}
	G = gy
	H = gz
	I = bi
	goto c
cO:
	gB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gB {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gB + 1
cU:
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gC + 1
cV:
	kM = m.Env.PyException_GetTraceback(m, ax)
	a = m.M
	ay = ax
	az = kM
	aA = cT
	goto cP
cQ:
	kQ = m.Env.PyObject_GetAttr(m, c, gD)
	a = m.M
	F = kQ
	goto cR
aZ:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11720(m, kT)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	Fn11720(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn11961(m, bj, kV)
	a = m.M
	if kW != 0 {
		goto cW
	}
	hE = 335
	goto aa
a0:
	kS = m.Env.PyList_Append(m, e, F)
	a = m.M
	if kS == -1 {
		goto aZ
	}
	goto cT
cW:
	cU = m.G1
	Fn11761(m, cU+24928, 335, cU+1278)
	a = m.M
	Fn11960(m, bj, b+136, b+132, b+140)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[176])))
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if gR == 0 {
		goto cX
	}
	kY = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, c, gQ)
	a = m.M
	aB = kY
cY:
	gS = 337
	if aB == 0 {
		hE = gS
		goto aa
	}
	k0 = Fn12018(m, e, aB)
	a = m.M
	if k0 == -1 {
		hF = gS
		hG = aB
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gT {
		goto a5
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gU
	if gU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a5:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11720(m, k1)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cV
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11720(m, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn11720(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cV
	Fn11955(m, bj, aA, ay, az)
	a = m.M
	f = c
	q = E
	goto d
cX:
	kZ = m.Env.PyObject_GetAttr(m, c, gQ)
	a = m.M
	aB = kZ
	goto cY
aY:
	lj = m.Env.PyList_Append(m, g, c)
	a = m.M
	if lj != -1 {
		f = c
		q = E
		goto d
	}
	goto bw
cZ:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hb
	lf = m.G1
	bl = m.Env.PyObject_Str(m, c)
	a = m.M
	if bl != 0 {
		goto c0
	}
	G = b + 136
	H = 341
	I = hb
	goto c
cJ:
	k4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k4+gV<<2+-4)))
	gW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gW {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gW + 1
c1:
	k5 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	k6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gY == 0 {
		goto c2
	}
	k7 = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, R, gX)
	a = m.M
	aC = k7
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	cW = 339
	cX = 0
	if aC == cX {
		h = cX
		i = c
		j = d
		k = cW
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gZ {
		goto a6
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g0
	if g0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a6:
	k9 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[174])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if g2 == 0 {
		goto c4
	}
	lb = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, c, g1)
	a = m.M
	aD = lb
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	if aD == 0 {
		h = cX
		i = c
		j = d
		k = cW
		goto a
	}
	g3 = 0
	g4 = Fn11968(m, aC, aD)
	a = m.M
	if g4 < g3 {
		h = g3
		i = c
		j = d
		k = cW
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g5 {
		goto a7
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g7 {
		goto a8
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g8
	if g8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if g4 != 0 {
		goto cZ
	}
	ld = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = ld
	goto cK
c2:
	k8 = m.Env.PyObject_GetAttr(m, R, gX)
	a = m.M
	aC = k8
	goto c3
c4:
	lc = m.Env.PyObject_GetAttr(m, c, g1)
	a = m.M
	aD = lc
	goto c5
c0:
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[168])))
	lh = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	li = m.G33
	if lh == li {
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = bl
		aE = bl
		goto ac
	}
	cY = Fn11948(m, bl, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cY
	if cY != 0 {
		aE = cY
		goto ac
	}
	hA = 341
	goto ab
ad:
	ad = hg
	goto bu
bt:
	ll = Fn12025(m, g, hc)
	a = m.M
	hg = ll
	goto ad
br:
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h0
	h1 = b + 140
	h2 = 327
	if h0 != 0 {
		G = h1
		H = h2
		I = bo
		goto c
	}
	c8 = aW
	c9 = h1
	da = h2
	goto B
}
