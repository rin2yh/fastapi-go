//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p19"
	"unsafe"
)

func Fn553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn555(m, a+106, l0, l1, l2)
	return b
}
func Fn1517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 70781
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY + 99017
	hb = m.G26
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, aY+98397, c)
	a = m.M
f:
	gZ = m.G1
	Fn1421(m, gZ+70750, 365, gZ+2539)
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
	Fn1421(m, gD+70750, f, gD+2539)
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
	Fn1421(m, bX+70750, 367, bX+2539)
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
	g7 = Fn1462(m, l3, l1+l2<<2, c+56, c+52, l2, bn, g6+70781)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aW + 70781
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aW + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW + 99017
	g8 = m.G26
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, aW+98397, c+32)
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
	Fn1421(m, gO+70750, aA, gO+2539)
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
	cd = Fn1491(m, v, am)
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
		hy = Fn1503(m, q, D)
		a = m.M
		i = hy
		goto ac
	}
bQ:
	hz = Fn1504(m, q, D)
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
	hD = m.G15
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
	cC = Fn1480(m, hN)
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
	hR = m.G33
	if x == hR {
		goto ai
	}
	hS = m.G34
	if x == hS {
		goto ai
	}
	hT = m.G5
	if x != hT {
		goto ca
	}
ai:
	hU = m.G33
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
		h5 = Fn1503(m, r, E)
		a = m.M
		j = h5
		goto ak
	}
ce:
	h6 = Fn1504(m, r, E)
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
	ia = m.G15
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
	c9 = Fn1480(m, il)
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
	io = m.G8
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, de, ip)
	a = m.M
	if iq == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	df = Fn1427(m, bu)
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
	U = Fn1428(m, aI, dp, do)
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
	iy = m.G15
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
		iN = Fn1503(m, s, F)
		a = m.M
		G = iN
		goto ay
	}
cM:
	iO = Fn1504(m, s, F)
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
	iY = m.G33
	if A == iY {
		goto aH
	}
	iZ = m.G34
	if A == iZ {
		goto aH
	}
	i0 = m.G5
	if A != i0 {
		goto c1
	}
aH:
	i1 = m.G33
	eg = base.B2i32(A == i1)
	goto aE
aD:
	t = d0
	goto cS
cR:
	iV = Fn1471(m, d, dW)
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
	i9 = Fn1519(m, d)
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
	ev = Fn1478(m, B, ao)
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
		js = Fn1503(m, u, I)
		a = m.M
		k = js
		goto aR
	}
dk:
	jt = Fn1504(m, u, I)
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
	jx = m.G15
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
	eU = Fn1480(m, jH)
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
	jK = m.G8
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, eZ, jL)
	a = m.M
	if jM == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	e0 = Fn1427(m, bA)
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
	fb = Fn1428(m, aO, fa, e9)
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
	j0 = m.G11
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
	j7 = m.G12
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
	j3 = m.G11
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
	kj = m.G33
	if o == kj {
		goto a4
	}
	kk = m.G34
	if o == kk {
		goto a4
	}
	kl = m.G5
	if o != kl {
		goto dT
	}
a4:
	km = m.G33
	fI = base.B2i32(o == km)
dU:
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[14])))
	C = Fn1418(m, ko)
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
	as = Fn1428(m, aP, fS, fR)
	a = m.M
	Fn1407(m, bI)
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
	be = Fn1479(m, as, o, fV)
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
	ky = Fn1519(m, d)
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
	kG = m.G11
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
	kN = m.G12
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
	kJ = m.G11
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
	kX = m.G33
	if l == kX {
		goto bb
	}
	kY = m.G34
	if l == kY {
		goto bb
	}
	kZ = m.G5
	if l != kZ {
		goto eh
	}
bb:
	k0 = m.G33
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
func Fn3748(m *base.Module, l0 int32) int32 {
	a := m.M
	var sh, b, si, fX, sj, sk, sl, fY, fZ, d0, ev, f0, f1, f2, f3, f4 int32
	var f5, ew, sm, sn, so, sp, ex, f6, ey, f7, sq, f8, ez, sr, f9, ss int32
	var ga, gb, gc, gd, ge, gf, gg, eA, af, cI, gh, gi, eB, st, su, bV int32
	var d1, bl, sv, sw, gj, gk, sx, gl, gm, eC, cJ, sy, sz, eD, d2, eE int32
	var eF, d3, d4, eG, eH, d5, eI, sA, sB, gn, gp, d6, sC, d7, gq, gr int32
	var sD, gs, gt, eJ, d8, gu, sE, gv, gw, eK, eL, gx, gy, gz, gA, gB int32
	var eM, eN, eO, sF, sG, sH, gC, sI, gD, sJ, gE, sK, gF, sL, cK, cL int32
	var gG, gH, gI, gJ, gK, sM, gL, sN, sO, sP, gM, cM, gN, gO, gP, gQ int32
	var sQ, sR, gR, sS, sT, eP, sU, gS, sV, sW, sX, eQ, sY, sZ, s0, s1 int32
	var eR, s2, s3, gT, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, d9, te int32
	var tf, bW, gU, tg, th, ti, gV, gW, ea, tj, tk, bX, gX, tl, tm, tn int32
	var gY, gZ, g0, to, g1, tp, bm, g2, tq, g3, bY, g4, tr, ts, tt, g5 int32
	var g6, g7, g8, tu, g9, eS, bn, ha, tv, hb, bZ, hc, tw, tx, ty, hd int32
	var he, hf, hg, eT, tz, tA, tB, ay, hh, hi, eb, hj, b0, hk, tC, tD int32
	var tE, hl, hm, b1, hn, tF, tG, tH, ho, hp, hq, hr, hs, tI, ht, tJ int32
	var bo, hu, tK, hv, b2, hw, tL, tM, tN, hx, hy, hz, hA, hB, tO, ec int32
	var tP, bp, hC, tQ, hD, b3, hE, tR, tS, tT, hF, hG, hH, hI, bq, tU int32
	var tV, tW, tX, tY, tZ, b4, b5, t0, t1, t2, t3, t4, eU, hJ, b6, t5 int32
	var t6, t7, hK, hL, hM, hN, hO, eV, t8, t9, ua, az, hP, hQ, ed, hR int32
	var b7, hS, ub, uc, ud, hT, hU, b8, hV, ue, uf, ug, hW, hX, hY, hZ int32
	var h0, uh, ee, ui, br, h1, uj, h2, b9, h3, uk, ul, um, h4, h5, h6 int32
	var h7, ef, un, uo, up, uq, ai, eW, h8, h9, ca, ia, cb, ib, ur, us int32
	var ut, ic, id, cc, ie, uu, uv, uw, ig, ih, cd, ii, ux, uy, uz, ij int32
	var ik, il, im, ce, uA, uB, uC, uD, uE, uF, O, cN, in, io, ip, iq int32
	var aA, ir, cf, is, uG, uH, uI, it, iu, cg, iv, uJ, uK, uL, iw, ix int32
	var ch, iy, uM, uN, uO, iz, iA, ci, iB, uP, uQ, uR, iC, iD, cj, iE int32
	var uS, uT, uU, iF, iG, iH, iI, iJ, uV, iK, uW, bs, iL, uX, iM, ck int32
	var iN, uY, uZ, u0, iO, iP, iQ, iR, iS, u1, iT, u2, bt, iU, u3, iV int32
	var cl, iW, u4, u5, u6, iX, iY, iZ, i0, i1, u7, i2, u8, bu, i3, u9 int32
	var i4, cm, i5, va, vb, vc, i6, i7, i8, i9, ja, vd, jb, ve, bv, jc int32
	var vf, vg, cn, jd, je, vh, vi, vj, jf, jg, jh, ji, jj, vk, jk, vl int32
	var bw, jl, vm, jm, co, jn, vn, vo, vp, jo, jp, jq, jr, js, vq, jt int32
	var vr, bx, ju, vs, jv, cp, jw, vt, vu, vv, jx, jy, jz, jA, jB, vw int32
	var jC, vx, by, jD, vy, vz, cq, jE, jF, vA, vB, vC, jG, jH, jI, jJ int32
	var jK, vD, jL, vE, bz, jM, vF, jN, cr, jO, vG, vH, vI, jP, jQ, jR int32
	var jS, jT, vJ, jU, vK, bA, jV, vL, jW, cs, jX, vM, vN, vO, jY, jZ int32
	var j0, j1, j2, vP, j3, vQ, bB, j4, vR, j5, ct, j6, vS, vT, vU, j7 int32
	var j8, j9, ka, kb, vV, kc, vW, bC, kd, vX, ke, cu, kf, vY, vZ, v0 int32
	var kg, kh, ki, kj, kk, v1, cv, v2, bD, kl, v3, km, cw, kn, v4, v5 int32
	var v6, ko, kp, kq, kr, v7, v8, cx, ks, kt, v9, wa, wb, ku, kv, wc int32
	var wd, cy, kw, kx, we, wf, wg, ky, kz, aa, kA, cO, kB, wh, wi, wj int32
	var kC, kD, wk, wl, wm, kE, kF, wn, wo, wp, eX, kG, wq, wr, ws, cP int32
	var wt, wu, wv, ww, aJ, wx, wy, eY, kH, cQ, eZ, kI, wz, wA, wB, kJ int32
	var kK, wC, wD, cz, V, kL, kM, kN, eg, Q, kO, kP, kQ, ab, kR, kS int32
	var kT, wE, W, wF, wG, kU, kV, ap, e0, kW, wH, wI, wJ, kX, wK, wL int32
	var wM, cR, wN, wO, wP, wQ, aK, wR, cS, wS, wT, wU, kY, wV, wW, kZ int32
	var k0, k1, k2, wX, wY, bE, wZ, k3, w0, w1, w2, k4, k5, k6, k7, k8 int32
	var k9, la, lb, H, k, lc, N, w3, w4, w5, w6, ld, w7, w8, w9, xa int32
	var le, xb, xc, xd, xe, lf, xf, xg, xh, xi, lg, xj, xk, xl, xm, lh int32
	var xn, xo, xp, xq, li, xr, xs, xt, xu, lj, xv, xw, xx, xy, lk, xz int32
	var xA, xB, xC, ll, xD, xE, xF, xG, lm, xH, xI, xJ, xK, ln, xL, xM int32
	var xN, xO, lo, xP, xQ, xR, xS, lp, xT, xU, xV, xW, lq, xX, xY, xZ int32
	var x0, lr, x1, x2, x3, x4, ls, x5, x6, x7, x8, lt, x9, ya, yb, yc int32
	var lu, yd, ye, yf, yg, lv, yh, yi, yj, yk, lw, yl, ym, yn, yo, lx int32
	var ly, yp, yq, yr, lz, lA, aq, lB, e1, lC, ys, yt, yu, e2, lD, yv int32
	var yw, yx, cT, yy, yz, yA, yB, a4, yC, cU, lE, lF, yD, yE, yF, lG int32
	var lH, lI, e3, yG, lJ, yH, c, ar, lK, lL, lM, yI, yJ, yK, lN, lO int32
	var yL, yM, yN, lP, lQ, yO, yP, yQ, lR, lS, yR, yS, yT, yU, yV, yW int32
	var lT, yX, yY, lU, lV, lW, lX, yZ, y0, lY, lZ, l1, y1, y2, l2, l3 int32
	var y3, y4, y5, l4, y6, y7, y8, y9, l5, e4, cV, aL, e5, l6, za, zb int32
	var zc, cW, zd, ze, zf, zg, bF, zh, cX, e6, zi, zj, bG, l7, l8, zk int32
	var zl, zm, l9, zn, zo, ma, mb, mc, md, eh, a5, me, mf, zp, zq, zr int32
	var cY, zs, zt, zu, zv, bH, zw, cZ, e7, zx, zy, bI, mg, mh, zz, zA int32
	var zB, mi, zC, zD, mj, mk, ml, mm, aM, e8, mn, mo, zE, zF, zG, c0 int32
	var zH, zI, zJ, zK, bJ, zL, c1, e9, zM, zN, bK, mp, mq, mr, zO, zP int32
	var zQ, ms, zR, zS, mt, mu, mv, mw, c2, aN, fa, mx, zT, zU, zV, c3 int32
	var zW, zX, zY, zZ, bL, z0, c4, fb, z1, z2, bM, my, mz, z3, z4, z5 int32
	var mA, z6, z7, mB, mC, mD, mE, fc, aO, fd, mF, z8, z9, Aa, c5, Ab int32
	var Ac, Ad, Ae, aP, Af, c6, Ag, Ah, Ai, mG, Aj, Ak, mH, mI, mJ, mK int32
	var aQ, fe, mL, mM, Al, Am, An, c7, Ao, Ap, Aq, Ar, aR, As, c8, At int32
	var Au, Av, mN, Aw, Ax, mO, mP, mQ, mR, bN, P, mS, mT, Ay, Az, AA int32
	var mU, mV, AB, AC, AD, mW, mX, AE, AF, AG, mY, mZ, AH, AI, AJ, ff int32
	var m0, AK, AL, AM, c9, AN, AO, AP, AQ, ag, AR, ei, AS, AT, m1, m2 int32
	var m3, AU, AV, da, AW, AX, AY, m4, AZ, A0, m5, m6, m7, m8, A, m9 int32
	var R, na, A1, A2, A3, nb, A4, A5, A6, A7, nc, A8, A9, Ba, Bb, nd int32
	var Bc, Bd, Be, Bf, ne, Bg, Bh, Bi, Bj, nf, Bk, Bl, Bm, Bn, fg, Bo int32
	var Bp, Bq, Br, G, ng, nh, Bs, Bt, Bu, ni, nj, Bv, Bw, Bx, nk, nl int32
	var By, Bz, BA, nm, nn, BB, BC, BD, no, np, BE, BF, BG, nq, nr, BH int32
	var BI, BJ, ns, nt, BK, BL, BM, nu, nv, BN, BO, BP, nw, BQ, BR, BS int32
	var db, BT, BU, BV, BW, aB, BX, nx, ny, nz, nA, nB, nC, BY, BZ, B0 int32
	var nD, B1, B2, nE, nF, nG, nH, fh, ac, nI, B3, B4, B5, B6, nJ, B7 int32
	var B8, B9, Ca, nK, Cb, Cc, Cd, Ce, nL, Cf, Cg, Ch, Ci, nM, Cj, Ck int32
	var Cl, Cm, fi, Cn, Co, Cp, Cq, X, nN, nO, Cr, Cs, Ct, nP, nQ, Cu int32
	var Cv, Cw, nR, nS, Cx, Cy, Cz, nT, nU, CA, CB, CC, nV, nW, CD, CE int32
	var CF, nX, nY, CG, CH, CI, nZ, n0, CJ, CK, CL, fj, n1, CM, CN, CO int32
	var dc, CP, CQ, CR, CS, aC, CT, n2, n3, n4, n5, n6, n7, CU, CV, CW int32
	var n8, CX, CY, n9, oa, ob, oc, aS, fk, od, oe, CZ, C0, C1, dd, C2 int32
	var C3, C4, C5, aT, C6, de, C7, C8, C9, of, Da, Db, og, oh, oi, oj int32
	var ok, Dc, Dd, ol, De, aU, Df, om, Dg, Dh, df, fl, cA, on, oo, op int32
	var oq, Di, Dj, Dk, or, os, ot, ou, ov, ow, aj, ox, ej, oy, Dl, Dm int32
	var Dn, oz, oA, Do, Dp, Dq, fm, oB, Dr, Ds, Dt, dg, Du, Dv, Dw, Dx int32
	var a6, Dy, dh, oC, oD, Dz, DA, DB, oE, oF, as, oG, fn, oH, DC, DD int32
	var DE, fo, oI, DF, DG, DH, di, DI, DJ, DK, DL, a7, DM, dj, oJ, oK int32
	var DN, DO, DP, oL, oM, ak, oN, ek, DQ, DR, DS, DT, fp, DU, DV, DW int32
	var DX, ah, oO, oP, DY, DZ, D0, oQ, oR, D1, D2, D3, oS, oT, D4, D5 int32
	var D6, oU, oV, D7, D8, D9, oW, oX, Ea, Eb, Ec, fq, oY, Ed, Ee, Ef int32
	var dk, Eg, Eh, Ei, Ej, aV, Ek, oZ, o0, o1, o2, o3, o4, o5, o6, El int32
	var Em, En, o7, o8, ad, fr, bO, Eo, Ep, Eq, Er, Y, o9, pa, Es, Et int32
	var Eu, pb, pc, Ev, Ew, Ex, pd, pe, Ey, Ez, EA, fs, pf, EB, EC, ED int32
	var dl, EE, EF, EG, EH, aW, EI, pg, ph, pi, pj, pk, pl, pm, pn, EJ int32
	var EK, EL, po, pp, at, pq, ft, pr, EM, EN, EO, fu, ps, EP, EQ, ER int32
	var dm, ES, ET, EU, EV, a8, EW, dn, pt, pu, EX, EY, EZ, pv, pw, aD int32
	var px, py, E0, E1, E2, pz, pA, E3, E4, E5, fv, pB, E6, E7, E8, do int32
	var E9, Fa, Fb, Fc, a9, Fd, dp, pC, pD, Fe, Ff, Fg, pE, pF, al, pG int32
	var el, pH, Fh, Fi, Fj, pI, pJ, Fk, Fl, Fm, fw, pK, Fn, Fo, Fp, dq int32
	var Fq, Fr, Fs, Ft, ba, Fu, dr, pL, pM, Fv, Fw, Fx, pN, pO, aX, pP int32
	var pQ, Fy, Fz, FA, fx, pR, FB, FC, FD, ds, FE, FF, FG, FH, bb, FI int32
	var dt, pS, pT, FJ, FK, FL, pU, pV, au, pW, fy, pX, FM, FN, FO, fz int32
	var pY, FP, FQ, FR, du, FS, FT, FU, FV, bc, FW, dv, pZ, p0, FX, FY int32
	var FZ, p1, p2, ae, fA, p3, F0, F1, F2, F3, Z, p4, dw, p5, F4, F5 int32
	var F6, p6, p7, F7, F8, F9, p8, p9, Ga, Gb, Gc, fB, qa, Gd, Ge, Gf int32
	var dx, Gg, Gh, Gi, Gj, aY, Gk, qb, qc, qd, qe, qf, qg, qh, qi, Gl int32
	var Gm, Gn, qj, qk, av, ql, fC, qm, Go, Gp, Gq, fD, qn, Gr, Gs, Gt int32
	var dy, Gu, Gv, Gw, Gx, bd, Gy, dz, qo, qp, Gz, GA, GB, qq, qr, GC int32
	var GD, aZ, em, aw, qs, qt, GE, GF, GG, qu, GH, GI, GJ, dA, GK, GL int32
	var GM, GN, bP, GO, dB, qv, cB, qw, qx, qy, qz, dC, qA, GP, GQ, GR int32
	var qB, qC, GS, GT, GU, be, fE, GV, GW, cC, GX, cD, qD, qE, cE, qF int32
	var qG, qH, qI, fF, qJ, GY, GZ, G4, qK, qL, G8, G9, cF, Ha, cG, qM int32
	var qN, qO, qP, Hb, Hc, Hd, qQ, qR, ax, qS, fG, qT, He, Hf, Hg, fH int32
	var qU, Hh, Hi, Hj, dD, Hk, Hl, Hm, Hn, bf, Ho, dE, qV, qW, Hp, Hq int32
	var Hr, qX, qY, a0, qZ, q0, Hs, Ht, Hu, fI, q1, Hv, Hw, Hx, dF, Hy int32
	var Hz, HA, HB, bg, HC, dG, q2, q3, HD, HE, HF, q4, q5, am, q6, en int32
	var q7, HG, HH, HI, q8, q9, HJ, HK, HL, fJ, ra, HM, HN, HO, dH, HP int32
	var HQ, HR, HS, a1, HT, HU, fK, rb, dI, rc, rd, HV, HW, HX, re, rf int32
	var aE, rg, rh, HY, HZ, H0, ri, rj, H1, H2, H3, fL, rk, H4, H5, H6 int32
	var dJ, H7, H8, H9, Ia, bh, Ib, dK, rl, rm, Ic, Id, Ie, rn, ro, an int32
	var rp, eo, rq, If, Ig, Ih, rr, rs, Ii, Ij, Ik, fM, rt, Il, Im, In int32
	var dL, Io, Ip, Iq, Ir, bi, Is, dM, ru, rv, It, Iu, Iv, rw, rx, aF int32
	var ry, rz, Iw, Ix, Iy, rA, rB, Iz, IA, IB, fN, rC, IC, ID, IE, dN int32
	var IF, IG, IH, II, bj, IJ, dO, rD, rE, IK, IL, IM, rF, rG, ao, rH int32
	var ep, rI, IN, IO, IP, rJ, rK, IQ, IR, IS, fO, rL, IT, IU, IV, dP int32
	var IW, IX, IY, IZ, bk, I0, dQ, rM, rN, I1, I2, I3, rO, rP, cH, rQ int32
	var rR, I4, I5, I6, rS, rT, w, x, y, z, eq, er, fP, fQ, es, bQ int32
	var aG, aH, aI, rU, a2, bR, dR, B, C, D, rV, dS, rW, rX, E, F int32
	var S, T, U, rY, l, s, t, u, v, rZ, r0, fR, n, o, p, q int32
	var r, r1, r2, dT, dU, dV, dW, g, h, i, j, r3, r4, dX, dY, dZ int32
	var I, J, K, L, r5, r6, bS, bT, bU, et, r7, r8, r9, I7, I8, I9 int32
	var fS, fT, sa, sb, d, e, f, Ja, sc, Jb, Jc, fU, sd, eu, Jd, se int32
	var sf, Je, Jf, Jg, Jh, a3, Ji, Jj, sg, fV, fW int32
	var Jk, Jl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sq, wx, wR, wZ, yC, zh, zw, zL, z0, Af, As, AR, BX, CT, C6, Df
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Dy, DM, Ek, EI, EW, Fd, Fu, FI, FW, Gk, Gy, GO, Ho, HC, HT, Ib
	_, _, _ = Is, IJ, I0
	sh = m.G0
	b = sh - 256
	m.G0 = b
	si = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[18])))
	if fX == 0 {
		goto cm
	}
	if fX != l0 {
		goto cn
	}
	fV = 0
	fW = b
ab:
	m.G0 = fW + 256
	return fV
cm:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fY {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fY + 1
co:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[18]))) = l0
	d0 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[19]))) = d0
	ev = 0
	if d0 != 0 {
		goto cp
	}
	d = b
	e = ev
	f = 1
a:
	Ja = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[18])))
	if sc == 0 {
		goto cq
	}
	Jb = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[19])))
	if e^1|base.B2i32(Jc == 0) != 0 {
		eu = sc
		goto cr
	}
	fU = m.G1
	Fn3770(m, fU+88899, f, fU+3699)
	a = m.M
	sd = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[18])))
	if sd == 0 {
		a3 = d
		goto m
	}
	eu = sd
cr:
	Jd = m.G1
	*(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[18]))) = 0
	se = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < se {
		a3 = d
		goto m
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = sf
	if sf != 0 {
		a3 = d
		goto m
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	a3 = d
m:
	Ji = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[18])))
	if Jj != 0 {
		goto cs
	}
	sg = -1
ct:
	fV = sg
	fW = a3
	goto ab
cn:
	sj = m.G1
	sk = m.G6
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	m.Env.PyErr_SetString(m, sl, sj+98155)
	a = m.M
	fV = -1
	fW = b
	goto ab
cp:
	f0 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < f0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = f0 + 1
cu:
	f1 = m.G1
	f2 = m.Env.PyImport_AddModuleRef(m, f1+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[20]))) = f2
	if f2 == 0 {
		d = b
		e = ev
		f = 1
		goto a
	}
	f3 = m.G1
	f4 = m.Env.PyImport_AddModuleRef(m, f3+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[21]))) = f4
	if f4 == 0 {
		d = b
		e = ev
		f = 1
		goto a
	}
	f5 = 0
	ew = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[18])))
	sn = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[20])))
	so = m.Env.PyObject_SetAttrString(m, sm, ew+79331, sn)
	a = m.M
	if !(f5 <= so) {
		d = b
		e = f5
		f = 1
		goto a
	}
	sp = m.G7
	ex = *(*int32)(unsafe.Add(a, uint32(sp)))
	if ex&-65536 == 51314688 {
		goto cv
	}
	f6 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ex) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ex)>>(uint(f6)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ey + 88904
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ey + 50919
	f7 = b + 48
	sq = m.Env.PyOS_snprintf(m, f7, int32(200), ey+70480, b+f6)
	a = m.M
	f8 = 1
	ez = 0
	sr = m.Env.PyErr_WarnEx(m, ez, f7, f8)
	a = m.M
	if sr < ez {
		d = b
		e = ez
		f = f8
		goto a
	}
cv:
	f9 = 0
	ss = m.G1
	ga = m.Env.PyTuple_New(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[22]))) = ga
	if ga == 0 {
		d = b
		e = f9
		f = 1
		goto a
	}
	gb = 0
	gc = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, gc+99017, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[23]))) = gd
	if gd == 0 {
		d = b
		e = gb
		f = 1
		goto a
	}
	ge = 0
	gf = m.G1
	gg = m.Env.PyUnicode_FromStringAndSize(m, gf+99017, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[24]))) = gg
	if gg == 0 {
		d = b
		e = ge
		f = 1
		goto a
	}
	eA = 0
	af = m.Env.PyBytes_FromStringAndSize(m, eA, int32(7103))
	a = m.M
	if af == eA {
		d = b
		e = eA
		f = 1
		goto a
	}
	cI = af + 16
	gh = 0
	gi = gh
	eB = gh
cw:
	st = m.G1
	su = int32(*(*uint8)(unsafe.Add(a, uint32(st+279648+eB))))
	bV = gi
	d1 = su | 65280
	bl = eB + 1
cx:
	if d1&1 == 0 {
		goto cy
	}
	sv = m.G1
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(sv+279648+bl))))
	*(*uint8)(unsafe.Add(a, uint32(cI+bV))) = uint8(sw)
	gj = 1
	d3 = bV + gj
	d4 = bl + gj
cz:
	if 7103 <= uint32(d3) {
		goto cA
	}
	if d1&512 == 0 {
		gi = d3
		eB = d4
		goto cw
	}
	bV = d3
	d1 = int32(uint32(d1) >> 1)
	bl = d4
	goto cx
cA:
	if d4 != 4813 {
		goto cB
	}
	eG = 0
	eH = eG
	d5 = eG
	eI = eG
cC:
	sA = m.G1
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(sA+278160+d5))))
	gn = sB & 127
	gp = 0
	d6 = m.Env.PyUnicode_DecodeUTF8(m, cI+eH, gn, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d6
	if d6 == gp {
		d7 = d6
		goto ac
	}
	if uint32(eI) < 34 {
		d7 = d6
		goto ac
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d7 = sC
ac:
	if d7 != 0 {
		goto cD
	}
	gq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gq {
		goto ad
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gr
	if gr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ad:
	d = b
	e = 0
	f = 1
	goto a
cy:
	gk = bl + 2
	sx = m.G1
	gl = sx + 279648 + bl
	gm = int32(*(*int8)(unsafe.Add(a, uint32(gl))))
	eC = gm & 255
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(gl+1))))
	if gm <= -1 {
		goto cE
	}
	eD = gk
	d2 = cJ
	eE = eC
ae:
	eF = d2 + 3
	if eF == 0 {
		goto cF
	}
	base.MemoryCopy(m, cI+bV, cI+(bV-(eE+d2))+-3, eF)
cF:
	d3 = eF + bV
	d4 = eD
	goto cz
cE:
	if !(base.I32_extend8_s(cJ) < 0) {
		eD = gk
		d2 = cJ & 31
		eE = cJ<<2&384 + eC
		goto ae
	}
	sy = m.G1
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(sy+279648+bl+2))))
	eD = bl + 3
	d2 = sz
	eE = cJ<<7&16256 + eC
	goto ae
cB:
	I7 = m.G1
	I8 = m.G6
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)))
	m.Env.PyErr_SetString(m, I9, I7+69012)
	a = m.M
	fS = 1
	fT = 0
	sa = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < sa {
		d = b
		e = fT
		f = fS
		goto a
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = sb
	if sb != 0 {
		d = b
		e = fT
		f = fS
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	d = b
	e = fT
	f = fS
	goto a
cG:
	eJ = gs
	d8 = -136
cH:
	gu = m.G1
	sE = int32(*(*uint16)(unsafe.Add(a, uint32(gu+279504+d8+136))))
	gv = sE & 511
	gw = m.Env.PyBytes_FromStringAndSize(m, cI+eJ, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu+908244+d8+1812))) = gw
	if gw != 0 {
		goto cI
	}
	eK = 1
	eL = 0
	gx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gx {
		d = b
		e = eL
		f = eK
		goto a
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gy
	if gy != 0 {
		d = b
		e = eL
		f = eK
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	d = b
	e = eL
	f = eK
	goto a
cD:
	sD = m.G1
	*(*int32)(unsafe.Add(a, uint32(sD+908244+d5+344))) = d7
	gs = eH + gn
	gt = eI + 1
	if gt != 333 {
		eH = gs
		d5 = d5 + 4
		eI = gt
		goto cC
	}
	goto cG
cJ:
	gA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gA {
		goto af
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gB
	if gB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	eM = 344
cK:
	eN = 1
	eO = 0
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF+908244+eM)))
	sH = m.Env.PyObject_Hash(m, sG)
	a = m.M
	if sH == -1 {
		d = b
		e = eO
		f = eN
		goto a
	}
	gC = eM + 4
	if gC != 1812 {
		eM = gC
		goto cK
	}
	sI = m.G1
	gD = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[25]))) = gD
	if gD == 0 {
		d = b
		e = eO
		f = eN
		goto a
	}
	sJ = m.G1
	gE = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[26]))) = gE
	if gE == 0 {
		d = b
		e = eO
		f = eN
		goto a
	}
	sK = m.Env.PyErr_Occurred(m)
	a = m.M
	if sK != 0 {
		goto j
	}
	gF = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gF == 0 {
		goto r
	}
	sL = m.G1
	cK = m.Env.PyUnicode_FromStringAndSize(m, sL+86372, int32(9))
	a = m.M
	if cK == 0 {
		goto r
	}
	cL = m.Env.PyObject_GetItem(m, gF, cK)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gG {
		goto ag
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gH
	if gH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ag:
	if cL == 0 {
		goto r
	}
	gI = m.Env.PyObject_IsTrue(m, cL)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gJ {
		goto ah
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gK
	if gK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ah:
	if gI == -1 {
		goto r
	}
	sM = m.G1
	*(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[27]))) = gI
cL:
	sP = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = sP
	gM = 1
	cM = m.Env.PyTuple_Pack(m, gM, b)
	a = m.M
	if cM == 0 {
		goto cM
	}
	gN = m.G1
	gO = Fn3749(m, 0, gN+743232, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[28]))) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gP {
		gR = gO
		goto cN
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gQ
	if gQ != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cO:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[28])))
	gR = sR
cN:
	if gR != 0 {
		goto ai
	}
cM:
	sS = m.Env.PyErr_Occurred(m)
	a = m.M
	if sS == 0 {
		goto ai
	}
	d = b
	e = gM
	f = 1
	goto a
cI:
	gz = d8 + 4
	if gz != 0 {
		eJ = eJ + gv
		d8 = gz
		goto cH
	}
	goto cJ
j:
	r9 = 1
	d = b
	e = r9
	f = r9
	goto a
r:
	gL = 1
	sN = m.G1
	*(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[27]))) = gL
	sO = m.Env.PyErr_Occurred(m)
	a = m.M
	if sO == 0 {
		goto cL
	}
	d = b
	e = gL
	f = 1
	goto a
ai:
	sT = m.Env.PyErr_Occurred(m)
	a = m.M
	if sT != 0 {
		goto j
	}
	eP = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[28])))
	gS = Fn3749(m, sU, eP+743320, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[29]))) = gS
	if gS != 0 {
		goto cP
	}
	sV = m.Env.PyErr_Occurred(m)
	a = m.M
	if sV != 0 {
		goto j
	}
cP:
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[30])))
	if sX == 0 {
		goto cQ
	}
	eQ = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[18])))
	sZ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[31])))
	s0 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[32])))
	s1 = m.Env.PyObject_SetAttr(m, sY, sZ, s0)
	a = m.M
	if s1 < 0 {
		goto j
	}
cQ:
	eR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eR == 0 {
		goto j
	}
	s2 = m.G1
	s3 = m.Env.PyDict_GetItemString(m, eR, s2+88904)
	a = m.M
	if s3 != 0 {
		goto cR
	}
	gT = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[18])))
	s5 = m.Env.PyDict_SetItemString(m, eR, gT+88904, s4)
	a = m.M
	if s5 < 0 {
		goto j
	}
cR:
	s6 = Fn3750(m)
	a = m.M
	if s6 < 0 {
		goto j
	}
	s7 = Fn3751(m)
	a = m.M
	if s7 < 0 {
		goto j
	}
	s8 = Fn3752(m)
	a = m.M
	if s8 < 0 {
		goto j
	}
	s9 = Fn3753(m)
	a = m.M
	if s9 < 0 {
		goto j
	}
	ta = Fn3754(m)
	a = m.M
	if ta < 0 {
		goto j
	}
	tb = Fn3755(m)
	a = m.M
	if tb < 0 {
		goto j
	}
	tc = Fn3756(m)
	a = m.M
	if tc < 0 {
		goto j
	}
	td = Fn3757(m)
	a = m.M
	if td < 0 {
		goto j
	}
	d9 = 0
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[33])))
	bW = Fn3758(m, tf, d9, d9)
	a = m.M
	if bW == d9 {
		goto j
	}
	gU = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[19])))
	th = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[33])))
	ti = m.Env.PyDict_SetItem(m, tg, th, bW)
	a = m.M
	if 0 <= ti {
		goto cS
	}
	S = bW
	T = 1
	U = d9
i:
	rY = 0
	l = S
	s = T
	t = U
	u = rY
	v = rY
c:
	rZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < rZ {
		goto aj
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = r0
	if r0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	fR = 0
	if u == fR {
		dT = s
		dU = t
		dV = v
		dW = fR
		goto v
	}
	n = s
	o = t
	p = u
	q = v
	r = fR
d:
	r1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r1 {
		dT = n
		dU = o
		dV = q
		dW = r
		goto v
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = r2
	if r2 != 0 {
		dT = n
		dU = o
		dV = q
		dW = r
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	dT = n
	dU = o
	dV = q
	dW = r
v:
	if dV == 0 {
		dX = dT
		dY = dU
		dZ = dW
		goto w
	}
	g = dT
	h = dU
	i = dV
	j = dW
b:
	r3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r3 {
		dX = g
		dY = h
		dZ = j
		goto w
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = r4
	if r4 != 0 {
		dX = g
		dY = h
		dZ = j
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	dX = g
	dY = h
	dZ = j
w:
	if dY == 0 {
		bS = b
		bT = dX
		bU = dZ
		goto x
	}
	I = b
	J = dX
	K = dY
	L = dZ
h:
	r5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < r5 {
		bS = I
		bT = J
		bU = L
		goto x
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = r6
	if r6 != 0 {
		bS = I
		bT = J
		bU = L
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	bS = I
	bT = J
	bU = L
x:
	et = 1
	if bU == 0 {
		d = bS
		e = et
		f = bT
		goto a
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < r7 {
		d = bS
		e = et
		f = bT
		goto a
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = r8
	if r8 != 0 {
		d = bS
		e = et
		f = bT
		goto a
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	d = bS
	e = et
	f = bT
	goto a
cS:
	gV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gV {
		goto ak
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gW
	if gW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ak:
	ea = 0
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[34])))
	bX = Fn3758(m, tk, ea, ea)
	a = m.M
	if bX == 0 {
		d = b
		e = 1
		f = 2
		goto a
	}
	gX = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[19])))
	tm = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[34])))
	tn = m.Env.PyDict_SetItem(m, tl, tm, bX)
	a = m.M
	if !(0 <= tn) {
		S = bX
		T = 2
		U = ea
		goto i
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gY {
		goto al
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gZ
	if gZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
al:
	g0 = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = to
	g1 = 1
	tp = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[36])))
	bm = Fn3758(m, tp, b+48, g1)
	a = m.M
	if bm == 0 {
		d = b
		e = g1
		f = 3
		goto a
	}
	g2 = 3
	tq = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[35])))
	bY = Fn3759(m, bm, g3)
	a = m.M
	if bY == 0 {
		S = bm
		T = g2
		U = ea
		goto i
	}
	g4 = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[19])))
	tt = m.Env.PyDict_SetItem(m, ts, g3, bY)
	a = m.M
	if tt < g4 {
		w = bm
		x = g2
		y = g4
		z = bY
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g5 {
		goto am
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = g6
	if g6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
am:
	g7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g7 {
		goto an
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g8
	if g8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
an:
	tu = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	eS = 1
	bn = Fn3758(m, g9, b+48, eS)
	a = m.M
	if bn != 0 {
		goto cT
	}
	d = b
	e = eS
	f = 4
	goto a
g:
	S = E
	T = F
	U = 0
	goto i
ao:
	n = 114
	o = 0
	p = c
	q = rW
	r = rX
	goto d
p:
	rW = ar
	rX = dS
	goto ao
f:
	rV = 0
	n = B
	o = rV
	p = C
	q = D
	r = rV
	goto d
q:
	B = dR
	C = c
	D = 0
	goto f
ap:
	n = eh
	o = a5
	p = c
	q = me
	r = 0
	goto d
n:
	n = fh
	o = ac
	p = c
	q = bR
	r = 0
	goto d
l:
	n = fh
	o = ac
	p = c
	q = X
	r = a2
	goto d
k:
	rU = 0
	n = aG
	o = rU
	p = aH
	q = rU
	r = aI
	goto d
o:
	n = ek
	o = 0
	p = ak
	q = ah
	r = bQ
	goto d
s:
	g = 384
	h = 0
	i = aD
	j = es
	goto b
y:
	g = 409
	h = 0
	i = aX
	j = fQ
	goto b
z:
	g = 492
	h = 0
	i = a0
	j = fP
	goto b
t:
	g = 509
	h = 0
	i = aE
	j = er
	goto b
u:
	g = 541
	h = 0
	i = aF
	j = eq
	goto b
e:
	l = w
	s = x
	t = y
	u = z
	v = 0
	goto c
cT:
	ha = 4
	tv = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[37])))
	bZ = Fn3759(m, bn, hb)
	a = m.M
	if bZ == 0 {
		E = bn
		F = ha
		goto g
	}
	hc = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[19])))
	ty = m.Env.PyDict_SetItem(m, tx, hb, bZ)
	a = m.M
	if ty < hc {
		w = bn
		x = ha
		y = hc
		z = bZ
		goto e
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hd {
		goto aq
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = he
	if he != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aq:
	hf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hf {
		goto ar
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hg
	if hg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ar:
	eT = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tz
	tA = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tA
	tB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[40])))
	ay = Fn3758(m, tB, b+48, 2)
	a = m.M
	if ay == 0 {
		d = b
		e = eS
		f = 5
		goto a
	}
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[39])))
	eb = 5
	hj = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[38])))
	b0 = Fn3759(m, ay, hj)
	a = m.M
	if b0 == 0 {
		E = ay
		F = eb
		goto g
	}
	hk = 0
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[19])))
	tE = m.Env.PyDict_SetItem(m, tD, hj, b0)
	a = m.M
	if tE < hk {
		w = ay
		x = eb
		y = hk
		z = b0
		goto e
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hl {
		goto as
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hm
	if hm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
as:
	b1 = Fn3759(m, ay, hi)
	a = m.M
	if b1 == 0 {
		E = ay
		F = eb
		goto g
	}
	hn = 0
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[19])))
	tH = m.Env.PyDict_SetItem(m, tG, hi, b1)
	a = m.M
	if tH < hn {
		w = ay
		x = eb
		y = hn
		z = b1
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ho {
		goto at
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hp
	if hp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
at:
	hq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hq {
		goto au
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hr
	if hr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
au:
	hs = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tI
	ht = 1
	tJ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[42])))
	bo = Fn3758(m, tJ, b+48, ht)
	a = m.M
	if bo == 0 {
		d = b
		e = ht
		f = 6
		goto a
	}
	hu = 6
	tK = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[41])))
	b2 = Fn3759(m, bo, hv)
	a = m.M
	if b2 == 0 {
		E = bo
		F = hu
		goto g
	}
	hw = 0
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[19])))
	tN = m.Env.PyDict_SetItem(m, tM, hv, b2)
	a = m.M
	if tN < hw {
		w = bo
		x = hu
		y = hw
		z = b2
		goto e
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hx {
		goto av
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hy
	if hy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
av:
	hz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hz {
		goto aw
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hA
	if hA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aw:
	hB = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tO
	ec = 1
	tP = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[44])))
	bp = Fn3758(m, tP, b+48, ec)
	a = m.M
	if bp == 0 {
		d = b
		e = ec
		f = 7
		goto a
	}
	hC = 7
	tQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[43])))
	b3 = Fn3759(m, bp, hD)
	a = m.M
	if b3 == 0 {
		E = bp
		F = hC
		goto g
	}
	hE = 0
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[19])))
	tT = m.Env.PyDict_SetItem(m, tS, hD, b3)
	a = m.M
	if tT < hE {
		w = bp
		x = hC
		y = hE
		z = b3
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hF {
		goto ax
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hG
	if hG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ax:
	hH = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hH {
		goto ay
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hI
	if hI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ay:
	bq = m.G1
	Jk = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Jk
	tU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tU
	tV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tX
	tY = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tY
	tZ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[51])))
	b4 = Fn3758(m, tZ, b+48, 7)
	a = m.M
	if b4 == 0 {
		d = b
		e = ec
		f = 8
		goto a
	}
	b5 = m.G1
	Jl = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Jl
	t0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t2
	t3 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t3
	t4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t4
	eU = 0
cU:
	hJ = *(*int32)(unsafe.Add(a, uint32(b+48+eU)))
	b6 = Fn3759(m, b4, hJ)
	a = m.M
	if b6 == 0 {
		goto az
	}
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[19])))
	t7 = m.Env.PyDict_SetItem(m, t6, hJ, b6)
	a = m.M
	if t7 < 0 {
		goto az
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hK {
		goto aA
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hL
	if hL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aA:
	hM = eU + 4
	if hM != 28 {
		eU = hM
		goto cU
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hN {
		goto aB
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hO
	if hO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aB:
	eV = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t9
	ua = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[54])))
	az = Fn3758(m, ua, b+48, 2)
	a = m.M
	if az != 0 {
		goto cV
	}
	d = b
	e = ec
	f = 18
	goto a
az:
	w = b4
	x = 8
	y = 0
	z = b6
	goto e
cV:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[53])))
	ed = 18
	hR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[52])))
	b7 = Fn3759(m, az, hR)
	a = m.M
	if b7 == 0 {
		E = az
		F = ed
		goto g
	}
	hS = 0
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[19])))
	ud = m.Env.PyDict_SetItem(m, uc, hR, b7)
	a = m.M
	if ud < hS {
		w = az
		x = ed
		y = hS
		z = b7
		goto e
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hT {
		goto aC
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hU
	if hU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aC:
	b8 = Fn3759(m, az, hQ)
	a = m.M
	if b8 == 0 {
		E = az
		F = ed
		goto g
	}
	hV = 0
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[19])))
	ug = m.Env.PyDict_SetItem(m, uf, hQ, b8)
	a = m.M
	if ug < hV {
		w = az
		x = ed
		y = hV
		z = b8
		goto e
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hW {
		goto aD
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hX
	if hX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aD:
	hY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hY {
		goto aE
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hZ
	if hZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	h0 = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uh
	ee = 1
	ui = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[56])))
	br = Fn3758(m, ui, b+48, ee)
	a = m.M
	if br == 0 {
		d = b
		e = ee
		f = 19
		goto a
	}
	h1 = 19
	uj = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[55])))
	b9 = Fn3759(m, br, h2)
	a = m.M
	if b9 == 0 {
		E = br
		F = h1
		goto g
	}
	h3 = 0
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[19])))
	um = m.Env.PyDict_SetItem(m, ul, h2, b9)
	a = m.M
	if um < h3 {
		w = br
		x = h1
		y = h3
		z = b9
		goto e
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h4 {
		goto aF
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h5
	if h5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aF:
	h6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h6 {
		goto aG
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h7
	if h7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	ef = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = un
	uo = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uo
	up = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = up
	uq = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[60])))
	ai = Fn3758(m, uq, b+48, 3)
	a = m.M
	if ai == 0 {
		d = b
		e = ee
		f = 20
		goto a
	}
	eW = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[59])))
	h9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[58])))
	ca = 20
	ia = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[57])))
	cb = Fn3759(m, ai, ia)
	a = m.M
	if cb == 0 {
		E = ai
		F = ca
		goto g
	}
	ib = 0
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[19])))
	ut = m.Env.PyDict_SetItem(m, us, ia, cb)
	a = m.M
	if ut < ib {
		w = ai
		x = ca
		y = ib
		z = cb
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ic {
		goto aH
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = id
	if id != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aH:
	cc = Fn3759(m, ai, h9)
	a = m.M
	if cc == 0 {
		E = ai
		F = ca
		goto g
	}
	ie = 0
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[19])))
	uw = m.Env.PyDict_SetItem(m, uv, h9, cc)
	a = m.M
	if uw < ie {
		w = ai
		x = ca
		y = ie
		z = cc
		goto e
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ig {
		goto aI
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ih
	if ih != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aI:
	cd = Fn3759(m, ai, h8)
	a = m.M
	if cd == 0 {
		E = ai
		F = ca
		goto g
	}
	ii = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[19])))
	uz = m.Env.PyDict_SetItem(m, uy, h8, cd)
	a = m.M
	if uz < ii {
		w = ai
		x = ca
		y = ii
		z = cd
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ij {
		goto aJ
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ik
	if ik != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aJ:
	il = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < il {
		goto aK
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = im
	if im != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aK:
	ce = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uA
	uB = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uB
	uC = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = uD
	uE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uE
	uF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[66])))
	O = Fn3758(m, uF, b+48, 5)
	a = m.M
	if O == 0 {
		d = b
		e = ee
		f = 21
		goto a
	}
	cN = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[65])))
	io = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[64])))
	ip = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[63])))
	iq = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[62])))
	aA = 21
	ir = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[61])))
	cf = Fn3759(m, O, ir)
	a = m.M
	if cf == 0 {
		E = O
		F = aA
		goto g
	}
	is = 0
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[19])))
	uI = m.Env.PyDict_SetItem(m, uH, ir, cf)
	a = m.M
	if uI < is {
		w = O
		x = aA
		y = is
		z = cf
		goto e
	}
	it = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < it {
		goto aL
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iu
	if iu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aL:
	cg = Fn3759(m, O, iq)
	a = m.M
	if cg == 0 {
		E = O
		F = aA
		goto g
	}
	iv = 0
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[19])))
	uL = m.Env.PyDict_SetItem(m, uK, iq, cg)
	a = m.M
	if uL < iv {
		w = O
		x = aA
		y = iv
		z = cg
		goto e
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aM:
	ch = Fn3759(m, O, ip)
	a = m.M
	if ch == 0 {
		E = O
		F = aA
		goto g
	}
	iy = 0
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[19])))
	uO = m.Env.PyDict_SetItem(m, uN, ip, ch)
	a = m.M
	if uO < iy {
		w = O
		x = aA
		y = iy
		z = ch
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iz {
		goto aN
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iA
	if iA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aN:
	ci = Fn3759(m, O, io)
	a = m.M
	if ci == 0 {
		E = O
		F = aA
		goto g
	}
	iB = 0
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[19])))
	uR = m.Env.PyDict_SetItem(m, uQ, io, ci)
	a = m.M
	if uR < iB {
		w = O
		x = aA
		y = iB
		z = ci
		goto e
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iC {
		goto aO
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iD
	if iD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aO:
	cj = Fn3759(m, O, in)
	a = m.M
	if cj == 0 {
		E = O
		F = aA
		goto g
	}
	iE = 0
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[19])))
	uU = m.Env.PyDict_SetItem(m, uT, in, cj)
	a = m.M
	if !(iE <= uU) {
		l = O
		s = aA
		t = 0
		u = cj
		v = iE
		goto c
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iF {
		goto aP
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iG
	if iG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aP:
	iH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iH {
		goto aQ
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iI
	if iI != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	iJ = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uV
	iK = 1
	uW = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[66])))
	bs = Fn3758(m, uW, b+48, iK)
	a = m.M
	if bs == 0 {
		d = b
		e = iK
		f = 22
		goto a
	}
	iL = 22
	uX = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[67])))
	ck = Fn3759(m, bs, iM)
	a = m.M
	if ck == 0 {
		E = bs
		F = iL
		goto g
	}
	iN = 0
	uY = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[19])))
	u0 = m.Env.PyDict_SetItem(m, uZ, iM, ck)
	a = m.M
	if !(iN <= u0) {
		l = bs
		s = iL
		t = 0
		u = ck
		v = iN
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iO {
		goto aR
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iP
	if iP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aR:
	iQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iQ {
		goto aS
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iR
	if iR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aS:
	iS = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u1
	iT = 1
	u2 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[66])))
	bt = Fn3758(m, u2, b+48, iT)
	a = m.M
	if bt == 0 {
		d = b
		e = iT
		f = 23
		goto a
	}
	iU = 23
	u3 = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[68])))
	cl = Fn3759(m, bt, iV)
	a = m.M
	if cl == 0 {
		E = bt
		F = iU
		goto g
	}
	iW = 0
	u4 = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[19])))
	u6 = m.Env.PyDict_SetItem(m, u5, iV, cl)
	a = m.M
	if !(iW <= u6) {
		l = bt
		s = iU
		t = 0
		u = cl
		v = iW
		goto c
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iX {
		goto aT
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iY
	if iY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aT:
	iZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iZ {
		goto aU
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i0
	if i0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aU:
	i1 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u7
	i2 = 1
	u8 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[66])))
	bu = Fn3758(m, u8, b+48, i2)
	a = m.M
	if bu == 0 {
		d = b
		e = i2
		f = 24
		goto a
	}
	i3 = 24
	u9 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[69])))
	cm = Fn3759(m, bu, i4)
	a = m.M
	if cm == 0 {
		E = bu
		F = i3
		goto g
	}
	i5 = 0
	va = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[19])))
	vc = m.Env.PyDict_SetItem(m, vb, i4, cm)
	a = m.M
	if !(i5 <= vc) {
		l = bu
		s = i3
		t = 0
		u = cm
		v = i5
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i6 {
		goto aV
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = i7
	if i7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aV:
	i8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < i8 {
		goto aW
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = i9
	if i9 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aW:
	ja = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vd
	jb = 1
	ve = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[71])))
	bv = Fn3758(m, ve, b+48, jb)
	a = m.M
	if bv == 0 {
		d = b
		e = jb
		f = 25
		goto a
	}
	jc = 25
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[70])))
	cn = Fn3759(m, bv, vg)
	a = m.M
	if cn == 0 {
		E = bv
		F = jc
		goto g
	}
	jd = 0
	je = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[19])))
	vi = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[72])))
	vj = m.Env.PyDict_SetItem(m, vh, vi, cn)
	a = m.M
	if !(jd <= vj) {
		l = bv
		s = jc
		t = 0
		u = cn
		v = jd
		goto c
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jf {
		goto aX
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jg
	if jg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aX:
	jh = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jh {
		goto aY
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ji
	if ji != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aY:
	jj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vk
	jk = 1
	vl = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[74])))
	bw = Fn3758(m, vl, b+48, jk)
	a = m.M
	if bw == 0 {
		d = b
		e = jk
		f = 26
		goto a
	}
	jl = 26
	vm = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[73])))
	co = Fn3759(m, bw, jm)
	a = m.M
	if co == 0 {
		E = bw
		F = jl
		goto g
	}
	jn = 0
	vn = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[19])))
	vp = m.Env.PyDict_SetItem(m, vo, jm, co)
	a = m.M
	if !(jn <= vp) {
		l = bw
		s = jl
		t = 0
		u = co
		v = jn
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jo {
		goto aZ
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jp
	if jp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aZ:
	jq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jq {
		goto a0
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jr
	if jr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a0:
	js = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vq
	jt = 1
	vr = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[76])))
	bx = Fn3758(m, vr, b+48, jt)
	a = m.M
	if bx == 0 {
		d = b
		e = jt
		f = 29
		goto a
	}
	ju = 29
	vs = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[75])))
	cp = Fn3759(m, bx, jv)
	a = m.M
	if cp == 0 {
		E = bx
		F = ju
		goto g
	}
	jw = 0
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[19])))
	vv = m.Env.PyDict_SetItem(m, vu, jv, cp)
	a = m.M
	if !(jw <= vv) {
		l = bx
		s = ju
		t = 0
		u = cp
		v = jw
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jx {
		goto a1
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jy
	if jy != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a1:
	jz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jz {
		goto a2
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jA
	if jA != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a2:
	jB = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vw
	jC = 1
	vx = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[78])))
	by = Fn3758(m, vx, b+48, jC)
	a = m.M
	if by == 0 {
		d = b
		e = jC
		f = 30
		goto a
	}
	jD = 30
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[77])))
	cq = Fn3759(m, by, vz)
	a = m.M
	if cq == 0 {
		E = by
		F = jD
		goto g
	}
	jE = 0
	jF = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[19])))
	vB = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[79])))
	vC = m.Env.PyDict_SetItem(m, vA, vB, cq)
	a = m.M
	if !(jE <= vC) {
		l = by
		s = jD
		t = 0
		u = cq
		v = jE
		goto c
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jG {
		goto a3
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jH
	if jH != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a3:
	jI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jI {
		goto a4
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jJ
	if jJ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a4:
	jK = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vD
	jL = 1
	vE = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[78])))
	bz = Fn3758(m, vE, b+48, jL)
	a = m.M
	if bz == 0 {
		d = b
		e = jL
		f = 31
		goto a
	}
	jM = 31
	vF = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[80])))
	cr = Fn3759(m, bz, jN)
	a = m.M
	if cr == 0 {
		E = bz
		F = jM
		goto g
	}
	jO = 0
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[19])))
	vI = m.Env.PyDict_SetItem(m, vH, jN, cr)
	a = m.M
	if !(jO <= vI) {
		l = bz
		s = jM
		t = 0
		u = cr
		v = jO
		goto c
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jP {
		goto a5
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jQ
	if jQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a5:
	jR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jR {
		goto a6
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jS
	if jS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a6:
	jT = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vJ
	jU = 1
	vK = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[82])))
	bA = Fn3758(m, vK, b+48, jU)
	a = m.M
	if bA == 0 {
		d = b
		e = jU
		f = 32
		goto a
	}
	jV = 32
	vL = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[81])))
	cs = Fn3759(m, bA, jW)
	a = m.M
	if cs == 0 {
		E = bA
		F = jV
		goto g
	}
	jX = 0
	vM = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[19])))
	vO = m.Env.PyDict_SetItem(m, vN, jW, cs)
	a = m.M
	if !(jX <= vO) {
		l = bA
		s = jV
		t = 0
		u = cs
		v = jX
		goto c
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jY {
		goto a7
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jZ
	if jZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
a7:
	j0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < j0 {
		goto a8
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = j1
	if j1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a8:
	j2 = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vP
	j3 = 1
	vQ = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[82])))
	bB = Fn3758(m, vQ, b+48, j3)
	a = m.M
	if bB == 0 {
		d = b
		e = j3
		f = 33
		goto a
	}
	j4 = 33
	vR = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[83])))
	ct = Fn3759(m, bB, j5)
	a = m.M
	if ct == 0 {
		E = bB
		F = j4
		goto g
	}
	j6 = 0
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[19])))
	vU = m.Env.PyDict_SetItem(m, vT, j5, ct)
	a = m.M
	if !(j6 <= vU) {
		l = bB
		s = j4
		t = 0
		u = ct
		v = j6
		goto c
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < j7 {
		goto a9
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = j8
	if j8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
a9:
	j9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < j9 {
		goto ba
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ka
	if ka != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ba:
	kb = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vV
	kc = 1
	vW = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[82])))
	bC = Fn3758(m, vW, b+48, kc)
	a = m.M
	if bC == 0 {
		d = b
		e = kc
		f = 34
		goto a
	}
	kd = 34
	vX = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[84])))
	cu = Fn3759(m, bC, ke)
	a = m.M
	if cu == 0 {
		E = bC
		F = kd
		goto g
	}
	kf = 0
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[19])))
	v0 = m.Env.PyDict_SetItem(m, vZ, ke, cu)
	a = m.M
	if !(kf <= v0) {
		l = bC
		s = kd
		t = 0
		u = cu
		v = kf
		goto c
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kg {
		goto bb
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kh
	if kh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bb:
	ki = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ki {
		goto bc
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kj
	if kj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bc:
	kk = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v1
	cv = 1
	v2 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[86])))
	bD = Fn3758(m, v2, b+48, cv)
	a = m.M
	if bD == 0 {
		d = b
		e = cv
		f = 35
		goto a
	}
	kl = 35
	v3 = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[85])))
	cw = Fn3759(m, bD, km)
	a = m.M
	if cw == 0 {
		E = bD
		F = kl
		goto g
	}
	kn = 0
	v4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[19])))
	v6 = m.Env.PyDict_SetItem(m, v5, km, cw)
	a = m.M
	if !(kn <= v6) {
		l = bD
		s = kl
		t = 0
		u = cw
		v = kn
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ko {
		goto bd
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kp
	if kp != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bd:
	kq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kq {
		goto be
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kr
	if kr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
be:
	v7 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[83])))
	cx = Fn3760(m, v8)
	a = m.M
	if cx == 0 {
		d = b
		e = cv
		f = 39
		goto a
	}
	ks = 0
	kt = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[19])))
	wa = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[87])))
	wb = m.Env.PyDict_SetItem(m, v9, wa, cx)
	a = m.M
	if !(ks <= wb) {
		S = cx
		T = 39
		U = ks
		goto i
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ku {
		goto bf
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kv
	if kv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bf:
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[83])))
	cy = Fn3760(m, wd)
	a = m.M
	if cy == 0 {
		d = b
		e = cv
		f = 40
		goto a
	}
	kw = 0
	kx = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[19])))
	wf = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[88])))
	wg = m.Env.PyDict_SetItem(m, we, wf, cy)
	a = m.M
	if !(kw <= wg) {
		S = cy
		T = 40
		U = kw
		goto i
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ky {
		goto bg
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kz
	if kz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bg:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = b
		e = cv
		f = 43
		goto a
	}
	kA = 0
	cO = 43
	kB = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[89])))
	wi = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[90])))
	wj = m.Env.PyDict_SetItem(m, aa, wh, wi)
	a = m.M
	if wj < kA {
		S = aa
		T = cO
		U = kA
		goto i
	}
	kC = 0
	kD = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[91])))
	wl = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[92])))
	wm = m.Env.PyDict_SetItem(m, aa, wk, wl)
	a = m.M
	if wm < kC {
		S = aa
		T = cO
		U = kC
		goto i
	}
	kE = 0
	kF = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[93])))
	wo = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[92])))
	wp = m.Env.PyDict_SetItem(m, aa, wn, wo)
	a = m.M
	if wp < kE {
		S = aa
		T = cO
		U = kE
		goto i
	}
	eX = 0
	kG = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[94])))
	wr = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[90])))
	ws = m.Env.PyDict_SetItem(m, aa, wq, wr)
	a = m.M
	if ws < eX {
		S = aa
		T = cO
		U = eX
		goto i
	}
	cP = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[95])))
	wu = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[96])))
	wv = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[19])))
	ww = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[97])))
	aJ = Fn3761(m, cP+742720, wt, wu, wv, ww)
	a = m.M
	if aJ == 0 {
		S = aa
		T = cO
		U = eX
		goto i
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	wy = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+64)) = eY
	kH = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kH {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kH + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = aa
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ + 1
	if cQ == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	eZ = 0
	kI = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[19])))
	wA = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[95])))
	wB = m.Env.PyDict_SetItem(m, wz, wA, aJ)
	a = m.M
	if !(eZ <= wB) {
		B = 43
		C = aJ
		D = eZ
		goto f
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kJ {
		goto bh
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kK
	if kK != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bh:
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[79])))
	cz = Fn3760(m, wD)
	a = m.M
	if cz == 0 {
		d = b
		e = cv
		f = 57
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cz
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		B = 57
		C = cz
		D = eZ
		goto f
	}
	kL = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kL {
		goto bi
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kM
	if kM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bi:
	kN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kN {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = kN + 1
cX:
	eg = 57
	Q = Fn3762(m, V)
	a = m.M
	if Q == 0 {
		kO = 0
		l = V
		s = eg
		t = kO
		u = V
		v = kO
		goto c
	}
	kP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kP {
		goto bj
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kQ
	if kQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bj:
	ab = Fn3763(m, Q)
	a = m.M
	if ab == 0 {
		kR = 0
		l = V
		s = eg
		t = kR
		u = kR
		v = Q
		goto c
	}
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[77])))
	wE = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[96])))
	W = Fn3764(m, ab, Q, kT, kT, wE)
	a = m.M
	if W == 0 {
		l = V
		s = eg
		t = 0
		u = ab
		v = Q
		goto c
	}
	if Q == V {
		goto cY
	}
	wF = m.G1
	wG = m.Env.PyDict_SetItemString(m, W, wF+79663, V)
	a = m.M
	if wG < 0 {
		l = V
		s = eg
		t = W
		u = ab
		v = Q
		goto c
	}
cY:
	kU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kU {
		goto bk
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kV
	if kV != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bk:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		n = 60
		o = W
		p = ab
		q = Q
		r = 0
		goto d
	}
	e0 = 60
	kW = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[99])))
	wI = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[81])))
	wJ = m.Env.PyDict_SetItem(m, ap, wH, wI)
	a = m.M
	if wJ < 0 {
		l = ap
		s = e0
		t = W
		u = ab
		v = Q
		goto c
	}
	kX = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[94])))
	wL = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[80])))
	wM = m.Env.PyDict_SetItem(m, ap, wK, wL)
	a = m.M
	if wM < 0 {
		l = ap
		s = e0
		t = W
		u = ab
		v = Q
		goto c
	}
	cR = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[100])))
	wO = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[96])))
	wP = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[19])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[101])))
	aK = Fn3761(m, cR+742736, wN, wO, wP, wQ)
	a = m.M
	if aK == 0 {
		l = ap
		s = e0
		t = W
		u = ab
		v = Q
		goto c
	}
	wR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = ap
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS + 1
	if cS == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	wS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	wT = m.G23
	wU = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[102])))
	if wS != wT {
		goto cZ
	}
	wV = m.Env.PyDict_SetItem(m, W, kY, aK)
	a = m.M
	kZ = wV
c0:
	if 0 <= kZ {
		goto c1
	}
	n = 60
	o = W
	p = ab
	q = Q
	r = aK
	goto d
cZ:
	wW = m.Env.PyObject_SetItem(m, W, kY, aK)
	a = m.M
	kZ = wW
	goto c0
c1:
	k0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < k0 {
		goto bl
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = k1
	if k1 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bl:
	k2 = 57
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[77])))
	bE = Fn3765(m, ab, wY, Q, W)
	a = m.M
	if bE == 0 {
		n = k2
		o = W
		p = ab
		q = Q
		r = 0
		goto d
	}
	wZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	k3 = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[19])))
	w1 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[77])))
	w2 = m.Env.PyDict_SetItem(m, w0, w1, bE)
	a = m.M
	if w2 < 0 {
		n = k2
		o = W
		p = ab
		q = Q
		r = bE
		goto d
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < k4 {
		goto bm
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = k5
	if k5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bm:
	k6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k6 {
		goto bn
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k7
	if k7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bn:
	k8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < k8 {
		goto bo
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = k9
	if k9 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bo:
	la = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < la {
		goto bp
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lb
	if lb != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bp:
	H = 1
	k = m.Env.X_PyDict_NewPresized(m, int32(21))
	a = m.M
	if k == 0 {
		d = b
		e = H
		f = 75
		goto a
	}
	lc = 0
	N = 75
	w3 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[103])))
	w5 = m.G64
	w6 = m.Env.PyDict_SetItem(m, k, w4, w5)
	a = m.M
	if !(lc <= w6) {
		g = N
		h = 0
		i = k
		j = lc
		goto b
	}
	ld = 0
	w7 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[104])))
	w9 = m.G5
	xa = m.Env.PyDict_SetItem(m, k, w8, w9)
	a = m.M
	if !(ld <= xa) {
		g = N
		h = 0
		i = k
		j = ld
		goto b
	}
	le = 0
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[105])))
	xd = m.G5
	xe = m.Env.PyDict_SetItem(m, k, xc, xd)
	a = m.M
	if !(le <= xe) {
		g = N
		h = 0
		i = k
		j = le
		goto b
	}
	lf = 0
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[106])))
	xh = m.G5
	xi = m.Env.PyDict_SetItem(m, k, xg, xh)
	a = m.M
	if !(lf <= xi) {
		g = N
		h = 0
		i = k
		j = lf
		goto b
	}
	lg = 0
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[107])))
	xl = m.G5
	xm = m.Env.PyDict_SetItem(m, k, xk, xl)
	a = m.M
	if !(lg <= xm) {
		g = N
		h = 0
		i = k
		j = lg
		goto b
	}
	lh = 0
	xn = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[108])))
	xp = m.G5
	xq = m.Env.PyDict_SetItem(m, k, xo, xp)
	a = m.M
	if !(lh <= xq) {
		g = N
		h = 0
		i = k
		j = lh
		goto b
	}
	li = 0
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[109])))
	xt = m.G5
	xu = m.Env.PyDict_SetItem(m, k, xs, xt)
	a = m.M
	if !(li <= xu) {
		g = N
		h = 0
		i = k
		j = li
		goto b
	}
	lj = 0
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[110])))
	xx = m.G5
	xy = m.Env.PyDict_SetItem(m, k, xw, xx)
	a = m.M
	if !(lj <= xy) {
		g = N
		h = 0
		i = k
		j = lj
		goto b
	}
	lk = 0
	xz = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[111])))
	xB = m.G5
	xC = m.Env.PyDict_SetItem(m, k, xA, xB)
	a = m.M
	if !(lk <= xC) {
		g = N
		h = 0
		i = k
		j = lk
		goto b
	}
	ll = 0
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[112])))
	xF = m.G5
	xG = m.Env.PyDict_SetItem(m, k, xE, xF)
	a = m.M
	if !(ll <= xG) {
		g = N
		h = 0
		i = k
		j = ll
		goto b
	}
	lm = 0
	xH = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[113])))
	xJ = m.G5
	xK = m.Env.PyDict_SetItem(m, k, xI, xJ)
	a = m.M
	if !(lm <= xK) {
		g = N
		h = 0
		i = k
		j = lm
		goto b
	}
	ln = 0
	xL = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[114])))
	xN = m.G5
	xO = m.Env.PyDict_SetItem(m, k, xM, xN)
	a = m.M
	if !(ln <= xO) {
		g = N
		h = 0
		i = k
		j = ln
		goto b
	}
	lo = 0
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[115])))
	xR = m.G5
	xS = m.Env.PyDict_SetItem(m, k, xQ, xR)
	a = m.M
	if !(lo <= xS) {
		g = N
		h = 0
		i = k
		j = lo
		goto b
	}
	lp = 0
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[116])))
	xV = m.G5
	xW = m.Env.PyDict_SetItem(m, k, xU, xV)
	a = m.M
	if !(lp <= xW) {
		g = N
		h = 0
		i = k
		j = lp
		goto b
	}
	lq = 0
	xX = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[117])))
	xZ = m.G5
	x0 = m.Env.PyDict_SetItem(m, k, xY, xZ)
	a = m.M
	if !(lq <= x0) {
		g = N
		h = 0
		i = k
		j = lq
		goto b
	}
	lr = 0
	x1 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[118])))
	x3 = m.G5
	x4 = m.Env.PyDict_SetItem(m, k, x2, x3)
	a = m.M
	if !(lr <= x4) {
		g = N
		h = 0
		i = k
		j = lr
		goto b
	}
	ls = 0
	x5 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[119])))
	x7 = m.G5
	x8 = m.Env.PyDict_SetItem(m, k, x6, x7)
	a = m.M
	if !(ls <= x8) {
		g = N
		h = 0
		i = k
		j = ls
		goto b
	}
	lt = 0
	x9 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[120])))
	yb = m.G33
	yc = m.Env.PyDict_SetItem(m, k, ya, yb)
	a = m.M
	if !(lt <= yc) {
		g = N
		h = 0
		i = k
		j = lt
		goto b
	}
	lu = 0
	yd = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[121])))
	yf = m.G5
	yg = m.Env.PyDict_SetItem(m, k, ye, yf)
	a = m.M
	if !(lu <= yg) {
		g = N
		h = 0
		i = k
		j = lu
		goto b
	}
	lv = 0
	yh = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[122])))
	yj = m.G5
	yk = m.Env.PyDict_SetItem(m, k, yi, yj)
	a = m.M
	if !(lv <= yk) {
		g = N
		h = 0
		i = k
		j = lv
		goto b
	}
	lw = 0
	yl = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[123])))
	yn = m.G5
	yo = m.Env.PyDict_SetItem(m, k, ym, yn)
	a = m.M
	if !(lw <= yo) {
		g = N
		h = 0
		i = k
		j = lw
		goto b
	}
	lx = 0
	ly = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[19])))
	yq = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[124])))
	yr = m.Env.PyDict_SetItem(m, yp, yq, k)
	a = m.M
	if !(lx <= yr) {
		g = 74
		h = 0
		i = k
		j = lx
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lz {
		goto bq
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lA
	if lA != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bq:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		d = b
		e = H
		f = 100
		goto a
	}
	lB = 0
	e1 = 100
	lC = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[125])))
	yt = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[75])))
	yu = m.Env.PyDict_SetItem(m, aq, ys, yt)
	a = m.M
	if !(lB <= yu) {
		g = e1
		h = 0
		i = aq
		j = lB
		goto b
	}
	e2 = 0
	lD = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[94])))
	yw = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[126])))
	yx = m.Env.PyDict_SetItem(m, aq, yv, yw)
	a = m.M
	if !(e2 <= yx) {
		g = e1
		h = 0
		i = aq
		j = e2
		goto b
	}
	cT = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[127])))
	yz = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[96])))
	yA = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[19])))
	yB = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[128])))
	a4 = Fn3761(m, cT+742752, yy, yz, yA, yB)
	a = m.M
	if a4 == 0 {
		g = e1
		h = 0
		i = aq
		j = e2
		goto b
	}
	yC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = aq
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU + 1
	if cU == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	lE = 0
	lF = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[19])))
	yE = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[127])))
	yF = m.Env.PyDict_SetItem(m, yD, yE, a4)
	a = m.M
	if !(lE <= yF) {
		B = 100
		C = a4
		D = lE
		goto f
	}
	lG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lG {
		goto br
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lH
	if lH != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
br:
	lI = 0
	e3 = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[22])))
	lJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[129])))
	yH = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[96])))
	c = Fn3764(m, lI, yG, lJ, lJ, yH)
	a = m.M
	if c == 0 {
		d = b
		e = H
		f = 114
		goto a
	}
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		lK = 0
		n = 114
		o = lK
		p = c
		q = lI
		r = lK
		goto d
	}
	lL = 0
	lM = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[125])))
	yJ = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[75])))
	yK = m.Env.PyDict_SetItem(m, ar, yI, yJ)
	a = m.M
	if yK < lL {
		dS = lL
		goto p
	}
	lN = 0
	lO = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[130])))
	yM = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[131])))
	yN = m.Env.PyDict_SetItem(m, ar, yL, yM)
	a = m.M
	if yN < lN {
		dS = lN
		goto p
	}
	lP = 0
	lQ = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[132])))
	yP = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[133])))
	yQ = m.Env.PyDict_SetItem(m, ar, yO, yP)
	a = m.M
	if yQ < lP {
		dS = lP
		goto p
	}
	lR = 0
	lS = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[134])))
	yS = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[135])))
	yT = m.Env.PyDict_SetItem(m, ar, yR, yS)
	a = m.M
	if yT < lR {
		dS = lR
		goto p
	}
	yU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yV = m.G23
	yW = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[136])))
	if yU != yV {
		goto c2
	}
	yX = m.Env.PyDict_SetItem(m, c, lT, ar)
	a = m.M
	lU = yX
c3:
	lV = 0
	if lU < lV {
		dS = lV
		goto p
	}
	lW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lW {
		goto bs
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lX
	if lX != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bs:
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y0 = m.G23
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[137])))
	l1 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[132])))
	if yZ != y0 {
		goto c4
	}
	y1 = m.Env.PyDict_SetItem(m, c, l1, lZ)
	a = m.M
	l2 = y1
c5:
	l3 = 0
	if l3 <= l2 {
		goto c6
	}
	B = 117
	C = c
	D = l3
	goto f
c2:
	yY = m.Env.PyObject_SetItem(m, c, lT, ar)
	a = m.M
	lU = yY
	goto c3
c4:
	y2 = m.Env.PyObject_SetItem(m, c, l1, lZ)
	a = m.M
	l2 = y2
	goto c5
c6:
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y4 = m.G23
	y5 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[134])))
	if y3 != y4 {
		goto c7
	}
	y6 = m.G5
	y7 = m.Env.PyDict_SetItem(m, c, l4, y6)
	a = m.M
	l5 = y7
c8:
	e4 = 0
	if e4 <= l5 {
		goto c9
	}
	B = 118
	C = c
	D = e4
	goto f
c7:
	y8 = m.G5
	y9 = m.Env.PyObject_SetItem(m, c, l4, y8)
	a = m.M
	l5 = y9
	goto c8
c9:
	cV = 120
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		B = cV
		C = c
		D = e4
		goto f
	}
	e5 = 0
	l6 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[94])))
	zb = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[131])))
	zc = m.Env.PyDict_SetItem(m, aL, za, zb)
	a = m.M
	if !(e5 <= zc) {
		n = cV
		o = 0
		p = c
		q = e5
		r = aL
		goto d
	}
	cW = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[138])))
	ze = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[96])))
	zf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[19])))
	zg = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[139])))
	bF = Fn3761(m, cW+742768, zd, ze, zf, zg)
	a = m.M
	if bF == 0 {
		n = cV
		o = 0
		p = c
		q = e5
		r = aL
		goto d
	}
	zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = aL
	cX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cX {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cX + 1
	if cX == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
D:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	bG = Fn3766(m, zj, b+52, -2147483647, e6)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < l7 {
		goto bt
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = l8
	if l8 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bt:
	if bG == 0 {
		B = cV
		C = c
		D = e6
		goto f
	}
	zk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zl = m.G23
	zm = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[105])))
	if zk != zl {
		goto da
	}
	zn = m.Env.PyDict_SetItem(m, c, l9, bG)
	a = m.M
	ma = zn
db:
	mb = 0
	if mb <= ma {
		goto dc
	}
	n = cV
	o = 0
	p = c
	q = bG
	r = mb
	goto d
da:
	zo = m.Env.PyObject_SetItem(m, c, l9, bG)
	a = m.M
	ma = zo
	goto db
dc:
	mc = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mc {
		goto bu
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = md
	if md != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bu:
	eh = 125
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		dR = eh
		goto q
	}
	me = 0
	mf = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[94])))
	zq = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[141])))
	zr = m.Env.PyDict_SetItem(m, a5, zp, zq)
	a = m.M
	if zr < me {
		goto ap
	}
	cY = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[142])))
	zt = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[96])))
	zu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[19])))
	zv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[143])))
	bH = Fn3761(m, cY+742784, zs, zt, zu, zv)
	a = m.M
	if bH == 0 {
		goto ap
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = a5
	cZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cZ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cZ + 1
	if cZ == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cZ
	if cZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e7
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	bI = Fn3766(m, zy, b+52, -2147483647, e7)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mg {
		goto bv
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mh
	if mh != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bv:
	if bI == 0 {
		B = eh
		C = c
		D = e7
		goto f
	}
	zz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zA = m.G23
	zB = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[107])))
	if zz != zA {
		goto dd
	}
	zC = m.Env.PyDict_SetItem(m, c, mi, bI)
	a = m.M
	mj = zC
de:
	mk = 0
	if mk <= mj {
		goto df
	}
	n = eh
	o = 0
	p = c
	q = bI
	r = mk
	goto d
dd:
	zD = m.Env.PyObject_SetItem(m, c, mi, bI)
	a = m.M
	mj = zD
	goto de
df:
	ml = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ml {
		goto bw
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = mm
	if mm != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bw:
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		B = 132
		C = c
		D = 0
		goto f
	}
	e8 = 0
	mn = 132
	mo = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[94])))
	zF = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[141])))
	zG = m.Env.PyDict_SetItem(m, aM, zE, zF)
	a = m.M
	if zG < e8 {
		w = aM
		x = mn
		y = e8
		z = c
		goto e
	}
	c0 = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[144])))
	zI = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[96])))
	zJ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[19])))
	zK = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[145])))
	bJ = Fn3761(m, c0+742800, zH, zI, zJ, zK)
	a = m.M
	if bJ == 0 {
		w = aM
		x = mn
		y = e8
		z = c
		goto e
	}
	zL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = aM
	c1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c1 + 1
	if c1 == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
F:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e9
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	bK = Fn3766(m, zN, b+52, -2147483647, e9)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < mp {
		goto bx
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = mq
	if mq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bx:
	mr = 132
	if bK == 0 {
		B = mr
		C = c
		D = e9
		goto f
	}
	zO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zP = m.G23
	zQ = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[108])))
	if zO != zP {
		goto dg
	}
	zR = m.Env.PyDict_SetItem(m, c, ms, bK)
	a = m.M
	mt = zR
dh:
	mu = 0
	if mu <= mt {
		goto di
	}
	n = mr
	o = 0
	p = c
	q = bK
	r = mu
	goto d
dg:
	zS = m.Env.PyObject_SetItem(m, c, ms, bK)
	a = m.M
	mt = zS
	goto dh
di:
	mv = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < mv {
		goto by
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = mw
	if mw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
by:
	c2 = 137
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		dR = c2
		goto q
	}
	fa = 0
	mx = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[94])))
	zU = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[90])))
	zV = m.Env.PyDict_SetItem(m, aN, zT, zU)
	a = m.M
	if !(fa <= zV) {
		n = c2
		o = 0
		p = c
		q = fa
		r = aN
		goto d
	}
	c3 = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[146])))
	zX = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[96])))
	zY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[19])))
	zZ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[147])))
	bL = Fn3761(m, c3+742816, zW, zX, zY, zZ)
	a = m.M
	if bL == 0 {
		n = c2
		o = 0
		p = c
		q = fa
		r = aN
		goto d
	}
	z0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = aN
	c4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c4 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c4 + 1
	if c4 == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
G:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fb
	z1 = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	bM = Fn3766(m, z2, b+52, -2147483647, fb)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < my {
		goto bz
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mz
	if mz != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bz:
	if bM == 0 {
		B = c2
		C = c
		D = fb
		goto f
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z4 = m.G23
	z5 = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[103])))
	if z3 != z4 {
		goto dj
	}
	z6 = m.Env.PyDict_SetItem(m, c, mA, bM)
	a = m.M
	mB = z6
dk:
	mC = 0
	if mC <= mB {
		goto dl
	}
	n = c2
	o = 0
	p = c
	q = bM
	r = mC
	goto d
dj:
	z7 = m.Env.PyObject_SetItem(m, c, mA, bM)
	a = m.M
	mB = z7
	goto dk
dl:
	mD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mD {
		goto bA
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mE
	if mE != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bA:
	fc = 141
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		dR = fc
		goto q
	}
	fd = 0
	mF = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[94])))
	z9 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[148])))
	Aa = m.Env.PyDict_SetItem(m, aO, z8, z9)
	a = m.M
	if !(fd <= Aa) {
		n = fc
		o = 0
		p = c
		q = aO
		r = fd
		goto d
	}
	c5 = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[149])))
	Ac = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[96])))
	Ad = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[19])))
	Ae = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[150])))
	aP = Fn3761(m, c5+742832, Ab, Ac, Ad, Ae)
	a = m.M
	if aP == 0 {
		n = fc
		o = 0
		p = c
		q = aO
		r = fd
		goto d
	}
	Af = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = aO
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c6 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c6 + 1
	if c6 == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
H:
	Ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ah = m.G23
	Ai = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[151])))
	if Ag != Ah {
		goto dm
	}
	Aj = m.Env.PyDict_SetItem(m, c, mG, aP)
	a = m.M
	mH = Aj
dn:
	mI = 0
	if mI <= mH {
		goto do
	}
	w = aP
	x = 141
	y = mI
	z = c
	goto e
dm:
	Ak = m.Env.PyObject_SetItem(m, c, mG, aP)
	a = m.M
	mH = Ak
	goto dn
do:
	mJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mJ {
		goto bB
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mK
	if mK != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bB:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		B = 168
		C = c
		D = 0
		goto f
	}
	fe = 0
	mL = 168
	mM = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[94])))
	Am = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[90])))
	An = m.Env.PyDict_SetItem(m, aQ, Al, Am)
	a = m.M
	if An < fe {
		w = aQ
		x = mL
		y = fe
		z = c
		goto e
	}
	c7 = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[152])))
	Ap = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[96])))
	Aq = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[19])))
	Ar = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[153])))
	aR = Fn3761(m, c7+742848, Ao, Ap, Aq, Ar)
	a = m.M
	if aR == 0 {
		w = aQ
		x = mL
		y = fe
		z = c
		goto e
	}
	As = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = aQ
	c8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c8 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c8 + 1
	if c8 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c8
	if c8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
I:
	At = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Au = m.G23
	Av = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[154])))
	if At != Au {
		goto dp
	}
	Aw = m.Env.PyDict_SetItem(m, c, mN, aR)
	a = m.M
	mO = Aw
dq:
	mP = 0
	if mP <= mO {
		goto dr
	}
	n = 168
	o = mP
	p = c
	q = aR
	r = 0
	goto d
dp:
	Ax = m.Env.PyObject_SetItem(m, c, mN, aR)
	a = m.M
	mO = Ax
	goto dq
dr:
	mQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mQ {
		goto bC
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mR
	if mR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bC:
	bN = 173
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		dR = bN
		goto q
	}
	mS = 0
	mT = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[89])))
	Az = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[90])))
	AA = m.Env.PyDict_SetItem(m, P, Ay, Az)
	a = m.M
	if !(mS <= AA) {
		n = bN
		o = 0
		p = c
		q = P
		r = mS
		goto d
	}
	mU = 0
	mV = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[155])))
	AC = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[126])))
	AD = m.Env.PyDict_SetItem(m, P, AB, AC)
	a = m.M
	if !(mU <= AD) {
		n = bN
		o = 0
		p = c
		q = P
		r = mU
		goto d
	}
	mW = 0
	mX = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[156])))
	AF = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[157])))
	AG = m.Env.PyDict_SetItem(m, P, AE, AF)
	a = m.M
	if !(mW <= AG) {
		n = bN
		o = 0
		p = c
		q = P
		r = mW
		goto d
	}
	mY = 0
	mZ = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[158])))
	AI = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[159])))
	AJ = m.Env.PyDict_SetItem(m, P, AH, AI)
	a = m.M
	if !(mY <= AJ) {
		n = bN
		o = 0
		p = c
		q = P
		r = mY
		goto d
	}
	ff = 0
	m0 = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[94])))
	AL = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[160])))
	AM = m.Env.PyDict_SetItem(m, P, AK, AL)
	a = m.M
	if !(ff <= AM) {
		n = bN
		o = 0
		p = c
		q = P
		r = ff
		goto d
	}
	c9 = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[161])))
	AO = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[96])))
	AP = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[19])))
	AQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[162])))
	ag = Fn3761(m, c9+742864, AN, AO, AP, AQ)
	a = m.M
	if ag == 0 {
		n = bN
		o = 0
		p = c
		q = P
		r = ff
		goto d
	}
	AR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	ei = 0
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[163])))
	m1 = m.Env.PyObject_CallObject(m, AT, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = m1
	m2 = 173
	if m1 == ei {
		l = ag
		s = m2
		t = ei
		u = c
		v = P
		goto c
	}
	m3 = m.Env.PyDict_New(m)
	a = m.M
	if m3 == 0 {
		l = ag
		s = 176
		t = ei
		u = c
		v = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = P
	AU = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(AU)+8)) = m3
	AV = m.G2
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = AV + 1920
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < da {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = da + 1
	if da == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = da
	if da != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	AW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AX = m.G23
	AY = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[164])))
	if AW != AX {
		goto ds
	}
	AZ = m.Env.PyDict_SetItem(m, c, m4, ag)
	a = m.M
	m5 = AZ
dt:
	m6 = 0
	if m6 <= m5 {
		goto du
	}
	l = ag
	s = m2
	t = 0
	u = c
	v = m6
	goto c
ds:
	A0 = m.Env.PyObject_SetItem(m, c, m4, ag)
	a = m.M
	m5 = A0
	goto dt
du:
	m7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < m7 {
		goto bD
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = m8
	if m8 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bD:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		B = 193
		C = c
		D = 0
		goto f
	}
	m9 = 0
	R = 193
	na = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[132])))
	A2 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[165])))
	A3 = m.Env.PyDict_SetItem(m, A, A1, A2)
	a = m.M
	if A3 < m9 {
		w = A
		x = R
		y = m9
		z = c
		goto e
	}
	nb = 0
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[166])))
	A6 = m.G5
	A7 = m.Env.PyDict_SetItem(m, A, A5, A6)
	a = m.M
	if A7 < nb {
		w = A
		x = R
		y = nb
		z = c
		goto e
	}
	nc = 0
	A8 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[113])))
	Ba = m.G5
	Bb = m.Env.PyDict_SetItem(m, A, A9, Ba)
	a = m.M
	if Bb < nc {
		w = A
		x = R
		y = nc
		z = c
		goto e
	}
	nd = 0
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[167])))
	Be = m.G33
	Bf = m.Env.PyDict_SetItem(m, A, Bd, Be)
	a = m.M
	if Bf < nd {
		w = A
		x = R
		y = nd
		z = c
		goto e
	}
	ne = 0
	Bg = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[168])))
	Bi = m.G34
	Bj = m.Env.PyDict_SetItem(m, A, Bh, Bi)
	a = m.M
	if Bj < ne {
		w = A
		x = R
		y = ne
		z = c
		goto e
	}
	nf = 0
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[169])))
	Bm = m.G34
	Bn = m.Env.PyDict_SetItem(m, A, Bl, Bm)
	a = m.M
	if Bn < nf {
		w = A
		x = R
		y = nf
		z = c
		goto e
	}
	fg = 0
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[170])))
	Bq = m.G34
	Br = m.Env.PyDict_SetItem(m, A, Bp, Bq)
	a = m.M
	if Br < fg {
		w = A
		x = R
		y = fg
		z = c
		goto e
	}
	G = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if G == 0 {
		w = A
		x = R
		y = fg
		z = c
		goto e
	}
	ng = 0
	nh = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[89])))
	Bt = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[90])))
	Bu = m.Env.PyDict_SetItem(m, G, Bs, Bt)
	a = m.M
	if Bu < ng {
		l = A
		s = R
		t = ng
		u = c
		v = G
		goto c
	}
	ni = 0
	nj = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[132])))
	Bw = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[171])))
	Bx = m.Env.PyDict_SetItem(m, G, Bv, Bw)
	a = m.M
	if Bx < ni {
		l = A
		s = R
		t = ni
		u = c
		v = G
		goto c
	}
	nk = 0
	nl = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[166])))
	Bz = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[172])))
	BA = m.Env.PyDict_SetItem(m, G, By, Bz)
	a = m.M
	if BA < nk {
		l = A
		s = R
		t = nk
		u = c
		v = G
		goto c
	}
	nm = 0
	nn = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[113])))
	BC = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[172])))
	BD = m.Env.PyDict_SetItem(m, G, BB, BC)
	a = m.M
	if BD < nm {
		l = A
		s = R
		t = nm
		u = c
		v = G
		goto c
	}
	no = 0
	np = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[167])))
	BF = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[159])))
	BG = m.Env.PyDict_SetItem(m, G, BE, BF)
	a = m.M
	if BG < no {
		l = A
		s = R
		t = no
		u = c
		v = G
		goto c
	}
	nq = 0
	nr = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[168])))
	BI = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[159])))
	BJ = m.Env.PyDict_SetItem(m, G, BH, BI)
	a = m.M
	if BJ < nq {
		l = A
		s = R
		t = nq
		u = c
		v = G
		goto c
	}
	ns = 0
	nt = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[169])))
	BL = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[159])))
	BM = m.Env.PyDict_SetItem(m, G, BK, BL)
	a = m.M
	if BM < ns {
		l = A
		s = R
		t = ns
		u = c
		v = G
		goto c
	}
	nu = 0
	nv = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[170])))
	BO = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[159])))
	BP = m.Env.PyDict_SetItem(m, G, BN, BO)
	a = m.M
	if BP < nu {
		l = A
		s = R
		t = nu
		u = c
		v = G
		goto c
	}
	nw = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[94])))
	BR = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[90])))
	BS = m.Env.PyDict_SetItem(m, G, BQ, BR)
	a = m.M
	if !(0 <= BS) {
		l = A
		s = R
		t = 0
		u = c
		v = G
		goto c
	}
	db = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[173])))
	BU = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[96])))
	BV = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[19])))
	BW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[174])))
	aB = Fn3761(m, db+742880, BT, BU, BV, BW)
	a = m.M
	if aB == 0 {
		l = A
		s = R
		t = 0
		u = c
		v = G
		goto c
	}
	BX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+68)) = A
	nx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nx {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = nx + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = G
	ny = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ny {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ny + 1
dw:
	nz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nz {
		goto bE
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nA
	if nA != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bE:
	nB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nB {
		goto bF
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nC
	if nC != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bF:
	BY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BZ = m.G23
	B0 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[175])))
	if BY != BZ {
		goto dx
	}
	B1 = m.Env.PyDict_SetItem(m, c, nD, aB)
	a = m.M
	nE = B1
dy:
	nF = 0
	if nF <= nE {
		goto dz
	}
	n = 193
	o = aB
	p = c
	q = nF
	r = 0
	goto d
dx:
	B2 = m.Env.PyObject_SetItem(m, c, nD, aB)
	a = m.M
	nE = B2
	goto dy
dz:
	nG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nG {
		goto bG
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nH
	if nH != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bG:
	fh = 218
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		dR = fh
		goto q
	}
	nI = 0
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[166])))
	B5 = m.G5
	B6 = m.Env.PyDict_SetItem(m, ac, B4, B5)
	a = m.M
	if B6 < nI {
		bR = nI
		goto n
	}
	nJ = 0
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[113])))
	B9 = m.G5
	Ca = m.Env.PyDict_SetItem(m, ac, B8, B9)
	a = m.M
	if Ca < nJ {
		bR = nJ
		goto n
	}
	nK = 0
	Cb = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[167])))
	Cd = m.G33
	Ce = m.Env.PyDict_SetItem(m, ac, Cc, Cd)
	a = m.M
	if Ce < nK {
		bR = nK
		goto n
	}
	nL = 0
	Cf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[168])))
	Ch = m.G34
	Ci = m.Env.PyDict_SetItem(m, ac, Cg, Ch)
	a = m.M
	if Ci < nL {
		bR = nL
		goto n
	}
	nM = 0
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[169])))
	Cl = m.G34
	Cm = m.Env.PyDict_SetItem(m, ac, Ck, Cl)
	a = m.M
	if Cm < nM {
		bR = nM
		goto n
	}
	fi = 0
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[170])))
	Cp = m.G34
	Cq = m.Env.PyDict_SetItem(m, ac, Co, Cp)
	a = m.M
	if Cq < fi {
		bR = fi
		goto n
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		bR = fi
		goto n
	}
	nN = 0
	nO = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[89])))
	Cs = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[90])))
	Ct = m.Env.PyDict_SetItem(m, X, Cr, Cs)
	a = m.M
	if Ct < nN {
		a2 = nN
		goto l
	}
	nP = 0
	nQ = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[166])))
	Cv = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[172])))
	Cw = m.Env.PyDict_SetItem(m, X, Cu, Cv)
	a = m.M
	if Cw < nP {
		a2 = nP
		goto l
	}
	nR = 0
	nS = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[113])))
	Cy = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[172])))
	Cz = m.Env.PyDict_SetItem(m, X, Cx, Cy)
	a = m.M
	if Cz < nR {
		a2 = nR
		goto l
	}
	nT = 0
	nU = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[167])))
	CB = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[159])))
	CC = m.Env.PyDict_SetItem(m, X, CA, CB)
	a = m.M
	if CC < nT {
		a2 = nT
		goto l
	}
	nV = 0
	nW = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[168])))
	CE = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[159])))
	CF = m.Env.PyDict_SetItem(m, X, CD, CE)
	a = m.M
	if CF < nV {
		a2 = nV
		goto l
	}
	nX = 0
	nY = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[169])))
	CH = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[159])))
	CI = m.Env.PyDict_SetItem(m, X, CG, CH)
	a = m.M
	if CI < nX {
		a2 = nX
		goto l
	}
	nZ = 0
	n0 = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[170])))
	CK = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[159])))
	CL = m.Env.PyDict_SetItem(m, X, CJ, CK)
	a = m.M
	if CL < nZ {
		a2 = nZ
		goto l
	}
	fj = 0
	n1 = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[94])))
	CN = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[176])))
	CO = m.Env.PyDict_SetItem(m, X, CM, CN)
	a = m.M
	if CO < fj {
		a2 = fj
		goto l
	}
	dc = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[177])))
	CQ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[96])))
	CR = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[19])))
	CS = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[178])))
	aC = Fn3761(m, dc+742896, CP, CQ, CR, CS)
	a = m.M
	if aC == 0 {
		a2 = fj
		goto l
	}
	CT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+68)) = ac
	n2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n2 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = n2 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = X
	n3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < n3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = n3 + 1
dB:
	n4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n4 {
		goto bH
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = n5
	if n5 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bH:
	n6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < n6 {
		goto bI
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = n7
	if n7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bI:
	CU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CV = m.G23
	CW = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[179])))
	if CU != CV {
		goto dC
	}
	CX = m.Env.PyDict_SetItem(m, c, n8, aC)
	a = m.M
	n9 = CX
dD:
	oa = 0
	if oa <= n9 {
		goto dE
	}
	w = aC
	x = 218
	y = oa
	z = c
	goto e
dC:
	CY = m.Env.PyObject_SetItem(m, c, n8, aC)
	a = m.M
	n9 = CY
	goto dD
dE:
	ob = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ob {
		goto bJ
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oc
	if oc != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bJ:
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		B = 244
		C = c
		D = 0
		goto f
	}
	fk = 0
	od = 244
	oe = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[94])))
	C0 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[180])))
	C1 = m.Env.PyDict_SetItem(m, aS, CZ, C0)
	a = m.M
	if C1 < fk {
		w = aS
		x = od
		y = fk
		z = c
		goto e
	}
	dd = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[181])))
	C3 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[96])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[19])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[182])))
	aT = Fn3761(m, dd+742912, C2, C3, C4, C5)
	a = m.M
	if aT == 0 {
		w = aS
		x = od
		y = fk
		z = c
		goto e
	}
	C6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = aS
	de = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < de {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = de + 1
	if de == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = de
	if de != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
K:
	C7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C8 = m.G23
	C9 = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[183])))
	if C7 != C8 {
		goto dF
	}
	Da = m.Env.PyDict_SetItem(m, c, of, aT)
	a = m.M
	og = Da
dG:
	oh = 0
	if oh <= og {
		goto dH
	}
	n = 244
	o = oh
	p = c
	q = aT
	r = 0
	goto d
dF:
	Db = m.Env.PyObject_SetItem(m, c, of, aT)
	a = m.M
	og = Db
	goto dG
dH:
	oi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < oi {
		goto bK
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oj
	if oj != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bK:
	ok = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[22])))
	Dd = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[129])))
	ol = 0
	De = m.G10
	aU = Fn3765(m, De, Dd, Dc, c)
	a = m.M
	if aU == 0 {
		rW = 0
		rX = ol
		goto ao
	}
	Df = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	om = 113
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[38])))
	df = Fn3760(m, Dh)
	a = m.M
	if df == 0 {
		n = om
		o = 0
		p = c
		q = aU
		r = ol
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fl
	cA = Fn3766(m, df, b+52, -2147483647, fl)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < on {
		goto bL
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oo
	if oo != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bL:
	if cA == 0 {
		n = om
		o = 0
		p = c
		q = aU
		r = fl
		goto d
	}
	op = 0
	oq = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[19])))
	Dj = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[129])))
	Dk = m.Env.PyDict_SetItem(m, Di, Dj, cA)
	a = m.M
	if !(op <= Dk) {
		l = cA
		s = 114
		t = op
		u = c
		v = aU
		goto c
	}
	or = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < or {
		goto bM
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = os
	if os != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bM:
	ot = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ot {
		goto bN
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ou
	if ou != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bN:
	ov = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ov {
		goto bO
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ow
	if ow != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bO:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		d = b
		e = H
		f = 250
		goto a
	}
	ox = 0
	ej = 250
	oy = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[184])))
	Dm = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[90])))
	Dn = m.Env.PyDict_SetItem(m, aj, Dl, Dm)
	a = m.M
	if Dn < ox {
		B = ej
		C = aj
		D = ox
		goto f
	}
	oz = 0
	oA = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[185])))
	Dp = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[186])))
	Dq = m.Env.PyDict_SetItem(m, aj, Do, Dp)
	a = m.M
	if Dq < oz {
		B = ej
		C = aj
		D = oz
		goto f
	}
	fm = 0
	oB = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[94])))
	Ds = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[159])))
	Dt = m.Env.PyDict_SetItem(m, aj, Dr, Ds)
	a = m.M
	if Dt < fm {
		aG = ej
		aH = aj
		aI = fm
		goto k
	}
	dg = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[187])))
	Dv = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[96])))
	Dw = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[19])))
	Dx = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[188])))
	a6 = Fn3761(m, dg+742928, Du, Dv, Dw, Dx)
	a = m.M
	if a6 == 0 {
		aG = ej
		aH = aj
		aI = fm
		goto k
	}
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = aj
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dh {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dh + 1
	if dh == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dh
	if dh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	oC = 0
	oD = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[19])))
	DA = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[187])))
	DB = m.Env.PyDict_SetItem(m, Dz, DA, a6)
	a = m.M
	if !(oC <= DB) {
		g = 250
		h = 0
		i = a6
		j = oC
		goto b
	}
	oE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oE {
		goto bP
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oF
	if oF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bP:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		d = b
		e = H
		f = 271
		goto a
	}
	oG = 0
	fn = 271
	oH = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[189])))
	DD = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[129])))
	DE = m.Env.PyDict_SetItem(m, as, DC, DD)
	a = m.M
	if !(oG <= DE) {
		g = fn
		h = 0
		i = as
		j = oG
		goto b
	}
	fo = 0
	oI = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[94])))
	DG = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[159])))
	DH = m.Env.PyDict_SetItem(m, as, DF, DG)
	a = m.M
	if !(fo <= DH) {
		g = fn
		h = 0
		i = as
		j = fo
		goto b
	}
	di = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[190])))
	DJ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[96])))
	DK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[19])))
	DL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[191])))
	a7 = Fn3761(m, di+742944, DI, DJ, DK, DL)
	a = m.M
	if a7 == 0 {
		g = fn
		h = 0
		i = as
		j = fo
		goto b
	}
	DM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = as
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dj + 1
	if dj == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dj
	if dj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
M:
	oJ = 0
	oK = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[19])))
	DO = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[190])))
	DP = m.Env.PyDict_SetItem(m, DN, DO, a7)
	a = m.M
	if !(oJ <= DP) {
		B = 271
		C = a7
		D = oJ
		goto f
	}
	oL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oL {
		goto bQ
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oM
	if oM != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bQ:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		d = b
		e = H
		f = 281
		goto a
	}
	oN = 0
	ek = 281
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[192])))
	DS = m.G33
	DT = m.Env.PyDict_SetItem(m, ak, DR, DS)
	a = m.M
	if DT < oN {
		B = ek
		C = ak
		D = oN
		goto f
	}
	fp = 0
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[193])))
	DW = m.G5
	DX = m.Env.PyDict_SetItem(m, ak, DV, DW)
	a = m.M
	if DX < fp {
		B = ek
		C = ak
		D = fp
		goto f
	}
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		B = ek
		C = ak
		D = fp
		goto f
	}
	oO = 0
	oP = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[189])))
	DZ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[129])))
	D0 = m.Env.PyDict_SetItem(m, ah, DY, DZ)
	a = m.M
	if D0 < oO {
		bQ = oO
		goto o
	}
	oQ = 0
	oR = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[194])))
	D2 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[58])))
	D3 = m.Env.PyDict_SetItem(m, ah, D1, D2)
	a = m.M
	if D3 < oQ {
		bQ = oQ
		goto o
	}
	oS = 0
	oT = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[195])))
	D5 = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[196])))
	D6 = m.Env.PyDict_SetItem(m, ah, D4, D5)
	a = m.M
	if D6 < oS {
		bQ = oS
		goto o
	}
	oU = 0
	oV = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[192])))
	D8 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[159])))
	D9 = m.Env.PyDict_SetItem(m, ah, D7, D8)
	a = m.M
	if D9 < oU {
		bQ = oU
		goto o
	}
	oW = 0
	oX = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[193])))
	Eb = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[141])))
	Ec = m.Env.PyDict_SetItem(m, ah, Ea, Eb)
	a = m.M
	if Ec < oW {
		bQ = oW
		goto o
	}
	fq = 0
	oY = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[94])))
	Ee = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[126])))
	Ef = m.Env.PyDict_SetItem(m, ah, Ed, Ee)
	a = m.M
	if Ef < fq {
		bQ = fq
		goto o
	}
	dk = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[197])))
	Eh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[96])))
	Ei = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[19])))
	Ej = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[198])))
	aV = Fn3761(m, dk+742960, Eg, Eh, Ei, Ej)
	a = m.M
	if aV == 0 {
		bQ = fq
		goto o
	}
	Ek = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+68)) = ak
	oZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oZ {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = oZ + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = ah
	o0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < o0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = o0 + 1
dJ:
	o1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < o1 {
		goto bR
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = o2
	if o2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bR:
	o3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < o3 {
		goto bS
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = o4
	if o4 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bS:
	o5 = 0
	o6 = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[19])))
	Em = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[197])))
	En = m.Env.PyDict_SetItem(m, El, Em, aV)
	a = m.M
	if !(o5 <= En) {
		S = aV
		T = 281
		U = o5
		goto i
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < o7 {
		goto bT
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = o8
	if o8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bT:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		d = b
		e = H
		f = 312
		goto a
	}
	fr = 0
	bO = 312
	Eo = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[192])))
	Eq = m.G33
	Er = m.Env.PyDict_SetItem(m, ad, Ep, Eq)
	a = m.M
	if Er < fr {
		S = ad
		T = bO
		U = fr
		goto i
	}
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		S = ad
		T = bO
		U = fr
		goto i
	}
	o9 = 0
	pa = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[199])))
	Et = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[200])))
	Eu = m.Env.PyDict_SetItem(m, Y, Es, Et)
	a = m.M
	if !(o9 <= Eu) {
		l = ad
		s = bO
		t = o9
		u = 0
		v = Y
		goto c
	}
	pb = 0
	pc = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[194])))
	Ew = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[58])))
	Ex = m.Env.PyDict_SetItem(m, Y, Ev, Ew)
	a = m.M
	if !(pb <= Ex) {
		l = ad
		s = bO
		t = pb
		u = 0
		v = Y
		goto c
	}
	pd = 0
	pe = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[192])))
	Ez = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[159])))
	EA = m.Env.PyDict_SetItem(m, Y, Ey, Ez)
	a = m.M
	if !(pd <= EA) {
		l = ad
		s = bO
		t = pd
		u = 0
		v = Y
		goto c
	}
	fs = 0
	pf = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[94])))
	EC = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[201])))
	ED = m.Env.PyDict_SetItem(m, Y, EB, EC)
	a = m.M
	if !(fs <= ED) {
		l = ad
		s = bO
		t = fs
		u = 0
		v = Y
		goto c
	}
	dl = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[202])))
	EF = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[96])))
	EG = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[19])))
	EH = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[203])))
	aW = Fn3761(m, dl+742976, EE, EF, EG, EH)
	a = m.M
	if aW == 0 {
		l = ad
		s = bO
		t = fs
		u = 0
		v = Y
		goto c
	}
	EI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+68)) = ad
	pg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pg {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = pg + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = Y
	ph = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ph {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ph + 1
dL:
	pi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pi {
		goto bU
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pj
	if pj != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bU:
	pk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pk {
		goto bV
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = pl
	if pl != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bV:
	pm = 0
	pn = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[19])))
	EK = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[202])))
	EL = m.Env.PyDict_SetItem(m, EJ, EK, aW)
	a = m.M
	if !(pm <= EL) {
		B = 312
		C = aW
		D = pm
		goto f
	}
	po = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < po {
		goto bW
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pp
	if pp != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bW:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		d = b
		e = H
		f = 376
		goto a
	}
	pq = 0
	ft = 376
	pr = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[189])))
	EN = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[129])))
	EO = m.Env.PyDict_SetItem(m, at, EM, EN)
	a = m.M
	if EO < pq {
		B = ft
		C = at
		D = pq
		goto f
	}
	fu = 0
	ps = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[94])))
	EQ = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[159])))
	ER = m.Env.PyDict_SetItem(m, at, EP, EQ)
	a = m.M
	if ER < fu {
		aG = ft
		aH = at
		aI = fu
		goto k
	}
	dm = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[204])))
	ET = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[96])))
	EU = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[19])))
	EV = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[205])))
	a8 = Fn3761(m, dm+742992, ES, ET, EU, EV)
	a = m.M
	if a8 == 0 {
		aG = ft
		aH = at
		aI = fu
		goto k
	}
	EW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+76)) = at
	dn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dn {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dn + 1
	if dn == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
N:
	pt = 0
	pu = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[19])))
	EY = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[204])))
	EZ = m.Env.PyDict_SetItem(m, EX, EY, a8)
	a = m.M
	if !(pt <= EZ) {
		g = 376
		h = 0
		i = a8
		j = pt
		goto b
	}
	pv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pv {
		goto bX
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pw
	if pw != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bX:
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		d = b
		e = H
		f = 384
		goto a
	}
	px = 0
	py = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[125])))
	E1 = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[75])))
	E2 = m.Env.PyDict_SetItem(m, aD, E0, E1)
	a = m.M
	if E2 < px {
		es = px
		goto s
	}
	pz = 0
	pA = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[184])))
	E4 = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[90])))
	E5 = m.Env.PyDict_SetItem(m, aD, E3, E4)
	a = m.M
	if E5 < pz {
		es = pz
		goto s
	}
	fv = 0
	pB = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[94])))
	E7 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[75])))
	E8 = m.Env.PyDict_SetItem(m, aD, E6, E7)
	a = m.M
	if E8 < fv {
		es = fv
		goto s
	}
	do = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[206])))
	Fa = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[96])))
	Fb = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[19])))
	Fc = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[207])))
	a9 = Fn3761(m, do+743008, E9, Fa, Fb, Fc)
	a = m.M
	if a9 == 0 {
		es = fv
		goto s
	}
	Fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+76)) = aD
	dp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dp {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dp + 1
	if dp == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	pC = 0
	pD = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[19])))
	Ff = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[206])))
	Fg = m.Env.PyDict_SetItem(m, Fe, Ff, a9)
	a = m.M
	if !(pC <= Fg) {
		B = 384
		C = a9
		D = pC
		goto f
	}
	pE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pE {
		goto bY
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pF
	if pF != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bY:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		d = b
		e = H
		f = 396
		goto a
	}
	pG = 0
	el = 396
	pH = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[189])))
	Fi = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[129])))
	Fj = m.Env.PyDict_SetItem(m, al, Fh, Fi)
	a = m.M
	if Fj < pG {
		B = el
		C = al
		D = pG
		goto f
	}
	pI = 0
	pJ = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[89])))
	Fl = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[90])))
	Fm = m.Env.PyDict_SetItem(m, al, Fk, Fl)
	a = m.M
	if Fm < pI {
		B = el
		C = al
		D = pI
		goto f
	}
	fw = 0
	pK = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[94])))
	Fo = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[208])))
	Fp = m.Env.PyDict_SetItem(m, al, Fn, Fo)
	a = m.M
	if Fp < fw {
		aG = el
		aH = al
		aI = fw
		goto k
	}
	dq = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[209])))
	Fr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[96])))
	Fs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[19])))
	Ft = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[210])))
	ba = Fn3761(m, dq+743024, Fq, Fr, Fs, Ft)
	a = m.M
	if ba == 0 {
		aG = el
		aH = al
		aI = fw
		goto k
	}
	Fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = al
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dr {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dr + 1
	if dr == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	pL = 0
	pM = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[19])))
	Fw = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[209])))
	Fx = m.Env.PyDict_SetItem(m, Fv, Fw, ba)
	a = m.M
	if !(pL <= Fx) {
		g = 396
		h = 0
		i = ba
		j = pL
		goto b
	}
	pN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pN {
		goto bZ
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pO
	if pO != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bZ:
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		d = b
		e = H
		f = 409
		goto a
	}
	pP = 0
	pQ = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[156])))
	Fz = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[157])))
	FA = m.Env.PyDict_SetItem(m, aX, Fy, Fz)
	a = m.M
	if FA < pP {
		fQ = pP
		goto y
	}
	fx = 0
	pR = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[94])))
	FC = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[126])))
	FD = m.Env.PyDict_SetItem(m, aX, FB, FC)
	a = m.M
	if FD < fx {
		fQ = fx
		goto y
	}
	ds = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[211])))
	FF = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[96])))
	FG = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[19])))
	FH = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[212])))
	bb = Fn3761(m, ds+743040, FE, FF, FG, FH)
	a = m.M
	if bb == 0 {
		fQ = fx
		goto y
	}
	FI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = aX
	dt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dt {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dt + 1
	if dt == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dt
	if dt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	pS = 0
	pT = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[19])))
	FK = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[211])))
	FL = m.Env.PyDict_SetItem(m, FJ, FK, bb)
	a = m.M
	if !(pS <= FL) {
		B = 409
		C = bb
		D = pS
		goto f
	}
	pU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < pU {
		goto b0
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pV
	if pV != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b0:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		d = b
		e = H
		f = 417
		goto a
	}
	pW = 0
	fy = 417
	pX = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[99])))
	FN = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[80])))
	FO = m.Env.PyDict_SetItem(m, au, FM, FN)
	a = m.M
	if FO < pW {
		B = fy
		C = au
		D = pW
		goto f
	}
	fz = 0
	pY = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[94])))
	FQ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[148])))
	FR = m.Env.PyDict_SetItem(m, au, FP, FQ)
	a = m.M
	if FR < fz {
		aG = fy
		aH = au
		aI = fz
		goto k
	}
	du = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[213])))
	FT = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[96])))
	FU = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[19])))
	FV = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[214])))
	bc = Fn3761(m, du+743056, FS, FT, FU, FV)
	a = m.M
	if bc == 0 {
		aG = fy
		aH = au
		aI = fz
		goto k
	}
	FW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = au
	dv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dv {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dv + 1
	if dv == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dv
	if dv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	pZ = 0
	p0 = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[19])))
	FY = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[213])))
	FZ = m.Env.PyDict_SetItem(m, FX, FY, bc)
	a = m.M
	if !(pZ <= FZ) {
		g = 417
		h = 0
		i = bc
		j = pZ
		goto b
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < p1 {
		goto b1
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = p2
	if p2 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b1:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		d = b
		e = H
		f = 433
		goto a
	}
	fA = 0
	p3 = 433
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[134])))
	F2 = m.G5
	F3 = m.Env.PyDict_SetItem(m, ae, F1, F2)
	a = m.M
	if !(fA <= F3) {
		g = p3
		h = 0
		i = ae
		j = fA
		goto b
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		g = p3
		h = 0
		i = ae
		j = fA
		goto b
	}
	p4 = 0
	dw = 433
	p5 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[199])))
	F5 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[200])))
	F6 = m.Env.PyDict_SetItem(m, Z, F4, F5)
	a = m.M
	if !(p4 <= F6) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = p4
		goto d
	}
	p6 = 0
	p7 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[215])))
	F8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[131])))
	F9 = m.Env.PyDict_SetItem(m, Z, F7, F8)
	a = m.M
	if !(p6 <= F9) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = p6
		goto d
	}
	p8 = 0
	p9 = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[134])))
	Gb = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[135])))
	Gc = m.Env.PyDict_SetItem(m, Z, Ga, Gb)
	a = m.M
	if !(p8 <= Gc) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = p8
		goto d
	}
	fB = 0
	qa = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[94])))
	Ge = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[216])))
	Gf = m.Env.PyDict_SetItem(m, Z, Gd, Ge)
	a = m.M
	if !(fB <= Gf) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = fB
		goto d
	}
	dx = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[217])))
	Gh = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[96])))
	Gi = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[19])))
	Gj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[218])))
	aY = Fn3761(m, dx+743072, Gg, Gh, Gi, Gj)
	a = m.M
	if aY == 0 {
		n = dw
		o = 0
		p = Z
		q = ae
		r = fB
		goto d
	}
	Gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+68)) = ae
	qb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qb {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = qb + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = Z
	qc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qc {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = qc + 1
dN:
	qd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qd {
		goto b2
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = qe
	if qe != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
b2:
	qf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qf {
		goto b3
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = qg
	if qg != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b3:
	qh = 0
	qi = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[19])))
	Gm = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[217])))
	Gn = m.Env.PyDict_SetItem(m, Gl, Gm, aY)
	a = m.M
	if !(qh <= Gn) {
		S = aY
		T = 433
		U = qh
		goto i
	}
	qj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < qj {
		goto b4
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = qk
	if qk != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
b4:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		d = b
		e = H
		f = 458
		goto a
	}
	ql = 0
	fC = 458
	qm = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[219])))
	Gp = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[216])))
	Gq = m.Env.PyDict_SetItem(m, av, Go, Gp)
	a = m.M
	if Gq < ql {
		S = av
		T = fC
		U = ql
		goto i
	}
	fD = 0
	qn = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[94])))
	Gs = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[220])))
	Gt = m.Env.PyDict_SetItem(m, av, Gr, Gs)
	a = m.M
	if Gt < fD {
		S = av
		T = fC
		U = fD
		goto i
	}
	dy = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[221])))
	Gv = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[96])))
	Gw = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[19])))
	Gx = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[222])))
	bd = Fn3761(m, dy+743088, Gu, Gv, Gw, Gx)
	a = m.M
	if bd == 0 {
		S = av
		T = fC
		U = fD
		goto i
	}
	Gy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = av
	dz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dz + 1
	if dz == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dz
	if dz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
S:
	qo = 0
	qp = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[19])))
	GA = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[221])))
	GB = m.Env.PyDict_SetItem(m, Gz, GA, bd)
	a = m.M
	if !(qo <= GB) {
		B = 458
		C = bd
		D = qo
		goto f
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qq {
		goto b5
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qr
	if qr != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b5:
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[43])))
	aZ = Fn3760(m, GD)
	a = m.M
	if aZ == 0 {
		d = b
		e = H
		f = 476
		goto a
	}
	em = 476
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		qs = 0
		g = em
		h = qs
		i = aZ
		j = qs
		goto b
	}
	qt = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[219])))
	GF = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[216])))
	GG = m.Env.PyDict_SetItem(m, aw, GE, GF)
	a = m.M
	if !(0 <= GG) {
		g = em
		h = 0
		i = aZ
		j = aw
		goto b
	}
	qu = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[94])))
	GI = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[220])))
	GJ = m.Env.PyDict_SetItem(m, aw, GH, GI)
	a = m.M
	if !(0 <= GJ) {
		g = em
		h = 0
		i = aZ
		j = aw
		goto b
	}
	dA = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[223])))
	GL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[96])))
	GM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[19])))
	GN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[224])))
	bP = Fn3761(m, dA+743104, GK, GL, GM, GN)
	a = m.M
	if bP == 0 {
		g = em
		h = 0
		i = aZ
		j = aw
		goto b
	}
	GO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = aw
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB + 1
	if dB == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	if dB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qv
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	cB = Fn3766(m, aZ, b+52, -2147483647, qv)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qw {
		goto b6
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qx
	if qx != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
b6:
	qy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qy {
		goto b7
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qz
	if qz != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b7:
	if cB == 0 {
		d = b
		e = H
		f = 476
		goto a
	}
	dC = 0
	qA = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[19])))
	GQ = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[223])))
	GR = m.Env.PyDict_SetItem(m, GP, GQ, cB)
	a = m.M
	if !(dC <= GR) {
		aG = 476
		aH = cB
		aI = dC
		goto k
	}
	qB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qB {
		goto b8
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qC
	if qC != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
b8:
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[61])))
	GU = m.G10
	be = Fn3768(m, GU, GT)
	a = m.M
	if be == 0 {
		d = b
		e = H
		f = 484
		goto a
	}
	fE = 484
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[41])))
	cC = Fn3760(m, GW)
	a = m.M
	if cC == 0 {
		aG = fE
		aH = be
		aI = dC
		goto k
	}
	GX = m.G10
	cD = Fn3768(m, GX, cC)
	a = m.M
	if cD == 0 {
		n = fE
		o = 0
		p = be
		q = cC
		r = dC
		goto d
	}
	qD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < qD {
		goto b9
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = qE
	if qE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b9:
	cE = Fn3769(m, be, cD)
	a = m.M
	if cE == 0 {
		n = fE
		o = cD
		p = be
		q = 0
		r = dC
		goto d
	}
	qF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < qF {
		goto ca
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = qG
	if qG != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ca:
	qH = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < qH {
		goto cb
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = qI
	if qI != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cb:
	fF = 0
	qJ = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[19])))
	GZ = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[225])))
	G4 = m.Env.PyDict_SetItem(m, GY, GZ, cE)
	a = m.M
	if !(fF <= G4) {
		g = 484
		h = 0
		i = cE
		j = fF
		goto b
	}
	qK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < qK {
		goto cc
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = qL
	if qL != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cc:
	G8 = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[225])))
	cF = Fn3760(m, G9)
	a = m.M
	if cF == 0 {
		d = b
		e = H
		f = 485
		goto a
	}
	Ha = m.G24
	cG = Fn3768(m, Ha, cF)
	a = m.M
	if cG == 0 {
		g = 485
		h = 0
		i = cF
		j = fF
		goto b
	}
	qM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < qM {
		goto cd
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qN
	if qN != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cd:
	qO = 0
	qP = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[19])))
	Hc = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[226])))
	Hd = m.Env.PyDict_SetItem(m, Hb, Hc, cG)
	a = m.M
	if !(qO <= Hd) {
		I = b
		J = 485
		K = cG
		L = qO
		goto h
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < qQ {
		goto ce
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = qR
	if qR != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ce:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		d = b
		e = H
		f = 488
		goto a
	}
	qS = 0
	fG = 488
	qT = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[130])))
	Hf = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[131])))
	Hg = m.Env.PyDict_SetItem(m, ax, He, Hf)
	a = m.M
	if !(qS <= Hg) {
		I = b
		J = fG
		K = ax
		L = qS
		goto h
	}
	fH = 0
	qU = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[94])))
	Hi = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[131])))
	Hj = m.Env.PyDict_SetItem(m, ax, Hh, Hi)
	a = m.M
	if !(fH <= Hj) {
		I = b
		J = fG
		K = ax
		L = fH
		goto h
	}
	dD = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[227])))
	Hl = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[96])))
	Hm = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[19])))
	Hn = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[228])))
	bf = Fn3761(m, dD+743120, Hk, Hl, Hm, Hn)
	a = m.M
	if bf == 0 {
		I = b
		J = fG
		K = ax
		L = fH
		goto h
	}
	Ho = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = ax
	dE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dE {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE + 1
	if dE == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE
	if dE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	qV = 0
	qW = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[19])))
	Hq = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[227])))
	Hr = m.Env.PyDict_SetItem(m, Hp, Hq, bf)
	a = m.M
	if !(qV <= Hr) {
		g = 488
		h = 0
		i = bf
		j = qV
		goto b
	}
	qX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qX {
		goto cf
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qY
	if qY != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cf:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		d = b
		e = H
		f = 492
		goto a
	}
	qZ = 0
	q0 = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[229])))
	Ht = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[226])))
	Hu = m.Env.PyDict_SetItem(m, a0, Hs, Ht)
	a = m.M
	if Hu < qZ {
		fP = qZ
		goto z
	}
	fI = 0
	q1 = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[94])))
	Hw = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[230])))
	Hx = m.Env.PyDict_SetItem(m, a0, Hv, Hw)
	a = m.M
	if Hx < fI {
		fP = fI
		goto z
	}
	dF = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[231])))
	Hz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[96])))
	HA = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[19])))
	HB = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[232])))
	bg = Fn3761(m, dF+743136, Hy, Hz, HA, HB)
	a = m.M
	if bg == 0 {
		fP = fI
		goto z
	}
	HC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = a0
	dG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dG + 1
	if dG == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dG
	if dG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
V:
	q2 = 0
	q3 = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[19])))
	HE = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[231])))
	HF = m.Env.PyDict_SetItem(m, HD, HE, bg)
	a = m.M
	if !(q2 <= HF) {
		I = b
		J = 492
		K = bg
		L = q2
		goto h
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < q4 {
		goto cg
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = q5
	if q5 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cg:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		d = b
		e = H
		f = 500
		goto a
	}
	q6 = 0
	en = 500
	q7 = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[219])))
	HH = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[233])))
	HI = m.Env.PyDict_SetItem(m, am, HG, HH)
	a = m.M
	if !(q6 <= HI) {
		I = b
		J = en
		K = am
		L = q6
		goto h
	}
	q8 = 0
	q9 = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[185])))
	HK = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[234])))
	HL = m.Env.PyDict_SetItem(m, am, HJ, HK)
	a = m.M
	if !(q8 <= HL) {
		I = b
		J = en
		K = am
		L = q8
		goto h
	}
	fJ = 0
	ra = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[94])))
	HN = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[226])))
	HO = m.Env.PyDict_SetItem(m, am, HM, HN)
	a = m.M
	if !(fJ <= HO) {
		I = b
		J = en
		K = am
		L = fJ
		goto h
	}
	dH = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[235])))
	HQ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[96])))
	HR = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[19])))
	HS = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[236])))
	a1 = Fn3761(m, dH+743152, HP, HQ, HR, HS)
	a = m.M
	if a1 == 0 {
		I = b
		J = en
		K = am
		L = fJ
		goto h
	}
	HT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	HU = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(a1)+64)) = fK
	rb = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < rb {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = rb + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = am
	dI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dI + 1
	if dI == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dI
	if dI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
W:
	rc = 0
	rd = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[19])))
	HW = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[235])))
	HX = m.Env.PyDict_SetItem(m, HV, HW, a1)
	a = m.M
	if !(rc <= HX) {
		g = 500
		h = 0
		i = a1
		j = rc
		goto b
	}
	re = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < re {
		goto ch
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = rf
	if rf != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ch:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		d = b
		e = H
		f = 509
		goto a
	}
	rg = 0
	rh = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[184])))
	HZ = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[90])))
	H0 = m.Env.PyDict_SetItem(m, aE, HY, HZ)
	a = m.M
	if H0 < rg {
		er = rg
		goto t
	}
	ri = 0
	rj = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[185])))
	H2 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[226])))
	H3 = m.Env.PyDict_SetItem(m, aE, H1, H2)
	a = m.M
	if H3 < ri {
		er = ri
		goto t
	}
	fL = 0
	rk = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[94])))
	H5 = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[226])))
	H6 = m.Env.PyDict_SetItem(m, aE, H4, H5)
	a = m.M
	if H6 < fL {
		er = fL
		goto t
	}
	dJ = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[238])))
	H8 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[96])))
	H9 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[19])))
	Ia = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[239])))
	bh = Fn3761(m, dJ+743168, H7, H8, H9, Ia)
	a = m.M
	if bh == 0 {
		er = fL
		goto t
	}
	Ib = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+76)) = aE
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK + 1
	if dK == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
X:
	rl = 0
	rm = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[19])))
	Id = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[238])))
	Ie = m.Env.PyDict_SetItem(m, Ic, Id, bh)
	a = m.M
	if !(rl <= Ie) {
		I = b
		J = 509
		K = bh
		L = rl
		goto h
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < rn {
		goto ci
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ro
	if ro != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ci:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		d = b
		e = H
		f = 525
		goto a
	}
	rp = 0
	eo = 525
	rq = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[189])))
	Ig = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[129])))
	Ih = m.Env.PyDict_SetItem(m, an, If, Ig)
	a = m.M
	if !(rp <= Ih) {
		I = b
		J = eo
		K = an
		L = rp
		goto h
	}
	rr = 0
	rs = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[185])))
	Ij = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[226])))
	Ik = m.Env.PyDict_SetItem(m, an, Ii, Ij)
	a = m.M
	if !(rr <= Ik) {
		I = b
		J = eo
		K = an
		L = rr
		goto h
	}
	fM = 0
	rt = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[94])))
	Im = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[226])))
	In = m.Env.PyDict_SetItem(m, an, Il, Im)
	a = m.M
	if !(fM <= In) {
		I = b
		J = eo
		K = an
		L = fM
		goto h
	}
	dL = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[240])))
	Ip = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[96])))
	Iq = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[19])))
	Ir = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[241])))
	bi = Fn3761(m, dL+743184, Io, Ip, Iq, Ir)
	a = m.M
	if bi == 0 {
		I = b
		J = eo
		K = an
		L = fM
		goto h
	}
	Is = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = an
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dM {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dM + 1
	if dM == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dM
	if dM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Y:
	ru = 0
	rv = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[19])))
	Iu = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[240])))
	Iv = m.Env.PyDict_SetItem(m, It, Iu, bi)
	a = m.M
	if !(ru <= Iv) {
		g = 525
		h = 0
		i = bi
		j = ru
		goto b
	}
	rw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rw {
		goto cj
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = rx
	if rx != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cj:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		d = b
		e = H
		f = 541
		goto a
	}
	ry = 0
	rz = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[199])))
	Ix = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[200])))
	Iy = m.Env.PyDict_SetItem(m, aF, Iw, Ix)
	a = m.M
	if Iy < ry {
		eq = ry
		goto u
	}
	rA = 0
	rB = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[185])))
	IA = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[226])))
	IB = m.Env.PyDict_SetItem(m, aF, Iz, IA)
	a = m.M
	if IB < rA {
		eq = rA
		goto u
	}
	fN = 0
	rC = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[94])))
	ID = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[226])))
	IE = m.Env.PyDict_SetItem(m, aF, IC, ID)
	a = m.M
	if IE < fN {
		eq = fN
		goto u
	}
	dN = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[242])))
	IG = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[96])))
	IH = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[19])))
	II = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[243])))
	bj = Fn3761(m, dN+743200, IF, IG, IH, II)
	a = m.M
	if bj == 0 {
		eq = fN
		goto u
	}
	IJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+76)) = aF
	dO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO + 1
	if dO == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	rD = 0
	rE = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[19])))
	IL = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[242])))
	IM = m.Env.PyDict_SetItem(m, IK, IL, bj)
	a = m.M
	if !(rD <= IM) {
		I = b
		J = 541
		K = bj
		L = rD
		goto h
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rF {
		goto ck
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rG
	if rG != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ck:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		d = b
		e = H
		f = 549
		goto a
	}
	rH = 0
	ep = 549
	rI = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[244])))
	IO = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[208])))
	IP = m.Env.PyDict_SetItem(m, ao, IN, IO)
	a = m.M
	if !(rH <= IP) {
		I = b
		J = ep
		K = ao
		L = rH
		goto h
	}
	rJ = 0
	rK = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[245])))
	IR = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[246])))
	IS = m.Env.PyDict_SetItem(m, ao, IQ, IR)
	a = m.M
	if !(rJ <= IS) {
		I = b
		J = ep
		K = ao
		L = rJ
		goto h
	}
	fO = 0
	rL = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[94])))
	IU = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[247])))
	IV = m.Env.PyDict_SetItem(m, ao, IT, IU)
	a = m.M
	if !(fO <= IV) {
		I = b
		J = ep
		K = ao
		L = fO
		goto h
	}
	dP = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[248])))
	IX = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[96])))
	IY = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[19])))
	IZ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[249])))
	bk = Fn3761(m, dP+743216, IW, IX, IY, IZ)
	a = m.M
	if bk == 0 {
		I = b
		J = ep
		K = ao
		L = fO
		goto h
	}
	I0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = ao
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ + 1
	if dQ == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	rM = 0
	rN = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[19])))
	I2 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[248])))
	I3 = m.Env.PyDict_SetItem(m, I1, I2, bk)
	a = m.M
	if !(rM <= I3) {
		g = 549
		h = 0
		i = bk
		j = rM
		goto b
	}
	rO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < rO {
		goto cl
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = rP
	if rP != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cl:
	cH = m.Env.PyDict_New(m)
	a = m.M
	if cH == 0 {
		goto j
	}
	rQ = 0
	rR = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[19])))
	I5 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[250])))
	I6 = m.Env.PyDict_SetItem(m, I4, I5, cH)
	a = m.M
	if !(rQ <= I6) {
		g = 1
		h = 0
		i = cH
		j = rQ
		goto b
	}
	rS = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < rS {
		a3 = b
		goto m
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = rT
	if rT != 0 {
		a3 = b
		goto m
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	a3 = b
	goto m
cq:
	Je = m.Env.PyErr_Occurred(m)
	a = m.M
	if Je != 0 {
		a3 = d
		goto m
	}
	Jf = m.G1
	Jg = m.G3
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)))
	m.Env.PyErr_SetString(m, Jh, Jf+88899)
	a = m.M
	a3 = d
	goto m
cs:
	sg = 0
	goto ct
}
func Fn5807(m *base.Module, l0 int32) int32 {
	a := m.M
	var nK, A, nL, bR, nM, nN, nO, bS, bT, a2, be, bU, bV, bW, bX, bY int32
	var bZ, bf, nP, nQ, nR, nS, bg, b0, bh, b1, nT, b2, bi, nU, b3, nV int32
	var b4, b5, b6, b7, b8, b9, ca, bj, T, aH, cb, cc, bk, nW, nX, an int32
	var a3, ae, nY, nZ, cd, ce, n0, cf, cg, bl, aI, n1, n2, bm, a4, bn int32
	var bo, a5, a6, bp, a7, bq, br, n3, n4, ch, ci, a8, n5, a9, cj, ck int32
	var n6, cl, cm, n7, ad, cn, n8, co, n9, cp, oa, cq, ob, cr, oc, cs int32
	var od, ct, oe, cu, cv, cw, bs, of, og, oh, cx, oi, cy, aJ, cz, cA int32
	var cB, cC, oj, ok, cD, ol, om, on, oo, bt, op, oq, or, os, bu, ot int32
	var ou, cE, ov, ow, ac, bv, ox, oy, oz, oA, oB, oC, oD, bw, ao, bx int32
	var cF, oE, oF, oG, cG, cH, by, oH, oI, cI, cJ, oJ, Z, cK, cL, ba int32
	var cM, ap, cN, oK, oL, oM, cO, cP, aq, oN, oO, oP, cQ, cR, cS, cT int32
	var bz, oQ, cU, oR, U, bA, cV, cW, ar, cX, as, cY, oS, oT, oU, cZ int32
	var c0, at, c1, oV, oW, oX, c2, c3, au, oY, oZ, o0, c4, c5, c6, c7 int32
	var c8, o1, c9, o2, af, da, o3, db, av, o4, o5, o6, dc, dd, de, df int32
	var dg, o7, dh, o8, ag, di, o9, dj, aw, pa, pb, pc, dk, dl, dm, dn int32
	var do, pd, dp, pe, ah, dq, pf, dr, ax, pg, ph, pi, ds, dt, du, dv int32
	var dw, pj, dx, pk, ai, dy, pl, dz, ay, pm, pn, po, dA, dB, dC, dD int32
	var dE, pp, bB, pq, aj, dF, pr, dG, az, ps, pt, pu, dH, dI, dJ, dK int32
	var bC, pv, pw, V, bD, dL, dM, aA, dN, aB, dO, px, py, pz, dP, dQ int32
	var aC, dR, pA, pB, pC, dS, dT, aD, pD, pE, pF, dU, dV, dW, dX, dY int32
	var pG, Y, pH, ak, dZ, pI, d0, aE, pJ, pK, pL, d1, d2, d3, d4, p int32
	var d5, C, d6, pM, pN, pO, d7, d8, pP, pQ, pR, d9, ea, pS, pT, pU int32
	var eb, ec, pV, pW, pX, ed, ee, pY, pZ, p0, ef, eg, p1, p2, p3, eh int32
	var ei, p4, p5, p6, ej, ek, p7, p8, p9, el, em, qa, qb, qc, en, eo int32
	var qd, qe, qf, ep, eq, qg, qh, qi, er, es, qj, qk, ql, et, eu, qm int32
	var qn, qo, ev, ew, qp, qq, qr, ex, ey, qs, qt, qu, ez, eA, qv, qw int32
	var qx, eB, eC, qy, qz, qA, eD, eE, qB, qC, qD, eF, eG, qE, qF, qG int32
	var eH, eI, qH, qI, qJ, eJ, eK, qK, qL, qM, eL, eM, qN, qO, qP, eN int32
	var eO, qQ, qR, qS, eP, eQ, qT, qU, qV, eR, eS, qW, qX, qY, eT, eU int32
	var qZ, q0, q1, eV, eW, q2, q3, q4, eX, eY, q5, q6, q7, eZ, e0, q8 int32
	var q9, ra, e1, e2, rb, rc, rd, e3, e4, re, rf, rg, bE, e5, rh, ri int32
	var rj, aK, rk, rl, rm, rn, w, ro, O, rp, rq, e6, rr, rs, e7, rt int32
	var ru, rv, e8, rw, rx, ry, e9, rz, rA, rB, fa, rC, rD, rE, fb, rF int32
	var rG, rH, fc, rI, rJ, rK, fd, rL, rM, rN, fe, rO, rP, rQ, ff, rR int32
	var rS, rT, fg, rU, rV, rW, fh, rX, rY, rZ, fi, r0, r1, r2, fj, r3 int32
	var r4, r5, fk, r6, r7, r8, fl, r9, sa, sb, fm, sc, sd, se, fn, sf int32
	var sg, sh, fo, si, sj, sk, fp, sl, sm, sn, fq, so, sp, aL, fr, fs int32
	var sq, sr, ss, ft, fu, n, F, fv, st, su, sv, fw, sw, sx, sy, fx int32
	var sz, sA, sB, fy, sC, sD, sE, fz, sF, sG, sH, fA, sI, sJ, sK, fB int32
	var sL, sM, sN, fC, sO, sP, sQ, fD, sR, sS, sT, fE, sU, sV, sW, fF int32
	var sX, sY, sZ, fG, s0, s1, s2, fH, s3, s4, s5, fI, s6, s7, s8, fJ int32
	var s9, ta, tb, fK, tc, td, te, fL, tf, tg, th, fM, ti, tj, tk, fN int32
	var tl, tm, tn, fO, to, tp, tq, fP, tr, ts, tt, fQ, tu, tv, tw, fR int32
	var tx, ty, tz, fS, tA, tB, tC, fT, tD, tE, tF, fU, tG, tH, tI, fV int32
	var tJ, tK, tL, fW, tM, tN, tO, fX, tP, tQ, tR, fY, tS, tT, tU, fZ int32
	var tV, tW, tX, f0, tY, tZ, t0, aM, t1, t2, t3, t4, q, t5, H, t6 int32
	var t7, f1, f2, t8, t9, f3, ua, ub, uc, f4, ud, ue, uf, f5, ug, uh int32
	var ui, f6, uj, uk, ul, f7, um, un, uo, f8, up, uq, ur, f9, us, ut int32
	var uu, ga, uv, uw, ux, gb, uy, uz, uA, gc, uB, uC, uD, gd, uE, uF int32
	var uG, ge, uH, uI, uJ, gf, uK, uL, uM, gg, uN, uO, uP, gh, uQ, uR int32
	var uS, gi, uT, uU, uV, gj, uW, uX, uY, gk, uZ, u0, u1, gl, u2, u3 int32
	var u4, gm, u5, u6, u7, gn, u8, u9, aN, gp, gq, va, vb, vc, gr, gs int32
	var j, gt, B, gu, vd, ve, vf, gv, gw, vg, vh, vi, gx, gy, vj, vk int32
	var vl, gz, gA, vm, vn, vo, gB, gC, vp, vq, vr, gD, gE, vs, vt, vu int32
	var gF, gG, vv, vw, vx, gH, gI, vy, vz, vA, gJ, gK, vB, vC, vD, gL int32
	var gM, vE, vF, vG, gN, gO, vH, vI, vJ, gP, gQ, vK, vL, vM, gR, gS int32
	var vN, vO, vP, gT, gU, vQ, vR, vS, gV, gW, vT, vU, vV, gX, gY, vW int32
	var vX, vY, gZ, g0, vZ, v0, v1, g1, g2, v2, v3, v4, g3, g4, v5, v6 int32
	var v7, g5, g6, v8, v9, wa, g7, g8, wb, wc, wd, g9, ha, we, wf, wg int32
	var hb, hc, wh, wi, wj, hd, he, wk, wl, wm, hf, hg, wn, wo, wp, hh int32
	var hi, wq, wr, ws, hj, hk, wt, wu, wv, hl, hm, ww, wx, wy, hn, ho int32
	var wz, wA, wB, hp, hq, wC, wD, wE, hr, hs, wF, wG, wH, ht, hu, wI int32
	var wJ, wK, bF, hv, wL, wM, wN, aO, wO, wP, wQ, wR, r, wS, I, wT int32
	var wU, hw, wV, wW, hx, wX, wY, wZ, hy, w0, w1, w2, hz, w3, w4, w5 int32
	var hA, w6, w7, w8, hB, w9, xa, xb, hC, xc, xd, xe, hD, xf, xg, xh int32
	var hE, xi, xj, xk, hF, xl, xm, xn, hG, xo, xp, xq, hH, xr, xs, xt int32
	var hI, xu, xv, xw, hJ, xx, xy, xz, hK, xA, xB, xC, hL, xD, xE, xF int32
	var hM, xG, xH, xI, hN, xJ, xK, xL, hO, xM, xN, xO, hP, xP, xQ, xR int32
	var hQ, xS, xT, xU, hR, xV, xW, aP, hS, hT, xX, xY, xZ, hU, hV, o int32
	var G, hW, x0, x1, x2, hX, x3, x4, x5, hY, x6, x7, x8, hZ, x9, ya int32
	var yb, h0, yc, yd, ye, h1, yf, yg, yh, h2, yi, yj, yk, h3, yl, ym int32
	var yn, h4, yo, yp, yq, h5, yr, ys, yt, h6, yu, yv, yw, h7, yx, yy int32
	var yz, h8, yA, yB, yC, h9, yD, yE, yF, ia, yG, yH, yI, ib, yJ, yK int32
	var yL, ic, yM, yN, yO, id, yP, yQ, yR, ie, yS, yT, yU, ig, yV, yW int32
	var yX, ih, yY, yZ, y0, ii, y1, y2, y3, ij, y4, y5, y6, ik, y7, y8 int32
	var y9, il, za, zb, zc, im, zd, ze, zf, in, zg, zh, zi, io, zj, zk int32
	var zl, ip, zm, zn, zo, iq, zp, zq, zr, ir, zs, zt, zu, is, zv, zw int32
	var zx, aQ, zy, zz, zA, zB, s, zC, J, zD, zE, it, iu, zF, zG, iv int32
	var zH, zI, zJ, iw, zK, zL, zM, ix, zN, zO, zP, iy, zQ, zR, zS, iz int32
	var zT, zU, zV, iA, zW, zX, zY, iB, zZ, z0, z1, iC, z2, z3, z4, iD int32
	var z5, z6, z7, iE, z8, z9, Aa, iF, Ab, Ac, Ad, iG, Ae, Af, Ag, iH int32
	var Ah, Ai, Aj, iI, Ak, Al, Am, iJ, An, Ao, Ap, iK, Aq, Ar, As, iL int32
	var At, Au, Av, iM, Aw, Ax, Ay, iN, Az, AA, AB, iO, AC, AD, AE, iP int32
	var AF, AG, aR, iQ, iR, AH, AI, AJ, iS, iT, i, iU, z, iV, AK, AL int32
	var AM, iW, iX, AN, AO, AP, iY, iZ, AQ, AR, AS, i0, i1, AT, AU, AV int32
	var i2, i3, AW, AX, AY, i4, i5, AZ, A0, A1, i6, i7, A2, A3, A4, i8 int32
	var i9, A5, A6, A7, ja, jb, A8, A9, Ba, jc, jd, Bb, Bc, Bd, je, jf int32
	var Be, Bf, Bg, jg, jh, Bh, Bi, Bj, ji, jj, Bk, Bl, Bm, jk, jl, Bn int32
	var Bo, Bp, jm, jn, Bq, Br, Bs, jo, jp, Bt, Bu, Bv, jq, jr, Bw, Bx int32
	var By, js, jt, Bz, BA, BB, ju, jv, BC, BD, BE, jw, jx, BF, BG, BH int32
	var jy, jz, BI, BJ, BK, jA, jB, BL, BM, BN, jC, jD, BO, BP, BQ, jE int32
	var jF, BR, BS, BT, jG, jH, BU, BV, BW, jI, jJ, BX, BY, BZ, jK, jL int32
	var B0, B1, B2, jM, jN, B3, B4, B5, jO, jP, B6, B7, B8, jQ, jR, B9 int32
	var Ca, Cb, jS, jT, Cc, Cd, Ce, jU, jV, Cf, Cg, Ch, jW, jX, Ci, Cj int32
	var Ck, bG, jY, Cl, Cm, Cn, aS, Co, Cp, Cq, Cr, t, Cs, K, Ct, Cu int32
	var jZ, Cv, Cw, j0, Cx, Cy, Cz, j1, CA, CB, CC, j2, CD, CE, CF, j3 int32
	var CG, CH, CI, j4, CJ, CK, CL, j5, CM, CN, CO, j6, CP, CQ, CR, j7 int32
	var CS, CT, CU, j8, CV, CW, CX, j9, CY, CZ, C0, ka, C1, C2, C3, kb int32
	var C4, C5, C6, kc, C7, C8, C9, kd, Da, Db, Dc, ke, Dd, De, Df, kf int32
	var Dg, Dh, Di, kg, Dj, Dk, Dl, kh, Dm, Dn, Do, ki, Dp, Dq, Dr, kj int32
	var Ds, Dt, Du, kk, Dv, Dw, aT, kl, km, Dx, Dy, Dz, kn, ko, k, D int32
	var kp, DA, DB, DC, kq, DD, DE, DF, kr, DG, DH, DI, ks, DJ, DK, DL int32
	var kt, DM, DN, DO, ku, DP, DQ, DR, kv, DS, DT, DU, kw, DV, DW, DX int32
	var kx, DY, DZ, D0, ky, D1, D2, D3, kz, D4, D5, D6, kA, D7, D8, D9 int32
	var kB, Ea, Eb, Ec, kC, Ed, Ee, Ef, kD, Eg, Eh, Ei, kE, Ej, Ek, El int32
	var kF, Em, En, Eo, kG, Ep, Eq, Er, kH, Es, Et, Eu, kI, Ev, Ew, Ex int32
	var kJ, Ey, Ez, EA, kK, EB, EC, ED, kL, EE, EF, EG, kM, EH, EI, EJ int32
	var kN, EK, EL, EM, kO, EN, EO, EP, kP, EQ, ER, ES, kQ, ET, EU, EV int32
	var kR, EW, EX, EY, kS, EZ, E0, E1, kT, E2, E3, E4, kU, E5, E6, E7 int32
	var kV, E8, E9, Fa, aU, Fb, Fc, Fd, Fe, u, Ff, L, Fg, Fh, kW, kX int32
	var Fi, Fj, kY, Fk, Fl, Fm, kZ, Fn, Fo, Fp, k0, Fq, Fr, Fs, k1, Ft int32
	var Fu, Fv, k2, Fw, Fx, Fy, k3, Fz, FA, FB, k4, FC, FD, FE, k5, FF int32
	var FG, FH, k6, FI, FJ, FK, k7, FL, FM, FN, k8, FO, FP, FQ, k9, FR int32
	var FS, FT, la, FU, FV, FW, lb, FX, FY, FZ, lc, F0, F1, F2, ld, F3 int32
	var F4, F5, le, F6, F7, F8, lf, F9, Ga, Gb, lg, Gc, Gd, Ge, lh, Gf int32
	var Gg, Gh, li, Gi, Gj, aV, lj, lk, Gk, Gl, Gm, ll, lm, l, ln, E int32
	var lo, Gn, Go, Gp, lp, lq, Gq, Gr, Gs, lr, ls, Gt, Gu, Gv, lt, lu int32
	var Gw, Gx, Gy, lv, lw, Gz, GA, GB, lx, ly, GC, GD, GE, lz, lA, GF int32
	var GG, GH, lB, lC, GI, GJ, GK, lD, lE, GL, GM, GN, lF, lG, GO, GP int32
	var GQ, lH, lI, GR, GS, GT, lJ, lK, GU, GV, GW, lL, lM, GX, GY, GZ int32
	var lN, lO, G4, G8, G9, lP, lQ, Ha, Hb, Hc, lR, lS, Hd, He, Hf, lT int32
	var lU, Hg, Hh, Hi, lV, lW, Hj, Hk, Hl, lX, lY, Hm, Hn, Ho, lZ, l1 int32
	var Hp, Hq, Hr, l2, l3, Hs, Ht, Hu, l4, l5, Hv, Hw, Hx, l6, l7, Hy int32
	var Hz, HA, l8, l9, HB, HC, HD, ma, mb, HE, HF, HG, mc, md, HH, HI int32
	var HJ, me, mf, HK, HL, HM, mg, mh, HN, HO, HP, mi, mj, HQ, HR, HS int32
	var mk, ml, HT, HU, HV, mm, mn, HW, HX, HY, mo, mp, HZ, H0, H1, mq int32
	var H2, H3, H4, aW, H5, H6, H7, H8, v, H9, N, Ia, Ib, mr, Ic, Id int32
	var ms, Ie, If, Ig, mt, Ih, Ii, Ij, mu, Ik, Il, Im, mv, In, Io, Ip int32
	var mw, Iq, Ir, Is, mx, It, Iu, Iv, my, Iw, Ix, Iy, mz, Iz, IA, IB int32
	var mA, IC, ID, IE, mB, IF, IG, IH, mC, II, IJ, IK, mD, IL, IM, IN int32
	var mE, IO, IP, IQ, mF, IR, IS, IT, mG, IU, IV, IW, mH, IX, IY, IZ int32
	var mI, I0, I1, I2, mJ, I3, I4, I5, mK, I6, I7, I8, mL, I9, Ja, Jb int32
	var mM, Jc, Jd, aX, mN, mO, Je, Jf, Jg, mP, mQ, P, bb, Jh, Ji, Jj int32
	var Jk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, Js, Q, aF, mR, Jt, Ju, Jv, mS int32
	var Jw, Jx, Jy, mT, Jz, JA, JB, mU, JC, JD, JE, mV, JF, JG, JH, aY int32
	var JI, JJ, JK, JL, aa, JM, JN, bH, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var JO, JP, JQ, m4, m5, R, bI, JR, JS, JT, JU, JV, JW, JX, JY, S int32
	var m6, bc, m7, JZ, J0, J1, m8, m9, J2, J3, J4, na, nb, J5, J6, J7 int32
	var nc, J8, J9, Ka, aZ, Kb, Kc, Kd, Ke, ab, Kf, Kg, bJ, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, Kh, Ki, Kj, nm, nn, aG, no, np, Kk, Kl int32
	var Km, nq, nr, ns, W, X, nt, b, c, d, e, nu, nv, f, g, h int32
	var nw, nx, a0, a1, al, am, bK, ny, nz, nA, bL, bM, nB, nC, Kn, Ko int32
	var Kp, bN, bO, nD, nE, x, y, Kq, nF, Kr, Ks, bP, nG, bd, Kt, nH int32
	var nI, Ku, Kv, Kw, Kx, Ky, Kz, nJ, bQ int32
	var KA, KB int64
	_, _, _, _, _, _, _, _, _, _ = nT, ro, t5, wS, zC, Cs, Ff, H9, JM, Kf
	nK = m.G0
	A = nK - 256
	m.G0 = A
	nL = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[251])))
	if bR == 0 {
		goto ak
	}
	if bR != l0 {
		goto al
	}
	bQ = 0
r:
	m.G0 = A + 256
	return bQ
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bS {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bS + 1
am:
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[251]))) = l0
	a2 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[252]))) = a2
	be = 0
	if a2 != 0 {
		goto an
	}
	x = be
	y = 1
c:
	Kq = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[251])))
	if nF == 0 {
		goto ao
	}
	Kr = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[252])))
	if x^1|base.B2i32(Ks == 0) != 0 {
		bd = nF
		goto ap
	}
	bP = m.G1
	Fn5825(m, bP+18758, y, bP+1659)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[251])))
	if nG == 0 {
		goto f
	}
	bd = nG
ap:
	Kt = m.G1
	*(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[251]))) = 0
	nH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nH {
		goto f
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nI
	if nI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
f:
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[251])))
	if Kz != 0 {
		goto aq
	}
	nJ = -1
ar:
	bQ = nJ
	goto r
al:
	nM = m.G1
	nN = m.G6
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	m.Env.PyErr_SetString(m, nO, nM+93070)
	a = m.M
	bQ = -1
	goto r
an:
	bU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bU + 1
as:
	bV = m.G1
	bW = m.Env.PyImport_AddModuleRef(m, bV+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[253]))) = bW
	if bW == 0 {
		x = be
		y = 1
		goto c
	}
	bX = m.G1
	bY = m.Env.PyImport_AddModuleRef(m, bX+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[254]))) = bY
	if bY == 0 {
		x = be
		y = 1
		goto c
	}
	bZ = 0
	bf = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[251])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[253])))
	nR = m.Env.PyObject_SetAttrString(m, nP, bf+79331, nQ)
	a = m.M
	if !(bZ <= nR) {
		x = bZ
		y = 1
		goto c
	}
	nS = m.G7
	bg = *(*int32)(unsafe.Add(a, uint32(nS)))
	if bg&-65536 == 51314688 {
		goto at
	}
	b0 = 16
	*(*int32)(unsafe.Add(a, uint32(A+32))) = int32(uint32(bg) >> 24)
	*(*int32)(unsafe.Add(a, uint32(A+36))) = int32(uint32(bg)>>(uint(b0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 64424509443
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bh + 18763
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = bh + 50919
	b1 = A + 48
	nT = m.Env.PyOS_snprintf(m, b1, int32(200), bh+70480, A+b0)
	a = m.M
	b2 = 1
	bi = 0
	nU = m.Env.PyErr_WarnEx(m, bi, b1, b2)
	a = m.M
	if nU < bi {
		x = bi
		y = b2
		goto c
	}
at:
	b3 = 0
	nV = m.G1
	b4 = m.Env.PyTuple_New(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[255]))) = b4
	if b4 == 0 {
		x = b3
		y = 1
		goto c
	}
	b5 = 0
	b6 = m.G1
	b7 = m.Env.PyBytes_FromStringAndSize(m, b6+99017, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[256]))) = b7
	if b7 == 0 {
		x = b5
		y = 1
		goto c
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyUnicode_FromStringAndSize(m, b9+99017, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[257]))) = ca
	if ca == 0 {
		x = b8
		y = 1
		goto c
	}
	bj = 0
	T = m.Env.PyBytes_FromStringAndSize(m, bj, int32(20696))
	a = m.M
	if T == bj {
		x = bj
		y = 1
		goto c
	}
	aH = T + 16
	cb = 0
	cc = cb
	bk = cb
au:
	nW = m.G1
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(nW+339904+bk))))
	an = cc
	a3 = nX | 65280
	ae = bk + 1
av:
	if a3&1 == 0 {
		goto aw
	}
	nY = m.G1
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY+339904+ae))))
	*(*uint8)(unsafe.Add(a, uint32(aH+an))) = uint8(nZ)
	cd = 1
	a5 = an + cd
	a6 = ae + cd
ax:
	if 20696 <= uint32(a5) {
		goto ay
	}
	if a3&512 == 0 {
		cc = a5
		bk = a6
		goto au
	}
	an = a5
	a3 = int32(uint32(a3) >> 1)
	ae = a6
	goto av
ay:
	if a6 != 6005 {
		goto az
	}
	bp = 0
	a7 = bp
	bq = bp
	br = bp
aA:
	n3 = m.G1
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(n3+339280+a7))))
	ch = n4 & 2047
	ci = 0
	a8 = m.Env.PyUnicode_DecodeUTF8(m, aH+bq, ch, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = a8
	if a8 == ci {
		a9 = a8
		goto s
	}
	if uint32(br) < 66 {
		a9 = a8
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, A+48)
	a = m.M
	n5 = *(*int32)(unsafe.Add(a, uint32(A)+48))
	a9 = n5
s:
	if a9 != 0 {
		goto aB
	}
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	x = 0
	y = 1
	goto c
aw:
	ce = ae + 2
	n0 = m.G1
	cf = n0 + 339904 + ae
	cg = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	bl = cg & 255
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(cf+1))))
	if cg <= -1 {
		goto aC
	}
	bm = ce
	a4 = aI
	bn = bl
t:
	bo = a4 + 3
	if bo == 0 {
		goto aD
	}
	base.MemoryCopy(m, aH+an, aH+(an-(bn+a4))+-3, bo)
aD:
	a5 = bo + an
	a6 = bm
	goto ax
aC:
	if !(base.I32_extend8_s(aI) < 0) {
		bm = ce
		a4 = aI & 31
		bn = aI<<2&384 + bl
		goto t
	}
	n1 = m.G1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(n1+339904+ae+2))))
	bm = ae + 3
	a4 = n2
	bn = aI<<7&16256 + bl
	goto t
az:
	Kn = m.G1
	Ko = m.G6
	Kp = *(*int32)(unsafe.Add(a, uint32(Ko)))
	m.Env.PyErr_SetString(m, Kp, Kn+69012)
	a = m.M
	bN = 1
	bO = 0
	nD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nD {
		x = bO
		y = bN
		goto c
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nE
	if nE != 0 {
		x = bO
		y = bN
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	x = bO
	y = bN
	goto c
aE:
	n7 = m.G1
	ad = aH + cl
	cn = m.Env.PyBytes_FromStringAndSize(m, ad, int32(408))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[258]))) = cn
	if cn == 0 {
		goto g
	}
	n8 = m.G1
	co = m.Env.PyBytes_FromStringAndSize(m, ad+408, int32(50))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[259]))) = co
	if co == 0 {
		goto g
	}
	n9 = m.G1
	cp = m.Env.PyBytes_FromStringAndSize(m, ad+458, int32(65))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[260]))) = cp
	if cp == 0 {
		goto g
	}
	oa = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, ad+523, int32(431))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[261]))) = cq
	if cq == 0 {
		goto g
	}
	ob = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, ad+954, int32(419))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[262]))) = cr
	if cr == 0 {
		goto g
	}
	oc = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, ad+1373, int32(419))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[263]))) = cs
	if cs == 0 {
		goto g
	}
	od = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, ad+1792, int32(407))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[264]))) = ct
	if ct == 0 {
		goto g
	}
	oe = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, ad+2199, int32(407))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[265]))) = cu
	if cu == 0 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	bs = 168
aF:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of+927380+bs)))
	oh = m.Env.PyObject_Hash(m, og)
	a = m.M
	if oh == -1 {
		goto i
	}
	cx = bs + 4
	if cx != 816 {
		bs = cx
		goto aF
	}
	oi = m.G10
	*(*int32)(unsafe.Add(a, uint32(A))) = oi
	cy = 1
	aJ = m.Env.PyTuple_Pack(m, cy, A)
	a = m.M
	if aJ == 0 {
		goto aG
	}
	cz = m.G1
	cA = Fn5808(m, 0, cz+777008, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[266]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cB {
		cD = cA
		goto aH
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cC
	if cC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aI:
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[266])))
	cD = ok
aH:
	if cD != 0 {
		goto v
	}
aG:
	ol = m.Env.PyErr_Occurred(m)
	a = m.M
	if ol == 0 {
		goto v
	}
	x = cy
	y = 1
	goto c
aB:
	n6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n6+927380+a7+168))) = a9
	cl = bq + ch
	cm = br + 1
	if cm != 154 {
		a7 = a7 + 4
		bq = cl
		br = cm
		goto aA
	}
	goto aE
g:
	bL = 1
	bM = 0
	nB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nB {
		x = bM
		y = bL
		goto c
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nC
	if nC != 0 {
		x = bM
		y = bL
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	x = bM
	y = bL
	goto c
v:
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om != 0 {
		goto e
	}
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[267])))
	if oo == 0 {
		goto aJ
	}
	bt = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[251])))
	oq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[268])))
	or = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[269])))
	os = m.Env.PyObject_SetAttr(m, op, oq, or)
	a = m.M
	if os < 0 {
		goto e
	}
aJ:
	bu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bu == 0 {
		goto e
	}
	ot = m.G1
	ou = m.Env.PyDict_GetItemString(m, bu, ot+18763)
	a = m.M
	if ou != 0 {
		goto aK
	}
	cE = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[251])))
	ow = m.Env.PyDict_SetItemString(m, bu, cE+18763, ov)
	a = m.M
	if ow < 0 {
		goto e
	}
aK:
	ac = m.G1
	bv = m.G23
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[270]))) = bv
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[271]))) = bv
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[272]))) = bv
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[273]))) = ac + 928160
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[274]))) = ac + 928092
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[275]))) = ac + 928040
	ox = Fn5809(m)
	a = m.M
	if ox < 0 {
		goto e
	}
	oy = Fn5810(m)
	a = m.M
	if oy < 0 {
		goto e
	}
	oz = Fn5811(m)
	a = m.M
	if oz < 0 {
		goto e
	}
	oA = Fn5812(m)
	a = m.M
	if oA < 0 {
		goto e
	}
	oB = Fn5813(m)
	a = m.M
	if oB < 0 {
		goto e
	}
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[276])))
	bw = 0
	ao = Fn5814(m, oD, bw, bw)
	a = m.M
	if ao == bw {
		goto e
	}
	bx = 0
	cF = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[252])))
	oF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[276])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, ao)
	a = m.M
	if bx <= oG {
		goto aL
	}
	b = ao
	c = 1
	d = bx
	e = 0
a:
	nu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nu {
		goto w
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nv
	if nv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
w:
	if e == 0 {
		a0 = c
		a1 = d
		goto j
	}
	f = c
	g = d
	h = e
b:
	nw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nw {
		a0 = f
		a1 = g
		goto j
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = nx
	if nx != 0 {
		a0 = f
		a1 = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a0 = f
	a1 = g
j:
	if a1 == 0 {
		goto aM
	}
	al = a0
	am = a1
h:
	bK = 1
	ny = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ny {
		x = bK
		y = al
		goto c
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = nz
	if nz != 0 {
		x = bK
		y = al
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	x = bK
	y = al
	goto c
e:
	nA = 1
	x = nA
	y = nA
	goto c
aM:
	x = 1
	y = a0
	goto c
aL:
	cG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cG {
		goto x
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cH
	if cH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
x:
	by = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = oI
	cI = 2
	cJ = 1
	oJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[279])))
	Z = Fn5814(m, oJ, A+48, cI)
	a = m.M
	if Z == 0 {
		x = cJ
		y = cI
		goto c
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[278])))
	ba = 2
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[277])))
	ap = Fn5815(m, Z, cM)
	a = m.M
	if ap == 0 {
		b = Z
		c = ba
		d = bx
		e = 0
		goto a
	}
	cN = 0
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[252])))
	oM = m.Env.PyDict_SetItem(m, oL, cM, ap)
	a = m.M
	if oM < cN {
		b = Z
		c = ba
		d = cN
		e = ap
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cO {
		goto y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cP
	if cP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
y:
	aq = Fn5815(m, Z, cL)
	a = m.M
	if aq == 0 {
		W = Z
		X = ba
		goto d
	}
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[252])))
	oP = m.Env.PyDict_SetItem(m, oO, cL, aq)
	a = m.M
	if 0 <= oP {
		goto aN
	}
	b = Z
	c = ba
	d = 0
	e = aq
	goto a
d:
	nt = 0
	b = W
	c = X
	d = nt
	e = nt
	goto a
aN:
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	bz = m.G1
	KA = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = KA
	oQ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = oQ
	cU = 3
	oR = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[282])))
	U = Fn5814(m, oR, A+48, cU)
	a = m.M
	if U == 0 {
		x = cJ
		y = cU
		goto c
	}
	bA = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[281])))
	cW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[283])))
	ar = 3
	cX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[280])))
	as = Fn5815(m, U, cX)
	a = m.M
	if as == 0 {
		W = U
		X = ar
		goto d
	}
	cY = 0
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[252])))
	oU = m.Env.PyDict_SetItem(m, oT, cX, as)
	a = m.M
	if oU < cY {
		b = U
		c = ar
		d = cY
		e = as
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	at = Fn5815(m, U, cW)
	a = m.M
	if at == 0 {
		W = U
		X = ar
		goto d
	}
	c1 = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[252])))
	oX = m.Env.PyDict_SetItem(m, oW, cW, at)
	a = m.M
	if oX < c1 {
		b = U
		c = ar
		d = c1
		e = at
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
C:
	au = Fn5815(m, U, cV)
	a = m.M
	if au == 0 {
		W = U
		X = ar
		goto d
	}
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[252])))
	o0 = m.Env.PyDict_SetItem(m, oZ, cV, au)
	a = m.M
	if !(0 <= o0) {
		b = U
		c = ar
		d = 0
		e = au
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c4 {
		goto D
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c5
	if c5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	c6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	c8 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = o1
	c9 = 1
	o2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[285])))
	af = Fn5814(m, o2, A+48, c9)
	a = m.M
	if af == 0 {
		x = c9
		y = 5
		goto c
	}
	da = 5
	o3 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[284])))
	av = Fn5815(m, af, db)
	a = m.M
	if av == 0 {
		W = af
		X = da
		goto d
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[252])))
	o6 = m.Env.PyDict_SetItem(m, o5, db, av)
	a = m.M
	if !(0 <= o6) {
		b = af
		c = da
		d = 0
		e = av
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		goto G
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	dg = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = o7
	dh = 1
	o8 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[287])))
	ag = Fn5814(m, o8, A+48, dh)
	a = m.M
	if ag == 0 {
		x = dh
		y = 6
		goto c
	}
	di = 6
	o9 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[286])))
	aw = Fn5815(m, ag, dj)
	a = m.M
	if aw == 0 {
		W = ag
		X = di
		goto d
	}
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[252])))
	pc = m.Env.PyDict_SetItem(m, pb, dj, aw)
	a = m.M
	if !(0 <= pc) {
		b = ag
		c = di
		d = 0
		e = aw
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dk {
		goto H
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl
	if dl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
H:
	dm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dm {
		goto I
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dn
	if dn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	do = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = pd
	dp = 1
	pe = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[289])))
	ah = Fn5814(m, pe, A+48, dp)
	a = m.M
	if ah == 0 {
		x = dp
		y = 7
		goto c
	}
	dq = 7
	pf = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[288])))
	ax = Fn5815(m, ah, dr)
	a = m.M
	if ax == 0 {
		W = ah
		X = dq
		goto d
	}
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[252])))
	pi = m.Env.PyDict_SetItem(m, ph, dr, ax)
	a = m.M
	if !(0 <= pi) {
		b = ah
		c = dq
		d = 0
		e = ax
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ds {
		goto J
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dt
	if dt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto K
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
K:
	dw = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = pj
	dx = 1
	pk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[291])))
	ai = Fn5814(m, pk, A+48, dx)
	a = m.M
	if ai == 0 {
		x = dx
		y = 8
		goto c
	}
	dy = 8
	pl = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[290])))
	ay = Fn5815(m, ai, dz)
	a = m.M
	if ay == 0 {
		W = ai
		X = dy
		goto d
	}
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[252])))
	po = m.Env.PyDict_SetItem(m, pn, dz, ay)
	a = m.M
	if !(0 <= po) {
		b = ai
		c = dy
		d = 0
		e = ay
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	dC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dC {
		goto M
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dD
	if dD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	dE = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = pp
	bB = 1
	pq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[293])))
	aj = Fn5814(m, pq, A+48, bB)
	a = m.M
	if aj == 0 {
		x = bB
		y = 9
		goto c
	}
	dF = 9
	pr = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[292])))
	az = Fn5815(m, aj, dG)
	a = m.M
	if az == 0 {
		W = aj
		X = dF
		goto d
	}
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[252])))
	pu = m.Env.PyDict_SetItem(m, pt, dG, az)
	a = m.M
	if !(0 <= pu) {
		b = aj
		c = dF
		d = 0
		e = az
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dJ {
		goto O
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dK
	if dK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	bC = m.G1
	KB = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = KB
	pv = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[296])))
	V = Fn5814(m, pw, A+48, 3)
	a = m.M
	if V == 0 {
		x = bB
		y = 10
		goto c
	}
	bD = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[295])))
	dM = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[297])))
	aA = 10
	dN = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[294])))
	aB = Fn5815(m, V, dN)
	a = m.M
	if aB == 0 {
		W = V
		X = aA
		goto d
	}
	dO = 0
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[252])))
	pz = m.Env.PyDict_SetItem(m, py, dN, aB)
	a = m.M
	if pz < dO {
		b = V
		c = aA
		d = dO
		e = aB
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dP {
		goto P
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dQ
	if dQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
P:
	aC = Fn5815(m, V, dM)
	a = m.M
	if aC == 0 {
		W = V
		X = aA
		goto d
	}
	dR = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[252])))
	pC = m.Env.PyDict_SetItem(m, pB, dM, aC)
	a = m.M
	if pC < dR {
		b = V
		c = aA
		d = dR
		e = aC
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Q:
	aD = Fn5815(m, V, dL)
	a = m.M
	if aD == 0 {
		W = V
		X = aA
		goto d
	}
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[252])))
	pF = m.Env.PyDict_SetItem(m, pE, dL, aD)
	a = m.M
	if !(0 <= pF) {
		b = V
		c = aA
		d = 0
		e = aD
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dV
	if dV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
R:
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	dY = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = pG
	Y = 1
	pH = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[299])))
	ak = Fn5814(m, pH, A+48, Y)
	a = m.M
	if ak == 0 {
		x = Y
		y = 11
		goto c
	}
	dZ = 11
	pI = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[298])))
	aE = Fn5815(m, ak, d0)
	a = m.M
	if aE == 0 {
		W = ak
		X = dZ
		goto d
	}
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[252])))
	pL = m.Env.PyDict_SetItem(m, pK, d0, aE)
	a = m.M
	if !(0 <= pL) {
		b = ak
		c = dZ
		d = 0
		e = aE
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d1 {
		goto T
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d2
	if d2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d3 {
		goto U
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d4
	if d4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	p = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if p == 0 {
		x = Y
		y = 14
		goto c
	}
	d5 = 0
	C = 14
	d6 = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[300])))
	pN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[301])))
	pO = m.Env.PyDict_SetItem(m, p, pM, pN)
	a = m.M
	if !(d5 <= pO) {
		b = p
		c = C
		d = d5
		e = 0
		goto a
	}
	d7 = 0
	d8 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[302])))
	pQ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[303])))
	pR = m.Env.PyDict_SetItem(m, p, pP, pQ)
	a = m.M
	if !(d7 <= pR) {
		b = p
		c = C
		d = d7
		e = 0
		goto a
	}
	d9 = 0
	ea = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[304])))
	pT = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[305])))
	pU = m.Env.PyDict_SetItem(m, p, pS, pT)
	a = m.M
	if !(d9 <= pU) {
		b = p
		c = C
		d = d9
		e = 0
		goto a
	}
	eb = 0
	ec = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[306])))
	pW = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[307])))
	pX = m.Env.PyDict_SetItem(m, p, pV, pW)
	a = m.M
	if !(eb <= pX) {
		b = p
		c = C
		d = eb
		e = 0
		goto a
	}
	ed = 0
	ee = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[308])))
	pZ = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[309])))
	p0 = m.Env.PyDict_SetItem(m, p, pY, pZ)
	a = m.M
	if !(ed <= p0) {
		b = p
		c = C
		d = ed
		e = 0
		goto a
	}
	ef = 0
	eg = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[310])))
	p2 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[311])))
	p3 = m.Env.PyDict_SetItem(m, p, p1, p2)
	a = m.M
	if !(ef <= p3) {
		b = p
		c = C
		d = ef
		e = 0
		goto a
	}
	eh = 0
	ei = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[312])))
	p5 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[313])))
	p6 = m.Env.PyDict_SetItem(m, p, p4, p5)
	a = m.M
	if !(eh <= p6) {
		b = p
		c = C
		d = eh
		e = 0
		goto a
	}
	ej = 0
	ek = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[314])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[315])))
	p9 = m.Env.PyDict_SetItem(m, p, p7, p8)
	a = m.M
	if !(ej <= p9) {
		b = p
		c = C
		d = ej
		e = 0
		goto a
	}
	el = 0
	em = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[316])))
	qb = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[317])))
	qc = m.Env.PyDict_SetItem(m, p, qa, qb)
	a = m.M
	if !(el <= qc) {
		b = p
		c = C
		d = el
		e = 0
		goto a
	}
	en = 0
	eo = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[318])))
	qe = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[319])))
	qf = m.Env.PyDict_SetItem(m, p, qd, qe)
	a = m.M
	if !(en <= qf) {
		b = p
		c = C
		d = en
		e = 0
		goto a
	}
	ep = 0
	eq = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[320])))
	qh = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[321])))
	qi = m.Env.PyDict_SetItem(m, p, qg, qh)
	a = m.M
	if !(ep <= qi) {
		b = p
		c = C
		d = ep
		e = 0
		goto a
	}
	er = 0
	es = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[322])))
	qk = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[323])))
	ql = m.Env.PyDict_SetItem(m, p, qj, qk)
	a = m.M
	if !(er <= ql) {
		b = p
		c = C
		d = er
		e = 0
		goto a
	}
	et = 0
	eu = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[324])))
	qn = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[325])))
	qo = m.Env.PyDict_SetItem(m, p, qm, qn)
	a = m.M
	if !(et <= qo) {
		b = p
		c = C
		d = et
		e = 0
		goto a
	}
	ev = 0
	ew = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[326])))
	qq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[327])))
	qr = m.Env.PyDict_SetItem(m, p, qp, qq)
	a = m.M
	if !(ev <= qr) {
		b = p
		c = C
		d = ev
		e = 0
		goto a
	}
	ex = 0
	ey = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[328])))
	qt = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[329])))
	qu = m.Env.PyDict_SetItem(m, p, qs, qt)
	a = m.M
	if !(ex <= qu) {
		b = p
		c = C
		d = ex
		e = 0
		goto a
	}
	ez = 0
	eA = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[330])))
	qw = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[331])))
	qx = m.Env.PyDict_SetItem(m, p, qv, qw)
	a = m.M
	if !(ez <= qx) {
		b = p
		c = C
		d = ez
		e = 0
		goto a
	}
	eB = 0
	eC = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[332])))
	qz = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[333])))
	qA = m.Env.PyDict_SetItem(m, p, qy, qz)
	a = m.M
	if !(eB <= qA) {
		b = p
		c = C
		d = eB
		e = 0
		goto a
	}
	eD = 0
	eE = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[334])))
	qC = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[335])))
	qD = m.Env.PyDict_SetItem(m, p, qB, qC)
	a = m.M
	if !(eD <= qD) {
		b = p
		c = C
		d = eD
		e = 0
		goto a
	}
	eF = 0
	eG = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[336])))
	qF = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[337])))
	qG = m.Env.PyDict_SetItem(m, p, qE, qF)
	a = m.M
	if !(eF <= qG) {
		b = p
		c = C
		d = eF
		e = 0
		goto a
	}
	eH = 0
	eI = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[338])))
	qI = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[339])))
	qJ = m.Env.PyDict_SetItem(m, p, qH, qI)
	a = m.M
	if !(eH <= qJ) {
		b = p
		c = C
		d = eH
		e = 0
		goto a
	}
	eJ = 0
	eK = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[340])))
	qL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[341])))
	qM = m.Env.PyDict_SetItem(m, p, qK, qL)
	a = m.M
	if !(eJ <= qM) {
		b = p
		c = C
		d = eJ
		e = 0
		goto a
	}
	eL = 0
	eM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[342])))
	qO = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[343])))
	qP = m.Env.PyDict_SetItem(m, p, qN, qO)
	a = m.M
	if !(eL <= qP) {
		b = p
		c = C
		d = eL
		e = 0
		goto a
	}
	eN = 0
	eO = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[344])))
	qR = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[345])))
	qS = m.Env.PyDict_SetItem(m, p, qQ, qR)
	a = m.M
	if !(eN <= qS) {
		b = p
		c = C
		d = eN
		e = 0
		goto a
	}
	eP = 0
	eQ = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[346])))
	qU = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[347])))
	qV = m.Env.PyDict_SetItem(m, p, qT, qU)
	a = m.M
	if !(eP <= qV) {
		b = p
		c = C
		d = eP
		e = 0
		goto a
	}
	eR = 0
	eS = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[348])))
	qX = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[349])))
	qY = m.Env.PyDict_SetItem(m, p, qW, qX)
	a = m.M
	if !(eR <= qY) {
		b = p
		c = C
		d = eR
		e = 0
		goto a
	}
	eT = 0
	eU = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[350])))
	q0 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[351])))
	q1 = m.Env.PyDict_SetItem(m, p, qZ, q0)
	a = m.M
	if !(eT <= q1) {
		b = p
		c = C
		d = eT
		e = 0
		goto a
	}
	eV = 0
	eW = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[352])))
	q3 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[353])))
	q4 = m.Env.PyDict_SetItem(m, p, q2, q3)
	a = m.M
	if !(eV <= q4) {
		b = p
		c = C
		d = eV
		e = 0
		goto a
	}
	eX = 0
	eY = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[354])))
	q6 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[355])))
	q7 = m.Env.PyDict_SetItem(m, p, q5, q6)
	a = m.M
	if !(eX <= q7) {
		b = p
		c = C
		d = eX
		e = 0
		goto a
	}
	eZ = 0
	e0 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[298])))
	q9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[356])))
	ra = m.Env.PyDict_SetItem(m, p, q8, q9)
	a = m.M
	if !(eZ <= ra) {
		b = p
		c = C
		d = eZ
		e = 0
		goto a
	}
	e1 = 0
	e2 = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[357])))
	rc = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[358])))
	rd = m.Env.PyDict_SetItem(m, p, rb, rc)
	a = m.M
	if !(e1 <= rd) {
		b = p
		c = C
		d = e1
		e = 0
		goto a
	}
	e3 = 0
	e4 = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[359])))
	rf = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[360])))
	rg = m.Env.PyDict_SetItem(m, p, re, rf)
	a = m.M
	if !(e3 <= rg) {
		b = p
		c = C
		d = e3
		e = 0
		goto a
	}
	bE = 0
	e5 = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[361])))
	ri = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[283])))
	rj = m.Env.PyDict_SetItem(m, p, rh, ri)
	a = m.M
	if !(bE <= rj) {
		b = p
		c = C
		d = bE
		e = 0
		goto a
	}
	aK = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[362])))
	rl = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[363])))
	rm = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[252])))
	rn = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[364])))
	w = Fn5816(m, aK+776864, rk, rl, rm, rn)
	a = m.M
	if w == 0 {
		b = p
		c = C
		d = bE
		e = 0
		goto a
	}
	ro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	O = 0
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[365])))
	e6 = m.Env.PyObject_CallObject(m, rq, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = e6
	if e6 == O {
		b = p
		c = C
		d = O
		e = w
		goto a
	}
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[290])))
	e7 = Fn5817(m, rs)
	a = m.M
	if e7 == 0 {
		b = p
		c = 37
		d = O
		e = w
		goto a
	}
	rt = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rt)+8)) = e7
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[290])))
	e8 = Fn5817(m, rv)
	a = m.M
	if e8 == 0 {
		b = p
		c = 49
		d = O
		e = w
		goto a
	}
	rw = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rw)+12)) = e8
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[290])))
	e9 = Fn5817(m, ry)
	a = m.M
	if e9 == 0 {
		b = p
		c = 57
		d = O
		e = w
		goto a
	}
	rz = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rz)+16)) = e9
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[290])))
	fa = Fn5817(m, rB)
	a = m.M
	if fa == 0 {
		b = p
		c = 66
		d = O
		e = w
		goto a
	}
	rC = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rC)+20)) = fa
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[290])))
	fb = Fn5817(m, rE)
	a = m.M
	if fb == 0 {
		b = p
		c = 76
		d = O
		e = w
		goto a
	}
	rF = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rF)+24)) = fb
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[290])))
	fc = Fn5817(m, rH)
	a = m.M
	if fc == 0 {
		b = p
		c = 87
		d = O
		e = w
		goto a
	}
	rI = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rI)+28)) = fc
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[290])))
	fd = Fn5817(m, rK)
	a = m.M
	if fd == 0 {
		b = p
		c = 95
		d = O
		e = w
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rL)+32)) = fd
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[290])))
	fe = Fn5817(m, rN)
	a = m.M
	if fe == 0 {
		b = p
		c = 185
		d = O
		e = w
		goto a
	}
	rO = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rO)+36)) = fe
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[290])))
	ff = Fn5817(m, rQ)
	a = m.M
	if ff == 0 {
		b = p
		c = 193
		d = O
		e = w
		goto a
	}
	rR = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rR)+40)) = ff
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[290])))
	fg = Fn5817(m, rT)
	a = m.M
	if fg == 0 {
		b = p
		c = 203
		d = O
		e = w
		goto a
	}
	rU = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rU)+44)) = fg
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[290])))
	fh = Fn5817(m, rW)
	a = m.M
	if fh == 0 {
		b = p
		c = 212
		d = O
		e = w
		goto a
	}
	rX = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rX)+48)) = fh
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[290])))
	fi = Fn5817(m, rZ)
	a = m.M
	if fi == 0 {
		b = p
		c = 221
		d = O
		e = w
		goto a
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(r0)+52)) = fi
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[290])))
	fj = Fn5817(m, r2)
	a = m.M
	if fj == 0 {
		b = p
		c = 229
		d = O
		e = w
		goto a
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(r3)+56)) = fj
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[290])))
	fk = Fn5817(m, r5)
	a = m.M
	if fk == 0 {
		b = p
		c = 237
		d = O
		e = w
		goto a
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(r6)+60)) = fk
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[290])))
	fl = Fn5817(m, r8)
	a = m.M
	if fl == 0 {
		b = p
		c = 245
		d = O
		e = w
		goto a
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(r9)+64)) = fl
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[290])))
	fm = Fn5817(m, sb)
	a = m.M
	if fm == 0 {
		b = p
		c = 253
		d = O
		e = w
		goto a
	}
	sc = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(sc)+68)) = fm
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[290])))
	fn = Fn5817(m, se)
	a = m.M
	if fn == 0 {
		b = p
		c = 264
		d = O
		e = w
		goto a
	}
	sf = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(sf)+72)) = fn
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[290])))
	fo = Fn5817(m, sh)
	a = m.M
	if fo == 0 {
		b = p
		c = 271
		d = O
		e = w
		goto a
	}
	si = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(si)+76)) = fo
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[290])))
	fp = Fn5817(m, sk)
	a = m.M
	if fp == 0 {
		b = p
		c = 298
		d = O
		e = w
		goto a
	}
	sl = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(sl)+80)) = fp
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[290])))
	fq = Fn5817(m, sn)
	a = m.M
	if fq == 0 {
		b = p
		c = 317
		d = O
		e = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = p
	so = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(so)+84)) = fq
	sp = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = sp + 3103
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	if aL == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	fr = 0
	fs = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[252])))
	sr = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[362])))
	ss = m.Env.PyDict_SetItem(m, sq, sr, w)
	a = m.M
	if !(fr <= ss) {
		f = 14
		g = fr
		h = w
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto V
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fu
	if fu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	n = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if n == 0 {
		x = Y
		y = 375
		goto c
	}
	F = 375
	fv = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[300])))
	su = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[366])))
	sv = m.Env.PyDict_SetItem(m, n, st, su)
	a = m.M
	if !(0 <= sv) {
		f = F
		g = 0
		h = n
		goto b
	}
	fw = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[302])))
	sx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[303])))
	sy = m.Env.PyDict_SetItem(m, n, sw, sx)
	a = m.M
	if !(0 <= sy) {
		f = F
		g = 0
		h = n
		goto b
	}
	fx = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[304])))
	sA = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[367])))
	sB = m.Env.PyDict_SetItem(m, n, sz, sA)
	a = m.M
	if !(0 <= sB) {
		f = F
		g = 0
		h = n
		goto b
	}
	fy = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[306])))
	sD = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[307])))
	sE = m.Env.PyDict_SetItem(m, n, sC, sD)
	a = m.M
	if !(0 <= sE) {
		f = F
		g = 0
		h = n
		goto b
	}
	fz = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[308])))
	sG = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[309])))
	sH = m.Env.PyDict_SetItem(m, n, sF, sG)
	a = m.M
	if !(0 <= sH) {
		f = F
		g = 0
		h = n
		goto b
	}
	fA = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[310])))
	sJ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[311])))
	sK = m.Env.PyDict_SetItem(m, n, sI, sJ)
	a = m.M
	if !(0 <= sK) {
		f = F
		g = 0
		h = n
		goto b
	}
	fB = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[312])))
	sM = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[368])))
	sN = m.Env.PyDict_SetItem(m, n, sL, sM)
	a = m.M
	if !(0 <= sN) {
		f = F
		g = 0
		h = n
		goto b
	}
	fC = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[314])))
	sP = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[369])))
	sQ = m.Env.PyDict_SetItem(m, n, sO, sP)
	a = m.M
	if !(0 <= sQ) {
		f = F
		g = 0
		h = n
		goto b
	}
	fD = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[316])))
	sS = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[317])))
	sT = m.Env.PyDict_SetItem(m, n, sR, sS)
	a = m.M
	if !(0 <= sT) {
		f = F
		g = 0
		h = n
		goto b
	}
	fE = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[318])))
	sV = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[319])))
	sW = m.Env.PyDict_SetItem(m, n, sU, sV)
	a = m.M
	if !(0 <= sW) {
		f = F
		g = 0
		h = n
		goto b
	}
	fF = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[320])))
	sY = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[321])))
	sZ = m.Env.PyDict_SetItem(m, n, sX, sY)
	a = m.M
	if !(0 <= sZ) {
		f = F
		g = 0
		h = n
		goto b
	}
	fG = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[322])))
	s1 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[323])))
	s2 = m.Env.PyDict_SetItem(m, n, s0, s1)
	a = m.M
	if !(0 <= s2) {
		f = F
		g = 0
		h = n
		goto b
	}
	fH = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[324])))
	s4 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[370])))
	s5 = m.Env.PyDict_SetItem(m, n, s3, s4)
	a = m.M
	if !(0 <= s5) {
		f = F
		g = 0
		h = n
		goto b
	}
	fI = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[326])))
	s7 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[371])))
	s8 = m.Env.PyDict_SetItem(m, n, s6, s7)
	a = m.M
	if !(0 <= s8) {
		f = F
		g = 0
		h = n
		goto b
	}
	fJ = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[328])))
	ta = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[372])))
	tb = m.Env.PyDict_SetItem(m, n, s9, ta)
	a = m.M
	if !(0 <= tb) {
		f = F
		g = 0
		h = n
		goto b
	}
	fK = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[330])))
	td = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[331])))
	te = m.Env.PyDict_SetItem(m, n, tc, td)
	a = m.M
	if !(0 <= te) {
		f = F
		g = 0
		h = n
		goto b
	}
	fL = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[332])))
	tg = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[333])))
	th = m.Env.PyDict_SetItem(m, n, tf, tg)
	a = m.M
	if !(0 <= th) {
		f = F
		g = 0
		h = n
		goto b
	}
	fM = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[334])))
	tj = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[335])))
	tk = m.Env.PyDict_SetItem(m, n, ti, tj)
	a = m.M
	if !(0 <= tk) {
		f = F
		g = 0
		h = n
		goto b
	}
	fN = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[336])))
	tm = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[373])))
	tn = m.Env.PyDict_SetItem(m, n, tl, tm)
	a = m.M
	if !(0 <= tn) {
		f = F
		g = 0
		h = n
		goto b
	}
	fO = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[338])))
	tp = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[339])))
	tq = m.Env.PyDict_SetItem(m, n, to, tp)
	a = m.M
	if !(0 <= tq) {
		f = F
		g = 0
		h = n
		goto b
	}
	fP = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[340])))
	ts = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[341])))
	tt = m.Env.PyDict_SetItem(m, n, tr, ts)
	a = m.M
	if !(0 <= tt) {
		f = F
		g = 0
		h = n
		goto b
	}
	fQ = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[342])))
	tv = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[343])))
	tw = m.Env.PyDict_SetItem(m, n, tu, tv)
	a = m.M
	if !(0 <= tw) {
		f = F
		g = 0
		h = n
		goto b
	}
	fR = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[344])))
	ty = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[345])))
	tz = m.Env.PyDict_SetItem(m, n, tx, ty)
	a = m.M
	if !(0 <= tz) {
		f = F
		g = 0
		h = n
		goto b
	}
	fS = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[346])))
	tB = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[347])))
	tC = m.Env.PyDict_SetItem(m, n, tA, tB)
	a = m.M
	if !(0 <= tC) {
		f = F
		g = 0
		h = n
		goto b
	}
	fT = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[348])))
	tE = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[349])))
	tF = m.Env.PyDict_SetItem(m, n, tD, tE)
	a = m.M
	if !(0 <= tF) {
		f = F
		g = 0
		h = n
		goto b
	}
	fU = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[350])))
	tH = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[351])))
	tI = m.Env.PyDict_SetItem(m, n, tG, tH)
	a = m.M
	if !(0 <= tI) {
		f = F
		g = 0
		h = n
		goto b
	}
	fV = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[352])))
	tK = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[353])))
	tL = m.Env.PyDict_SetItem(m, n, tJ, tK)
	a = m.M
	if !(0 <= tL) {
		f = F
		g = 0
		h = n
		goto b
	}
	fW = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[354])))
	tN = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[355])))
	tO = m.Env.PyDict_SetItem(m, n, tM, tN)
	a = m.M
	if !(0 <= tO) {
		f = F
		g = 0
		h = n
		goto b
	}
	fX = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[298])))
	tQ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[374])))
	tR = m.Env.PyDict_SetItem(m, n, tP, tQ)
	a = m.M
	if !(0 <= tR) {
		f = F
		g = 0
		h = n
		goto b
	}
	fY = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[357])))
	tT = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[375])))
	tU = m.Env.PyDict_SetItem(m, n, tS, tT)
	a = m.M
	if !(0 <= tU) {
		f = F
		g = 0
		h = n
		goto b
	}
	fZ = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[359])))
	tW = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[360])))
	tX = m.Env.PyDict_SetItem(m, n, tV, tW)
	a = m.M
	if !(0 <= tX) {
		f = F
		g = 0
		h = n
		goto b
	}
	f0 = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[361])))
	tZ = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[283])))
	t0 = m.Env.PyDict_SetItem(m, n, tY, tZ)
	a = m.M
	if !(0 <= t0) {
		f = F
		g = 0
		h = n
		goto b
	}
	aM = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[376])))
	t2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[363])))
	t3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[252])))
	t4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[377])))
	q = Fn5816(m, aM+776880, t1, t2, t3, t4)
	a = m.M
	if q == 0 {
		f = F
		g = 0
		h = n
		goto b
	}
	t5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	H = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[378])))
	f1 = m.Env.PyObject_CallObject(m, t7, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = f1
	f2 = 375
	if f1 == H {
		b = q
		c = f2
		d = H
		e = n
		goto a
	}
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[288])))
	f3 = Fn5817(m, t9)
	a = m.M
	if f3 == 0 {
		b = q
		c = 386
		d = H
		e = n
		goto a
	}
	ua = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(ua)+8)) = f3
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[290])))
	f4 = Fn5817(m, uc)
	a = m.M
	if f4 == 0 {
		b = q
		c = 398
		d = H
		e = n
		goto a
	}
	ud = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(ud)+12)) = f4
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[290])))
	f5 = Fn5817(m, uf)
	a = m.M
	if f5 == 0 {
		b = q
		c = 413
		d = H
		e = n
		goto a
	}
	ug = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(ug)+16)) = f5
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[290])))
	f6 = Fn5817(m, ui)
	a = m.M
	if f6 == 0 {
		b = q
		c = 421
		d = H
		e = n
		goto a
	}
	uj = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uj)+20)) = f6
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[290])))
	f7 = Fn5817(m, ul)
	a = m.M
	if f7 == 0 {
		b = q
		c = 430
		d = H
		e = n
		goto a
	}
	um = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(um)+24)) = f7
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[290])))
	f8 = Fn5817(m, uo)
	a = m.M
	if f8 == 0 {
		b = q
		c = 440
		d = H
		e = n
		goto a
	}
	up = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(up)+28)) = f8
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[290])))
	f9 = Fn5817(m, ur)
	a = m.M
	if f9 == 0 {
		b = q
		c = 451
		d = H
		e = n
		goto a
	}
	us = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(us)+32)) = f9
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[290])))
	ga = Fn5817(m, uu)
	a = m.M
	if ga == 0 {
		b = q
		c = 462
		d = H
		e = n
		goto a
	}
	uv = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uv)+36)) = ga
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[290])))
	gb = Fn5817(m, ux)
	a = m.M
	if gb == 0 {
		b = q
		c = 561
		d = H
		e = n
		goto a
	}
	uy = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uy)+40)) = gb
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[290])))
	gc = Fn5817(m, uA)
	a = m.M
	if gc == 0 {
		b = q
		c = 569
		d = H
		e = n
		goto a
	}
	uB = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uB)+44)) = gc
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[290])))
	gd = Fn5817(m, uD)
	a = m.M
	if gd == 0 {
		b = q
		c = 577
		d = H
		e = n
		goto a
	}
	uE = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uE)+48)) = gd
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[290])))
	ge = Fn5817(m, uG)
	a = m.M
	if ge == 0 {
		b = q
		c = 586
		d = H
		e = n
		goto a
	}
	uH = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uH)+52)) = ge
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[290])))
	gf = Fn5817(m, uJ)
	a = m.M
	if gf == 0 {
		b = q
		c = 595
		d = H
		e = n
		goto a
	}
	uK = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uK)+56)) = gf
	uL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[290])))
	gg = Fn5817(m, uM)
	a = m.M
	if gg == 0 {
		b = q
		c = 603
		d = H
		e = n
		goto a
	}
	uN = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uN)+60)) = gg
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[290])))
	gh = Fn5817(m, uP)
	a = m.M
	if gh == 0 {
		b = q
		c = 611
		d = H
		e = n
		goto a
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uQ)+64)) = gh
	uR = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[290])))
	gi = Fn5817(m, uS)
	a = m.M
	if gi == 0 {
		b = q
		c = 619
		d = H
		e = n
		goto a
	}
	uT = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uT)+68)) = gi
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[290])))
	gj = Fn5817(m, uV)
	a = m.M
	if gj == 0 {
		b = q
		c = 627
		d = H
		e = n
		goto a
	}
	uW = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uW)+72)) = gj
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[290])))
	gk = Fn5817(m, uY)
	a = m.M
	if gk == 0 {
		b = q
		c = 638
		d = H
		e = n
		goto a
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uZ)+76)) = gk
	u0 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[290])))
	gl = Fn5817(m, u1)
	a = m.M
	if gl == 0 {
		b = q
		c = 645
		d = H
		e = n
		goto a
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(u2)+80)) = gl
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[290])))
	gm = Fn5817(m, u4)
	a = m.M
	if gm == 0 {
		b = q
		c = 675
		d = H
		e = n
		goto a
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(u5)+84)) = gm
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[290])))
	gn = Fn5817(m, u7)
	a = m.M
	if gn == 0 {
		b = q
		c = 697
		d = H
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = n
	u8 = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(u8)+88)) = gn
	u9 = m.G2
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = u9 + 3104
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
	if aN == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	gp = 0
	gq = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[252])))
	vb = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[376])))
	vc = m.Env.PyDict_SetItem(m, va, vb, q)
	a = m.M
	if !(gp <= vc) {
		b = q
		c = f2
		d = 0
		e = gp
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	j = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if j == 0 {
		x = Y
		y = 734
		goto c
	}
	gt = 0
	B = 734
	gu = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[300])))
	ve = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[379])))
	vf = m.Env.PyDict_SetItem(m, j, vd, ve)
	a = m.M
	if !(gt <= vf) {
		b = j
		c = B
		d = gt
		e = 0
		goto a
	}
	gv = 0
	gw = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[302])))
	vh = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[303])))
	vi = m.Env.PyDict_SetItem(m, j, vg, vh)
	a = m.M
	if !(gv <= vi) {
		b = j
		c = B
		d = gv
		e = 0
		goto a
	}
	gx = 0
	gy = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[304])))
	vk = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[305])))
	vl = m.Env.PyDict_SetItem(m, j, vj, vk)
	a = m.M
	if !(gx <= vl) {
		b = j
		c = B
		d = gx
		e = 0
		goto a
	}
	gz = 0
	gA = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[306])))
	vn = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[307])))
	vo = m.Env.PyDict_SetItem(m, j, vm, vn)
	a = m.M
	if !(gz <= vo) {
		b = j
		c = B
		d = gz
		e = 0
		goto a
	}
	gB = 0
	gC = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[308])))
	vq = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[309])))
	vr = m.Env.PyDict_SetItem(m, j, vp, vq)
	a = m.M
	if !(gB <= vr) {
		b = j
		c = B
		d = gB
		e = 0
		goto a
	}
	gD = 0
	gE = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[310])))
	vt = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[311])))
	vu = m.Env.PyDict_SetItem(m, j, vs, vt)
	a = m.M
	if !(gD <= vu) {
		b = j
		c = B
		d = gD
		e = 0
		goto a
	}
	gF = 0
	gG = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[380])))
	vw = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[381])))
	vx = m.Env.PyDict_SetItem(m, j, vv, vw)
	a = m.M
	if !(gF <= vx) {
		b = j
		c = B
		d = gF
		e = 0
		goto a
	}
	gH = 0
	gI = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[312])))
	vz = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[382])))
	vA = m.Env.PyDict_SetItem(m, j, vy, vz)
	a = m.M
	if !(gH <= vA) {
		b = j
		c = B
		d = gH
		e = 0
		goto a
	}
	gJ = 0
	gK = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[314])))
	vC = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[315])))
	vD = m.Env.PyDict_SetItem(m, j, vB, vC)
	a = m.M
	if !(gJ <= vD) {
		b = j
		c = B
		d = gJ
		e = 0
		goto a
	}
	gL = 0
	gM = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[316])))
	vF = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[383])))
	vG = m.Env.PyDict_SetItem(m, j, vE, vF)
	a = m.M
	if !(gL <= vG) {
		b = j
		c = B
		d = gL
		e = 0
		goto a
	}
	gN = 0
	gO = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[318])))
	vI = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[384])))
	vJ = m.Env.PyDict_SetItem(m, j, vH, vI)
	a = m.M
	if !(gN <= vJ) {
		b = j
		c = B
		d = gN
		e = 0
		goto a
	}
	gP = 0
	gQ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[320])))
	vL = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[385])))
	vM = m.Env.PyDict_SetItem(m, j, vK, vL)
	a = m.M
	if !(gP <= vM) {
		b = j
		c = B
		d = gP
		e = 0
		goto a
	}
	gR = 0
	gS = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[322])))
	vO = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[386])))
	vP = m.Env.PyDict_SetItem(m, j, vN, vO)
	a = m.M
	if !(gR <= vP) {
		b = j
		c = B
		d = gR
		e = 0
		goto a
	}
	gT = 0
	gU = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[324])))
	vR = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[325])))
	vS = m.Env.PyDict_SetItem(m, j, vQ, vR)
	a = m.M
	if !(gT <= vS) {
		b = j
		c = B
		d = gT
		e = 0
		goto a
	}
	gV = 0
	gW = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[326])))
	vU = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[327])))
	vV = m.Env.PyDict_SetItem(m, j, vT, vU)
	a = m.M
	if !(gV <= vV) {
		b = j
		c = B
		d = gV
		e = 0
		goto a
	}
	gX = 0
	gY = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[328])))
	vX = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[329])))
	vY = m.Env.PyDict_SetItem(m, j, vW, vX)
	a = m.M
	if !(gX <= vY) {
		b = j
		c = B
		d = gX
		e = 0
		goto a
	}
	gZ = 0
	g0 = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[330])))
	v0 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[331])))
	v1 = m.Env.PyDict_SetItem(m, j, vZ, v0)
	a = m.M
	if !(gZ <= v1) {
		b = j
		c = B
		d = gZ
		e = 0
		goto a
	}
	g1 = 0
	g2 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[332])))
	v3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[333])))
	v4 = m.Env.PyDict_SetItem(m, j, v2, v3)
	a = m.M
	if !(g1 <= v4) {
		b = j
		c = B
		d = g1
		e = 0
		goto a
	}
	g3 = 0
	g4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[334])))
	v6 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[335])))
	v7 = m.Env.PyDict_SetItem(m, j, v5, v6)
	a = m.M
	if !(g3 <= v7) {
		b = j
		c = B
		d = g3
		e = 0
		goto a
	}
	g5 = 0
	g6 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[336])))
	v9 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[373])))
	wa = m.Env.PyDict_SetItem(m, j, v8, v9)
	a = m.M
	if !(g5 <= wa) {
		b = j
		c = B
		d = g5
		e = 0
		goto a
	}
	g7 = 0
	g8 = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[338])))
	wc = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[339])))
	wd = m.Env.PyDict_SetItem(m, j, wb, wc)
	a = m.M
	if !(g7 <= wd) {
		b = j
		c = B
		d = g7
		e = 0
		goto a
	}
	g9 = 0
	ha = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[340])))
	wf = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[341])))
	wg = m.Env.PyDict_SetItem(m, j, we, wf)
	a = m.M
	if !(g9 <= wg) {
		b = j
		c = B
		d = g9
		e = 0
		goto a
	}
	hb = 0
	hc = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[342])))
	wi = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[343])))
	wj = m.Env.PyDict_SetItem(m, j, wh, wi)
	a = m.M
	if !(hb <= wj) {
		b = j
		c = B
		d = hb
		e = 0
		goto a
	}
	hd = 0
	he = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[344])))
	wl = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[345])))
	wm = m.Env.PyDict_SetItem(m, j, wk, wl)
	a = m.M
	if !(hd <= wm) {
		b = j
		c = B
		d = hd
		e = 0
		goto a
	}
	hf = 0
	hg = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[346])))
	wo = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[347])))
	wp = m.Env.PyDict_SetItem(m, j, wn, wo)
	a = m.M
	if !(hf <= wp) {
		b = j
		c = B
		d = hf
		e = 0
		goto a
	}
	hh = 0
	hi = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[348])))
	wr = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[349])))
	ws = m.Env.PyDict_SetItem(m, j, wq, wr)
	a = m.M
	if !(hh <= ws) {
		b = j
		c = B
		d = hh
		e = 0
		goto a
	}
	hj = 0
	hk = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[350])))
	wu = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[351])))
	wv = m.Env.PyDict_SetItem(m, j, wt, wu)
	a = m.M
	if !(hj <= wv) {
		b = j
		c = B
		d = hj
		e = 0
		goto a
	}
	hl = 0
	hm = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[352])))
	wx = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[353])))
	wy = m.Env.PyDict_SetItem(m, j, ww, wx)
	a = m.M
	if !(hl <= wy) {
		b = j
		c = B
		d = hl
		e = 0
		goto a
	}
	hn = 0
	ho = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[354])))
	wA = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[355])))
	wB = m.Env.PyDict_SetItem(m, j, wz, wA)
	a = m.M
	if !(hn <= wB) {
		b = j
		c = B
		d = hn
		e = 0
		goto a
	}
	hp = 0
	hq = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[298])))
	wD = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[356])))
	wE = m.Env.PyDict_SetItem(m, j, wC, wD)
	a = m.M
	if !(hp <= wE) {
		b = j
		c = B
		d = hp
		e = 0
		goto a
	}
	hr = 0
	hs = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[357])))
	wG = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[358])))
	wH = m.Env.PyDict_SetItem(m, j, wF, wG)
	a = m.M
	if !(hr <= wH) {
		b = j
		c = B
		d = hr
		e = 0
		goto a
	}
	ht = 0
	hu = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[359])))
	wJ = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[360])))
	wK = m.Env.PyDict_SetItem(m, j, wI, wJ)
	a = m.M
	if !(ht <= wK) {
		b = j
		c = B
		d = ht
		e = 0
		goto a
	}
	bF = 0
	hv = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[361])))
	wM = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[283])))
	wN = m.Env.PyDict_SetItem(m, j, wL, wM)
	a = m.M
	if !(bF <= wN) {
		b = j
		c = B
		d = bF
		e = 0
		goto a
	}
	aO = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[387])))
	wP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[363])))
	wQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[252])))
	wR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[388])))
	r = Fn5816(m, aO+776896, wO, wP, wQ, wR)
	a = m.M
	if r == 0 {
		b = j
		c = B
		d = bF
		e = 0
		goto a
	}
	wS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	I = 0
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[378])))
	hw = m.Env.PyObject_CallObject(m, wU, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = hw
	if hw == I {
		b = j
		c = B
		d = I
		e = r
		goto a
	}
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[288])))
	hx = Fn5817(m, wW)
	a = m.M
	if hx == 0 {
		b = j
		c = 742
		d = I
		e = r
		goto a
	}
	wX = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(wX)+8)) = hx
	wY = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[290])))
	hy = Fn5817(m, wZ)
	a = m.M
	if hy == 0 {
		b = j
		c = 754
		d = I
		e = r
		goto a
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(w0)+12)) = hy
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[290])))
	hz = Fn5817(m, w2)
	a = m.M
	if hz == 0 {
		b = j
		c = 766
		d = I
		e = r
		goto a
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(w3)+16)) = hz
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[290])))
	hA = Fn5817(m, w5)
	a = m.M
	if hA == 0 {
		b = j
		c = 774
		d = I
		e = r
		goto a
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(w6)+20)) = hA
	w7 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[290])))
	hB = Fn5817(m, w8)
	a = m.M
	if hB == 0 {
		b = j
		c = 783
		d = I
		e = r
		goto a
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(w9)+24)) = hB
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[290])))
	hC = Fn5817(m, xb)
	a = m.M
	if hC == 0 {
		b = j
		c = 793
		d = I
		e = r
		goto a
	}
	xc = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xc)+28)) = hC
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[290])))
	hD = Fn5817(m, xe)
	a = m.M
	if hD == 0 {
		b = j
		c = 812
		d = I
		e = r
		goto a
	}
	xf = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xf)+32)) = hD
	xg = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[290])))
	hE = Fn5817(m, xh)
	a = m.M
	if hE == 0 {
		b = j
		c = 820
		d = I
		e = r
		goto a
	}
	xi = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xi)+36)) = hE
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[290])))
	hF = Fn5817(m, xk)
	a = m.M
	if hF == 0 {
		b = j
		c = 898
		d = I
		e = r
		goto a
	}
	xl = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xl)+40)) = hF
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[290])))
	hG = Fn5817(m, xn)
	a = m.M
	if hG == 0 {
		b = j
		c = 906
		d = I
		e = r
		goto a
	}
	xo = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xo)+44)) = hG
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[290])))
	hH = Fn5817(m, xq)
	a = m.M
	if hH == 0 {
		b = j
		c = 914
		d = I
		e = r
		goto a
	}
	xr = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xr)+48)) = hH
	xs = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[290])))
	hI = Fn5817(m, xt)
	a = m.M
	if hI == 0 {
		b = j
		c = 923
		d = I
		e = r
		goto a
	}
	xu = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xu)+52)) = hI
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[290])))
	hJ = Fn5817(m, xw)
	a = m.M
	if hJ == 0 {
		b = j
		c = 932
		d = I
		e = r
		goto a
	}
	xx = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xx)+56)) = hJ
	xy = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[290])))
	hK = Fn5817(m, xz)
	a = m.M
	if hK == 0 {
		b = j
		c = 940
		d = I
		e = r
		goto a
	}
	xA = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xA)+60)) = hK
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[290])))
	hL = Fn5817(m, xC)
	a = m.M
	if hL == 0 {
		b = j
		c = 948
		d = I
		e = r
		goto a
	}
	xD = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xD)+64)) = hL
	xE = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[290])))
	hM = Fn5817(m, xF)
	a = m.M
	if hM == 0 {
		b = j
		c = 956
		d = I
		e = r
		goto a
	}
	xG = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xG)+68)) = hM
	xH = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[290])))
	hN = Fn5817(m, xI)
	a = m.M
	if hN == 0 {
		b = j
		c = 964
		d = I
		e = r
		goto a
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xJ)+72)) = hN
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[290])))
	hO = Fn5817(m, xL)
	a = m.M
	if hO == 0 {
		b = j
		c = 975
		d = I
		e = r
		goto a
	}
	xM = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xM)+76)) = hO
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[290])))
	hP = Fn5817(m, xO)
	a = m.M
	if hP == 0 {
		b = j
		c = 982
		d = I
		e = r
		goto a
	}
	xP = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xP)+80)) = hP
	xQ = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[290])))
	hQ = Fn5817(m, xR)
	a = m.M
	if hQ == 0 {
		b = j
		c = 1009
		d = I
		e = r
		goto a
	}
	xS = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xS)+84)) = hQ
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[290])))
	hR = Fn5817(m, xU)
	a = m.M
	if hR == 0 {
		b = j
		c = 1028
		d = I
		e = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = j
	xV = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xV)+88)) = hR
	xW = m.G2
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = xW + 3105
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aP + 1
	if aP == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	hS = 0
	hT = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[252])))
	xY = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[387])))
	xZ = m.Env.PyDict_SetItem(m, xX, xY, r)
	a = m.M
	if !(hS <= xZ) {
		f = 734
		g = hS
		h = r
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hU {
		goto X
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hV
	if hV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	o = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if o == 0 {
		x = Y
		y = 1066
		goto c
	}
	G = 1066
	hW = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[300])))
	x1 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[379])))
	x2 = m.Env.PyDict_SetItem(m, o, x0, x1)
	a = m.M
	if !(0 <= x2) {
		f = G
		g = 0
		h = o
		goto b
	}
	hX = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[302])))
	x4 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[303])))
	x5 = m.Env.PyDict_SetItem(m, o, x3, x4)
	a = m.M
	if !(0 <= x5) {
		f = G
		g = 0
		h = o
		goto b
	}
	hY = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[304])))
	x7 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[305])))
	x8 = m.Env.PyDict_SetItem(m, o, x6, x7)
	a = m.M
	if !(0 <= x8) {
		f = G
		g = 0
		h = o
		goto b
	}
	hZ = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[306])))
	ya = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[307])))
	yb = m.Env.PyDict_SetItem(m, o, x9, ya)
	a = m.M
	if !(0 <= yb) {
		f = G
		g = 0
		h = o
		goto b
	}
	h0 = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[308])))
	yd = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[309])))
	ye = m.Env.PyDict_SetItem(m, o, yc, yd)
	a = m.M
	if !(0 <= ye) {
		f = G
		g = 0
		h = o
		goto b
	}
	h1 = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[310])))
	yg = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[311])))
	yh = m.Env.PyDict_SetItem(m, o, yf, yg)
	a = m.M
	if !(0 <= yh) {
		f = G
		g = 0
		h = o
		goto b
	}
	h2 = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[312])))
	yj = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[382])))
	yk = m.Env.PyDict_SetItem(m, o, yi, yj)
	a = m.M
	if !(0 <= yk) {
		f = G
		g = 0
		h = o
		goto b
	}
	h3 = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[314])))
	ym = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[315])))
	yn = m.Env.PyDict_SetItem(m, o, yl, ym)
	a = m.M
	if !(0 <= yn) {
		f = G
		g = 0
		h = o
		goto b
	}
	h4 = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[316])))
	yp = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[383])))
	yq = m.Env.PyDict_SetItem(m, o, yo, yp)
	a = m.M
	if !(0 <= yq) {
		f = G
		g = 0
		h = o
		goto b
	}
	h5 = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[318])))
	ys = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[384])))
	yt = m.Env.PyDict_SetItem(m, o, yr, ys)
	a = m.M
	if !(0 <= yt) {
		f = G
		g = 0
		h = o
		goto b
	}
	h6 = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[320])))
	yv = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[385])))
	yw = m.Env.PyDict_SetItem(m, o, yu, yv)
	a = m.M
	if !(0 <= yw) {
		f = G
		g = 0
		h = o
		goto b
	}
	h7 = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[322])))
	yy = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[386])))
	yz = m.Env.PyDict_SetItem(m, o, yx, yy)
	a = m.M
	if !(0 <= yz) {
		f = G
		g = 0
		h = o
		goto b
	}
	h8 = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[324])))
	yB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[325])))
	yC = m.Env.PyDict_SetItem(m, o, yA, yB)
	a = m.M
	if !(0 <= yC) {
		f = G
		g = 0
		h = o
		goto b
	}
	h9 = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[326])))
	yE = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[327])))
	yF = m.Env.PyDict_SetItem(m, o, yD, yE)
	a = m.M
	if !(0 <= yF) {
		f = G
		g = 0
		h = o
		goto b
	}
	ia = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[328])))
	yH = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[329])))
	yI = m.Env.PyDict_SetItem(m, o, yG, yH)
	a = m.M
	if !(0 <= yI) {
		f = G
		g = 0
		h = o
		goto b
	}
	ib = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[330])))
	yK = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[331])))
	yL = m.Env.PyDict_SetItem(m, o, yJ, yK)
	a = m.M
	if !(0 <= yL) {
		f = G
		g = 0
		h = o
		goto b
	}
	ic = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[332])))
	yN = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[333])))
	yO = m.Env.PyDict_SetItem(m, o, yM, yN)
	a = m.M
	if !(0 <= yO) {
		f = G
		g = 0
		h = o
		goto b
	}
	id = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[334])))
	yQ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[335])))
	yR = m.Env.PyDict_SetItem(m, o, yP, yQ)
	a = m.M
	if !(0 <= yR) {
		f = G
		g = 0
		h = o
		goto b
	}
	ie = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[336])))
	yT = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[373])))
	yU = m.Env.PyDict_SetItem(m, o, yS, yT)
	a = m.M
	if !(0 <= yU) {
		f = G
		g = 0
		h = o
		goto b
	}
	ig = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[338])))
	yW = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[339])))
	yX = m.Env.PyDict_SetItem(m, o, yV, yW)
	a = m.M
	if !(0 <= yX) {
		f = G
		g = 0
		h = o
		goto b
	}
	ih = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[340])))
	yZ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[341])))
	y0 = m.Env.PyDict_SetItem(m, o, yY, yZ)
	a = m.M
	if !(0 <= y0) {
		f = G
		g = 0
		h = o
		goto b
	}
	ii = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[342])))
	y2 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[343])))
	y3 = m.Env.PyDict_SetItem(m, o, y1, y2)
	a = m.M
	if !(0 <= y3) {
		f = G
		g = 0
		h = o
		goto b
	}
	ij = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[344])))
	y5 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[345])))
	y6 = m.Env.PyDict_SetItem(m, o, y4, y5)
	a = m.M
	if !(0 <= y6) {
		f = G
		g = 0
		h = o
		goto b
	}
	ik = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[346])))
	y8 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[347])))
	y9 = m.Env.PyDict_SetItem(m, o, y7, y8)
	a = m.M
	if !(0 <= y9) {
		f = G
		g = 0
		h = o
		goto b
	}
	il = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[348])))
	zb = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[349])))
	zc = m.Env.PyDict_SetItem(m, o, za, zb)
	a = m.M
	if !(0 <= zc) {
		f = G
		g = 0
		h = o
		goto b
	}
	im = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[350])))
	ze = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[351])))
	zf = m.Env.PyDict_SetItem(m, o, zd, ze)
	a = m.M
	if !(0 <= zf) {
		f = G
		g = 0
		h = o
		goto b
	}
	in = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[352])))
	zh = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[353])))
	zi = m.Env.PyDict_SetItem(m, o, zg, zh)
	a = m.M
	if !(0 <= zi) {
		f = G
		g = 0
		h = o
		goto b
	}
	io = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[354])))
	zk = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[355])))
	zl = m.Env.PyDict_SetItem(m, o, zj, zk)
	a = m.M
	if !(0 <= zl) {
		f = G
		g = 0
		h = o
		goto b
	}
	ip = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[298])))
	zn = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[356])))
	zo = m.Env.PyDict_SetItem(m, o, zm, zn)
	a = m.M
	if !(0 <= zo) {
		f = G
		g = 0
		h = o
		goto b
	}
	iq = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[357])))
	zq = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[358])))
	zr = m.Env.PyDict_SetItem(m, o, zp, zq)
	a = m.M
	if !(0 <= zr) {
		f = G
		g = 0
		h = o
		goto b
	}
	ir = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[359])))
	zt = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[360])))
	zu = m.Env.PyDict_SetItem(m, o, zs, zt)
	a = m.M
	if !(0 <= zu) {
		f = G
		g = 0
		h = o
		goto b
	}
	is = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[361])))
	zw = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[283])))
	zx = m.Env.PyDict_SetItem(m, o, zv, zw)
	a = m.M
	if !(0 <= zx) {
		f = G
		g = 0
		h = o
		goto b
	}
	aQ = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[389])))
	zz = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[363])))
	zA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[252])))
	zB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[390])))
	s = Fn5816(m, aQ+776912, zy, zz, zA, zB)
	a = m.M
	if s == 0 {
		f = G
		g = 0
		h = o
		goto b
	}
	zC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	J = 0
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[378])))
	it = m.Env.PyObject_CallObject(m, zE, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = it
	iu = 1066
	if it == J {
		b = s
		c = iu
		d = J
		e = o
		goto a
	}
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[288])))
	iv = Fn5817(m, zG)
	a = m.M
	if iv == 0 {
		b = s
		c = 1074
		d = J
		e = o
		goto a
	}
	zH = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zH)+8)) = iv
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[290])))
	iw = Fn5817(m, zJ)
	a = m.M
	if iw == 0 {
		b = s
		c = 1086
		d = J
		e = o
		goto a
	}
	zK = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zK)+12)) = iw
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[290])))
	ix = Fn5817(m, zM)
	a = m.M
	if ix == 0 {
		b = s
		c = 1098
		d = J
		e = o
		goto a
	}
	zN = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zN)+16)) = ix
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[290])))
	iy = Fn5817(m, zP)
	a = m.M
	if iy == 0 {
		b = s
		c = 1106
		d = J
		e = o
		goto a
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zQ)+20)) = iy
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[290])))
	iz = Fn5817(m, zS)
	a = m.M
	if iz == 0 {
		b = s
		c = 1115
		d = J
		e = o
		goto a
	}
	zT = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zT)+24)) = iz
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[290])))
	iA = Fn5817(m, zV)
	a = m.M
	if iA == 0 {
		b = s
		c = 1125
		d = J
		e = o
		goto a
	}
	zW = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zW)+28)) = iA
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[290])))
	iB = Fn5817(m, zY)
	a = m.M
	if iB == 0 {
		b = s
		c = 1133
		d = J
		e = o
		goto a
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zZ)+32)) = iB
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[290])))
	iC = Fn5817(m, z1)
	a = m.M
	if iC == 0 {
		b = s
		c = 1141
		d = J
		e = o
		goto a
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(z2)+36)) = iC
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[290])))
	iD = Fn5817(m, z4)
	a = m.M
	if iD == 0 {
		b = s
		c = 1219
		d = J
		e = o
		goto a
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(z5)+40)) = iD
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[290])))
	iE = Fn5817(m, z7)
	a = m.M
	if iE == 0 {
		b = s
		c = 1227
		d = J
		e = o
		goto a
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(z8)+44)) = iE
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[290])))
	iF = Fn5817(m, Aa)
	a = m.M
	if iF == 0 {
		b = s
		c = 1235
		d = J
		e = o
		goto a
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Ab)+48)) = iF
	Ac = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[290])))
	iG = Fn5817(m, Ad)
	a = m.M
	if iG == 0 {
		b = s
		c = 1244
		d = J
		e = o
		goto a
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Ae)+52)) = iG
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[290])))
	iH = Fn5817(m, Ag)
	a = m.M
	if iH == 0 {
		b = s
		c = 1253
		d = J
		e = o
		goto a
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Ah)+56)) = iH
	Ai = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[290])))
	iI = Fn5817(m, Aj)
	a = m.M
	if iI == 0 {
		b = s
		c = 1261
		d = J
		e = o
		goto a
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Ak)+60)) = iI
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[290])))
	iJ = Fn5817(m, Am)
	a = m.M
	if iJ == 0 {
		b = s
		c = 1269
		d = J
		e = o
		goto a
	}
	An = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(An)+64)) = iJ
	Ao = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[290])))
	iK = Fn5817(m, Ap)
	a = m.M
	if iK == 0 {
		b = s
		c = 1277
		d = J
		e = o
		goto a
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Aq)+68)) = iK
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[290])))
	iL = Fn5817(m, As)
	a = m.M
	if iL == 0 {
		b = s
		c = 1285
		d = J
		e = o
		goto a
	}
	At = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(At)+72)) = iL
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[290])))
	iM = Fn5817(m, Av)
	a = m.M
	if iM == 0 {
		b = s
		c = 1296
		d = J
		e = o
		goto a
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Aw)+76)) = iM
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[290])))
	iN = Fn5817(m, Ay)
	a = m.M
	if iN == 0 {
		b = s
		c = 1303
		d = J
		e = o
		goto a
	}
	Az = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Az)+80)) = iN
	AA = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[290])))
	iO = Fn5817(m, AB)
	a = m.M
	if iO == 0 {
		b = s
		c = 1330
		d = J
		e = o
		goto a
	}
	AC = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(AC)+84)) = iO
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[290])))
	iP = Fn5817(m, AE)
	a = m.M
	if iP == 0 {
		b = s
		c = 1349
		d = J
		e = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = o
	AF = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(AF)+88)) = iP
	AG = m.G2
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = AG + 3106
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aR + 1
	if aR == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	iQ = 0
	iR = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[252])))
	AI = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[389])))
	AJ = m.Env.PyDict_SetItem(m, AH, AI, s)
	a = m.M
	if !(iQ <= AJ) {
		b = s
		c = iu
		d = 0
		e = iQ
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iS {
		goto Y
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iT
	if iT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	i = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if i == 0 {
		x = Y
		y = 1386
		goto c
	}
	iU = 0
	z = 1386
	iV = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[300])))
	AL = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[379])))
	AM = m.Env.PyDict_SetItem(m, i, AK, AL)
	a = m.M
	if !(iU <= AM) {
		b = i
		c = z
		d = iU
		e = 0
		goto a
	}
	iW = 0
	iX = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[302])))
	AO = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[303])))
	AP = m.Env.PyDict_SetItem(m, i, AN, AO)
	a = m.M
	if !(iW <= AP) {
		b = i
		c = z
		d = iW
		e = 0
		goto a
	}
	iY = 0
	iZ = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[391])))
	AR = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[392])))
	AS = m.Env.PyDict_SetItem(m, i, AQ, AR)
	a = m.M
	if !(iY <= AS) {
		b = i
		c = z
		d = iY
		e = 0
		goto a
	}
	i0 = 0
	i1 = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[393])))
	AU = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[394])))
	AV = m.Env.PyDict_SetItem(m, i, AT, AU)
	a = m.M
	if !(i0 <= AV) {
		b = i
		c = z
		d = i0
		e = 0
		goto a
	}
	i2 = 0
	i3 = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[304])))
	AX = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[305])))
	AY = m.Env.PyDict_SetItem(m, i, AW, AX)
	a = m.M
	if !(i2 <= AY) {
		b = i
		c = z
		d = i2
		e = 0
		goto a
	}
	i4 = 0
	i5 = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[306])))
	A0 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[307])))
	A1 = m.Env.PyDict_SetItem(m, i, AZ, A0)
	a = m.M
	if !(i4 <= A1) {
		b = i
		c = z
		d = i4
		e = 0
		goto a
	}
	i6 = 0
	i7 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[308])))
	A3 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[309])))
	A4 = m.Env.PyDict_SetItem(m, i, A2, A3)
	a = m.M
	if !(i6 <= A4) {
		b = i
		c = z
		d = i6
		e = 0
		goto a
	}
	i8 = 0
	i9 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[310])))
	A6 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[311])))
	A7 = m.Env.PyDict_SetItem(m, i, A5, A6)
	a = m.M
	if !(i8 <= A7) {
		b = i
		c = z
		d = i8
		e = 0
		goto a
	}
	ja = 0
	jb = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[312])))
	A9 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[382])))
	Ba = m.Env.PyDict_SetItem(m, i, A8, A9)
	a = m.M
	if !(ja <= Ba) {
		b = i
		c = z
		d = ja
		e = 0
		goto a
	}
	jc = 0
	jd = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[314])))
	Bc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[315])))
	Bd = m.Env.PyDict_SetItem(m, i, Bb, Bc)
	a = m.M
	if !(jc <= Bd) {
		b = i
		c = z
		d = jc
		e = 0
		goto a
	}
	je = 0
	jf = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[316])))
	Bf = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[383])))
	Bg = m.Env.PyDict_SetItem(m, i, Be, Bf)
	a = m.M
	if !(je <= Bg) {
		b = i
		c = z
		d = je
		e = 0
		goto a
	}
	jg = 0
	jh = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[318])))
	Bi = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[384])))
	Bj = m.Env.PyDict_SetItem(m, i, Bh, Bi)
	a = m.M
	if !(jg <= Bj) {
		b = i
		c = z
		d = jg
		e = 0
		goto a
	}
	ji = 0
	jj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[320])))
	Bl = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[385])))
	Bm = m.Env.PyDict_SetItem(m, i, Bk, Bl)
	a = m.M
	if !(ji <= Bm) {
		b = i
		c = z
		d = ji
		e = 0
		goto a
	}
	jk = 0
	jl = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[322])))
	Bo = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[386])))
	Bp = m.Env.PyDict_SetItem(m, i, Bn, Bo)
	a = m.M
	if !(jk <= Bp) {
		b = i
		c = z
		d = jk
		e = 0
		goto a
	}
	jm = 0
	jn = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[324])))
	Br = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[325])))
	Bs = m.Env.PyDict_SetItem(m, i, Bq, Br)
	a = m.M
	if !(jm <= Bs) {
		b = i
		c = z
		d = jm
		e = 0
		goto a
	}
	jo = 0
	jp = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[326])))
	Bu = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[327])))
	Bv = m.Env.PyDict_SetItem(m, i, Bt, Bu)
	a = m.M
	if !(jo <= Bv) {
		b = i
		c = z
		d = jo
		e = 0
		goto a
	}
	jq = 0
	jr = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[328])))
	Bx = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[329])))
	By = m.Env.PyDict_SetItem(m, i, Bw, Bx)
	a = m.M
	if !(jq <= By) {
		b = i
		c = z
		d = jq
		e = 0
		goto a
	}
	js = 0
	jt = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[330])))
	BA = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[331])))
	BB = m.Env.PyDict_SetItem(m, i, Bz, BA)
	a = m.M
	if !(js <= BB) {
		b = i
		c = z
		d = js
		e = 0
		goto a
	}
	ju = 0
	jv = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[332])))
	BD = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[333])))
	BE = m.Env.PyDict_SetItem(m, i, BC, BD)
	a = m.M
	if !(ju <= BE) {
		b = i
		c = z
		d = ju
		e = 0
		goto a
	}
	jw = 0
	jx = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[334])))
	BG = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[335])))
	BH = m.Env.PyDict_SetItem(m, i, BF, BG)
	a = m.M
	if !(jw <= BH) {
		b = i
		c = z
		d = jw
		e = 0
		goto a
	}
	jy = 0
	jz = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[336])))
	BJ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[373])))
	BK = m.Env.PyDict_SetItem(m, i, BI, BJ)
	a = m.M
	if !(jy <= BK) {
		b = i
		c = z
		d = jy
		e = 0
		goto a
	}
	jA = 0
	jB = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[338])))
	BM = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[339])))
	BN = m.Env.PyDict_SetItem(m, i, BL, BM)
	a = m.M
	if !(jA <= BN) {
		b = i
		c = z
		d = jA
		e = 0
		goto a
	}
	jC = 0
	jD = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[340])))
	BP = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[341])))
	BQ = m.Env.PyDict_SetItem(m, i, BO, BP)
	a = m.M
	if !(jC <= BQ) {
		b = i
		c = z
		d = jC
		e = 0
		goto a
	}
	jE = 0
	jF = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[342])))
	BS = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[343])))
	BT = m.Env.PyDict_SetItem(m, i, BR, BS)
	a = m.M
	if !(jE <= BT) {
		b = i
		c = z
		d = jE
		e = 0
		goto a
	}
	jG = 0
	jH = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[344])))
	BV = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[345])))
	BW = m.Env.PyDict_SetItem(m, i, BU, BV)
	a = m.M
	if !(jG <= BW) {
		b = i
		c = z
		d = jG
		e = 0
		goto a
	}
	jI = 0
	jJ = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[346])))
	BY = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[347])))
	BZ = m.Env.PyDict_SetItem(m, i, BX, BY)
	a = m.M
	if !(jI <= BZ) {
		b = i
		c = z
		d = jI
		e = 0
		goto a
	}
	jK = 0
	jL = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[348])))
	B1 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[349])))
	B2 = m.Env.PyDict_SetItem(m, i, B0, B1)
	a = m.M
	if !(jK <= B2) {
		b = i
		c = z
		d = jK
		e = 0
		goto a
	}
	jM = 0
	jN = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[350])))
	B4 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[351])))
	B5 = m.Env.PyDict_SetItem(m, i, B3, B4)
	a = m.M
	if !(jM <= B5) {
		b = i
		c = z
		d = jM
		e = 0
		goto a
	}
	jO = 0
	jP = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[352])))
	B7 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[353])))
	B8 = m.Env.PyDict_SetItem(m, i, B6, B7)
	a = m.M
	if !(jO <= B8) {
		b = i
		c = z
		d = jO
		e = 0
		goto a
	}
	jQ = 0
	jR = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[354])))
	Ca = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[355])))
	Cb = m.Env.PyDict_SetItem(m, i, B9, Ca)
	a = m.M
	if !(jQ <= Cb) {
		b = i
		c = z
		d = jQ
		e = 0
		goto a
	}
	jS = 0
	jT = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[298])))
	Cd = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[356])))
	Ce = m.Env.PyDict_SetItem(m, i, Cc, Cd)
	a = m.M
	if !(jS <= Ce) {
		b = i
		c = z
		d = jS
		e = 0
		goto a
	}
	jU = 0
	jV = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[357])))
	Cg = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[358])))
	Ch = m.Env.PyDict_SetItem(m, i, Cf, Cg)
	a = m.M
	if !(jU <= Ch) {
		b = i
		c = z
		d = jU
		e = 0
		goto a
	}
	jW = 0
	jX = m.G1
	Ci = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[359])))
	Cj = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[360])))
	Ck = m.Env.PyDict_SetItem(m, i, Ci, Cj)
	a = m.M
	if !(jW <= Ck) {
		b = i
		c = z
		d = jW
		e = 0
		goto a
	}
	bG = 0
	jY = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[361])))
	Cm = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[283])))
	Cn = m.Env.PyDict_SetItem(m, i, Cl, Cm)
	a = m.M
	if !(bG <= Cn) {
		b = i
		c = z
		d = bG
		e = 0
		goto a
	}
	aS = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[395])))
	Cp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[363])))
	Cq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[252])))
	Cr = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[396])))
	t = Fn5816(m, aS+776928, Co, Cp, Cq, Cr)
	a = m.M
	if t == 0 {
		b = i
		c = z
		d = bG
		e = 0
		goto a
	}
	Cs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	K = 0
	Ct = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[378])))
	jZ = m.Env.PyObject_CallObject(m, Cu, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = jZ
	if jZ == K {
		b = i
		c = z
		d = K
		e = t
		goto a
	}
	Cv = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[288])))
	j0 = Fn5817(m, Cw)
	a = m.M
	if j0 == 0 {
		b = i
		c = 1394
		d = K
		e = t
		goto a
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Cx)+8)) = j0
	Cy = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[290])))
	j1 = Fn5817(m, Cz)
	a = m.M
	if j1 == 0 {
		b = i
		c = 1406
		d = K
		e = t
		goto a
	}
	CA = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CA)+12)) = j1
	CB = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[290])))
	j2 = Fn5817(m, CC)
	a = m.M
	if j2 == 0 {
		b = i
		c = 1441
		d = K
		e = t
		goto a
	}
	CD = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CD)+16)) = j2
	CE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[290])))
	j3 = Fn5817(m, CF)
	a = m.M
	if j3 == 0 {
		b = i
		c = 1449
		d = K
		e = t
		goto a
	}
	CG = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CG)+20)) = j3
	CH = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[290])))
	j4 = Fn5817(m, CI)
	a = m.M
	if j4 == 0 {
		b = i
		c = 1458
		d = K
		e = t
		goto a
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CJ)+24)) = j4
	CK = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[290])))
	j5 = Fn5817(m, CL)
	a = m.M
	if j5 == 0 {
		b = i
		c = 1468
		d = K
		e = t
		goto a
	}
	CM = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CM)+28)) = j5
	CN = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[290])))
	j6 = Fn5817(m, CO)
	a = m.M
	if j6 == 0 {
		b = i
		c = 1476
		d = K
		e = t
		goto a
	}
	CP = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CP)+32)) = j6
	CQ = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[290])))
	j7 = Fn5817(m, CR)
	a = m.M
	if j7 == 0 {
		b = i
		c = 1484
		d = K
		e = t
		goto a
	}
	CS = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CS)+36)) = j7
	CT = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[290])))
	j8 = Fn5817(m, CU)
	a = m.M
	if j8 == 0 {
		b = i
		c = 1562
		d = K
		e = t
		goto a
	}
	CV = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CV)+40)) = j8
	CW = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[290])))
	j9 = Fn5817(m, CX)
	a = m.M
	if j9 == 0 {
		b = i
		c = 1570
		d = K
		e = t
		goto a
	}
	CY = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CY)+44)) = j9
	CZ = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[290])))
	ka = Fn5817(m, C0)
	a = m.M
	if ka == 0 {
		b = i
		c = 1578
		d = K
		e = t
		goto a
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(C1)+48)) = ka
	C2 = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[290])))
	kb = Fn5817(m, C3)
	a = m.M
	if kb == 0 {
		b = i
		c = 1587
		d = K
		e = t
		goto a
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(C4)+52)) = kb
	C5 = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[290])))
	kc = Fn5817(m, C6)
	a = m.M
	if kc == 0 {
		b = i
		c = 1596
		d = K
		e = t
		goto a
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(C7)+56)) = kc
	C8 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[290])))
	kd = Fn5817(m, C9)
	a = m.M
	if kd == 0 {
		b = i
		c = 1604
		d = K
		e = t
		goto a
	}
	Da = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Da)+60)) = kd
	Db = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[290])))
	ke = Fn5817(m, Dc)
	a = m.M
	if ke == 0 {
		b = i
		c = 1612
		d = K
		e = t
		goto a
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dd)+64)) = ke
	De = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[290])))
	kf = Fn5817(m, Df)
	a = m.M
	if kf == 0 {
		b = i
		c = 1620
		d = K
		e = t
		goto a
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dg)+68)) = kf
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[290])))
	kg = Fn5817(m, Di)
	a = m.M
	if kg == 0 {
		b = i
		c = 1628
		d = K
		e = t
		goto a
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dj)+72)) = kg
	Dk = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[290])))
	kh = Fn5817(m, Dl)
	a = m.M
	if kh == 0 {
		b = i
		c = 1639
		d = K
		e = t
		goto a
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dm)+76)) = kh
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[290])))
	ki = Fn5817(m, Do)
	a = m.M
	if ki == 0 {
		b = i
		c = 1646
		d = K
		e = t
		goto a
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dp)+80)) = ki
	Dq = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[290])))
	kj = Fn5817(m, Dr)
	a = m.M
	if kj == 0 {
		b = i
		c = 1673
		d = K
		e = t
		goto a
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Ds)+84)) = kj
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[290])))
	kk = Fn5817(m, Du)
	a = m.M
	if kk == 0 {
		b = i
		c = 1692
		d = K
		e = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = i
	Dv = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dv)+88)) = kk
	Dw = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = Dw + 3107
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
	if aT == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	kl = 0
	km = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[252])))
	Dy = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[395])))
	Dz = m.Env.PyDict_SetItem(m, Dx, Dy, t)
	a = m.M
	if !(kl <= Dz) {
		f = 1386
		g = kl
		h = t
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kn {
		goto Z
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ko
	if ko != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	k = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if k == 0 {
		x = Y
		y = 1731
		goto c
	}
	D = 1731
	kp = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[300])))
	DB = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[379])))
	DC = m.Env.PyDict_SetItem(m, k, DA, DB)
	a = m.M
	if !(0 <= DC) {
		f = D
		g = 0
		h = k
		goto b
	}
	kq = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[302])))
	DE = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[303])))
	DF = m.Env.PyDict_SetItem(m, k, DD, DE)
	a = m.M
	if !(0 <= DF) {
		f = D
		g = 0
		h = k
		goto b
	}
	kr = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[393])))
	DH = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[394])))
	DI = m.Env.PyDict_SetItem(m, k, DG, DH)
	a = m.M
	if !(0 <= DI) {
		f = D
		g = 0
		h = k
		goto b
	}
	ks = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[304])))
	DK = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[305])))
	DL = m.Env.PyDict_SetItem(m, k, DJ, DK)
	a = m.M
	if !(0 <= DL) {
		f = D
		g = 0
		h = k
		goto b
	}
	kt = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[306])))
	DN = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[307])))
	DO = m.Env.PyDict_SetItem(m, k, DM, DN)
	a = m.M
	if !(0 <= DO) {
		f = D
		g = 0
		h = k
		goto b
	}
	ku = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[308])))
	DQ = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[309])))
	DR = m.Env.PyDict_SetItem(m, k, DP, DQ)
	a = m.M
	if !(0 <= DR) {
		f = D
		g = 0
		h = k
		goto b
	}
	kv = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[310])))
	DT = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[311])))
	DU = m.Env.PyDict_SetItem(m, k, DS, DT)
	a = m.M
	if !(0 <= DU) {
		f = D
		g = 0
		h = k
		goto b
	}
	kw = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[312])))
	DW = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[382])))
	DX = m.Env.PyDict_SetItem(m, k, DV, DW)
	a = m.M
	if !(0 <= DX) {
		f = D
		g = 0
		h = k
		goto b
	}
	kx = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[314])))
	DZ = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[315])))
	D0 = m.Env.PyDict_SetItem(m, k, DY, DZ)
	a = m.M
	if !(0 <= D0) {
		f = D
		g = 0
		h = k
		goto b
	}
	ky = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[316])))
	D2 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[383])))
	D3 = m.Env.PyDict_SetItem(m, k, D1, D2)
	a = m.M
	if !(0 <= D3) {
		f = D
		g = 0
		h = k
		goto b
	}
	kz = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[318])))
	D5 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[384])))
	D6 = m.Env.PyDict_SetItem(m, k, D4, D5)
	a = m.M
	if !(0 <= D6) {
		f = D
		g = 0
		h = k
		goto b
	}
	kA = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[320])))
	D8 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[385])))
	D9 = m.Env.PyDict_SetItem(m, k, D7, D8)
	a = m.M
	if !(0 <= D9) {
		f = D
		g = 0
		h = k
		goto b
	}
	kB = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[322])))
	Eb = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[386])))
	Ec = m.Env.PyDict_SetItem(m, k, Ea, Eb)
	a = m.M
	if !(0 <= Ec) {
		f = D
		g = 0
		h = k
		goto b
	}
	kC = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[324])))
	Ee = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[325])))
	Ef = m.Env.PyDict_SetItem(m, k, Ed, Ee)
	a = m.M
	if !(0 <= Ef) {
		f = D
		g = 0
		h = k
		goto b
	}
	kD = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[326])))
	Eh = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[327])))
	Ei = m.Env.PyDict_SetItem(m, k, Eg, Eh)
	a = m.M
	if !(0 <= Ei) {
		f = D
		g = 0
		h = k
		goto b
	}
	kE = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[328])))
	Ek = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[329])))
	El = m.Env.PyDict_SetItem(m, k, Ej, Ek)
	a = m.M
	if !(0 <= El) {
		f = D
		g = 0
		h = k
		goto b
	}
	kF = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[330])))
	En = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[331])))
	Eo = m.Env.PyDict_SetItem(m, k, Em, En)
	a = m.M
	if !(0 <= Eo) {
		f = D
		g = 0
		h = k
		goto b
	}
	kG = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[332])))
	Eq = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[333])))
	Er = m.Env.PyDict_SetItem(m, k, Ep, Eq)
	a = m.M
	if !(0 <= Er) {
		f = D
		g = 0
		h = k
		goto b
	}
	kH = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[334])))
	Et = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[335])))
	Eu = m.Env.PyDict_SetItem(m, k, Es, Et)
	a = m.M
	if !(0 <= Eu) {
		f = D
		g = 0
		h = k
		goto b
	}
	kI = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[336])))
	Ew = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[373])))
	Ex = m.Env.PyDict_SetItem(m, k, Ev, Ew)
	a = m.M
	if !(0 <= Ex) {
		f = D
		g = 0
		h = k
		goto b
	}
	kJ = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[338])))
	Ez = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[339])))
	EA = m.Env.PyDict_SetItem(m, k, Ey, Ez)
	a = m.M
	if !(0 <= EA) {
		f = D
		g = 0
		h = k
		goto b
	}
	kK = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[340])))
	EC = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[341])))
	ED = m.Env.PyDict_SetItem(m, k, EB, EC)
	a = m.M
	if !(0 <= ED) {
		f = D
		g = 0
		h = k
		goto b
	}
	kL = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[342])))
	EF = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[343])))
	EG = m.Env.PyDict_SetItem(m, k, EE, EF)
	a = m.M
	if !(0 <= EG) {
		f = D
		g = 0
		h = k
		goto b
	}
	kM = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[344])))
	EI = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[345])))
	EJ = m.Env.PyDict_SetItem(m, k, EH, EI)
	a = m.M
	if !(0 <= EJ) {
		f = D
		g = 0
		h = k
		goto b
	}
	kN = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[346])))
	EL = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[347])))
	EM = m.Env.PyDict_SetItem(m, k, EK, EL)
	a = m.M
	if !(0 <= EM) {
		f = D
		g = 0
		h = k
		goto b
	}
	kO = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[348])))
	EO = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[349])))
	EP = m.Env.PyDict_SetItem(m, k, EN, EO)
	a = m.M
	if !(0 <= EP) {
		f = D
		g = 0
		h = k
		goto b
	}
	kP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[350])))
	ER = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[351])))
	ES = m.Env.PyDict_SetItem(m, k, EQ, ER)
	a = m.M
	if !(0 <= ES) {
		f = D
		g = 0
		h = k
		goto b
	}
	kQ = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[352])))
	EU = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[353])))
	EV = m.Env.PyDict_SetItem(m, k, ET, EU)
	a = m.M
	if !(0 <= EV) {
		f = D
		g = 0
		h = k
		goto b
	}
	kR = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[354])))
	EX = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[355])))
	EY = m.Env.PyDict_SetItem(m, k, EW, EX)
	a = m.M
	if !(0 <= EY) {
		f = D
		g = 0
		h = k
		goto b
	}
	kS = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[298])))
	E0 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[356])))
	E1 = m.Env.PyDict_SetItem(m, k, EZ, E0)
	a = m.M
	if !(0 <= E1) {
		f = D
		g = 0
		h = k
		goto b
	}
	kT = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[357])))
	E3 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[358])))
	E4 = m.Env.PyDict_SetItem(m, k, E2, E3)
	a = m.M
	if !(0 <= E4) {
		f = D
		g = 0
		h = k
		goto b
	}
	kU = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[359])))
	E6 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[360])))
	E7 = m.Env.PyDict_SetItem(m, k, E5, E6)
	a = m.M
	if !(0 <= E7) {
		f = D
		g = 0
		h = k
		goto b
	}
	kV = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[361])))
	E9 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[283])))
	Fa = m.Env.PyDict_SetItem(m, k, E8, E9)
	a = m.M
	if !(0 <= Fa) {
		f = D
		g = 0
		h = k
		goto b
	}
	aU = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[397])))
	Fc = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[363])))
	Fd = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[252])))
	Fe = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[398])))
	u = Fn5816(m, aU+776944, Fb, Fc, Fd, Fe)
	a = m.M
	if u == 0 {
		f = D
		g = 0
		h = k
		goto b
	}
	Ff = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	L = 0
	Fg = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[378])))
	kW = m.Env.PyObject_CallObject(m, Fh, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = kW
	kX = 1731
	if kW == L {
		b = u
		c = kX
		d = L
		e = k
		goto a
	}
	Fi = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[288])))
	kY = Fn5817(m, Fj)
	a = m.M
	if kY == 0 {
		b = u
		c = 1739
		d = L
		e = k
		goto a
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Fk)+8)) = kY
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[290])))
	kZ = Fn5817(m, Fm)
	a = m.M
	if kZ == 0 {
		b = u
		c = 1751
		d = L
		e = k
		goto a
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Fn)+12)) = kZ
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[290])))
	k0 = Fn5817(m, Fp)
	a = m.M
	if k0 == 0 {
		b = u
		c = 1772
		d = L
		e = k
		goto a
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Fq)+16)) = k0
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[290])))
	k1 = Fn5817(m, Fs)
	a = m.M
	if k1 == 0 {
		b = u
		c = 1780
		d = L
		e = k
		goto a
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Ft)+20)) = k1
	Fu = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[290])))
	k2 = Fn5817(m, Fv)
	a = m.M
	if k2 == 0 {
		b = u
		c = 1789
		d = L
		e = k
		goto a
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Fw)+24)) = k2
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[290])))
	k3 = Fn5817(m, Fy)
	a = m.M
	if k3 == 0 {
		b = u
		c = 1799
		d = L
		e = k
		goto a
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Fz)+28)) = k3
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[290])))
	k4 = Fn5817(m, FB)
	a = m.M
	if k4 == 0 {
		b = u
		c = 1807
		d = L
		e = k
		goto a
	}
	FC = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FC)+32)) = k4
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[290])))
	k5 = Fn5817(m, FE)
	a = m.M
	if k5 == 0 {
		b = u
		c = 1815
		d = L
		e = k
		goto a
	}
	FF = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FF)+36)) = k5
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[290])))
	k6 = Fn5817(m, FH)
	a = m.M
	if k6 == 0 {
		b = u
		c = 1893
		d = L
		e = k
		goto a
	}
	FI = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FI)+40)) = k6
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[290])))
	k7 = Fn5817(m, FK)
	a = m.M
	if k7 == 0 {
		b = u
		c = 1901
		d = L
		e = k
		goto a
	}
	FL = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FL)+44)) = k7
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[290])))
	k8 = Fn5817(m, FN)
	a = m.M
	if k8 == 0 {
		b = u
		c = 1909
		d = L
		e = k
		goto a
	}
	FO = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FO)+48)) = k8
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[290])))
	k9 = Fn5817(m, FQ)
	a = m.M
	if k9 == 0 {
		b = u
		c = 1918
		d = L
		e = k
		goto a
	}
	FR = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FR)+52)) = k9
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[290])))
	la = Fn5817(m, FT)
	a = m.M
	if la == 0 {
		b = u
		c = 1927
		d = L
		e = k
		goto a
	}
	FU = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FU)+56)) = la
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[290])))
	lb = Fn5817(m, FW)
	a = m.M
	if lb == 0 {
		b = u
		c = 1935
		d = L
		e = k
		goto a
	}
	FX = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FX)+60)) = lb
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[290])))
	lc = Fn5817(m, FZ)
	a = m.M
	if lc == 0 {
		b = u
		c = 1943
		d = L
		e = k
		goto a
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(F0)+64)) = lc
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[290])))
	ld = Fn5817(m, F2)
	a = m.M
	if ld == 0 {
		b = u
		c = 1951
		d = L
		e = k
		goto a
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(F3)+68)) = ld
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[290])))
	le = Fn5817(m, F5)
	a = m.M
	if le == 0 {
		b = u
		c = 1959
		d = L
		e = k
		goto a
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(F6)+72)) = le
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[290])))
	lf = Fn5817(m, F8)
	a = m.M
	if lf == 0 {
		b = u
		c = 1970
		d = L
		e = k
		goto a
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(F9)+76)) = lf
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[290])))
	lg = Fn5817(m, Gb)
	a = m.M
	if lg == 0 {
		b = u
		c = 1977
		d = L
		e = k
		goto a
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Gc)+80)) = lg
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[290])))
	lh = Fn5817(m, Ge)
	a = m.M
	if lh == 0 {
		b = u
		c = 2004
		d = L
		e = k
		goto a
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Gf)+84)) = lh
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[290])))
	li = Fn5817(m, Gh)
	a = m.M
	if li == 0 {
		b = u
		c = 2023
		d = L
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = k
	Gi = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Gi)+88)) = li
	Gj = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = Gj + 3108
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
	if aV == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	lj = 0
	lk = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[252])))
	Gl = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[397])))
	Gm = m.Env.PyDict_SetItem(m, Gk, Gl, u)
	a = m.M
	if !(lj <= Gm) {
		b = u
		c = kX
		d = 0
		e = lj
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ll {
		goto aa
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lm
	if lm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	l = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if l == 0 {
		x = Y
		y = 2061
		goto c
	}
	ln = 0
	E = 2061
	lo = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[300])))
	Go = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[379])))
	Gp = m.Env.PyDict_SetItem(m, l, Gn, Go)
	a = m.M
	if !(ln <= Gp) {
		b = l
		c = E
		d = ln
		e = 0
		goto a
	}
	lp = 0
	lq = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[302])))
	Gr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[303])))
	Gs = m.Env.PyDict_SetItem(m, l, Gq, Gr)
	a = m.M
	if !(lp <= Gs) {
		b = l
		c = E
		d = lp
		e = 0
		goto a
	}
	lr = 0
	ls = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[393])))
	Gu = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[394])))
	Gv = m.Env.PyDict_SetItem(m, l, Gt, Gu)
	a = m.M
	if !(lr <= Gv) {
		b = l
		c = E
		d = lr
		e = 0
		goto a
	}
	lt = 0
	lu = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[304])))
	Gx = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[305])))
	Gy = m.Env.PyDict_SetItem(m, l, Gw, Gx)
	a = m.M
	if !(lt <= Gy) {
		b = l
		c = E
		d = 0
		e = lt
		goto a
	}
	lv = 0
	lw = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[306])))
	GA = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[307])))
	GB = m.Env.PyDict_SetItem(m, l, Gz, GA)
	a = m.M
	if !(lv <= GB) {
		b = l
		c = E
		d = 0
		e = lv
		goto a
	}
	lx = 0
	ly = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[308])))
	GD = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[309])))
	GE = m.Env.PyDict_SetItem(m, l, GC, GD)
	a = m.M
	if !(lx <= GE) {
		b = l
		c = E
		d = 0
		e = lx
		goto a
	}
	lz = 0
	lA = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[310])))
	GG = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[311])))
	GH = m.Env.PyDict_SetItem(m, l, GF, GG)
	a = m.M
	if !(lz <= GH) {
		b = l
		c = E
		d = 0
		e = lz
		goto a
	}
	lB = 0
	lC = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[312])))
	GJ = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[382])))
	GK = m.Env.PyDict_SetItem(m, l, GI, GJ)
	a = m.M
	if !(lB <= GK) {
		b = l
		c = E
		d = 0
		e = lB
		goto a
	}
	lD = 0
	lE = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[314])))
	GM = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[315])))
	GN = m.Env.PyDict_SetItem(m, l, GL, GM)
	a = m.M
	if !(lD <= GN) {
		b = l
		c = E
		d = 0
		e = lD
		goto a
	}
	lF = 0
	lG = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[316])))
	GP = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[383])))
	GQ = m.Env.PyDict_SetItem(m, l, GO, GP)
	a = m.M
	if !(lF <= GQ) {
		b = l
		c = E
		d = 0
		e = lF
		goto a
	}
	lH = 0
	lI = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[318])))
	GS = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[384])))
	GT = m.Env.PyDict_SetItem(m, l, GR, GS)
	a = m.M
	if !(lH <= GT) {
		b = l
		c = E
		d = 0
		e = lH
		goto a
	}
	lJ = 0
	lK = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[320])))
	GV = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[385])))
	GW = m.Env.PyDict_SetItem(m, l, GU, GV)
	a = m.M
	if !(lJ <= GW) {
		b = l
		c = E
		d = 0
		e = lJ
		goto a
	}
	lL = 0
	lM = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[322])))
	GY = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[386])))
	GZ = m.Env.PyDict_SetItem(m, l, GX, GY)
	a = m.M
	if !(lL <= GZ) {
		b = l
		c = E
		d = 0
		e = lL
		goto a
	}
	lN = 0
	lO = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[324])))
	G8 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[325])))
	G9 = m.Env.PyDict_SetItem(m, l, G4, G8)
	a = m.M
	if !(lN <= G9) {
		b = l
		c = E
		d = 0
		e = lN
		goto a
	}
	lP = 0
	lQ = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[326])))
	Hb = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[327])))
	Hc = m.Env.PyDict_SetItem(m, l, Ha, Hb)
	a = m.M
	if !(lP <= Hc) {
		b = l
		c = E
		d = 0
		e = lP
		goto a
	}
	lR = 0
	lS = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[328])))
	He = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[329])))
	Hf = m.Env.PyDict_SetItem(m, l, Hd, He)
	a = m.M
	if !(lR <= Hf) {
		b = l
		c = E
		d = 0
		e = lR
		goto a
	}
	lT = 0
	lU = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[330])))
	Hh = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[331])))
	Hi = m.Env.PyDict_SetItem(m, l, Hg, Hh)
	a = m.M
	if !(lT <= Hi) {
		b = l
		c = E
		d = 0
		e = lT
		goto a
	}
	lV = 0
	lW = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[332])))
	Hk = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[333])))
	Hl = m.Env.PyDict_SetItem(m, l, Hj, Hk)
	a = m.M
	if !(lV <= Hl) {
		b = l
		c = E
		d = 0
		e = lV
		goto a
	}
	lX = 0
	lY = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[334])))
	Hn = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[335])))
	Ho = m.Env.PyDict_SetItem(m, l, Hm, Hn)
	a = m.M
	if !(lX <= Ho) {
		b = l
		c = E
		d = 0
		e = lX
		goto a
	}
	lZ = 0
	l1 = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[336])))
	Hq = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[373])))
	Hr = m.Env.PyDict_SetItem(m, l, Hp, Hq)
	a = m.M
	if !(lZ <= Hr) {
		b = l
		c = E
		d = 0
		e = lZ
		goto a
	}
	l2 = 0
	l3 = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[338])))
	Ht = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[339])))
	Hu = m.Env.PyDict_SetItem(m, l, Hs, Ht)
	a = m.M
	if !(l2 <= Hu) {
		b = l
		c = E
		d = 0
		e = l2
		goto a
	}
	l4 = 0
	l5 = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[340])))
	Hw = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[341])))
	Hx = m.Env.PyDict_SetItem(m, l, Hv, Hw)
	a = m.M
	if !(l4 <= Hx) {
		b = l
		c = E
		d = 0
		e = l4
		goto a
	}
	l6 = 0
	l7 = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[342])))
	Hz = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[343])))
	HA = m.Env.PyDict_SetItem(m, l, Hy, Hz)
	a = m.M
	if !(l6 <= HA) {
		b = l
		c = E
		d = 0
		e = l6
		goto a
	}
	l8 = 0
	l9 = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[344])))
	HC = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[345])))
	HD = m.Env.PyDict_SetItem(m, l, HB, HC)
	a = m.M
	if !(l8 <= HD) {
		b = l
		c = E
		d = 0
		e = l8
		goto a
	}
	ma = 0
	mb = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[346])))
	HF = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[347])))
	HG = m.Env.PyDict_SetItem(m, l, HE, HF)
	a = m.M
	if !(ma <= HG) {
		b = l
		c = E
		d = 0
		e = ma
		goto a
	}
	mc = 0
	md = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[348])))
	HI = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[349])))
	HJ = m.Env.PyDict_SetItem(m, l, HH, HI)
	a = m.M
	if !(mc <= HJ) {
		b = l
		c = E
		d = 0
		e = mc
		goto a
	}
	me = 0
	mf = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[350])))
	HL = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[351])))
	HM = m.Env.PyDict_SetItem(m, l, HK, HL)
	a = m.M
	if !(me <= HM) {
		b = l
		c = E
		d = 0
		e = me
		goto a
	}
	mg = 0
	mh = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[352])))
	HO = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[353])))
	HP = m.Env.PyDict_SetItem(m, l, HN, HO)
	a = m.M
	if !(mg <= HP) {
		b = l
		c = E
		d = 0
		e = mg
		goto a
	}
	mi = 0
	mj = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[354])))
	HR = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[355])))
	HS = m.Env.PyDict_SetItem(m, l, HQ, HR)
	a = m.M
	if !(mi <= HS) {
		b = l
		c = E
		d = 0
		e = mi
		goto a
	}
	mk = 0
	ml = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[298])))
	HU = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[356])))
	HV = m.Env.PyDict_SetItem(m, l, HT, HU)
	a = m.M
	if !(mk <= HV) {
		b = l
		c = E
		d = 0
		e = mk
		goto a
	}
	mm = 0
	mn = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[357])))
	HX = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[358])))
	HY = m.Env.PyDict_SetItem(m, l, HW, HX)
	a = m.M
	if !(mm <= HY) {
		b = l
		c = E
		d = 0
		e = mm
		goto a
	}
	mo = 0
	mp = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[359])))
	H0 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[360])))
	H1 = m.Env.PyDict_SetItem(m, l, HZ, H0)
	a = m.M
	if !(mo <= H1) {
		b = l
		c = E
		d = 0
		e = mo
		goto a
	}
	mq = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[361])))
	H3 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[283])))
	H4 = m.Env.PyDict_SetItem(m, l, H2, H3)
	a = m.M
	if H4 < 0 {
		goto ab
	}
	aW = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[399])))
	H6 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[363])))
	H7 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[252])))
	H8 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[400])))
	v = Fn5816(m, aW+776960, H5, H6, H7, H8)
	a = m.M
	if v == 0 {
		goto ab
	}
	H9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	N = 0
	Ia = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[378])))
	mr = m.Env.PyObject_CallObject(m, Ib, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = mr
	if mr == N {
		b = l
		c = E
		d = N
		e = v
		goto a
	}
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[288])))
	ms = Fn5817(m, Id)
	a = m.M
	if ms != 0 {
		goto aO
	}
	b = l
	c = 2069
	d = N
	e = v
	goto a
ab:
	ns = 0
	b = l
	c = E
	d = ns
	e = ns
	goto a
aO:
	Ie = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Ie)+8)) = ms
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[290])))
	mt = Fn5817(m, Ig)
	a = m.M
	if mt == 0 {
		b = l
		c = 2081
		d = N
		e = v
		goto a
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Ih)+12)) = mt
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[290])))
	mu = Fn5817(m, Ij)
	a = m.M
	if mu == 0 {
		b = l
		c = 2102
		d = N
		e = v
		goto a
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Ik)+16)) = mu
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[290])))
	mv = Fn5817(m, Im)
	a = m.M
	if mv == 0 {
		b = l
		c = 2110
		d = N
		e = v
		goto a
	}
	In = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(In)+20)) = mv
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[290])))
	mw = Fn5817(m, Ip)
	a = m.M
	if mw == 0 {
		b = l
		c = 2119
		d = N
		e = v
		goto a
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Iq)+24)) = mw
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[290])))
	mx = Fn5817(m, Is)
	a = m.M
	if mx == 0 {
		b = l
		c = 2129
		d = N
		e = v
		goto a
	}
	It = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(It)+28)) = mx
	Iu = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[290])))
	my = Fn5817(m, Iv)
	a = m.M
	if my == 0 {
		b = l
		c = 2137
		d = N
		e = v
		goto a
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Iw)+32)) = my
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[290])))
	mz = Fn5817(m, Iy)
	a = m.M
	if mz == 0 {
		b = l
		c = 2145
		d = N
		e = v
		goto a
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Iz)+36)) = mz
	IA = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[290])))
	mA = Fn5817(m, IB)
	a = m.M
	if mA == 0 {
		b = l
		c = 2223
		d = N
		e = v
		goto a
	}
	IC = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IC)+40)) = mA
	ID = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[290])))
	mB = Fn5817(m, IE)
	a = m.M
	if mB == 0 {
		b = l
		c = 2231
		d = N
		e = v
		goto a
	}
	IF = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IF)+44)) = mB
	IG = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[290])))
	mC = Fn5817(m, IH)
	a = m.M
	if mC == 0 {
		b = l
		c = 2239
		d = N
		e = v
		goto a
	}
	II = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(II)+48)) = mC
	IJ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[290])))
	mD = Fn5817(m, IK)
	a = m.M
	if mD == 0 {
		b = l
		c = 2248
		d = N
		e = v
		goto a
	}
	IL = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IL)+52)) = mD
	IM = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[290])))
	mE = Fn5817(m, IN)
	a = m.M
	if mE == 0 {
		b = l
		c = 2257
		d = N
		e = v
		goto a
	}
	IO = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IO)+56)) = mE
	IP = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[290])))
	mF = Fn5817(m, IQ)
	a = m.M
	if mF == 0 {
		b = l
		c = 2265
		d = N
		e = v
		goto a
	}
	IR = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IR)+60)) = mF
	IS = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[290])))
	mG = Fn5817(m, IT)
	a = m.M
	if mG == 0 {
		b = l
		c = 2273
		d = N
		e = v
		goto a
	}
	IU = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IU)+64)) = mG
	IV = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[290])))
	mH = Fn5817(m, IW)
	a = m.M
	if mH == 0 {
		b = l
		c = 2281
		d = N
		e = v
		goto a
	}
	IX = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IX)+68)) = mH
	IY = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[290])))
	mI = Fn5817(m, IZ)
	a = m.M
	if mI == 0 {
		b = l
		c = 2289
		d = N
		e = v
		goto a
	}
	I0 = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(I0)+72)) = mI
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[290])))
	mJ = Fn5817(m, I2)
	a = m.M
	if mJ == 0 {
		b = l
		c = 2300
		d = N
		e = v
		goto a
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(I3)+76)) = mJ
	I4 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[290])))
	mK = Fn5817(m, I5)
	a = m.M
	if mK == 0 {
		b = l
		c = 2307
		d = N
		e = v
		goto a
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(I6)+80)) = mK
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[290])))
	mL = Fn5817(m, I8)
	a = m.M
	if mL == 0 {
		b = l
		c = 2334
		d = N
		e = v
		goto a
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(I9)+84)) = mL
	Ja = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[290])))
	mM = Fn5817(m, Jb)
	a = m.M
	if mM == 0 {
		b = l
		c = 2353
		d = N
		e = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = l
	Jc = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Jc)+88)) = mM
	Jd = m.G2
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = Jd + 3109
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + 1
	if aX == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	mN = 0
	mO = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[252])))
	Jf = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[399])))
	Jg = m.Env.PyDict_SetItem(m, Je, Jf, v)
	a = m.M
	if !(mN <= Jg) {
		f = 2061
		g = mN
		h = v
		goto b
	}
	mP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mP {
		goto ac
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mQ
	if mQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		x = Y
		y = 2391
		goto c
	}
	bb = 2391
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[401])))
	Jj = m.G33
	Jk = m.Env.PyDict_SetItem(m, P, Ji, Jj)
	a = m.M
	if !(0 <= Jk) {
		f = bb
		g = 0
		h = P
		goto b
	}
	Jl = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[402])))
	Jn = m.G5
	Jo = m.Env.PyDict_SetItem(m, P, Jm, Jn)
	a = m.M
	if !(0 <= Jo) {
		f = bb
		g = 0
		h = P
		goto b
	}
	Jp = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[403])))
	Jr = m.G5
	Js = m.Env.PyDict_SetItem(m, P, Jq, Jr)
	a = m.M
	if !(0 <= Js) {
		f = bb
		g = 0
		h = P
		goto b
	}
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		f = bb
		g = 0
		h = P
		goto b
	}
	aF = 2391
	mR = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[404])))
	Ju = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[405])))
	Jv = m.Env.PyDict_SetItem(m, Q, Jt, Ju)
	a = m.M
	if !(0 <= Jv) {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	mS = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[401])))
	Jx = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[406])))
	Jy = m.Env.PyDict_SetItem(m, Q, Jw, Jx)
	a = m.M
	if !(0 <= Jy) {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	mT = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[402])))
	JA = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[407])))
	JB = m.Env.PyDict_SetItem(m, Q, Jz, JA)
	a = m.M
	if !(0 <= JB) {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	mU = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[403])))
	JD = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[408])))
	JE = m.Env.PyDict_SetItem(m, Q, JC, JD)
	a = m.M
	if !(0 <= JE) {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	mV = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[361])))
	JG = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[283])))
	JH = m.Env.PyDict_SetItem(m, Q, JF, JG)
	a = m.M
	if !(0 <= JH) {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	aY = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[409])))
	JJ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[363])))
	JK = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[252])))
	JL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[410])))
	aa = Fn5816(m, aY+776976, JI, JJ, JK, JL)
	a = m.M
	if aa == 0 {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	JM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	JN = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = bH
	mW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = mW + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = P
	mX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = mX + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = Q
	mY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = mY + 1
aR:
	mZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mZ {
		goto ad
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m0
	if m0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ad:
	m1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < m1 {
		goto ae
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = m2
	if m2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	m3 = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[252])))
	JP = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[409])))
	JQ = m.Env.PyDict_SetItem(m, JO, JP, aa)
	a = m.M
	if !(0 <= JQ) {
		al = 2391
		am = aa
		goto h
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m4 {
		goto af
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = m5
	if m5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
af:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		x = Y
		y = 2522
		goto c
	}
	bI = 2522
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[412])))
	JT = m.G5
	JU = m.Env.PyDict_SetItem(m, R, JS, JT)
	a = m.M
	if JU < 0 {
		al = bI
		am = R
		goto h
	}
	JV = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[401])))
	JX = m.G33
	JY = m.Env.PyDict_SetItem(m, R, JW, JX)
	a = m.M
	if JY < 0 {
		al = bI
		am = R
		goto h
	}
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		al = bI
		am = R
		goto h
	}
	m6 = 0
	bc = 2522
	m7 = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[404])))
	J0 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[405])))
	J1 = m.Env.PyDict_SetItem(m, S, JZ, J0)
	a = m.M
	if !(m6 <= J1) {
		b = S
		c = bc
		d = R
		e = m6
		goto a
	}
	m8 = 0
	m9 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[412])))
	J3 = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[413])))
	J4 = m.Env.PyDict_SetItem(m, S, J2, J3)
	a = m.M
	if !(m8 <= J4) {
		b = S
		c = bc
		d = R
		e = m8
		goto a
	}
	na = 0
	nb = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[401])))
	J6 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[414])))
	J7 = m.Env.PyDict_SetItem(m, S, J5, J6)
	a = m.M
	if !(na <= J7) {
		b = S
		c = bc
		d = R
		e = na
		goto a
	}
	nc = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[361])))
	J9 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[283])))
	Ka = m.Env.PyDict_SetItem(m, S, J8, J9)
	a = m.M
	if Ka < 0 {
		goto ag
	}
	aZ = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[415])))
	Kc = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[363])))
	Kd = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[252])))
	Ke = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[416])))
	ab = Fn5816(m, aZ+776992, Kb, Kc, Kd, Ke)
	a = m.M
	if ab == 0 {
		goto ag
	}
	Kf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	Kg = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = bJ
	nd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < nd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = nd + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = R
	ne = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ne {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ne + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = S
	nf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nf {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = nf + 1
aU:
	ng = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ng {
		goto ah
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nh
	if nh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	ni = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ni {
		goto ai
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = nj
	if nj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	nk = 0
	nl = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[252])))
	Ki = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[415])))
	Kj = m.Env.PyDict_SetItem(m, Kh, Ki, ab)
	a = m.M
	if nk <= Kj {
		goto aV
	}
	f = 2522
	g = nk
	h = ab
	goto b
ag:
	b = S
	c = bc
	d = R
	e = 0
	goto a
aV:
	nm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nm {
		goto aj
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nn
	if nn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		goto e
	}
	no = 0
	np = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[252])))
	Kl = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[417])))
	Km = m.Env.PyDict_SetItem(m, Kk, Kl, aG)
	a = m.M
	if !(no <= Km) {
		f = 1
		g = no
		h = aG
		goto b
	}
	nq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nq {
		goto f
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nr
	if nr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto f
ao:
	Ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ku != 0 {
		goto f
	}
	Kv = m.G1
	Kw = m.G3
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)))
	m.Env.PyErr_SetString(m, Kx, Kv+18758)
	a = m.M
	goto f
aq:
	nJ = 0
	goto ar
}
