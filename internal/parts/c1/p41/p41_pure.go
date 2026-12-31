//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p40"
	"unsafe"
)

func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, gy, gz, gA, gB, b3, b4, gC, gD, b5, b6, gE, gF, b7, b8 int64
	var gG, b, bl, gH, bm, bn, b9, bo, ca, bp, cb, bq, cc, gI, gJ, cd int32
	var gK, ce, gL, cf, au, gM, br, gN, bs, gO, aV, cg, bt, bu, ch, bv int32
	var ci, bw, cj, gP, ck, gQ, cl, av, gR, cm, cn, gS, gT, gU, L, gV int32
	var co, gW, f, c, gX, cp, gY, gZ, x, h, g0, cq, g1, cr, g2, g3 int32
	var N, cs, bx, ct, cu, cv, cw, g4, g5, g6, g7, e, cx, cy, cz, cA int32
	var aw, g8, cB, g9, ha, by, cC, hb, bz, cD, bA, O, hc, hd, he, hf int32
	var hg, aW, cE, cF, hh, cG, hi, aX, bB, cH, cI, cJ, cK, cL, ax, cM int32
	var bC, bD, bE, hj, hk, bF, cN, hl, bG, cO, hm, bH, cP, bI, P, hn int32
	var ho, hp, hq, hr, aY, cQ, cR, hs, ht, hu, hv, hw, cS, hx, cT, bJ int32
	var hy, hz, hA, cU, cV, hB, hC, hD, hE, cW, hF, hG, hH, hI, Q, hJ int32
	var hK, hL, hM, hN, aZ, cX, cY, bK, bL, aa, cZ, hO, hP, bM, g, c0 int32
	var c1, hQ, bN, c2, hR, hS, d, hT, bO, c3, hU, hV, c4, hW, hX, c5 int32
	var hY, c6, hZ, h0, t, c7, h1, h2, al, bP, c8, c9, da, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, db, dc, ib, am, ab, dd, de, ic, df, id, dg int32
	var ie, ig, dh, di, dj, dk, ih, ii, ij, dl, an, ik, dm, il, dn, im int32
	var in, F, io, do, ip, dp, iq, ir, ak, a0, bQ, dq, dr, ds, ao, dt int32
	var du, dv, dw, dx, is, a1, it, a2, iu, iv, y, iw, dy, ix, dz, iy int32
	var iz, R, dA, dB, dC, dD, iA, iB, iC, iD, z, dE, dF, dG, dH, dI int32
	var a3, dJ, iE, iF, iG, iH, A, iI, dK, iJ, dL, iK, iL, S, dM, dN int32
	var dO, dP, dQ, iM, iN, iO, iP, ac, dR, dS, dT, dU, dV, dW, dX, iQ int32
	var dY, iR, dZ, iS, iT, u, d0, iU, iV, ap, bR, d1, d2, d3, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, d4, d5, i4, d6, i5, d7, i6, i7, B, i8 int32
	var d8, i9, d9, ja, jb, T, ea, eb, ec, ed, ee, jc, jd, je, jf, i int32
	var ef, eg, eh, ei, ej, jg, ek, jh, ji, jj, jk, ay, bS, el, em, jl int32
	var en, jm, jn, jo, jp, jq, eo, jr, ep, js, az, eq, jt, er, es, et int32
	var ju, a4, eu, ev, ew, ex, jv, jw, U, ey, ez, eA, a5, eB, jx, jy int32
	var jz, eC, jA, eD, jB, jC, C, jD, eE, jE, eF, jF, jG, V, eG, eH int32
	var eI, eJ, eK, jH, jI, jJ, jK, j, eL, eM, eN, eO, eP, jL, eQ, jM int32
	var jN, jO, jP, aA, bT, eR, eS, jQ, eT, jR, jS, jT, jU, jV, eU, jW int32
	var eV, jX, aB, eW, jY, eX, aC, eY, eZ, jZ, e0, j0, e1, j1, j2, D int32
	var j3, e2, j4, e3, j5, j6, W, e4, e5, e6, e7, e8, j7, j8, j9, ka int32
	var E, e9, fa, fb, fc, fd, a6, fe, kb, kc, ff, fg, fh, fi, fj, fk int32
	var aq, ad, fl, fm, kd, fn, ke, fo, kf, kg, fp, fq, fr, fs, ft, kh int32
	var bU, ki, aD, fu, fv, kj, kk, kl, fw, X, km, fx, kn, fy, ko, kp int32
	var Y, fz, fA, kq, kr, bV, bW, fB, fC, fD, fE, aE, ar, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, ae, ks, fQ, kt, fR, ku, kv, v int32
	var fS, kw, kx, as, bX, fT, fU, fV, ky, kz, kA, kB, kC, kD, kE, kF int32
	var fW, fX, kG, at, af, fY, fZ, kH, f0, kI, f1, kJ, kK, f2, f3, f4 int32
	var f5, f6, bY, bZ, b0, ag, ah, ai, aj, a7, a8, a9, ba, bb, f7, f8 int32
	var aF, aG, aH, aI, p, q, r, s, f9, ga, aJ, aK, aL, aM, aN, G int32
	var H, I, J, K, gb, gc, k, l, n, o, gd, aO, aP, aQ, ge, gf int32
	var w, Z, bc, gg, gh, bd, gi, gj, be, gk, gl, bf, gm, gn, b1, bg int32
	var kL, kM, kN, bh, gp, gq, bi, gr, gs, bj, gt, gu, bk, gv, gw, gx int32
	var aR, aS int32
	var kO, kP, aT, aU, kQ, kR, kS float64
	_, _, _ = gR, gU, kN
	b2 = 0
	gG = m.G0
	b = gG - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	bl = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gH
	gy = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gz
	if l3 == 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto y
	}
	if bm == 0 {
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
		goto R
	case 4:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 76848
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 29060
	gR = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aZ
	}
	cm = av + 7696
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	if l2 < 3 {
		goto a1
	}
	cn = 4
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	gS = m.G16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, av+106516, b)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bi == 0 {
		goto z
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gr {
		goto z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gs
	if gs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj == 0 {
		goto A
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gt {
		goto A
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gu
	if gu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bk == 0 {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gv {
		goto B
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gw
	if gw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	gx = m.G1
	Fn1193(m, gx+76817, 426, gx+2429)
	a = m.M
	aR = b
	aS = 0
q:
	m.G0 = aR + 112
	return aS
y:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bh == 0 {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gp {
		goto p
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gq
	if gq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto p
C:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg + 76848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg + 29060
	kL = m.G16
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, bg+106516, b+32)
	a = m.M
	goto y
h:
	gV = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[3])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cp == 0 {
		goto a3
	}
	gY = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	x = gY
a4:
	h = 0
	if x != 0 {
		goto a5
	}
	k = b
	l = 0
	n = 439
	o = h
b:
	gd = m.G1
	Fn1193(m, gd+76817, n, gd+2429)
	a = m.M
	aO = k
	aP = l
	aQ = o
a6:
	if aP == 0 {
		w = aO
		Z = aQ
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ge {
		w = aO
		Z = aQ
		goto k
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gf
	if gf != 0 {
		w = aO
		Z = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	w = aO
	Z = aQ
k:
	bc = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if bc == 0 {
		goto D
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gg {
		goto D
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gh
	if gh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
D:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if bd == 0 {
		goto E
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gi {
		goto E
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gj
	if gj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if be == 0 {
		goto F
	}
	gk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gk {
		goto F
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gl
	if gl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if bf == 0 {
		aR = w
		aS = Z
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gm {
		aR = w
		aS = Z
		goto q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gn
	if gn != 0 {
		aR = w
		aS = Z
		goto q
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aR = w
	aS = Z
	goto q
N:
	switch l2 + -3 {
	case 0:
		bt = 0
		goto S
	case 1:
		goto a7
	default:
		goto aY
	}
O:
	gI = m.G1
	gJ = Fn1234(m, l3, l1+l2<<2, b+64, b+96, l2, bm, gI+76848)
	a = m.M
	if gJ < 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cd != 0 {
		au = cd
		goto a8
	}
	gK = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ce {
		goto a9
	}
	gL = m.G26
	*(*int32)(unsafe.Add(a, uint32(gL))) = ce + 1
a9:
	cf = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	au = cf
a8:
	if 2 < uint32(l2) {
		L = au
		goto h
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gM != 0 {
		goto ba
	}
	b1 = l2
	goto C
P:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	goto O
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cb {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	goto P
R:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ca + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	goto Q
aX:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b9 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b9 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	goto R
ba:
	br = l2 + 1
	if br == 3 {
		L = au
		goto h
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b+96+br<<2)))
	if gN == 0 {
		b1 = br
		goto C
	}
	bs = l2 + 2
	if bs == 3 {
		L = au
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b+96+bs<<2)))
	if gO == 0 {
		b1 = bs
		goto C
	}
	L = au
	goto h
S:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ch {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ch + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ci {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ci + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cj {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cj + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bt != 0 {
		L = bt
		goto h
	}
	gP = m.G26
	ck = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < ck {
		goto bi
	}
	gQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(gQ))) = ck + 1
bi:
	cl = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	L = cl
	goto h
a7:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cg {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cg + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	bt = aV
	goto S
aZ:
	cm = av + 8377
	goto a0
a1:
	cn = 3
	goto a2
a3:
	gZ = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	x = gZ
	goto a4
a5:
	g0 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[4])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cr == 0 {
		goto bk
	}
	g2 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	N = g2
bl:
	cs = 439
	bx = 0
	if N == bx {
		bY = x
		bZ = bx
		b0 = cs
		goto G
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+56))
	if cv == 0 {
		goto T
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw == 0 {
		goto T
	}
	g4 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, x, N)
	a = m.M
	e = g4
U:
	if e == 0 {
		ag = x
		ah = N
		ai = bx
		aj = cs
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g8 = m.G25
	if aw != g8 {
		goto bm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g9 = m.G25
	if cB != g9 {
		goto bn
	}
	kO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	kP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_eq(kO, kP) != 0 {
		goto d
	}
	g = 1
a:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto X
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if g == 0 {
		goto bo
	}
	hQ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[5])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < c2 {
		w = b
		Z = bN
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = c2 + 1
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[5])))
	w = b
	Z = hS
	goto k
bk:
	g3 = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	N = g3
	goto bl
f:
	gb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gb {
		k = H
		l = I
		n = J
		o = K
		goto b
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gc
	if gc != 0 {
		k = H
		l = I
		n = J
		o = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = H
	l = I
	n = J
	o = K
	goto b
r:
	if aJ == 0 {
		k = aK
		l = aL
		n = aM
		o = aN
		goto b
	}
	G = aJ
	H = aK
	I = aL
	J = aM
	K = aN
	goto f
c:
	f9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f9 {
		aJ = p
		aK = b
		aL = r
		aM = s
		aN = h
		goto r
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ga
	if ga != 0 {
		aJ = p
		aK = b
		aL = r
		aM = s
		aN = h
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aJ = p
	aK = b
	aL = r
	aM = s
	aN = h
	goto r
s:
	if aG == 0 {
		aJ = aF
		aK = b
		aL = aH
		aM = aI
		aN = h
		goto r
	}
	p = aF
	q = aG
	r = aH
	s = aI
	goto c
Y:
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f7 {
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f8
	if f8 != 0 {
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		goto s
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aF = a8
	aG = a9
	aH = ba
	aI = bb
	goto s
e:
	a7 = ag
	a8 = 0
	a9 = ah
	ba = ai
	bb = aj
	goto Y
G:
	ag = bY
	ah = 0
	ai = bZ
	aj = b0
	goto e
T:
	if cu == 0 {
		goto bp
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if g5 != 0 {
		g6 = Fn1275(m, x, N)
		a = m.M
		e = g6
		goto U
	}
bp:
	g7 = Fn1276(m, x, N)
	a = m.M
	e = g7
	goto U
H:
	G = e
	H = b
	I = 0
	J = 439
	K = h
	goto f
I:
	g = base.B2i32(bM != 0)
	goto a
d:
	g = 0
	goto a
bq:
	hO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bM = hO - hP
	goto I
g:
	cZ = 0
	if cZ <= aa {
		g = aa
		goto a
	}
	G = e
	H = b
	I = cZ
	J = 439
	K = h
	goto f
J:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aa = bL
	goto g
i:
	Q = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if Q == 0 {
		goto H
	}
	hJ = m.G26
	if Q == hJ {
		goto Z
	}
	hK = m.G14
	if Q == hK {
		goto Z
	}
	hL = m.G5
	if Q != hL {
		goto br
	}
Z:
	hM = m.G26
	aZ = base.B2i32(Q == hM)
bs:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		aa = aZ
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		aa = aZ
		goto g
	}
	bK = Q
	bL = aZ
	goto J
bm:
	hh = m.G27
	if aw != hh {
		goto bt
	}
	if e == f {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hi = m.G27
	if cG != hi {
		goto bu
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aX != bB {
		goto bv
	}
	ax = int32(uint32(aX) >> 3)
bw:
	if ax != 0 {
		goto bx
	}
	g = 0
	goto a
bn:
	ha = m.G27
	if cB != ha {
		goto i
	}
	aT = *(*float64)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(by) {
		goto by
	}
	cC = 1
	hb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_eq(aT, base.F64_convert_i32_s(hb*(cC-by&3))) != 0 {
		goto d
	}
	g = cC
	goto a
by:
	bz = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aT)<<1) {
		g = bz
		goto a
	}
	cD = by & 3
	if base.F64_ge(aT, float64(0)) == 0 {
		goto bz
	}
	bA = 1
	if uint32(bA) < uint32(cD) {
		g = bA
		goto a
	}
	if base.F64_lt(aT, float64(1.073741824e+09)) != 0 {
		g = bA
		goto a
	}
bA:
	O = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if O == 0 {
		goto H
	}
	hc = m.G26
	if O == hc {
		goto aa
	}
	hd = m.G14
	if O == hd {
		goto aa
	}
	he = m.G5
	if O != he {
		goto bB
	}
aa:
	hf = m.G26
	aW = base.B2i32(O == hf)
bC:
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		aa = aW
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	if cF == 0 {
		bK = O
		bL = aW
		goto J
	}
	aa = aW
	goto g
bz:
	if cD == 0 {
		g = bz
		goto a
	}
	if base.F64_gt(aT, float64(-1.073741824e+09)) != 0 {
		g = bz
		goto a
	}
	goto bA
bB:
	hg = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	aW = hg
	goto bC
bt:
	hs = m.G33
	if aw != hs {
		goto bD
	}
	if e == f {
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hu = m.G33
	if ht != hu {
		goto i
	}
	hv = m.Env.PyUnicode_Equal(m, e, f)
	a = m.M
	g = base.B2i32(hv == 0)
	goto a
bu:
	hl = m.G25
	if cG != hl {
		goto i
	}
	aU = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bG) {
		goto bE
	}
	cO = 1
	hm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_eq(aU, base.F64_convert_i32_s(hm*(cO-bG&3))) != 0 {
		goto d
	}
	g = cO
	goto a
bv:
	cH = 3
	cI = aX & cH
	if cI != bB&cH {
		g = 1
		goto a
	}
	cJ = 1
	cK = 3
	cL = int32(uint32(aX) >> (uint(cK) % 32))
	if base.B2i32(cL-int32(uint32(bB)>>(uint(cK)%32)) != 0)&base.B2i32(cI != cJ) != 0 {
		g = cJ
		goto a
	}
	ax = cL
	goto bw
bx:
	if ax == 1 {
		goto bq
	}
	cM = ax<<2 + 8
	bC = ax
	bD = e + cM
	bE = f + cM
bF:
	hj = *(*int32)(unsafe.Add(a, uint32(bD)))
	hk = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = hj - hk
	if uint32(bC) < 2 {
		bM = bF
		goto I
	}
	cN = -4
	if bF == 0 {
		bC = bC + -1
		bD = bD + cN
		bE = bE + cN
		goto bF
	}
	bM = bF
	goto I
bE:
	bH = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aU)<<1) {
		g = bH
		goto a
	}
	cP = bG & 3
	if base.F64_ge(aU, float64(0)) == 0 {
		goto bG
	}
	bI = 1
	if uint32(bI) < uint32(cP) {
		g = bI
		goto a
	}
	if base.F64_lt(aU, float64(1.073741824e+09)) != 0 {
		g = bI
		goto a
	}
bH:
	P = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if P == 0 {
		goto H
	}
	hn = m.G26
	if P == hn {
		goto ab
	}
	ho = m.G14
	if P == ho {
		goto ab
	}
	hp = m.G5
	if P != hp {
		goto bI
	}
ab:
	hq = m.G26
	aY = base.B2i32(P == hq)
bJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cQ {
		aa = aY
		goto g
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cR
	if cR == 0 {
		bK = P
		bL = aY
		goto J
	}
	aa = aY
	goto g
bG:
	if cP == 0 {
		g = bH
		goto a
	}
	if base.F64_gt(aU, float64(-1.073741824e+09)) != 0 {
		g = bH
		goto a
	}
	goto bH
bI:
	hr = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	aY = hr
	goto bJ
bD:
	hw = m.G42
	if aw != hw {
		goto bK
	}
	if e == f {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hx = m.G42
	if cS != hx {
		goto bL
	}
	cT = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bJ != hy {
		g = cT
		goto a
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if hz != hA {
		g = cT
		goto a
	}
	cU = 1
	if bJ == cU {
		goto d
	}
	cV = 16
	hB = m.Env.Memcmp(m, e+cV, f+cV, bJ)
	a = m.M
	if hB != 0 {
		g = cU
		goto a
	}
	goto d
bK:
	hE = m.G38
	if aw != hE {
		goto i
	}
	if e == f {
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hF = m.G38
	if cW != hF {
		goto bM
	}
	hG = Fn1298(m, e, f)
	a = m.M
	g = hG
	goto a
bL:
	hC = m.G38
	if cS != hC {
		goto i
	}
	hD = Fn1297(m, e, f)
	a = m.M
	g = hD
	goto a
bM:
	hH = m.G42
	if cW != hH {
		goto i
	}
	hI = Fn1299(m, e, f)
	a = m.M
	g = hI
	goto a
br:
	hN = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	aZ = hN
	goto bs
bo:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		k = b
		l = 0
		n = 442
		o = h
		goto b
	}
	hT = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[5])))
	c3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c3 {
		c4 = bO
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c3 + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[5])))
	c4 = hV
bN:
	hW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c4
	hX = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[4])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if c6 == 0 {
		goto bO
	}
	hZ = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	t = hZ
bP:
	if t != 0 {
		goto bQ
	}
	k = b
	l = d
	n = 444
	o = h
	goto b
bO:
	h0 = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	t = h0
	goto bP
bQ:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h1 = m.G27
	h2 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[6])))
	if c7 != h1 {
		goto bR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bP&1 == 0 {
		goto bS
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		ab = al
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c8 + 1
	ab = al
ac:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	ic = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[4])))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(id)+76))
	if dg == 0 {
		goto bT
	}
	ie = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, c, df, ab)
	a = m.M
	dh = ie
bU:
	di = 0
	if di <= dh {
		goto bV
	}
	p = di
	q = ab
	r = d
	s = 444
	goto c
l:
	if am != 0 {
		ab = am
		goto ac
	}
	G = t
	H = b
	I = d
	J = 444
	K = h
	goto f
bW:
	db = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if c9 != 0 {
		goto bX
	}
	dc = db
bY:
	ib = m.Env.PyLong_FromLong(m, dc+1)
	a = m.M
	am = ib
	goto l
bR:
	h8 = m.G25
	if c7 != h8 {
		goto bZ
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(t)+8))
	h9 = m.Env.PyFloat_FromDouble(m, base.F64_add(kQ, float64(1)))
	a = m.M
	am = h9
	goto l
bS:
	c9 = bP & 2
	da = int32(uint32(bP) >> 3)
	if da == 1 {
		goto bW
	}
	if da != 2 {
		goto b0
	}
	gA = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	gB = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	b3 = gA<<30 | gB
	if c9 != 0 {
		goto b1
	}
	b4 = b3
b2:
	h3 = m.Env.PyLong_FromLongLong(m, b4+1)
	a = m.M
	am = h3
	goto l
b0:
	h4 = m.G27
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+48))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, t, al)
	a = m.M
	am = h7
	goto l
b1:
	b4 = 0 - b3
	goto b2
bZ:
	ia = m.Env.PyNumber_InPlaceAdd(m, t, al)
	a = m.M
	am = ia
	goto l
bX:
	dc = 0 - db
	goto bY
bT:
	ig = m.Env.PyObject_SetAttr(m, c, df, ab)
	a = m.M
	dh = ig
	goto bU
bV:
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	ih = m.G5
	ii = m.G14
	ij = m.G26
	dl = base.B2i32(L == ij)
	an = 0
m:
	ik = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[4])))
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if dn == 0 {
		goto b3
	}
	im = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	F = im
b4:
	if F != 0 {
		goto b5
	}
	k = b
	l = d
	n = 445
	o = h
	goto b
b3:
	in = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	F = in
	goto b4
b5:
	io = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[3])))
	ip = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dp == 0 {
		goto b6
	}
	iq = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	ak = iq
b7:
	a0 = 445
	bQ = 0
	if ak == bQ {
		p = bQ
		q = F
		r = d
		s = a0
		goto c
	}
	dq = m.Env.PyObject_Size(m, ak)
	a = m.M
	if dq != -1 {
		goto b8
	}
	p = ak
	q = F
	r = d
	s = a0
	goto c
b6:
	ir = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	ak = ir
	goto b7
b8:
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dr {
		goto af
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ds
	if ds != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	ao = m.Env.PyLong_FromSsize_t(m, dq)
	a = m.M
	if ao == 0 {
		p = bQ
		q = F
		r = d
		s = a0
		goto c
	}
	dt = Fn1263(m, F, ao)
	a = m.M
	if !(0 <= dt) {
		p = ao
		q = F
		r = d
		s = a0
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto ah
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ah:
	if dt == 0 {
		goto t
	}
	is = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[3])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if an == 0 {
		goto b9
	}
	if a2 == 0 {
		goto ca
	}
	iu = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	y = iu
cb:
	if y != 0 {
		goto cc
	}
	k = b
	l = d
	n = 447
	o = h
	goto b
ai:
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
	an = f6
	goto m
j:
	ks = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[4])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fR == 0 {
		goto cd
	}
	ku = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, c, fQ)
	a = m.M
	v = ku
ce:
	if v != 0 {
		goto cf
	}
	k = b
	l = d
	n = 459
	o = h
	goto b
aj:
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	ae = 0
	goto j
ak:
	fM = 0
	fN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fN {
		ae = fM
		goto j
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fO
	if fO != 0 {
		ae = fM
		goto j
	}
	fP = z
	goto aj
t:
	ft = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[7])))
	bU = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[8])))
	ki = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, kh, bU, ki)
	a = m.M
	if aD == 0 {
		goto cg
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fu {
		X = aD
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fu + 1
	X = aD
al:
	km = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[9])))
	kn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fy == 0 {
		goto ch
	}
	ko = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, X, fx)
	a = m.M
	Y = ko
ci:
	if Y != 0 {
		goto cj
	}
	p = 0
	q = X
	r = d
	s = 461
	goto c
b9:
	if a2 == 0 {
		goto ck
	}
	iG = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	A = iG
cl:
	if A != 0 {
		goto cm
	}
	k = b
	l = d
	n = 449
	o = h
	goto b
ca:
	iv = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	y = iv
	goto cb
cc:
	iw = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[4])))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dz == 0 {
		goto cn
	}
	iy = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	R = iy
co:
	if R != 0 {
		goto cp
	}
	G = y
	H = b
	I = d
	J = 447
	K = h
	goto f
cn:
	iz = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	R = iz
	goto co
cp:
	dA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto am
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto am
	}
	iA = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, y, R)
	a = m.M
	z = iA
an:
	if z != 0 {
		goto cq
	}
	p = y
	q = R
	r = d
	s = 447
	goto c
am:
	if dB == 0 {
		goto cr
	}
	iB = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if iB != 0 {
		iC = Fn1275(m, y, R)
		a = m.M
		z = iC
		goto an
	}
cr:
	iD = Fn1276(m, y, R)
	a = m.M
	z = iD
	goto an
cq:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto ap
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dI <= a3 {
		goto aq
	}
	if a3 <= dI>>1 {
		goto aq
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3 + 1
	iE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iE+a3<<2))) = z
	goto ak
aq:
	iF = m.Env.PyList_Append(m, d, z)
	a = m.M
	if iF != -1 {
		goto ak
	}
	ag = z
	ah = 0
	ai = d
	aj = 447
	goto e
ck:
	iH = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	A = iH
	goto cl
cm:
	iI = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[4])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if dL == 0 {
		goto ct
	}
	iK = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	S = iK
cu:
	dM = 449
	if S == 0 {
		bY = A
		bZ = d
		b0 = dM
		goto G
	}
	dN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+52))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+56))
	if dP == 0 {
		goto ar
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if dQ == 0 {
		goto ar
	}
	iM = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	ac = iM
as:
	if ac == 0 {
		ag = A
		ah = S
		ai = d
		aj = dM
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto at
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dS
	if dS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		goto au
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dU
	if dU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	dV = m.Env.PySequence_Contains(m, gW, ac)
	a = m.M
	if 0 <= dV {
		goto cv
	}
	G = ac
	H = b
	I = d
	J = 449
	K = h
	goto f
ct:
	iL = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	S = iL
	goto cu
ar:
	if dO == 0 {
		goto cw
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	if iN != 0 {
		iO = Fn1275(m, A, S)
		a = m.M
		ac = iO
		goto as
	}
cw:
	iP = Fn1276(m, A, S)
	a = m.M
	ac = iP
	goto as
cv:
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	if dV != 1 {
		goto cx
	}
	iQ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[4])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if dZ == 0 {
		goto cy
	}
	iS = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	u = iS
cz:
	if u != 0 {
		goto cA
	}
	k = b
	l = d
	n = 450
	o = h
	goto b
K:
	fl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fl {
		goto aw
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fm
	if fm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	kd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[4])))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(ke)+76))
	if fo == 0 {
		goto cB
	}
	kf = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, c, fn, ad)
	a = m.M
	fp = kf
cC:
	fq = 0
	if fq <= fp {
		goto cD
	}
	p = fq
	q = ad
	r = d
	s = 450
	goto c
n:
	if aq != 0 {
		ad = aq
		goto K
	}
	G = u
	H = b
	I = d
	J = 450
	K = h
	goto f
ax:
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fi {
		an = 0
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fj
	fk = 0
	if fj != 0 {
		an = fk
		goto m
	}
	f5 = U
	f6 = fk
	goto ai
ay:
	jz = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[3])))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if eD == 0 {
		goto cE
	}
	jB = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, c, eC)
	a = m.M
	C = jB
cF:
	if C != 0 {
		goto cG
	}
	k = b
	l = d
	n = 455
	o = h
	goto b
u:
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto az
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	if a4 == 0 {
		goto ay
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ew + 1
cH:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, jw, b+64, int32(-2147483647), ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if U != 0 {
		goto cI
	}
	k = b
	l = d
	n = 453
	o = h
	goto b
cJ:
	es = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if d2 != 0 {
		goto cK
	}
	et = es
cL:
	ju = m.Env.PyLong_FromLong(m, et+1)
	a = m.M
	aq = ju
	goto n
cx:
	if dl|(base.B2i32(L == ii)|base.B2i32(L == ih)) != 0 {
		d5 = dl
		goto aB
	}
	d4 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= d4 {
		d5 = d4
		goto aB
	}
	k = b
	l = d
	n = 452
	o = h
	goto b
cy:
	iT = m.Env.PyObject_GetAttr(m, c, dY)
	a = m.M
	u = iT
	goto cz
cA:
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iU = m.G27
	iV = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[6])))
	if d0 != iU {
		goto cM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bR&1 == 0 {
		goto cN
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		ad = ap
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d1 + 1
	ad = ap
	goto K
cM:
	i1 = m.G25
	if d0 != i1 {
		goto cO
	}
	kR = *(*float64)(unsafe.Add(a, uint32(u)+8))
	i2 = m.Env.PyFloat_FromDouble(m, base.F64_add(kR, float64(1)))
	a = m.M
	aq = i2
	goto n
cN:
	d2 = bR & 2
	d3 = int32(uint32(bR) >> 3)
	if d3 == 1 {
		goto cJ
	}
	if d3 != 2 {
		goto cP
	}
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	gD = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	b5 = gC<<30 | gD
	if d2 != 0 {
		goto cQ
	}
	b6 = b5
cR:
	iW = m.Env.PyLong_FromLongLong(m, b6+1)
	a = m.M
	aq = iW
	goto n
cP:
	iX = m.G27
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+48))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, u, ap)
	a = m.M
	aq = i0
	goto n
cQ:
	b6 = 0 - b5
	goto cR
cO:
	i3 = m.Env.PyNumber_InPlaceAdd(m, u, ap)
	a = m.M
	aq = i3
	goto n
aB:
	if d5 == 0 {
		goto ay
	}
	i4 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[3])))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if d7 == 0 {
		goto cS
	}
	i6 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	B = i6
cT:
	if B != 0 {
		goto cU
	}
	k = b
	l = d
	n = 452
	o = h
	goto b
cS:
	i7 = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	B = i7
	goto cT
cU:
	i8 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[4])))
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if d9 == 0 {
		goto cV
	}
	ja = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	T = ja
cW:
	ea = 452
	if T != 0 {
		goto cX
	}
	p = 0
	q = B
	r = d
	s = ea
	goto c
cV:
	jb = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	T = jb
	goto cW
cX:
	eb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	if ed == 0 {
		goto aC
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee == 0 {
		goto aC
	}
	jc = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, B, T)
	a = m.M
	i = jc
aD:
	if i == 0 {
		p = T
		q = B
		r = d
		s = ea
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto aE
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aF:
	ej = 1
	jg = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[11])))
	if i == ek {
		a4 = ej
		goto u
	}
	jh = m.G5
	if i == jh {
		goto aG
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jj = m.G33
	if ji != jj {
		goto cY
	}
	jk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jk != 1 {
		goto aG
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = ay & 32
	el = int32(uint32(ay)>>2) & 7
	if el == 1 {
		goto cZ
	}
	if el != 2 {
		goto c0
	}
	if bS == 0 {
		goto c1
	}
	if ay&64 != 0 {
		goto c2
	}
	em = 28
c3:
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(i+em))))
	az = jl
v:
	if az == 40 {
		a4 = ej
		goto u
	}
aG:
	a4 = 0
	goto u
aC:
	if ec == 0 {
		goto c4
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if jd != 0 {
		je = Fn1275(m, B, T)
		a = m.M
		i = je
		goto aD
	}
c4:
	jf = Fn1276(m, B, T)
	a = m.M
	i = jf
	goto aD
cY:
	eq = 0
	jt = m.Env.PyObject_RichCompare(m, i, ek, int32(2))
	a = m.M
	er = Fn1252(m, jt)
	a = m.M
	if eq <= er {
		a4 = er
		goto u
	}
	ag = i
	ah = eq
	ai = d
	aj = 452
	goto e
c0:
	if bS == 0 {
		goto c5
	}
	if ay&64 != 0 {
		goto c6
	}
	eo = 28
c7:
	ep = i + eo
c8:
	js = *(*int32)(unsafe.Add(a, uint32(ep)))
	az = js
	goto v
c1:
	jp = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(jp))))
	az = jq
	goto v
cZ:
	if bS == 0 {
		goto c9
	}
	if ay&64 != 0 {
		goto da
	}
	en = 28
db:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(i+en))))
	az = jm
	goto v
c2:
	em = 20
	goto c3
c9:
	jn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	az = jo
	goto v
da:
	en = 20
	goto db
c5:
	jr = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ep = jr
	goto c8
c6:
	eo = 20
	goto c7
cK:
	et = 0 - es
	goto cL
cI:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eA <= a5 {
		goto aH
	}
	if a5 <= eA>>1 {
		goto aH
	}
	eB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eB {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eB + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5 + 1
	jx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jx+a5<<2))) = U
	goto ax
aH:
	jy = m.Env.PyList_Append(m, d, U)
	a = m.M
	if jy != -1 {
		goto ax
	}
	ag = U
	ah = 0
	ai = d
	aj = 453
	goto e
cE:
	jC = m.Env.PyObject_GetAttr(m, c, eC)
	a = m.M
	C = jC
	goto cF
cG:
	jD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[4])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eF == 0 {
		goto dd
	}
	jF = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	V = jF
de:
	eG = 455
	if V == 0 {
		bY = C
		bZ = d
		b0 = eG
		goto G
	}
	eH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+52))
	eJ = *(*int32)(unsafe.Add(a, uint32(eH)+56))
	if eJ == 0 {
		goto aI
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK == 0 {
		goto aI
	}
	jH = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, C, V)
	a = m.M
	j = jH
aJ:
	if j != 0 {
		goto df
	}
	a7 = C
	a8 = V
	a9 = 0
	ba = d
	bb = eG
	goto Y
dd:
	jG = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	V = jG
	goto de
aI:
	if eI == 0 {
		goto dg
	}
	jI = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	if jI != 0 {
		jJ = Fn1275(m, C, V)
		a = m.M
		j = jJ
		goto aJ
	}
dg:
	jK = Fn1276(m, C, V)
	a = m.M
	j = jK
	goto aJ
df:
	eL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eL {
		goto aK
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eM
	if eM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	eN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eN {
		goto aL
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eO
	if eO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	eP = 1
	jL = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[12])))
	if j == eQ {
		aC = eP
		goto w
	}
	jM = m.G5
	if j != jM {
		goto dh
	}
	aC = 0
w:
	eY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aM:
	if aC != 0 {
		ae = 1
		goto j
	}
	jZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[3])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if e1 == 0 {
		goto di
	}
	j1 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	D = j1
dj:
	if D != 0 {
		goto dk
	}
	k = b
	l = d
	n = 458
	o = h
	goto b
dh:
	jN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jO = m.G33
	if jN != jO {
		goto dl
	}
	jP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jP != 1 {
		goto dm
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bT = aA & 32
	eR = int32(uint32(aA)>>2) & 7
	if eR == 1 {
		goto dn
	}
	if eR != 2 {
		goto do
	}
	if bT == 0 {
		goto dp
	}
	if aA&64 != 0 {
		goto dq
	}
	eS = 28
dr:
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(j+eS))))
	aB = jQ
x:
	if aB == 92 {
		aC = eP
		goto w
	}
dm:
	aC = 0
	goto w
dl:
	eW = 0
	jY = m.Env.PyObject_RichCompare(m, j, eQ, int32(2))
	a = m.M
	eX = Fn1252(m, jY)
	a = m.M
	if eX < eW {
		aF = eW
		aG = j
		aH = d
		aI = 455
		goto s
	}
	aC = eX
	goto w
do:
	if bT == 0 {
		goto ds
	}
	if aA&64 != 0 {
		goto dt
	}
	eU = 28
du:
	eV = j + eU
dv:
	jX = *(*int32)(unsafe.Add(a, uint32(eV)))
	aB = jX
	goto x
dp:
	jU = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	aB = jV
	goto x
dn:
	if bT == 0 {
		goto dw
	}
	if aA&64 != 0 {
		goto dx
	}
	eT = 28
dy:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(j+eT))))
	aB = jR
	goto x
dq:
	eS = 20
	goto dr
dw:
	jS = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	aB = jT
	goto x
dx:
	eT = 20
	goto dy
ds:
	jW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eV = jW
	goto dv
dt:
	eU = 20
	goto du
di:
	j2 = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	D = j2
	goto dj
dk:
	j3 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[4])))
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if e3 == 0 {
		goto dz
	}
	j5 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	W = j5
dA:
	e4 = 458
	if W != 0 {
		goto dB
	}
	p = 0
	q = D
	r = d
	s = e4
	goto c
dz:
	j6 = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	W = j6
	goto dA
dB:
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+52))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+56))
	if e7 == 0 {
		goto aN
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if e8 == 0 {
		goto aN
	}
	j7 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	E = j7
aO:
	if E == 0 {
		p = W
		q = D
		r = d
		s = e4
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e9 {
		goto aP
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fa
	if fa != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto aQ
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aQ:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fd <= a6 {
		goto aR
	}
	if a6 <= fd>>1 {
		goto aR
	}
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fe {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fe + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6 + 1
	kb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+a6<<2))) = E
dD:
	ff = 0
	fg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fg {
		ae = ff
		goto j
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fh
	if fh == 0 {
		fP = E
		goto aj
	}
	ae = ff
	goto j
aN:
	if e6 == 0 {
		goto dE
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	if j8 != 0 {
		j9 = Fn1275(m, D, W)
		a = m.M
		E = j9
		goto aO
	}
dE:
	ka = Fn1276(m, D, W)
	a = m.M
	E = ka
	goto aO
aR:
	kc = m.Env.PyList_Append(m, d, E)
	a = m.M
	if kc != -1 {
		goto dD
	}
	ag = E
	ah = 0
	ai = d
	aj = 458
	goto e
cB:
	kg = m.Env.PyObject_SetAttr(m, c, fn, ad)
	a = m.M
	fp = kg
	goto cC
cD:
	fr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fr {
		goto t
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fs
	if fs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto t
L:
	k = b
	l = d
	n = 461
	o = h
	goto b
cg:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto dF
	}
	kj = m.G20
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, fv, kk)
	a = m.M
	if kl == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	fw = Fn1199(m, bU)
	a = m.M
	if fw == 0 {
		goto L
	}
	X = fw
	goto al
ch:
	kp = m.Env.PyObject_GetAttr(m, X, fx)
	a = m.M
	Y = kp
	goto ci
cj:
	fz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fz {
		goto aS
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fA
	if fA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	kq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kr = m.G32
	if kq == kr {
		goto dG
	}
	aE = Y
	ar = 0
	fF = -2147483647
	fG = b + 68
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	fH = Fn1200(m, aE, fG, fF)
	a = m.M
	if ar == 0 {
		goto M
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fI {
		goto M
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fJ
	if fJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	fK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fK {
		goto aT
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fL
	if fL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	if fH == 0 {
		goto L
	}
	aO = b
	aP = d
	aQ = fH
	goto a6
dG:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fB {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fB + 1
dI:
	fC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fC {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fC + 1
dJ:
	fD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fD {
		goto aU
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fE
	if fE != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aU:
	aE = bV
	ar = bW
	fF = 2
	fG = b + 64
	goto dH
cd:
	kv = m.Env.PyObject_GetAttr(m, c, fQ)
	a = m.M
	v = kv
	goto ce
cf:
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kw = m.G27
	kx = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[6])))
	if fS != kw {
		goto dK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bX&1 == 0 {
		goto dL
	}
	fT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fT {
		af = as
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fT + 1
	af = as
aV:
	fY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fY {
		goto aW
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fZ
	if fZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	kH = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[4])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(kI)+76))
	if f1 == 0 {
		goto dM
	}
	kJ = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, c, f0, af)
	a = m.M
	f2 = kJ
dN:
	if 0 <= f2 {
		goto dO
	}
	G = af
	H = b
	I = d
	J = 459
	K = h
	goto f
o:
	if at != 0 {
		af = at
		goto aV
	}
	ag = v
	ah = 0
	ai = d
	aj = 459
	goto e
dP:
	fW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if fU != 0 {
		goto dQ
	}
	fX = fW
dR:
	kG = m.Env.PyLong_FromLong(m, fX+1)
	a = m.M
	at = kG
	goto o
dK:
	kD = m.G25
	if fS != kD {
		goto dS
	}
	kS = *(*float64)(unsafe.Add(a, uint32(v)+8))
	kE = m.Env.PyFloat_FromDouble(m, base.F64_add(kS, float64(1)))
	a = m.M
	at = kE
	goto o
dL:
	fU = bX & 2
	fV = int32(uint32(bX) >> 3)
	if fV == 1 {
		goto dP
	}
	if fV != 2 {
		goto dT
	}
	gE = int64(*(*uint32)(unsafe.Add(a, uint32(v)+16)))
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(v)+12)))
	b7 = gE<<30 | gF
	if fU != 0 {
		goto dU
	}
	b8 = b7
dV:
	ky = m.Env.PyLong_FromLongLong(m, b8+1)
	a = m.M
	at = ky
	goto o
dT:
	kz = m.G27
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+48))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, v, as)
	a = m.M
	at = kC
	goto o
dU:
	b8 = 0 - b7
	goto dV
dS:
	kF = m.Env.PyNumber_InPlaceAdd(m, v, as)
	a = m.M
	at = kF
	goto o
dQ:
	fX = 0 - fW
	goto dR
dM:
	kK = m.Env.PyObject_SetAttr(m, c, f0, af)
	a = m.M
	f2 = kK
	goto dN
dO:
	f3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f3 {
		an = ae
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f4
	if f4 != 0 {
		an = ae
		goto m
	}
	f5 = af
	f6 = ae
	goto ai
}
func Fn1315(m *base.Module, l0 int32) int32 {
	a := m.M
	var kw, c, kx, dz, ky, kz, kA, dA, dB, bZ, cU, dC, dD, dE, dF, dG int32
	var dH, cV, kB, kC, kD, kE, cW, dI, cX, dJ, kF, dK, cY, kG, dL, kH int32
	var dM, dN, dO, dP, dQ, dR, dS, cZ, x, a9, dT, dU, c0, kI, kJ, aM int32
	var b0, aj, kK, kL, dV, dW, kM, dX, dY, c1, ba, kN, kO, c2, b1, c3 int32
	var c4, b2, b3, c5, c6, b4, c7, kP, kQ, dZ, d0, b5, kR, b6, d1, d2 int32
	var kS, d3, d4, c8, b7, d5, d6, d7, c9, da, d8, d9, ea, eb, ec, db int32
	var ed, kT, kU, kV, ee, bb, kW, ef, dc, kX, eg, kY, eh, kZ, k0, ei int32
	var bc, ej, ek, el, em, k1, k2, en, k3, k4, dd, k5, eo, k6, k7, k8 int32
	var de, k9, la, lb, lc, df, ld, le, ep, lf, lg, lh, li, lj, lk, ll int32
	var lm, ln, eq, aN, er, es, lo, lp, lq, et, eu, b8, lr, ls, aO, ev int32
	var lt, lu, lv, ew, ex, ey, lw, ez, lx, ak, eA, ly, eB, aP, eC, lz int32
	var lA, lB, eD, eE, eF, eG, eH, lC, eI, lD, al, eJ, lE, lF, aQ, eK int32
	var eL, lG, lH, lI, eM, eN, eO, eP, eQ, lJ, C, lK, am, eR, lL, eS int32
	var aR, eT, lM, lN, lO, eU, eV, eW, eX, dg, lP, lQ, lR, aS, eY, eZ int32
	var lS, lT, lU, e0, e1, lV, lW, N, lX, e2, lY, e3, lZ, l1, aT, bd int32
	var e4, e5, e6, l2, l3, aU, e7, e8, e9, fa, l4, l5, l6, fb, fc, be int32
	var l7, l8, l9, ma, an, mb, fd, fe, mc, md, me, ff, fg, dh, b9, mf int32
	var fh, mg, mh, g, fi, bf, mi, mj, mk, ml, O, mm, mn, mo, mp, fj int32
	var mq, mr, fk, fl, fm, fn, fo, bg, ms, mt, mu, mv, P, mw, mx, my int32
	var mz, fp, mA, mB, fq, fr, fs, ft, fu, bh, mC, mD, mE, mF, Q, mG int32
	var mH, mI, mJ, fv, mK, mL, fw, fx, fy, fz, fA, bi, mM, mN, mO, mP int32
	var R, mQ, mR, mS, mT, fB, mU, mV, fC, fD, fE, fF, fG, bj, mW, mX int32
	var mY, mZ, S, m0, m1, m2, m3, fH, m4, m5, fI, fJ, fK, fL, fM, m6 int32
	var m7, fN, ca, m8, ao, m9, fO, fP, na, nb, nc, fQ, fR, fS, fT, bk int32
	var nd, ne, nf, ng, ap, nh, fU, fV, ni, nj, nk, fW, fX, bl, nl, nm int32
	var nn, no, aq, np, cb, fY, nq, nr, ns, fZ, f0, nt, nu, aV, f1, v int32
	var f2, f3, f4, t, f5, f6, u, f7, nv, nw, T, nx, f8, ny, f9, nz int32
	var nA, s, ga, gb, gc, di, gd, nB, nC, b, ge, nD, nE, gf, gg, nF int32
	var nG, nH, gh, nI, nJ, nK, nL, gi, gj, gk, nM, nN, gl, gm, gn, nO int32
	var nP, gp, gq, gr, nQ, nR, gs, gt, gu, nS, nT, gv, gw, gx, nU, nV int32
	var gy, gz, gA, nW, nX, gB, gC, gD, nY, nZ, n0, gE, n1, n2, n3, n4 int32
	var gF, gG, gH, n5, n6, n7, gI, n8, n9, oa, ob, gJ, gK, gL, oc, od int32
	var oe, gM, of, og, oh, oi, gN, dj, gO, gP, bm, oj, ok, ol, om, U int32
	var on, oo, op, oq, gQ, or, os, gR, gS, gT, gU, gV, bn, ot, ou, ov int32
	var ow, V, ox, oy, oz, oA, gW, oB, oC, gX, gY, gZ, g0, g1, bo, oD int32
	var oE, oF, oG, W, oH, oI, oJ, oK, g2, oL, oM, g3, g4, g5, g6, bp int32
	var cc, oN, oO, X, oP, g7, oQ, g8, oR, oS, ar, g9, ha, bq, oT, oU int32
	var oV, oW, aW, oX, hb, as, hc, hd, he, hf, oY, oZ, o0, hg, o1, o2 int32
	var hh, hi, hj, hk, br, cd, o3, o4, Y, o5, hl, o6, hm, o7, o8, at int32
	var hn, ho, bs, o9, pa, pb, pc, aX, pd, hp, au, hq, hr, hs, ht, pe int32
	var pf, pg, hu, ph, pi, hv, hw, hx, hy, bt, ce, pj, pk, Z, pl, hz int32
	var pm, hA, pn, po, av, hB, hC, bu, pp, pq, pr, ps, aY, pt, hD, aw int32
	var hE, hF, hG, hH, pu, pv, pw, hI, px, py, hJ, hK, hL, hM, bv, cf int32
	var pz, pA, aa, pB, hN, pC, hO, pD, pE, ax, hP, hQ, bw, pF, pG, pH int32
	var pI, aZ, pJ, hR, ay, hS, hT, hU, hV, pK, pL, pM, hW, pN, pO, hX int32
	var hY, hZ, h0, bx, cg, pP, pQ, ab, pR, h1, pS, h2, pT, pU, az, h3 int32
	var h4, by, pV, pW, pX, pY, a0, pZ, h5, aA, h6, h7, h8, h9, p0, p1 int32
	var p2, ia, p3, p4, ib, ic, id, ie, p5, p6, aB, ig, p7, ih, ii, p8 int32
	var p9, qa, ij, ik, il, im, in, io, ip, iq, ir, is, qb, qc, a1, w int32
	var it, iu, iv, iw, ch, h, ix, iy, iz, i, iA, dk, iB, qd, qe, d int32
	var dl, iC, qf, qg, iD, iE, iF, qh, qi, qj, iG, qk, ql, qm, qn, iH int32
	var dm, bz, qo, qp, qq, qr, ac, qs, qt, qu, qv, iI, qw, qx, iJ, iK int32
	var iL, iM, iN, bA, qy, qz, qA, qB, ad, qC, qD, qE, qF, iO, qG, qH int32
	var iP, iQ, iR, iS, iT, bB, qI, qJ, qK, qL, ae, qM, qN, qO, qP, iU int32
	var qQ, qR, iV, iW, iX, iY, iZ, bC, qS, qT, qU, qV, af, qW, qX, qY int32
	var qZ, i0, q0, q1, i1, i2, i3, i4, i5, bD, q2, q3, q4, q5, ag, q6 int32
	var q7, q8, q9, i6, ra, rb, i7, i8, i9, ja, jb, bE, rc, rd, re, rf int32
	var ah, rg, rh, ri, rj, jc, rk, rl, jd, je, jf, jg, jh, bF, rm, rn int32
	var ro, rp, ai, rq, rr, rs, rt, ji, ru, rv, jj, jk, jl, jm, jn, dn int32
	var rw, rx, I, ry, jo, rz, rA, bG, jp, jq, jr, js, do, dp, a2, jt int32
	var ju, jv, jw, jx, rB, rC, rD, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, rE, rF, bH, a3, jK, jL, jM, jN, rG, rH, rI, jO, jP int32
	var a4, jQ, jR, rJ, rK, rL, jS, jT, jU, jV, jW, jX, dq, dr, ds, jY int32
	var bI, bJ, bK, J, K, L, aC, dt, a5, a6, jZ, j0, j1, ci, cj, ck int32
	var cl, j2, j3, j4, j5, j6, D, E, F, G, H, du, aD, aE, aF, aG int32
	var cm, a7, a8, j7, cn, co, cp, y, z, A, B, cq, j, k, l, n int32
	var o, p, q, r, cr, cs, bL, ct, cu, cv, cw, cx, cy, j8, j9, cz int32
	var cA, cB, cC, cD, cE, cF, cG, ka, kb, bM, bN, bO, bP, bQ, bR, bS int32
	var cH, cI, cJ, cK, cL, cM, cN, kc, kd, bT, bU, bV, bW, aH, bX, ke int32
	var kf, cO, cP, cQ, cR, cS, kg, kh, aI, aJ, aK, aL, ki, kj, kk, kl int32
	var km, kn, bY, ko, rM, rN, rO, dv, dw, kp, kq, e, f, rP, kr, rQ int32
	var rR, dx, ks, cT, rS, kt, ku, rT, rU, rV, rW, rX, rY, kv, dy int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kF, mb, mm, mw, mG, mQ, m0, m9, nh, np, on, ox, oH, oX, pd, pt
	_, _, _, _, _, _, _, _, _, _, _ = pJ, pZ, p7, qs, qC, qM, qW, q6, rg, rq, ry
	kw = m.G0
	c = kw - 256
	m.G0 = c
	kx = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[13])))
	if dz == 0 {
		goto a3
	}
	if dz != l0 {
		goto a4
	}
	dy = 0
x:
	m.G0 = c + 256
	return dy
a3:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dA + 1
a5:
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[13]))) = l0
	bZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[14]))) = bZ
	cU = 0
	if bZ != 0 {
		goto a6
	}
	e = cU
	f = 1
a:
	rP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[13])))
	if kr == 0 {
		goto a7
	}
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[14])))
	if e^1|base.B2i32(rR == 0) != 0 {
		cT = kr
		goto a8
	}
	dx = m.G1
	Fn1332(m, dx+65818, f, dx+2799)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[13])))
	if ks == 0 {
		goto g
	}
	cT = ks
a8:
	rS = m.G1
	*(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[13]))) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kt {
		goto g
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ku
	if ku != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
g:
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[13])))
	if rY != 0 {
		goto a9
	}
	kv = -1
ba:
	dy = kv
	goto x
a4:
	ky = m.G1
	kz = m.G6
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	m.Env.PyErr_SetString(m, kA, ky+104997)
	a = m.M
	dy = -1
	goto x
a6:
	dC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dC + 1
bb:
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[15]))) = dE
	if dE == 0 {
		e = cU
		f = 1
		goto a
	}
	dF = m.G1
	dG = m.Env.PyImport_AddModuleRef(m, dF+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[16]))) = dG
	if dG == 0 {
		e = cU
		f = 1
		goto a
	}
	dH = 0
	cV = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[13])))
	kC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[15])))
	kD = m.Env.PyObject_SetAttrString(m, kB, cV+88284, kC)
	a = m.M
	if !(dH <= kD) {
		e = dH
		f = 1
		goto a
	}
	kE = m.G7
	cW = *(*int32)(unsafe.Add(a, uint32(kE)))
	if cW&-65536 == 51314688 {
		goto bc
	}
	dI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cW)>>(uint(dI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cX + 65823
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cX + 57881
	dJ = c + 48
	kF = m.Env.PyOS_snprintf(m, dJ, int32(200), cX+79303, c+dI)
	a = m.M
	dK = 1
	cY = 0
	kG = m.Env.PyErr_WarnEx(m, cY, dJ, dK)
	a = m.M
	if kG < cY {
		e = cY
		f = dK
		goto a
	}
bc:
	dL = 0
	kH = m.G1
	dM = m.Env.PyTuple_New(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[17]))) = dM
	if dM == 0 {
		e = dL
		f = 1
		goto a
	}
	dN = 0
	dO = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, dO+107136, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[18]))) = dP
	if dP == 0 {
		e = dN
		f = 1
		goto a
	}
	dQ = 0
	dR = m.G1
	dS = m.Env.PyUnicode_FromStringAndSize(m, dR+107136, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[19]))) = dS
	if dS == 0 {
		e = dQ
		f = 1
		goto a
	}
	cZ = 0
	x = m.Env.PyBytes_FromStringAndSize(m, cZ, int32(6539))
	a = m.M
	if x == cZ {
		e = cZ
		f = 1
		goto a
	}
	a9 = x + 16
	dT = 0
	dU = dT
	c0 = dT
bd:
	kI = m.G1
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI+173568+c0))))
	aM = dU
	b0 = kJ | 65280
	aj = c0 + 1
be:
	if b0&1 == 0 {
		goto bf
	}
	kK = m.G1
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(kK+173568+aj))))
	*(*uint8)(unsafe.Add(a, uint32(a9+aM))) = uint8(kL)
	dV = 1
	b2 = aM + dV
	b3 = aj + dV
bg:
	if 6539 <= uint32(b2) {
		goto bh
	}
	if b0&512 == 0 {
		dU = b2
		c0 = b3
		goto bd
	}
	aM = b2
	b0 = int32(uint32(b0) >> 1)
	aj = b3
	goto be
bh:
	if b3 != 4052 {
		goto bi
	}
	c5 = 0
	c6 = c5
	b4 = c5
	c7 = c5
bj:
	kP = m.G1
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(kP+172832+b4))))
	dZ = kQ & 4095
	d0 = 0
	b5 = m.Env.PyUnicode_DecodeUTF8(m, a9+c6, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b5
	if b5 == d0 {
		b6 = b5
		goto y
	}
	if uint32(c7) < 27 {
		b6 = b5
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = kR
y:
	if b6 != 0 {
		goto bk
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	e = 0
	f = 1
	goto a
bf:
	dW = aj + 2
	kM = m.G1
	dX = kM + 173568 + aj
	dY = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	c1 = dY & 255
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dX+1))))
	if dY <= -1 {
		goto bl
	}
	c2 = dW
	b1 = ba
	c3 = c1
A:
	c4 = b1 + 3
	if c4 == 0 {
		goto bm
	}
	base.MemoryCopy(m, a9+aM, a9+(aM-(c3+b1))+-3, c4)
bm:
	b2 = c4 + aM
	b3 = c2
	goto bg
bl:
	if !(base.I32_extend8_s(ba) < 0) {
		c2 = dW
		b1 = ba & 31
		c3 = ba<<2&384 + c1
		goto A
	}
	kN = m.G1
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN+173568+aj+2))))
	c2 = aj + 3
	b1 = kO
	c3 = ba<<7&16256 + c1
	goto A
bi:
	rM = m.G1
	rN = m.G6
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	m.Env.PyErr_SetString(m, rO, rM+77807)
	a = m.M
	dv = 0
	dw = 1
	kp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kp {
		e = dv
		f = dw
		goto a
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kq
	if kq != 0 {
		e = dv
		f = dw
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = dv
	f = dw
	goto a
bn:
	c8 = d3
	b7 = -92
bo:
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+173472+b7+92))))
	d7 = m.Env.PyBytes_FromStringAndSize(m, a9+c8, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5+917732+b7+968))) = d7
	if d7 != 0 {
		goto bp
	}
	c9 = 0
	da = 1
	d8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d8 {
		e = c9
		f = da
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d9
	if d9 != 0 {
		e = c9
		f = da
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = c9
	f = da
	goto a
bk:
	kS = m.G1
	*(*int32)(unsafe.Add(a, uint32(kS+917732+b4+240))) = b6
	d3 = c6 + dZ
	d4 = c7 + 1
	if d4 != 159 {
		c6 = d3
		b4 = b4 + 4
		c7 = d4
		goto bj
	}
	goto bn
bq:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	db = 240
br:
	ed = 1
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT+917732+db)))
	kV = m.Env.PyObject_Hash(m, kU)
	a = m.M
	if kV == -1 {
		goto bs
	}
	ee = db + 4
	if ee != 968 {
		db = ee
		goto br
	}
	bb = 0
	kW = m.G1
	ef = m.Env.PyLong_FromLong(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[20]))) = ef
	if ef == bb {
		e = bb
		f = ed
		goto a
	}
	dc = 1
	kX = m.G1
	eg = m.Env.PyLong_FromLong(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[21]))) = eg
	if eg == 0 {
		e = bb
		f = dc
		goto a
	}
	kY = m.G1
	eh = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[22]))) = eh
	if eh == 0 {
		e = bb
		f = dc
		goto a
	}
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		goto d
	}
	k0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = k0
	ei = 1
	bc = m.Env.PyTuple_Pack(m, ei, c)
	a = m.M
	if bc == 0 {
		goto bt
	}
	ej = m.G1
	ek = Fn1316(m, 0, ej+722336, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[23]))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < el {
		en = ek
		goto bu
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = em
	if em != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bv:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[23])))
	en = k2
bu:
	if en != 0 {
		goto bw
	}
bt:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 != 0 {
		bY = ei
		goto l
	}
bw:
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 != 0 {
		goto d
	}
	dd = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[23])))
	eo = Fn1316(m, k5, dd+722424, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[24]))) = eo
	if eo != 0 {
		goto bx
	}
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 != 0 {
		goto d
	}
bx:
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[25])))
	if k8 == 0 {
		goto by
	}
	de = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[13])))
	la = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[26])))
	lb = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[27])))
	lc = m.Env.PyObject_SetAttr(m, k9, la, lb)
	a = m.M
	if lc < 0 {
		goto d
	}
by:
	df = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if df == 0 {
		goto d
	}
	ld = m.G1
	le = m.Env.PyDict_GetItemString(m, df, ld+65823)
	a = m.M
	if le != 0 {
		goto bz
	}
	ep = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[13])))
	lg = m.Env.PyDict_SetItemString(m, df, ep+65823, lf)
	a = m.M
	if lg < 0 {
		goto d
	}
bz:
	lh = Fn1317(m)
	a = m.M
	if lh < 0 {
		goto d
	}
	li = Fn1318(m)
	a = m.M
	if li < 0 {
		goto d
	}
	lj = Fn1319(m)
	a = m.M
	if lj < 0 {
		goto d
	}
	lk = Fn1320(m)
	a = m.M
	if lk < 0 {
		goto d
	}
	ll = Fn1321(m)
	a = m.M
	if ll < 0 {
		goto d
	}
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[28])))
	eq = 0
	aN = Fn1322(m, ln, eq, eq)
	a = m.M
	if aN != 0 {
		goto bA
	}
	e = 1
	f = 6
	goto a
bp:
	ea = b7 + 4
	if ea != 0 {
		c8 = c8 + d6
		b7 = ea
		goto bo
	}
	goto bq
d:
	ko = 1
	e = ko
	f = ko
	goto a
l:
	e = 1
	f = bY
	goto a
n:
	if aI == 0 {
		goto s
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ki {
		goto s
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kj
	if kj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aL == 0 {
		goto t
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kk {
		goto t
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kl
	if kl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	if aK == 0 {
		bY = aJ
		goto l
	}
	km = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < km {
		bY = aJ
		goto l
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kn
	if kn != 0 {
		bY = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	bY = aJ
	goto l
C:
	kg = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kg {
		aI = cO
		aJ = cP
		aK = cQ
		aL = cR
		goto n
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = kh
	if kh != 0 {
		aI = cO
		aJ = cP
		aK = cQ
		aL = cR
		goto n
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	aI = cO
	aJ = cP
	aK = cQ
	aL = cR
	goto n
o:
	if aH == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	if bX == 0 {
		aI = bT
		aJ = bU
		aK = bV
		aL = bW
		goto n
	}
	cO = bT
	cP = bU
	cQ = bV
	cR = bW
	cS = bX
	goto C
D:
	kc = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kc {
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		aH = cM
		bX = cN
		goto o
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kd
	if kd != 0 {
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		aH = cM
		bX = cN
		goto o
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	bT = cH
	bU = cI
	bV = cJ
	bW = cK
	aH = cM
	bX = cN
	goto o
p:
	if bQ == 0 {
		bT = bM
		bU = bN
		bV = bO
		bW = bP
		aH = bR
		bX = bS
		goto o
	}
	cH = bM
	cI = bN
	cJ = bO
	cK = bP
	cL = bQ
	cM = bR
	cN = bS
	goto D
E:
	ka = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ka {
		bM = cz
		bN = cA
		bO = cB
		bP = cD
		bQ = cE
		bR = cF
		bS = cG
		goto p
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kb
	if kb != 0 {
		bM = cz
		bN = cA
		bO = cB
		bP = cD
		bQ = cE
		bR = cF
		bS = cG
		goto p
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bM = cz
	bN = cA
	bO = cB
	bP = cD
	bQ = cE
	bR = cF
	bS = cG
	goto p
v:
	j8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < j8 {
		goto F
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = j9
	if j9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
F:
	if cu == 0 {
		bM = cr
		bN = cs
		bO = ct
		bP = cv
		bQ = cw
		bR = cx
		bS = cy
		goto p
	}
	cz = cr
	cA = cs
	cB = ct
	cC = cu
	cD = cv
	cE = cw
	cF = cx
	cG = cy
	goto E
b:
	cr = j
	cs = k
	bL = l
	ct = 0
	cu = n
	cv = o
	cw = p
	cx = q
	cy = r
	goto v
c:
	cq = 0
	j = cq
	k = y
	l = z
	n = A
	o = cq
	p = B
	q = cq
	r = cq
	goto b
q:
	y = cn
	z = co
	A = cp
	B = 0
	goto c
j:
	j7 = 0
	y = a7
	z = a8
	A = j7
	B = j7
	goto c
h:
	cm = 0
	j = cm
	k = aD
	l = aE
	n = aF
	o = cm
	p = cm
	q = aG
	r = cm
	goto b
e:
	du = 0
	cz = du
	cA = D
	cB = du
	cC = E
	cD = du
	cE = F
	cF = G
	cG = H
	goto E
G:
	D = j3
	E = j4
	F = j5
	G = j6
	H = 0
	goto e
r:
	j2 = 0
	cr = ci
	cs = 121
	bL = u
	ct = j2
	cu = t
	cv = j2
	cw = cj
	cx = ck
	cy = cl
	goto v
H:
	ci = j0
	cj = b
	ck = j1
	cl = s
	goto r
k:
	jZ = 0
	j = jZ
	k = a5
	l = u
	n = t
	o = jZ
	p = b
	q = a6
	r = s
	goto b
i:
	dt = 0
	j = dt
	k = aC
	l = u
	n = t
	o = dt
	p = b
	q = dt
	r = s
	goto b
f:
	j = J
	k = K
	l = u
	n = t
	o = 0
	p = b
	q = L
	r = s
	goto b
m:
	j = 0
	k = bI
	l = u
	n = t
	o = bJ
	p = b
	q = bK
	r = s
	goto b
w:
	jY = 0
	cr = jY
	cs = dq
	bL = u
	ct = dr
	cu = t
	cv = jY
	cw = b
	cx = ds
	cy = s
	goto v
I:
	jX = 0
	cO = jX
	cP = jU
	cQ = jV
	cR = jX
	cS = jW
	goto C
bs:
	e = 0
	f = ed
	goto a
bA:
	er = 0
	es = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[14])))
	lp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[28])))
	lq = m.Env.PyDict_SetItem(m, lo, lp, aN)
	a = m.M
	if !(er <= lq) {
		y = 6
		z = aN
		A = er
		B = 0
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
J:
	b8 = 0
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[29])))
	aO = Fn1322(m, ls, b8, b8)
	a = m.M
	if aO == 0 {
		e = 1
		f = 7
		goto a
	}
	ev = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[14])))
	lu = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[29])))
	lv = m.Env.PyDict_SetItem(m, lt, lu, aO)
	a = m.M
	if !(0 <= lv) {
		y = 7
		z = aO
		A = b8
		B = 0
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ew {
		goto K
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex
	if ex != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
K:
	ey = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lw
	ez = 1
	lx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[31])))
	ak = Fn1322(m, lx, c+48, ez)
	a = m.M
	if ak == 0 {
		e = ez
		f = 8
		goto a
	}
	eA = 8
	ly = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[30])))
	aP = Fn1323(m, ak, eB)
	a = m.M
	if aP == 0 {
		cn = eA
		co = ak
		cp = b8
		goto q
	}
	eC = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[14])))
	lB = m.Env.PyDict_SetItem(m, lA, eB, aP)
	a = m.M
	if !(eC <= lB) {
		y = eA
		z = ak
		A = aP
		B = eC
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto L
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eE
	if eE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	eF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eF {
		goto M
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eG
	if eG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	eH = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lC
	eI = 1
	lD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[31])))
	al = Fn1322(m, lD, c+48, eI)
	a = m.M
	if al == 0 {
		e = eI
		f = 9
		goto a
	}
	eJ = 9
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[32])))
	aQ = Fn1323(m, al, lF)
	a = m.M
	if aQ == 0 {
		a7 = eJ
		a8 = al
		goto j
	}
	eK = 0
	eL = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[14])))
	lH = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[33])))
	lI = m.Env.PyDict_SetItem(m, lG, lH, aQ)
	a = m.M
	if lI < eK {
		y = eJ
		z = al
		A = aQ
		B = eK
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eM {
		goto N
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eN
	if eN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
N:
	eO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eO {
		goto O
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eP
	if eP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	eQ = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lJ
	C = 1
	lK = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[35])))
	am = Fn1322(m, lK, c+48, C)
	a = m.M
	if am == 0 {
		e = C
		f = 10
		goto a
	}
	eR = 10
	lL = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[34])))
	aR = Fn1323(m, am, eS)
	a = m.M
	if aR == 0 {
		a7 = eR
		a8 = am
		goto j
	}
	eT = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[14])))
	lO = m.Env.PyDict_SetItem(m, lN, eS, aR)
	a = m.M
	if lO < eT {
		y = eR
		z = am
		A = aR
		B = eT
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		goto P
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto Q
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	dg = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lR
	aS = Fn1324(m, c+48, 3)
	a = m.M
	if aS == 0 {
		e = C
		f = 12
		goto a
	}
	eY = 0
	eZ = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[14])))
	lT = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[39])))
	lU = m.Env.PyDict_SetItem(m, lS, lT, aS)
	a = m.M
	if !(eY <= lU) {
		y = 12
		z = aS
		A = eY
		B = 0
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[29])))
	N = Fn1325(m, lW)
	a = m.M
	if N == 0 {
		e = C
		f = 19
		goto a
	}
	lX = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[40])))
	lY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if e3 == 0 {
		goto bB
	}
	lZ = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, N, e2)
	a = m.M
	aT = lZ
bC:
	if aT != 0 {
		goto bD
	}
	bd = 0
	cH = bd
	cI = 19
	cJ = bd
	cK = bd
	cL = N
	cM = bd
	cN = bd
	goto D
bB:
	l1 = m.Env.PyObject_GetAttr(m, N, e2)
	a = m.M
	aT = l1
	goto bC
bD:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto S
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e6
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	aU = Fn1326(m, aT, c+52, -2147483647, e6)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		goto T
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	if aU == 0 {
		e = C
		f = 19
		goto a
	}
	e9 = 0
	fa = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[14])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[42])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, aU)
	a = m.M
	if !(e9 <= l6) {
		y = 19
		z = aU
		A = e9
		B = 0
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fb {
		goto U
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fc
	if fc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	be = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[43])))
	l8 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[44])))
	l9 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[14])))
	ma = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[45])))
	an = Fn1327(m, be+721968, l7, l8, l9, ma)
	a = m.M
	if an == 0 {
		e = C
		f = 21
		goto a
	}
	mb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	fd = 0
	fe = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[14])))
	md = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[43])))
	me = m.Env.PyDict_SetItem(m, mc, md, an)
	a = m.M
	if !(fd <= me) {
		y = 21
		z = an
		A = fd
		B = 0
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ff {
		goto V
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fg
	if fg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	dh = 0
	b9 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[17])))
	fh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[46])))
	mg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[44])))
	mh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[47])))
	g = Fn1328(m, dh, mf, fh, fh, dh, mg, mh)
	a = m.M
	if g == 0 {
		e = C
		f = 27
		goto a
	}
	fi = 50
	bf = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[48])))
	mj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[44])))
	mk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[14])))
	ml = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[49])))
	O = Fn1327(m, bf+721984, mi, mj, mk, ml)
	a = m.M
	if O == 0 {
		cn = fi
		co = g
		cp = dh
		goto q
	}
	mm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mo = m.G9
	mp = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[50])))
	if mn != mo {
		goto bE
	}
	mq = m.Env.PyDict_SetItem(m, g, fj, O)
	a = m.M
	fk = mq
bF:
	fl = 0
	if fk < fl {
		aD = fi
		aE = g
		aF = fl
		aG = O
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto W
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	fo = 64
	bg = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[51])))
	mt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[44])))
	mu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[14])))
	mv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[52])))
	P = Fn1327(m, bg+722000, ms, mt, mu, mv)
	a = m.M
	if P == 0 {
		a7 = fo
		a8 = g
		goto j
	}
	mw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	my = m.G9
	mz = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[53])))
	if mx != my {
		goto bG
	}
	mA = m.Env.PyDict_SetItem(m, g, fp, P)
	a = m.M
	fq = mA
bH:
	fr = 0
	if fq < fr {
		aD = fo
		aE = g
		aF = fr
		aG = P
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fs {
		goto X
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ft
	if ft != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	fu = 69
	bh = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[54])))
	mD = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[44])))
	mE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[14])))
	mF = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[55])))
	Q = Fn1327(m, bh+722016, mC, mD, mE, mF)
	a = m.M
	if Q == 0 {
		a7 = fu
		a8 = g
		goto j
	}
	mG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mI = m.G9
	mJ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[56])))
	if mH != mI {
		goto bI
	}
	mK = m.Env.PyDict_SetItem(m, g, fv, Q)
	a = m.M
	fw = mK
bJ:
	fx = 0
	if fw < fx {
		aD = fu
		aE = g
		aF = fx
		aG = Q
		goto h
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fy {
		goto Y
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fz
	if fz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	fA = 87
	bi = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[57])))
	mN = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[44])))
	mO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[14])))
	mP = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[58])))
	R = Fn1327(m, bi+722032, mM, mN, mO, mP)
	a = m.M
	if R == 0 {
		a7 = fA
		a8 = g
		goto j
	}
	mQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mS = m.G9
	mT = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[59])))
	if mR != mS {
		goto bK
	}
	mU = m.Env.PyDict_SetItem(m, g, fB, R)
	a = m.M
	fC = mU
bL:
	fD = 0
	if fC < fD {
		aD = fA
		aE = g
		aF = fD
		aG = R
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fE {
		goto Z
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fF
	if fF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	fG = 94
	bj = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[60])))
	mX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[44])))
	mY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[14])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[61])))
	S = Fn1327(m, bj+722048, mW, mX, mY, mZ)
	a = m.M
	if S == 0 {
		a7 = fG
		a8 = g
		goto j
	}
	m0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m2 = m.G9
	m3 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[62])))
	if m1 != m2 {
		goto bM
	}
	m4 = m.Env.PyDict_SetItem(m, g, fH, S)
	a = m.M
	fI = m4
bN:
	fJ = 0
	if fI < fJ {
		aD = fG
		aE = g
		aF = fJ
		aG = S
		goto h
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fK {
		goto aa
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fL
	if fL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	fM = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[17])))
	m7 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[46])))
	fN = 27
	ca = 0
	m8 = m.G8
	ao = Fn1329(m, m8, m7, m6, g, ca, ca)
	a = m.M
	if ao == ca {
		cn = fN
		co = g
		cp = ca
		goto q
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	fO = 0
	fP = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[14])))
	nb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[46])))
	nc = m.Env.PyDict_SetItem(m, na, nb, ao)
	a = m.M
	if nc < fO {
		aD = fN
		aE = g
		aF = fO
		aG = ao
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fS {
		goto ac
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fT
	if fT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	bk = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[63])))
	ne = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[44])))
	nf = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[14])))
	ng = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[64])))
	ap = Fn1327(m, bk+722064, nd, ne, nf, ng)
	a = m.M
	if ap != 0 {
		goto bO
	}
	e = C
	f = 103
	goto a
bE:
	mr = m.Env.PyObject_SetItem(m, g, fj, O)
	a = m.M
	fk = mr
	goto bF
bG:
	mB = m.Env.PyObject_SetItem(m, g, fp, P)
	a = m.M
	fq = mB
	goto bH
bI:
	mL = m.Env.PyObject_SetItem(m, g, fv, Q)
	a = m.M
	fw = mL
	goto bJ
bK:
	mV = m.Env.PyObject_SetItem(m, g, fB, R)
	a = m.M
	fC = mV
	goto bL
bM:
	m5 = m.Env.PyObject_SetItem(m, g, fH, S)
	a = m.M
	fI = m5
	goto bN
bO:
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	fU = 0
	fV = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[14])))
	nj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[63])))
	nk = m.Env.PyDict_SetItem(m, ni, nj, ap)
	a = m.M
	if !(fU <= nk) {
		y = 103
		z = ap
		A = fU
		B = 0
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fW {
		goto ad
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fX
	if fX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ad:
	bl = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[65])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[44])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[14])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	aq = Fn1327(m, bl+722080, nl, nm, nn, no)
	a = m.M
	if aq == 0 {
		e = C
		f = 108
		goto a
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	cb = 0
	fY = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[14])))
	nr = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[65])))
	ns = m.Env.PyDict_SetItem(m, nq, nr, aq)
	a = m.M
	if !(cb <= ns) {
		y = 108
		z = aq
		A = cb
		B = 0
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fZ {
		goto ae
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f0
	if f0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ae:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[46])))
	aV = Fn1325(m, nu)
	a = m.M
	if aV == 0 {
		e = C
		f = 121
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aV
	f1 = 121
	v = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if v == 0 {
		cn = f1
		co = aV
		cp = cb
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f2 {
		goto af
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f3
	if f3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
af:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f4 + 1
bP:
	t = Fn1330(m, v)
	a = m.M
	if t == 0 {
		aD = f1
		aE = v
		aF = cb
		aG = v
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		j3 = 121
		j4 = t
		j5 = 0
		j6 = v
		goto G
	}
	f7 = 0
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[28])))
	T = Fn1325(m, nw)
	a = m.M
	if T != 0 {
		goto bQ
	}
	ga = 0
bR:
	ci = f7
	cj = ga
	ck = v
	cl = 0
	goto r
bS:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto ah
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	di = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[36])))
	nB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[44])))
	nC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[67])))
	b = Fn1328(m, s, t, gd, gd, u, nB, nC)
	a = m.M
	if b != 0 {
		goto bT
	}
	ci = f7
	cj = 0
	ck = v
	cl = s
	goto r
bQ:
	nx = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[68])))
	ny = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if f9 == 0 {
		goto bU
	}
	nz = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, T, f8)
	a = m.M
	s = nz
bV:
	if s != 0 {
		goto bS
	}
	ga = T
	goto bR
bU:
	nA = m.Env.PyObject_GetAttr(m, T, f8)
	a = m.M
	s = nA
	goto bV
bT:
	if t == v {
		goto bW
	}
	ge = 0
	nD = m.G1
	nE = m.Env.PyDict_SetItemString(m, b, nD+88616, v)
	a = m.M
	if nE < ge {
		j0 = ge
		j1 = v
		goto H
	}
bW:
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gf {
		goto ai
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gg
	if gg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nG = m.G9
	nH = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[69])))
	if nF != nG {
		goto bX
	}
	nI = m.G14
	nJ = m.Env.PyDict_SetItem(m, b, gh, nI)
	a = m.M
	gi = nJ
bY:
	gj = 0
	if gj <= gi {
		goto bZ
	}
	gk = 0
	j = gk
	k = 178
	l = u
	n = t
	o = gk
	p = b
	q = gj
	r = s
	goto b
bX:
	nK = m.G14
	nL = m.Env.PyObject_SetItem(m, b, gh, nK)
	a = m.M
	gi = nL
	goto bY
bZ:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G9
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[70])))
	gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[71])))
	if nM != nN {
		goto b0
	}
	nO = m.Env.PyDict_SetItem(m, b, gn, gm)
	a = m.M
	gp = nO
b1:
	gq = 0
	if gq <= gp {
		goto b2
	}
	gr = 0
	j = gr
	k = 179
	l = u
	n = t
	o = gr
	p = b
	q = gq
	r = s
	goto b
b0:
	nP = m.Env.PyObject_SetItem(m, b, gn, gm)
	a = m.M
	gp = nP
	goto b1
b2:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nR = m.G9
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[72])))
	gu = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[73])))
	if nQ != nR {
		goto b3
	}
	nS = m.Env.PyDict_SetItem(m, b, gu, gt)
	a = m.M
	gv = nS
b4:
	gw = 0
	if gw <= gv {
		goto b5
	}
	gx = 0
	j = gx
	k = 180
	l = u
	n = t
	o = gx
	p = b
	q = gw
	r = s
	goto b
b3:
	nT = m.Env.PyObject_SetItem(m, b, gu, gt)
	a = m.M
	gv = nT
	goto b4
b5:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nV = m.G9
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[22])))
	gA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[74])))
	if nU != nV {
		goto b6
	}
	nW = m.Env.PyDict_SetItem(m, b, gA, gz)
	a = m.M
	gB = nW
b7:
	gC = 0
	if gC <= gB {
		goto b8
	}
	gD = 0
	j = gD
	k = 181
	l = u
	n = t
	o = gD
	p = b
	q = gC
	r = s
	goto b
b6:
	nX = m.Env.PyObject_SetItem(m, b, gA, gz)
	a = m.M
	gB = nX
	goto b7
b8:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nZ = m.G9
	n0 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[75])))
	if nY != nZ {
		goto b9
	}
	n1 = m.G14
	n2 = m.Env.PyDict_SetItem(m, b, gE, n1)
	a = m.M
	gF = n2
ca:
	gG = 0
	if gG <= gF {
		goto cb
	}
	gH = 0
	j = gH
	k = 182
	l = u
	n = t
	o = gH
	p = b
	q = gG
	r = s
	goto b
b9:
	n3 = m.G14
	n4 = m.Env.PyObject_SetItem(m, b, gE, n3)
	a = m.M
	gF = n4
	goto ca
cb:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n6 = m.G9
	n7 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[76])))
	if n5 != n6 {
		goto cc
	}
	n8 = m.G5
	n9 = m.Env.PyDict_SetItem(m, b, gI, n8)
	a = m.M
	gJ = n9
cd:
	gK = 0
	if gK <= gJ {
		goto ce
	}
	gL = 0
	j = gL
	k = 183
	l = u
	n = t
	o = gL
	p = b
	q = gK
	r = s
	goto b
cc:
	oa = m.G5
	ob = m.Env.PyObject_SetItem(m, b, gI, oa)
	a = m.M
	gJ = ob
	goto cd
ce:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	od = m.G9
	oe = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[77])))
	if oc != od {
		goto cf
	}
	of = m.G26
	og = m.Env.PyDict_SetItem(m, b, gM, of)
	a = m.M
	gN = og
cg:
	dj = 0
	if dj <= gN {
		goto ch
	}
	gO = 0
	j = gO
	k = 184
	l = u
	n = t
	o = gO
	p = b
	q = dj
	r = s
	goto b
cf:
	oh = m.G26
	oi = m.Env.PyObject_SetItem(m, b, gM, oh)
	a = m.M
	gN = oi
	goto cg
ch:
	gP = 186
	bm = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[78])))
	ok = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[44])))
	ol = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[14])))
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[79])))
	U = Fn1327(m, bm+722096, oj, ok, ol, om)
	a = m.M
	if U == 0 {
		a5 = gP
		a6 = dj
		goto k
	}
	on = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	op = m.G9
	oq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[80])))
	if oo != op {
		goto ci
	}
	or = m.Env.PyDict_SetItem(m, b, gQ, U)
	a = m.M
	gR = or
cj:
	gS = 0
	if gS <= gR {
		goto ck
	}
	j = gS
	k = gP
	l = u
	n = t
	o = 0
	p = b
	q = U
	r = s
	goto b
ci:
	os = m.Env.PyObject_SetItem(m, b, gQ, U)
	a = m.M
	gR = os
	goto cj
ck:
	gT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gT {
		goto aj
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gU
	if gU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	gV = 205
	bn = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[81])))
	ou = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[44])))
	ov = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[14])))
	ow = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[82])))
	V = Fn1327(m, bn+722112, ot, ou, ov, ow)
	a = m.M
	if V == 0 {
		aC = gV
		goto i
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oz = m.G9
	oA = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[83])))
	if oy != oz {
		goto cl
	}
	oB = m.Env.PyDict_SetItem(m, b, gW, V)
	a = m.M
	gX = oB
cm:
	gY = 0
	if gX < gY {
		J = gY
		K = gV
		L = V
		goto f
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gZ {
		goto ak
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g0
	if g0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	g1 = 218
	bo = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[84])))
	oE = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[44])))
	oF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[14])))
	oG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[85])))
	W = Fn1327(m, bo+722128, oD, oE, oF, oG)
	a = m.M
	if W == 0 {
		aC = g1
		goto i
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oJ = m.G9
	oK = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[86])))
	if oI != oJ {
		goto cn
	}
	oL = m.Env.PyDict_SetItem(m, b, g2, W)
	a = m.M
	g3 = oL
co:
	g4 = 0
	if g3 < g4 {
		J = g4
		K = g1
		L = W
		goto f
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g5 {
		goto al
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g6
	if g6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	bp = 237
	cc = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[28])))
	X = Fn1325(m, oO)
	a = m.M
	if X == cc {
		a5 = bp
		a6 = cc
		goto k
	}
	oP = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[87])))
	oQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if g8 == 0 {
		goto cp
	}
	oR = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, X, g7)
	a = m.M
	ar = oR
cq:
	if ar == 0 {
		bI = bp
		bJ = X
		bK = cc
		goto m
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g9 {
		goto am
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ha
	if ha != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	bq = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[88])))
	oU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[44])))
	oV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[14])))
	oW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[89])))
	aW = Fn1327(m, bq+722144, oT, oU, oV, oW)
	a = m.M
	if aW == 0 {
		dq = bp
		dr = ar
		ds = cc
		goto w
	}
	oX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aW
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hb
	as = Fn1326(m, ar, c+52, -2147483647, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hc {
		goto an
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hd
	if hd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
an:
	he = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < he {
		goto ao
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hf
	if hf != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	if as == 0 {
		aC = bp
		goto i
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oZ = m.G9
	o0 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[90])))
	if oY != oZ {
		goto cr
	}
	o1 = m.Env.PyDict_SetItem(m, b, hg, as)
	a = m.M
	hh = o1
cs:
	hi = 0
	if hh < hi {
		J = hi
		K = bp
		L = as
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hj {
		goto ap
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hk
	if hk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ap:
	br = 247
	cd = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[28])))
	Y = Fn1325(m, o4)
	a = m.M
	if Y == cd {
		a5 = br
		a6 = cd
		goto k
	}
	o5 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[87])))
	o6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if hm == 0 {
		goto ct
	}
	o7 = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, Y, hl)
	a = m.M
	at = o7
cu:
	if at == 0 {
		bI = br
		bJ = Y
		bK = cd
		goto m
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hn {
		goto aq
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ho
	if ho != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	bs = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[91])))
	pa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[44])))
	pb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[14])))
	pc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[92])))
	aX = Fn1327(m, bs+722160, o9, pa, pb, pc)
	a = m.M
	if aX == 0 {
		J = at
		K = br
		L = cd
		goto f
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hp
	au = Fn1326(m, at, c+52, -2147483647, hp)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hq {
		goto ar
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hr
	if hr != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ar:
	hs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hs {
		goto as
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ht
	if ht != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
as:
	if au == 0 {
		aC = br
		goto i
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pf = m.G9
	pg = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[93])))
	if pe != pf {
		goto cv
	}
	ph = m.Env.PyDict_SetItem(m, b, hu, au)
	a = m.M
	hv = ph
cw:
	hw = 0
	if hv < hw {
		J = hw
		K = br
		L = au
		goto f
	}
	hx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hx {
		goto at
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hy
	if hy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	bt = 254
	ce = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[28])))
	Z = Fn1325(m, pk)
	a = m.M
	if Z == ce {
		a5 = bt
		a6 = ce
		goto k
	}
	pl = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[87])))
	pm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if hA == 0 {
		goto cx
	}
	pn = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, Z, hz)
	a = m.M
	av = pn
cy:
	if av == 0 {
		bI = bt
		bJ = Z
		bK = ce
		goto m
	}
	hB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hB {
		goto au
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hC
	if hC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	bu = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[94])))
	pq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[44])))
	pr = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[14])))
	ps = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[95])))
	aY = Fn1327(m, bu+722176, pp, pq, pr, ps)
	a = m.M
	if aY == 0 {
		dq = bt
		dr = av
		ds = ce
		goto w
	}
	pt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aY
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hD
	aw = Fn1326(m, av, c+52, -2147483647, hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hE {
		goto av
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hF
	if hF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
av:
	hG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hG {
		goto aw
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hH
	if hH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aw:
	if aw == 0 {
		aC = bt
		goto i
	}
	pu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pv = m.G9
	pw = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[96])))
	if pu != pv {
		goto cz
	}
	px = m.Env.PyDict_SetItem(m, b, hI, aw)
	a = m.M
	hJ = px
cA:
	hK = 0
	if hJ < hK {
		J = hK
		K = bt
		L = aw
		goto f
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hL {
		goto ax
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hM
	if hM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	bv = 265
	cf = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[28])))
	aa = Fn1325(m, pA)
	a = m.M
	if aa == cf {
		a5 = bv
		a6 = cf
		goto k
	}
	pB = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[87])))
	pC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if hO == 0 {
		goto cB
	}
	pD = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, aa, hN)
	a = m.M
	ax = pD
cC:
	if ax == 0 {
		bI = bv
		bJ = aa
		bK = cf
		goto m
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hP {
		goto ay
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hQ
	if hQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	bw = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[97])))
	pG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[44])))
	pH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[14])))
	pI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[98])))
	aZ = Fn1327(m, bw+722192, pF, pG, pH, pI)
	a = m.M
	if aZ == 0 {
		J = ax
		K = bv
		L = cf
		goto f
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hR
	ay = Fn1326(m, ax, c+52, -2147483647, hR)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hS {
		goto az
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hT
	if hT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
az:
	hU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hU {
		goto aA
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hV
	if hV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	if ay == 0 {
		aC = bv
		goto i
	}
	pK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pL = m.G9
	pM = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[99])))
	if pK != pL {
		goto cD
	}
	pN = m.Env.PyDict_SetItem(m, b, hW, ay)
	a = m.M
	hX = pN
cE:
	hY = 0
	if hX < hY {
		J = hY
		K = bv
		L = ay
		goto f
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hZ {
		goto aB
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h0
	if h0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	bx = 277
	cg = 0
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[28])))
	ab = Fn1325(m, pQ)
	a = m.M
	if ab == cg {
		a5 = bx
		a6 = cg
		goto k
	}
	pR = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[87])))
	pS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if h2 == 0 {
		goto cF
	}
	pT = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, ab, h1)
	a = m.M
	az = pT
cG:
	if az == 0 {
		bI = bx
		bJ = ab
		bK = cg
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h3 {
		goto aC
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h4
	if h4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aC:
	by = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[100])))
	pW = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
	pX = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[14])))
	pY = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[101])))
	a0 = Fn1327(m, by+722208, pV, pW, pX, pY)
	a = m.M
	if a0 == 0 {
		dq = bx
		dr = az
		ds = cg
		goto w
	}
	pZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h5
	aA = Fn1326(m, az, c+52, -2147483647, h5)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h6 {
		goto aD
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h7
	if h7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aD:
	h8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h8 {
		goto aE
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h9
	if h9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	if aA == 0 {
		aC = bx
		goto i
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p1 = m.G9
	p2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[102])))
	if p0 != p1 {
		goto cH
	}
	p3 = m.Env.PyDict_SetItem(m, b, ia, aA)
	a = m.M
	ib = p3
cI:
	ic = 0
	if ib < ic {
		J = ic
		K = bx
		L = aA
		goto f
	}
	id = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < id {
		goto aF
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ie
	if ie != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[36])))
	aB = Fn1329(m, s, p6, t, b, u, 1)
	a = m.M
	if aB != 0 {
		goto cJ
	}
	ig = 0
	ci = ig
	cj = b
	ck = ig
	cl = s
	goto r
cl:
	oC = m.Env.PyObject_SetItem(m, b, gW, V)
	a = m.M
	gX = oC
	goto cm
cn:
	oM = m.Env.PyObject_SetItem(m, b, g2, W)
	a = m.M
	g3 = oM
	goto co
cp:
	oS = m.Env.PyObject_GetAttr(m, X, g7)
	a = m.M
	ar = oS
	goto cq
cr:
	o2 = m.Env.PyObject_SetItem(m, b, hg, as)
	a = m.M
	hh = o2
	goto cs
ct:
	o8 = m.Env.PyObject_GetAttr(m, Y, hl)
	a = m.M
	at = o8
	goto cu
cv:
	pi = m.Env.PyObject_SetItem(m, b, hu, au)
	a = m.M
	hv = pi
	goto cw
cx:
	po = m.Env.PyObject_GetAttr(m, Z, hz)
	a = m.M
	av = po
	goto cy
cz:
	py = m.Env.PyObject_SetItem(m, b, hI, aw)
	a = m.M
	hJ = py
	goto cA
cB:
	pE = m.Env.PyObject_GetAttr(m, aa, hN)
	a = m.M
	ax = pE
	goto cC
cD:
	pO = m.Env.PyObject_SetItem(m, b, hW, ay)
	a = m.M
	hX = pO
	goto cE
cF:
	pU = m.Env.PyObject_GetAttr(m, ab, h1)
	a = m.M
	az = pU
	goto cG
cH:
	p4 = m.Env.PyObject_SetItem(m, b, ia, aA)
	a = m.M
	ib = p4
	goto cI
cJ:
	p7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	ih = 0
	ii = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[14])))
	p9 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[36])))
	qa = m.Env.PyDict_SetItem(m, p8, p9, aB)
	a = m.M
	if qa < ih {
		j0 = ih
		j1 = aB
		goto H
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ij {
		goto aG
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ik
	if ik != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	il = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < il {
		goto aH
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = im
	if im != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aH:
	in = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < in {
		goto aI
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = io
	if io != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	ip = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ip {
		goto aJ
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iq
	if iq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	ir = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ir {
		goto aK
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = is
	if is != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[36])))
	a1 = Fn1325(m, qc)
	a = m.M
	if a1 == 0 {
		e = 1
		f = 289
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	w = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if w == 0 {
		it = 0
		j3 = 289
		j4 = a1
		j5 = it
		j6 = it
		goto G
	}
	iu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iu {
		goto aL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iv
	if iv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	iw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iw {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = iw + 1
cK:
	ch = 289
	h = Fn1330(m, w)
	a = m.M
	if h == 0 {
		y = ch
		z = w
		A = w
		B = 0
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ix {
		goto aM
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iy
	if iy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	iz = 0
	i = Fn1331(m, iz, h)
	a = m.M
	if i != 0 {
		goto cL
	}
	jp = ch
	jq = w
	jr = 0
	js = iz
cM:
	do = 0
	j = do
	k = jp
	l = jq
	n = jr
	o = do
	p = js
	q = do
	r = h
	goto b
cN:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dp
	a2 = Fn1326(m, bG, c+52, -2147483647, dp)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jt {
		goto aN
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ju
	if ju != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aN:
	if a2 != 0 {
		goto cO
	}
	jv = 0
	j = dp
	k = jo
	l = I
	n = i
	o = jv
	p = d
	q = jv
	r = h
	goto b
cL:
	iA = 0
	dk = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[37])))
	qd = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[44])))
	qe = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[103])))
	d = Fn1328(m, i, h, iB, iB, iA, qd, qe)
	a = m.M
	if d == 0 {
		dl = 0
		j = dl
		k = ch
		l = w
		n = i
		o = dl
		p = dl
		q = iA
		r = h
		goto b
	}
	if h == w {
		goto cP
	}
	iC = 0
	qf = m.G1
	qg = m.Env.PyDict_SetItemString(m, d, qf+88616, w)
	a = m.M
	if !(iC <= qg) {
		iD = 0
		j = iD
		k = ch
		l = w
		n = i
		o = iD
		p = d
		q = iC
		r = h
		goto b
	}
cP:
	iE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iE {
		goto aO
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iF
	if iF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	qh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qi = m.G9
	qj = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[75])))
	if qh != qi {
		goto cQ
	}
	qk = m.G26
	ql = m.Env.PyDict_SetItem(m, d, iG, qk)
	a = m.M
	iH = ql
cR:
	dm = 0
	if dm <= iH {
		goto cS
	}
	D = 296
	E = i
	F = d
	G = dm
	H = h
	goto e
cQ:
	qm = m.G26
	qn = m.Env.PyObject_SetItem(m, d, iG, qm)
	a = m.M
	iH = qn
	goto cR
cS:
	bz = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[104])))
	qp = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[44])))
	qq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[14])))
	qr = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[105])))
	ac = Fn1327(m, bz+722224, qo, qp, qq, qr)
	a = m.M
	if ac == 0 {
		D = 298
		E = i
		F = d
		G = dm
		H = h
		goto e
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qu = m.G9
	qv = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[106])))
	if qt != qu {
		goto cT
	}
	qw = m.Env.PyDict_SetItem(m, d, iI, ac)
	a = m.M
	iJ = qw
cU:
	iK = 0
	if iK <= iJ {
		goto cV
	}
	iL = 0
	j = iL
	k = 298
	l = ac
	n = i
	o = iL
	p = d
	q = iK
	r = h
	goto b
cT:
	qx = m.Env.PyObject_SetItem(m, d, iI, ac)
	a = m.M
	iJ = qx
	goto cU
cV:
	iM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iM {
		goto aP
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iN
	if iN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	bA = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[107])))
	qz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[44])))
	qA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[14])))
	qB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[108])))
	ad = Fn1327(m, bA+722240, qy, qz, qA, qB)
	a = m.M
	if ad == 0 {
		D = 310
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qE = m.G9
	qF = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[90])))
	if qD != qE {
		goto cW
	}
	qG = m.Env.PyDict_SetItem(m, d, iO, ad)
	a = m.M
	iP = qG
cX:
	iQ = 0
	if iQ <= iP {
		goto cY
	}
	iR = 0
	j = iR
	k = 310
	l = ad
	n = i
	o = iR
	p = d
	q = iQ
	r = h
	goto b
cW:
	qH = m.Env.PyObject_SetItem(m, d, iO, ad)
	a = m.M
	iP = qH
	goto cX
cY:
	iS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iS {
		goto aQ
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iT
	if iT != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	bB = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[109])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[44])))
	qK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[14])))
	qL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[110])))
	ae = Fn1327(m, bB+722256, qI, qJ, qK, qL)
	a = m.M
	if ae == 0 {
		D = 322
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qO = m.G9
	qP = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[93])))
	if qN != qO {
		goto cZ
	}
	qQ = m.Env.PyDict_SetItem(m, d, iU, ae)
	a = m.M
	iV = qQ
c0:
	iW = 0
	if iW <= iV {
		goto c1
	}
	iX = 0
	j = iX
	k = 322
	l = ae
	n = i
	o = iX
	p = d
	q = iW
	r = h
	goto b
cZ:
	qR = m.Env.PyObject_SetItem(m, d, iU, ae)
	a = m.M
	iV = qR
	goto c0
c1:
	iY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iY {
		goto aR
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iZ
	if iZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	bC = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[111])))
	qT = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[44])))
	qU = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[14])))
	qV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[112])))
	af = Fn1327(m, bC+722272, qS, qT, qU, qV)
	a = m.M
	if af == 0 {
		D = 329
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qY = m.G9
	qZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[96])))
	if qX != qY {
		goto c2
	}
	q0 = m.Env.PyDict_SetItem(m, d, i0, af)
	a = m.M
	i1 = q0
c3:
	i2 = 0
	if i2 <= i1 {
		goto c4
	}
	i3 = 0
	j = i3
	k = 329
	l = af
	n = i
	o = i3
	p = d
	q = i2
	r = h
	goto b
c2:
	q1 = m.Env.PyObject_SetItem(m, d, i0, af)
	a = m.M
	i1 = q1
	goto c3
c4:
	i4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i4 {
		goto aS
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i5
	if i5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	bD = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[113])))
	q3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[44])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[14])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[114])))
	ag = Fn1327(m, bD+722288, q2, q3, q4, q5)
	a = m.M
	if ag == 0 {
		D = 336
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	q6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q8 = m.G9
	q9 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[99])))
	if q7 != q8 {
		goto c5
	}
	ra = m.Env.PyDict_SetItem(m, d, i6, ag)
	a = m.M
	i7 = ra
c6:
	i8 = 0
	if i8 <= i7 {
		goto c7
	}
	i9 = 0
	j = i9
	k = 336
	l = ag
	n = i
	o = i9
	p = d
	q = i8
	r = h
	goto b
c5:
	rb = m.Env.PyObject_SetItem(m, d, i6, ag)
	a = m.M
	i7 = rb
	goto c6
c7:
	ja = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ja {
		goto aT
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jb
	if jb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	bE = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[115])))
	rd = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[44])))
	re = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[14])))
	rf = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[116])))
	ah = Fn1327(m, bE+722304, rc, rd, re, rf)
	a = m.M
	if ah == 0 {
		D = 346
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ri = m.G9
	rj = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[102])))
	if rh != ri {
		goto c8
	}
	rk = m.Env.PyDict_SetItem(m, d, jc, ah)
	a = m.M
	jd = rk
c9:
	je = 0
	if je <= jd {
		goto da
	}
	jf = 0
	j = jf
	k = 346
	l = ah
	n = i
	o = jf
	p = d
	q = je
	r = h
	goto b
c8:
	rl = m.Env.PyObject_SetItem(m, d, jc, ah)
	a = m.M
	jd = rl
	goto c9
da:
	jg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jg {
		goto aU
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jh
	if jh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	bF = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[117])))
	rn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[44])))
	ro = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[14])))
	rp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[118])))
	ai = Fn1327(m, bF+722320, rm, rn, ro, rp)
	a = m.M
	if ai == 0 {
		D = 358
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rs = m.G9
	rt = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[119])))
	if rr != rs {
		goto db
	}
	ru = m.Env.PyDict_SetItem(m, d, ji, ai)
	a = m.M
	jj = ru
dc:
	jk = 0
	if jk <= jj {
		goto dd
	}
	jl = 0
	j = jl
	k = 358
	l = ai
	n = i
	o = jl
	p = d
	q = jk
	r = h
	goto b
db:
	rv = m.Env.PyObject_SetItem(m, d, ji, ai)
	a = m.M
	jj = rv
	goto dc
dd:
	jm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jm {
		goto aV
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jn
	if jn != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	dn = 0
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[37])))
	I = Fn1329(m, i, rx, h, d, dn, dn)
	a = m.M
	if I == 0 {
		D = 289
		E = i
		F = d
		G = dn
		H = h
		goto e
	}
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	jo = 288
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[65])))
	bG = Fn1325(m, rA)
	a = m.M
	if bG != 0 {
		goto cN
	}
	jp = jo
	jq = I
	jr = i
	js = d
	goto cM
cO:
	jw = 0
	jx = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[14])))
	rC = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[37])))
	rD = m.Env.PyDict_SetItem(m, rB, rC, a2)
	a = m.M
	if !(jw <= rD) {
		j = jw
		k = 289
		l = I
		n = i
		o = 0
		p = d
		q = a2
		r = h
		goto b
	}
	jy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jy {
		goto aW
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jz
	if jz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aW:
	jA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jA {
		goto aX
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jB
	if jB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	jC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jC {
		goto aY
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jD
	if jD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	jE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jE {
		goto aZ
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jF
	if jF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aZ:
	jG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jG {
		goto a0
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jH
	if jH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a0:
	jI = 1
	jJ = 392
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[37])))
	bH = Fn1325(m, rF)
	a = m.M
	if bH == 0 {
		e = jI
		f = jJ
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	a3 = Fn1326(m, bH, c+52, -2147483648, 0)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jK {
		goto a1
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jL
	if jL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a1:
	if a3 == 0 {
		e = jI
		f = jJ
		goto a
	}
	jM = 0
	jN = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[14])))
	rH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[38])))
	rI = m.Env.PyDict_SetItem(m, rG, rH, a3)
	a = m.M
	if !(jM <= rI) {
		jU = 392
		jV = jM
		jW = a3
		goto I
	}
	jO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jO {
		goto a2
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jP
	if jP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a2:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		goto d
	}
	jQ = 0
	jR = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[14])))
	rK = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[120])))
	rL = m.Env.PyDict_SetItem(m, rJ, rK, a4)
	a = m.M
	if !(jQ <= rL) {
		jU = 1
		jV = jQ
		jW = a4
		goto I
	}
	jS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jS {
		goto g
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jT
	if jT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto g
a7:
	rT = m.Env.PyErr_Occurred(m)
	a = m.M
	if rT != 0 {
		goto g
	}
	rU = m.G1
	rV = m.G3
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	m.Env.PyErr_SetString(m, rW, rU+65818)
	a = m.M
	goto g
a9:
	kv = 0
	goto ba
}
func Fn6776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, mS, c, b, fo, mT, mU, fp, mV, mW, mX, mY, dZ, fq, mZ, m0 int32
	var m1, m2, fr, fs, bt, m3, ft, fu, fv, aT, fw, m4, m5, fx, fy, fz int32
	var bu, d0, fA, fB, d1, m6, aU, d2, m7, cP, d3, fC, fD, fE, fF, cu int32
	var fG, fH, fI, d4, m8, cQ, fJ, fK, fL, fM, cv, fN, fO, fP, fQ, m9 int32
	var cR, fR, fS, d5, fT, fU, fV, d6, d7, cS, fW, ab, na, d8, bv, nb int32
	var fX, d9, fY, ea, fZ, nc, am, an, ao, nd, eb, f0, ne, nf, ng, nh int32
	var f1, f2, bw, ni, f3, f4, f5, aV, nj, nk, f6, f7, f8, bx, f9, ga int32
	var gb, cT, nl, by, gc, nm, cU, ec, gd, ge, gf, gg, cw, bV, gh, gi int32
	var ed, bW, gj, gk, gl, gm, gn, gp, gq, gr, gs, nn, cV, gt, gu, ee int32
	var ef, eg, gv, eh, ei, gw, gx, bX, ej, cW, cX, cY, cZ, c0, gy, c1 int32
	var c2, c3, c4, c5, c6, gz, ek, bz, no, gA, el, gB, em, gC, np, nq int32
	var gD, gE, gF, gG, en, bA, nr, gH, eo, gI, ep, gJ, ns, gK, gL, gM int32
	var gN, gO, gP, ag, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, aW, g9, ha, hb, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ap, ht, hu, hv int32
	var hw, hx, hy, hz, hA, eq, nt, er, nu, es, et, eu, hB, ev, ew, ex int32
	var nv, hC, ey, ez, eA, eB, hD, hE, nw, nx, bB, bC, bD, bE, bF, hF int32
	var hG, ny, nz, hH, nA, eC, nB, eD, eE, nC, hI, hJ, hK, nD, nE, bG int32
	var eF, hL, hM, nF, nG, bY, bZ, b0, A, B, C, D, E, F, G, H int32
	var I, J, K, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, hN, bH int32
	var h, i, j, g, ah, cx, f, aX, aq, hO, hP, hQ, nH, eG, bI, nI int32
	var hR, eH, hS, eI, hT, nJ, N, O, P, hU, hV, nK, eJ, nL, cy, hW int32
	var hX, nM, nN, nO, hY, ay, nP, hZ, nQ, h0, nR, nS, ar, ai, h1, h2 int32
	var h3, nT, eK, nU, cz, h4, h5, nV, nW, nX, h6, cc, nY, nZ, cd, ce int32
	var h7, h8, eL, eM, h9, ia, aY, bJ, c7, c8, ib, az, ic, id, ie, ig int32
	var ih, ii, as, n0, ij, ik, aZ, n1, il, im, eN, aj, n2, in, io, bK int32
	var ip, iq, ir, c9, n3, bL, is, n4, cf, cA, it, iu, eO, eP, iv, iw int32
	var bM, a0, da, db, eQ, cB, ix, iy, iz, iA, iB, iC, iD, iE, iF, n5 int32
	var eR, bN, n6, iG, eS, iH, eT, iI, n7, dc, dd, de, n8, a1, iJ, n9 int32
	var oa, ob, iK, oc, od, oe, cg, iL, iM, of, og, ch, iN, iO, iP, iQ int32
	var iR, iS, oh, df, iT, iU, oi, iV, oj, iW, ok, iX, ol, om, iY, on int32
	var oo, op, iZ, oq, or, os, ot, ac, i0, i1, i2, i3, ou, ov, ow, ox int32
	var oy, eU, i4, i5, oz, oA, oB, oC, eV, i6, dg, i7, i8, i9, ja, cC int32
	var dh, jb, jc, di, jd, je, jf, dj, jg, jh, ji, dk, jj, jk, jl, dl int32
	var jm, jn, jo, jp, jq, jr, js, oD, oE, jt, oF, oG, oH, oI, at, ju int32
	var jv, eW, eX, eY, eZ, jw, jx, e0, au, oJ, a2, jy, oK, oL, oM, oN int32
	var oO, jz, jA, jB, jC, jD, oP, oQ, oR, oS, oT, jE, ci, jF, jG, jH int32
	var e1, jI, jJ, jK, e2, e3, jL, jM, dm, jN, jO, oU, oV, p, q, r int32
	var s, t, u, v, dn, jP, jQ, jR, do, jS, jT, jU, dp, jV, jW, bO int32
	var jX, jY, jZ, oW, bP, a3, oX, j0, oY, oZ, o0, o1, o2, e4, j1, e5 int32
	var j2, o3, j3, e6, j4, o4, o5, e7, j5, o6, a4, j6, o7, o8, o9, j7 int32
	var j8, pa, e8, pb, cD, j9, ka, pc, pd, pe, kb, cj, pf, pg, cE, kc int32
	var kd, ke, kf, e9, fa, kg, kh, ki, fb, kj, kk, ph, pi, pj, fc, pk int32
	var pl, pm, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky int32
	var kz, a5, S, T, U, aA, V, W, ad, X, Y, aB, aC, a6, a7, a8 int32
	var a9, pn, po, pp, aD, cF, ck, kA, cl, kB, cG, dq, pq, pr, ba, ps int32
	var kC, pt, kD, pu, pv, cm, kE, kF, pw, kG, kH, cH, dr, kI, kJ, kK int32
	var fd, fe, px, py, pz, kL, kM, pA, pB, pC, cI, cJ, kN, kO, kP, kQ int32
	var kR, kS, kT, pD, kU, pE, kV, pF, pG, av, bb, bc, cK, bd, be, cn int32
	var bf, bg, pH, pI, pJ, pK, pL, ff, kW, kX, pM, pN, pO, pP, fg, aE int32
	var aF, co, aG, aH, aI, aJ, kY, ds, kZ, k0, k1, k2, k3, k4, dt, k5 int32
	var k6, k7, du, k8, k9, la, dv, lb, lc, ld, dw, le, lf, lg, lh, li int32
	var lj, lk, aK, aL, aM, aN, ak, pQ, ll, pR, lm, pS, pT, pU, ln, pV int32
	var pW, pX, pY, bQ, lo, lp, lq, lr, ls, lt, pZ, dx, lu, lv, dy, dz int32
	var fh, cL, dA, fi, dB, dC, dD, dE, lw, n, w, e, k, o, x, y int32
	var z, dF, lx, ly, dG, lz, lA, dH, lB, lC, lD, p0, p1, p2, cp, p3 int32
	var lE, p4, p5, p6, lF, p7, p8, p9, qa, bR, lG, lH, lI, lJ, lK, lL int32
	var lM, qb, lN, lO, qc, qd, qe, bh, aO, aw, l, cq, cr, cM, bi, bj int32
	var qf, qg, qh, qi, qj, fj, lP, lQ, qk, ql, qm, qn, fk, aP, ax, aQ int32
	var cs, aR, aS, lR, dI, lS, lT, lU, lV, dJ, lW, lX, dK, lY, lZ, l3 int32
	var dL, l4, l5, l6, dM, l7, l8, l9, dN, ma, mb, mc, md, me, mf, mg int32
	var bk, bl, bm, bn, bo, bp, bq, br, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, mq, mr, ms, Q, bs, R, bS, Z, qo, mt, qp, mu, qq, qr, qs int32
	var mv, qt, qu, qv, qw, bT, mw, mx, my, mz, mA, mB, mC, qx, dO, mD int32
	var mE, dP, fl, dQ, fm, mF, ct, bU, mG, mH, qy, aa, ae, L, af, dR int32
	var mI, mJ, dS, mK, mL, dT, mM, mN, qz, mO, cN, dU, al, qA, mP, mQ int32
	var mR, dV, dW, dX, cO, fn, dY int64
	_, _, _, _, _, _ = m1, ng, ob, oM, oR, o9
	d = 0
	mS = m.G0
	c = mS - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = d
	fo = c + 88
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch mT {
	case 0:
		goto bE
	case 1:
		goto bF
	case 2:
		goto bG
	case 3:
		goto bH
	case 4:
		goto bI
	case 5:
		goto bJ
	case 6:
		goto bK
	case 7:
		goto bL
	case 8:
		goto bM
	case 9:
		goto bN
	default:
		mP = c
		mQ = d
	}
bO:
	m.G0 = mP + 112
	return mQ
d:
	qA = *(*int32)(unsafe.Add(a, uint32(al)+108))
	mP = al
	mQ = qA
	goto bO
q:
	*(*int32)(unsafe.Add(a, uint32(cN)+56)) = -1
	Fn6268(m, cN)
	a = m.M
	al = dU
	goto d
c:
	dR = *(*int32)(unsafe.Add(a, uint32(L)+104))
	if dR == 0 {
		goto x
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mI {
		goto x
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = mJ
	if mJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
x:
	dS = *(*int32)(unsafe.Add(a, uint32(L)+100))
	if dS == 0 {
		goto y
	}
	mK = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mK {
		goto y
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mL
	if mL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
y:
	dT = *(*int32)(unsafe.Add(a, uint32(L)+96))
	if dT == 0 {
		goto z
	}
	mM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mM {
		goto z
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mN
	if mN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
z:
	qz = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if qz == 0 {
		cN = aa
		dU = L
		goto q
	}
	Fn6696(m, 0)
	a = m.M
	mO = m.G1
	Fn6255(m, mO+40906, af, mO+2714)
	a = m.M
	cN = aa
	dU = L
	goto q
l:
	mG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU)+108)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < mH {
		cN = ct
		dU = bU
		goto q
	}
	qy = m.G5
	*(*int32)(unsafe.Add(a, uint32(qy))) = mH + 1
	cN = ct
	dU = bU
	goto q
az:
	if 1073741823 < fm {
		ct = dP
		bU = dQ
		goto l
	}
	mF = fm + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mF
	if mF != 0 {
		ct = dP
		bU = dQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	ct = dP
	bU = dQ
	goto l
f:
	if Z == 0 {
		ct = Q
		bU = R
		goto l
	}
	qo = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[121])))
	qp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mu = *(*int32)(unsafe.Add(a, uint32(qp)+64))
	if mu != 0 {
		goto bP
	}
	qq = m.Env.PyObject_Call(m, Z, mt, int32(0))
	a = m.M
	bT = qq
aA:
	mw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mw {
		goto aB
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mx
	if mx != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	my = 677
	if bT == 0 {
		aa = Q
		ae = bs
		L = R
		af = my
		goto c
	}
	mz = Fn6701(m, Q, bT, R+108)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < mA {
		goto aC
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = mB
	if mB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aC:
	if mz == 1 {
		goto bQ
	}
	if mz != 0 {
		aa = Q
		ae = bs
		L = R
		af = my
		goto c
	}
	mC = *(*int32)(unsafe.Add(a, uint32(R)+108))
	*(*int32)(unsafe.Add(a, uint32(R)+108)) = 0
	qx = *(*int32)(unsafe.Add(a, uint32(mC)))
	dP = Q
	fl = mC
	dQ = R
	fm = qx
	goto az
aD:
	m.Env.X_Py_Dealloc(m, ms)
	a = m.M
	Q = mn
	bs = mo
	R = mp
	bS = mq
	Z = mr
	goto f
m:
	if bq == 0 {
		goto A
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mh {
		goto A
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mi
	if mi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
A:
	if bp == 0 {
		goto B
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mj {
		goto B
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mk
	if mk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
B:
	if br == 0 {
		Q = bk
		bs = bl
		R = bm
		bS = bn
		Z = bo
		goto f
	}
	ml = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ml {
		Q = bk
		bs = bl
		R = bm
		bS = bn
		Z = bo
		goto f
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mm
	if mm != 0 {
		Q = bk
		bs = bl
		R = bm
		bS = bn
		Z = bo
		goto f
	}
	mn = bk
	mo = bl
	mp = bm
	mq = bn
	mr = bo
	ms = br
	goto aD
bR:
	dK = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if dK == 0 {
		goto C
	}
	lY = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < lY {
		goto C
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = lZ
	if lZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
C:
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = l3
	dL = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if dL == l3 {
		goto D
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < l4 {
		goto D
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = l5
	if l5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
D:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = l6
	dM = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if dM == l6 {
		goto E
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < l7 {
		goto E
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = l8
	if l8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
E:
	l9 = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	dN = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = cM
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = ma
	if dN == ma {
		goto F
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < mb {
		goto F
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = mc
	if mc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
F:
	if bi == 0 {
		goto G
	}
	md = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < md {
		goto G
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = me
	if me != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
G:
	if bj == 0 {
		Q = bh
		bs = aO
		R = l
		bS = cq
		Z = cr
		goto f
	}
	mf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mf {
		Q = bh
		bs = aO
		R = l
		bS = cq
		Z = cr
		goto f
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mg
	if mg != 0 {
		Q = bh
		bs = aO
		R = l
		bS = cq
		Z = cr
		goto f
	}
	mn = bh
	mo = aO
	mp = l
	mq = cq
	mr = cr
	ms = bj
	goto aD
h:
	lR = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	dI = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = cs
	if dI == 0 {
		goto H
	}
	lS = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < lS {
		goto H
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = lT
	if lT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
H:
	if aR == 0 {
		goto I
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lU {
		goto I
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lV
	if lV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
I:
	dJ = 677
	if aS == 0 {
		aa = aP
		ae = ax
		L = aQ
		af = dJ
		goto c
	}
	lW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lW {
		aa = aP
		ae = ax
		L = aQ
		af = dJ
		goto c
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lX
	if lX != 0 {
		aa = aP
		ae = ax
		L = aQ
		af = dJ
		goto c
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aa = aP
	ae = ax
	L = aQ
	af = dJ
	goto c
J:
	qf = m.G26
	if aw == qf {
		goto aE
	}
	qg = m.G14
	if aw == qg {
		goto aE
	}
	qh = m.G5
	if aw != qh {
		goto bS
	}
aE:
	qi = m.G26
	fj = base.B2i32(aw == qi)
bT:
	lP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lP {
		goto aF
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lQ
	if lQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aF:
	if fj < 0 {
		aP = bh
		ax = aO
		aQ = l
		cs = cM
		aR = bi
		aS = bj
		goto h
	}
	if fj != 0 {
		goto bR
	}
	qk = m.Env.PyThreadState_Get(m)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, uint32(l)+104))
	qm = *(*int32)(unsafe.Add(a, uint32(l)+96))
	qn = *(*int32)(unsafe.Add(a, uint32(l)+100))
	Fn6286(m, qk, ql, qm, qn)
	a = m.M
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = fk
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = fk
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = fk
	aP = bh
	ax = aO
	aQ = l
	cs = cM
	aR = bi
	aS = bj
	goto h
b:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if dF == 0 {
		goto K
	}
	lx = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < lx {
		goto K
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = ly
	if ly != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
K:
	dG = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if dG == 0 {
		goto L
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < lz {
		goto L
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = lA
	if lA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
L:
	dH = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if dH == 0 {
		goto M
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < lB {
		goto M
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = lC
	if lC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
M:
	lD = m.G1
	Fn6255(m, lD+40849, 677, lD+2714)
	a = m.M
	Fn6697(m, w, e+104, e+96, e+100)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = p2
	cp = m.Env.PyTuple_FromArray(m, e+84, int32(3))
	a = m.M
	if cp == 0 {
		aP = n
		ax = w
		aQ = e
		cs = x
		aR = y
		aS = z
		goto h
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(p3)+64))
	if lE != 0 {
		goto bU
	}
	p4 = m.Env.PyObject_Call(m, o, cp, int32(0))
	a = m.M
	bR = p4
aG:
	lG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lG {
		goto aH
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lH
	if lH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aH:
	lI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lI {
		goto aI
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lJ
	if lJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aI:
	if bR == 0 {
		aP = n
		ax = w
		aQ = e
		cs = x
		aR = y
		aS = z
		goto h
	}
	lK = Fn6701(m, n, bR, e+108)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < lL {
		goto aJ
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = lM
	if lM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aJ:
	if lK == 1 {
		goto bV
	}
	if lK != 0 {
		aP = n
		ax = w
		aQ = e
		cs = x
		aR = y
		aS = z
		goto h
	}
	qb = *(*int32)(unsafe.Add(a, uint32(e)+108))
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = lN
	bh = n
	aO = w
	aw = qb
	l = e
	cq = k
	cr = lN
	cM = x
	bi = y
	bj = z
	goto J
aK:
	*(*int32)(unsafe.Add(a, uint32(cL)+104)) = 0
	if 1073741823 < fi {
		bk = dy
		bl = dz
		bm = cL
		bn = dA
		bo = dB
		bp = dC
		bq = dD
		br = dE
		goto m
	}
	lw = fi + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = lw
	if lw != 0 {
		bk = dy
		bl = dz
		bm = cL
		bn = dA
		bo = dB
		bp = dC
		bq = dD
		br = dE
		goto m
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	bk = dy
	bl = dz
	bm = cL
	bn = dA
	bo = dB
	bp = dC
	bq = dD
	br = dE
	goto m
n:
	if ak == 0 {
		bk = l0
		bl = l1
		bm = c
		bn = b
		bo = aK
		bp = aL
		bq = aM
		br = aN
		goto m
	}
	pQ = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[121])))
	pR = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(pR)+64))
	if lm != 0 {
		goto bW
	}
	pS = m.Env.PyObject_Call(m, ak, ll, int32(0))
	a = m.M
	bQ = pS
aL:
	lo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lo {
		goto aM
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lp
	if lp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aM:
	if bQ == 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = aK
		x = aL
		y = aM
		z = aN
		goto b
	}
	lq = Fn6701(m, l0, bQ, c+108)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lr {
		goto aN
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ls
	if ls != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aN:
	if lq == 1 {
		goto bX
	}
	if lq != 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = aK
		x = aL
		y = aM
		z = aN
		goto b
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	pZ = *(*int32)(unsafe.Add(a, uint32(lt)))
	dy = l0
	dz = l1
	fh = lt
	cL = c
	dA = b
	fi = pZ
	dB = aK
	dC = aL
	dD = aM
	dE = aN
	goto aK
bY:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if dt == 0 {
		goto N
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < k5 {
		goto N
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = k6
	if k6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
N:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = k7
	du = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if du == k7 {
		goto O
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < k8 {
		goto O
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = k9
	if k9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
O:
	la = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = la
	dv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if dv == la {
		goto P
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lb {
		goto P
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lc
	if lc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
P:
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dw = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = cK
	le = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = le
	if dw == le {
		goto Q
	}
	lf = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lf {
		goto Q
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lg
	if lg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
Q:
	if bf == 0 {
		goto R
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lh {
		goto R
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = li
	if li != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	if bg == 0 {
		aK = bb
		aL = bc
		aM = bd
		aN = be
		ak = cn
		goto n
	}
	lj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lj {
		aK = bb
		aL = bc
		aM = bd
		aN = be
		ak = cn
		goto n
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lk
	if lk != 0 {
		aK = bb
		aL = bc
		aM = bd
		aN = be
		ak = cn
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aK = bb
	aL = bc
	aM = bd
	aN = be
	ak = cn
	goto n
i:
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ds = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = co
	if ds == 0 {
		goto S
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kZ {
		goto S
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = k0
	if k0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
S:
	if aI == 0 {
		goto T
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < k1 {
		goto T
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = k2
	if k2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	if aJ == 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = aE
		x = aF
		y = aG
		z = aH
		goto b
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < k3 {
		n = l0
		w = l1
		e = c
		k = b
		o = aE
		x = aF
		y = aG
		z = aH
		goto b
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k4
	if k4 != 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = aE
		x = aF
		y = aG
		z = aH
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	n = l0
	w = l1
	e = c
	k = b
	o = aE
	x = aF
	y = aG
	z = aH
	goto b
U:
	pH = m.G26
	if av == pH {
		goto aO
	}
	pI = m.G14
	if av == pI {
		goto aO
	}
	pJ = m.G5
	if av != pJ {
		goto bZ
	}
aO:
	pK = m.G26
	ff = base.B2i32(av == pK)
b0:
	kW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kW {
		goto aP
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kX
	if kX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aP:
	if ff < 0 {
		aE = bb
		aF = bc
		co = cK
		aG = bd
		aH = be
		aI = bf
		aJ = bg
		goto i
	}
	if ff != 0 {
		goto bY
	}
	pM = m.Env.PyThreadState_Get(m)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	pO = *(*int32)(unsafe.Add(a, uint32(c)+96))
	pP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Fn6286(m, pM, pN, pO, pP)
	a = m.M
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fg
	aE = bb
	aF = bc
	co = cK
	aG = bd
	aH = be
	aI = bf
	aJ = bg
	goto i
e:
	Fn6707(m, l1, a6, a5, a7)
	a = m.M
	pn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Fn6160(m, pn)
	a = m.M
	po = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Fn6160(m, po)
	a = m.M
	Fn6160(m, a9)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Fn6160(m, pp)
	a = m.M
	aD = 0
	Fn6160(m, aD)
	a = m.M
	Fn6160(m, aD)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cF
	if cF == aD {
		cG = aD
		dq = aD
		goto V
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ck
	kA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kA {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kA + 1
b1:
	cl = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cl
	if cl != 0 {
		goto b2
	}
	cG = ck
	dq = 0
V:
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[122])))
	ba = Fn6228(m, pr)
	a = m.M
	if ba != 0 {
		goto b3
	}
	fd = aD
	fe = 686
aQ:
	Fn6707(m, l1, aB, aA, aC)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Fn6160(m, px)
	a = m.M
	py = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Fn6160(m, py)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Fn6160(m, pz)
	a = m.M
	kL = 0
	Fn6160(m, kL)
	a = m.M
	Fn6160(m, fd)
	a = m.M
	kM = m.G1
	Fn6255(m, kM+40849, fe, kM+2714)
	a = m.M
	Fn6697(m, l1, c+100, c+96, c+104)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = pC
	cI = m.Env.PyTuple_FromArray(m, c+84, int32(3))
	a = m.M
	if cI == kL {
		aE = S
		aF = T
		co = U
		aG = V
		aH = W
		aI = X
		aJ = Y
		goto i
	}
	cJ = Fn6295(m, ad, cI, 0)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kN {
		goto aR
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kO
	if kO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	kP = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kP {
		goto aS
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kQ
	if kQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aS:
	if cJ == 0 {
		aE = S
		aF = T
		co = U
		aG = V
		aH = W
		aI = X
		aJ = Y
		goto i
	}
	kR = Fn6701(m, l0, cJ, c+108)
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kS {
		goto aT
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kT
	if kT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aT:
	if kR == 1 {
		goto b4
	}
	if kR != 0 {
		aE = S
		aF = T
		co = U
		aG = V
		aH = W
		aI = X
		aJ = Y
		goto i
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)+108))
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = kU
	av = pD
	bb = S
	bc = T
	cK = U
	bd = V
	be = W
	cn = kU
	bf = X
	bg = Y
	goto U
aU:
	a5 = h
	S = A
	T = B
	U = C
	aA = D
	V = E
	W = F
	ad = G
	X = H
	Y = I
	aB = J
	aC = K
	a6 = i
	a7 = j
	a8 = 685
	a9 = a4
	goto e
aV:
	a5 = kl
	S = km
	T = kn
	U = ko
	aA = kp
	V = kq
	W = kr
	ad = ks
	X = kt
	Y = ku
	aB = kv
	aC = kw
	a6 = kx
	a7 = ky
	a8 = 685
	a9 = kz
	goto e
j:
	hN = bY
	bH = bZ
	h = b0
	i = b1
	j = b2
	g = b3
	ah = b4
	cx = b5
	f = b6
	aX = b7
	aq = b8
	hO = b9
	hP = ca
	hQ = cb
k:
	switch bH {
	case 0:
		goto b5
	case 1:
		goto b6
	case 2:
		goto b7
	case 3:
		goto b8
	case 4:
		goto b9
	default:
	}
	Fn6160(m, hP)
	a = m.M
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = fc
	Fn6160(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fc
	Fn6160(m, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fc
	Fn6707(m, l1, i, h, j)
	a = m.M
ca:
	bH = 0
	goto k
cb:
	bY = l2
	bZ = 5
	b0 = hy
	A = hk
	B = hp
	C = hs
	D = hv
	E = hm
	F = ho
	G = hr
	H = hq
	I = ht
	J = hu
	K = hw
	b1 = hx
	b2 = hz
	b3 = d
	b4 = d
	b5 = d
	b6 = d
	b7 = d
	b8 = d
	b9 = hl
	ca = hn
	cb = hA
	goto j
cc:
	bY = l2
	bZ = 4
	b0 = hi
	A = g7
	B = g8
	C = hb
	D = hf
	E = g6
	F = ha
	G = g9
	H = hc
	I = he
	J = hd
	K = hg
	b1 = hh
	b2 = hj
	b3 = d
	b4 = d
	b5 = d
	b6 = d
	b7 = aW
	b8 = 683
	b9 = d
	ca = d
	cb = d
	goto j
cd:
	bY = l2
	bZ = 3
	b0 = hi
	A = g7
	B = g8
	C = hb
	D = hf
	E = g6
	F = ha
	G = g9
	H = hc
	I = he
	J = hd
	K = hg
	b1 = hh
	b2 = hj
	b3 = d
	b4 = d
	b5 = d
	b6 = d
	b7 = aW
	b8 = d
	b9 = d
	ca = d
	cb = d
	goto j
ce:
	bY = l2
	bZ = 1
	b0 = gZ
	A = gO
	B = gP
	C = gS
	D = gW
	E = gN
	F = gR
	G = gQ
	H = gT
	I = gV
	J = gU
	K = gX
	b1 = gY
	b2 = g0
	b3 = g1
	b4 = g2
	b5 = g3
	b6 = g4
	b7 = d
	b8 = d
	b9 = d
	ca = d
	cb = d
	goto j
r:
	aa = l0
	ae = l1
	L = c
	af = 677
	goto c
cf:
	nF = m.G4
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	m.Env.PyErr_SetObject(m, nG, fs)
	a = m.M
	goto r
o:
	eF = 677
	hL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hL {
		aa = l0
		ae = l1
		L = c
		af = eF
		goto c
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hM
	if hM != 0 {
		aa = l0
		ae = l1
		L = c
		af = eF
		goto c
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	aa = l0
	ae = l1
	L = c
	af = eF
	goto c
cg:
	nD = m.G4
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	m.Env.PyErr_SetObject(m, nE, fz)
	a = m.M
	bG = aT
	goto o
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if l2 == 0 {
		goto r
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hJ {
		ct = l0
		bU = c
		goto l
	}
	hK = hJ + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hK
	dP = l0
	fl = l2
	dQ = c
	fm = hK
	goto az
bM:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dY
	eC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dY
	eD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dY
	nC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = nA
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = nB
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = nC
	if l2 == 0 {
		aP = l0
		ax = l1
		aQ = c
		cs = eE
		aR = eC
		aS = eD
		goto h
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hI {
		bh = l0
		aO = l1
		aw = l2
		l = c
		cq = b
		cr = hH
		cM = eE
		bi = eC
		bj = eD
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hI + 1
	bh = l0
	aO = l1
	aw = l2
	l = c
	cq = b
	cr = hH
	cM = eE
	bi = eC
	bj = eD
	goto J
ch:
	ny = m.G4
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	m.Env.PyErr_SetObject(m, nz, f2)
	a = m.M
	n = l0
	w = l1
	e = c
	k = b
	o = ab
	x = am
	y = an
	z = ao
	goto b
p:
	hF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hF {
		n = l0
		w = l1
		e = c
		k = b
		o = bB
		x = bC
		y = bD
		z = bE
		goto b
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hG
	if hG != 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = bB
		x = bC
		y = bD
		z = bE
		goto b
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	n = l0
	w = l1
	e = c
	k = b
	o = bB
	x = bC
	y = bD
	z = bE
	goto b
ci:
	nw = m.G4
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	m.Env.PyErr_SetObject(m, nx, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	bB = ab
	bC = am
	bD = an
	bE = ao
	bF = aV
	goto p
bL:
	fn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fn
	ey = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fn
	eA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fn
	if l2 == 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = ez
		x = eB
		y = ey
		z = eA
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hD < 1073741824 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	bk = l0
	bl = l1
	bm = c
	bn = b
	bo = ez
	bp = eB
	bq = ey
	br = eA
	goto m
bK:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cO
	er = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	es = *(*int32)(unsafe.Add(a, uint32(b)+36))
	et = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cO
	eu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = nt
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = nu
	ev = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cO
	nv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ew
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = nv
	if l2 == ew {
		aE = eq
		aF = et
		co = ev
		aG = er
		aH = es
		aI = eu
		aJ = ex
		goto i
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hC {
		av = l2
		bb = eq
		bc = et
		cK = ev
		bd = er
		be = es
		cn = hB
		bf = eu
		bg = ex
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hC + 1
	av = l2
	bb = eq
	bc = et
	cK = ev
	bd = er
	be = es
	cn = hB
	bf = eu
	bg = ex
	goto U
bJ:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dX
	hm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dX
	ho = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dX
	hq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dX
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = hl
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = hn
	hs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	ht = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	hu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	hv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	hw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	hx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	hy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	hz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	hA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hA
	if l2 != 0 {
		goto cb
	}
	kl = hy
	km = hk
	kn = hp
	ko = hs
	kp = hv
	kq = hm
	kr = ho
	ks = hr
	kt = hq
	ku = ht
	kv = hu
	kw = hw
	kx = hx
	ky = hz
	kz = ap
	goto aV
bI:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dW
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dW
	hb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dW
	hd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	he = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dW
	hf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	hg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	hh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	hi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	hj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	if l2 != 0 {
		goto cd
	}
	goto cc
bH:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dV
	gP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dV
	gS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dV
	gU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dV
	gW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	gY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	if l2 == ag {
		goto ce
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g5 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g5 + 1
ck:
	bY = l2
	bZ = 2
	b0 = gZ
	A = gO
	B = gP
	C = gS
	D = gW
	E = gN
	F = gR
	G = gQ
	H = gT
	I = gV
	J = gU
	K = gX
	b1 = gY
	b2 = g0
	b3 = g1
	b4 = g2
	b5 = g3
	b6 = g4
	b7 = d
	b8 = d
	b9 = d
	ca = d
	cb = d
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ek = gz
cl:
	bz = *(*int32)(unsafe.Add(a, uint32(ek)))
	if bz == 0 {
		goto cm
	}
	no = m.G5
	if bz != no {
		goto cn
	}
cm:
	gA = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	if gA != 0 {
		ek = gA
		goto cl
	}
	el = 0
	gD = gz
	gE = el
	gF = el
	gG = el
co:
	en = gD
cp:
	bA = *(*int32)(unsafe.Add(a, uint32(en)))
	if bA == 0 {
		goto cq
	}
	nr = m.G5
	if bA != nr {
		goto cr
	}
cq:
	gH = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if gH != 0 {
		en = gH
		goto cp
	}
	eo = 0
	gK = eo
	gL = eo
	gM = eo
cs:
	bY = c1
	bZ = 0
	b0 = d
	A = c2
	B = c3
	C = gE
	D = gK
	E = c4
	F = c5
	G = c6
	H = gF
	I = gG
	J = gL
	K = gM
	b1 = d
	b2 = d
	b3 = d
	b4 = d
	b5 = d
	b6 = d
	b7 = d
	b8 = d
	b9 = d
	ca = d
	cb = d
	goto j
aW:
	if 1073741823 < ej {
		c1 = bX
		c2 = cW
		c3 = cX
		c4 = cY
		c5 = cZ
		c6 = c0
		goto s
	}
	gy = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gy
	if gy != 0 {
		c1 = bX
		c2 = cW
		c3 = cX
		c4 = cY
		c5 = cZ
		c6 = c0
		goto s
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	c1 = bX
	c2 = cW
	c3 = cX
	c4 = cY
	c5 = cZ
	c6 = c0
	goto s
bG:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mR
	eg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gv
	eh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = mR
	if l2 == gv {
		bB = ef
		bC = eg
		bD = ee
		bE = ei
		bF = eh
		goto p
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gw {
		c1 = l2
		c2 = ef
		c3 = eg
		c4 = ee
		c5 = ei
		c6 = eh
		goto s
	}
	gx = gw + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gx
	bX = l2
	ej = gx
	cW = ef
	cX = eg
	cY = ee
	cZ = ei
	c0 = eh
	goto aW
t:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	na = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	d8 = na
ct:
	bv = *(*int32)(unsafe.Add(a, uint32(d8)))
	if bv == 0 {
		goto cu
	}
	nb = m.G5
	if bv != nb {
		goto cv
	}
cu:
	fX = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if fX != 0 {
		d8 = fX
		goto ct
	}
	d9 = 0
	am = d9
	an = d9
	ao = d9
cw:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(nd)+24))
	if eb != 0 {
		goto cx
	}
	f0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f0 + 52041
	ne = m.G17
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.Env.PyErr_Format(m, nf, f0+67619, c+16)
	a = m.M
	n = l0
	w = l1
	e = c
	k = b
	o = ab
	x = am
	y = an
	z = ao
	goto b
aX:
	if 1073741823 < d7 {
		ab = cS
		goto t
	}
	fW = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = fW
	if fW != 0 {
		ab = cS
		goto t
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	ab = cS
	goto t
bF:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fT
	if l2 == fT {
		bG = d5
		goto o
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fU {
		ab = d5
		goto t
	}
	fV = fU + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fV
	d6 = l2
	d7 = fV
	cS = d5
	goto aX
bE:
	mU = m.G5
	if l2 == mU {
		goto cy
	}
	fp = 674
	if l2 == 0 {
		aa = l0
		ae = l1
		L = c
		af = fp
		goto c
	}
	mV = m.G1
	mW = m.G16
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	m.Env.PyErr_SetString(m, mX, mV+68209)
	a = m.M
	aa = l0
	ae = l1
	L = c
	af = fp
	goto c
cy:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(mY)+28))
	if dZ == 0 {
		fq = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = fq + 60163
		mZ = m.G17
		m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
		m1 = m.Env.PyErr_Format(m, m0, fq+67619, c)
		a = m.M
		goto r
	}
	m2 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[123])))
	bt = m.Env.X_PyType_Lookup(m, fr, fs)
	a = m.M
	if bt == 0 {
		goto cf
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(m3)+136))
	if ft != 0 {
		goto cz
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fu {
		aT = bt
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fu + 1
	aT = bt
aY:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = fw
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(m5)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[124])))
	bu = m.Env.X_PyType_Lookup(m, fy, fz)
	a = m.M
	if bu == fw {
		goto cg
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(d0)+136))
	if fA != 0 {
		goto cA
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fB {
		aU = bu
		d2 = d0
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fB + 1
	aU = bu
	d2 = d0
aZ:
	m7 = m.G32
	if d2 == m7 {
		goto cB
	}
	cu = aU
	fG = 0
	fH = c + 88
	fI = -2147483648
cC:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fG
	m8 = Fn6235(m, cu, fH, fI, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = m8
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if cQ == d4 {
		goto W
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fJ {
		goto W
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fK
	if fK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fL {
		goto a0
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fM
	if fM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
a0:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cv == 0 {
		bG = aT
		goto o
	}
	fN = Fn6701(m, l0, cv, c+108)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fO {
		goto a1
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fP
	if fP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	if fN == 1 {
		goto cD
	}
	if fN != 0 {
		bG = aT
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	d6 = fQ
	d7 = m9
	cS = aT
	goto aX
cz:
	fv = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, bt, dZ, fr)
	a = m.M
	if fv == 0 {
		goto r
	}
	aT = fv
	goto aY
cA:
	d1 = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, bu, fx, fy)
	a = m.M
	if d1 == 0 {
		bG = aT
		goto o
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	aU = d1
	d2 = m6
	goto aZ
cB:
	cP = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cP
	d3 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fC {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fC + 1
cE:
	fD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < fD {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = fD + 1
cF:
	fE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fE {
		goto a2
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fF
	if fF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a2:
	cu = d3
	fG = cP
	fH = c + 84
	fI = 1
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cR == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fR {
		goto X
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = fS
	if fS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	al = c
	goto d
cv:
	fY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fY {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fY + 1
cG:
	ea = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < fZ {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = fZ + 1
cH:
	nc = m.Env.PyException_GetTraceback(m, bv)
	a = m.M
	am = bv
	an = ea
	ao = nc
	goto cw
cx:
	nh = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[123])))
	bw = m.Env.X_PyType_Lookup(m, f1, f2)
	a = m.M
	if bw == 0 {
		goto ch
	}
	ni = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(ni)+136))
	if f3 != 0 {
		goto cI
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f4 {
		aV = bw
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = f4 + 1
	aV = bw
a3:
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(nk)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[124])))
	bx = m.Env.X_PyType_Lookup(m, f7, f8)
	a = m.M
	if bx == 0 {
		goto ci
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+136))
	if ga != 0 {
		goto cJ
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gb {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gb + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bx
	by = bx
	gc = f9
cL:
	nm = m.G32
	if gc == nm {
		goto cM
	}
	cw = by
	bV = 0
	gh = c + 88
	gi = -2147483648
cN:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bV
	bW = Fn6235(m, cw, gh, gi, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bW
	if bV == ed {
		goto Y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gj {
		goto Y
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gk
	if gk != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Y:
	gl = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gl {
		goto a4
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = gm
	if gm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a4:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gn
	if bW == gn {
		bB = ab
		bC = am
		bD = an
		bE = ao
		bF = aV
		goto p
	}
	gp = Fn6701(m, l0, bW, c+108)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gq {
		goto a5
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gr
	if gr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	if gp == 1 {
		goto cO
	}
	if gp != 0 {
		bB = ab
		bC = am
		bD = an
		bE = ao
		bF = aV
		goto p
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	nn = *(*int32)(unsafe.Add(a, uint32(gs)))
	bX = gs
	ej = nn
	cW = ab
	cX = am
	cY = an
	cZ = ao
	c0 = aV
	goto aW
cI:
	f5 = m.T0[f3].(func(*base.Module, int32, int32, int32) int32)(m, bw, eb, f1)
	a = m.M
	if f5 == 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = ab
		x = am
		y = an
		z = ao
		goto b
	}
	aV = f5
	goto a3
cJ:
	cT = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, bx, f6, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cT
	if cT == 0 {
		bB = ab
		bC = am
		bD = an
		bE = ao
		bF = aV
		goto p
	}
	nl = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	by = cT
	gc = nl
	goto cL
cM:
	cU = *(*int32)(unsafe.Add(a, uint32(by)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(by)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < gd {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = gd + 1
cP:
	ge = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ge {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ge + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cU
	gf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gf {
		goto a6
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gg
	if gg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a6:
	cw = cU
	bV = ec
	gh = c + 84
	gi = 1
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cV == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gt {
		goto Z
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = gu
	if gu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	al = c
	goto d
cn:
	gB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gB {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gB + 1
cR:
	em = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < gC {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = gC + 1
cS:
	np = m.Env.PyException_GetTraceback(m, bz)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gD = nq
	gE = bz
	gF = em
	gG = np
	goto co
cr:
	gI = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gI {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gI + 1
cT:
	ep = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gJ {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = gJ + 1
cU:
	ns = m.Env.PyException_GetTraceback(m, bA)
	a = m.M
	gK = bA
	gL = ep
	gM = ns
	goto cs
cj:
	hE = hD + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hE
	dy = l0
	dz = l1
	fh = l2
	cL = c
	dA = b
	fi = hE
	dB = ez
	dC = eB
	dD = ey
	dE = eA
	goto aK
cV:
	hN = oh
	bH = 2
	h = N
	i = O
	j = P
	g = aj
	ah = dc
	cx = dd
	f = de
	aX = as
	aq = ai
	goto k
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	pk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pk
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	pl = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pm
	al = c
	goto d
b9:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if dn == 0 {
		goto aa
	}
	jP = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < jP {
		goto aa
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = jQ
	if jQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aa:
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = jR
	do = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if do == jR {
		goto ab
	}
	jS = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < jS {
		goto ab
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = jT
	if jT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ab:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = jU
	dp = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if dp == jU {
		goto ac
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < jV {
		goto ac
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = jW
	if jW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ac:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bO
	if aX == bO {
		goto ad
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jX {
		goto ad
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jY
	if jY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ad:
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oW = m.G69
	if jZ == 0 {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = aq
		a9 = bO
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(oW)))
	if bP == a3 {
		goto ae
	}
	oX = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(oX)+84))
	if j0&67108864 == 0 {
		goto cX
	}
	oY = Fn6732(m, bP, a3)
	a = m.M
	e7 = oY
a7:
	if e7 == 0 {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = aq
		a9 = bO
		goto e
	}
ae:
	j5 = m.G1
	Fn6255(m, j5+40849, aq, j5+2714)
	a = m.M
	Fn6697(m, l1, c+100, c+96, c+104)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o6)+28))
	if a4 != 0 {
		goto cY
	}
	j6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j6 + 60163
	o7 = m.G17
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_Format(m, o8, j6+67619, c+32)
	a = m.M
	kl = h
	km = A
	kn = B
	ko = C
	kp = D
	kq = E
	kr = F
	ks = G
	kt = H
	ku = I
	kv = J
	kw = K
	kx = i
	ky = j
	kz = bO
	goto aV
a:
	bH = 4
	h = p
	i = q
	j = r
	g = s
	f = t
	aX = u
	aq = v
	goto k
cZ:
	oU = m.G4
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	m.Env.PyErr_SetObject(m, oV, ik)
	a = m.M
	p = N
	q = O
	r = P
	s = aZ
	t = f
	u = as
	v = ai
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dm == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jN = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < jN {
		goto af
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = jO
	if jO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	al = c
	goto d
b8:
	Fn6160(m, i)
	a = m.M
	Fn6160(m, h)
	a = m.M
	Fn6160(m, j)
	a = m.M
	goto ca
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = jC
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a2
	jE = 0
	ci = m.Env.PyObject_VectorcallMethod(m, oT, c+84, int32(-2147483646), jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ci
	jF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jF {
		goto a8
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jG
	if jG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a8:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = jH
	e1 = 683
	if ci == jH {
		p = h
		q = i
		r = j
		s = g
		t = au
		u = jE
		v = e1
		goto a
	}
	jI = Fn6701(m, l0, ci, c+108)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jJ {
		goto a9
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jK
	if jK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a9:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e2
	if jI == 1 {
		goto c0
	}
	if jI != 0 {
		p = h
		q = i
		r = j
		s = g
		t = au
		u = e2
		v = e1
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jL = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < jL {
		goto ba
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = jM
	if jM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	bH = 3
	f = au
	aX = e2
	aq = e1
	goto k
bb:
	p = h
	q = i
	r = j
	s = g
	t = au
	u = 0
	v = 683
	goto a
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a2
	jB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jB {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = jB + 1
c3:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if jC != 0 {
		goto c1
	}
	jD = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jD + 80804
	oP = m.G43
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_Format(m, oQ, jD+10539, c+64)
	a = m.M
	goto bb
ag:
	jz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jz {
		p = N
		q = O
		r = P
		s = aj
		t = f
		u = as
		v = ai
		goto a
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jA
	if jA != 0 {
		p = N
		q = O
		r = P
		s = aj
		t = f
		u = as
		v = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	p = N
	q = O
	r = P
	s = aj
	t = f
	u = as
	v = ai
	goto a
c4:
	oN = m.G4
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	m.Env.PyErr_SetObject(m, oO, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	goto ag
g:
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(oJ)+28))
	if a2 != 0 {
		goto c2
	}
	jy = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jy + 60163
	oK = m.G17
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_Format(m, oL, jy+67619, c+48)
	a = m.M
	goto bb
bc:
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	au = e0
	goto g
c5:
	jw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jw {
		au = at
		goto g
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jx
	if jx != 0 {
		au = at
		goto g
	}
	e0 = at
	goto bc
ah:
	p = eW
	q = eX
	r = eY
	s = g
	t = eZ
	u = 0
	v = 681
	goto a
u:
	ju = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ju {
		goto bd
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jv
	if jv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bd:
	if at != 0 {
		goto c5
	}
	eW = h
	eX = i
	eY = j
	eZ = at
	goto ah
c6:
	oD = m.G1
	oE = m.Env.Py_EnterRecursiveCall(m, oD+14034)
	a = m.M
	if oE != 0 {
		at = 0
		goto u
	}
	jt = m.T0[iX].(func(*base.Module, int32, int32, int32) int32)(m, g, iW, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jt != 0 {
		at = jt
		goto u
	}
	oF = m.Env.PyErr_Occurred(m)
	a = m.M
	if oF != 0 {
		goto c7
	}
	oG = m.G1
	oH = m.G24
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	m.Env.PyErr_SetString(m, oI, oG+53068)
	a = m.M
c7:
	at = 0
	goto u
c8:
	di = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if di == 0 {
		goto ai
	}
	jd = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < jd {
		goto ai
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = je
	if je != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ai:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = jf
	dj = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if dj == jf {
		goto aj
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jg {
		goto aj
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jh
	if jh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aj:
	ji = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ji
	dk = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if dk == ji {
		goto ak
	}
	jj = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jj {
		goto ak
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = jk
	if jk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ak:
	jl = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dl = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = cx
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = jm
	if dl == jm {
		goto al
	}
	jn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jn {
		goto al
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = jo
	if jo != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
al:
	if ah == 0 {
		goto am
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jp {
		goto am
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jq
	if jq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	if f == 0 {
		au = f
		goto g
	}
	jr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jr {
		au = f
		goto g
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = js
	if js == 0 {
		e0 = f
		goto bc
	}
	au = f
	goto g
v:
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = cx
	if dg == 0 {
		goto an
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < i7 {
		goto an
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = i8
	if i8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
an:
	if ah == 0 {
		goto ao
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i9 {
		goto ao
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ja
	if ja != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	cC = 0
	dh = 681
	if f == cC {
		p = h
		q = i
		r = j
		s = g
		t = f
		u = cC
		v = dh
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jb {
		p = h
		q = i
		r = j
		s = g
		t = f
		u = cC
		v = dh
		goto a
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jc
	if jc != 0 {
		p = h
		q = i
		r = j
		s = g
		t = f
		u = cC
		v = dh
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = h
	q = i
	r = j
	s = g
	t = f
	u = cC
	v = dh
	goto a
c9:
	om = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(om)+64))
	if iY != 0 {
		goto da
	}
	on = m.Env.PyObject_Call(m, g, cg, int32(0))
	a = m.M
	ac = on
ap:
	i0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i0 {
		goto be
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i1
	if i1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
be:
	i2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i2 {
		goto bf
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i3
	if i3 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bf:
	if ac == 0 {
		goto v
	}
	ou = m.G26
	if ac == ou {
		goto bg
	}
	ov = m.G14
	if ac == ov {
		goto bg
	}
	ow = m.G5
	if ac != ow {
		goto db
	}
bg:
	ox = m.G26
	eU = base.B2i32(ac == ox)
dc:
	i4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i4 {
		goto bh
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i5
	if i5 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bh:
	if eU < 0 {
		goto v
	}
	if eU != 0 {
		goto c8
	}
	oz = m.Env.PyThreadState_Get(m)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	oC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Fn6286(m, oz, oA, oB, oC)
	a = m.M
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = eV
	goto v
b7:
	oi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hN
	Fn6160(m, oi)
	a = m.M
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = iV
	Fn6160(m, ah)
	a = m.M
	Fn6160(m, cx)
	a = m.M
	Fn6160(m, f)
	a = m.M
	if g == iV {
		au = f
		goto g
	}
	oj = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[121])))
	ok = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(ok)+64))
	if iX != 0 {
		goto c6
	}
	ol = m.Env.PyObject_Call(m, g, iW, int32(0))
	a = m.M
	at = ol
	goto u
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	df = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if df == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iT {
		goto aq
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = iU
	if iU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	al = c
	goto d
de:
	oh = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	goto cV
ar:
	bH = 1
	h = N
	i = O
	j = P
	g = aj
	ah = dc
	cx = dd
	f = de
	aX = as
	aq = ai
	goto k
df:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a1
	iL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iL {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = iL + 1
dg:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = iM
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a1
	ch = m.Env.PyObject_VectorcallMethod(m, og, c+84, int32(-2147483647), iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ch
	iN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iN {
		goto bi
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iO
	if iO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bi:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = iP
	if ch == iP {
		goto ar
	}
	iQ = Fn6701(m, l0, ch, c+108)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iR {
		goto bj
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iS
	if iS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bj:
	if iQ == 1 {
		goto dd
	}
	if iQ == 0 {
		goto de
	}
	goto ar
b6:
	iK = m.G1
	Fn6255(m, iK+40849, 682, iK+2714)
	a = m.M
	Fn6697(m, l1, c+104, c+96, c+100)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = oe
	cg = m.Env.PyTuple_FromArray(m, c+84, int32(3))
	a = m.M
	if cg != 0 {
		goto c9
	}
	goto v
b5:
	nH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eG = nH
dh:
	bI = *(*int32)(unsafe.Add(a, uint32(eG)))
	if bI == 0 {
		goto di
	}
	nI = m.G5
	if bI != nI {
		goto dj
	}
di:
	hR = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if hR != 0 {
		eG = hR
		goto dh
	}
	eH = 0
	N = eH
	O = eH
	P = eH
dk:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = hU
	hV = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[127])))
	eJ = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[122])))
	nL = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, nK, eJ, nL)
	a = m.M
	if cy == hU {
		goto dl
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hW {
		ay = cy
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hW + 1
	ay = cy
bk:
	nP = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[128])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if h0 == 0 {
		goto dm
	}
	nR = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, ay, hZ)
	a = m.M
	ar = nR
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ar
	ai = 681
	if ar == 0 {
		p = N
		q = O
		r = P
		s = g
		t = f
		u = ay
		v = ai
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h1 {
		goto bl
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h2
	if h2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bl:
	h3 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[127])))
	eK = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[129])))
	nU = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, nT, eK, nU)
	a = m.M
	if cz == 0 {
		goto do
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < h4 {
		cc = cz
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = h4 + 1
	cc = cz
bm:
	nY = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	nZ = m.G32
	if nY == nZ {
		goto dp
	}
	aY = 0
	bJ = ar
	c7 = -2147483647
	c8 = fo
as:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aY
	ib = 0
	az = Fn6235(m, bJ, c8, c7, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = az
	if aY == ib {
		goto at
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ic {
		goto at
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = id
	if id != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ie {
		goto bn
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ig
	if ig != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bn:
	ih = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ih {
		goto bo
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ii
	if ii != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bo:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = as
	if az == as {
		p = N
		q = O
		r = P
		s = g
		t = f
		u = as
		v = ai
		goto a
	}
	n0 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[130])))
	aZ = m.Env.X_PyType_Lookup(m, ij, ik)
	a = m.M
	if aZ == 0 {
		goto cZ
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	il = *(*int32)(unsafe.Add(a, uint32(n1)+136))
	if il != 0 {
		goto dq
	}
	im = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < im {
		aj = aZ
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = im + 1
	aj = aZ
bp:
	n2 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(az)+4))
	io = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[131])))
	bK = m.Env.X_PyType_Lookup(m, in, io)
	a = m.M
	if bK == 0 {
		goto c4
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+136))
	if iq != 0 {
		goto dr
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ir {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ir + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bK
	bL = bK
	is = ip
dt:
	n4 = m.G32
	if is == n4 {
		goto du
	}
	bM = bL
	a0 = 0
	da = -2147483648
	db = fo
au:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eQ
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a0
	cB = Fn6235(m, bM, db, da, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cB
	if a0 == eQ {
		goto av
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ix {
		goto av
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iy
	if iy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
av:
	iz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iz {
		goto bq
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iA
	if iA != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bq:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iB
	if cB == iB {
		goto ag
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iC {
		goto br
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = iD
	if iD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	iE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iE {
		goto bs
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iF
	if iF != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eR = n5
dv:
	bN = *(*int32)(unsafe.Add(a, uint32(eR)))
	if bN == 0 {
		goto dw
	}
	n6 = m.G5
	if bN != n6 {
		goto dx
	}
dw:
	iG = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if iG != 0 {
		eR = iG
		goto dv
	}
	eS = 0
	dc = eS
	dd = eS
	de = eS
dy:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n8)+24))
	if a1 != 0 {
		goto df
	}
	iJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iJ + 52041
	n9 = m.G17
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_Format(m, oa, iJ+67619, c+80)
	a = m.M
	goto ar
dj:
	hS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hS {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = hS + 1
dz:
	eI = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < hT {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = hT + 1
dA:
	nJ = m.Env.PyException_GetTraceback(m, bI)
	a = m.M
	N = bI
	O = eI
	P = nJ
	goto dk
dl:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX == 0 {
		goto dB
	}
	nM = m.G20
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, hX, nN)
	a = m.M
	if nO == 0 {
		eW = N
		eX = O
		eY = P
		eZ = f
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	hY = Fn6258(m, eJ)
	a = m.M
	if hY == 0 {
		eW = N
		eX = O
		eY = P
		eZ = f
		goto ah
	}
	ay = hY
	goto bk
dm:
	nS = m.Env.PyObject_GetAttr(m, ay, hZ)
	a = m.M
	ar = nS
	goto dn
dp:
	cd = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < h7 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = h7 + 1
dC:
	h8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h8 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = h8 + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ce
	eL = 2
	eM = c + 84
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h9 {
		aY = cd
		bJ = ce
		c7 = eL
		c8 = eM
		goto as
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ia
	if ia != 0 {
		aY = cd
		bJ = ce
		c7 = eL
		c8 = eM
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aY = cd
	bJ = ce
	c7 = eL
	c8 = eM
	goto as
dE:
	p = N
	q = O
	r = P
	s = g
	t = f
	u = 0
	v = ai
	goto a
do:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto bt
	}
	nV = m.G20
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_GivenExceptionMatches(m, h5, nW)
	a = m.M
	if nX != 0 {
		goto dF
	}
	p = N
	q = O
	r = P
	s = g
	t = f
	u = 0
	v = ai
	goto a
bt:
	h6 = Fn6258(m, eK)
	a = m.M
	if h6 == 0 {
		goto dE
	}
	cc = h6
	goto bm
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
dq:
	eN = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, aZ, az, ij)
	a = m.M
	if eN == 0 {
		p = N
		q = O
		r = P
		s = eN
		t = f
		u = as
		v = ai
		goto a
	}
	aj = eN
	goto bp
dr:
	c9 = m.T0[iq].(func(*base.Module, int32, int32, int32) int32)(m, bK, az, in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c9
	if c9 == 0 {
		goto ag
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	bL = c9
	is = n3
	goto dt
du:
	cf = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	it = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < it {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = it + 1
dG:
	iu = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iu {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = iu + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cf
	eO = 1
	eP = c + 84
	iv = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iv {
		bM = cf
		a0 = cA
		da = eO
		db = eP
		goto au
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iw
	if iw != 0 {
		bM = cf
		a0 = cA
		da = eO
		db = eP
		goto au
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	bM = cf
	a0 = cA
	da = eO
	db = eP
	goto au
dx:
	iH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iH {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = iH + 1
dI:
	eT = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < iI {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = iI + 1
dJ:
	n7 = m.Env.PyException_GetTraceback(m, bN)
	a = m.M
	dc = eT
	dd = bN
	de = n7
	goto dy
da:
	oo = m.G1
	op = m.Env.Py_EnterRecursiveCall(m, oo+14034)
	a = m.M
	if op != 0 {
		ac = 0
		goto ap
	}
	iZ = m.T0[iY].(func(*base.Module, int32, int32, int32) int32)(m, g, cg, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iZ != 0 {
		ac = iZ
		goto ap
	}
	oq = m.Env.PyErr_Occurred(m)
	a = m.M
	if oq != 0 {
		goto dK
	}
	or = m.G1
	os = m.G24
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	m.Env.PyErr_SetString(m, ot, or+53068)
	a = m.M
dK:
	ac = 0
	goto ap
db:
	oy = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	eU = oy
	goto dc
cX:
	oZ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+84))
	if -1 < o0 {
		goto w
	}
	if -1 < j0 {
		goto w
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bP)+84))
	if o1&1073741824 == 0 {
		goto w
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if o2&64 == 0 {
		goto w
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bP)+172))
	if e4 == 0 {
		goto dL
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	if j1 < 1 {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = aq
		a9 = bO
		goto e
	}
	e5 = e4 + 16
	j2 = j1
dM:
	o3 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if o3 == a3 {
		goto ae
	}
	j3 = j2 + -1
	if j3 == 0 {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = aq
		a9 = bO
		goto e
	}
	e5 = e5 + 4
	j2 = j3
	goto dM
w:
	o5 = m.Env.PyErr_GivenExceptionMatches(m, bP, a3)
	a = m.M
	e7 = o5
	goto a7
dL:
	e6 = bP
dN:
	if e6 == 0 {
		goto dO
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(e6)+128))
	if j4 != a3 {
		e6 = j4
		goto dN
	}
	goto ae
dO:
	o4 = m.G23
	e7 = base.B2i32(a3 == o4)
	goto a7
cY:
	j7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j7 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = j7 + 1
dP:
	j8 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[127])))
	e8 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[132])))
	pb = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, pa, e8, pb)
	a = m.M
	if cD == 0 {
		goto dQ
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j9 {
		cj = cD
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = j9 + 1
	cj = cD
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cj
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a4
	cE = m.Env.PyObject_VectorcallMethod(m, pg, c+84, int32(-2147483646), int32(0))
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kc {
		goto bv
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kd
	if kd != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bv:
	ke = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ke {
		goto bw
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kf
	if kf != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bw:
	e9 = 685
	fa = 0
	if cE == fa {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = e9
		a9 = fa
		goto e
	}
	kg = Fn6701(m, l0, cE, c+108)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kh {
		goto bx
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ki
	if ki != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bx:
	if kg == 1 {
		goto cW
	}
	if kg != 0 {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = e9
		a9 = fa
		goto e
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	kj = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < kj {
		goto by
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = kk
	if kk != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	ph = *(*int32)(unsafe.Add(a, uint32(c)+104))
	pi = *(*int32)(unsafe.Add(a, uint32(c)+96))
	pj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bH = 5
	aq = e9
	hO = ph
	hP = pj
	hQ = pi
	goto k
dQ:
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka == 0 {
		goto dR
	}
	pc = m.G20
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.Env.PyErr_GivenExceptionMatches(m, ka, pd)
	a = m.M
	if pe == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	kb = Fn6258(m, e8)
	a = m.M
	if kb == 0 {
		goto aU
	}
	cj = kb
	goto bu
b2:
	kB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kB {
		cG = ck
		dq = cl
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = kB + 1
	cG = ck
	dq = cl
	goto V
b3:
	ps = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[133])))
	pt = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(pt)+72))
	if kD == 0 {
		goto dS
	}
	pu = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, ba, kC)
	a = m.M
	cm = pu
dT:
	if cm != 0 {
		goto dU
	}
	fd = ba
	fe = 686
	goto aQ
dS:
	pv = m.Env.PyObject_GetAttr(m, ba, kC)
	a = m.M
	cm = pv
	goto dT
dU:
	kE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kE {
		goto bz
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kF
	if kF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bz:
	pw = Fn6292(m, cG, cm)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kG {
		goto bA
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kH
	if kH != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bA:
	Fn6286(m, l1, cG, cF, dq)
	a = m.M
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cH
	if pw == cH {
		fd = cH
		fe = a8
		goto aQ
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = kI
	if dr == kI {
		goto aw
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kJ {
		goto aw
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = kK
	if kK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aw:
	Fn6707(m, l1, aB, aA, aC)
	a = m.M
	Fn6160(m, X)
	a = m.M
	Fn6160(m, U)
	a = m.M
	Fn6160(m, Y)
	a = m.M
	aK = S
	aL = T
	aM = V
	aN = W
	ak = ad
	goto n
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	pE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pE
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	pF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pG
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	al = c
	goto d
bZ:
	pL = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	ff = pL
	goto b0
bW:
	pT = m.G1
	pU = m.Env.Py_EnterRecursiveCall(m, pT+14034)
	a = m.M
	if pU != 0 {
		goto bB
	}
	ln = m.T0[lm].(func(*base.Module, int32, int32, int32) int32)(m, ak, ll, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ln != 0 {
		bQ = ln
		goto aL
	}
	pV = m.Env.PyErr_Occurred(m)
	a = m.M
	if pV != 0 {
		goto bB
	}
	pW = m.G1
	pX = m.G24
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	m.Env.PyErr_SetString(m, pY, pW+53068)
	a = m.M
bB:
	bQ = 0
	goto aL
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dx == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	lu = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lu {
		goto ax
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lv
	if lv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	al = c
	goto d
bU:
	p5 = m.G1
	p6 = m.Env.Py_EnterRecursiveCall(m, p5+14034)
	a = m.M
	if p6 != 0 {
		goto bC
	}
	lF = m.T0[lE].(func(*base.Module, int32, int32, int32) int32)(m, o, cp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lF != 0 {
		bR = lF
		goto aG
	}
	p7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p7 != 0 {
		goto bC
	}
	p8 = m.G1
	p9 = m.G24
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	m.Env.PyErr_SetString(m, qa, p8+53068)
	a = m.M
bC:
	bR = 0
	goto aG
bV:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = lO
	qc = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = qc
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = lO
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = y
	qd = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = qe
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 8
	al = e
	goto d
bS:
	qj = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	fj = qj
	goto bT
bP:
	qr = m.G1
	qs = m.Env.Py_EnterRecursiveCall(m, qr+14034)
	a = m.M
	if qs != 0 {
		goto bD
	}
	mv = m.T0[mu].(func(*base.Module, int32, int32, int32) int32)(m, Z, mt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if mv != 0 {
		bT = mv
		goto aA
	}
	qt = m.Env.PyErr_Occurred(m)
	a = m.M
	if qt != 0 {
		goto bD
	}
	qu = m.G1
	qv = m.G24
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	m.Env.PyErr_SetString(m, qw, qu+53068)
	a = m.M
bD:
	bT = 0
	goto aA
bQ:
	*(*int64)(unsafe.Add(a, uint32(bS)+16)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if dO == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	mD = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < mD {
		goto ay
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = mE
	if mE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = 9
	al = R
	goto d
}
func Fn10261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, lI, b, df, dg, dh, e9, di, fa, dj, fb, dk, fc, dl, fd, dm int32
	var lJ, lK, fe, lL, ff, lM, fg, bk, fh, lN, fi, lO, fj, bl, lP, dn int32
	var lQ, do, lR, b7, fk, fl, b8, fm, dp, dq, dr, fn, ds, fo, dt, fp int32
	var lS, fq, lT, fr, du, lU, fs, lV, ft, bm, lW, fu, fv, lX, lY, lZ int32
	var P, Q, b9, c, g, aQ, fw, l4, fx, l5, fy, l6, l7, D, dv, fz int32
	var l8, l9, ma, mb, fA, fB, fC, fD, fE, mc, fF, md, fG, me, mf, E int32
	var fH, dw, mg, mh, R, fI, dx, fJ, fK, fL, mi, mj, mk, ml, fM, fN int32
	var fO, fP, fQ, mm, fR, mn, fS, mo, mp, mq, mr, fT, fU, ms, fV, mt int32
	var fW, mu, mv, Y, fX, mw, dy, mx, bn, fY, fZ, my, mz, mA, f0, ay int32
	var f1, f2, dz, f3, f4, f5, f6, f7, mB, dA, mC, bo, f8, f9, mD, mE int32
	var mF, ga, Z, mG, gb, mH, gc, mI, mJ, gd, ge, gf, gg, gh, mK, mL int32
	var gi, ca, gj, gk, mM, mN, T, mO, gl, mP, gm, mQ, mR, az, gn, mS int32
	var mT, dB, dC, gp, gq, gr, gs, gt, dD, gu, bp, bq, gv, gw, gx, gy int32
	var gz, cb, aR, gA, gB, gC, gD, mU, gE, mV, gF, mW, mX, gG, gH, mY int32
	var mZ, m0, m1, gI, gJ, gK, gL, gM, m2, dE, gN, m3, m4, gO, m5, gP int32
	var dF, gQ, d, gR, m6, m7, cc, cd, gS, gT, gU, gV, m8, gW, ce, m9 int32
	var na, nb, gX, o, nc, gY, dG, cf, nd, ne, nf, gZ, F, ng, g0, nh int32
	var g1, ni, nj, aA, cg, dH, nk, ch, nl, nm, nn, g2, aa, g3, g4, no int32
	var g5, g6, g7, np, nq, nr, ci, dI, dJ, dK, g8, f, dL, g9, ha, hb int32
	var hc, hd, he, cj, ns, nt, br, hf, hg, ck, nu, nv, bs, hh, hi, hj int32
	var hk, hl, hm, hn, nw, ho, nx, hp, ny, nz, p, hq, nA, hr, hs, nB int32
	var nC, nD, ht, nE, hu, nF, bt, hv, hw, ab, nG, nH, nI, nJ, hx, hy int32
	var hz, aS, nK, dM, hA, nL, nM, ac, hB, hC, nN, nO, hD, S, hE, hF int32
	var hG, nP, nQ, nR, nS, hH, hI, hJ, hK, hL, hM, aT, nT, nU, ad, nV int32
	var nW, dN, dO, hN, hO, hP, hQ, bu, dP, hR, hS, i, hT, hU, cl, hV int32
	var nX, nY, hW, hX, dQ, hY, nZ, dR, dS, hZ, n0, dT, dU, h0, n1, dV int32
	var dW, h1, n2, h2, dX, h3, h4, bv, n3, n4, n5, n6, dY, h5, h6, n7 int32
	var n8, n9, cm, h7, cn, h8, co, h9, dZ, ia, d0, ib, d1, d2, d3, ic int32
	var id, n, ie, ig, ih, oa, ob, aU, cp, ii, oc, ij, aV, od, bw, oe int32
	var ik, of, il, og, oh, im, in, cq, cr, io, ip, iq, ir, is, d4, it int32
	var iu, oi, iv, iw, j, e, oj, ok, ol, om, ix, iy, iz, bx, iA, on int32
	var d5, iB, oo, op, iC, d6, cs, oq, or, os, ot, d7, ou, ov, ow, ox int32
	var iD, iE, iF, oy, oz, iG, iH, iI, iJ, oA, oB, oC, iK, oD, iL, oE int32
	var oF, oG, oH, oI, ae, iM, d8, oJ, oK, af, oL, oM, d9, ea, iN, iO int32
	var iP, iQ, by, iR, eb, iS, aW, iT, iU, iV, oN, oO, bz, iW, iX, iY int32
	var iZ, ec, i0, ed, i1, i2, aB, oP, i3, oQ, i4, oR, oS, G, i5, aX int32
	var oT, oU, oV, oW, i6, i7, i8, i9, ja, oX, ct, oY, jb, oZ, o0, bA int32
	var o1, jc, o2, jd, o3, o4, cu, o5, je, o6, o7, bB, o8, jf, o9, jg int32
	var pa, pb, cv, h, k, bC, jh, pc, ee, ji, pd, pe, jj, pf, jk, cw int32
	var pg, ph, pi, pj, ef, pk, pl, pm, jl, jm, jn, pn, po, jo, jp, jq int32
	var jr, pp, pq, pr, ps, pt, pu, pv, pw, px, aY, js, py, pz, jt, U int32
	var ju, jv, jw, jx, cx, pA, pB, jy, eg, pC, pD, V, pE, pF, cy, eh int32
	var jz, jA, jB, jC, jD, bD, ei, jE, jF, bE, jG, jH, ej, jI, jJ, l int32
	var pG, jK, pH, jL, pI, pJ, cz, jM, jN, jO, ek, jP, jQ, jR, jS, pK int32
	var pL, jT, bF, jU, jV, jW, jX, jY, el, jZ, j0, pM, pN, j1, W, j2 int32
	var j3, j4, j5, j6, pO, cA, j7, pP, pQ, pR, j8, pS, j9, em, cB, pT int32
	var pU, pV, ka, ag, aZ, pW, pX, kb, pY, pZ, kc, kd, ke, kf, kg, bG int32
	var kh, ki, kj, kk, kl, km, kn, p0, p1, ko, bH, kp, kq, kr, ks, kt int32
	var ku, en, eo, ep, eq, er, es, aC, aD, aE, aF, aG, ah, ai, aj, ak int32
	var al, am, p2, p3, p4, p5, kv, kw, kx, p6, ky, p7, kz, p8, p9, aH int32
	var kA, et, qa, qb, cC, kB, kC, kD, kE, a0, a1, a2, a3, a4, a5, kF int32
	var kG, kH, eu, ev, kI, ew, ex, bI, bJ, bK, bL, kJ, kK, qc, qd, qe int32
	var qf, qg, an, ao, kL, cD, cE, cF, cG, cH, a6, ey, ez, eA, eB, a7 int32
	var kM, kN, bM, a8, a9, ba, q, r, s, t, eC, H, I, J, K, L int32
	var N, O, kO, kP, kQ, eD, eE, eF, eG, eH, eI, eJ, eK, eL, ap, aq int32
	var ar, as, at, au, av, aw, kR, kS, bN, bO, bP, bQ, bR, bS, bT, X int32
	var eM, eN, eO, eP, eQ, eR, bU, eS, eT, eU, eV, kT, kU, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, kV, kW, cS, cT, cU, cV, cW, cX, cY, cZ, c0, e6, bb, u, v int32
	var w, x, y, z, A, B, C, bc, bd, be, bf, bg, bh, bV, bi, ax int32
	var bj, c1, kX, kY, c2, kZ, k0, c3, k1, k2, k3, k4, k5, e7, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, k6, k7, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, c4 int32
	var lm, ln, c5, lo, lp, c6, lq, lr, c7, ls, lt, c8, lu, lv, e8, c9 int32
	var qh, qi, qj, da, lw, lx, db, ly, lz, dc, lA, lB, dd, lC, lD, de int32
	var lE, lF, lG, b5 int32
	var lH, qk, ql, qm int64
	var qn float64
	_, _, _, _, _, _ = lW, lZ, n6, n9, qg, qj
	b6 = 0
	lI = m.G0
	b = lI - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	lH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	df = m.G1
	qk = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qm
	if l3 == b6 {
		goto V
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dg < 0 {
		goto r
	}
	if dg == 0 {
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
		goto bu
	default:
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 8072
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + 29060
	lW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bw
	}
	fu = bm + 7696
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	if l2 < 3 {
		goto by
	}
	fv = 5
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fv
	lX = m.G16
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_Format(m, lY, bm+106516, b)
	a = m.M
j:
	db = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if db == 0 {
		goto s
	}
	ly = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ly {
		goto s
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lz
	if lz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
s:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dc == 0 {
		goto t
	}
	lA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lA {
		goto t
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lB
	if lB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
t:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dd == 0 {
		goto u
	}
	lC = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lC {
		goto u
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lD
	if lD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
u:
	de = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if de == 0 {
		goto v
	}
	lE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lE {
		goto v
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lF
	if lF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
v:
	lG = m.G1
	Fn10030(m, lG+8045, 1198, lG+1036)
	a = m.M
	b5 = 0
k:
	m.G0 = b + 224
	return b5
r:
	da = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if da == 0 {
		goto j
	}
	lw = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lw {
		goto j
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lx
	if lx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9 + 8072
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9 + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9 + 29060
	qh = m.G16
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_Format(m, qi, c9+106516, b+80)
	a = m.M
	goto r
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	g = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aQ
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fw {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fw + 1
bA:
	l4 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[137])))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fy == 0 {
		goto bB
	}
	l6 = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	D = l6
bC:
	dv = 1210
	fz = 0
	if D == fz {
		e6 = dv
		goto x
	}
	l8 = m.G26
	if D == l8 {
		goto ab
	}
	l9 = m.G14
	if D == l9 {
		goto ab
	}
	ma = m.G5
	if D != ma {
		goto bD
	}
ab:
	mb = m.G26
	fC = base.B2i32(D == mb)
bE:
	fD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fD {
		goto ac
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fE
	if fE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	if fC == 0 {
		goto y
	}
	mc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[137])))
	md = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if fG == 0 {
		goto bF
	}
	me = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, c, fF)
	a = m.M
	E = me
bG:
	if E == 0 {
		e6 = dv
		goto x
	}
	fH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fH {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fH + 1
bH:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	R = m.Env.PyObject_VectorcallMethod(m, mh, b+112, int32(-2147483647), dw)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto z
	}
	dx = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dx
	if dx != 0 {
		fK = dx
		goto bI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fJ {
		goto z
	}
	fK = fJ
bI:
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fL
	if fL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if R == 0 {
		a8 = g
		a9 = dw
		ba = dv
		goto f
	}
	mi = m.G26
	if R == mi {
		goto ad
	}
	mj = m.G14
	if R == mj {
		goto ad
	}
	mk = m.G5
	if R != mk {
		goto bJ
	}
ad:
	ml = m.G26
	fO = base.B2i32(R == ml)
bK:
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	if fO == 0 {
		goto y
	}
	mm = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[137])))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(mn)+76))
	if fS == 0 {
		goto bL
	}
	mo = m.G5
	mp = m.T0[fS].(func(*base.Module, int32, int32, int32) int32)(m, c, fR, mo)
	a = m.M
	fT = mp
bM:
	fU = 0
	if fU <= fT {
		goto y
	}
	q = g
	r = fU
	s = 0
	t = 1211
a:
	eC = 0
	H = eC
	I = q
	J = eC
	K = r
	L = s
	N = t
	O = eC
c:
	kO = 0
	u = H
	v = I
	w = J
	x = K
	y = kO
	z = L
	A = N
	B = O
	C = kO
b:
	bc = u
	bd = v
	be = w
	bf = x
	bg = y
	bh = z
	bV = A
	bi = B
	ax = 0
	bj = C
l:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c1 == 0 {
		goto A
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kX {
		goto A
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = kY
	if kY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c2 == 0 {
		goto B
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kZ {
		goto B
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = k0
	if k0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c3 == 0 {
		goto C
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < k1 {
		goto C
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = k2
	if k2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
C:
	if ax == 0 {
		goto D
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < k3 {
		goto D
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = k4
	if k4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	k5 = m.G1
	Fn10030(m, k5+8045, bV, k5+1036)
	a = m.M
	e7 = 0
	if bf == e7 {
		aI = bc
		aJ = e7
		aK = bd
		aL = be
		aM = bg
		aN = bh
		aO = bi
		aP = bj
		goto E
	}
	bW = bc
	bX = e7
	bY = bd
	bZ = be
	b0 = bf
	b1 = bg
	b2 = bh
	b3 = bi
	b4 = bj
af:
	k6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < k6 {
		aI = bW
		aJ = bX
		aK = bY
		aL = bZ
		aM = b1
		aN = b2
		aO = b3
		aP = b4
		goto E
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = k7
	if k7 != 0 {
		aI = bW
		aJ = bX
		aK = bY
		aL = bZ
		aM = b1
		aN = b2
		aO = b3
		aP = b4
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aI = bW
	aJ = bX
	aK = bY
	aL = bZ
	aM = b1
	aN = b2
	aO = b3
	aP = b4
E:
	if aN == 0 {
		goto F
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < k8 {
		goto F
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = k9
	if k9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
F:
	if aI == 0 {
		goto G
	}
	la = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < la {
		goto G
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lb
	if lb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	if aL == 0 {
		goto H
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lc {
		goto H
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ld
	if ld != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
H:
	if aO == 0 {
		goto I
	}
	le = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < le {
		goto I
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lf
	if lf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if aP == 0 {
		goto J
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lg {
		goto J
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lh
	if lh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	li = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < li {
		goto K
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lj
	if lj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aK == 0 {
		goto L
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lk {
		goto L
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ll
	if ll != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c4 == 0 {
		goto M
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lm {
		goto M
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ln
	if ln != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if c5 == 0 {
		goto N
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lo {
		goto N
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lp
	if lp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
N:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c6 == 0 {
		goto O
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lq {
		goto O
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lr
	if lr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
O:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c7 == 0 {
		goto P
	}
	ls = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ls {
		goto P
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lt
	if lt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c8 == 0 {
		b5 = aJ
		goto k
	}
	lu = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < lu {
		b5 = aJ
		goto k
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = lv
	if lv != 0 {
		b5 = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	b5 = aJ
	goto k
V:
	switch l2 + -3 {
	case 0:
		dp = b6
		dq = 0
		goto ag
	case 1:
		fl = b6
		goto ah
	case 2:
		goto bN
	default:
		goto bv
	}
W:
	dm = 0
	lJ = m.G1
	lK = Fn10131(m, l3, l1+l2<<2, b+112, dm, b+144, l2, dg, lJ+8072, dm)
	a = m.M
	if lK < dm {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fe != 0 {
		bk = fe
		goto bO
	}
	lL = m.G14
	ff = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < ff {
		goto bP
	}
	lM = m.G14
	*(*int32)(unsafe.Add(a, uint32(lM))) = ff + 1
bP:
	fg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	bk = fg
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fh != 0 {
		bl = fh
		goto bQ
	}
	lN = m.G14
	fi = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < fi {
		goto bR
	}
	lO = m.G14
	*(*int32)(unsafe.Add(a, uint32(lO))) = fi + 1
bR:
	fj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fj
	bl = fj
bQ:
	if 2 < uint32(l2) {
		P = bl
		Q = bk
		goto e
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if lP != 0 {
		goto bS
	}
	e8 = l2
	goto w
X:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fd {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = fd + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dl
	goto W
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < fc {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = fc + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dk
	goto X
Z:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fb {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fb + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
	goto Y
aa:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < fa {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = fa + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = di
	goto Z
bu:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < e9 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = e9 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dh
	goto aa
bS:
	dn = l2 + 1
	if dn == 3 {
		P = bl
		Q = bk
		goto e
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b+144+dn<<2)))
	if lQ == 0 {
		e8 = dn
		goto w
	}
	do = l2 + 2
	if do == 3 {
		P = bl
		Q = bk
		goto e
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b+144+do<<2)))
	if lR == 0 {
		e8 = do
		goto w
	}
	P = bl
	Q = bk
	goto e
ag:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fn {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fn + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fo + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	fp = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < fp {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = fp + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	if dq != 0 {
		du = dq
		goto b1
	}
	lS = m.G14
	fq = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < fq {
		goto b2
	}
	lT = m.G14
	*(*int32)(unsafe.Add(a, uint32(lT))) = fq + 1
b2:
	fr = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fr
	du = fr
b1:
	if dp != 0 {
		P = dp
		Q = du
		goto e
	}
	lU = m.G14
	fs = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < fs {
		goto b3
	}
	lV = m.G14
	*(*int32)(unsafe.Add(a, uint32(lV))) = fs + 1
b3:
	ft = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ft
	P = ft
	Q = du
	goto e
ah:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fm {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fm + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	dp = fl
	dq = b8
	goto ag
bN:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fk {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fk + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	fl = b7
	goto ah
bw:
	fu = bm + 8377
	goto bx
by:
	fv = 3
	goto bz
bB:
	l7 = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	D = l7
	goto bC
x:
	bb = 0
	u = bb
	v = g
	w = bb
	x = bb
	y = fz
	z = bb
	A = e6
	B = bb
	C = bb
	goto b
m:
	bc = cU
	bd = cT
	be = 0
	bf = cV
	bg = c0
	bh = cW
	bV = cY
	bi = cX
	ax = cZ
	bj = cS
	goto l
ai:
	kV = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kV {
		cS = cI
		cT = cJ
		cU = cK
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		cZ = cQ
		c0 = cR
		goto m
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kW
	if kW != 0 {
		cS = cI
		cT = cJ
		cU = cK
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		cZ = cQ
		c0 = cR
		goto m
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	cS = cI
	cT = cJ
	cU = cK
	cV = cM
	cW = cN
	cX = cO
	cY = cP
	cZ = cQ
	c0 = cR
	goto m
aj:
	if eZ == 0 {
		cS = eW
		cT = eX
		cU = eY
		cV = e0
		cW = e1
		cX = e2
		cY = e3
		cZ = e4
		c0 = e5
		goto m
	}
	cI = eW
	cJ = eX
	cK = eY
	cL = eZ
	cM = e0
	cN = e1
	cO = e2
	cP = e3
	cQ = e4
	cR = e5
	goto ai
Q:
	kT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kT {
		goto ak
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kU
	if kU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ak:
	eW = eU
	eX = eN
	eY = eM
	eZ = eO
	e0 = eP
	e1 = eQ
	e2 = eS
	e3 = eR
	e4 = eT
	e5 = eV
	goto aj
n:
	X = 0
	if bS == X {
		eW = X
		eX = bN
		eY = X
		eZ = bO
		e0 = bP
		e1 = bQ
		e2 = X
		e3 = bR
		e4 = bT
		e5 = X
		goto aj
	}
	eM = X
	eN = bN
	eO = bO
	eP = bP
	eQ = bQ
	eR = bR
	bU = bS
	eS = X
	eT = bT
	eU = X
	eV = X
	goto Q
g:
	kR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kR {
		bN = aq
		bO = ar
		bP = as
		bQ = at
		bR = au
		bS = av
		bT = aw
		goto n
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kS
	if kS != 0 {
		bN = aq
		bO = ar
		bP = as
		bQ = at
		bR = au
		bS = av
		bT = aw
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bN = aq
	bO = ar
	bP = as
	bQ = at
	bR = au
	bS = av
	bT = aw
	goto n
al:
	eL = 0
	if eE == eL {
		bN = eF
		bO = eG
		bP = eH
		bQ = eI
		bR = eJ
		bS = eK
		bT = eL
		goto n
	}
	ap = eE
	aq = eF
	ar = eG
	as = eH
	at = eI
	au = eJ
	av = eK
	aw = eL
	goto g
am:
	eD = 0
	eE = kP
	eF = g
	eG = eD
	eH = eD
	eI = eD
	eJ = 1210
	eK = kQ
	goto al
bD:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if fB < fA {
		kP = D
		kQ = fA
		goto am
	}
	fC = fB
	goto bE
f:
	q = a8
	r = a9
	s = 0
	t = ba
	goto a
y:
	ms = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[138])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if fW == 0 {
		goto b6
	}
	mu = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, c, fV)
	a = m.M
	Y = mu
b7:
	if Y != 0 {
		goto b8
	}
	e6 = 1232
	goto x
bF:
	mf = m.Env.PyObject_GetAttr(m, c, fF)
	a = m.M
	E = mf
	goto bG
bJ:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if fN < fM {
		kP = R
		kQ = fM
		goto am
	}
	fO = fN
	goto bK
bL:
	mq = m.G5
	mr = m.Env.PyObject_SetAttr(m, c, fR, mq)
	a = m.M
	fT = mr
	goto bM
b6:
	mv = m.Env.PyObject_GetAttr(m, c, fV)
	a = m.M
	Y = mv
	goto b7
b8:
	fX = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[139])))
	dy = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[140])))
	mx = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, mw, dy, mx)
	a = m.M
	if bn == 0 {
		goto b9
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fY {
		ay = bn
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fY + 1
	ay = bn
an:
	f1 = 0
	f2 = Fn10144(m, Y, ay)
	a = m.M
	if f1 <= f2 {
		goto ca
	}
	dz = 0
	ap = Y
	aq = g
	ar = ay
	as = f1
	at = dz
	au = 1232
	av = dz
	aw = dz
	goto g
ao:
	bM = 0
	ap = Y
	aq = g
	ar = bM
	as = bM
	at = bM
	au = 1232
	av = bM
	aw = bM
	goto g
b9:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto cb
	}
	my = m.G20
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_GivenExceptionMatches(m, fZ, mz)
	a = m.M
	if mA == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	f0 = Fn10033(m, dy)
	a = m.M
	if f0 == 0 {
		goto ao
	}
	ay = f0
	goto an
ca:
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f3 {
		goto ap
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f4
	if f4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	f5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f5 {
		goto aq
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f6
	if f6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if f2 == 0 {
		goto cc
	}
	f7 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[139])))
	dA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[142])))
	mC = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mB, dA, mC)
	a = m.M
	if bo == 0 {
		goto cd
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f8 {
		Z = bo
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = f8 + 1
	Z = bo
ar:
	mG = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[138])))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mH)+76))
	if gc == 0 {
		goto ce
	}
	mI = m.T0[gc].(func(*base.Module, int32, int32, int32) int32)(m, c, gb, Z)
	a = m.M
	gd = mI
cf:
	ge = 0
	if ge <= gd {
		goto cg
	}
	ey = g
	ez = Z
	eA = ge
	eB = 1233
as:
	a7 = 0
	cI = a7
	cJ = ey
	cK = a7
	cL = ez
	cM = eA
	cN = a7
	cO = a7
	cP = eB
	cQ = a7
	cR = a7
	goto ai
at:
	kN = 0
	q = g
	r = kN
	s = kN
	t = kM
	goto a
au:
	kM = 1233
	goto at
o:
	a6 = 0
	eM = a6
	eN = cD
	eO = cE
	eP = a6
	eQ = a6
	eR = cF
	bU = cG
	eS = a6
	eT = cH
	eU = a6
	eV = a6
	goto Q
ch:
	gC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gC {
		goto av
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gD
	if gD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
av:
	mU = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[143])))
	mV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mV)+76))
	if gF == 0 {
		goto ci
	}
	mW = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, c, gE, b9)
	a = m.M
	gG = mW
cj:
	gH = 0
	if gH <= gG {
		goto ck
	}
	q = g
	r = gH
	s = 0
	t = 1240
	goto a
cc:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[144])))
	T = Fn10011(m, mN)
	a = m.M
	if T != 0 {
		goto cl
	}
	kM = 1235
	goto at
cd:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cm
	}
	mD = m.G20
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, f9, mE)
	a = m.M
	if mF == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	ga = Fn10033(m, dA)
	a = m.M
	if ga == 0 {
		goto au
	}
	Z = ga
	goto ar
ce:
	mJ = m.Env.PyObject_SetAttr(m, c, gb, Z)
	a = m.M
	gd = mJ
	goto cf
cg:
	gf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gf {
		goto aw
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gg
	if gg != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gh + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	gi = 0
	ca = m.Env.PyObject_VectorcallMethod(m, mL, b+112, int32(-2147483646), gi)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto ax
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if ca != 0 {
		goto ch
	}
	q = g
	r = gi
	s = 0
	t = 1237
	goto a
cl:
	mO = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[138])))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gm == 0 {
		goto co
	}
	mQ = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, c, gl)
	a = m.M
	az = mQ
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = az
	if az != 0 {
		goto cq
	}
	gn = 0
	cD = g
	cE = gn
	cF = 1235
	cG = T
	cH = gn
	goto o
co:
	mR = m.Env.PyObject_GetAttr(m, c, gl)
	a = m.M
	az = mR
	goto cp
cq:
	mS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mT = m.G32
	if mS == mT {
		goto cr
	}
	gt = b + 116
	dD = 0
	gu = -2147483647
	bp = T
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	bq = Fn10014(m, bp, gt, gu, 0)
	a = m.M
	Fn9997(m, dD)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ay:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gy {
		goto az
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gz
	if gz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
az:
	cb = 1235
	if bq == 0 {
		a8 = g
		a9 = gx
		ba = cb
		goto f
	}
	aR = 0
	Fn10067(m, bq, aR, aR, aR)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gA {
		a8 = g
		a9 = aR
		ba = cb
		goto f
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gB
	if gB != 0 {
		a8 = g
		a9 = aR
		ba = cb
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	q = g
	r = aR
	s = 0
	t = cb
	goto a
cr:
	dB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gp {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gp + 1
ct:
	gq = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gq {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gq + 1
cu:
	gr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gr {
		goto aA
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gs
	if gs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	gt = b + 112
	dD = dC
	gu = 2
	bp = dB
	goto cs
ci:
	mX = m.Env.PyObject_SetAttr(m, c, gE, b9)
	a = m.M
	gG = mX
	goto cj
ck:
	mY = m.G26
	if g == mY {
		goto aB
	}
	mZ = m.G14
	if g == mZ {
		goto aB
	}
	m0 = m.G5
	if g != m0 {
		goto cv
	}
aB:
	m1 = m.G26
	gK = base.B2i32(g == m1)
cw:
	if gK == 0 {
		goto cx
	}
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gL {
		d = g
		goto cy
	}
	gM = gL + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = gM
	gP = g
	dF = gM
cz:
	if 1073741823 < dF {
		goto aC
	}
	gQ = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gQ
	if gQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	d = gP
cy:
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gR {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gR + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cc = 0
	cd = m.Env.PyObject_VectorcallMethod(m, m7, b+112, int32(-2147483646), cc)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto aD
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	if gT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if cd != 0 {
		goto cB
	}
	q = d
	r = cc
	s = 0
	t = 1243
	goto a
cv:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cw
	}
	q = g
	r = gI
	s = 0
	t = 1242
	goto a
cx:
	m2 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[147])))
	gN = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < gN {
		gO = dE
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = gN + 1
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[147])))
	gO = m4
cC:
	m5 = *(*int32)(unsafe.Add(a, uint32(g)))
	gP = gO
	dF = m5
	goto cz
cB:
	gU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gU {
		goto aE
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gV
	if gV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aE:
	m8 = m.G1
	gW = 1245
	ce = m.Env.PyObject_Str(m, b9)
	a = m.M
	if ce == 0 {
		a8 = d
		a9 = cc
		ba = gW
		goto f
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[148])))
	na = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	nb = m.G33
	if na == nb {
		o = ce
		goto cD
	}
	gX = Fn10133(m, ce, m9)
	a = m.M
	if gX == 0 {
		a8 = d
		a9 = cc
		ba = gW
		goto f
	}
	o = gX
cD:
	nc = m.G1
	gY = 1245
	dG = 0
	cf = m.Env.PyObject_Str(m, d)
	a = m.M
	if cf == dG {
		ey = d
		ez = o
		eA = dG
		eB = gY
		goto as
	}
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[148])))
	ne = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	nf = m.G33
	if ne == nf {
		F = cf
		goto cE
	}
	gZ = Fn10133(m, cf, nd)
	a = m.M
	if gZ == 0 {
		ey = d
		ez = o
		eA = dG
		eB = gY
		goto as
	}
	F = gZ
cE:
	ng = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[149])))
	nh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if g1 == 0 {
		goto cF
	}
	ni = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, c, g0)
	a = m.M
	aA = ni
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aA
	cg = 0
	dH = 1245
	if aA == cg {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	nk = m.G1
	ch = m.Env.PyObject_Str(m, aA)
	a = m.M
	if ch == 0 {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[148])))
	nm = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	nn = m.G33
	if nm == nn {
		aa = ch
		goto cH
	}
	g2 = Fn10133(m, ch, nl)
	a = m.M
	if g2 == 0 {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	aa = g2
cH:
	g3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g3 {
		goto aF
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g4
	if g4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	no = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	g6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	g7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	np = *(*int32)(unsafe.Add(a, uint32(o)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ci = 2
	dI = 25
	dJ = 31
	dK = 7
	g8 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	f = Fn10134(m, b+112, 5, np+nq+nr+ci, g7<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g7)>>(uint(ci)%32))&dK|(g6<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g6)>>(uint(ci)%32))&dK)|(g8<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g8)>>(uint(ci)%32))&dK))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	if f != 0 {
		goto cI
	}
	dL = 0
	ap = aa
	aq = d
	ar = o
	as = dL
	at = dL
	au = 1245
	av = F
	aw = dL
	goto g
cF:
	nj = m.Env.PyObject_GetAttr(m, c, g0)
	a = m.M
	aA = nj
	goto cG
cI:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g9 {
		goto aG
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ha
	if ha != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	hb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	hd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hd {
		goto aI
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = he
	if he != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
	if cj == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	br = m.Env.PyObject_VectorcallMethod(m, nt, b+188, int32(-2147483646), int32(0))
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto aK
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	if br == 0 {
		ck = 0
		ap = c
		aq = d
		ar = ck
		as = f
		at = ck
		au = 1247
		av = ck
		aw = ck
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	bs = m.Env.PyObject_VectorcallMethod(m, nv, b+188, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bs
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hh {
		goto aL
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hi
	if hi != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	hj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hj {
		goto aM
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hk
	if hk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aM:
	hl = 0
	if bs == 0 {
		q = d
		r = f
		s = hl
		t = 1247
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hm {
		goto aN
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hn
	if hn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aN:
	nw = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[153])))
	nx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if hp == 0 {
		goto cJ
	}
	ny = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, c, ho)
	a = m.M
	p = ny
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	hq = 1249
	if p == 0 {
		q = d
		r = f
		s = hl
		t = hq
		goto a
	}
	nA = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[154])))
	if p != hr {
		goto cL
	}
	bt = 1
p:
	hv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hv {
		goto aO
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hw
	if hw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ab
	if bt == ab {
		a0 = ab
		a1 = ab
		a2 = ab
		a3 = ab
		a4 = ab
		a5 = ab
		goto q
	}
	nG = m.G26
	if Q == nG {
		goto aP
	}
	nH = m.G14
	if Q == nH {
		goto aP
	}
	nI = m.G5
	if Q != nI {
		goto cM
	}
aP:
	nJ = m.G26
	hz = base.B2i32(Q == nJ)
cN:
	aS = 0
	if hz != 0 {
		ah = aS
		ai = aS
		aj = aS
		ak = aS
		al = aS
		am = aS
		goto cO
	}
	nK = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[155])))
	hA = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hA {
		ac = dM
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hA + 1
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[155])))
	ac = nM
cP:
	hB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hB {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hB + 1
cQ:
	hC = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	hD = 0
	S = m.Env.PyObject_VectorcallMethod(m, nO, b+188, int32(-2147483646), hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = S
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hE {
		goto aQ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	if hF != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	hG = 1268
	if S == 0 {
		an = hD
		ao = hG
		goto d
	}
	nP = m.G26
	if S == nP {
		goto aR
	}
	nQ = m.G14
	if S == nQ {
		goto aR
	}
	nR = m.G5
	if S != nR {
		goto cR
	}
aR:
	nS = m.G26
	hJ = base.B2i32(S == nS)
cS:
	hK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hK {
		goto aS
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hL
	if hL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aS:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hM
	if hJ != 0 {
		goto cT
	}
	j = hM
	e = ac
cU:
	oj = m.G26
	if e == oj {
		goto aT
	}
	ok = m.G14
	if e == ok {
		goto aT
	}
	ol = m.G5
	if e != ol {
		goto cV
	}
aT:
	om = m.G26
	iz = base.B2i32(e == om)
cW:
	if iz == 0 {
		goto cX
	}
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10025(m, bx, b+208, b+204, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	iA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iA {
		d5 = e
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iA + 1
	on = *(*int32)(unsafe.Add(a, uint32(b)+212))
	d5 = on
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d5
	iB = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[159])))
	iC = 0
	d6 = m.Env.PyObject_VectorcallMethod(m, op, b+188, int32(-2147483646), iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d6
	Fn9997(m, d5)
	a = m.M
	if d6 == iC {
		goto cZ
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cs
	oq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn9997(m, oq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cs
	or = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9997(m, or)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cs
	os = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9997(m, os)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cs
	ae = d6
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iM {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iM + 1
c1:
	d8 = 1276
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[160])))
	af = Fn10011(m, oK)
	a = m.M
	if af == 0 {
		ew = ae
		ex = d8
		goto R
	}
	oL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	oM = m.G32
	if oL == oM {
		goto c2
	}
	by = af
	iR = b + 192
	eb = 0
	iS = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eb
	aW = Fn10014(m, by, iR, iS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aW
	Fn9997(m, eb)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iT {
		goto aU
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iU
	if iU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aU:
	if aW == 0 {
		ew = ae
		ex = d8
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aW
	iV = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, oO, b+188, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bz
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		goto aV
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iX
	if iX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iY {
		goto aW
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iZ
	if iZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aW:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	if bz == ec {
		H = j
		I = d
		J = ae
		K = f
		L = e
		N = d8
		O = ec
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if i0 <= 1073741823 {
		goto c4
	}
	ed = 0
	aC = ae
	aD = ed
	aE = b + 216
	aF = ed
	aG = ed
h:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	ah = j
	ai = aC
	aj = aD
	ak = e
	al = aF
	am = aG
cO:
	p2 = m.G26
	if P == p2 {
		goto aX
	}
	p3 = m.G14
	if P == p3 {
		goto aX
	}
	p4 = m.G5
	if P != p4 {
		goto c5
	}
aX:
	p5 = m.G26
	kx = base.B2i32(P == p5)
c6:
	if kx != 0 {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	p6 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[162])))
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(p7)+72))
	if kz == 0 {
		goto c7
	}
	p8 = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, c, ky)
	a = m.M
	aH = p8
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aH
	kA = 1311
	if aH == 0 {
		u = ah
		v = d
		w = ai
		x = f
		y = aj
		z = ak
		A = kA
		B = al
		C = am
		goto b
	}
	et = 0
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[163])))
	cC = Fn10068(m, aH, qb, et)
	a = m.M
	if cC == et {
		bc = ah
		bd = d
		be = ai
		bf = f
		bg = aj
		bh = ak
		bV = kA
		bi = al
		ax = et
		bj = am
		goto l
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kB {
		goto aY
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kC
	if kC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	kD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kD {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kE
	if kE != 0 {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	a0 = ah
	a1 = ai
	a2 = aj
	a3 = ak
	a4 = al
	a5 = am
q:
	kF = m.G5
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < kG {
		bW = a0
		bX = kF
		bY = d
		bZ = a1
		b0 = f
		b1 = a2
		b2 = a3
		b3 = a4
		b4 = a5
		goto af
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = kG + 1
	bW = a0
	bX = kH
	bY = d
	bZ = a1
	b0 = f
	b1 = a2
	b2 = a3
	b3 = a4
	b4 = a5
	goto af
cJ:
	nz = m.Env.PyObject_GetAttr(m, c, ho)
	a = m.M
	p = nz
	goto cK
cL:
	hs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nB = m.G27
	if hs != nB {
		goto c9
	}
	nC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nC&-6 != 8 {
		bt = 0
		goto p
	}
	nF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = base.B2i32(nF == 11)
	goto p
c9:
	nD = m.G25
	if hs == nD {
		qn = *(*float64)(unsafe.Add(a, uint32(p)+8))
		bt = base.F64_eq(qn, float64(11))
		goto p
	}
	ht = 0
	nE = m.Env.PyObject_RichCompare(m, p, hr, int32(2))
	a = m.M
	hu = Fn10150(m, nE)
	a = m.M
	if hu < ht {
		q = d
		r = f
		s = ht
		t = hq
		goto a
	}
	bt = hu
	goto p
d:
	kL = 0
	H = an
	I = d
	J = kL
	K = f
	L = ac
	N = ao
	O = kL
	goto c
i:
	kJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kJ {
		goto aZ
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kK
	if kK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aZ:
	qc = Fn10034(m)
	a = m.M
	if qc != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	qd = m.G1
	qe = m.G34
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, qd+55638, b+64)
	a = m.M
da:
	eE = cp
	eF = d
	eG = bK
	eH = f
	eI = ac
	eJ = 1269
	eK = bL
	goto al
R:
	H = j
	I = d
	J = ew
	K = f
	L = e
	N = ex
	O = 0
	goto c
a0:
	bc = j
	bd = d
	be = 0
	bf = f
	bg = U
	bh = e
	bV = 1294
	bi = h
	ax = kI
	bj = k
	goto l
S:
	u = j
	v = d
	w = eu
	x = f
	y = W
	z = e
	A = ev
	B = h
	C = k
	goto b
a1:
	eu = 0
	ev = 1300
	goto S
cM:
	hx = 0
	hy = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if hx <= hy {
		hz = hy
		goto cN
	}
	q = d
	r = f
	s = hx
	t = 1252
	goto a
cR:
	hH = 0
	hI = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if hI < hH {
		an = hH
		ao = hG
		goto d
	}
	hJ = hI
	goto cS
cT:
	aT = 1269
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[164])))
	ad = Fn10011(m, nU)
	a = m.M
	if ad == 0 {
		an = 0
		ao = aT
		goto d
	}
	nV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	nW = m.G32
	if nV == nW {
		goto db
	}
	bu = ad
	dP = 0
	hR = b + 192
	hS = -2147483647
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dP
	i = Fn10014(m, bu, hR, hS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	Fn9997(m, dP)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a2:
	cl = 0
	if i == cl {
		an = cl
		ao = aT
		goto d
	}
	hV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nX = m.G13
	if hV == nX {
		goto dd
	}
	nY = m.G11
	if hV != nY {
		goto de
	}
	hW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hW != 5 {
		bv = hW
		goto a3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hY {
		dR = hX
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hY + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dR = nZ
df:
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hZ {
		dT = dR
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = hZ + 1
	n0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dT = n0
dg:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < h0 {
		dV = dT
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = h0 + 1
	n1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dV = n1
dh:
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < h1 {
		h2 = dV
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = h1 + 1
	n2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h2 = n2
di:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(h2)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < h3 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = h3 + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dX
	d1 = dQ
	d2 = dU
	d3 = dS
a4:
	ic = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ic {
		goto a5
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = id
	if id != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	cq = d1
	cr = d2
	io = d3
dk:
	ip = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ip {
		goto a6
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iq
	if iq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a6:
	ir = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ir {
		goto a7
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = is
	if is != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a7:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	it = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < it {
		goto a8
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iu
	if iu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(b)+212))
	iv = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iv {
		goto a9
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = iw
	if iw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	j = oi
	e = io
	goto cU
db:
	dN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hN {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hN + 1
dl:
	hO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < hO {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = hO + 1
dm:
	hP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hP {
		goto ba
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hQ
	if hQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	bu = dN
	dP = dO
	hR = b + 188
	hS = 2
	goto dc
de:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n == 0 {
		an = cl
		ao = aT
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ie {
		goto bb
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ig
	if ig != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bb:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ih
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ob)+112))
	cp = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cp != 0 {
		goto dn
	}
	ii = 0
	bI = ii
	bJ = oa + 29060
	bK = ii
	bL = ih
	goto i
do:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h7 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = h7 + 1
dp:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h8 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h8 + 1
dq:
	co = *(*int32)(unsafe.Add(a, uint32(i)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h9 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = h9 + 1
dr:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dZ
	ia = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ia {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ia + 1
ds:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d0
	ib = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ib {
		d1 = cm
		d2 = co
		d3 = cn
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = ib + 1
	d1 = cm
	d2 = co
	d3 = cn
	goto a4
a3:
	if bv < 6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	n3 = m.G1
	n4 = m.G34
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, n3+106600, b+32)
	a = m.M
	an = cl
	ao = aT
	goto d
dd:
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h4 == 5 {
		goto do
	}
	bv = h4
	goto a3
dt:
	dY = 0
	if bv < dY {
		an = dY
		ao = aT
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	h5 = m.G1
	if bv == 1 {
		goto du
	}
	h6 = 29060
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h5 + h6
	n7 = m.G34
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, h5+55638, b+48)
	a = m.M
	an = dY
	ao = aT
	goto d
du:
	h6 = 107136
	goto dv
dn:
	oc = m.G1
	ij = 0
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aV == 0 {
		bI = 1
		bJ = oc + 107136
		bK = ij
		bL = 0
		goto i
	}
	od = m.G1
	bw = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bw == 0 {
		bI = 2
		bJ = od + 29060
		bK = ij
		bL = aV
		goto i
	}
	oe = m.G1
	ik = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ik == 0 {
		bI = 3
		bJ = oe + 29060
		bK = bw
		bL = aV
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ik
	of = m.G1
	il = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if il == 0 {
		bI = 4
		bJ = of + 29060
		bK = bw
		bL = aV
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = il
	og = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	oh = Fn10129(m, og, 5)
	a = m.M
	if !(0 <= oh) {
		ap = cp
		aq = d
		ar = bw
		as = f
		at = ac
		au = 1269
		av = aV
		aw = n
		goto g
	}
	im = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < im {
		goto bc
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = in
	if in != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bc:
	cq = cp
	cr = bw
	io = aV
	goto dk
cV:
	ix = 0
	iy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ix <= iy {
		iz = iy
		goto cW
	}
	H = j
	I = d
	J = ix
	K = f
	L = e
	N = 1271
	O = 0
	goto c
T:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	aC = en
	aD = eo
	aE = ep
	aF = eq
	aG = es
	goto h
cX:
	oP = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[165])))
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if i4 == 0 {
		goto dw
	}
	oR = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, c, i3)
	a = m.M
	G = oR
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = G
	i5 = 1278
	aX = 0
	if G == aX {
		ew = aX
		ex = i5
		goto R
	}
	oT = m.G26
	if G == oT {
		goto bd
	}
	oU = m.G14
	if G == oU {
		goto bd
	}
	oV = m.G5
	if G != oV {
		goto dy
	}
bd:
	oW = m.G26
	i8 = base.B2i32(G == oW)
dz:
	i9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i9 {
		goto be
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ja
	if ja != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
be:
	oX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if i8 == 0 {
		goto dA
	}
	oY = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[165])))
	if ct == 0 {
		goto dB
	}
	oZ = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, jb)
	a = m.M
	bA = oZ
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bA
	if bA != 0 {
		goto dD
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1279
	O = 0
	goto c
cZ:
	ot = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn9997(m, ot)
	a = m.M
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d7
	ou = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn9997(m, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d7
	ov = m.G51
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = Fn10028(m, bx, ow)
	a = m.M
	if ox != 0 {
		goto dE
	}
	iJ = 1273
dF:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10029(m, bx, oA, oB, oC)
	a = m.M
	iK = 0
	H = j
	I = d
	J = iK
	K = f
	L = e
	N = iJ
	O = iK
	goto c
dG:
	oD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn9997(m, oD)
	a = m.M
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iL
	oE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn9997(m, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn9997(m, oF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iL
	oG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10029(m, bx, oG, oH, oI)
	a = m.M
	ae = iG
	goto c0
dE:
	iD = m.G1
	Fn10030(m, iD+8045, 1273, iD+1036)
	a = m.M
	Fn10132(m, bx, b+220, b+212, b+216)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iE {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iE + 1
dH:
	iF = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	iG = m.Env.PyObject_VectorcallMethod(m, oz, b+188, int32(-2147483646), int32(0))
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iH {
		goto bf
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iI
	if iI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bf:
	if iG != 0 {
		goto dG
	}
	iJ = 1275
	goto dF
c2:
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iN {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = iN + 1
dI:
	iO = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iO {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iO + 1
dJ:
	iP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iP {
		goto bg
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iQ
	if iQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bg:
	by = d9
	iR = b + 188
	eb = ea
	iS = 2
	goto c3
c4:
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = i1
	i2 = b + 216
	aB = 0
	if i1 == aB {
		en = ae
		eo = aB
		ep = i2
		eq = aB
		er = bz
		es = aB
		goto T
	}
	aC = ae
	aD = aB
	aE = i2
	aF = aB
	aG = aB
	goto h
dw:
	oS = m.Env.PyObject_GetAttr(m, c, i3)
	a = m.M
	G = oS
	goto dx
dy:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto dz
	}
	H = j
	I = d
	J = 0
	K = f
	L = e
	N = i5
	O = i6
	goto c
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	bC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10025(m, bC, b+200, b+204, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	jh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jh {
		ee = h
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jh + 1
	pc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ee = pc
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ee
	ji = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[159])))
	jj = 0
	pf = m.Env.PyObject_VectorcallMethod(m, pe, b+188, int32(-2147483646), jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pf
	Fn9997(m, ee)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if jk == jj {
		goto dL
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	pg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9997(m, pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cw
	ph = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9997(m, ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cw
	pi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn9997(m, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cw
	aY = jk
dM:
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < js {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = js + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aY
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	jt = 0
	U = m.Env.PyObject_VectorcallMethod(m, pz, b+188, int32(-2147483646), jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = U
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ju {
		goto bi
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jv
	if jv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if U != 0 {
		goto dO
	}
	u = j
	v = d
	w = jt
	x = f
	y = aY
	z = e
	A = 1292
	B = h
	C = k
	goto b
dA:
	o5 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[168])))
	if ct == 0 {
		goto dP
	}
	o6 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, je)
	a = m.M
	bB = o6
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bB
	if bB != 0 {
		goto dR
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1282
	O = 0
	goto c
dB:
	o0 = m.Env.PyObject_GetAttr(m, c, jb)
	a = m.M
	bA = o0
	goto dC
dD:
	o1 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[169])))
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if jd == 0 {
		goto dS
	}
	o3 = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, c, jc)
	a = m.M
	cu = o3
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cu
	if cu != 0 {
		h = bA
		k = cu
		goto bh
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1280
	O = bA
	goto c
dS:
	o4 = m.Env.PyObject_GetAttr(m, c, jc)
	a = m.M
	cu = o4
	goto dT
dP:
	o7 = m.Env.PyObject_GetAttr(m, c, je)
	a = m.M
	bB = o7
	goto dQ
dR:
	o8 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[170])))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if jg == 0 {
		goto dU
	}
	pa = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, c, jf)
	a = m.M
	cv = pa
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cv
	if cv != 0 {
		h = bB
		k = cv
		goto bh
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1283
	O = bB
	goto c
dU:
	pb = m.Env.PyObject_GetAttr(m, c, jf)
	a = m.M
	cv = pb
	goto dV
dL:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn9997(m, pj)
	a = m.M
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ef
	pk = m.G51
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = Fn10028(m, bC, pl)
	a = m.M
	if pm != 0 {
		goto dW
	}
	jr = 1286
dX:
	pp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	pr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn10029(m, bC, pp, pq, pr)
	a = m.M
	u = j
	v = d
	w = ef
	x = f
	y = 0
	z = e
	A = jr
	B = h
	C = k
	goto b
dY:
	ps = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn9997(m, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	pt = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn9997(m, pt)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn9997(m, pu)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pw = *(*int32)(unsafe.Add(a, uint32(b)+204))
	px = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn10029(m, bC, pv, pw, px)
	a = m.M
	aY = jo
	goto dM
dW:
	jl = m.G1
	Fn10030(m, jl+8045, 1286, jl+1036)
	a = m.M
	Fn10132(m, bC, b+216, b+220, b+212)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jm {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jm + 1
dZ:
	jn = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	jo = m.Env.PyObject_VectorcallMethod(m, po, b+188, int32(-2147483646), int32(0))
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jp {
		goto bj
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jq
	if jq != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bj:
	if jo != 0 {
		goto dY
	}
	jr = 1288
	goto dX
dO:
	jw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jw {
		goto bk
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jx
	if jx != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bk:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cx
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[171])))
	jy = m.Env.PySequence_Contains(m, h, pB)
	a = m.M
	if !(cx <= jy) {
		u = j
		v = d
		w = cx
		x = f
		y = U
		z = e
		A = 1293
		B = h
		C = k
		goto b
	}
	if jy == 1 {
		goto d0
	}
	l = U
U:
	pG = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[172])))
	pH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(pH)+72))
	if jL == 0 {
		goto d1
	}
	pI = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, c, jK)
	a = m.M
	cz = pI
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cz
	jM = 1296
	if cz == 0 {
		u = j
		v = d
		w = cx
		x = f
		y = l
		z = e
		A = jM
		B = h
		C = k
		goto b
	}
	jN = 0
	jO = Fn10144(m, k, cz)
	a = m.M
	if jO < jN {
		u = j
		v = d
		w = jN
		x = f
		y = l
		z = e
		A = jM
		B = h
		C = k
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+212))
	jP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jP {
		goto bl
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jQ
	if jQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bl:
	if jO == 0 {
		goto d3
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jR {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jR + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	jS = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	jT = 0
	bF = m.Env.PyObject_VectorcallMethod(m, pL, b+188, int32(-2147483645), jT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bF
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jU {
		goto bm
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jV
	if jV != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if bF != 0 {
		goto d5
	}
	u = j
	v = d
	w = jT
	x = f
	y = l
	z = e
	A = 1297
	B = h
	C = k
	goto b
d0:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eg
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[160])))
	V = Fn10011(m, pD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	if V == eg {
		kI = eg
		goto a0
	}
	pE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pF = m.G32
	if pE == pF {
		goto d6
	}
	jD = b + 192
	bD = V
	ei = 0
	jE = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ei
	jF = 0
	bE = Fn10014(m, bD, jD, jE, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bE
	Fn9997(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jG {
		goto bn
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jH
	if jH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bn:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ej
	if bE == ej {
		kI = ej
		goto a0
	}
	jI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jI {
		l = bE
		goto U
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jJ
	if jJ != 0 {
		l = bE
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	l = bE
	goto U
d6:
	cy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jz {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = jz + 1
d8:
	jA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jA {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = jA + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cy
	jB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jB {
		goto bo
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jC
	if jC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bo:
	jD = b + 188
	bD = cy
	ei = eh
	jE = 2
	goto d7
d1:
	pJ = m.Env.PyObject_GetAttr(m, c, jK)
	a = m.M
	cz = pJ
	goto d2
d3:
	jZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jZ {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = jZ + 1
ea:
	j0 = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	j1 = 0
	W = m.Env.PyObject_VectorcallMethod(m, pN, b+188, int32(-2147483646), j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = W
	j2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j2 {
		goto bp
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = j3
	if j3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if W != 0 {
		goto eb
	}
	u = j
	v = d
	w = j1
	x = f
	y = l
	z = e
	A = 1299
	B = h
	C = k
	goto b
d5:
	jW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if !(jW <= 1073741823) {
		aC = 0
		aD = l
		aE = b + 212
		aF = h
		aG = k
		goto h
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jX
	jY = b + 212
	el = 0
	if jX == el {
		en = el
		eo = l
		ep = jY
		eq = h
		er = bF
		es = k
		goto T
	}
	aC = el
	aD = l
	aE = jY
	aF = h
	aG = k
	goto h
eb:
	j4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j4 {
		goto bq
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = j5
	if j5 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j6 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j6 + 1
ec:
	pO = m.G1
	cA = m.Env.PyObject_Str(m, W)
	a = m.M
	if cA == 0 {
		j7 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+220)) = j7
		u = j
		v = d
		w = j7
		x = f
		y = W
		z = e
		A = 1300
		B = h
		C = k
		goto b
	}
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[148])))
	pQ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	pR = m.G33
	if pQ != pR {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cA
ee:
	pS = m.G1
	j9 = 1300
	em = 0
	cB = m.Env.PyObject_Str(m, k)
	a = m.M
	if cB == em {
		eu = em
		ev = j9
		goto S
	}
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[148])))
	pU = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	pV = m.G33
	if pU == pV {
		ag = cB
		goto ef
	}
	ka = Fn10133(m, cB, pT)
	a = m.M
	if ka == 0 {
		eu = em
		ev = j9
		goto S
	}
	ag = ka
ef:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aZ
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pX
	kb = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	pY = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	pZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	kd = 25
	ke = 31
	kf = 2
	kg = 7
	bG = Fn10134(m, b+188, 3, pY+pZ+1, kc<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kc)>>(uint(kf)%32))&kg|(kb<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kb)>>(uint(kf)%32))&kg))
	a = m.M
	if bG != 0 {
		goto eg
	}
	kh = 0
	eM = j
	eN = d
	eO = kh
	eP = f
	eQ = e
	eR = 1300
	bU = ag
	eS = h
	eT = kh
	eU = k
	eV = W
	goto Q
ed:
	j8 = Fn10133(m, cA, pP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j8
	if j8 == 0 {
		goto a1
	}
	goto ee
eg:
	ki = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ki {
		goto br
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kj
	if kj != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kk {
		goto bs
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kl
	if kl != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bs:
	km = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = km
	kn = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	ko = 0
	bH = m.Env.PyObject_VectorcallMethod(m, p1, b+176, int32(-2147483645), ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bH
	Fn9997(m, km)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kp {
		goto bt
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = kq
	if kq != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bt:
	if bH == 0 {
		goto a1
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if !(kr <= 1073741823) {
		aC = 0
		aD = W
		aE = b + 212
		aF = h
		aG = k
		goto h
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ks
	kt = b + 212
	ku = 0
	if ks != 0 {
		aC = ku
		aD = W
		aE = kt
		aF = h
		aG = k
		goto h
	}
	en = ku
	eo = W
	ep = kt
	eq = h
	er = bH
	es = k
	goto T
c5:
	kv = 0
	kw = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if kv <= kw {
		kx = kw
		goto c6
	}
	bc = ah
	bd = d
	be = ai
	bf = f
	bg = aj
	bh = ak
	bV = 1310
	bi = al
	ax = kv
	bj = am
	goto l
c7:
	p9 = m.Env.PyObject_GetAttr(m, c, ky)
	a = m.M
	aH = p9
	goto c8
}
func Fn12335(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, iX, b, iY, cP, iZ, i0, i1, cQ, cR, bk, V, cS, cT, cU, cV int32
	var cW, cX, bW, i2, i3, i4, i5, bX, cY, bY, cZ, i6, bZ, i7, c0, b0 int32
	var i8, c1, b1, c2, c3, b2, c4, c5, b3, y, aW, c6, c7, b4, i9, ja int32
	var aA, bl, ao, jb, jc, c8, c9, jd, da, db, b5, aX, je, jf, b6, bm int32
	var b7, b8, bn, bo, b9, bp, ca, cb, jg, jh, dc, dd, bq, ji, br, de int32
	var df, jj, dg, dh, jk, O, di, jl, dj, jm, dk, jn, dl, jo, dm, jp int32
	var dn, jq, do, jr, dp, js, dq, dr, ds, cc, dt, jt, ju, jv, du, cd int32
	var jw, dv, z, jx, dw, jy, dx, jz, dy, jA, dz, jB, dA, jC, dB, jD int32
	var dC, jE, dD, jF, dE, jG, dF, jH, dG, bs, jI, jJ, dH, aY, dI, dJ int32
	var dK, dL, jK, jL, dM, jM, jN, jO, jP, dN, ce, jQ, jR, jS, jT, dO int32
	var cf, jU, jV, dP, dQ, jW, jX, dR, jY, dS, jZ, dT, j0, dU, j1, dV int32
	var j2, dW, dX, j3, cg, j4, j5, W, dY, dZ, j6, j7, j8, d0, d1, d2 int32
	var d3, j9, d4, ka, X, kb, d5, aB, d6, kc, kd, ke, d7, d8, ch, d9 int32
	var ea, aZ, eb, kf, kg, aC, kh, ki, aD, ec, kj, kk, kl, ci, cj, km int32
	var kn, ko, ed, ee, ef, eg, bt, kp, kq, kr, bu, ks, kt, ku, kv, eh int32
	var kw, kx, ky, kz, ei, kA, kB, kC, kD, kE, ej, kF, kG, aE, a0, ek int32
	var a1, el, kH, kI, kJ, em, en, kK, kL, Y, ck, kM, eo, kN, ep, kO int32
	var kP, ap, eq, er, kQ, kR, Z, es, kS, et, kT, eu, kU, kV, aq, ev int32
	var ew, aF, ex, ey, ez, eA, eB, kW, kX, aa, kY, eC, kZ, eD, k0, k1 int32
	var ar, eE, eF, aG, eG, eH, eI, eJ, eK, eL, eM, eN, k2, k3, k4, eO int32
	var eP, eQ, k5, k6, k7, aH, eR, eS, eT, k8, k9, la, eU, eV, eW, lb int32
	var lc, ld, aI, eX, eY, eZ, le, lf, lg, e0, e1, e2, lh, li, lj, aJ int32
	var e3, e4, lk, ll, lm, e5, e6, ln, lo, e7, v, e8, e9, P, bv, bw int32
	var cl, fa, fb, as, cm, fc, lp, lq, n, fd, lr, ls, fe, ff, a2, lt int32
	var lu, lv, lw, ab, lx, ly, lz, lA, fg, lB, lC, fh, fi, fj, fk, a3 int32
	var lD, lE, lF, lG, ac, lH, lI, lJ, lK, fl, lL, lM, fm, fn, fo, fp int32
	var lN, lO, at, lP, fq, fr, fs, lQ, lR, lS, ft, fu, fv, fw, fx, fy int32
	var fz, fA, cn, A, lT, lU, aK, fB, fC, lV, lW, lX, fD, fE, lY, lZ int32
	var aL, fF, l1, l2, l3, fG, fH, l4, l5, aM, fI, bx, l6, l7, l8, fJ int32
	var fK, a4, l9, aN, fL, fM, fN, fO, fP, ma, mb, mc, fQ, fR, fS, md int32
	var me, ad, mf, fT, mg, fU, mh, mi, au, fV, fW, mj, mk, aO, ml, mm int32
	var aP, fX, fY, fZ, f0, f1, f2, f3, mn, mo, mp, f4, f5, co, mq, mr int32
	var ae, ms, f6, mt, f7, mu, mv, av, j, by, f8, f9, ga, mw, mx, aQ int32
	var cp, my, mz, aR, gb, gc, gd, ge, cq, gf, mA, mB, mC, gg, gh, w int32
	var Q, gi, mD, gj, mE, gk, mF, gl, mG, gm, mH, gn, mI, gp, gq, mJ int32
	var mK, mL, gr, gs, mM, mN, mO, gt, gu, mP, mQ, mR, gv, gw, mS, mT int32
	var mU, gx, gy, mV, mW, mX, cr, gz, mY, mZ, m0, gA, gB, a5, m1, m2 int32
	var m3, m4, G, a6, m5, bz, m6, m7, gC, m8, m9, af, na, gD, nb, gE int32
	var nc, nd, bA, gF, gG, ne, nf, bB, gH, ng, nh, ni, gI, gJ, a7, nj int32
	var nk, nl, nm, B, cs, nn, bC, no, np, gK, nq, nr, ct, ns, nt, nu int32
	var ag, nv, gL, nw, gM, nx, ny, cu, gN, gO, nz, nA, cv, gP, nB, nC int32
	var nD, gQ, gR, bD, bE, nE, nF, o, nG, nH, nI, nJ, gS, gT, gU, aw int32
	var gV, nK, nL, H, a8, cw, I, gW, gX, nM, nN, nO, gY, gZ, cx, nP int32
	var nQ, ah, nR, g0, nS, g1, nT, nU, ax, g2, g3, nV, nW, aS, nX, nY int32
	var aT, g4, g5, g6, g7, g8, g9, bF, ha, nZ, n0, n1, hb, hc, bG, cy int32
	var n2, n3, n4, n5, a9, n6, n7, n8, n9, C, hd, oa, he, ob, oc, hf int32
	var od, oe, ai, of, hg, og, hh, oh, oi, bH, aU, hi, hj, hk, oj, hl int32
	var ok, ol, cz, om, on, bI, hm, oo, op, oq, hn, ho, ba, or, os, ot int32
	var ou, D, cA, ov, bJ, ow, ox, hp, oy, oz, aj, hq, oA, hr, oB, hs int32
	var oC, oD, bK, ht, hu, hv, hw, hx, oE, bL, oF, oG, cB, oH, oI, bM int32
	var hy, hz, oJ, oK, oL, hA, hB, oM, oN, R, ay, cC, hC, oO, oP, p int32
	var l, cD, oQ, hD, hE, oR, oS, J, k, hF, oT, oU, oV, oW, hG, oX int32
	var oY, oZ, o0, hH, o1, o2, o3, o4, hI, o5, o6, o7, o8, hJ, o9, pa int32
	var pb, pc, hK, pd, pe, pf, pg, cE, ph, pi, pj, pk, bb, pl, pm, pn int32
	var po, S, pp, bc, pq, pr, ps, hL, pt, pu, hM, hN, hO, hP, bd, be int32
	var pv, pw, px, py, x, pz, bN, pA, pB, hQ, pC, pD, ak, pE, hR, pF int32
	var hS, pG, pH, cF, hT, hU, pI, pJ, pK, pL, pM, hV, pN, pO, hW, hX int32
	var hY, hZ, h0, bf, pP, pQ, pR, pS, T, pT, pU, cG, h1, pV, pW, pX int32
	var h2, pY, pZ, h3, h4, h5, h6, p0, p1, az, p2, h7, h8, p3, p4, p5 int32
	var h9, ia, ib, ic, id, ie, ig, ih, aV, ii, ij, p6, p7, p8, ik, il int32
	var im, in, io, ip, cH, cI, iq, K, L, bg, bh, g, h, i, ir, is int32
	var it, N, cJ, cK, iu, iv, iw, ix, iy, iz, p9, qa, qb, cL, iA, iB int32
	var iC, q, E, F, iD, c, d, e, f, iE, bO, bP, bQ, bR, bS, iF int32
	var iG, r, s, t, u, bT, iH, iI, al, bi, am, bj, bU, iJ, iK, iL int32
	var iM, iN, iO, qc, iP, qd, qe, cM, iQ, bV, qf, iR, iS, qg, qh, qi int32
	var qj, U, qk, ql, iT, cN, cO int32
	var iU, iV, iW float64
	_, _, _, _, _, _, _, _, _, _, _, _ = i6, lx, lH, lP, m5, nn, oa, ov, pp, pz, pT, p2
	an = 0
	iX = m.G0
	b = iX - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	iY = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[174])))
	if cP == an {
		goto aW
	}
	if cP == l0 {
		cN = b
		cO = an
		goto s
	}
	iZ = m.G1
	i0 = m.G6
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	m.Env.PyErr_SetString(m, i1, iZ+103561)
	a = m.M
	cN = b
	cO = -1
s:
	m.G0 = cN + 272
	return cO
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aX:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[174]))) = l0
	bk = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[175]))) = bk
	V = 1
	if bk == 0 {
		q = V
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cS + 1
aY:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[176]))) = cU
	if cU == 0 {
		q = V
		goto c
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[177]))) = cW
	if cW == 0 {
		q = V
		goto c
	}
	cX = 0
	bW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[174])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[176])))
	i4 = m.Env.PyObject_SetAttrString(m, i2, bW+88284, i3)
	a = m.M
	if i4 < cX {
		E = cX
		F = V
		goto d
	}
	i5 = m.G7
	bX = *(*int32)(unsafe.Add(a, uint32(i5)))
	if bX&-65536 == 51314688 {
		goto t
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bX)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY + 43524
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY + 57881
	cZ = b + 64
	i6 = m.Env.PyOS_snprintf(m, cZ, int32(200), bY+79303, b+cY)
	a = m.M
	bZ = 0
	i7 = m.Env.PyErr_WarnEx(m, bZ, cZ, int32(1))
	a = m.M
	if bZ <= i7 {
		goto t
	}
	c0 = 0
	c = bZ
	d = 1
	e = c0
	f = c0
a:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if iE == 0 {
		r = c
		s = d
		t = e
		u = f
		goto e
	}
	bO = c
	bP = d
	bQ = e
	bR = f
	bS = iE
aZ:
	iF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iF {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iG
	if iG != 0 {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	r = bO
	s = bP
	t = bQ
	u = bR
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bT == 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iH {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iI
	if iI != 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	al = r
	bi = s
	am = t
	bj = u
l:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bU == 0 {
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iJ {
		goto m
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iK
	if iK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
m:
	if al == 0 {
		goto n
	}
	iL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iL {
		goto n
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iM
	if iM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	if am == 0 {
		goto o
	}
	iN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iN {
		goto o
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iO
	if iO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	qc = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[174])))
	if iP == 0 {
		goto a0
	}
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[175])))
	if bj^1|base.B2i32(qe == 0) != 0 {
		bV = iP
		goto a1
	}
	cM = m.G1
	Fn12347(m, cM+43519, bi, cM+2383)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[174])))
	if iQ == 0 {
		U = b
		goto i
	}
	bV = iQ
a1:
	qf = m.G1
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[174]))) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iR {
		U = b
		goto i
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iS
	if iS != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	U = b
i:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[174])))
	if ql != 0 {
		goto a2
	}
	iT = -1
a3:
	cN = U
	cO = iT
	goto s
d:
	iD = 0
	c = E
	d = F
	e = iD
	f = iD
	goto a
c:
	E = 0
	F = q
	goto d
t:
	b0 = 0
	i8 = m.G1
	c1 = m.Env.PyTuple_New(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[178]))) = c1
	if c1 == b0 {
		E = b0
		F = V
		goto d
	}
	b1 = 0
	c2 = m.G1
	c3 = m.Env.PyBytes_FromStringAndSize(m, c2+107136, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[179]))) = c3
	if c3 == b1 {
		E = b1
		F = V
		goto d
	}
	b2 = 0
	c4 = m.G1
	c5 = m.Env.PyUnicode_FromStringAndSize(m, c4+107136, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[180]))) = c5
	if c5 == b2 {
		E = b2
		F = V
		goto d
	}
	b3 = 0
	y = m.Env.PyBytes_FromStringAndSize(m, b3, int32(4740))
	a = m.M
	if y == b3 {
		E = b3
		F = V
		goto d
	}
	aW = y + 16
	c6 = 0
	c7 = c6
	b4 = c6
a4:
	i9 = m.G1
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9+697184+b4))))
	aA = c7
	bl = ja | 65280
	ao = b4 + 1
a5:
	if bl&1 == 0 {
		goto a6
	}
	jb = m.G1
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+697184+ao))))
	*(*uint8)(unsafe.Add(a, uint32(aW+aA))) = uint8(jc)
	c8 = 1
	bn = aA + c8
	bo = ao + c8
a7:
	if 4740 <= uint32(bn) {
		goto a8
	}
	if bl&512 == 0 {
		c7 = bn
		b4 = bo
		goto a4
	}
	aA = bn
	bl = int32(uint32(bl) >> 1)
	ao = bo
	goto a5
a8:
	if bo != 3123 {
		goto a9
	}
	b9 = 0
	bp = b9
	ca = b9
	cb = b9
ba:
	jg = m.G1
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(jg+696496+bp))))
	dc = jh & 2047
	dd = 0
	bq = m.Env.PyUnicode_DecodeUTF8(m, aW+ca, dc, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	if bq == dd {
		br = bq
		goto u
	}
	if uint32(cb) < 44 {
		br = bq
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+64))
	br = ji
u:
	if br != 0 {
		goto bb
	}
	de = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < de {
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = df
	if df != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	E = 0
	F = 1
	goto d
a6:
	c9 = ao + 2
	jd = m.G1
	da = jd + 697184 + ao
	db = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	b5 = db & 255
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(da+1))))
	if db <= -1 {
		goto bc
	}
	b6 = c9
	bm = aX
	b7 = b5
w:
	b8 = bm + 3
	if b8 == 0 {
		goto bd
	}
	base.MemoryCopy(m, aW+aA, aW+(aA-(b7+bm))+-3, b8)
bd:
	bn = b8 + aA
	bo = b6
	goto a7
bc:
	if !(base.I32_extend8_s(aX) < 0) {
		b6 = c9
		bm = aX & 31
		b7 = aX<<2&384 + b5
		goto w
	}
	je = m.G1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je+697184+ao+2))))
	b6 = ao + 3
	bm = jf
	b7 = aX<<7&16256 + b5
	goto w
x:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	E = 0
	F = iC
	goto d
a9:
	p9 = m.G1
	qa = m.G6
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	m.Env.PyErr_SetString(m, qb, p9+77807)
	a = m.M
	cL = 1
	iA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iA {
		E = 0
		F = cL
		goto d
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iB
	if iB != 0 {
		E = 0
		F = cL
		goto d
	}
	iC = cL
	goto x
be:
	jk = m.G1
	O = aW + dg
	di = m.Env.PyBytes_FromStringAndSize(m, O, int32(684))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[181]))) = di
	if di == 0 {
		goto h
	}
	jl = m.G1
	dj = m.Env.PyBytes_FromStringAndSize(m, O+684, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[182]))) = dj
	if dj == 0 {
		goto h
	}
	jm = m.G1
	dk = m.Env.PyBytes_FromStringAndSize(m, O+705, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[183]))) = dk
	if dk == 0 {
		goto h
	}
	jn = m.G1
	dl = m.Env.PyBytes_FromStringAndSize(m, O+807, int32(384))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[184]))) = dl
	if dl == 0 {
		goto h
	}
	jo = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, O+1191, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[185]))) = dm
	if dm == 0 {
		goto h
	}
	jp = m.G1
	dn = m.Env.PyBytes_FromStringAndSize(m, O+1261, int32(406))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[186]))) = dn
	if dn == 0 {
		goto h
	}
	jq = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, O+1667, int32(132))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[187]))) = do
	if do == 0 {
		goto h
	}
	jr = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, O+1799, int32(82))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[188]))) = dp
	if dp == 0 {
		goto h
	}
	js = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, O+1881, int32(58))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[189]))) = dq
	if dq == 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dr {
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ds
	if ds != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	cc = 152
bf:
	dt = 1
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt+1031156+cc)))
	jv = m.Env.PyObject_Hash(m, ju)
	a = m.M
	if jv == -1 {
		q = dt
		goto c
	}
	du = cc + 4
	if du != 864 {
		cc = du
		goto bf
	}
	cd = 0
	jw = m.G1
	dv = m.Env.PyLong_FromLong(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[190]))) = dv
	if dv == cd {
		E = cd
		F = dt
		goto d
	}
	z = 1
	jx = m.G1
	dw = m.Env.PyLong_FromLong(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[191]))) = dw
	if dw == 0 {
		q = z
		goto c
	}
	jy = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[192]))) = dx
	if dx == 0 {
		q = z
		goto c
	}
	jz = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[193]))) = dy
	if dy == 0 {
		q = z
		goto c
	}
	jA = m.G1
	dz = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[194]))) = dz
	if dz == 0 {
		q = z
		goto c
	}
	jB = m.G1
	dA = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[195]))) = dA
	if dA == 0 {
		q = z
		goto c
	}
	jC = m.G1
	dB = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[196]))) = dB
	if dB == 0 {
		q = z
		goto c
	}
	jD = m.G1
	dC = m.Env.PyLong_FromLong(m, int32(55296))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[197]))) = dC
	if dC == 0 {
		q = z
		goto c
	}
	jE = m.G1
	dD = m.Env.PyLong_FromLong(m, int32(56319))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[198]))) = dD
	if dD == 0 {
		q = z
		goto c
	}
	jF = m.G1
	dE = m.Env.PyLong_FromLong(m, int32(56320))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[199]))) = dE
	if dE == 0 {
		q = z
		goto c
	}
	jG = m.G1
	dF = m.Env.PyLong_FromLong(m, int32(57343))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[200]))) = dF
	if dF == 0 {
		q = z
		goto c
	}
	jH = m.G1
	dG = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[201]))) = dG
	if dG == 0 {
		q = z
		goto c
	}
	bs = 0
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI != 0 {
		N = bs
		goto f
	}
	jJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jJ
	dH = 1
	aY = m.Env.PyTuple_Pack(m, dH, b)
	a = m.M
	if aY == 0 {
		goto bg
	}
	dI = m.G1
	dJ = Fn12336(m, 0, dI+903840, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[202]))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dK {
		dM = dJ
		goto bh
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dL
	if dL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bi:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[202])))
	dM = jL
bh:
	if dM != 0 {
		goto bj
	}
bg:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		cJ = bs
		cK = dH
		goto p
	}
bj:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN != 0 {
		N = bs
		goto f
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[203])))
	if jP == 0 {
		goto z
	}
	dN = 0
	ce = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[174])))
	jR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[204])))
	jS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[205])))
	jT = m.Env.PyObject_SetAttr(m, jQ, jR, jS)
	a = m.M
	if dN <= jT {
		goto z
	}
	dO = 1
	c = 0
	d = dO
	e = dN
	f = dO
	goto a
bb:
	jj = m.G1
	*(*int32)(unsafe.Add(a, uint32(jj+1031156+bp+152))) = br
	dg = ca + dc
	dh = cb + 1
	if dh != 169 {
		bp = bp + 4
		ca = dg
		cb = dh
		goto ba
	}
	goto be
h:
	iu = 1
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		iy = 0
		goto bk
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	ix = 0
	if iw == ix {
		iC = iu
		goto x
	}
	iy = ix
bk:
	iz = 0
	c = iz
	d = iu
	e = iy
	f = iz
	goto a
p:
	c = cJ
	d = cK
	e = 0
	f = 1
	goto a
f:
	cJ = N
	cK = 1
	goto p
z:
	cf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cf == 0 {
		N = bs
		goto f
	}
	jU = m.G1
	jV = m.Env.PyDict_GetItemString(m, cf, jU+43524)
	a = m.M
	if jV != 0 {
		goto bl
	}
	dP = 0
	dQ = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[174])))
	jX = m.Env.PyDict_SetItemString(m, cf, dQ+43524, jW)
	a = m.M
	if jX < dP {
		N = dP
		goto f
	}
bl:
	dR = 0
	jY = Fn12337(m)
	a = m.M
	if jY < dR {
		N = dR
		goto f
	}
	dS = 0
	jZ = Fn12338(m)
	a = m.M
	if jZ < dS {
		N = dS
		goto f
	}
	dT = 0
	j0 = Fn12339(m)
	a = m.M
	if j0 < dT {
		N = dT
		goto f
	}
	dU = 0
	j1 = Fn12340(m)
	a = m.M
	if j1 < dU {
		N = dU
		goto f
	}
	dV = 0
	j2 = Fn12341(m)
	a = m.M
	if j2 < dV {
		N = dV
		goto f
	}
	dW = 0
	dX = 1
	j3 = Fn12342(m)
	a = m.M
	if !(dW <= j3) {
		c = dW
		d = 1
		e = 0
		f = dX
		goto a
	}
	cg = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[206])))
	W = Fn12343(m, j5, cg, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	if W != 0 {
		goto bm
	}
	g = cg
	h = 3
	i = dX
b:
	c = g
	d = h
	e = 0
	f = i
	goto a
A:
	bO = 0
	bP = ir
	bQ = is
	bR = 1
	bS = it
	goto aZ
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	dY = 0
	dZ = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[175])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[206])))
	j8 = m.Env.PyDict_SetItem(m, j6, j7, W)
	a = m.M
	if !(dY <= j8) {
		ir = 3
		is = dY
		it = W
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d0 {
		goto B
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d1
	if d1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j9
	d4 = 1
	ka = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[208])))
	X = Fn12343(m, ka, b+64, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	if X == 0 {
		g = d2
		h = 5
		i = d4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	kb = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[207])))
	aB = Fn12344(m, X, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if aB == 0 {
		ir = 5
		is = 0
		it = X
		goto A
	}
	d6 = 0
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[175])))
	ke = m.Env.PyDict_SetItem(m, kd, d5, aB)
	a = m.M
	if !(d6 <= ke) {
		g = d6
		h = 5
		i = 1
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto C
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		goto D
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn12345(m, aZ, b+60, b+48, b+44)
	a = m.M
	eb = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[210])))
	aC = Fn12343(m, kg, b+64, 1)
	a = m.M
	if aC == 0 {
		ci = ch
		goto E
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[209])))
	aD = Fn12344(m, aC, ki)
	a = m.M
	if aD == 0 {
		ci = ch
		goto E
	}
	ec = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[175])))
	kk = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[211])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, aD)
	a = m.M
	if 0 <= kl {
		goto bn
	}
	ci = aD
E:
	Fn12334(m, aC)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	Fn12334(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	km = m.G3
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = Fn12346(m, aZ, kn)
	a = m.M
	if ko != 0 {
		goto bo
	}
	eh = 7
bp:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12349(m, aZ, kw, kx, ky)
	a = m.M
	g = cj
	h = eh
	i = 1
	goto b
F:
	ej = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kG
	aE = Fn12350(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	a0 = 1
	ek = 11
	if aE == 0 {
		bg = ek
		bh = a0
		goto k
	}
	a1 = 0
	el = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[175])))
	kI = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[214])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aE)
	a = m.M
	if kJ < a1 {
		g = a1
		h = ek
		i = a0
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < em {
		goto G
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = en
	if en != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[206])))
	Y = Fn12351(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	ck = 13
	if Y == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	kM = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[215])))
	kN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if ep == 0 {
		goto bq
	}
	kO = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, Y, eo)
	a = m.M
	ap = kO
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	if ap == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eq {
		goto H
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = er
	if er != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[206])))
	Z = Fn12351(m, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	es = 0
	if Z == es {
		c = a1
		d = ck
		e = es
		f = a0
		goto a
	}
	kS = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[216])))
	kT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if eu == 0 {
		goto bs
	}
	kU = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, Z, et)
	a = m.M
	aq = kU
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	if aq == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	aF = Fn12352(m, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	if aF == 0 {
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ex {
		goto L
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ey
	if ey != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
L:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto M
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[206])))
	aa = Fn12351(m, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if aa == 0 {
		iq = ez
		goto N
	}
	kY = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[217])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if eD == 0 {
		goto bu
	}
	k0 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, aa, eC)
	a = m.M
	ar = k0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	if ar == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eE {
		goto O
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eF
	if eF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	aG = Fn12352(m, aF, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	if aG == 0 {
		goto I
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eG {
		goto P
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eH
	if eH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Q:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = 1
	eN = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[175])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[218])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aG)
	a = m.M
	if eL <= k4 {
		goto bw
	}
	g = eI
	h = 13
	i = eM
	goto b
bx:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12334(m, kz)
	a = m.M
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	kA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12334(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	kB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn12334(m, kB)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12349(m, aZ, kC, kD, kE)
	a = m.M
	goto F
bo:
	bu = m.G1
	Fn12347(m, bu+43524, 7, bu+2383)
	a = m.M
	Fn12348(m, aZ, b+56, b+52, b+40)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[175])))
	kt = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[211])))
	ku = m.G5
	kv = m.Env.PyDict_SetItem(m, ks, kt, ku)
	a = m.M
	if 0 <= kv {
		goto bx
	}
	eh = 9
	goto bp
bn:
	ed = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ed {
		goto R
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ee
	if ee != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	kp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12334(m, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	kq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12334(m, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	kr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12334(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt
	goto F
k:
	g = 0
	h = bg
	i = bh
	goto b
bq:
	kP = m.Env.PyObject_GetAttr(m, Y, eo)
	a = m.M
	ap = kP
	goto br
bs:
	kV = m.Env.PyObject_GetAttr(m, Z, et)
	a = m.M
	aq = kV
	goto bt
g:
	r = 0
	s = K
	t = L
	u = 1
	goto e
N:
	K = 13
	L = iq
	goto g
I:
	iq = 0
	goto N
K:
	g = 0
	h = 13
	i = 1
	goto b
bu:
	k1 = m.Env.PyObject_GetAttr(m, aa, eC)
	a = m.M
	ar = k1
	goto bv
bw:
	eO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eO {
		goto T
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eP
	if eP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[219])))
	iU = Fn12353(m, k6)
	a = m.M
	if base.F64_ne(iU, float64(-1)) != 0 {
		goto by
	}
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 != 0 {
		g = 0
		h = 15
		i = eM
		goto b
	}
by:
	aH = m.Env.PyFloat_FromDouble(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	if aH == 0 {
		K = 15
		L = eQ
		goto g
	}
	eR = 0
	eS = 1
	eT = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[175])))
	k9 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[220])))
	la = m.Env.PyDict_SetItem(m, k8, k9, aH)
	a = m.M
	if !(eR <= la) {
		g = eR
		h = 15
		i = eS
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[221])))
	iV = Fn12353(m, lc)
	a = m.M
	if base.F64_ne(iV, float64(-1)) != 0 {
		goto bz
	}
	ld = m.Env.PyErr_Occurred(m)
	a = m.M
	if ld != 0 {
		g = 0
		h = 16
		i = eS
		goto b
	}
bz:
	aI = m.Env.PyFloat_FromDouble(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	if aI == 0 {
		K = 16
		L = eW
		goto g
	}
	eX = 0
	eY = 1
	eZ = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[175])))
	lf = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[222])))
	lg = m.Env.PyDict_SetItem(m, le, lf, aI)
	a = m.M
	if !(eX <= lg) {
		g = eX
		h = 16
		i = eY
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e0 {
		goto V
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e1
	if e1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
V:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[223])))
	iW = Fn12353(m, li)
	a = m.M
	if base.F64_ne(iW, float64(-1)) != 0 {
		goto bA
	}
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj != 0 {
		g = 0
		h = 17
		i = eY
		goto b
	}
bA:
	aJ = m.Env.PyFloat_FromDouble(m, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	if aJ == 0 {
		K = 17
		L = e2
		goto g
	}
	e3 = 0
	e4 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[175])))
	ll = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[224])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aJ)
	a = m.M
	if !(e3 <= lm) {
		g = e3
		h = 17
		i = 1
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e5 {
		goto W
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e6
	if e6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	ln = m.G34
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lo
	e7 = 1
	v = m.Env.PyTuple_FromArray(m, b+64, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	if v == 0 {
		e8 = 0
		r = e8
		s = 20
		t = e8
		u = e7
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e9 + 1
bB:
	P = Fn12354(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	bv = 1
	bw = 20
	cl = 0
	if P == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto X
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fb
	if fb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	as = Fn12355(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	if as == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	cm = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[213])))
	lp = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[225])))
	lq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[226])))
	n = Fn12356(m, as, P, fc, fc, lp, lq)
	a = m.M
	if n == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	if P == v {
		goto bC
	}
	fd = 0
	lr = m.G1
	ls = m.Env.PyDict_SetItemString(m, n, lr+88616, v)
	a = m.M
	if ls < fd {
		c = n
		d = bw
		e = fd
		f = bv
		goto a
	}
bC:
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	a2 = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[227])))
	lu = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[225])))
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[175])))
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[228])))
	ab = Fn12357(m, a2+903696, lt, lu, lv, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if ab == 0 {
		r = n
		s = 31
		t = 0
		u = 1
		goto e
	}
	lx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lz = m.G9
	lA = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[229])))
	if ly != lz {
		goto bD
	}
	lB = m.Env.PyDict_SetItem(m, n, fg, ab)
	a = m.M
	fh = lB
bE:
	fi = 0
	if fi <= fh {
		goto bF
	}
	c = n
	d = 31
	e = fi
	f = 1
	goto a
bD:
	lC = m.Env.PyObject_SetItem(m, n, fg, ab)
	a = m.M
	fh = lC
	goto bE
bF:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fj {
		goto Z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fk
	if fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	a3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[230])))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[225])))
	lF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[175])))
	lG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[231])))
	ac = Fn12357(m, a3+903712, lD, lE, lF, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac == 0 {
		r = n
		s = 42
		t = 0
		u = 1
		goto e
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lJ = m.G9
	lK = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[232])))
	if lI != lJ {
		goto bG
	}
	lL = m.Env.PyDict_SetItem(m, n, fl, ac)
	a = m.M
	fm = lL
bH:
	fn = 0
	if fn <= fm {
		goto bI
	}
	c = n
	d = 42
	e = fn
	f = 1
	goto a
bG:
	lM = m.Env.PyObject_SetItem(m, n, fl, ac)
	a = m.M
	fm = lM
	goto bH
bI:
	fo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[213])))
	at = Fn12358(m, as, lO, P, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	if at == 0 {
		r = n
		s = 20
		t = 0
		u = 1
		goto e
	}
	lP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	fq = 0
	fr = 1
	fs = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[175])))
	lR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[213])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, at)
	a = m.M
	if !(fq <= lS) {
		c = n
		d = 20
		e = fq
		f = fr
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ft {
		goto ab
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fu
	if fu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto ac
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	fx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fx {
		goto ad
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fy
	if fy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	fz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fz {
		goto ae
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		g = cn
		h = 47
		i = fr
		goto b
	}
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[224])))
	aK = Fn12351(m, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	if aK != 0 {
		goto bJ
	}
	cH = 47
	cI = 0
af:
	r = A
	s = cH
	t = cI
	u = 1
	goto e
bJ:
	fB = 0
	fC = 47
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[233])))
	lX = m.Env.PyDict_SetItem(m, A, lW, aK)
	a = m.M
	if lX < fB {
		ip = fB
		goto ag
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fD {
		goto ah
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fE
	if fE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ah:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[222])))
	aL = Fn12351(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if aL != 0 {
		goto bK
	}
	cH = 48
	cI = 0
	goto af
ag:
	c = A
	d = fC
	e = ip
	f = 1
	goto a
bK:
	fF = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[234])))
	l3 = m.Env.PyDict_SetItem(m, A, l2, aL)
	a = m.M
	if l3 < fF {
		ip = fF
		goto ag
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto ai
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fH
	if fH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ai:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[220])))
	aM = Fn12351(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aM == 0 {
		cH = 49
		cI = 0
		goto af
	}
	fI = 0
	bx = 1
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[220])))
	l8 = m.Env.PyDict_SetItem(m, A, l7, aM)
	a = m.M
	if !(fI <= l8) {
		c = A
		d = fC
		e = fI
		f = bx
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fJ {
		goto aj
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fK
	if fK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aj:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	l9 = m.G10
	aN = Fn12359(m, l9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn12334(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	fL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fL {
		goto ak
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fM
	if fM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	fN = 46
	if aN == 0 {
		g = a4
		h = fN
		i = bx
		goto b
	}
	fO = 0
	fP = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[175])))
	mb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[235])))
	mc = m.Env.PyDict_SetItem(m, ma, mb, aN)
	a = m.M
	if !(fO <= mc) {
		c = 0
		d = fN
		e = fO
		f = bx
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fQ {
		goto al
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fR
	if fR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[206])))
	ad = Fn12351(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	if ad == 0 {
		g = fS
		h = 53
		i = bx
		goto b
	}
	mf = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[236])))
	mg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if fU == 0 {
		goto bL
	}
	mh = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, ad, fT)
	a = m.M
	au = mh
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	if au != 0 {
		goto bN
	}
	K = 53
	L = 0
	goto g
bL:
	mi = m.Env.PyObject_GetAttr(m, ad, fT)
	a = m.M
	au = mi
	goto bM
bN:
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fV {
		goto am
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fW
	if fW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[218])))
	aO = Fn12351(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	if aO == 0 {
		g = 0
		h = 53
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = Fn12359(m, au, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	fX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fX {
		goto an
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fY
	if fY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fZ {
		goto ao
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f0
	if f0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	if aP == 0 {
		K = 53
		L = f1
		goto g
	}
	f2 = 0
	f3 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[175])))
	mo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[238])))
	mp = m.Env.PyDict_SetItem(m, mn, mo, aP)
	a = m.M
	if !(f2 <= mp) {
		g = f2
		h = 53
		i = 1
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f4 {
		goto ap
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f5
	if f5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ap:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[206])))
	ae = Fn12351(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	if ae == 0 {
		al = co
		bi = 54
		am = 0
		bj = 1
		goto l
	}
	ms = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[236])))
	mt = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if f7 == 0 {
		goto bO
	}
	mu = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, ae, f6)
	a = m.M
	av = mu
bP:
	j = 1
	by = 54
	f8 = 0
	if av != 0 {
		goto bQ
	}
	c = 0
	d = by
	e = f8
	f = j
	goto a
bO:
	mv = m.Env.PyObject_GetAttr(m, ae, f6)
	a = m.M
	av = mv
	goto bP
bQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f9 {
		goto aq
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ga
	if ga != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[218])))
	aQ = Fn12351(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	if aQ == 0 {
		c = av
		d = by
		e = f8
		f = j
		goto a
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = Fn12359(m, av, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn12334(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	gb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gb {
		goto ar
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gc
	if gc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gd {
		goto as
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ge
	if ge != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	if aR == 0 {
		bg = by
		bh = j
		goto k
	}
	cq = 0
	gf = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[175])))
	mB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[240])))
	mC = m.Env.PyDict_SetItem(m, mA, mB, aR)
	a = m.M
	if mC < cq {
		g = cq
		h = by
		i = j
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gg {
		goto at
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gh
	if gh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
at:
	w = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	Q = 56
	if w == 0 {
		g = cq
		h = Q
		i = j
		goto b
	}
	gi = 0
	mD = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[241])))
	mE = m.Env.PyDict_SetItem(m, w, gj, gj)
	a = m.M
	if mE < gi {
		g = gi
		h = Q
		i = j
		goto b
	}
	gk = 0
	mF = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[242])))
	mG = m.Env.PyDict_SetItem(m, w, gl, gl)
	a = m.M
	if mG < gk {
		g = gk
		h = Q
		i = j
		goto b
	}
	gm = 0
	mH = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[243])))
	mI = m.Env.PyDict_SetItem(m, w, gn, gn)
	a = m.M
	if mI < gm {
		g = gm
		h = Q
		i = j
		goto b
	}
	gp = 0
	gq = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[244])))
	mK = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[245])))
	mL = m.Env.PyDict_SetItem(m, w, mJ, mK)
	a = m.M
	if mL < gp {
		g = gp
		h = Q
		i = j
		goto b
	}
	gr = 0
	gs = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[246])))
	mN = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[247])))
	mO = m.Env.PyDict_SetItem(m, w, mM, mN)
	a = m.M
	if mO < gr {
		g = gr
		h = Q
		i = j
		goto b
	}
	gt = 0
	gu = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[248])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[249])))
	mR = m.Env.PyDict_SetItem(m, w, mP, mQ)
	a = m.M
	if mR < gt {
		g = gt
		h = Q
		i = j
		goto b
	}
	gv = 0
	gw = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[250])))
	mT = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[251])))
	mU = m.Env.PyDict_SetItem(m, w, mS, mT)
	a = m.M
	if mU < gv {
		g = gv
		h = Q
		i = j
		goto b
	}
	gx = 0
	gy = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[252])))
	mW = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[253])))
	mX = m.Env.PyDict_SetItem(m, w, mV, mW)
	a = m.M
	if !(gx <= mX) {
		c = 0
		d = Q
		e = gx
		f = j
		goto a
	}
	cr = 0
	gz = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[175])))
	mZ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[254])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, w)
	a = m.M
	if !(cr <= m0) {
		g = cr
		h = 55
		i = j
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	a5 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[255])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[225])))
	m3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[175])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[256])))
	G = Fn12357(m, a5+903728, m1, m2, m3, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	a6 = 60
	if G == 0 {
		g = cr
		h = a6
		i = j
		goto b
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	bz = 0
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[257])))
	gC = m.Env.PyObject_CallObject(m, m7, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = gC
	if gC == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[238])))
	af = Fn12351(m, m9)
	a = m.M
	if af == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	na = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[258])))
	nb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if gE == 0 {
		goto bR
	}
	nc = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, af, gD)
	a = m.M
	bA = nc
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	if bA == 0 {
		c = af
		d = a6
		e = bz
		f = j
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gF {
		goto av
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gG
	if gG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
av:
	ne = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(ne)+8)) = bA
	nf = m.G2
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = nf + 7057
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	gH = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[175])))
	nh = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[255])))
	ni = m.Env.PyDict_SetItem(m, ng, nh, G)
	a = m.M
	if ni < bB {
		g = bB
		h = a6
		i = j
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gI {
		goto aw
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gJ
	if gJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	a7 = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[259])))
	nk = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[225])))
	nl = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[175])))
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[260])))
	B = Fn12357(m, a7+903744, nj, nk, nl, nm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	cs = 70
	if B == 0 {
		g = bB
		h = cs
		i = j
		goto b
	}
	nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	bC = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[261])))
	gK = m.Env.PyObject_CallObject(m, np, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = gK
	if gK == bC {
		g = bC
		h = cs
		i = j
		goto b
	}
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[254])))
	ct = Fn12351(m, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct
	if ct == 0 {
		goto q
	}
	ns = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(ns)+8)) = ct
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[240])))
	ag = Fn12351(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	if ag == 0 {
		goto q
	}
	nv = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[258])))
	nw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if gM == 0 {
		goto bT
	}
	nx = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, ag, gL)
	a = m.M
	cu = nx
bU:
	if cu == 0 {
		goto q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gN {
		goto ax
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gO
	if gO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ax:
	nz = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(nz)+12)) = cu
	nA = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = nA + 7058
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	gP = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[175])))
	nC = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[259])))
	nD = m.Env.PyDict_SetItem(m, nB, nC, B)
	a = m.M
	if cv <= nD {
		goto bV
	}
	c = 0
	d = cs
	e = cv
	f = j
	goto a
bR:
	nd = m.Env.PyObject_GetAttr(m, af, gD)
	a = m.M
	bA = nd
	goto bS
q:
	c = bC
	d = 71
	e = 0
	f = j
	goto a
bT:
	ny = m.Env.PyObject_GetAttr(m, ag, gL)
	a = m.M
	cu = ny
	goto bU
bV:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto ay
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	if gR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = 131
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[211])))
	o = Fn12351(m, nF)
	a = m.M
	if o == bD {
		g = bD
		h = bE
		i = j
		goto b
	}
	nG = m.G26
	if o == nG {
		goto az
	}
	nH = m.G14
	if o == nH {
		goto az
	}
	nI = m.G5
	if o != nI {
		goto bW
	}
az:
	nJ = m.G26
	gU = base.B2i32(o == nJ)
bX:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if gU != 0 {
		goto bY
	}
	if 1073741823 < aw {
		goto aA
	}
	gV = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gV
	if gV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aA:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[259])))
	H = Fn12351(m, nL)
	a = m.M
	if H == 0 {
		g = bD
		h = bE
		i = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 < 1073741824 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	I = H
j:
	gW = 0
	gX = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[175])))
	nN = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[209])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, I)
	a = m.M
	if gW <= nO {
		goto b0
	}
	c = 0
	d = bE
	e = gW
	f = j
	goto a
bW:
	gS = 0
	gT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if gS <= gT {
		gU = gT
		goto bX
	}
	c = o
	d = bE
	e = gS
	f = j
	goto a
aB:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	I = cw
	goto j
bZ:
	*(*int32)(unsafe.Add(a, uint32(H))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	if a8 == 1073741823 {
		I = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		I = H
		goto j
	}
	cw = H
	goto aB
bY:
	if !(aw < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if aw == 1073741823 {
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw == 0 {
		cw = o
		goto aB
	}
	I = o
	goto j
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cx
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[206])))
	ah = Fn12351(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == cx {
		in = cx
		io = j
		goto aD
	}
	nR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[236])))
	nS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if g1 == 0 {
		goto b1
	}
	nT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, ah, g0)
	a = m.M
	ax = nT
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	if ax != 0 {
		goto b3
	}
	K = 133
	L = 0
	goto g
aD:
	g = in
	h = 133
	i = io
	goto b
b1:
	nU = m.Env.PyObject_GetAttr(m, ah, g0)
	a = m.M
	ax = nU
	goto b2
b3:
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto aE
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3
	if g3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aE:
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[218])))
	aS = Fn12351(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	if aS == 0 {
		g = 0
		h = 133
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = Fn12359(m, ax, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	g4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g4 {
		goto aF
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g5
	if g5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g6 {
		goto aG
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g7
	if g7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aG:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	if aT == 0 {
		K = 133
		L = g8
		goto g
	}
	g9 = 0
	bF = 1
	ha = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[175])))
	n0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[263])))
	n1 = m.Env.PyDict_SetItem(m, nZ, n0, aT)
	a = m.M
	if n1 < g9 {
		in = g9
		io = bF
		goto aD
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aH:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	cy = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[175])))
	n3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[264])))
	n4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[265])))
	n5 = m.Env.PyDict_SetItem(m, n2, n3, n4)
	a = m.M
	if !(bG <= n5) {
		g = bG
		h = 134
		i = bF
		goto b
	}
	a9 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[266])))
	n7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[225])))
	n8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[175])))
	n9 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[267])))
	C = Fn12357(m, a9+903760, n6, n7, n8, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	hd = 137
	if C == 0 {
		g = bG
		h = hd
		i = bF
		goto b
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	he = 0
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[261])))
	hf = m.Env.PyObject_CallObject(m, oc, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = hf
	if hf == 0 {
		c = 0
		d = hd
		e = he
		f = bF
		goto a
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[263])))
	ai = Fn12351(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	if ai == 0 {
		K = 138
		L = 0
		goto g
	}
	of = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[258])))
	og = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if hh == 0 {
		goto b4
	}
	oh = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, ai, hg)
	a = m.M
	bH = oh
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	aU = 1
	hi = 138
	if bH == 0 {
		bg = hi
		bh = aU
		goto k
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hj {
		goto aI
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hk
	if hk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	oj = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(oj)+8)) = bH
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hl
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[264])))
	cz = Fn12351(m, ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	if cz != 0 {
		goto b6
	}
	c = 0
	d = hi
	e = hl
	f = aU
	goto a
b4:
	oi = m.Env.PyObject_GetAttr(m, ai, hg)
	a = m.M
	bH = oi
	goto b5
b6:
	om = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(om)+12)) = cz
	on = m.G2
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = on + 7059
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	hm = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[175])))
	op = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[266])))
	oq = m.Env.PyDict_SetItem(m, oo, op, C)
	a = m.M
	if !(bI <= oq) {
		c = bI
		d = 137
		e = 0
		f = aU
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hn {
		goto aJ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ho
	if ho != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	ba = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[268])))
	os = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[225])))
	ot = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[175])))
	ou = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[269])))
	D = Fn12357(m, ba+903776, or, os, ot, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	cA = 221
	if D == 0 {
		g = bI
		h = cA
		i = aU
		goto b
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	bJ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[261])))
	hp = m.Env.PyObject_CallObject(m, ox, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = hp
	if hp == bJ {
		g = bJ
		h = cA
		i = aU
		goto b
	}
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[263])))
	aj = Fn12351(m, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	hq = 0
	if aj == hq {
		c = bJ
		d = cA
		e = hq
		f = aU
		goto a
	}
	oA = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[258])))
	oB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(oB)+72))
	if hs == 0 {
		goto b7
	}
	oC = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, aj, hr)
	a = m.M
	bK = oC
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	ht = 221
	hu = 1
	if bK != 0 {
		goto b9
	}
	hv = 0
	r = hv
	s = ht
	t = hv
	u = hu
	goto e
b7:
	oD = m.Env.PyObject_GetAttr(m, aj, hr)
	a = m.M
	bK = oD
	goto b8
b9:
	hw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hw {
		goto aK
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hx
	if hx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aK:
	oE = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oE)+8)) = bK
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[264])))
	cB = Fn12351(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	if cB == bL {
		r = bL
		s = ht
		t = bL
		u = hu
		goto e
	}
	oH = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oH)+12)) = cB
	oI = m.G2
	*(*int32)(unsafe.Add(a, uint32(D)+72)) = oI + 7060
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	hy = 1
	hz = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[175])))
	oK = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[268])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, D)
	a = m.M
	if !(bM <= oL) {
		g = bM
		h = 221
		i = hy
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		goto aL
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hB
	if hB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[270])))
	R = Fn12354(m, oN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R == 0 {
		g = bM
		h = 266
		i = hy
		goto b
	}
	ay = Fn12355(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	if ay == 0 {
		K = 266
		L = 0
		goto g
	}
	cC = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[212])))
	oO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[225])))
	oP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[271])))
	p = Fn12356(m, ay, R, hC, hC, oO, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	l = 1
	cD = 0
	if p == cD {
		im = cD
		goto aM
	}
	oQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[270])))
	if R == hD {
		goto aN
	}
	hE = 0
	oR = m.G1
	oS = m.Env.PyDict_SetItemString(m, p, oR+88616, hD)
	a = m.M
	if hE <= oS {
		goto aN
	}
	c = 0
	d = 266
	e = hE
	f = l
	goto a
aM:
	c = im
	d = 266
	e = 0
	f = l
	goto a
aN:
	J = 296
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		g = cD
		h = J
		i = l
		goto b
	}
	hF = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[272])))
	oV = m.G5
	oW = m.Env.PyDict_SetItem(m, k, oU, oV)
	a = m.M
	if !(hF <= oW) {
		c = k
		d = J
		e = hF
		f = l
		goto a
	}
	hG = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[273])))
	oZ = m.G5
	o0 = m.Env.PyDict_SetItem(m, k, oY, oZ)
	a = m.M
	if !(hG <= o0) {
		c = k
		d = J
		e = hG
		f = l
		goto a
	}
	hH = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[274])))
	o3 = m.G5
	o4 = m.Env.PyDict_SetItem(m, k, o2, o3)
	a = m.M
	if !(hH <= o4) {
		c = k
		d = J
		e = hH
		f = l
		goto a
	}
	hI = 0
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[275])))
	o7 = m.G5
	o8 = m.Env.PyDict_SetItem(m, k, o6, o7)
	a = m.M
	if !(hI <= o8) {
		c = k
		d = J
		e = hI
		f = l
		goto a
	}
	hJ = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[276])))
	pb = m.G26
	pc = m.Env.PyDict_SetItem(m, k, pa, pb)
	a = m.M
	if !(hJ <= pc) {
		c = k
		d = J
		e = hJ
		f = l
		goto a
	}
	hK = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[277])))
	pf = m.G5
	pg = m.Env.PyDict_SetItem(m, k, pe, pf)
	a = m.M
	if !(hK <= pg) {
		c = k
		d = J
		e = hK
		f = l
		goto a
	}
	cE = 0
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[278])))
	pj = m.G5
	pk = m.Env.PyDict_SetItem(m, k, pi, pj)
	a = m.M
	if !(cE <= pk) {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	bb = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[279])))
	pm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[225])))
	pn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[175])))
	po = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[280])))
	S = Fn12357(m, bb+903792, pl, pm, pn, po)
	a = m.M
	if S == 0 {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	pp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc + 1
	if bc == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	pq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pr = m.G9
	ps = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[229])))
	if pq != pr {
		goto ca
	}
	pt = m.Env.PyDict_SetItem(m, p, hL, S)
	a = m.M
	hM = pt
cb:
	hN = 0
	if hN <= hM {
		goto cc
	}
	c = hN
	d = J
	e = S
	f = l
	goto a
ca:
	pu = m.Env.PyObject_SetItem(m, p, hL, S)
	a = m.M
	hM = pu
	goto cb
cc:
	hO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hO {
		goto aO
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hP
	if hP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	bd = 353
	be = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[281])))
	pw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[225])))
	px = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[175])))
	py = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[282])))
	x = Fn12357(m, be+903808, pv, pw, px, py)
	a = m.M
	if x == 0 {
		bg = bd
		bh = l
		goto k
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	bN = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[257])))
	hQ = m.Env.PyObject_CallObject(m, pB, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = hQ
	if hQ == bN {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[263])))
	ak = Fn12351(m, pD)
	a = m.M
	if ak == 0 {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pE = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[258])))
	pF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(pF)+72))
	if hS == 0 {
		goto cd
	}
	pG = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, ak, hR)
	a = m.M
	cF = pG
ce:
	if cF != 0 {
		goto cf
	}
	c = ak
	d = bd
	e = x
	f = l
	goto a
cd:
	pH = m.Env.PyObject_GetAttr(m, ak, hR)
	a = m.M
	cF = pH
	goto ce
cf:
	hT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hT {
		goto aP
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hU
	if hU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	pI = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(pI)+8)) = cF
	pJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = pJ + 7061
	pK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pL = m.G9
	pM = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[283])))
	if pK != pL {
		goto cg
	}
	pN = m.Env.PyDict_SetItem(m, p, hV, x)
	a = m.M
	hW = pN
ch:
	hX = 0
	if hW < hX {
		c = hX
		d = bd
		e = x
		f = l
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto aQ
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aQ:
	h0 = 364
	bf = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[284])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[225])))
	pR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[175])))
	pS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[285])))
	T = Fn12357(m, bf+903824, pP, pQ, pR, pS)
	a = m.M
	if T == 0 {
		bg = h0
		bh = l
		goto k
	}
	pT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	pU = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cG
	h1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = h1 + 1
ci:
	pV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pW = m.G9
	pX = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[287])))
	if pV != pW {
		goto cj
	}
	pY = m.Env.PyDict_SetItem(m, p, h2, T)
	a = m.M
	h3 = pY
ck:
	h4 = 0
	if h3 < h4 {
		c = h4
		d = h0
		e = T
		f = l
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[212])))
	az = Fn12358(m, ay, p1, R, p)
	a = m.M
	if az != 0 {
		goto cl
	}
	im = 0
	goto aM
cg:
	pO = m.Env.PyObject_SetItem(m, p, hV, x)
	a = m.M
	hW = pO
	goto ch
cj:
	pZ = m.Env.PyObject_SetItem(m, p, h2, T)
	a = m.M
	h3 = pZ
	goto ck
cl:
	p2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	h7 = 0
	h8 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[175])))
	p4 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[212])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, az)
	a = m.M
	if !(h7 <= p5) {
		c = h7
		d = 266
		e = az
		f = l
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h9 {
		goto aS
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ia
	if ia != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	ib = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ib {
		goto aT
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ic
	if ic != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < id {
		goto aU
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ie
	if ie != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ig {
		goto aV
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ih
	if ih != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	aV = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	if aV == 0 {
		cJ = 0
		cK = 1
		goto p
	}
	ii = 0
	ij = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[175])))
	p7 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[288])))
	p8 = m.Env.PyDict_SetItem(m, p6, p7, aV)
	a = m.M
	if p8 < ii {
		N = ii
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ik {
		U = b
		goto i
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = il
	if il != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	U = b
	goto i
a0:
	qg = m.Env.PyErr_Occurred(m)
	a = m.M
	if qg != 0 {
		U = b
		goto i
	}
	qh = m.G1
	qi = m.G3
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	m.Env.PyErr_SetString(m, qj, qh+43519)
	a = m.M
	U = b
	goto i
a2:
	iT = 0
	goto a3
}
