//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p59"
	"unsafe"
)

func Fn516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cp, gJ, b, c, gK, gL, bl, cq, gM, gN, gO, gP, bm, cr, gQ, gR int32
	var cs, gS, bn, ct, gT, gU, cu, gV, bo, cv, gW, gX, cw, cx, ab, gY int32
	var cy, ac, bp, gZ, g0, cz, g1, g2, bq, g3, g4, cA, g5, cB, g6, g7 int32
	var g8, g9, K, cC, cD, aS, aT, ha, cE, cF, cG, cH, br, hb, aU, bs int32
	var hc, bt, bu, cI, hd, he, cJ, bv, cK, cL, d, L, cM, ad, cN, hf int32
	var hg, hh, cO, hi, hj, cP, hk, hl, bw, aV, cQ, cR, ae, hm, hn, ho int32
	var hp, cS, cT, cU, cV, cW, cX, cY, cZ, C, c0, hq, hr, c1, bx, hs int32
	var c2, c3, ht, hu, hv, hw, hx, hy, hz, hA, by, aW, c4, c5, c6, c7 int32
	var hB, hC, hD, hE, af, aX, c8, c9, da, db, hF, bz, hG, ag, dc, dd int32
	var hH, hI, hJ, de, y, hK, hL, ah, ai, df, dg, bA, bB, dh, di, N int32
	var D, aY, aZ, hM, dj, hN, dk, dl, dm, dn, do, a0, dp, dq, dr, ds int32
	var hO, bC, hP, aj, dt, du, hQ, hR, hS, dv, v, dw, hT, bD, hU, ak int32
	var dx, dy, hV, hW, hX, dz, x, bE, dA, dB, dC, dD, hY, hZ, h0, h1 int32
	var O, dE, dF, h2, h3, al, am, dG, dH, bF, bG, dI, dJ, E, P, a1 int32
	var a2, dK, h4, dL, dM, dN, dO, dP, dQ, dR, dS, bH, dT, dU, dV, h5 int32
	var bI, h6, an, dW, dX, h7, h8, h9, dY, bJ, dZ, d0, ia, ao, bK, ib int32
	var d1, d2, d3, F, d4, ic, id, V, bL, d5, d6, d7, ie, ig, ih, ii int32
	var ij, ik, il, im, d8, d9, in, Q, io, ea, ip, a3, iq, eb, ec, ir int32
	var bM, ed, is, it, ee, bN, ef, eg, R, a4, eh, ei, ej, ek, iu, iv int32
	var iw, ix, G, el, em, en, iy, bO, eo, ep, a5, eq, er, es, et, iz int32
	var bP, iA, ap, eu, ev, iB, iC, iD, ew, S, ex, ey, iE, ez, eA, eB int32
	var w, iF, iG, iH, eC, bQ, eD, eE, eF, iI, iJ, iK, iL, eG, aq, iM int32
	var bR, eH, iN, iO, iP, iQ, iR, ar, as, bS, eI, eJ, eK, iS, bT, iT int32
	var at, eL, eM, iU, iV, iW, eN, bU, e, p, au, iX, eO, iY, iZ, i0 int32
	var i1, a6, eP, i2, av, bV, eQ, bW, eR, eS, eT, eU, aw, eV, bX, bY int32
	var bZ, i3, i4, b0, eW, i5, b1, eX, i6, eY, eZ, z, i7, i8, i9, ja int32
	var jb, a7, e0, e1, jc, jd, je, e2, jf, jg, e3, jh, ji, jj, jk, jl int32
	var e4, jm, jn, jo, jp, A, jq, jr, js, jt, ju, a8, e5, e6, H, e7 int32
	var jv, jw, ax, e8, a9, q, e9, fa, fb, jx, b2, jy, ay, fc, fd, jz int32
	var jA, jB, fe, b3, s, ff, jC, jD, fg, b4, fh, fi, fj, fk, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, az, jM, b5, ba, fl, I, fm, jN, fn, fo int32
	var fp, b6, jO, fq, fr, fs, ft, jP, b7, jQ, aA, fu, fv, jR, jS, jT int32
	var fw, b8, aB, bb, jU, fx, fy, fz, r, bc, jV, jW, W, b9, fA, fB int32
	var fC, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, fD, ca, fE, fF, fG int32
	var j7, j8, j9, ka, kb, kc, kd, ke, X, fH, fI, kf, u, t, kg, kh int32
	var fJ, fK, ki, fL, fM, kj, kk, kl, fN, km, fO, fP, kn, ko, fQ, fR int32
	var kp, fS, kq, fT, kr, fU, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, B, fV, fW, bd, cb, fX, fY, Y, cc, fZ, kD, f0, cd, f1, kE int32
	var f2, ce, f3, kF, f4, cf, f5, kG, f6, be, f7, f8, T, cg, ch, f9 int32
	var ga, U, ci, gb, kH, gc, cj, gd, kI, ge, ck, gf, kJ, gg, cl, gh int32
	var kK, gi, bf, gj, gk, J, cm, gl, gm, gn, gp, aC, aD, j, k, l int32
	var aE, aF, Z, aG, aH, aI, aJ, bg, gq, gr, aK, aL, aM, aN, aO, aP int32
	var aQ, gs, gt, h, n, i, f, o, g, gu, gv, gw, gx, cn, kL, gy int32
	var aR, bh, bi, bj, bk int32
	var kM, kN, gz, gA, kO, kP, gB, gC, kQ, kR, gD, gE, co, kS, kT, gF int64
	var gG int64
	var kU, kV, kW, kX, aa, gH, kY, gI float64
	_ = kA
	cp = 0
	gJ = m.G0
	b = gJ - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cp
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gK {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
		bj = b
		bk = cp
	}
v:
	m.G0 = bj + 48
	return bk
n:
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = -1
	Fn294(m, aR)
	a = m.M
	bj = bh
	bk = bi
	goto v
a:
	if g == 0 {
		goto w
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gu {
		goto w
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gv
	if gv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gw {
		goto x
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gx
	if gx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cn = 0
	kL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if kL == cn {
		aR = h
		bh = i
		bi = cn
		goto n
	}
	gy = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, gy+22841, o, gy+2009)
	a = m.M
	aR = h
	bh = i
	bi = cn
	goto n
y:
	gs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gs {
		h = aK
		n = aL
		i = aM
		f = aO
		o = aP
		g = aQ
		goto a
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gt
	if gt != 0 {
		h = aK
		n = aL
		i = aM
		f = aO
		o = aP
		g = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	h = aK
	n = aL
	i = aM
	f = aO
	o = aP
	g = aQ
	goto a
o:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	if bg == 0 {
		goto z
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gq {
		goto z
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gr
	if gr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
z:
	if aG == 0 {
		h = aE
		n = aF
		i = Z
		f = aH
		o = aI
		g = aJ
		goto a
	}
	aK = aE
	aL = aF
	aM = Z
	aN = aG
	aO = aH
	aP = aI
	aQ = aJ
	goto y
b:
	aE = l0
	aF = l1
	Z = b
	aG = 0
	aH = j
	aI = k
	aJ = l
	goto o
h:
	j = aC
	k = aD
	l = 0
	goto b
S:
	j = gn
	k = 974
	l = gp
	goto b
i:
	cM = b + 20
aU:
	ad = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	if ad != 0 {
		goto aV
	}
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto T
	}
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn276(m, cN, hg)
	a = m.M
	if hh != 0 {
		goto aW
	}
	j = 0
	k = 950
	l = d
	goto b
aX:
	j = br
	k = 971
	l = cH
	goto b
aT:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bs
	if l2 == bs {
		gn = bs
		gp = aU
		goto S
	}
	hc = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[0])))
	cI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cI {
		cJ = bu
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cI + 1
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[0])))
	cJ = he
aY:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cK {
		d = aU
		L = bt
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = cL
	if cL != 0 {
		d = aU
		L = bt
		goto i
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	d = aU
	L = bt
	goto i
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = br
	if l2 == br {
		goto aX
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d = cH
	L = hb
	goto i
aR:
	gL = m.G5
	if l2 == gL {
		goto aZ
	}
	bl = 0
	cq = 946
	if l2 == bl {
		aC = bl
		aD = cq
		goto h
	}
	gM = m.G1
	gN = m.G16
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	m.Env.PyErr_SetString(m, gO, gM+38697)
	a = m.M
	j = bl
	k = cq
	l = 0
	goto b
aZ:
	gP = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[0])))
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cr {
		cs = bm
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cr + 1
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[0])))
	cs = gR
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cs
	gS = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[0])))
	ct = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ct {
		cu = bn
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ct + 1
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[0])))
	cu = gU
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cu
	gV = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[0])))
	cv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cv {
		cw = bo
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cv + 1
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[0])))
	cw = gX
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	cx = 0
	ab = 950
	gY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = m.Env.PyObject_Size(m, gY)
	a = m.M
	if cy == -1 {
		aC = cx
		aD = ab
		goto h
	}
	ac = m.Env.PyLong_FromSsize_t(m, cy)
	a = m.M
	if ac == 0 {
		aC = cx
		aD = ab
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	bp = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g0
	cz = b + 16 | 4
	g1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	g2 = m.G41
	bq = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g1 != bq {
		goto a3
	}
	cA = 24
a4:
	g5 = m.G41
	cB = *(*int32)(unsafe.Add(a, uint32(g5+cA)))
	if cB == 0 {
		goto U
	}
	g6 = m.G41
	g7 = m.T0[cB].(func(*base.Module, int32, int32, int32, int32) int32)(m, g6, cz, -2147483645, 0)
	a = m.M
	K = g7
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto V
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	aS = 0
	if K == aS {
		aC = aS
		aD = ab
		goto h
	}
	aT = m.Env.PyObject_GetIter(m, K)
	a = m.M
	if aT == 0 {
		aC = aS
		aD = ab
		goto h
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ha)+112))
	if cE == 0 {
		j = aS
		k = ab
		l = aT
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = aT
	L = cE
	goto i
U:
	g8 = m.G41
	g9 = m.Env.PyObject_VectorcallDict(m, g8, cz, int32(-2147483645), int32(0))
	a = m.M
	K = g9
	goto a5
a3:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+85)))
	if g3&8 == 0 {
		goto U
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	cA = g4
	goto a4
X:
	if cZ == 0 {
		goto a6
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hq = m.G27
	hr = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[3])))
	if c0 != hq {
		goto a7
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bx&1 == 0 {
		goto a8
	}
	hs = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	J = hs
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	if J != 0 {
		goto a9
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 953
	g = d
	goto a
T:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto Y
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cW = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < cX {
		aR = l0
		bh = b
		bi = cW
		goto n
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX + 1
	aR = l0
	bh = b
	bi = cY
	goto n
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aV:
	cO = m.G5
	if ad == cO {
		bw = cO
		goto A
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hj = m.G27
	if hi == hj {
		bw = ad
		goto A
	}
	cP = 0
	hk = Fn439(m, b+44)
	a = m.M
	if cP <= hk {
		goto ba
	}
	j = cP
	k = 950
	l = d
	goto b
A:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bw
	if aV == 0 {
		goto B
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hm = m.G26
	if ae == hm {
		goto Z
	}
	hn = m.G14
	if ae == hn {
		goto Z
	}
	ho = m.G5
	if ae != ho {
		goto bb
	}
Z:
	hp = m.G26
	cZ = base.B2i32(ae == hp)
	goto X
ba:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bw = hl
	goto A
bb:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if cS <= cT {
		cZ = cT
		goto X
	}
	j = cS
	k = 952
	l = d
	goto b
aa:
	j = 0
	k = 956
	l = d
	goto b
ab:
	j = 0
	k = 957
	l = d
	goto b
ac:
	aE = l0
	aF = l1
	Z = b
	aG = v
	aH = 0
	aI = 957
	aJ = d
	goto o
ad:
	bK = 0
	ib = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d1 = m.Env.PySequence_Contains(m, ao, ib)
	a = m.M
	if bK <= d1 {
		goto bc
	}
	j = bK
	k = 958
	l = d
	goto b
bd:
	dZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if c2 != 0 {
		goto be
	}
	d0 = dZ
bf:
	ia = m.Env.PyLong_FromLong(m, d0+-1)
	a = m.M
	J = ia
	goto j
a6:
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+52))
	c6 = *(*int32)(unsafe.Add(a, uint32(c4)+56))
	if c6 == 0 {
		goto ae
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if c7 == 0 {
		goto ae
	}
	hB = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, aW, by)
	a = m.M
	af = hB
af:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	if af != 0 {
		goto bg
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 955
	g = d
	goto a
a7:
	hy = m.G25
	if c0 != hy {
		goto bh
	}
	kU = *(*float64)(unsafe.Add(a, uint32(C)+8))
	hz = m.Env.PyFloat_FromDouble(m, base.F64_add(kU, float64(-1)))
	a = m.M
	J = hz
	goto j
a8:
	c2 = bx & 2
	c3 = int32(uint32(bx) >> 3)
	if c3 == 1 {
		goto bd
	}
	if c3 != 2 {
		goto bi
	}
	kM = int64(*(*uint32)(unsafe.Add(a, uint32(C)+16)))
	kN = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
	gz = kM<<30 | kN
	if c2 != 0 {
		goto bj
	}
	gA = gz
bk:
	ht = m.Env.PyLong_FromLongLong(m, gA+-1)
	a = m.M
	J = ht
	goto j
bi:
	hu = m.G27
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+48))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	hx = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, C, c1)
	a = m.M
	J = hx
	goto j
bj:
	gA = 0 - gz
	goto bk
bh:
	hA = m.Env.PyNumber_InPlaceSubtract(m, C, c1)
	a = m.M
	J = hA
	goto j
ae:
	if c5 == 0 {
		goto bl
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	if hC != 0 {
		hD = Fn430(m, aW, by)
		a = m.M
		af = hD
		goto af
	}
bl:
	hE = Fn431(m, aW, by)
	a = m.M
	af = hE
	goto af
bg:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	if aX == 0 {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
C:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	db = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[4])))
	bz = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[5])))
	hG = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bz, hG)
	a = m.M
	if ag == da {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dc {
		y = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc + 1
	y = ag
ag:
	hK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hL = m.G32
	if hK == hL {
		goto bn
	}
	N = y
	D = 0
	aY = -2147483647
	aZ = cM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	hM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hM
	dj = 0
	hN = Fn261(m, N, aZ, aY, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hN
	if D == dj {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto E
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	do = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if do != 0 {
		goto bo
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 956
	g = d
	goto a
bm:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bp
	}
	hH = m.G20
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dd, hI)
	a = m.M
	if hJ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	de = Fn278(m, bz)
	a = m.M
	if de == 0 {
		goto aa
	}
	y = de
	goto ag
bn:
	ah = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < df {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = df + 1
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dg + 1
br:
	bA = 2
	bB = b + 16
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		N = ah
		D = ai
		aY = bA
		aZ = bB
		goto D
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		N = ah
		D = ai
		aY = bA
		aZ = bB
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	N = ah
	D = ai
	aY = bA
	aZ = bB
	goto D
bo:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = do
	if a0 == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
F:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dr
	ds = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[4])))
	bC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[6])))
	hP = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hO, bC, hP)
	a = m.M
	if aj == dr {
		goto bs
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dt {
		v = aj
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt + 1
	v = aj
ai:
	dw = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[4])))
	bD = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[7])))
	hU = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bD, hU)
	a = m.M
	if ak == 0 {
		goto bt
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		x = ak
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dx + 1
	x = ak
aj:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto ak
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto ak
	}
	hY = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, x, bE)
	a = m.M
	O = hY
al:
	if O != 0 {
		goto bu
	}
	aE = l0
	aF = l1
	Z = b
	aG = v
	aH = x
	aI = 957
	aJ = d
	goto o
bs:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bv
	}
	hQ = m.G20
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, du, hR)
	a = m.M
	if hS == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	dv = Fn278(m, bC)
	a = m.M
	if dv == 0 {
		goto ab
	}
	v = dv
	goto ai
bt:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bw
	}
	hV = m.G20
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dy, hW)
	a = m.M
	if hX == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dz = Fn278(m, bD)
	a = m.M
	if dz == 0 {
		goto ac
	}
	x = dz
	goto aj
ak:
	if dB == 0 {
		goto bx
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if hZ != 0 {
		h0 = Fn430(m, x, bE)
		a = m.M
		O = h0
		goto al
	}
bx:
	h1 = Fn431(m, x, bE)
	a = m.M
	O = h1
	goto al
bu:
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h3 = m.G32
	if h2 == h3 {
		goto by
	}
	E = 0
	P = v
	a1 = -2147483647
	a2 = cM
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	dK = 0
	h4 = Fn261(m, P, a2, a1, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h4
	if E == dK {
		goto H
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dL {
		goto H
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dN {
		goto an
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dO
	if dO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
an:
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dP {
		goto ao
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ
	if dQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dS != 0 {
		goto bz
	}
	h = l0
	n = l1
	i = b
	f = dR
	o = 957
	g = d
	goto a
by:
	al = *(*int32)(unsafe.Add(a, uint32(v)+8))
	am = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dG {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dG + 1
bA:
	dH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dH + 1
bB:
	bF = 2
	bG = b + 16
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		E = am
		P = al
		a1 = bF
		a2 = bG
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		E = am
		P = al
		a1 = bF
		a2 = bG
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	E = am
	P = al
	a1 = bF
	a2 = bG
	goto G
bz:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ap:
	dV = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[4])))
	bI = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[8])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bI, h6)
	a = m.M
	if an == 0 {
		goto bC
	}
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dW + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	ao = an
	goto ad
bC:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto aq
	}
	h7 = m.G20
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dX, h8)
	a = m.M
	if h9 != 0 {
		goto bE
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dY
	h = l0
	n = l1
	i = b
	f = dY
	o = 958
	g = d
	goto a
aq:
	bJ = Fn278(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	if bJ != 0 {
		ao = bJ
		goto ad
	}
	h = l0
	n = l1
	i = b
	f = dR
	o = 958
	g = d
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
be:
	d0 = 0 - dZ
	goto bf
bc:
	d2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d2 {
		goto ar
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ar:
	if d1 != 1 {
		goto bF
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ic = m.G27
	id = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[3])))
	if d4 != ic {
		goto bG
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bL&1 == 0 {
		goto bH
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d5 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	R = V
bJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+52))
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+56))
	if ej == 0 {
		goto as
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if ek == 0 {
		goto as
	}
	iu = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, a4, R)
	a = m.M
	G = iu
at:
	if G != 0 {
		goto bK
	}
	j = bK
	k = 959
	l = d
	goto b
au:
	j = 0
	k = 960
	l = d
	goto b
f:
	ft = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[4])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[9])))
	jQ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jP, b7, jQ)
	a = m.M
	if aA == 0 {
		goto bL
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fu {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fu + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = aA
bN:
	bb = 0
	jU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fx = Fn440(m, jU, aB)
	a = m.M
	if bb <= fx {
		goto bO
	}
	j = bb
	k = 969
	l = d
	goto b
av:
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	goto f
bF:
	io = m.G5
	ea = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < ea {
		goto bP
	}
	ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(ip))) = ea + 1
bP:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iq = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iq
	if a3 == 0 {
		goto I
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eb {
		goto I
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ec
	if ec != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
I:
	ir = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[0])))
	ed = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ed {
		ee = bM
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ed + 1
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[0])))
	ee = it
bQ:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ef {
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eg
	if eg != 0 {
		goto f
	}
	fs = bN
	goto av
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	if Q != 0 {
		R = Q
		goto bJ
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 959
	g = d
	goto a
bR:
	d8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if d6 != 0 {
		goto bS
	}
	d9 = d8
bT:
	in = m.Env.PyLong_FromLong(m, d9+1)
	a = m.M
	Q = in
	goto k
bG:
	ik = m.G25
	if d4 != ik {
		goto bU
	}
	kV = *(*float64)(unsafe.Add(a, uint32(F)+8))
	il = m.Env.PyFloat_FromDouble(m, base.F64_add(kV, float64(1)))
	a = m.M
	Q = il
	goto k
bH:
	d6 = bL & 2
	d7 = int32(uint32(bL) >> 3)
	if d7 == 1 {
		goto bR
	}
	if d7 != 2 {
		goto bV
	}
	kO = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	kP = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	gB = kO<<30 | kP
	if d6 != 0 {
		goto bW
	}
	gC = gB
bX:
	ie = m.Env.PyLong_FromLongLong(m, gC+1)
	a = m.M
	Q = ie
	goto k
bV:
	ig = m.G27
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+48))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, F, V)
	a = m.M
	Q = ij
	goto k
bW:
	gC = 0 - gB
	goto bX
bU:
	im = m.Env.PyNumber_Add(m, F, V)
	a = m.M
	Q = im
	goto k
bS:
	d9 = 0 - d8
	goto bT
as:
	if ei == 0 {
		goto bY
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	if iv != 0 {
		iw = Fn430(m, a4, R)
		a = m.M
		G = iw
		goto at
	}
bY:
	ix = Fn431(m, a4, R)
	a = m.M
	G = ix
	goto at
bK:
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	en = 0
	iy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bO = Fn494(m, G, iy, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	if bO == 0 {
		aK = l0
		aL = l1
		aM = b
		aN = G
		aO = en
		aP = 959
		aQ = d
		goto y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eo {
		goto ax
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ep
	if ep != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bO
	if a5 == 0 {
		goto J
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eq {
		goto J
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = er
	if er != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
J:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = es
	et = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[4])))
	bP = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[9])))
	iA = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bP, iA)
	a = m.M
	if ap == es {
		goto bZ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eu {
		S = ap
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eu + 1
	S = ap
ay:
	ex = 0
	ey = 960
	iE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ez = Fn440(m, iE, S)
	a = m.M
	if ez < ex {
		aE = l0
		aF = l1
		Z = b
		aG = S
		aH = ex
		aI = ey
		aJ = d
		goto o
	}
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eA {
		goto az
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eB
	if eB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	if ez == 0 {
		goto b0
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iG = m.G27
	iH = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[10])))
	if iF != iG {
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bQ&1 == 0 {
		goto b1
	}
	eD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eD {
		as = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eD + 1
	as = w
p:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	eI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eI {
		goto aA
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ
	if eJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aA:
	eK = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[4])))
	bT = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[11])))
	iT = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iS, bT, iT)
	a = m.M
	if at == 0 {
		goto b2
	}
	eL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eL {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eL + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	e = at
b4:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iX = m.G25
	if au != iX {
		goto b5
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iY = m.G25
	if eO != iY {
		goto b6
	}
	kW = *(*float64)(unsafe.Add(a, uint32(p)+8))
	kX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(kW, kX) == 0 {
		goto l
	}
	q = 1
c:
	e9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aB:
	if q == 0 {
		goto f
	}
	fb = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[4])))
	b2 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[11])))
	jy = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, jx, b2, jy)
	a = m.M
	if ay == 0 {
		goto b7
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fc {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fc + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	s = ay
b9:
	ff = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jC = m.G27
	jD = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	if ff != jC {
		goto ca
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if b4&1 == 0 {
		goto cb
	}
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if fh <= 1073741823 {
		goto cc
	}
	I = s
L:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fm
	jN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fn = Fn472(m, jN, I, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fn
	if fn != 0 {
		goto cd
	}
	aK = l0
	aL = l1
	aM = b
	aN = I
	aO = fm
	aP = 965
	aQ = d
	goto y
bZ:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto ce
	}
	iB = m.G20
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, ev, iC)
	a = m.M
	if iD == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ew = Fn278(m, bP)
	a = m.M
	if ew == 0 {
		goto au
	}
	S = ew
	goto ay
q:
	if ar != 0 {
		as = ar
		goto p
	}
	j = 0
	k = ey
	l = d
	goto b
cf:
	iR = m.Env.PyLong_FromLong(m, aq<<8)
	a = m.M
	ar = iR
	goto q
K:
	iQ = m.Env.PyNumber_Lshift(m, w, eC)
	a = m.M
	ar = iQ
	goto q
aC:
	if 72057594037927935 < uint64(co+36028797018963968) {
		goto K
	}
	iP = m.Env.PyLong_FromLongLong(m, co<<8)
	a = m.M
	ar = iP
	goto q
cg:
	if uint32(aq) < 8388608 {
		goto cf
	}
	co = base.I64_extend_i32_u(aq)
	goto aC
b0:
	iM = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[0])))
	eH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eH {
		as = bR
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eH + 1
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[0])))
	as = iO
	goto p
b1:
	eE = bQ & 2
	eF = int32(uint32(bQ) >> 3)
	if eF == 1 {
		goto ch
	}
	if eF != 2 {
		goto ci
	}
	kQ = int64(*(*uint32)(unsafe.Add(a, uint32(w)+16)))
	kR = int64(*(*uint32)(unsafe.Add(a, uint32(w)+12)))
	gD = kQ<<30 | kR
	if eE != 0 {
		goto cj
	}
	gE = gD
ck:
	co = gE
	goto aC
ch:
	eG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if eE != 0 {
		goto cl
	}
	aq = eG
cm:
	if 0 <= aq {
		goto cg
	}
	goto K
ci:
	iI = m.G27
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+48))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+44))
	iL = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, w, eC)
	a = m.M
	ar = iL
	goto q
cj:
	gE = 0 - gD
	goto ck
cl:
	aq = 0 - eG
	goto cm
b2:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto aD
	}
	iU = m.G20
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, eM, iV)
	a = m.M
	if iW != 0 {
		goto cn
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eN
	h = l0
	n = l1
	i = b
	f = eN
	o = 964
	g = d
	goto a
aD:
	bU = Fn278(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	if bU != 0 {
		e = bU
		goto b4
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 964
	g = d
	goto a
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
r:
	q = int32(uint32(a9^-1) >> 31)
	goto c
M:
	if ax != 0 {
		goto co
	}
	q = 1
	goto c
l:
	q = 0
	goto c
N:
	j = 0
	k = 964
	l = d
	goto b
cp:
	jv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = jv - jw
	goto M
d:
	e7 = 0
	if e7 <= H {
		q = H
		goto c
	}
	j = e7
	k = 964
	l = d
	goto b
g:
	A = m.Env.PyObject_RichCompare(m, p, e, int32(5))
	a = m.M
	if A == 0 {
		goto N
	}
	jq = m.G26
	if A == jq {
		goto aE
	}
	jr = m.G14
	if A == jr {
		goto aE
	}
	js = m.G5
	if A != js {
		goto cq
	}
aE:
	jt = m.G26
	a8 = base.B2i32(A == jt)
cr:
	e5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e5 {
		H = a8
		goto d
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e6
	if e6 != 0 {
		H = a8
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	H = a8
	goto d
b5:
	i1 = m.G27
	if au != i1 {
		goto cs
	}
	a6 = 1
	if p == e {
		q = a6
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i2 = m.G27
	if eP != i2 {
		goto ct
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if av != bV {
		goto cu
	}
	aw = int32(uint32(av) >> 3)
cv:
	if aw == 0 {
		q = a6
		goto c
	}
	if aw == 1 {
		goto cp
	}
	eV = aw<<2 + 8
	bX = p + eV
	bY = aw
	bZ = e + eV
cw:
	i3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = i3 - i4
	if uint32(bY) < 2 {
		ax = b0
		goto M
	}
	eW = -4
	if b0 == 0 {
		bX = bX + eW
		bY = bY + -1
		bZ = bZ + eW
		goto cw
	}
	ax = b0
	goto M
b6:
	iZ = m.G27
	if eO != iZ {
		goto g
	}
	i0 = Fn517(m, p, e)
	a = m.M
	H = i0
	goto d
cs:
	jc = m.G33
	if au != jc {
		goto cx
	}
	if p != e {
		goto cy
	}
	q = 1
	goto c
ct:
	i5 = m.G25
	if eP != i5 {
		goto g
	}
	aa = *(*float64)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 15 < uint32(b1) {
		goto cz
	}
	eX = 1
	i6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if base.F64_le(aa, base.F64_convert_i32_s(i6*(eX-b1&3))) != 0 {
		q = eX
		goto c
	}
	goto l
cu:
	eQ = 3
	bW = av & eQ
	eR = bV & eQ
	if !(uint32(bW) <= uint32(eR)) {
		a9 = -1
		goto r
	}
	if !(uint32(eR) <= uint32(bW)) {
		a9 = 1
		goto r
	}
	eS = 3
	eT = int32(uint32(av) >> (uint(eS) % 32))
	eU = (eT - int32(uint32(bV)>>(uint(eS)%32))) * (1 - bW)
	if eU != 0 {
		a9 = eU
		goto r
	}
	aw = eT
	goto cv
cz:
	if uint64(base.I64_reinterpret_f64(aa)<<1) < 18437736874454810624 {
		goto cA
	}
	if base.F64_le(aa, float64(0)) == 0 {
		goto l
	}
	q = a6
	goto c
cA:
	eY = b1 & 3
	if base.F64_ge(aa, float64(0)) == 0 {
		goto cB
	}
	eZ = 1
	if uint32(eZ) < uint32(eY) {
		goto l
	}
	if base.F64_lt(aa, float64(1.073741824e+09)) != 0 {
		q = eZ
		goto c
	}
cC:
	z = m.Env.PyObject_RichCompare(m, p, e, int32(5))
	a = m.M
	if z == 0 {
		goto N
	}
	i7 = m.G26
	if z == i7 {
		goto aF
	}
	i8 = m.G14
	if z == i8 {
		goto aF
	}
	i9 = m.G5
	if z != i9 {
		goto cD
	}
aF:
	ja = m.G26
	a7 = base.B2i32(z == ja)
cE:
	e0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e0 {
		H = a7
		goto d
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e1
	if e1 != 0 {
		H = a7
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	H = a7
	goto d
cB:
	if eY == 0 {
		q = a6
		goto c
	}
	if base.F64_gt(aa, float64(-1.073741824e+09)) != 0 {
		goto l
	}
	goto cC
cD:
	jb = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	a7 = jb
	goto cE
cx:
	jg = m.G42
	if au != jg {
		goto cF
	}
	if p != e {
		goto cG
	}
	q = 1
	goto c
cy:
	jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	je = m.G33
	if jd != je {
		goto g
	}
	e2 = m.Env.PyUnicode_Compare(m, p, e)
	a = m.M
	if e2 != -1 {
		goto cH
	}
	jf = m.Env.PyErr_Occurred(m)
	a = m.M
	if jf != 0 {
		goto N
	}
cH:
	q = int32(uint32(e2^-1) >> 31)
	goto c
cF:
	jl = m.G38
	if au != jl {
		goto g
	}
	if p != e {
		goto cI
	}
	q = 1
	goto c
cG:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jh = m.G42
	if e3 == jh {
		ji = Fn518(m, p, e)
		a = m.M
		q = ji
		goto c
	}
	jj = m.G38
	if e3 != jj {
		goto g
	}
	jk = Fn519(m, p, e)
	a = m.M
	q = jk
	goto c
cI:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jm = m.G38
	if e4 == jm {
		jn = Fn520(m, p, e)
		a = m.M
		q = jn
		goto c
	}
	jo = m.G42
	if e4 != jo {
		goto g
	}
	jp = Fn521(m, p, e)
	a = m.M
	q = jp
	goto c
cq:
	ju = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	a8 = ju
	goto cr
co:
	if av&2 != 0 {
		goto cJ
	}
	e8 = ax
cK:
	a9 = e8
	goto r
cJ:
	e8 = 0 - ax
	goto cK
b7:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto aG
	}
	jz = m.G20
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, fd, jA)
	a = m.M
	if jB != 0 {
		goto cL
	}
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fe
	h = l0
	n = l1
	i = b
	f = fe
	o = 965
	g = d
	goto a
aG:
	b3 = Fn278(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	if b3 != 0 {
		s = b3
		goto b9
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 965
	g = d
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aH:
	if 1073741823 < b5 {
		I = ba
		goto L
	}
	fl = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fl
	if fl != 0 {
		I = ba
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	I = ba
	goto L
s:
	if az != 0 {
		goto cM
	}
	j = 0
	k = 965
	l = d
	goto b
ca:
	jJ = m.G25
	if ff != jJ {
		goto cN
	}
	gH = *(*float64)(unsafe.Add(a, uint32(s)+8))
	jK = m.Env.PyFloat_FromDouble(m, base.F64_add(gH, gH))
	a = m.M
	az = jK
	goto s
cb:
	if b4&-8 != 8 {
		goto cO
	}
	fj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if b4&2 != 0 {
		goto cP
	}
	fk = fj
cQ:
	jE = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(fk)<<1)
	a = m.M
	az = jE
	goto s
cc:
	fi = fh + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	b5 = fi
	ba = s
	goto aH
cO:
	jF = m.G27
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+48))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+8))
	jI = m.T0[jH].(func(*base.Module, int32, int32) int32)(m, fg, s)
	a = m.M
	az = jI
	goto s
cP:
	fk = 0 - fj
	goto cQ
cN:
	jL = m.Env.PyNumber_Multiply(m, fg, s)
	a = m.M
	az = jL
	goto s
cM:
	jM = *(*int32)(unsafe.Add(a, uint32(s)))
	b5 = jM
	ba = az
	goto aH
cd:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jO
	fq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fq {
		goto f
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fr
	if fr != 0 {
		goto f
	}
	fs = b6
	goto av
bL:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto aJ
	}
	jR = m.G20
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_GivenExceptionMatches(m, fv, jS)
	a = m.M
	if jT != 0 {
		goto cR
	}
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fw
	h = l0
	n = l1
	i = b
	f = fw
	o = 969
	g = d
	goto a
aJ:
	b8 = Fn278(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8
	if b8 != 0 {
		aB = b8
		goto bN
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 969
	g = d
	goto a
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bO:
	fy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aK:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fx == 0 {
		goto cS
	}
	jV = m.G27
	jW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[3])))
	if bc != jV {
		goto cT
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b9&1 == 0 {
		goto cU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fA {
		cg = W
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fA + 1
	cg = W
aL:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cg
	f9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < f9 {
		goto aM
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ga
	if ga != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aM:
	U = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	if U != 0 {
		goto cV
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 971
	g = d
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	if T != 0 {
		cg = T
		goto aL
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 970
	g = d
	goto a
aN:
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kg = m.G5
	if t == kg {
		goto cW
	}
	kh = m.G5
	if u == kh {
		goto O
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(fJ) {
		goto cX
	}
	fK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(fK) {
		goto aO
	}
	ki = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fL = ki * (1 - fK&3)
	if fL != 0 {
		goto cY
	}
	fM = *(*int32)(unsafe.Add(a, uint32(t)))
	if fM <= 1073741823 {
		goto cZ
	}
	B = t
e:
	if B != 0 {
		goto c0
	}
	j = bb
	k = 973
	l = d
	goto b
c1:
	fH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if fB != 0 {
		goto c2
	}
	fI = fH
c3:
	kf = m.Env.PyLong_FromLong(m, fI+1)
	a = m.M
	T = kf
	goto m
cS:
	j5 = m.G27
	j6 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	if bc != j5 {
		goto c4
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ca&1 == 0 {
		goto c5
	}
	fE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fE {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fE + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	u = r
	goto aN
cT:
	j2 = m.G25
	if bc != j2 {
		goto c7
	}
	kY = *(*float64)(unsafe.Add(a, uint32(r)+8))
	j3 = m.Env.PyFloat_FromDouble(m, base.F64_add(kY, float64(1)))
	a = m.M
	T = j3
	goto m
cU:
	fB = b9 & 2
	fC = int32(uint32(b9) >> 3)
	if fC == 1 {
		goto c1
	}
	if fC != 2 {
		goto c8
	}
	kS = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	kT = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	gF = kS<<30 | kT
	if fB != 0 {
		goto c9
	}
	gG = gF
da:
	jX = m.Env.PyLong_FromLongLong(m, gG+1)
	a = m.M
	T = jX
	goto m
c8:
	jY = m.G27
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+48))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, r, W)
	a = m.M
	T = j1
	goto m
c9:
	gG = 0 - gF
	goto da
c7:
	j4 = m.Env.PyNumber_InPlaceAdd(m, r, W)
	a = m.M
	T = j4
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	if X != 0 {
		u = X
		goto aN
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 973
	g = d
	goto a
db:
	kb = m.G27
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+48))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+8))
	ke = m.T0[kd].(func(*base.Module, int32, int32) int32)(m, r, fD)
	a = m.M
	X = ke
	goto t
c4:
	j8 = m.G25
	if bc != j8 {
		goto dc
	}
	gI = *(*float64)(unsafe.Add(a, uint32(r)+8))
	j9 = m.Env.PyFloat_FromDouble(m, base.F64_add(gI, gI))
	a = m.M
	X = j9
	goto t
c5:
	if ca&-8 != 8 {
		goto db
	}
	fF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ca&2 != 0 {
		goto dd
	}
	fG = fF
de:
	j7 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(fG)<<1)
	a = m.M
	X = j7
	goto t
dd:
	fG = 0 - fF
	goto de
dc:
	ka = m.Env.PyNumber_Multiply(m, r, fD)
	a = m.M
	X = ka
	goto t
c2:
	fI = 0 - fH
	goto c3
cW:
	kB = m.G5
	kC = m.Env.PyNumber_Subtract(m, kB, u)
	a = m.M
	B = kC
	goto e
O:
	ko = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(ko)+48))
	if fQ == 0 {
		goto u
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if fR == 0 {
		goto u
	}
	kp = m.G39
	fS = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	if kp != fS {
		B = fS
		goto e
	}
	kq = m.G39
	fT = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < fT {
		goto u
	}
	kr = m.G39
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = fU
	if fU != 0 {
		goto u
	}
	ks = m.G39
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45
	kt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ku
	kx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	ky = m.G16
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_Format(m, kz, kx+106444, b)
	a = m.M
	j = bb
	k = 973
	l = d
	goto b
aO:
	km = m.G27
	fO = *(*int32)(unsafe.Add(a, uint32(km)+48))
	if fO == 0 {
		goto O
	}
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if fP == 0 {
		goto O
	}
	kn = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	B = kn
	goto e
cX:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if kl&1 == 0 {
		goto aO
	}
	fN = *(*int32)(unsafe.Add(a, uint32(t)))
	if fN <= 1073741823 {
		goto df
	}
	B = t
	goto e
cY:
	kj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kk = m.Env.PyLong_FromSsize_t(m, kj*(1-fJ&3)-fL)
	a = m.M
	B = kk
	goto e
cZ:
	*(*int32)(unsafe.Add(a, uint32(t))) = fM + 1
	B = t
	goto e
df:
	*(*int32)(unsafe.Add(a, uint32(t))) = fN + 1
	B = t
	goto e
c0:
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fV {
		goto aP
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fW
	if fW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	if bd == cb {
		goto P
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fX {
		goto P
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fY
	if fY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
P:
	Y = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if Y == 0 {
		gn = cb
		gp = d
		goto S
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fZ {
		f0 = cc
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fZ + 1
	kD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f0 = kD
dg:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = f0
	cd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < f1 {
		f2 = cd
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = f1 + 1
	kE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f2 = kE
dh:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = f2
	ce = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < f3 {
		f4 = ce
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = f3 + 1
	kF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f4 = kF
di:
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = f4
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < f5 {
		f6 = cf
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = f5 + 1
	kG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f6 = kG
dj:
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = f6
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if be == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f7 {
		goto Q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f8
	if f8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bj = b
	bk = Y
	goto v
cV:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gb {
		gc = ci
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gb + 1
	kH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gc = kH
dk:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = gc
	cj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gd {
		ge = cj
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gd + 1
	kI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ge = kI
dl:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = ge
	ck = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gf = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gf {
		gg = ck
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gf + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gg = kJ
dm:
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = gg
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gh {
		gi = cl
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gh + 1
	kK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gi = kK
dn:
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = gi
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bf == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gj {
		goto R
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gk
	if gk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bj = b
	bk = U
	goto v
a9:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	gl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gl {
		goto aQ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gm
	if gm != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto aU
}
func Fn2715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	la = *(*int64)(unsafe.Add(a, uint32(hX)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = b3 + 51654
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = b3 + 3522
	*(*int32)(unsafe.Add(a, uint32(v)+92)) = b3 + 106664
	h5 = m.G16
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, b3+106044, v+80)
	a = m.M
g:
	dt = m.G1
	Fn2591(m, dt+51640, 73, dt+2886)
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
	Fn2591(m, g6+51640, dc, g6+2886)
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
	Fn2591(m, g5+51640, J, g5+2886)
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
	cu = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[13])))
	dC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dC {
		dD = cu
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dC + 1
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[13])))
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
	id = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[15])))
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
	Fn2591(m, dB+51640, dz, dB+2886)
	a = m.M
	ck = 0
	cl = dA
	cm = v
	goto aa
G:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[14])))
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
	h4 = m.G33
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
	hZ = Fn2694(m, l3, l1+l2<<2, v+144, cq, v+140, l2, co, hY+51654, cq)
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
	*(*int32)(unsafe.Add(a, uint32(v)+112)) = b1 + 51654
	*(*int32)(unsafe.Add(a, uint32(v)+116)) = b1 + 3522
	*(*int32)(unsafe.Add(a, uint32(v)+124)) = b1 + 106664
	h0 = m.G16
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, b1+106044, v+112)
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
	dI = Fn2716(m, a1, y)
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
	ig = m.G27
	ih = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[16])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[15])))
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
	in = m.G25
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
	ij = m.G27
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
	b4 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[13])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[13])))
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
	iw = m.G25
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
	iK = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[18])))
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
	kg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[15])))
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
	kc = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[15])))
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
	j6 = m.G26
	if aw == j6 {
		goto aD
	}
	j7 = m.G14
	if aw == j7 {
		goto aD
	}
	j8 = m.G5
	if aw != j8 {
		goto bQ
	}
aD:
	j9 = m.G26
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
	j1 = m.G25
	if fj != j1 {
		goto bX
	}
	j2 = Fn2719(m, d, aQ)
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
	jR = m.G27
	jS = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[16])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[13])))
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
	iH = Fn2717(m, iG)
	a = m.M
	bx = iH
	goto u
bA:
	iD = m.G27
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
	iy = m.G26
	if au == iy {
		goto aG
	}
	iz = m.G14
	if au == iz {
		goto aG
	}
	iA = m.G5
	if au != iA {
		goto ce
	}
aG:
	iB = m.G26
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
	iM = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[18])))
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
	iO = m.G25
	if ex != iO {
		goto ch
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iP = m.G25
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
	x = Fn2718(m, w, af, 1)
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
	jm = m.G39
	eS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	if jm != eS {
		ae = eS
		goto e
	}
	jn = m.G39
	eT = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < eT {
		goto v
	}
	jo = m.G39
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = eU
	if eU != 0 {
		goto v
	}
	jp = m.G39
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
	jv = m.G16
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, ju+106444, b+64)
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
	ji = m.G25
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
	jg = m.G27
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
	ja = m.G27
	if ex != ja {
		goto cl
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jb = m.G27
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
	iR = m.G27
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
	iW = m.G25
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
	iY = m.G39
	eF = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	if iY != eF {
		ae = eF
		goto e
	}
	iZ = m.G39
	eG = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < eG {
		goto w
	}
	i0 = m.G39
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = eH
	if eH != 0 {
		goto w
	}
	i1 = m.G39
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
	i7 = m.G16
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, i6+106444, b+48)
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
	jB = m.G27
	jC = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[21])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[13])))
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
	jM = m.G27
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
	jE = m.G27
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+48))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	jH = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, x, e2)
	a = m.M
	bz = jH
	goto x
cz:
	jO = m.G25
	if e7 == jO {
		ln = *(*float64)(unsafe.Add(a, uint32(Z)+8))
		cc = base.F64_eq(ln, float64(0))
		goto S
	}
	jP = m.Env.PyObject_RichCompare(m, Z, e6, int32(2))
	a = m.M
	e8 = Fn2717(m, jP)
	a = m.M
	if e8 < 0 {
		goto b3
	}
	cc = e8
	goto S
b1:
	jY = m.G25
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
	jU = m.G27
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
	j3 = m.G27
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
	fS = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[22])))
	if h == fS {
		goto cJ
	}
	fT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kj = m.G27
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
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[23])))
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
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[24])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[25])))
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
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[19])))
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
	km = m.G25
	if fT == km {
		lp = *(*float64)(unsafe.Add(a, uint32(h)+8))
		cS = base.F64_eq(lp, float64(-1))
		goto aQ
	}
	kn = m.Env.PyObject_RichCompare(m, h, fS, int32(2))
	a = m.M
	fU = Fn2717(m, kn)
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
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, ks+71107, e)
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
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[26])))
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
	kR = m.G16
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+71107, e+16)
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
	kF = m.G27
	kG = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[16])))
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
	kM = m.G25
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
	kI = m.G27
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
	bS = Fn2718(m, ab, bb, 0)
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
	k2 = m.G16
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+71107, e+32)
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
func Fn3214(m *base.Module, l0 int32) int32 {
	a := m.M
	var fU, d, fV, bL, fW, fX, fY, bM, bN, aR, a7, bO, bP, bQ, bR, bS int32
	var bT, a8, fZ, f0, f1, f2, a9, bU, ba, bV, f3, bW, bb, f4, bX, f5 int32
	var bY, bZ, b0, b1, b2, b3, b4, bc, t, as, b5, b6, bd, f6, f7, aa int32
	var aS, S, f8, f9, b7, b8, ga, b9, ca, be, at, gb, gc, bf, aT, bg int32
	var bh, aU, aV, bi, aW, bj, bk, gd, ge, cb, cc, aX, gf, aY, cd, ce int32
	var gg, cf, cg, gh, H, ch, gi, ci, gj, cj, gk, ck, gl, cl, gm, cm int32
	var gn, cn, gp, co, gq, cp, cq, cr, bl, cs, gr, gs, gt, ct, bm, gu int32
	var cu, gv, gw, cv, au, cw, cx, cy, cz, gx, gy, bn, gz, gA, gB, cA int32
	var cB, cC, cD, cE, cF, cG, gC, gD, gE, bo, gF, cH, gG, gH, gI, bp int32
	var gJ, gK, gL, gM, bq, gN, gO, cI, gP, gQ, w, br, gR, cJ, cK, gS int32
	var gT, gU, gV, gW, gX, cL, gY, cM, gZ, T, cN, g0, cO, ab, cP, g1 int32
	var g2, g3, cQ, cR, cS, cT, cU, g4, cV, g5, U, cW, g6, cX, ac, cY int32
	var g7, g8, g9, cZ, c0, c1, c2, c3, ha, bs, hb, V, c4, hc, c5, ad int32
	var c6, hd, he, hf, c7, c8, c9, da, bt, hg, hh, hi, F, db, dc, aZ int32
	var dd, ae, de, hj, hk, hl, df, dg, af, dh, hm, hn, ho, di, dj, dk int32
	var dl, dm, hp, x, hq, W, dn, hr, do, ag, dp, hs, ht, hu, dq, dr int32
	var ds, dt, av, hv, hw, hx, hy, q, aw, du, dv, dw, dx, G, dy, ah int32
	var dz, hz, hA, hB, dA, dB, ai, dC, hC, hD, hE, dD, dE, aj, dF, hF int32
	var hG, hH, dG, dH, ak, dI, hI, hJ, hK, dJ, dK, al, dL, hL, hM, hN int32
	var dM, dN, dO, dP, hO, hP, am, dQ, hQ, hR, an, dR, dS, bu, dT, hS int32
	var hT, hU, dU, dV, hV, hW, ao, hX, hY, hZ, X, dW, dX, dY, h0, h1 int32
	var ap, aq, dZ, d0, d1, d2, y, d3, d4, h2, h3, d5, d6, d7, h4, bv int32
	var a0, d8, N, d9, h5, h6, h7, ea, eb, z, bw, ec, h8, h9, ia, ed int32
	var ib, ic, id, ax, bx, ie, ig, ih, ii, O, ij, ay, ee, ef, ik, il int32
	var im, eg, eh, A, ei, by, ej, in, io, ip, ek, el, iq, ir, is, az int32
	var em, it, iu, iv, iw, P, ix, aA, en, iy, iz, iA, eo, ep, B, bz int32
	var eq, iB, iC, iD, er, iE, iF, iG, aB, bA, iH, iI, iJ, iK, Q, iL int32
	var aC, es, et, iM, iN, iO, eu, ev, u, ew, a1, ex, iP, iQ, iR, ey int32
	var ez, iS, iT, iU, eA, eB, iV, iW, iX, aD, eC, iY, iZ, i0, i1, R int32
	var i2, aE, eD, i3, i4, i5, eE, eF, eG, i6, i7, j, C, bB, eH, i8 int32
	var i9, ja, eI, jb, jc, jd, aF, bC, je, jf, jg, jh, I, ji, aG, jj int32
	var jk, jl, eJ, jm, jn, eK, eL, eM, eN, r, eO, aH, eP, jo, jp, jq int32
	var eQ, eR, jr, js, jt, eS, eT, ju, jv, jw, eU, eV, jx, jy, jz, aI int32
	var jA, eW, jB, jC, jD, J, jE, aJ, jF, jG, jH, eX, jI, jJ, eY, eZ int32
	var e0, e1, jK, jL, Y, jM, e2, jN, jO, jP, e3, e4, e5, e6, e7, jQ int32
	var jR, e, v, a2, e8, jS, jT, jU, e9, jV, jW, jX, fa, jY, jZ, j0 int32
	var aK, bD, j1, j2, j3, j4, K, j5, aL, j6, j7, j8, fb, j9, ka, fc int32
	var fd, fe, ff, s, fg, aM, fh, kb, kc, kd, fi, fj, ke, kf, kg, fk int32
	var fl, kh, ki, kj, fm, fn, kk, kl, km, aN, kn, fo, ko, kp, kq, L int32
	var kr, aO, ks, kt, ku, fp, kv, kw, fq, fr, fs, ft, kx, ky, Z, kz int32
	var fu, kA, kB, kC, fv, fw, fx, fy, ar, fz, kD, kE, kF, fA, fB, D int32
	var E, a3, a4, a5, k, f, l, n, fC, fD, g, h, i, fE, fF, aP int32
	var aQ, o, p, bE, fG, fH, fI, bF, bG, fJ, fK, kG, kH, kI, bH, bI int32
	var fL, fM, fN, fO, b, c, kJ, fP, kK, kL, bJ, fQ, a6, kM, fR, fS int32
	var kN, kO, kP, kQ, kR, kS, fT, bK int32
	var kT int64
	_, _, _, _, _, _, _, _, _, _, _ = f3, ij, ix, iL, i2, ji, jE, jM, j5, kr, kz
	fU = m.G0
	d = fU - 256
	m.G0 = d
	fV = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[27])))
	if bL == 0 {
		goto am
	}
	if bL != l0 {
		goto an
	}
	bK = 0
t:
	m.G0 = d + 256
	return bK
am:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bM + 1
ao:
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[27]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[28]))) = aR
	a7 = 0
	if aR != 0 {
		goto ap
	}
	b = a7
	c = 1
a:
	kJ = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[27])))
	if fP == 0 {
		goto aq
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[28])))
	if b^1|base.B2i32(kL == 0) != 0 {
		a6 = fP
		goto ar
	}
	bJ = m.G1
	Fn3230(m, bJ+11875, c, bJ+1058)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[27])))
	if fQ == 0 {
		goto h
	}
	a6 = fQ
ar:
	kM = m.G1
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[27]))) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fR {
		goto h
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fS
	if fS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
h:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[27])))
	if kS != 0 {
		goto as
	}
	fT = -1
at:
	bK = fT
	goto t
an:
	fW = m.G1
	fX = m.G6
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	m.Env.PyErr_SetString(m, fY, fW+99798)
	a = m.M
	bK = -1
	goto t
ap:
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO + 1
au:
	bP = m.G1
	bQ = m.Env.PyImport_AddModuleRef(m, bP+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[29]))) = bQ
	if bQ == 0 {
		b = a7
		c = 1
		goto a
	}
	bR = m.G1
	bS = m.Env.PyImport_AddModuleRef(m, bR+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[30]))) = bS
	if bS == 0 {
		b = a7
		c = 1
		goto a
	}
	bT = 0
	a8 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[27])))
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[29])))
	f1 = m.Env.PyObject_SetAttrString(m, fZ, a8+87812, f0)
	a = m.M
	if !(bT <= f1) {
		b = bT
		c = 1
		goto a
	}
	f2 = m.G7
	a9 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if a9&-65536 == 51314688 {
		goto av
	}
	bU = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(a9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(a9)>>(uint(bU)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ba + 11880
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ba + 57452
	bV = d + 48
	f3 = m.Env.PyOS_snprintf(m, bV, int32(200), ba+78831, d+bU)
	a = m.M
	bW = 1
	bb = 0
	f4 = m.Env.PyErr_WarnEx(m, bb, bV, bW)
	a = m.M
	if f4 < bb {
		b = bb
		c = bW
		goto a
	}
av:
	bX = 0
	f5 = m.G1
	bY = m.Env.PyTuple_New(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[31]))) = bY
	if bY == 0 {
		b = bX
		c = 1
		goto a
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, b0+106664, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[32]))) = b1
	if b1 == 0 {
		b = bZ
		c = 1
		goto a
	}
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyUnicode_FromStringAndSize(m, b3+106664, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[33]))) = b4
	if b4 == 0 {
		b = b2
		c = 1
		goto a
	}
	bc = 0
	t = m.Env.PyBytes_FromStringAndSize(m, bc, int32(1541))
	a = m.M
	if t == bc {
		b = bc
		c = 1
		goto a
	}
	as = t + 16
	b5 = 0
	b6 = b5
	bd = b5
aw:
	f6 = m.G1
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6+273520+bd))))
	aa = b6
	aS = f7 | 65280
	S = bd + 1
ax:
	if aS&1 == 0 {
		goto ay
	}
	f8 = m.G1
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8+273520+S))))
	*(*uint8)(unsafe.Add(a, uint32(as+aa))) = uint8(f9)
	b7 = 1
	aU = aa + b7
	aV = S + b7
az:
	if 1541 <= uint32(aU) {
		goto aA
	}
	if aS&512 == 0 {
		b6 = aU
		bd = aV
		goto aw
	}
	aa = aU
	aS = int32(uint32(aS) >> 1)
	S = aV
	goto ax
aA:
	if aV != 1036 {
		goto aB
	}
	bi = 0
	aW = bi
	bj = bi
	bk = bi
aC:
	gd = m.G1
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+273136+aW))))
	cb = ge & 63
	cc = 0
	aX = m.Env.PyUnicode_DecodeUTF8(m, as+bj, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aX
	if aX == cc {
		aY = aX
		goto u
	}
	if uint32(bk) < 11 {
		aY = aX
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aY = gf
u:
	if aY != 0 {
		goto aD
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	b = 0
	c = 1
	goto a
ay:
	b8 = S + 2
	ga = m.G1
	b9 = ga + 273520 + S
	ca = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	be = ca & 255
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b9+1))))
	if ca <= -1 {
		goto aE
	}
	bf = b8
	aT = at
	bg = be
w:
	bh = aT + 3
	if bh == 0 {
		goto aF
	}
	base.MemoryCopy(m, as+aa, as+(aa-(bg+aT))+-3, bh)
aF:
	aU = bh + aa
	aV = bf
	goto az
aE:
	if !(base.I32_extend8_s(at) < 0) {
		bf = b8
		aT = at & 31
		bg = at<<2&384 + be
		goto w
	}
	gb = m.G1
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb+273520+S+2))))
	bf = S + 3
	aT = gc
	bg = at<<7&16256 + be
	goto w
x:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = fN
	c = fO
	goto a
aB:
	kG = m.G1
	kH = m.G6
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.Env.PyErr_SetString(m, kI, kG+77335)
	a = m.M
	bH = 1
	bI = 0
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fL {
		b = bI
		c = bH
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	if fM != 0 {
		b = bI
		c = bH
		goto a
	}
	fN = bI
	fO = bH
	goto x
aG:
	gh = m.G1
	H = as + cf
	ch = m.Env.PyBytes_FromStringAndSize(m, H, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[34]))) = ch
	if ch == 0 {
		goto g
	}
	gi = m.G1
	ci = m.Env.PyBytes_FromStringAndSize(m, H+2, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[35]))) = ci
	if ci == 0 {
		goto g
	}
	gj = m.G1
	cj = m.Env.PyBytes_FromStringAndSize(m, H+103, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[36]))) = cj
	if cj == 0 {
		goto g
	}
	gk = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, H+146, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[37]))) = ck
	if ck == 0 {
		goto g
	}
	gl = m.G1
	cl = m.Env.PyBytes_FromStringAndSize(m, H+208, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[38]))) = cl
	if cl == 0 {
		goto g
	}
	gm = m.G1
	cm = m.Env.PyBytes_FromStringAndSize(m, H+239, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[39]))) = cm
	if cm == 0 {
		goto g
	}
	gn = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, H+253, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[40]))) = cn
	if cn == 0 {
		goto g
	}
	gp = m.G1
	co = m.Env.PyBytes_FromStringAndSize(m, H+277, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[41]))) = co
	if co == 0 {
		goto g
	}
	gq = m.G1
	cp = m.Env.PyBytes_FromStringAndSize(m, H+289, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[42]))) = cp
	if cp == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	bl = 160
aH:
	cs = 1
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr+930868+bl)))
	gt = m.Env.PyObject_Hash(m, gs)
	a = m.M
	if gt == -1 {
		goto aI
	}
	ct = bl + 4
	if ct == 580 {
		goto aJ
	}
	bl = ct
	goto aH
aD:
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(gg+930868+aW+160))) = aY
	cf = bj + cb
	cg = bk + 1
	if cg != 96 {
		aW = aW + 4
		bj = cf
		bk = cg
		goto aC
	}
	goto aG
g:
	bF = 1
	bG = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fJ {
		b = bG
		c = bF
		goto a
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fK
	if fK == 0 {
		fN = bG
		fO = bF
		goto x
	}
	b = bG
	c = bF
	goto a
aJ:
	bm = 0
	gu = m.G1
	cu = m.Env.PyLong_FromLong(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[43]))) = cu
	if cu == bm {
		b = bm
		c = cs
		goto a
	}
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv != 0 {
		goto e
	}
	gw = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = gw
	cv = 1
	au = m.Env.PyTuple_Pack(m, cv, d)
	a = m.M
	if au == 0 {
		goto aK
	}
	cw = m.G1
	cx = Fn3215(m, 0, cw+747488, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[44]))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cy {
		bn = cx
		goto aL
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cz
	if cz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aM:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[44])))
	bn = gy
aL:
	if bn != 0 {
		cA = bn
		goto z
	}
aK:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto aN
	}
	b = cv
	c = 1
	goto a
aI:
	b = 0
	c = cs
	goto a
e:
	fI = 1
	b = fI
	c = fI
	goto a
z:
	cB = m.G1
	cC = 0
	cD = Fn3215(m, cA, cB+747576, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[45]))) = cD
	if cD == cC {
		goto aO
	}
	cE = m.G1
	cF = 0
	cG = Fn3215(m, cF, cE+747596, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[46]))) = cG
	if cG != 0 {
		goto aP
	}
aO:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC != 0 {
		goto e
	}
aP:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD != 0 {
		goto e
	}
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE != 0 {
		goto e
	}
	bo = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[44])))
	cH = Fn3215(m, gF, bo+748176, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[47]))) = cH
	if cH != 0 {
		goto aQ
	}
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG != 0 {
		goto e
	}
aQ:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[48])))
	if gI == 0 {
		goto aR
	}
	bp = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[27])))
	gK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[49])))
	gL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[50])))
	gM = m.Env.PyObject_SetAttr(m, gJ, gK, gL)
	a = m.M
	if gM < 0 {
		goto e
	}
aR:
	bq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bq == 0 {
		goto e
	}
	gN = m.G1
	gO = m.Env.PyDict_GetItemString(m, bq, gN+11880)
	a = m.M
	if gO != 0 {
		goto aS
	}
	cI = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[27])))
	gQ = m.Env.PyDict_SetItemString(m, bq, cI+11880, gP)
	a = m.M
	if gQ < 0 {
		goto e
	}
aS:
	w = m.G1
	br = m.G9
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[54]))) = w + 931404
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55]))) = w + 931320
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56]))) = w + 931292
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gR
	cJ = 1
	cK = m.Env.PyTuple_FromArray(m, d+48, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58]))) = cK
	if cK != 0 {
		goto aT
	}
	b = cJ
	c = 1
	goto a
aN:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[44])))
	cA = gB
	goto z
aT:
	gS = Fn3216(m)
	a = m.M
	if gS < 0 {
		goto e
	}
	gT = Fn3217(m)
	a = m.M
	if gT < 0 {
		goto e
	}
	gU = Fn3218(m)
	a = m.M
	if gU < 0 {
		goto e
	}
	gV = Fn3219(m)
	a = m.M
	if gV < 0 {
		goto e
	}
	gW = Fn3220(m)
	a = m.M
	if gW < 0 {
		goto e
	}
	gX = Fn3221(m)
	a = m.M
	if gX < 0 {
		goto e
	}
	cL = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gY
	cM = 1
	gZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[60])))
	T = Fn3222(m, gZ, d+48, cM)
	a = m.M
	if T == 0 {
		b = cM
		c = 1
		goto a
	}
	cN = 1
	g0 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[59])))
	ab = Fn3223(m, T, cO)
	a = m.M
	if ab == 0 {
		D = cN
		E = T
		goto f
	}
	cP = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[28])))
	g3 = m.Env.PyDict_SetItem(m, g2, cO, ab)
	a = m.M
	if g3 < cP {
		k = cN
		f = T
		l = cP
		n = ab
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cS {
		goto B
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cT
	if cT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	cU = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g4
	cV = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[62])))
	U = Fn3222(m, g5, d+48, cV)
	a = m.M
	if U != 0 {
		goto aU
	}
	b = cV
	c = 2
	goto a
d:
	bE = 1
	fG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fG {
		b = bE
		c = o
		goto a
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fH
	if fH != 0 {
		b = bE
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = bE
	c = o
	goto a
i:
	if aQ != 0 {
		o = aP
		p = aQ
		goto d
	}
	b = 1
	c = aP
	goto a
c:
	fE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fE {
		aP = g
		aQ = h
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fF
	if fF != 0 {
		aP = g
		aQ = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aP = g
	aQ = h
	goto i
b:
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fC {
		goto C
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if n == 0 {
		aP = k
		aQ = l
		goto i
	}
	g = k
	h = l
	i = n
	goto c
j:
	k = a3
	f = a4
	l = a5
	n = 0
	goto b
f:
	a3 = D
	a4 = E
	a5 = 0
	goto j
aU:
	cW = 2
	g6 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[61])))
	ac = Fn3223(m, U, cX)
	a = m.M
	if ac == 0 {
		D = cW
		E = U
		goto f
	}
	cY = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[28])))
	g9 = m.Env.PyDict_SetItem(m, g8, cX, ac)
	a = m.M
	if g9 < cY {
		k = cW
		f = U
		l = cY
		n = ac
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c1 {
		goto E
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c2
	if c2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	c3 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ha
	bs = 1
	hb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[64])))
	V = Fn3222(m, hb, d+48, bs)
	a = m.M
	if V == 0 {
		b = bs
		c = 3
		goto a
	}
	c4 = 3
	hc = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[63])))
	ad = Fn3223(m, V, c5)
	a = m.M
	if ad == 0 {
		D = c4
		E = V
		goto f
	}
	c6 = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[28])))
	hf = m.Env.PyDict_SetItem(m, he, c5, ad)
	a = m.M
	if hf < c6 {
		k = c4
		f = V
		l = c6
		n = ad
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c7 {
		goto F
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	if c8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto G
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	bt = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[67])))
	F = Fn3222(m, hi, d+48, 2)
	a = m.M
	if F == 0 {
		b = bs
		c = 4
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[66])))
	aZ = 4
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[65])))
	ae = Fn3223(m, F, dd)
	a = m.M
	if ae == 0 {
		D = aZ
		E = F
		goto f
	}
	de = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[28])))
	hl = m.Env.PyDict_SetItem(m, hk, dd, ae)
	a = m.M
	if hl < de {
		k = aZ
		f = F
		l = de
		n = ae
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < df {
		goto H
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dg
	if dg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	af = Fn3223(m, F, dc)
	a = m.M
	if af == 0 {
		D = aZ
		E = F
		goto f
	}
	dh = 0
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[28])))
	ho = m.Env.PyDict_SetItem(m, hn, dc, af)
	a = m.M
	if ho < dh {
		k = aZ
		f = F
		l = dh
		n = af
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dk {
		goto J
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dl
	if dl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	dm = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hp
	x = 1
	hq = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[69])))
	W = Fn3222(m, hq, d+48, x)
	a = m.M
	if W == 0 {
		b = x
		c = 8
		goto a
	}
	dn = 8
	hr = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[68])))
	ag = Fn3223(m, W, do)
	a = m.M
	if ag == 0 {
		D = dn
		E = W
		goto f
	}
	dp = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[28])))
	hu = m.Env.PyDict_SetItem(m, ht, do, ag)
	a = m.M
	if hu < dp {
		k = dn
		f = W
		l = dp
		n = ag
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	ds = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ds {
		goto L
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dt
	if dt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
L:
	av = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hx
	kT = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = kT
	hy = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[74])))
	q = Fn3222(m, hy, d+48, 5)
	a = m.M
	if q == 0 {
		b = x
		c = 9
		goto a
	}
	aw = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[75])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[73])))
	dw = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[72])))
	dx = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[71])))
	G = 9
	dy = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[70])))
	ah = Fn3223(m, q, dy)
	a = m.M
	if ah == 0 {
		D = G
		E = q
		goto f
	}
	dz = 0
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[28])))
	hB = m.Env.PyDict_SetItem(m, hA, dy, ah)
	a = m.M
	if hB < dz {
		k = G
		f = q
		l = dz
		n = ah
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dA {
		goto M
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dB
	if dB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	ai = Fn3223(m, q, dx)
	a = m.M
	if ai == 0 {
		D = G
		E = q
		goto f
	}
	dC = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[28])))
	hE = m.Env.PyDict_SetItem(m, hD, dx, ai)
	a = m.M
	if hE < dC {
		k = G
		f = q
		l = dC
		n = ai
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dD {
		goto N
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dE
	if dE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
N:
	aj = Fn3223(m, q, dw)
	a = m.M
	if aj == 0 {
		D = G
		E = q
		goto f
	}
	dF = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[28])))
	hH = m.Env.PyDict_SetItem(m, hG, dw, aj)
	a = m.M
	if hH < dF {
		k = G
		f = q
		l = dF
		n = aj
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dG {
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dH
	if dH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	ak = Fn3223(m, q, dv)
	a = m.M
	if ak == 0 {
		D = G
		E = q
		goto f
	}
	dI = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[28])))
	hK = m.Env.PyDict_SetItem(m, hJ, dv, ak)
	a = m.M
	if hK < dI {
		k = G
		f = q
		l = dI
		n = ak
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dJ {
		goto P
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dK
	if dK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	al = Fn3223(m, q, du)
	a = m.M
	if al == 0 {
		D = G
		E = q
		goto f
	}
	dL = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[28])))
	hN = m.Env.PyDict_SetItem(m, hM, du, al)
	a = m.M
	if hN < dL {
		k = G
		f = q
		l = dL
		n = al
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dM {
		goto Q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dN
	if dN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dO {
		goto R
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dP
	if dP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[63])))
	am = Fn3224(m, hP)
	a = m.M
	if am == 0 {
		b = x
		c = 13
		goto a
	}
	dQ = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[76])))
	hR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[31])))
	an = Fn3225(m, am, hQ, hR)
	a = m.M
	if an == 0 {
		a3 = 13
		a4 = am
		a5 = 0
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dR {
		goto S
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dS
	if dS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	bu = 0
	dT = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[28])))
	hT = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[77])))
	hU = m.Env.PyDict_SetItem(m, hS, hT, an)
	a = m.M
	if !(bu <= hU) {
		g = 13
		h = bu
		i = an
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dU {
		goto T
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dV
	if dV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[63])))
	ao = Fn3224(m, hW)
	a = m.M
	if ao == 0 {
		b = x
		c = 16
		goto a
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[78])))
	hZ = m.G5
	X = Fn3225(m, ao, hY, hZ)
	a = m.M
	if X == 0 {
		g = 16
		h = bu
		i = ao
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dW {
		goto U
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dX
	if dX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	dY = 16
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[77])))
	ap = Fn3224(m, h1)
	a = m.M
	if ap == 0 {
		k = dY
		f = X
		l = 0
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	aq = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if aq == 0 {
		k = dY
		f = X
		l = 0
		n = ap
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto V
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto W
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	y = Fn3226(m, aq)
	a = m.M
	if y == 0 {
		o = 15
		p = aq
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d3 {
		goto X
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d4
	if d4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h3 = m.G13
	if h2 != h3 {
		goto aV
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if d5 <= 1073741823 {
		goto aW
	}
	N = y
k:
	d9 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[28])))
	h6 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[79])))
	h7 = m.Env.PyDict_SetItem(m, h5, h6, N)
	a = m.M
	if 0 <= h7 {
		goto aX
	}
	o = 14
	p = N
	goto d
Y:
	if 1073741823 < bv {
		N = a0
		goto k
	}
	d8 = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d8
	if d8 != 0 {
		N = a0
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	N = a0
	goto k
aV:
	d7 = m.Env.PySequence_Tuple(m, y)
	a = m.M
	if d7 != 0 {
		goto aY
	}
	g = 14
	h = 0
	i = y
	goto c
aW:
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	bv = d6
	a0 = y
	goto Y
aY:
	h4 = *(*int32)(unsafe.Add(a, uint32(y)))
	bv = h4
	a0 = d7
	goto Y
aX:
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ea {
		goto Z
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eb
	if eb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		b = x
		c = 21
		goto a
	}
	bw = 21
	ec = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[57])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[80])))
	ia = m.Env.PyDict_SetItem(m, z, h8, h9)
	a = m.M
	if ia < 0 {
		o = bw
		p = z
		goto d
	}
	ed = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[81])))
	ic = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[82])))
	id = m.Env.PyDict_SetItem(m, z, ib, ic)
	a = m.M
	if id < 0 {
		o = bw
		p = z
		goto d
	}
	ax = m.G1
	bx = 0
	ie = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[83])))
	ig = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[84])))
	ih = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[28])))
	ii = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[85])))
	O = Fn3227(m, ax+747360, bx, ie, bx, ig, ih, ii)
	a = m.M
	if O == bx {
		o = bw
		p = z
		goto d
	}
	ij = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = z
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
	if ay == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	ee = 0
	ef = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[28])))
	il = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[83])))
	im = m.Env.PyDict_SetItem(m, ik, il, O)
	a = m.M
	if !(ee <= im) {
		g = 21
		h = ee
		i = O
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		b = x
		c = 32
		goto a
	}
	ei = 0
	by = 32
	ej = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[86])))
	io = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[80])))
	ip = m.Env.PyDict_SetItem(m, A, in, io)
	a = m.M
	if ip < ei {
		g = by
		h = ei
		i = A
		goto c
	}
	ek = 0
	el = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[81])))
	ir = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[80])))
	is = m.Env.PyDict_SetItem(m, A, iq, ir)
	a = m.M
	if is < ek {
		g = by
		h = ek
		i = A
		goto c
	}
	az = m.G1
	em = 0
	it = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[87])))
	iu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[84])))
	iv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[28])))
	iw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[88])))
	P = Fn3227(m, az+747376, em, it, em, iu, iv, iw)
	a = m.M
	if P == 0 {
		g = by
		h = 0
		i = A
		goto c
	}
	ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = A
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
	if aA == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	en = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[28])))
	iz = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[87])))
	iA = m.Env.PyDict_SetItem(m, iy, iz, P)
	a = m.M
	if !(0 <= iA) {
		o = 32
		p = P
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eo {
		goto ab
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ep
	if ep != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		b = x
		c = 39
		goto a
	}
	bz = 39
	eq = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[89])))
	iC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[90])))
	iD = m.Env.PyDict_SetItem(m, B, iB, iC)
	a = m.M
	if iD < 0 {
		o = bz
		p = B
		goto d
	}
	er = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[81])))
	iF = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[91])))
	iG = m.Env.PyDict_SetItem(m, B, iE, iF)
	a = m.M
	if iG < 0 {
		o = bz
		p = B
		goto d
	}
	aB = m.G1
	bA = 0
	iH = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[92])))
	iI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[84])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[28])))
	iK = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[93])))
	Q = Fn3227(m, aB+747392, bA, iH, bA, iI, iJ, iK)
	a = m.M
	if Q == bA {
		o = bz
		p = B
		goto d
	}
	iL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = B
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC + 1
	if aC == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	es = 0
	et = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[28])))
	iN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[92])))
	iO = m.Env.PyDict_SetItem(m, iM, iN, Q)
	a = m.M
	if !(es <= iO) {
		g = 39
		h = es
		i = Q
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		b = x
		c = 53
		goto a
	}
	ew = 0
	a1 = 53
	ex = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[94])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[70])))
	iR = m.Env.PyDict_SetItem(m, u, iP, iQ)
	a = m.M
	if iR < ew {
		g = a1
		h = ew
		i = u
		goto c
	}
	ey = 0
	ez = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[57])))
	iT = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[80])))
	iU = m.Env.PyDict_SetItem(m, u, iS, iT)
	a = m.M
	if iU < ey {
		g = a1
		h = ey
		i = u
		goto c
	}
	eA = 0
	eB = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[81])))
	iW = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[70])))
	iX = m.Env.PyDict_SetItem(m, u, iV, iW)
	a = m.M
	if iX < eA {
		g = a1
		h = eA
		i = u
		goto c
	}
	aD = m.G1
	eC = 0
	iY = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[95])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[84])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[28])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[96])))
	R = Fn3227(m, aD+747408, eC, iY, eC, iZ, i0, i1)
	a = m.M
	if R == 0 {
		g = a1
		h = 0
		i = u
		goto c
	}
	i2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	if aE == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	eD = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[28])))
	i4 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[95])))
	i5 = m.Env.PyDict_SetItem(m, i3, i4, R)
	a = m.M
	if !(0 <= i5) {
		o = 53
		p = R
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eE {
		goto ad
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eF
	if eF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ad:
	eG = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[97])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[84])))
	j = Fn3228(m, i6, i7)
	a = m.M
	if j == 0 {
		b = x
		c = 61
		goto a
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		o = 62
		p = j
		goto d
	}
	bB = 62
	eH = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[94])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[70])))
	ja = m.Env.PyDict_SetItem(m, C, i8, i9)
	a = m.M
	if ja < 0 {
		g = bB
		h = j
		i = C
		goto c
	}
	eI = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[81])))
	jc = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[82])))
	jd = m.Env.PyDict_SetItem(m, C, jb, jc)
	a = m.M
	if jd < 0 {
		g = bB
		h = j
		i = C
		goto c
	}
	aF = m.G1
	bC = 0
	je = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[98])))
	jf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[84])))
	jg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[28])))
	jh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[99])))
	I = Fn3227(m, aF+747424, bC, je, bC, jf, jg, jh)
	a = m.M
	if I == bC {
		g = bB
		h = j
		i = C
		goto c
	}
	ji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = C
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aG + 1
	if aG == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	jj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jk = m.G9
	jl = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[100])))
	if jj != jk {
		goto aZ
	}
	jm = m.Env.PyDict_SetItem(m, j, eJ, I)
	a = m.M
	eK = jm
a0:
	eL = 0
	if eL <= eK {
		goto a1
	}
	k = 62
	f = I
	l = j
	n = eL
	goto b
aZ:
	jn = m.Env.PyObject_SetItem(m, j, eJ, I)
	a = m.M
	eK = jn
	goto a0
a1:
	eM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eM {
		goto ae
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eN
	if eN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		o = 65
		p = j
		goto d
	}
	eO = 0
	aH = 65
	eP = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[101])))
	jp = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[73])))
	jq = m.Env.PyDict_SetItem(m, r, jo, jp)
	a = m.M
	if jq < eO {
		k = aH
		f = r
		l = j
		n = eO
		goto b
	}
	eQ = 0
	eR = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[102])))
	js = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[72])))
	jt = m.Env.PyDict_SetItem(m, r, jr, js)
	a = m.M
	if jt < eQ {
		k = aH
		f = r
		l = j
		n = eQ
		goto b
	}
	eS = 0
	eT = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[103])))
	jv = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[75])))
	jw = m.Env.PyDict_SetItem(m, r, ju, jv)
	a = m.M
	if jw < eS {
		k = aH
		f = r
		l = j
		n = eS
		goto b
	}
	eU = 0
	eV = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[81])))
	jy = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[82])))
	jz = m.Env.PyDict_SetItem(m, r, jx, jy)
	a = m.M
	if jz < eU {
		k = aH
		f = r
		l = j
		n = eU
		goto b
	}
	aI = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[104])))
	eW = 0
	jB = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[84])))
	jC = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[28])))
	jD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[105])))
	J = Fn3227(m, aI+747440, 8, jA, eW, jB, jC, jD)
	a = m.M
	if J == eW {
		a3 = aH
		a4 = r
		a5 = j
		goto j
	}
	jE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = r
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ + 1
	if aJ == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	jF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jG = m.G9
	jH = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[106])))
	if jF != jG {
		goto a2
	}
	jI = m.Env.PyDict_SetItem(m, j, eX, J)
	a = m.M
	eY = jI
a3:
	if 0 <= eY {
		goto a4
	}
	g = 65
	h = j
	i = J
	goto c
a2:
	jJ = m.Env.PyObject_SetItem(m, j, eX, J)
	a = m.M
	eY = jJ
	goto a3
a4:
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto af
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	e1 = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[97])))
	jL = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[31])))
	Y = Fn3229(m, jK, jL, j)
	a = m.M
	if Y == 0 {
		o = 61
		p = j
		goto d
	}
	jM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	e2 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[28])))
	jO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[97])))
	jP = m.Env.PyDict_SetItem(m, jN, jO, Y)
	a = m.M
	if !(0 <= jP) {
		g = 61
		h = j
		i = Y
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto ag
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e4
	if e4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	e7 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[107])))
	jR = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[84])))
	e = Fn3228(m, jQ, jR)
	a = m.M
	if e == 0 {
		b = x
		c = 74
		goto a
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		o = 75
		p = e
		goto d
	}
	a2 = 75
	e8 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[94])))
	jT = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[70])))
	jU = m.Env.PyDict_SetItem(m, v, jS, jT)
	a = m.M
	if jU < 0 {
		g = a2
		h = e
		i = v
		goto c
	}
	e9 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[57])))
	jW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[80])))
	jX = m.Env.PyDict_SetItem(m, v, jV, jW)
	a = m.M
	if jX < 0 {
		g = a2
		h = e
		i = v
		goto c
	}
	fa = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[81])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[82])))
	j0 = m.Env.PyDict_SetItem(m, v, jY, jZ)
	a = m.M
	if j0 < 0 {
		g = a2
		h = e
		i = v
		goto c
	}
	aK = m.G1
	bD = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[108])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[84])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[28])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[109])))
	K = Fn3227(m, aK+747456, bD, j1, bD, j2, j3, j4)
	a = m.M
	if K == bD {
		g = a2
		h = e
		i = v
		goto c
	}
	j5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = v
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	if aL == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j7 = m.G9
	j8 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[100])))
	if j6 != j7 {
		goto a5
	}
	j9 = m.Env.PyDict_SetItem(m, e, fb, K)
	a = m.M
	fc = j9
a6:
	fd = 0
	if fd <= fc {
		goto a7
	}
	k = 75
	f = K
	l = e
	n = fd
	goto b
a5:
	ka = m.Env.PyObject_SetItem(m, e, fb, K)
	a = m.M
	fc = ka
	goto a6
a7:
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fe {
		goto ai
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ff
	if ff != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		o = 78
		p = e
		goto d
	}
	fg = 0
	aM = 78
	fh = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[101])))
	kc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[73])))
	kd = m.Env.PyDict_SetItem(m, s, kb, kc)
	a = m.M
	if kd < fg {
		k = aM
		f = s
		l = e
		n = fg
		goto b
	}
	fi = 0
	fj = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[102])))
	kf = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[72])))
	kg = m.Env.PyDict_SetItem(m, s, ke, kf)
	a = m.M
	if kg < fi {
		k = aM
		f = s
		l = e
		n = fi
		goto b
	}
	fk = 0
	fl = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[103])))
	ki = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[75])))
	kj = m.Env.PyDict_SetItem(m, s, kh, ki)
	a = m.M
	if kj < fk {
		k = aM
		f = s
		l = e
		n = fk
		goto b
	}
	fm = 0
	fn = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[81])))
	kl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[82])))
	km = m.Env.PyDict_SetItem(m, s, kk, kl)
	a = m.M
	if km < fm {
		k = aM
		f = s
		l = e
		n = fm
		goto b
	}
	aN = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[110])))
	fo = 0
	ko = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[84])))
	kp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[28])))
	kq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[111])))
	L = Fn3227(m, aN+747472, 8, kn, fo, ko, kp, kq)
	a = m.M
	if L == fo {
		a3 = aM
		a4 = s
		a5 = e
		goto j
	}
	kr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = s
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
	if aO == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	ks = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kt = m.G9
	ku = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[106])))
	if ks != kt {
		goto a8
	}
	kv = m.Env.PyDict_SetItem(m, e, fp, L)
	a = m.M
	fq = kv
a9:
	if 0 <= fq {
		goto ba
	}
	g = 78
	h = e
	i = L
	goto c
a8:
	kw = m.Env.PyObject_SetItem(m, e, fp, L)
	a = m.M
	fq = kw
	goto a9
ba:
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fr {
		goto aj
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fs
	if fs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	ft = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[107])))
	ky = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[31])))
	Z = Fn3229(m, kx, ky, e)
	a = m.M
	if Z == 0 {
		o = 74
		p = e
		goto d
	}
	kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	fu = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[28])))
	kB = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[107])))
	kC = m.Env.PyDict_SetItem(m, kA, kB, Z)
	a = m.M
	if !(0 <= kC) {
		g = 74
		h = e
		i = Z
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fv {
		goto ak
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fw
	if fw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fx {
		goto al
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fy
	if fy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		goto e
	}
	fz = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[28])))
	kE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[112])))
	kF = m.Env.PyDict_SetItem(m, kD, kE, ar)
	a = m.M
	if !(0 <= kF) {
		o = 1
		p = ar
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fA {
		goto h
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fB
	if fB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto h
aq:
	kN = m.Env.PyErr_Occurred(m)
	a = m.M
	if kN != 0 {
		goto h
	}
	kO = m.G1
	kP = m.G3
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	m.Env.PyErr_SetString(m, kQ, kO+11875)
	a = m.M
	goto h
as:
	fT = 0
	goto at
}
func Fn4609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, gX, b, gY, be, bf, cd, gZ, g0, V, a4, g1, g2, g3, a5, ce int32
	var ar, g4, cf, g5, cg, g6, a6, g7, g8, g9, ch, ci, ha, r, cj, hb int32
	var bg, hc, as, ck, cl, hd, he, hf, cm, C, hg, cn, hh, co, hi, hj int32
	var s, cp, cq, cr, hk, bh, hl, at, cs, ct, hm, hn, ho, cu, D, hp int32
	var hq, bi, bj, cv, cw, cx, cy, au, X, cz, cA, av, cB, cC, cD, cE int32
	var hr, hs, bk, bl, cF, cG, cH, cI, aw, cJ, Y, cK, t, cL, cM, cN int32
	var cO, cP, cQ, a7, bm, ht, hu, hv, hw, cR, cS, cT, cU, cV, cW, cX int32
	var hx, bn, hy, ax, cY, cZ, hz, hA, hB, c0, c1, E, hC, c2, hD, c3 int32
	var hE, hF, u, c4, c5, c6, hG, bo, hH, ay, c7, c8, hI, hJ, hK, c9 int32
	var F, hL, hM, bp, bq, da, db, dc, dd, Z, az, de, df, aA, dg, dh int32
	var di, dj, hN, hO, br, bs, dk, dl, dm, dn, aa, do, aB, dp, v, dq int32
	var dr, ds, dt, du, dv, a8, hP, hQ, hR, hS, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, hT, bt, hU, aC, dG, dH, hV, hW, hX, dI, G, hY int32
	var dJ, hZ, dK, h0, h1, w, dL, dM, dN, h2, bu, h3, aD, dO, dP, h4 int32
	var h5, h6, dQ, H, h7, h8, bv, bw, dR, dS, dT, dU, aE, ab, dV, dW int32
	var aF, dX, dY, dZ, d0, h9, ia, bx, by, d1, d2, d3, d4, aG, d5, bz int32
	var d6, x, d7, d8, d9, ea, bA, ib, ic, id, ie, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ek, ig, ih, J, ii, ij, bB, bC, el, em, en, eo int32
	var bD, ep, aH, eq, ac, er, es, ik, il, c, et, eu, im, ev, ew, ex int32
	var in, ey, io, ip, iq, K, ir, ez, is, eA, it, iu, y, eB, eC, iv int32
	var iw, L, ix, iy, bE, bF, eD, eE, eF, eG, eH, aI, bG, eI, aJ, eJ int32
	var eK, iz, iA, bH, bI, eL, eM, eN, eO, eP, aK, bJ, eQ, z, eR, eS int32
	var eT, eU, eV, iB, iC, iD, iE, eW, eX, eY, eZ, iF, iG, N, iH, e0 int32
	var iI, e1, iJ, iK, A, e2, e3, iL, iM, O, iN, iO, bK, bL, e4, e5 int32
	var e6, e7, e8, aL, bM, e9, aM, fa, fb, iP, iQ, bN, bO, fc, fd, fe int32
	var ff, fg, aN, bP, fh, B, fi, fj, fk, fl, fm, iR, iS, iT, iU, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, iV, iW, P, iX, iY, bQ, bR, fw int32
	var fx, fy, fz, bS, fA, aO, fB, ad, fC, fD, iZ, i0, d, fE, fF, i1 int32
	var fG, fH, i2, fI, i3, i4, i5, Q, i6, fJ, i7, fK, i8, i9, i, fL int32
	var fM, ja, jb, R, jc, jd, bT, bU, fN, fO, fP, fQ, aP, fR, bV, fS int32
	var aQ, fT, fU, je, jf, bW, bX, fV, fW, fX, fY, aR, fZ, bY, f0, h int32
	var f1, f2, f3, f4, jg, jh, ji, jj, f5, f6, f7, f8, f9, W, ga, jk int32
	var jl, S, jm, gb, jn, gc, jo, jp, n, gd, ge, gf, jq, jr, T, js int32
	var jt, bZ, b0, gg, gh, gi, gj, aS, b1, gk, gl, aT, gm, gn, ju, jv int32
	var b2, b3, gp, gq, gr, gs, b4, gt, gu, aU, I, gv, gw, gx, gy, aV int32
	var b5, b6, b7, gz, ae, af, ag, ah, gA, gB, gC, gD, b8, b9, ca, ai int32
	var aj, ak, al, gE, gF, am, an, ao, gG, gH, cb, gI, aW, aX, aY, a9 int32
	var ba, bb, bc, gJ, gK, aZ, a0, a1, a2, o, p, q, gL, gM, ap, aq int32
	var j, k, l, gN, e, f, g, gO, gP, gQ, gR, gS, gT, U, bd, gU int32
	var gV, gW, a3 int32
	var jw int64
	_, _ = g3, g9
	cc = 0
	gX = m.G0
	b = gX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	gY = m.G1
	jw = *(*int64)(unsafe.Add(a, uint32(gY)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jw
	if l3 == cc {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto d
	}
	if be == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 78015
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 106664
	g7 = m.G16
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a6+106044, b)
	a = m.M
d:
	gW = m.G1
	Fn4497(m, gW+77987, 172, gW+1938)
	a = m.M
	a3 = 0
h:
	m.G0 = b + 64
	return a3
A:
	if r == 0 {
		goto a3
	}
	cj = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[115])))
	bg = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[116])))
	hc = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hb, bg, hc)
	a = m.M
	if as == 0 {
		goto a4
	}
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ck {
		C = as
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ck + 1
	C = as
B:
	hg = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[117])))
	hh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	co = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if co == 0 {
		goto a5
	}
	hi = m.T0[co].(func(*base.Module, int32, int32) int32)(m, C, cn)
	a = m.M
	s = hi
a6:
	if s == 0 {
		gI = C
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cp {
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cq
	if cq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cr = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[115])))
	bh = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[118])))
	hl = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bh, hl)
	a = m.M
	if at == 0 {
		goto a7
	}
	cs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cs {
		D = at
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cs + 1
	D = at
E:
	hp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hq = m.G32
	if hp == hq {
		goto a8
	}
	au = D
	X = 0
	cz = b + 60
	cA = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	av = Fn4495(m, au, cz, cA)
	a = m.M
	if X == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	cD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
F:
	if av == 0 {
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hs = m.G32
	if hr == hs {
		goto ba
	}
	aw = s
	cJ = b + 60
	Y = 0
	cK = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	t = Fn4495(m, aw, cJ, cK)
	a = m.M
	if Y == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
G:
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		goto H
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
H:
	a7 = 0
	bm = 175
	if t == a7 {
		ap = a7
		aq = bm
		goto e
	}
	ht = m.G26
	if t == ht {
		goto I
	}
	hu = m.G14
	if t == hu {
		goto I
	}
	hv = m.G5
	if t != hv {
		goto bc
	}
I:
	hw = m.G26
	cU = base.B2i32(t == hw)
bd:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto J
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	if cU != 0 {
		goto be
	}
	cX = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[115])))
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[116])))
	hy = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bn, hy)
	a = m.M
	if ax == 0 {
		goto bf
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cY {
		E = ax
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cY + 1
	E = ax
K:
	hC = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[117])))
	hD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if c3 == 0 {
		goto bg
	}
	hE = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, E, c2)
	a = m.M
	u = hE
bh:
	if u == 0 {
		gI = E
		goto C
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	c6 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[115])))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[119])))
	hH = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hG, bo, hH)
	a = m.M
	if ay == 0 {
		goto bi
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		F = ay
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7 + 1
	F = ay
M:
	hL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hM = m.G32
	if hL == hM {
		goto bj
	}
	Z = 0
	az = F
	de = b + 60
	df = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aA = Fn4495(m, az, de, df)
	a = m.M
	if Z == 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dg {
		goto p
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dh
	if dh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto N
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	if aA == 0 {
		goto q
	}
	hN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hO = m.G32
	if hN == hO {
		goto bl
	}
	aa = 0
	do = b + 60
	aB = u
	dp = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	v = Fn4495(m, aB, do, dp)
	a = m.M
	if aa == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dq {
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dr
	if dr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
O:
	du = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < du {
		goto P
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv
	if dv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
P:
	a8 = 0
	if v == a8 {
		gM = a8
		goto Q
	}
	hP = m.G26
	if v == hP {
		goto R
	}
	hQ = m.G14
	if v == hQ {
		goto R
	}
	hR = m.G5
	if v != hR {
		goto bn
	}
R:
	hS = m.G26
	dy = base.B2i32(v == hS)
bo:
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	if dy == 0 {
		goto bp
	}
be:
	dB = 0
	dC = m.G26
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < dD {
		b6 = dB
		b7 = dC
		goto T
	}
	dE = m.G26
	*(*int32)(unsafe.Add(a, uint32(dE))) = dD + 1
	b6 = dB
	b7 = dE
T:
	e = 0
	f = b6
	g = b7
a:
	gO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gO {
		goto U
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gP
	if gP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if f == 0 {
		goto s
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gQ {
		goto s
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gR
	if gR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if e == 0 {
		U = g
		goto i
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gS {
		U = g
		goto i
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gT
	if gT != 0 {
		U = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	U = g
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bd == 0 {
		a3 = U
		goto h
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gU {
		a3 = U
		goto h
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gV
	if gV != 0 {
		a3 = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	a3 = U
	goto h
bq:
	ha = m.Env.PyObject_GetAttr(m, ar, cf)
	a = m.M
	r = ha
	goto A
br:
	if V == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
t:
	g4 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[114])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cg == 0 {
		goto bq
	}
	g6 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, ar, cf)
	a = m.M
	r = g6
	goto A
y:
	if l2 != 1 {
		goto a2
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ce {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ce + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	ar = a5
	goto t
z:
	gZ = m.G1
	g0 = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, be, gZ+78015)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if g0 < 0 {
		goto br
	}
	if l2 != 0 {
		ar = V
		goto t
	}
	if V != 0 {
		ar = V
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 78015
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 106664
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, a4+106044, b+32)
	a = m.M
	goto d
a1:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cd {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cd + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	goto z
b:
	gN = m.G1
	Fn4497(m, gN+77987, l, gN+1938)
	a = m.M
	e = j
	f = k
	g = 0
	goto a
e:
	j = ap
	k = 0
	l = aq
	goto b
Q:
	ap = gM
	aq = 175
	goto e
V:
	gM = 0
	goto Q
c:
	gL = m.G1
	Fn4497(m, gL+77987, q, gL+1938)
	a = m.M
	e = o
	f = p
	g = 0
	goto a
f:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	o = aZ
	p = a1
	q = a2
	goto c
W:
	gJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gJ {
		o = a9
		p = bb
		q = bc
		goto c
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gK
	if gK != 0 {
		o = a9
		p = bb
		q = bc
		goto c
	}
	aZ = a9
	a0 = ba
	a1 = bb
	a2 = bc
	goto f
g:
	a9 = 0
	ba = aW
	bb = aX
	bc = aY
	goto W
C:
	aW = gI
	aX = 0
	aY = 175
	goto g
j:
	gG = *(*int32)(unsafe.Add(a, uint32(am)))
	if gG <= 1073741823 {
		goto bu
	}
	o = 0
	p = an
	q = ao
	goto c
n:
	am = s
	an = 0
	ao = 175
	goto j
k:
	gE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gE {
		o = ai
		p = ak
		q = al
		goto c
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gF
	if gF == 0 {
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = al
		goto f
	}
	o = ai
	p = ak
	q = al
	goto c
u:
	ai = 0
	aj = b8
	ak = b9
	al = ca
	goto k
X:
	b8 = gC
	b9 = gD
	ca = 175
	goto u
a3:
	cT = m.G1
	Fn4497(m, cT+77987, 174, cT+1938)
	a = m.M
	U = 0
	goto i
a4:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bv
	}
	hd = m.G20
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, cl, he)
	a = m.M
	if hf == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cm = Fn4500(m, bg)
	a = m.M
	if cm == 0 {
		goto V
	}
	C = cm
	goto B
a5:
	hj = m.Env.PyObject_GetAttr(m, C, cn)
	a = m.M
	s = hj
	goto a6
a7:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bw
	}
	hm = m.G20
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, ct, hn)
	a = m.M
	if ho == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cu = Fn4500(m, bh)
	a = m.M
	if cu == 0 {
		goto n
	}
	D = cu
	goto E
a8:
	bi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cv + 1
bx:
	cw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cw {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cw + 1
by:
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto Y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	au = bi
	X = bj
	cz = b + 56
	cA = 2
	goto a9
ba:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cF {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cF + 1
bz:
	cG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cG {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cG + 1
bA:
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	aw = bk
	cJ = b + 56
	Y = bl
	cK = 2
	goto bb
bc:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cR <= cS {
		cU = cS
		goto bd
	}
	gC = t
	gD = cR
	goto X
l:
	gA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gA {
		o = ae
		p = ag
		q = ah
		goto c
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gB
	if gB == 0 {
		aZ = ae
		a0 = af
		a1 = ag
		a2 = ah
		goto f
	}
	o = ae
	p = ag
	q = ah
	goto c
q:
	gz = 0
	ae = gz
	af = u
	ag = gz
	ah = 176
	goto l
bp:
	dF = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[115])))
	bt = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[116])))
	hU = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bt, hU)
	a = m.M
	if aC == 0 {
		goto bB
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		G = aC
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dG + 1
	G = aC
aa:
	hY = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[120])))
	hZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dK == 0 {
		goto bC
	}
	h0 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, G, dJ)
	a = m.M
	w = h0
bD:
	if w != 0 {
		goto bE
	}
	aW = G
	aX = 0
	aY = 179
	goto g
bf:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bF
	}
	hz = m.G20
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cZ, hA)
	a = m.M
	if hB == 0 {
		ap = a7
		aq = bm
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	c0 = 0
	c1 = Fn4500(m, bn)
	a = m.M
	if c1 == c0 {
		j = a7
		k = c0
		l = bm
		goto b
	}
	E = c1
	goto K
bg:
	hF = m.Env.PyObject_GetAttr(m, E, c2)
	a = m.M
	u = hF
	goto bh
bi:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bG
	}
	hI = m.G20
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, c8, hJ)
	a = m.M
	if hK == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	c9 = Fn4500(m, bo)
	a = m.M
	if c9 == 0 {
		goto q
	}
	F = c9
	goto M
bj:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(F)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < da {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = da + 1
bH:
	db = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < db {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = db + 1
bI:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dc {
		goto ab
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dd
	if dd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	Z = bq
	az = bp
	de = b + 56
	df = 2
	goto bk
bl:
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dk {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dk + 1
bJ:
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dl {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dl + 1
bK:
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	aa = bs
	do = b + 56
	aB = br
	dp = 2
	goto bm
bn:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dx < dw {
		gC = v
		gD = dw
		goto X
	}
	dy = dx
	goto bo
v:
	ap = b5
	aq = 179
	goto e
bB:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bL
	}
	hV = m.G20
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dH, hW)
	a = m.M
	if hX == 0 {
		b5 = a8
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dI = Fn4500(m, bt)
	a = m.M
	if dI == 0 {
		b5 = a8
		goto v
	}
	G = dI
	goto aa
bC:
	h1 = m.Env.PyObject_GetAttr(m, G, dJ)
	a = m.M
	w = h1
	goto bD
bE:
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
	dN = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[115])))
	bu = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[119])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bu, h3)
	a = m.M
	if aD == 0 {
		goto bM
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dO {
		H = aD
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO + 1
	H = aD
ae:
	h7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h8 = m.G32
	if h7 == h8 {
		goto bN
	}
	aE = H
	ab = 0
	dV = b + 60
	dW = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	aF = Fn4495(m, aE, dV, dW)
	a = m.M
	if ab == 0 {
		goto w
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dX {
		goto w
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dY
	if dY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto af
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	if aF == 0 {
		goto x
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ia = m.G32
	if h9 == ia {
		goto bP
	}
	aG = w
	d5 = b + 60
	bz = 0
	d6 = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	x = Fn4495(m, aG, d5, d6)
	a = m.M
	Fn4479(m, bz)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d7 {
		goto ag
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d8
	if d8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ag:
	d9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d9 {
		goto ah
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ea
	if ea != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ah:
	bA = 0
	if x == bA {
		b5 = bA
		goto v
	}
	ib = m.G26
	if x == ib {
		goto ai
	}
	ic = m.G14
	if x == ic {
		goto ai
	}
	id = m.G5
	if x != id {
		goto bR
	}
ai:
	ie = m.G26
	ed = base.B2i32(x == ie)
bS:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto aj
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if ed == 0 {
		goto bT
	}
	eg = 0
	eh = m.G14
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ei {
		b6 = eg
		b7 = eh
		goto T
	}
	ej = m.G14
	*(*int32)(unsafe.Add(a, uint32(ej))) = ei + 1
	e = 0
	f = eg
	g = ej
	goto a
x:
	am = w
	an = 0
	ao = 179
	goto j
bM:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto bU
	}
	h4 = m.G20
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dP, h5)
	a = m.M
	if h6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dQ = Fn4500(m, bu)
	a = m.M
	if dQ == 0 {
		goto x
	}
	H = dQ
	goto ae
bN:
	bv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dR {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dR + 1
bV:
	dS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dS + 1
bW:
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	aE = bv
	ab = bw
	dV = b + 56
	dW = 2
	goto bO
bP:
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	by = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d1 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d1 + 1
bX:
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = d2 + 1
bY:
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto al
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	if d4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	aG = bx
	d5 = b + 56
	bz = by
	d6 = 2
	goto bQ
bR:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eb <= ec {
		ed = ec
		goto bS
	}
	b8 = x
	b9 = eb
	ca = 179
	goto u
bT:
	ek = 181
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[118])))
	J = Fn4490(m, ih)
	a = m.M
	if J == 0 {
		ap = bA
		aq = ek
		goto e
	}
	ii = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ij = m.G32
	if ii == ij {
		goto bZ
	}
	bD = 0
	ep = b + 60
	aH = J
	eq = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	ac = Fn4495(m, aH, ep, eq)
	a = m.M
	Fn4479(m, bD)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < er {
		goto am
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = es
	if es != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
am:
	if ac != 0 {
		goto b1
	}
	ap = 0
	aq = ek
	goto e
bZ:
	bB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	el = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < el {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = el + 1
b2:
	em = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = em + 1
b3:
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto an
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	bD = bC
	ep = b + 56
	aH = bB
	eq = 2
	goto b0
b1:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[121])))
	c = Fn4607(m, ac, il)
	a = m.M
	if c == 0 {
		b8 = ac
		b9 = 0
		ca = 181
		goto u
	}
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto ao
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	im = m.G5
	if c != im {
		goto b4
	}
	ev = m.G14
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = 0
	in = m.G5
	if 1073741823 < ew {
		e = ex
		f = in
		g = ev
		goto a
	}
	ey = m.G14
	*(*int32)(unsafe.Add(a, uint32(ey))) = ew + 1
	io = m.G5
	e = ex
	f = io
	g = ey
	goto a
b4:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[116])))
	K = Fn4490(m, iq)
	a = m.M
	if K == 0 {
		j = 0
		k = c
		l = 184
		goto b
	}
	ir = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[117])))
	is = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if eA == 0 {
		goto b5
	}
	it = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, K, ez)
	a = m.M
	y = it
b6:
	if y != 0 {
		goto b7
	}
	am = K
	an = c
	ao = 184
	goto j
b5:
	iu = m.Env.PyObject_GetAttr(m, K, ez)
	a = m.M
	y = iu
	goto b6
b7:
	eB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[118])))
	L = Fn4490(m, iw)
	a = m.M
	if L == 0 {
		goto aq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iy = m.G32
	if ix == iy {
		goto b8
	}
	eH = b + 60
	aI = L
	bG = 0
	eI = -2147483647
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	aJ = Fn4495(m, aI, eH, eI)
	a = m.M
	Fn4479(m, bG)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eJ {
		goto ar
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eK
	if eK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ar:
	if aJ == 0 {
		goto aq
	}
	iz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iA = m.G32
	if iz == iA {
		goto ca
	}
	eP = b + 60
	aK = y
	bJ = 0
	eQ = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	z = Fn4495(m, aK, eP, eQ)
	a = m.M
	Fn4479(m, bJ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	eT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
at:
	eV = 0
	if z != 0 {
		goto cc
	}
	j = eV
	k = c
	l = 184
	goto b
aq:
	ae = 0
	af = y
	ag = c
	ah = 185
	goto l
b8:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eD + 1
cd:
	eE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eE + 1
ce:
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eF {
		goto au
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eG
	if eG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	eH = b + 56
	aI = bE
	bG = bF
	eI = 2
	goto b9
ca:
	bH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eL {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eL + 1
cf:
	eM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eM {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eM + 1
cg:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto av
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	eP = b + 56
	aK = bH
	bJ = bI
	eQ = 2
	goto cb
cc:
	iB = m.G26
	if z == iB {
		goto aw
	}
	iC = m.G14
	if z == iC {
		goto aw
	}
	iD = m.G5
	if z != iD {
		goto ch
	}
aw:
	iE = m.G26
	eX = base.B2i32(z == iE)
ci:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eY {
		goto ax
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	if eX != 0 {
		goto ay
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[116])))
	N = Fn4490(m, iG)
	a = m.M
	if N != 0 {
		goto cj
	}
	j = eV
	k = c
	l = 186
	goto b
ch:
	eW = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= eW {
		eX = eW
		goto ci
	}
	aW = z
	aX = c
	aY = 184
	goto g
az:
	ai = 0
	aj = A
	ak = c
	al = 186
	goto k
ck:
	fv = 188
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[119])))
	P = Fn4490(m, iW)
	a = m.M
	if P == 0 {
		j = fm
		k = c
		l = fv
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = m.G32
	if iX == iY {
		goto cl
	}
	bS = 0
	fA = b + 60
	aO = P
	fB = -2147483647
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	ad = Fn4495(m, aO, fA, fB)
	a = m.M
	Fn4479(m, bS)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fC {
		goto aA
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fD
	if fD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	if ad != 0 {
		goto cn
	}
	j = 0
	k = c
	l = fv
	goto b
ay:
	fr = 0
	fs = m.G26
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		e = fr
		f = c
		g = fs
		goto a
	}
	fu = m.G26
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	e = fr
	f = c
	g = fu
	goto a
cj:
	iH = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[117])))
	iI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if e1 == 0 {
		goto co
	}
	iJ = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, N, e0)
	a = m.M
	A = iJ
cp:
	if A != 0 {
		goto cq
	}
	am = N
	an = c
	ao = 186
	goto j
co:
	iK = m.Env.PyObject_GetAttr(m, N, e0)
	a = m.M
	A = iK
	goto cp
cq:
	e2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e2 {
		goto aB
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e3
	if e3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[119])))
	O = Fn4490(m, iM)
	a = m.M
	if O == 0 {
		goto az
	}
	iN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iO = m.G32
	if iN == iO {
		goto cr
	}
	e8 = b + 60
	aL = O
	bM = 0
	e9 = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	aM = Fn4495(m, aL, e8, e9)
	a = m.M
	Fn4479(m, bM)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aC:
	if aM == 0 {
		goto az
	}
	iP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iQ = m.G32
	if iP == iQ {
		goto ct
	}
	fg = b + 60
	aN = A
	bP = 0
	fh = -2147483647
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	B = Fn4495(m, aN, fg, fh)
	a = m.M
	Fn4479(m, bP)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto aD
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	fk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fk {
		goto aE
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fl
	if fl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aE:
	fm = 0
	if B != 0 {
		goto cv
	}
	j = fm
	k = c
	l = 186
	goto b
cr:
	bK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e4 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = e4 + 1
cw:
	e5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e5 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e5 + 1
cx:
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e6 {
		goto aF
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e7
	if e7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	e8 = b + 56
	aL = bK
	bM = bL
	e9 = 2
	goto cs
ct:
	bN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fc {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fc + 1
cy:
	fd = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fd {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fd + 1
cz:
	fe = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fe {
		goto aG
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ff
	if ff != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	fg = b + 56
	aN = bN
	bP = bO
	fh = 2
	goto cu
cv:
	iR = m.G26
	if B == iR {
		goto aH
	}
	iS = m.G14
	if B == iS {
		goto aH
	}
	iT = m.G5
	if B != iT {
		goto cA
	}
aH:
	iU = m.G26
	fo = base.B2i32(B == iU)
cB:
	fp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fp {
		goto aI
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fq
	if fq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	if fo == 0 {
		goto ck
	}
	goto ay
cA:
	fn = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= fn {
		fo = fn
		goto cB
	}
	aW = B
	aX = c
	aY = 186
	goto g
cl:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fw {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fw + 1
cC:
	fx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fx {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fx + 1
cD:
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fy {
		goto aJ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fz
	if fz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	bS = bR
	fA = b + 56
	aO = bQ
	fB = 2
	goto cm
cn:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[121])))
	d = Fn4607(m, ad, i0)
	a = m.M
	if d == 0 {
		aW = ad
		aX = c
		aY = 188
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fE {
		goto aK
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fF
	if fF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	i1 = m.G5
	if d != i1 {
		goto cE
	}
	fG = m.G14
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	i2 = m.G5
	if 1073741823 < fH {
		e = i2
		f = c
		g = fG
		goto a
	}
	fI = m.G14
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	i3 = m.G5
	e = i3
	f = c
	g = fI
	goto a
cE:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[116])))
	Q = Fn4490(m, i5)
	a = m.M
	if Q == 0 {
		j = d
		k = c
		l = 191
		goto b
	}
	i6 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[117])))
	i7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if fK == 0 {
		goto cF
	}
	i8 = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, Q, fJ)
	a = m.M
	i = i8
cG:
	if i != 0 {
		goto cH
	}
	ae = d
	af = Q
	ag = c
	ah = 191
	goto l
cF:
	i9 = m.Env.PyObject_GetAttr(m, Q, fJ)
	a = m.M
	i = i9
	goto cG
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[118])))
	R = Fn4490(m, jb)
	a = m.M
	if R == 0 {
		goto aM
	}
	jc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jd = m.G32
	if jc == jd {
		goto cI
	}
	aP = R
	fR = b + 60
	bV = 0
	fS = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	aQ = Fn4495(m, aP, fR, fS)
	a = m.M
	Fn4479(m, bV)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		goto aN
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	if aQ == 0 {
		goto aM
	}
	je = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jf = m.G32
	if je == jf {
		goto cK
	}
	aR = i
	fZ = b + 60
	bY = 0
	f0 = -2147483647
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	h = Fn4495(m, aR, fZ, f0)
	a = m.M
	Fn4479(m, bY)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f1 {
		goto aO
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f2
	if f2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aO:
	f3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f3 {
		goto aP
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f4
	if f4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aP:
	if h != 0 {
		goto cM
	}
	j = d
	k = c
	l = 191
	goto b
aQ:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if f9 != 0 {
		goto cN
	}
	if 1073741823 < W {
		goto aR
	}
	ga = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[116])))
	S = Fn4490(m, jl)
	a = m.M
	if S != 0 {
		goto cO
	}
	j = d
	k = c
	l = 193
	goto b
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if f6 <= 1073741823 {
		goto cP
	}
	o = d
	p = c
	q = 192
	goto c
cI:
	bT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fN {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fN + 1
cQ:
	fO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fO {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fO + 1
cR:
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fP {
		goto aS
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fQ
	if fQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	aP = bT
	fR = b + 56
	bV = bU
	fS = 2
	goto cJ
cK:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fV {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fV + 1
cS:
	fW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fW {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fW + 1
cT:
	fX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fX {
		goto aT
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fY
	if fY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	aR = bW
	fZ = b + 56
	bY = bX
	f0 = 2
	goto cL
cM:
	jg = m.G26
	if h == jg {
		goto aU
	}
	jh = m.G14
	if h == jh {
		goto aU
	}
	ji = m.G5
	if h != ji {
		goto cU
	}
aU:
	jj = m.G26
	f9 = base.B2i32(h == jj)
	goto aQ
cU:
	f5 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= f5 {
		f9 = f5
		goto aQ
	}
	a9 = d
	ba = h
	bb = c
	bc = 191
	goto W
cP:
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	f8 = 192
	if f7 != 0 {
		o = d
		p = c
		q = f8
		goto c
	}
	aZ = d
	a0 = i
	a1 = c
	a2 = f8
	goto f
cO:
	jm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[117])))
	jn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if gc == 0 {
		goto cV
	}
	jo = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, S, gb)
	a = m.M
	n = jo
cW:
	if n != 0 {
		goto cX
	}
	ae = d
	af = S
	ag = c
	ah = 193
	goto l
cN:
	if 1073741823 < W {
		e = d
		f = c
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	if W == 1073741823 {
		e = d
		f = c
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		e = d
		f = c
		g = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = d
	f = c
	g = h
	goto a
cV:
	jp = m.Env.PyObject_GetAttr(m, S, gb)
	a = m.M
	n = jp
	goto cW
cX:
	gd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gd {
		goto aV
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ge
	if ge != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	gf = 193
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[119])))
	T = Fn4490(m, jr)
	a = m.M
	if T == 0 {
		ai = d
		aj = n
		ak = c
		al = gf
		goto k
	}
	js = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jt = m.G32
	if js == jt {
		goto cY
	}
	aS = T
	b1 = 0
	gk = b + 60
	gl = -2147483647
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b1
	aT = Fn4495(m, aS, gk, gl)
	a = m.M
	Fn4479(m, b1)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gm {
		goto aW
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gn
	if gn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aW:
	if aT != 0 {
		goto c0
	}
	ai = d
	aj = n
	ak = c
	al = gf
	goto k
cY:
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gg {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gg + 1
c1:
	gh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gh {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gh + 1
c2:
	gi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gi {
		goto aX
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gj
	if gj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	aS = bZ
	b1 = b0
	gk = b + 56
	gl = 2
	goto cZ
c0:
	ju = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jv = m.G32
	if ju == jv {
		goto c3
	}
	b4 = 0
	gt = b + 60
	gu = -2147483647
	aU = n
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	I = Fn4495(m, aU, gt, gu)
	a = m.M
	Fn4479(m, b4)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gv {
		goto aY
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gw
	if gw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aY:
	gx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gx {
		goto aZ
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gy
	if gy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	if I != 0 {
		goto c5
	}
	j = d
	k = c
	l = 193
	goto b
c3:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gp + 1
c6:
	gq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gq {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gq + 1
c7:
	gr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gr {
		goto a0
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gs
	if gs != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a0:
	b4 = b3
	gt = b + 56
	gu = 2
	aU = b2
	goto c4
c5:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		e = d
		f = c
		g = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV + 1
	if aV == 1073741823 {
		e = d
		f = c
		g = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	if aV != 0 {
		e = d
		f = c
		g = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = d
	f = c
	g = I
	goto a
bu:
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gH
	cb = 0
	if gH == cb {
		aZ = cb
		a0 = am
		a1 = an
		a2 = ao
		goto f
	}
	o = cb
	p = an
	q = ao
	goto c
}
func Fn4992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bT, gK, b, d, gL, gM, bU, gN, gO, gP, gQ, gR, gS, bV, a3, gT int32
	var bW, gU, gV, k, bX, gW, gX, gY, gZ, bY, bZ, b0, b1, b2, b3, g0 int32
	var g1, a4, g2, b4, a5, g3, b5, g4, g5, f, aJ, g6, g7, g8, g9, ha int32
	var hb, b6, a6, hc, b7, q, hd, b8, he, b9, ca, cb, hf, hg, cc, hh int32
	var hi, hj, hk, cd, e, ce, cf, cg, ch, ci, cj, hl, a7, hm, aa, ck int32
	var cl, hn, ho, hp, cm, l, cn, hq, a8, hr, ab, co, cp, hs, ht, hu int32
	var cq, r, hv, hw, cr, cs, ct, cu, cv, cw, cx, hx, a9, hy, ac, cy int32
	var cz, cA, cB, cC, cD, cE, ba, cF, hz, cG, hA, hB, hC, cH, n, hD int32
	var cI, bb, hE, cJ, hF, hG, J, hH, hI, bc, bd, cK, cL, cM, cN, ad int32
	var cO, cP, K, cQ, o, cR, cS, cT, cU, cV, cW, hJ, hK, hL, hM, cX int32
	var cY, cZ, c0, c1, hN, hO, s, c2, ae, hP, hQ, hR, hS, af, hT, hU int32
	var be, bf, c3, c4, c5, c6, c7, ag, c8, bg, z, c9, da, db, dc, dd int32
	var hV, hW, bh, bi, de, df, dg, dh, ah, di, bj, dj, dk, dl, dm, dn int32
	var hX, hY, t, do, ai, hZ, h0, h1, h2, aj, h3, h4, bk, bl, dp, dq int32
	var dr, ds, dt, du, bm, ak, A, dv, dw, dx, dy, dz, h5, h6, bn, bo int32
	var dA, dB, dC, dD, al, dE, bp, dF, dG, dH, dI, dJ, aK, dK, h7, bq int32
	var h8, am, dL, dM, h9, ia, ib, dN, E, ic, dO, dP, dQ, aL, id, ie int32
	var dR, ig, dS, ih, ii, g, dT, an, dU, ij, ik, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, il, br, im, ao, d3, d4, in, io, ip, d5, u, d6, d7 int32
	var iq, bs, ir, ap, d8, d9, is, it, iu, ea, eb, iv, bt, iw, aq, ec int32
	var ed, ix, iy, iz, ee, v, iA, iB, bu, bv, ef, eg, eh, ei, L, ar int32
	var ej, ek, iC, el, em, en, eo, ep, eq, w, iD, iE, bw, bx, er, es int32
	var et, eu, N, as, ev, ew, by, at, ex, ey, ez, eA, iF, iG, eB, eC int32
	var eD, eE, eF, h, eG, iH, bz, iI, au, eH, eI, iJ, iK, iL, eJ, B int32
	var iM, eK, bA, iN, eL, iO, iP, x, eM, eN, eO, iQ, iR, eP, iS, iT int32
	var iU, O, eQ, eR, iV, iW, bB, bC, eS, eT, eU, eV, eW, P, eX, av int32
	var eY, bD, eZ, e0, e1, e2, e3, e4, e5, e6, Q, e7, iX, e8, iY, iZ int32
	var bE, e9, fa, i0, R, fb, fc, i1, i2, C, i3, i4, bF, bG, fd, fe int32
	var ff, fg, fh, aw, bH, fi, fj, ax, fk, fl, i5, i6, fm, fn, fo, bI int32
	var fp, fq, i7, i8, i9, ja, ay, fr, jb, fs, bJ, jc, ft, jd, je, S int32
	var jf, jg, jh, aM, fu, fv, fw, fx, fy, ji, bK, jj, az, fz, fA, jk int32
	var jl, jm, fB, y, jn, jo, bL, bM, fC, fD, fE, fF, T, aA, fG, fH int32
	var jp, jq, fI, fJ, fK, fL, fM, fN, fO, jr, fP, bN, js, fQ, jt, ju int32
	var U, fR, fS, jv, fT, jw, bO, jx, aB, fU, fV, jy, jz, jA, fW, p int32
	var jB, fX, bP, jC, fY, jD, jE, V, jF, jG, bQ, bR, fZ, f0, f1, f2 int32
	var W, f3, f4, aC, jH, f5, f6, f7, f8, f9, ga, gb, gc, bS, gd, ge int32
	var X, gf, jI, jJ, jK, aD, gg, gh, gi, gj, gk, gl, aN, gm, gn, aO int32
	var aP, gp, gq, gr, gs, gt, gu, gv, gw, gx, F, G, H, I, aE, aQ int32
	var aR, aS, aT, gy, gz, aU, aV, aW, aX, aY, gA, gB, aF, aG, aH, aI int32
	var aZ, a0, a1, a2, gC, gD, Y, D, Z, gE, gF, i, j, gG, gH, c int32
	var jL, gI, jM, gJ int32
	bT = 0
	gK = m.G0
	b = gK - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gL {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
		gJ = bT
	}
a2:
	m.G0 = b + 16
	return gJ
v:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gJ = jM
	goto a2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	goto v
a:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if jL == 0 {
		goto f
	}
	Fn4949(m, 0)
	a = m.M
	gI = m.G1
	Fn4659(m, gI+38571, c, gI+1823)
	a = m.M
	goto f
b:
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gG {
		c = i
		goto a
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gH
	if gH != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	goto a
d:
	if D == 0 {
		goto k
	}
	gE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gE {
		goto k
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gF
	if gF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if Z == 0 {
		c = Y
		goto a
	}
	i = Y
	j = Z
	goto b
w:
	gC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gC {
		Y = a0
		D = a1
		Z = a2
		goto d
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gD
	if gD != 0 {
		Y = a0
		D = a1
		Z = a2
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	Y = a0
	D = a1
	Z = a2
	goto d
g:
	if aF == 0 {
		Y = aG
		D = aH
		Z = aI
		goto d
	}
	aZ = aF
	a0 = aG
	a1 = aH
	a2 = aI
	goto w
x:
	gA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gA {
		aF = aU
		aG = aV
		aH = aX
		aI = aY
		goto g
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gB
	if gB != 0 {
		aF = aU
		aG = aV
		aH = aX
		aI = aY
		goto g
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aF = aU
	aG = aV
	aH = aX
	aI = aY
	goto g
l:
	gy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gy {
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gz
	if gz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	if aR == 0 {
		Y = aQ
		D = aS
		Z = aT
		goto d
	}
	aU = 0
	aV = aQ
	aW = aR
	aX = aS
	aY = aT
	goto x
c:
	aE = F
	aQ = G
	aR = H
	aS = I
	aT = 0
	goto l
z:
	g2 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[123])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g3 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if b5 == 0 {
		goto a3
	}
	g4 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, a5, b4)
	a = m.M
	f = g4
a4:
	if f != 0 {
		goto a5
	}
	c = 701
	goto a
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if b1 != 0 {
		goto z
	}
	g0 = m.G12
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	a4 = 0
	Fn4693(m, g1, a4, a4, a4)
	a = m.M
	c = bX
	goto a
a1:
	if l2 != 0 {
		goto a6
	}
	c = 730
	goto a
a0:
	gM = m.G5
	if l2 == gM {
		goto a7
	}
	bU = 693
	if l2 == 0 {
		c = bU
		goto a
	}
	gN = m.G1
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	m.Env.PyErr_SetString(m, gP, gN+67737)
	a = m.M
	c = bU
	goto a
a7:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[122])))
	if gR == 0 {
		goto z
	}
	gS = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[123])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if bW == 0 {
		goto a8
	}
	gU = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, a3, bV)
	a = m.M
	k = gU
a9:
	bX = 700
	if k == 0 {
		c = bX
		goto a
	}
	gW = m.G26
	if k == gW {
		goto C
	}
	gX = m.G14
	if k == gX {
		goto C
	}
	gY = m.G5
	if k != gY {
		goto ba
	}
C:
	gZ = m.G26
	b1 = base.B2i32(k == gZ)
	goto A
a8:
	gV = m.Env.PyObject_GetAttr(m, a3, bV)
	a = m.M
	k = gV
	goto a9
ba:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bY <= bZ {
		b1 = bZ
		goto A
	}
	F = k
	G = 700
	H = bY
	I = 0
	goto c
a6:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b0 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto f
a3:
	g5 = m.Env.PyObject_GetAttr(m, a5, b4)
	a = m.M
	f = g5
	goto a4
a5:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	g6 = m.G5
	if aJ != g6 {
		goto bc
	}
	g7 = m.G1
	g8 = m.G16
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	m.Env.PyErr_SetString(m, g9, g7+66863)
	a = m.M
bd:
	gv = f
	gw = 701
be:
	gx = 0
	F = gv
	G = gw
	H = gx
	I = gx
	goto c
D:
	hd = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[124])))
	he = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if b9 == 0 {
		goto bf
	}
	ca = 701
	cb = 0
	hf = m.G1
	hg = m.Env.Py_EnterRecursiveCall(m, hf+14034)
	a = m.M
	if hg != 0 {
		goto E
	}
	cc = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, f, b8, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cc != 0 {
		e = cc
		goto F
	}
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh != 0 {
		goto E
	}
	hi = m.G1
	hj = m.G24
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+52899)
	a = m.M
	F = f
	G = ca
	H = q
	I = cb
	goto c
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	hc = m.G9
	b7 = Fn4655(m, hc, b+4, -2147483647, a6)
	a = m.M
	if b7 != 0 {
		q = b7
		goto D
	}
	F = f
	G = 701
	H = a6
	I = 0
	goto c
bc:
	ha = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	hb = m.G9
	if ha != hb {
		goto bg
	}
	b6 = m.Env.PyDict_Copy(m, aJ)
	a = m.M
	if b6 != 0 {
		q = b6
		goto D
	}
	goto bd
E:
	F = f
	G = ca
	H = q
	I = cb
	goto c
F:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto G
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto H
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
bh:
	cj = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[125])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[126])))
	hm = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hl, a7, hm)
	a = m.M
	if aa == 0 {
		goto bi
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ck {
		l = aa
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck + 1
	l = aa
I:
	cn = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[125])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[127])))
	hr = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hq, a8, hr)
	a = m.M
	if ab == 0 {
		goto bj
	}
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		r = ab
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = co + 1
	r = ab
J:
	hv = m.Env.PyObject_IsInstance(m, e, l)
	a = m.M
	if hv != 0 {
		goto bk
	}
	hw = m.Env.PyObject_IsInstance(m, e, r)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto K
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto L
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto M
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if hw != 0 {
		goto h
	}
	cx = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[125])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[128])))
	hy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, hx, a9, hy)
	a = m.M
	if ac == 0 {
		goto bl
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		n = ac
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy + 1
	n = ac
N:
	hD = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[123])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cJ == 0 {
		goto bm
	}
	hF = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, bb, cI)
	a = m.M
	J = hF
bn:
	if J != 0 {
		goto bo
	}
	gv = n
	gw = 705
	goto be
bf:
	cd = m.Env.PyObject_Call(m, f, b8, q)
	a = m.M
	if cd != 0 {
		e = cd
		goto F
	}
	F = f
	G = 701
	H = q
	I = 0
	goto c
O:
	gu = 0
	aZ = gs
	a0 = gt
	a1 = gu
	a2 = gu
	goto w
P:
	gs = e
	gt = 703
	goto O
bi:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bp
	}
	hn = m.G20
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, cl, ho)
	a = m.M
	if hp == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cm = Fn4666(m, a7)
	a = m.M
	if cm == 0 {
		goto P
	}
	l = cm
	goto I
Q:
	gr = 0
	aU = e
	aV = 703
	aW = l
	aX = gr
	aY = gr
	goto x
bj:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bq
	}
	hs = m.G20
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, cp, ht)
	a = m.M
	if hu == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cq = Fn4666(m, a8)
	a = m.M
	if cq == 0 {
		goto Q
	}
	r = cq
	goto J
R:
	gp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gp {
		c = aP
		goto a
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gq
	if gq != 0 {
		c = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	c = aP
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK
	dK = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[125])))
	bq = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[126])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bq, h8)
	a = m.M
	if am == 0 {
		goto br
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dL {
		E = am
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dL + 1
	E = am
S:
	ic = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dO = m.Env.PyObject_IsInstance(m, ic, E)
	a = m.M
	if dO != -1 {
		goto bs
	}
	gs = E
	gt = 710
	goto O
bl:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto T
	}
	hA = m.G20
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, cG, hB)
	a = m.M
	if hC != 0 {
		goto bt
	}
	c = 705
	goto a
h:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cF {
		aK = ba
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
	hz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aK = hz
	goto i
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto h
T:
	cH = Fn4666(m, a9)
	a = m.M
	if cH != 0 {
		n = cH
		goto N
	}
	c = 705
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bm:
	hG = m.Env.PyObject_GetAttr(m, bb, cI)
	a = m.M
	J = hG
	goto bn
bo:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hI = m.G32
	if hH == hI {
		goto bu
	}
	ad = n
	cO = b + 4
	cP = -2147483647
	K = 0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	cQ = 0
	o = Fn4655(m, ad, cO, cP, cQ)
	a = m.M
	if K == cQ {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto m
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	if o != 0 {
		goto bw
	}
	c = 705
	goto a
bu:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cK {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cK + 1
bx:
	cL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cL {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cL + 1
by:
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	ad = bc
	cO = b
	cP = 2
	K = bd
	goto bv
bw:
	hJ = m.G26
	if o == hJ {
		goto Z
	}
	hK = m.G14
	if o == hK {
		goto Z
	}
	hL = m.G5
	if o != hL {
		goto bz
	}
Z:
	hM = m.G26
	cZ = base.B2i32(o == hM)
bA:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if cZ == 0 {
		goto bB
	}
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[129])))
	s = Fn4654(m, hO)
	a = m.M
	if s != 0 {
		goto bC
	}
	c = 706
	goto a
bz:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto bA
	}
	aF = o
	aG = 705
	aH = 0
	aI = cX
	goto g
bB:
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[130])))
	t = Fn4654(m, hY)
	a = m.M
	if t != 0 {
		goto bD
	}
	c = 708
	goto a
bC:
	c2 = 0
	ae = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[131])))
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[132])))
	hR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[125])))
	hS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[133])))
	af = Fn4653(m, ae+780820, c2, hP, d, hQ, hR, hS)
	a = m.M
	if af == 0 {
		aO = s
		aP = 706
		goto R
	}
	hT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hU = m.G32
	if hT == hU {
		goto bE
	}
	c7 = b + 4
	ag = s
	c8 = -2147483647
	bg = c2
bF:
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	z = Fn4655(m, ag, c7, c8, 0)
	a = m.M
	Fn4616(m, bg)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		goto ac
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc
	if dc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ac:
	dd = 706
	if z == 0 {
		c = dd
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hW = m.G32
	if hV == hW {
		goto bG
	}
	ah = z
	di = b + 4
	bj = 0
	dj = -2147483648
bH:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	dl = Fn4655(m, ah, di, dj, dk)
	a = m.M
	Fn4616(m, bj)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dm {
		goto ad
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dn
	if dn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	if dl == 0 {
		c = dd
		goto a
	}
	aK = dl
	goto i
bE:
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c3 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c3 + 1
bI:
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c4 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c4 + 1
bJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	c7 = b
	ag = be
	c8 = 2
	bg = bf
	goto bF
bG:
	bh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < de {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = de + 1
bK:
	df = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < df {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = df + 1
bL:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dg {
		goto af
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dh
	if dh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	ah = bh
	di = b
	bj = bi
	dj = 1
	goto bH
bD:
	do = 0
	ai = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131])))
	h0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[132])))
	h1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[125])))
	h2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[134])))
	aj = Fn4653(m, ai+780836, do, hZ, d, h0, h1, h2)
	a = m.M
	if aj == 0 {
		i = 708
		j = t
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h4 = m.G32
	if h3 == h4 {
		goto bM
	}
	dt = b + 4
	du = -2147483647
	bm = do
	ak = t
bN:
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	A = Fn4655(m, ak, dt, du, 0)
	a = m.M
	Fn4616(m, bm)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto ah
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	dz = 708
	if A == 0 {
		c = dz
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h6 = m.G32
	if h5 == h6 {
		goto bO
	}
	al = A
	dE = b + 4
	bp = 0
	dF = -2147483648
bP:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	dH = Fn4655(m, al, dE, dF, dG)
	a = m.M
	Fn4616(m, bp)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dI {
		goto ai
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ
	if dJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	if dH == 0 {
		c = dz
		goto a
	}
	aK = dH
	goto i
bM:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dp {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dp + 1
bQ:
	dq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dq + 1
bR:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto aj
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	dt = b
	du = 2
	bm = bl
	ak = bk
	goto bN
bO:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dA {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dA + 1
bS:
	dB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dB {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dB + 1
bT:
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto ak
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	al = bn
	dE = b
	bp = bo
	dF = 1
	goto bP
br:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto al
	}
	h9 = m.G20
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, dM, ia)
	a = m.M
	if ib != 0 {
		goto bU
	}
	c = 710
	goto a
al:
	dN = Fn4666(m, bq)
	a = m.M
	if dN != 0 {
		E = dN
		goto S
	}
	c = 710
	goto a
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bs:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto am
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	if dO == 0 {
		goto bV
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	id = m.G5
	if aL == id {
		goto bW
	}
	ie = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[135])))
	ig = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if dS == 0 {
		goto bX
	}
	ih = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, aL, dR)
	a = m.M
	g = ih
bY:
	if g != 0 {
		goto bZ
	}
	c = 713
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fO
	jr = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[136])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	js = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if fQ == 0 {
		goto b0
	}
	jt = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, bN, fP)
	a = m.M
	U = jt
b1:
	if U != 0 {
		goto b2
	}
	c = 728
	goto a
e:
	fy = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[125])))
	bK = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[137])))
	jj = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ji, bK, jj)
	a = m.M
	if az == 0 {
		goto b3
	}
	fz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fz {
		y = az
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fz + 1
	y = az
ao:
	jn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jo = m.G32
	if jn == jo {
		goto b4
	}
	T = 0
	aA = y
	fG = b + 4
	fH = -2147483646
b5:
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	jp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jq
	fI = 0
	fJ = Fn4655(m, aA, fG, fH, fI)
	a = m.M
	if T == fI {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fK {
		goto n
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fL
	if fL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	fM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fM {
		goto ap
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fN
	if fN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ap:
	if fJ != 0 {
		fO = fJ
		goto an
	}
	c = 725
	goto a
o:
	eG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[125])))
	bz = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[138])))
	iI = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iH, bz, iI)
	a = m.M
	if au == 0 {
		goto b6
	}
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		B = au
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eH + 1
	B = au
aq:
	iM = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[135])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iN = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if eL == 0 {
		goto b7
	}
	iO = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, bA, eK)
	a = m.M
	x = iO
b8:
	eM = 715
	eN = 0
	if x != 0 {
		goto b9
	}
	aE = B
	aQ = eM
	aR = 0
	aS = eN
	aT = h
	goto l
p:
	iD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iE = m.G32
	if iD == iE {
		goto ca
	}
	N = 0
	as = w
	ev = -2147483648
	ew = b + 4
cb:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	at = Fn4655(m, as, ew, ev, by)
	a = m.M
	if N == by {
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	ez = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ez {
		goto ar
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eA
	if eA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ar:
	if at != 0 {
		goto cc
	}
	i = 724
	j = u
	goto b
bV:
	eb = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[125])))
	bt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[139])))
	iw = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, iv, bt, iw)
	a = m.M
	if aq == 0 {
		goto cd
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ec {
		v = aq
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ec + 1
	v = aq
as:
	iA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iB = m.G32
	if iA == iB {
		goto ce
	}
	L = 0
	ar = v
	ej = b + 4
	ek = -2147483647
cf:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	iC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iC
	el = 0
	em = Fn4655(m, ar, ej, ek, el)
	a = m.M
	if L == el {
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eo
	if eo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	ep = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	if em != 0 {
		fO = em
		goto an
	}
	c = 727
	goto a
bW:
	u = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d6 + 1
cg:
	d7 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[125])))
	bs = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[140])))
	ir = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bs, ir)
	a = m.M
	if ap == 0 {
		goto ch
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d8 {
		w = ap
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8 + 1
	w = ap
	goto p
bX:
	ii = m.Env.PyObject_GetAttr(m, aL, dR)
	a = m.M
	g = ii
	goto bY
bZ:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dT + 1
ci:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		F = g
		G = 713
		H = 0
		I = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	dU = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	dV = m.Env.PyObject_VectorcallMethod(m, ik, b, int32(-2147483645), int32(0))
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto au
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	dY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto aw
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	if dV == 0 {
		c = 713
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dV
	d2 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[125])))
	br = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[143])))
	im = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, il, br, im)
	a = m.M
	if ao == 0 {
		goto cj
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d3 {
		h = ao
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3 + 1
	h = ao
	goto o
cj:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto ax
	}
	in = m.G20
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_GivenExceptionMatches(m, d4, io)
	a = m.M
	if ip != 0 {
		goto ck
	}
	c = 715
	goto a
ax:
	d5 = Fn4666(m, br)
	a = m.M
	if d5 != 0 {
		h = d5
		goto o
	}
	c = 715
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
ch:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto ay
	}
	is = m.G20
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, d9, it)
	a = m.M
	if iu != 0 {
		goto cl
	}
	i = 724
	j = u
	goto b
ay:
	ea = Fn4666(m, bs)
	a = m.M
	if ea != 0 {
		w = ea
		goto p
	}
	i = 724
	j = u
	goto b
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cd:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto az
	}
	ix = m.G20
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, ed, iy)
	a = m.M
	if iz != 0 {
		goto cm
	}
	c = 727
	goto a
az:
	ee = Fn4666(m, bt)
	a = m.M
	if ee != 0 {
		v = ee
		goto as
	}
	c = 727
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
ce:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ef {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ef + 1
cn:
	eg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eg {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eg + 1
co:
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto aA
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	if ei != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	L = bv
	ar = bu
	ej = b
	ek = 2
	goto cf
ca:
	bw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < er {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = er + 1
cp:
	es = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < es {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = es + 1
cq:
	et = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < et {
		goto aB
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eu
	if eu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	N = bx
	as = bw
	ev = 1
	ew = b
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	eB = m.Env.PyObject_VectorcallMethod(m, iG, b, int32(-2147483646), int32(0))
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	eE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eE {
		goto aD
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eF
	if eF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	if eB == 0 {
		c = 724
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eB
	goto e
b6:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto aE
	}
	iJ = m.G20
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, eI, iK)
	a = m.M
	if iL != 0 {
		goto cr
	}
	i = 715
	j = h
	goto b
aE:
	eJ = Fn4666(m, bz)
	a = m.M
	if eJ != 0 {
		B = eJ
		goto aq
	}
	i = 715
	j = h
	goto b
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b7:
	iP = m.Env.PyObject_GetAttr(m, bA, eK)
	a = m.M
	x = iP
	goto b8
b9:
	eO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iQ = m.G9
	iR = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[145])))
	if eO == iQ {
		goto cs
	}
	iS = m.G10
	if eO != iS {
		goto ct
	}
cs:
	iT = Fn4993(m, x, eP)
	a = m.M
	O = iT
cu:
	if O == 0 {
		aE = B
		aQ = eM
		aR = x
		aS = eN
		aT = h
		goto l
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto aF
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	iV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iW = m.G32
	if iV == iW {
		goto cv
	}
	eW = b + 4
	P = 0
	eX = -2147483646
	av = h
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	eY = 0
	bD = Fn4655(m, av, eW, eX, eY)
	a = m.M
	if P == eY {
		goto s
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto s
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e0
	if e0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	e1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aH:
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aI:
	if bD != 0 {
		goto cx
	}
	c = 715
	goto a
ct:
	iU = m.Env.PyObject_GetItem(m, x, eP)
	a = m.M
	O = iU
	goto cu
cv:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eS {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eS + 1
cy:
	eT = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eT {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eT + 1
cz:
	eU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eU {
		goto aJ
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eV
	if eV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	eW = b
	P = bC
	eX = 3
	av = bB
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bD
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e7 {
		e8 = bD
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = e7 + 1
	iX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e8 = iX
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e8
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	bE = m.Env.PyObject_VectorcallMethod(m, iZ, b, int32(-2147483646), int32(0))
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e9 {
		goto aK
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fa
	if fa != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	if bE == 0 {
		c = 716
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bE
	i0 = m.G5
	if bE != i0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fb {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fb + 1
cB:
	fc = 720
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[140])))
	C = Fn4654(m, i2)
	a = m.M
	if C == 0 {
		i = fc
		j = R
		goto b
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i4 = m.G32
	if i3 == i4 {
		goto cC
	}
	fh = b + 4
	aw = C
	bH = 0
	fi = -2147483648
cD:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	ax = Fn4655(m, aw, fh, fi, fj)
	a = m.M
	Fn4616(m, bH)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aL:
	if ax == 0 {
		i = fc
		j = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	fm = m.Env.PyObject_VectorcallMethod(m, i6, b, int32(-2147483646), int32(0))
	a = m.M
	Fn4616(m, R)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fn {
		goto aM
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fo
	if fo != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aM:
	if fm != 0 {
		goto cE
	}
	c = 720
	goto a
cC:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fd {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fd + 1
cF:
	fe = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fe {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fe + 1
cG:
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	fh = b
	aw = bF
	bH = bG
	fi = 1
	goto cD
cE:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fm
	fp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fp {
		goto aO
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fq
	if fq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aO:
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ja = m.Env.PyObject_SetItem(m, i7, i8, i9)
	a = m.M
	if !(0 <= ja) {
		c = 721
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fr {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fr + 1
cH:
	jb = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[147])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if ft == 0 {
		goto cI
	}
	jd = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, bJ, fs)
	a = m.M
	S = jd
cJ:
	if S != 0 {
		goto cK
	}
	aO = ay
	aP = 722
	goto R
cI:
	je = m.Env.PyObject_GetAttr(m, bJ, fs)
	a = m.M
	S = je
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	jf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jf
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	aM = m.Env.PyObject_VectorcallMethod(m, jh, b, int32(-2147483645), int32(0))
	a = m.M
	Fn4616(m, ay)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fu {
		goto aP
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fv
	if fv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	if aM == 0 {
		c = 722
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fw {
		goto e
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fx
	if fx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto e
b3:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto aQ
	}
	jk = m.G20
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, fA, jl)
	a = m.M
	if jm != 0 {
		goto cL
	}
	c = 725
	goto a
aQ:
	fB = Fn4666(m, bK)
	a = m.M
	if fB != 0 {
		y = fB
		goto ao
	}
	c = 725
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
b4:
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fC {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fC + 1
cM:
	fD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fD {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fD + 1
cN:
	fE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fE {
		goto aR
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fF
	if fF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	T = bM
	aA = bL
	fG = b
	fH = 3
	goto b5
b0:
	ju = m.Env.PyObject_GetAttr(m, bN, fP)
	a = m.M
	U = ju
	goto b1
b2:
	fR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fR {
		goto aS
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fS
	if fS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	jv = m.G5
	if U == jv {
		goto j
	}
	fT = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[125])))
	bO = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[149])))
	jx = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jw, bO, jx)
	a = m.M
	if aB == 0 {
		goto cO
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fU {
		p = aB
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fU + 1
	p = aB
aT:
	jB = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[136])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jC = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fY == 0 {
		goto cP
	}
	jD = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, bP, fX)
	a = m.M
	V = jD
cQ:
	if V != 0 {
		goto cR
	}
	i = 729
	j = p
	goto b
j:
	X = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gf {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gf + 1
cS:
	jI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jI
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	aD = m.Env.PyObject_VectorcallMethod(m, jK, b, int32(-2147483646), int32(0))
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto aU
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	gi = 730
	if aD == 0 {
		c = gi
		goto a
	}
	gj = Fn4994(m, l0, aD, b+12)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gk {
		goto aV
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gl
	if gl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aV:
	if gj == 1 {
		goto cT
	}
	if gj != 0 {
		c = gi
		goto a
	}
	goto f
cO:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto aW
	}
	jy = m.G20
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_GivenExceptionMatches(m, fV, jz)
	a = m.M
	if jA != 0 {
		goto cU
	}
	c = 729
	goto a
aW:
	fW = Fn4666(m, bO)
	a = m.M
	if fW != 0 {
		p = fW
		goto aT
	}
	c = 729
	goto a
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
cP:
	jE = m.Env.PyObject_GetAttr(m, bP, fX)
	a = m.M
	V = jE
	goto cQ
cR:
	jF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jG = m.G32
	if jF == jG {
		goto cV
	}
	W = 0
	f3 = -2147483646
	f4 = b + 4
	aC = p
cW:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	jH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jH
	f5 = 0
	f6 = Fn4655(m, aC, f4, f3, f5)
	a = m.M
	if W == f5 {
		goto t
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f7 {
		goto t
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f8
	if f8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	f9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f9 {
		goto aX
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ga
	if ga != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aX:
	gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gb {
		goto aY
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gc
	if gc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aY:
	if f6 != 0 {
		goto cX
	}
	c = 729
	goto a
cV:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fZ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fZ + 1
cY:
	f0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f0 + 1
cZ:
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto aZ
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	W = bR
	f3 = 3
	f4 = b
	aC = bQ
	goto cW
cX:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f6
	gd = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gd {
		goto j
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ge
	if ge != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto j
cT:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gm {
		goto u
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gn
	if gn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
}
func Fn6717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, e, y, i, z, A, B, C, j, f, D, k, E, F int32
	var b, l, n, G, H, I, o, p, g, q, r, s, d, J, t, u int32
	var h, v int32
	var K int64
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if x != 0 {
		v = 0
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G5
	if l2 == y {
		goto e
	}
	i = 249
	if l2 == 0 {
		d = i
		goto a
	}
	z = m.G1
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	m.Env.PyErr_SetString(m, B, z+67737)
	a = m.M
	d = i
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if J != 0 {
		goto f
	}
	h = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	v = h
d:
	m.G0 = c + 16
	return v
e:
	C = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if k == 0 {
		goto g
	}
	E = m.T0[k].(func(*base.Module, int32, int32) int32)(m, f, j)
	a = m.M
	b = E
h:
	l = 255
	if b == 0 {
		d = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
i:
	K = *(*int64)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = K
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	o = m.Env.PyObject_VectorcallMethod(m, I, c, int32(-2147483644), int32(0))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto b
	}
	g = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		r = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q
j:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	if o != 0 {
		h = o
		goto c
	}
	d = l
	goto a
g:
	F = m.Env.PyObject_GetAttr(m, f, j)
	a = m.M
	b = F
	goto h
f:
	t = 0
	Fn6696(m, t)
	a = m.M
	u = m.G1
	Fn6255(m, u+81902, d, u+2714)
	a = m.M
	h = t
	goto c
}
func Fn8002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gS, b, h, gT, cK, cL, cM, gU, bo, gV, cN, gW, cO, gX, gY, aD int32
	var cP, cQ, gZ, g0, bp, g1, cR, g2, cS, g3, g4, ah, b0, cT, g5, g6 int32
	var g7, g8, g9, ha, hb, cU, hc, hd, he, b1, cV, cW, hf, bq, hg, cX int32
	var hh, cY, hi, hj, aE, cZ, c0, hk, hl, br, hm, c1, hn, c2, ho, hp int32
	var J, b2, c3, hq, hr, hs, ht, hu, hv, hw, c4, hx, hy, hz, c5, c6 int32
	var hA, c7, b3, c8, hB, aF, hC, hD, hE, hF, c9, da, db, b4, dc, hG int32
	var bs, hH, dd, hI, de, hJ, hK, aG, df, dg, hL, dh, b5, di, hM, bt int32
	var hN, dj, hO, dk, hP, hQ, u, hR, T, hS, hT, dl, hU, b6, hV, hW int32
	var hX, dm, hY, hZ, h0, aU, b7, dn, b8, do, h1, dp, dq, dr, aV, h2 int32
	var ds, b9, ca, cb, h3, h4, cc, dt, h5, h6, aW, h7, du, dv, h8, h9 int32
	var U, dw, dx, aX, ia, i, dy, dz, aY, dA, cd, ib, ic, dB, dC, dD int32
	var ce, cf, bu, V, ai, dE, c, dF, dG, dH, bv, dI, id, ie, ig, ih int32
	var dJ, ii, dK, ij, ik, j, dL, il, im, in, io, dM, dN, dO, ip, iq int32
	var ir, is, dP, dQ, cg, it, dR, dS, dT, dU, W, aH, w, dV, ch, iu int32
	var iv, dW, bw, v, dX, dY, iw, ci, ix, aZ, dZ, d0, iy, iz, iA, d1 int32
	var bx, d2, iB, iC, iD, iE, d3, iF, d4, iG, iH, s, iI, iJ, iK, iL int32
	var d5, d6, d7, aj, d8, iM, cj, d9, iN, iO, x, iP, iQ, ea, eb, ec int32
	var ed, iR, ck, by, ee, K, iS, iT, cl, cm, ef, eg, eh, ei, a0, ej int32
	var aI, ek, el, em, en, eo, ep, L, cn, eq, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, i2, i3, er, es, d, e, N, et, i4, i5, i6, i7, eu, ev int32
	var ew, i8, i9, ja, jb, jc, bz, ex, ey, ez, eA, eB, eC, O, eD, jd int32
	var je, jf, eE, eF, jg, co, jh, a1, eG, eH, ji, jj, jk, eI, P, jl int32
	var eJ, jm, eK, jn, jo, aJ, eL, eM, jp, jq, bA, eN, eO, eP, eQ, eR int32
	var eS, k, eT, jr, js, jt, ju, eU, eV, jv, cp, jw, a2, eW, eX, jx int32
	var jy, jz, eY, Q, jA, jB, cq, cr, eZ, e0, e1, e2, e3, a3, e4, aK int32
	var e5, f, e6, e7, e8, e9, ak, y, r, fa, jC, jD, jE, fb, jF, bB int32
	var jG, jH, jI, fc, jJ, fd, fe, jK, jL, jM, jN, ff, fg, jO, fh, fi int32
	var jP, fj, jQ, fk, jR, fl, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int32
	var cs, j2, fm, fn, j3, fo, fp, j4, j5, j6, fq, j7, fr, fs, j8, j9 int32
	var ft, ka, kb, fu, fv, kc, fw, kd, fx, ke, fy, kf, kg, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, H, kq, bC, ct, bD, fz, g, fA, t, kr int32
	var cu, fB, ks, cv, fC, kt, fD, fE, ku, a4, cw, fF, cx, fG, fH, fI int32
	var fJ, a5, fK, cy, cz, cA, kv, kw, cB, fL, kx, ky, kz, kA, a6, fM int32
	var bE, R, kB, kC, kD, kE, kF, bF, fN, fO, a7, fP, I, fQ, fR, fS int32
	var fT, fU, fV, kG, bG, cC, fW, X, fX, fY, kH, kI, kJ, kK, kL, bH int32
	var fZ, f0, f1, f2, f3, f4, S, f5, kM, kN, kO, kP, f6, f7, f8, kQ int32
	var kR, kS, f9, kT, kU, bI, ga, gb, gc, gd, Y, ge, kV, kW, kX, kY int32
	var gf, gg, kZ, k0, bJ, gh, gi, gj, gk, gl, gm, gn, gp, z, A, B int32
	var C, D, E, F, G, a8, a9, ba, bb, bc, bd, be, aL, bf, gq, gr int32
	var bg, bh, bi, bj, bk, bl, bm, bn, gs, gt, Z, aa, ab, ac, ad, ae int32
	var af, bK, bL, bM, bN, bO, bP, bQ, gu, gv, al, am, an, ao, ap, aq int32
	var gw, gx, cD, cE, cF, cG, l, n, o, p, q, gy, bR, bS, bT, gz int32
	var bU, bV, bW, bX, bY, bZ, gA, gB, gC, gD, gE, gF, gG, gH, ar, as int32
	var at, aM, au, gI, cH, aN, aO, aP, aQ, aR, gJ, gK, av, aw, ax, ay int32
	var gL, gM, gN, gO, az, aA, k1, k2, k3, k4, ag, gP, aB, aC int32
	var aS, k5, k6, gQ, cI, k7, gR, cJ, k8, aT float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g7, hs, ig, iD, iW, i6, ja, jf, jt, jE, j0, kn, kJ, kO, kS, kX
	_ = k4
	gS = m.G0
	b = gS - 272
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gT = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if gT == 0 {
		goto aT
	}
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		aB = cK
		aC = b
		goto h
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	aB = cM
	aC = b
h:
	m.G0 = aC + 272
	return aB
aT:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 1
	gU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bo != 0 {
		goto aU
	}
	az = 369
	aA = gU + 330
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	k1 = m.G1
	k2 = m.G17
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+67147, b)
	a = m.M
	ag = az
f:
	gP = m.G1
	Fn7830(m, gP+56834, ag, gP+2662)
	a = m.M
	aB = 0
	aC = b
	goto h
aU:
	gV = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[153])))
	gW = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if cO == 0 {
		goto aV
	}
	gX = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, bo, cN)
	a = m.M
	aD = gX
aW:
	if aD != 0 {
		goto aX
	}
	ag = 369
	goto f
aV:
	gY = m.Env.PyObject_GetAttr(m, bo, cN)
	a = m.M
	aD = gY
	goto aW
aX:
	cP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cP {
		goto Y
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cQ
	if cQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Y:
	gZ = m.G5
	if aD == gZ {
		goto p
	}
	g0 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bp != 0 {
		goto aY
	}
	az = 370
	aA = g0 + 330
	goto i
q:
	if ay == 0 {
		goto F
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gL {
		goto F
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gM
	if gM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
F:
	if ax == 0 {
		aB = av
		aC = aw
		goto h
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gN {
		aB = av
		aC = aw
		goto h
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gO
	if gO != 0 {
		aB = av
		aC = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	aB = av
	aC = aw
	goto h
r:
	gJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gJ {
		av = aN
		aw = aO
		ax = aP
		ay = aQ
		goto q
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gK
	if gK != 0 {
		av = aN
		aw = aO
		ax = aP
		ay = aQ
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	av = aN
	aw = aO
	ax = aP
	ay = aQ
	goto q
j:
	gI = m.G1
	Fn7830(m, gI+56834, aM, gI+2662)
	a = m.M
	cH = 0
	if au == cH {
		av = cH
		aw = ar
		ax = as
		ay = at
		goto q
	}
	aN = cH
	aO = ar
	aP = as
	aQ = at
	aR = au
	goto r
Z:
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
	ar = gC
	as = gD
	at = gF
	aM = gG
	au = gH
	goto j
aa:
	gA = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gA {
		ar = bU
		as = bV
		at = bX
		aM = bY
		au = bZ
		goto j
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gB
	if gB != 0 {
		ar = bU
		as = bV
		at = bX
		aM = bY
		au = bZ
		goto j
	}
	gC = bU
	gD = bV
	gE = bW
	gF = bX
	gG = bY
	gH = bZ
	goto Z
s:
	gz = 0
	bU = b
	bV = bR
	bW = bS
	bX = gz
	bY = bT
	bZ = gz
	goto aa
p:
	hf = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bq != 0 {
		goto aZ
	}
	az = 371
	aA = hf + 330
	goto i
aY:
	g1 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[153])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if cS == 0 {
		goto a0
	}
	g3 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bp, cR)
	a = m.M
	ah = g3
a1:
	if ah != 0 {
		goto a2
	}
	ag = 370
	goto f
a0:
	g4 = m.Env.PyObject_GetAttr(m, bp, cR)
	a = m.M
	ah = g4
	goto a1
a2:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if b0 != 0 {
		goto a3
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cT + 24649
	g5 = m.G17
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, cT+67147, b+256)
	a = m.M
	b1 = 0
ab:
	bR = b1
	bS = ah
	bT = 370
	goto s
a4:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto p
a3:
	g8 = m.G5
	if b0 == g8 {
		g9 = m.G1
		ha = m.G16
		hb = *(*int32)(unsafe.Add(a, uint32(ha)))
		m.Env.PyErr_SetString(m, hb, g9+70734)
		a = m.M
		b1 = 0
		goto ab
	}
	cU = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[154])))
	he = m.Env.PyDict_SetItem(m, b0, hd, ah)
	a = m.M
	if cU <= he {
		goto a4
	}
	b1 = cU
	goto ab
aZ:
	hg = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[155])))
	hh = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if cY == 0 {
		goto a5
	}
	hi = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, bq, cX)
	a = m.M
	aE = hi
a6:
	if aE != 0 {
		goto a7
	}
	ag = 371
	goto f
a5:
	hj = m.Env.PyObject_GetAttr(m, bq, cX)
	a = m.M
	aE = hj
	goto a6
a7:
	cZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cZ {
		goto ac
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c0
	if c0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ac:
	hk = m.G5
	if aE == hk {
		goto t
	}
	hl = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if br != 0 {
		goto a8
	}
	az = 372
	aA = hl + 330
	goto i
t:
	hA = m.G5
	if l1 == hA {
		goto a9
	}
	c7 = 1
	b3 = m.G26
	c8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= c8 {
		V = c7
		ai = b3
		goto k
	}
	ce = c8
	cf = c7
	bu = b3
ad:
	*(*int32)(unsafe.Add(a, uint32(bu))) = ce + 1
	V = cf
	ai = bu
k:
	dE = V
	c = ai
	dF = V
	dG = 1
ba:
	if dE != 0 {
		goto bb
	}
	dH = 0
	d = dH
	e = dH
G:
	N = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if N != 0 {
		goto bc
	}
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = et + 50949
	i4 = m.G17
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_Format(m, i5, et+67147, b+16)
	a = m.M
	l = 389
	n = b
	o = d
	p = e
	q = c
a:
	gy = m.G1
	Fn7830(m, gy+56834, l, gy+2662)
	a = m.M
	aN = 0
	aO = n
	aP = o
	aQ = p
	aR = q
	goto r
a8:
	hm = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[155])))
	hn = *(*int32)(unsafe.Add(a, uint32(br)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if c2 == 0 {
		goto bd
	}
	ho = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, br, c1)
	a = m.M
	J = ho
be:
	if J != 0 {
		goto bf
	}
	ag = 372
	goto f
bd:
	hp = m.Env.PyObject_GetAttr(m, br, c1)
	a = m.M
	J = hp
	goto be
bf:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if b2 == 0 {
		c3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = c3 + 24649
		hq = m.G17
		hr = *(*int32)(unsafe.Add(a, uint32(hq)))
		hs = m.Env.PyErr_Format(m, hr, c3+67147, b+240)
		a = m.M
		bR = 0
		bS = J
		bT = 372
		goto s
	}
	ht = m.G5
	if b2 == ht {
		hu = m.G1
		hv = m.G16
		hw = *(*int32)(unsafe.Add(a, uint32(hv)))
		m.Env.PyErr_SetString(m, hw, hu+70734)
		a = m.M
		bR = 0
		bS = J
		bT = 372
		goto s
	}
	c4 = 0
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[156])))
	hz = m.Env.PyDict_SetItem(m, b2, hy, J)
	a = m.M
	if !(c4 <= hz) {
		bR = c4
		bS = J
		bT = 372
		goto s
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c5 {
		goto t
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c6
	if c6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto t
H:
	l = cD
	n = cE
	o = 0
	p = cF
	q = cG
	goto a
ae:
	cD = 383
	cE = b
	cF = j
	cG = c
	goto H
I:
	bU = b
	bV = v
	bW = L
	bX = j
	bY = 384
	bZ = c
	goto aa
u:
	if an == 0 {
		ar = al
		as = am
		at = ao
		aM = ap
		au = aq
		goto j
	}
	gw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gw {
		ar = al
		as = am
		at = ao
		aM = ap
		au = aq
		goto j
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gx
	if gx == 0 {
		gC = al
		gD = am
		gE = an
		gF = ao
		gG = ap
		gH = aq
		goto Z
	}
	ar = al
	as = am
	at = ao
	aM = ap
	au = aq
	goto j
af:
	gu = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gu {
		al = bL
		am = bM
		an = bN
		ao = bO
		ap = bP
		aq = bQ
		goto u
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gv
	if gv != 0 {
		al = bL
		am = bM
		an = bN
		ao = bO
		ap = bP
		aq = bQ
		goto u
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	al = bL
	am = bM
	an = bN
	ao = bO
	ap = bP
	aq = bQ
	goto u
g:
	if Z == 0 {
		al = aa
		am = ab
		an = ac
		ao = ad
		ap = ae
		aq = af
		goto u
	}
	bK = Z
	bL = aa
	bM = ab
	bN = ac
	bO = ad
	bP = ae
	bQ = af
	goto af
ag:
	bK = O
	bL = b
	bM = d
	bN = 0
	bO = e
	bP = 392
	bQ = c
	goto af
J:
	gs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gs {
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		ad = bk
		ae = bl
		af = bm
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gt
	if gt != 0 {
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		ad = bk
		ae = bl
		af = bm
		goto g
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	Z = bg
	aa = bh
	ab = bi
	ac = bj
	ad = bk
	ae = bl
	af = bm
	goto g
v:
	gq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gq {
		goto ah
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gr
	if gr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ah:
	if bf == 0 {
		Z = a8
		aa = a9
		ab = ba
		ac = bb
		ad = bc
		ae = bd
		af = be
		goto g
	}
	bg = a8
	bh = a9
	bi = ba
	bj = bb
	bk = bc
	bl = bd
	bm = be
	bn = bf
	goto J
b:
	a8 = z
	a9 = A
	ba = B
	bb = C
	bc = D
	bd = E
	be = F
	aL = G
	bf = 0
	goto v
a9:
	hB = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if aF == 0 {
		az = 375
		aA = hB + 12936
		goto i
	}
	hC = m.G26
	if aF == hC {
		goto ai
	}
	hD = m.G14
	if aF == hD {
		goto ai
	}
	hE = m.G5
	if aF != hE {
		goto bg
	}
ai:
	hF = m.G26
	da = base.B2i32(aF == hF)
bh:
	if da == 0 {
		goto bi
	}
	db = 0
	b4 = m.G14
	dc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if dc < 1073741824 {
		ce = dc
		cf = db
		bu = b4
		goto ad
	}
	V = db
	ai = b4
	goto k
bg:
	c9 = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	if 0 <= c9 {
		da = c9
		goto bh
	}
	ag = 375
	goto f
bi:
	hG = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bs == 0 {
		az = 377
		aA = hG + 330
		goto i
	}
	hH = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[155])))
	hI = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if de == 0 {
		goto bj
	}
	hJ = m.T0[de].(func(*base.Module, int32, int32) int32)(m, bs, dd)
	a = m.M
	aG = hJ
bk:
	if aG != 0 {
		goto bl
	}
	ag = 377
	goto f
bj:
	hK = m.Env.PyObject_GetAttr(m, bs, dd)
	a = m.M
	aG = hK
	goto bk
bl:
	df = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < df {
		goto aj
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dg
	if dg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aj:
	hL = m.G5
	if aG != hL {
		goto bm
	}
	dh = 1
	b5 = m.G26
	di = *(*int32)(unsafe.Add(a, uint32(b5)))
	if di < 1073741824 {
		ce = di
		cf = dh
		bu = b5
		goto ad
	}
	V = dh
	ai = b5
	goto k
bm:
	hM = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bt == 0 {
		az = 378
		aA = hM + 330
		goto i
	}
	hN = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[155])))
	hO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if dk == 0 {
		goto bn
	}
	hP = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, bt, dj)
	a = m.M
	u = hP
bo:
	if u != 0 {
		goto bp
	}
	ag = 378
	goto f
bn:
	hQ = m.Env.PyObject_GetAttr(m, bt, dj)
	a = m.M
	u = hQ
	goto bo
bp:
	hR = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[157])))
	hS = m.G5
	if T == hS {
		goto w
	}
	hT = m.G26
	if u == T {
		i = hT
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hU = m.G25
	if dl != hU {
		goto bq
	}
	aS = *(*float64)(unsafe.Add(a, uint32(u)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 15 < uint32(b6) {
		goto br
	}
	hV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hW = m.G26
	if base.F64_ge(aS, base.F64_convert_i32_s(hV*(1-b6&3))) != 0 {
		i = hW
		goto d
	}
K:
	ia = m.G14
	i = ia
d:
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aY + 1
	if aY == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	dA = m.G26
	cd = base.B2i32(i == dA)
	if i == dA {
		V = cd
		ai = i
		goto k
	}
	ib = m.G14
	if i == ib {
		V = cd
		ai = i
		goto k
	}
	ic = m.G5
	if i == ic {
		V = cd
		ai = i
		goto k
	}
	dB = 0
	dC = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dC < dB {
		goto bs
	}
	dD = 0
	dE = dC
	c = i
	dF = dD
	dG = dD
	goto ba
w:
	dx = m.Env.PyObject_RichCompare(m, u, T, int32(5))
	a = m.M
	if dx != 0 {
		i = dx
		goto d
	}
	aX = 0
	z = aX
	A = b
	B = aX
	C = aX
	D = aX
	E = 378
	F = aX
	G = u
	goto b
bq:
	h0 = m.G27
	if dl != h0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if aU != b7 {
		goto bt
	}
	aV = int32(uint32(aU) >> 3)
bu:
	h2 = m.G26
	if aV == 0 {
		U = h2
		goto x
	}
	if aV == 1 {
		goto bv
	}
	ds = aV<<2 + 8
	b9 = u + ds
	ca = aV
	cb = T + ds
bw:
	h3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	h4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = h3 - h4
	if uint32(ca) < 2 {
		aW = cc
		goto al
	}
	dt = -4
	if cc == 0 {
		b9 = b9 + dt
		ca = ca + -1
		cb = cb + dt
		goto bw
	}
	aW = cc
al:
	h7 = m.G26
	if aW == 0 {
		U = h7
		goto x
	}
	if aU&2 != 0 {
		goto bx
	}
	du = aW
by:
	dv = du
bz:
	h8 = m.G26
	if -1 < dv {
		U = h8
		goto x
	}
bA:
	h9 = m.G14
	U = h9
x:
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		i = U
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dw + 1
	i = U
	goto d
br:
	if uint64(base.I64_reinterpret_f64(aS)<<1) < 18437736874454810624 {
		goto bB
	}
	hX = m.G26
	if base.F64_ge(aS, float64(0)) == 0 {
		goto K
	}
	i = hX
	goto d
bB:
	dm = b6 & 3
	if base.F64_ge(aS, float64(0)) == 0 {
		goto bC
	}
	hY = m.G26
	if 1 < uint32(dm) {
		i = hY
		goto d
	}
	if base.F64_lt(aS, float64(1.073741824e+09)) != 0 {
		goto K
	}
	goto w
bC:
	if dm == 0 {
		goto K
	}
	hZ = m.G26
	if base.F64_gt(aS, float64(-1.073741824e+09)) == 0 {
		goto w
	}
	i = hZ
	goto d
bt:
	dn = 3
	b8 = aU & dn
	do = b7 & dn
	if uint32(do) < uint32(b8) {
		goto bA
	}
	h1 = m.G26
	if uint32(b8) < uint32(do) {
		U = h1
		goto x
	}
	dp = 3
	dq = int32(uint32(aU) >> (uint(dp) % 32))
	dr = (dq - int32(uint32(b7)>>(uint(dp)%32))) * (1 - b8)
	if dr != 0 {
		dv = dr
		goto bz
	}
	aV = dq
	goto bu
bv:
	h5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aW = h5 - h6
	goto al
bx:
	du = 0 - aW
	goto by
bs:
	cD = 381
	cE = b
	cF = dB
	cG = i
	goto H
bb:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bv == 0 {
		dI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = dI + 330
		id = m.G17
		ie = *(*int32)(unsafe.Add(a, uint32(id)))
		ig = m.Env.PyErr_Format(m, ie, dI+67147, b+192)
		a = m.M
		cD = 382
		cE = b
		cF = 0
		cG = c
		goto H
	}
	ih = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[158])))
	ii = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if dK == 0 {
		goto bD
	}
	ij = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, bv, dJ)
	a = m.M
	j = ij
bE:
	dL = 0
	if j != 0 {
		goto bF
	}
	l = 382
	n = b
	o = dL
	p = 0
	q = c
	goto a
bD:
	ik = m.Env.PyObject_GetAttr(m, bv, dJ)
	a = m.M
	j = ik
	goto bE
bF:
	il = m.G26
	if l1 == il {
		goto am
	}
	im = m.G14
	if l1 == im {
		goto am
	}
	in = m.G5
	if l1 != in {
		goto bG
	}
am:
	io = m.G26
	dN = base.B2i32(l1 == io)
bH:
	if dN == 0 {
		goto bI
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dO {
		w = l1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dO + 1
	w = l1
l:
	dV = m.G26
	ch = base.B2i32(w == dV)
	if w == dV {
		bw = ch
		goto M
	}
	iu = m.G14
	if w == iu {
		bw = ch
		goto M
	}
	iv = m.G5
	if w == iv {
		bw = ch
		goto M
	}
	dW = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dW < 0 {
		goto bJ
	}
	bw = dW
M:
	v = w
	dX = bw
bK:
	if dX == 0 {
		goto bL
	}
	dY = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[159])))
	ci = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[160])))
	ix = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, iw, ci, ix)
	a = m.M
	if aZ == 0 {
		goto bM
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dZ {
		K = aZ
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dZ + 1
	K = aZ
an:
	iS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iT = m.G32
	if iS == iT {
		goto bN
	}
	a0 = K
	ej = b + 264
	aI = 0
	ek = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aI
	el = Fn7829(m, a0, ej, ek)
	a = m.M
	if aI == 0 {
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto N
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	eo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eo {
		goto ao
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ep
	if ep != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ao:
	if el != 0 {
		L = el
		goto m
	}
	l = 385
	n = b
	o = v
	p = j
	q = c
	goto a
bG:
	dM = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if dM < 0 {
		goto ae
	}
	dN = dM
	goto bH
m:
	cn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cn != 0 {
		goto bP
	}
	eq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eq + 24649
	iU = m.G17
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_Format(m, iV, eq+67147, b+224)
	a = m.M
	goto I
ap:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if d7 != 0 {
		goto bQ
	}
	if 1073741823 < aj {
		goto aq
	}
	d8 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d8
	if d8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	iM = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[161])))
	d9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < d9 {
		x = cj
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = d9 + 1
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[161])))
	x = iO
ar:
	iP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iQ = m.G33
	if iP != iQ {
		goto bR
	}
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if ea <= 1073741823 {
		goto bS
	}
	L = x
	goto m
bJ:
	l = 386
	n = b
	o = w
	p = j
	q = c
	goto a
bI:
	ip = m.G26
	if j == ip {
		goto as
	}
	iq = m.G14
	if j == iq {
		goto as
	}
	ir = m.G5
	if j != ir {
		goto bT
	}
as:
	is = m.G26
	dQ = base.B2i32(j == is)
bU:
	if dQ == 0 {
		goto bV
	}
	cg = Fn7957(m, j, -1)
	a = m.M
	if cg != 0 {
		goto bW
	}
	l = 383
	n = b
	o = dL
	p = j
	q = c
	goto a
bT:
	dP = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if dP < 0 {
		goto ae
	}
	dQ = dP
	goto bU
at:
	if 1073741823 < aH {
		w = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aH + 1
	if aH == 1073741823 {
		w = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aH
	if aH != 0 {
		w = W
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	w = W
	goto l
bV:
	dR = m.G5
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		v = dR
		dX = 0
		goto bK
	}
	dT = m.G5
	dU = dS + 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	W = dT
	aH = dU
	goto at
bW:
	it = *(*int32)(unsafe.Add(a, uint32(cg)))
	W = cg
	aH = it
	goto at
bL:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bx != 0 {
		goto bX
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d2 + 330
	iB = m.G17
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, d2+67147, b+208)
	a = m.M
	l = 387
	n = b
	o = v
	p = j
	q = c
	goto a
bM:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto au
	}
	iy = m.G20
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, d0, iz)
	a = m.M
	if iA != 0 {
		goto bY
	}
	l = 385
	n = b
	o = v
	p = j
	q = c
	goto a
au:
	d1 = Fn7833(m, ci)
	a = m.M
	if d1 != 0 {
		K = d1
		goto an
	}
	l = 385
	n = b
	o = v
	p = j
	q = c
	goto a
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bX:
	iE = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[155])))
	iF = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if d4 == 0 {
		goto bZ
	}
	iG = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, bx, d3)
	a = m.M
	s = iG
b0:
	if s != 0 {
		goto b1
	}
	l = 387
	n = b
	o = v
	p = j
	q = c
	goto a
bZ:
	iH = m.Env.PyObject_GetAttr(m, bx, d3)
	a = m.M
	s = iH
	goto b0
b1:
	iI = m.G26
	if s == iI {
		goto av
	}
	iJ = m.G14
	if s == iJ {
		goto av
	}
	iK = m.G5
	if s != iK {
		goto b2
	}
av:
	iL = m.G26
	d7 = base.B2i32(s == iL)
	goto ap
b2:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if d5 <= d6 {
		d7 = d6
		goto ap
	}
	Z = s
	aa = b
	ab = v
	ac = d5
	ad = j
	ae = 387
	af = c
	goto g
bQ:
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	if aj == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	x = s
	goto ar
aw:
	if 1073741823 < ck {
		L = by
		goto m
	}
	ee = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ee
	if ee != 0 {
		L = by
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	L = by
	goto m
bR:
	ec = m.Env.PyObject_Str(m, x)
	a = m.M
	if ec != 0 {
		goto b3
	}
	ed = 0
	bg = ed
	bh = b
	bi = v
	bj = ed
	bk = j
	bl = 387
	bm = c
	bn = x
	goto J
bS:
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = eb
	ck = eb
	by = x
	goto aw
b3:
	iR = *(*int32)(unsafe.Add(a, uint32(x)))
	ck = iR
	by = ec
	goto aw
bN:
	cl = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ef {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ef + 1
b4:
	eg = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eg {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eg + 1
b5:
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto ax
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ax:
	a0 = cl
	ej = b + 260
	aI = cm
	ek = 2
	goto bO
bP:
	iX = m.G5
	if cn == iX {
		iY = m.G1
		iZ = m.G16
		i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
		m.Env.PyErr_SetString(m, i0, iY+70734)
		a = m.M
		goto I
	}
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[162])))
	i3 = m.Env.PyDict_SetItem(m, cn, i2, L)
	a = m.M
	if i3 < 0 {
		goto I
	}
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < er {
		d = v
		e = j
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = es
	if es != 0 {
		d = v
		e = j
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = v
	e = j
	goto G
bc:
	i7 = m.G5
	if N == i7 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eu {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eu + 1
b6:
	ev = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ev != 0 {
		goto b7
	}
	ew = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ew + 24649
	i8 = m.G17
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, ew+67147, b+160)
	a = m.M
	Z = N
	aa = b
	ab = d
	ac = 0
	ad = e
	ae = 390
	af = c
	goto g
n:
	k = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if k != 0 {
		goto b8
	}
	eT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eT + 48927
	jr = m.G17
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, eT+67147, b+32)
	a = m.M
	l = 394
	n = b
	o = d
	p = e
	q = c
	goto a
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ev
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = N
	bz = m.Env.PyObject_VectorcallMethod(m, jc, b+260, int32(-2147483646), int32(0))
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto ay
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	if bz == 0 {
		l = 390
		n = b
		o = d
		p = e
		q = c
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ez {
		goto az
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eA
	if eA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
az:
	if dG != 0 {
		eC = dF
		goto aA
	}
	eB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= eB {
		eC = eB
		goto aA
	}
	l = 391
	n = b
	o = d
	p = e
	q = c
	goto a
aA:
	if eC == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if O == 0 {
		eD = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = eD + 50949
		jd = m.G17
		je = *(*int32)(unsafe.Add(a, uint32(jd)))
		jf = m.Env.PyErr_Format(m, je, eD+67147, b+176)
		a = m.M
		l = 392
		n = b
		o = d
		p = e
		q = c
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eE {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eE + 1
b9:
	eF = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[159])))
	co = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[164])))
	jh = *(*int32)(unsafe.Add(a, uint32(co)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, jg, co, jh)
	a = m.M
	if a1 == 0 {
		goto ca
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eG {
		P = a1
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eG + 1
	P = a1
aB:
	jl = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[165])))
	jm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if eK == 0 {
		goto cb
	}
	jn = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, P, eJ)
	a = m.M
	aJ = jn
cc:
	if aJ != 0 {
		goto cd
	}
	bg = O
	bh = b
	bi = d
	bj = 0
	bk = e
	bl = 392
	bm = c
	bn = P
	goto J
ca:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto ce
	}
	ji = m.G20
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eH, jj)
	a = m.M
	if jk == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	eI = Fn7833(m, co)
	a = m.M
	if eI == 0 {
		goto ag
	}
	P = eI
	goto aB
cb:
	jo = m.Env.PyObject_GetAttr(m, P, eJ)
	a = m.M
	aJ = jo
	goto cc
cd:
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto aC
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aJ
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = O
	bA = m.Env.PyObject_VectorcallMethod(m, jq, b+260, int32(-2147483646), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eN {
		goto aD
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eO
	if eO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aD:
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eP {
		goto aE
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eQ
	if eQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	if bA == 0 {
		l = 392
		n = b
		o = d
		p = e
		q = c
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eS
	if eS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto n
b8:
	ju = m.G5
	if k == ju {
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eU + 1
cf:
	eV = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[159])))
	cp = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[167])))
	jw = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cp, jw)
	a = m.M
	if a2 == 0 {
		goto cg
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eW {
		Q = a2
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eW + 1
	Q = a2
aF:
	jA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jB = m.G32
	if jA == jB {
		goto ch
	}
	e3 = b + 264
	a3 = Q
	e4 = -2147483648
	aK = 0
ci:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aK
	f = Fn7829(m, a3, e3, e4)
	a = m.M
	if aK == e5 {
		goto P
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e6 {
		goto P
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e7
	if e7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
P:
	e8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aG:
	ak = 0
	y = 395
	if f != 0 {
		goto cj
	}
	z = 0
	A = b
	B = d
	C = ak
	D = e
	E = y
	F = c
	G = k
	goto b
aH:
	gp = 0
	z = gp
	A = b
	B = d
	C = gp
	D = e
	E = 395
	F = c
	G = k
	goto b
y:
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S != 0 {
		goto ck
	}
	f5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f5 + 59455
	kM = m.G17
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_Format(m, kN, f5+67147, b+48)
	a = m.M
	l = 396
	n = b
	o = d
	p = e
	q = c
	goto a
cg:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto cl
	}
	jx = m.G20
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, eX, jy)
	a = m.M
	if jz == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	eY = Fn7833(m, cp)
	a = m.M
	if eY == 0 {
		goto aH
	}
	Q = eY
	goto aF
ch:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eZ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eZ + 1
cm:
	e0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e0 + 1
cn:
	e1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e1 {
		goto aI
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e2
	if e2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	e3 = b + 260
	a3 = cq
	e4 = 1
	aK = cr
	goto ci
cj:
	r = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if r == 0 {
		fa = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = fa + 76337
		jC = m.G17
		jD = *(*int32)(unsafe.Add(a, uint32(jC)))
		jE = m.Env.PyErr_Format(m, jD, fa+67147, b+96)
		a = m.M
		z = f
		A = b
		B = d
		C = ak
		D = e
		E = y
		F = c
		G = k
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jF = m.G25
	if fb != jF {
		goto co
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jG = m.G25
	if bB != jG {
		goto cp
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	k6 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	jH = m.Env.PyFloat_FromDouble(m, base.F64_sub(k5, k6))
	a = m.M
	H = jH
e:
	if H == 0 {
		z = f
		A = b
		B = d
		C = ak
		D = e
		E = y
		F = c
		G = k
		goto b
	}
	kq = *(*int32)(unsafe.Add(a, uint32(f)))
	ct = kq
	bD = H
cq:
	if 1073741823 < ct {
		g = bD
		goto o
	}
	fz = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fz
	if fz != 0 {
		g = bD
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = bD
o:
	fA = 0
	t = m.Env.PyLong_FromLong(m, fA)
	a = m.M
	if t != 0 {
		goto cr
	}
	z = fA
	A = b
	B = d
	C = g
	D = e
	E = y
	F = c
	G = k
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	ct = bC
	bD = f
	goto cq
co:
	j1 = m.G27
	if fb != j1 {
		goto cs
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j2 = m.G27
	if cs != j2 {
		goto ct
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(fm) {
		goto cu
	}
	fn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(fn) {
		goto aJ
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fo = j3 * (1 - fn&3)
	if fo != 0 {
		goto cv
	}
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	if fp <= 1073741823 {
		goto cw
	}
	g = f
	goto o
cp:
	jI = m.G27
	if bB != jI {
		goto cx
	}
	fc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(fc) {
		goto cy
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fd = jJ * (1 - fc&3)
	if fd != 0 {
		goto cz
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)))
	if fe <= 1073741823 {
		goto cA
	}
	g = f
	goto o
cx:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+87)))
	if jM&1 == 0 {
		goto R
	}
	jN = m.G25
	ff = *(*int32)(unsafe.Add(a, uint32(jN)+48))
	if ff == 0 {
		goto R
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	if fg == 0 {
		goto R
	}
	jO = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, f, r)
	a = m.M
	H = jO
	goto e
S:
	k7 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	jL = m.Env.PyFloat_FromDouble(m, base.F64_sub(k7, cI))
	a = m.M
	H = jL
	goto e
cz:
	cI = base.F64_convert_i32_s(fd)
	goto S
cy:
	gQ = m.Env.PyLong_AsDouble(m, r)
	a = m.M
	if base.F64_ne(gQ, float64(-1)) != 0 {
		cI = gQ
		goto S
	}
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK == 0 {
		cI = float64(-1)
		goto S
	}
	z = f
	A = b
	B = d
	C = ak
	D = e
	E = y
	F = c
	G = k
	goto b
cA:
	bC = fe + 1
	goto Q
R:
	fh = *(*int32)(unsafe.Add(a, uint32(bB)+48))
	if fh == 0 {
		goto z
	}
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	if fi == 0 {
		goto z
	}
	jP = m.G39
	fj = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, f, r)
	a = m.M
	if jP != fj {
		H = fj
		goto e
	}
	jQ = m.G39
	fk = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < fk {
		goto z
	}
	jR = m.G39
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = fl
	if fl != 0 {
		goto z
	}
	jS = m.G39
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 45
	jT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jU
	jX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 260
	jY = m.G16
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, jX+106444, b+128)
	a = m.M
	z = f
	A = b
	B = d
	C = ak
	D = e
	E = y
	F = c
	G = k
	goto b
T:
	k8 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	kp = m.Env.PyFloat_FromDouble(m, base.F64_sub(cJ, k8))
	a = m.M
	H = kp
	goto e
cs:
	ko = m.Env.PyNumber_Subtract(m, f, r)
	a = m.M
	H = ko
	goto e
U:
	fu = *(*int32)(unsafe.Add(a, uint32(cs)+48))
	if fu == 0 {
		goto A
	}
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if fv == 0 {
		goto A
	}
	kc = m.G39
	fw = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, f, r)
	a = m.M
	if kc != fw {
		H = fw
		goto e
	}
	kd = m.G39
	fx = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < fx {
		goto A
	}
	ke = m.G39
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = fy
	if fy != 0 {
		goto A
	}
	kf = m.G39
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 45
	kg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kh
	kk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 260
	kl = m.G16
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_Format(m, km, kk+106444, b+144)
	a = m.M
	z = f
	A = b
	B = d
	C = ak
	D = e
	E = y
	F = c
	G = k
	goto b
ct:
	j9 = m.G25
	if cs != j9 {
		goto U
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(ft) {
		goto cB
	}
	ka = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cJ = base.F64_convert_i32_s(ka * (1 - ft&3))
	goto T
aJ:
	j7 = m.G27
	fr = *(*int32)(unsafe.Add(a, uint32(j7)+48))
	if fr == 0 {
		goto U
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	if fs == 0 {
		goto U
	}
	j8 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, f, r)
	a = m.M
	H = j8
	goto e
cu:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if j6&1 == 0 {
		goto aJ
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)))
	if fq <= 1073741823 {
		goto cC
	}
	g = f
	goto o
cv:
	j4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j5 = m.Env.PyLong_FromSsize_t(m, j4*(1-fm&3)-fo)
	a = m.M
	H = j5
	goto e
cw:
	bC = fp + 1
	goto Q
cC:
	bC = fq + 1
	goto Q
cB:
	gR = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(gR, float64(-1)) != 0 {
		cJ = gR
		goto T
	}
	kb = m.Env.PyErr_Occurred(m)
	a = m.M
	if kb == 0 {
		cJ = float64(-1)
		goto T
	}
	z = f
	A = b
	B = d
	C = ak
	D = e
	E = y
	F = c
	G = k
	goto b
cr:
	kr = m.G5
	if t == kr {
		goto aK
	}
	cu = 0
	if g == t {
		I = cu
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ks = m.G25
	if fB != ks {
		goto cD
	}
	aT = *(*float64)(unsafe.Add(a, uint32(g)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(cv) {
		goto cE
	}
	fC = 1
	kt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if base.F64_gt(aT, base.F64_convert_i32_s(kt*(fC-cv&3))) != 0 {
		I = fC
		goto c
	}
V:
	I = 0
c:
	fQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fQ {
		goto aL
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fR
	if fR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	if I == 0 {
		goto cF
	}
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if fS <= 1073741823 {
		goto cG
	}
	X = g
W:
	fX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if fX != 0 {
		goto cH
	}
	fY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY + 24649
	kH = m.G17
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_Format(m, kI, fY+67147, b+112)
	a = m.M
	z = X
	A = b
	B = d
	C = 0
	D = e
	E = y
	F = c
	G = k
	goto b
B:
	fP = 0
	if fP <= a7 {
		I = a7
		goto c
	}
	a8 = fP
	a9 = b
	ba = d
	bb = g
	bc = e
	bd = y
	be = c
	aL = k
	bf = t
	goto v
aM:
	R = m.Env.PyObject_RichCompare(m, g, t, int32(4))
	a = m.M
	if R != 0 {
		goto cI
	}
	a8 = 0
	a9 = b
	ba = d
	bb = g
	bc = e
	bd = y
	be = c
	aL = k
	bf = t
	goto v
C:
	I = base.B2i32(0 < bE)
	goto c
X:
	if a6 == 0 {
		I = cu
		goto c
	}
	if a4&2 != 0 {
		goto cJ
	}
	fM = a6
cK:
	bE = fM
	goto C
cL:
	kz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a6 = kz - kA
	goto X
aK:
	kx = m.Env.PyObject_RichCompare(m, g, t, int32(4))
	a = m.M
	ky = Fn7968(m, kx)
	a = m.M
	a7 = ky
	goto B
cD:
	ku = m.G27
	if fB != ku {
		goto aK
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a4 != cw {
		goto cM
	}
	a5 = int32(uint32(a4) >> 3)
cN:
	if a5 == 0 {
		I = cu
		goto c
	}
	if a5 == 1 {
		goto cL
	}
	fK = a5<<2 + 8
	cy = a5
	cz = g + fK
	cA = t + fK
cO:
	kv = *(*int32)(unsafe.Add(a, uint32(cz)))
	kw = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = kv - kw
	if uint32(cy) < 2 {
		a6 = cB
		goto X
	}
	fL = -4
	if cB == 0 {
		cy = cy + -1
		cz = cz + fL
		cA = cA + fL
		goto cO
	}
	a6 = cB
	goto X
cE:
	if uint64(base.I64_reinterpret_f64(aT)<<1) < 18437736874454810624 {
		goto cP
	}
	if base.F64_gt(aT, float64(0)) == 0 {
		goto V
	}
	I = 1
	goto c
cP:
	fD = cv & 3
	if base.F64_ge(aT, float64(0)) == 0 {
		goto cQ
	}
	fE = 1
	if uint32(fE) < uint32(fD) {
		I = fE
		goto c
	}
	if base.F64_lt(aT, float64(1.073741824e+09)) != 0 {
		goto V
	}
	goto aM
cQ:
	if fD == 0 {
		goto V
	}
	if base.F64_gt(aT, float64(-1.073741824e+09)) == 0 {
		goto aM
	}
	I = 1
	goto c
cM:
	fF = 3
	cx = a4 & fF
	fG = cw & fF
	if !(uint32(cx) <= uint32(fG)) {
		bE = -1
		goto C
	}
	if !(uint32(fG) <= uint32(cx)) {
		bE = 1
		goto C
	}
	fH = 3
	fI = int32(uint32(a4) >> (uint(fH) % 32))
	fJ = (fI - int32(uint32(cw)>>(uint(fH)%32))) * (1 - cx)
	if fJ != 0 {
		bE = fJ
		goto C
	}
	a5 = fI
	goto cN
cJ:
	fM = 0 - a6
	goto cK
cI:
	kB = m.G26
	if R == kB {
		goto aN
	}
	kC = m.G14
	if R == kC {
		goto aN
	}
	kD = m.G5
	if R != kD {
		goto cR
	}
aN:
	kE = m.G26
	bF = base.B2i32(R == kE)
cS:
	fN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fN {
		a7 = bF
		goto B
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fO
	if fO != 0 {
		a7 = bF
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	a7 = bF
	goto B
cR:
	kF = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	bF = kF
	goto cS
aO:
	if 1073741823 < cC {
		X = bG
		goto W
	}
	fW = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		X = bG
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = bG
	goto W
cF:
	fU = 0
	fV = m.Env.PyLong_FromLong(m, fU)
	a = m.M
	if fV != 0 {
		goto cT
	}
	a8 = 0
	a9 = b
	ba = d
	bb = g
	bc = e
	bd = y
	be = c
	aL = k
	bf = fU
	goto v
cG:
	fT = fS + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = fT
	bG = g
	cC = fT
	goto aO
cT:
	kG = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = fV
	cC = kG
	goto aO
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = X
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = k
	bH = m.Env.PyObject_VectorcallMethod(m, kL, b+260, int32(-2147483645), int32(0))
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fZ {
		goto aP
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f0
	if f0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	f1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f1 {
		goto aQ
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f2
	if f2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aQ:
	if bH == 0 {
		l = 395
		n = b
		o = d
		p = e
		q = c
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < f3 {
		goto y
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f4
	if f4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	goto y
ck:
	kP = m.G5
	if S == kP {
		goto D
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f6 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = f6 + 1
cU:
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if f7 != 0 {
		goto cV
	}
	f8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f8 + 24642
	kQ = m.G17
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, f8+67147, b+80)
	a = m.M
	Z = S
	aa = b
	ab = d
	ac = 0
	ad = e
	ae = 397
	af = c
	goto g
D:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if Y != 0 {
		goto cW
	}
	ge = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ge + 50949
	kV = m.G17
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, ge+67147, b+64)
	a = m.M
	l = 398
	n = b
	o = d
	p = e
	q = c
	goto a
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f7
	f9 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = S
	bI = m.Env.PyObject_VectorcallMethod(m, kU, b+260, int32(-2147483645), int32(0))
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ga {
		goto aR
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gb
	if gb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aR:
	if bI == 0 {
		l = 397
		n = b
		o = d
		p = e
		q = c
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gc {
		goto D
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gd
	if gd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto D
cW:
	kY = m.G5
	if Y == kY {
		goto E
	}
	gf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gf {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gf + 1
cX:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gg
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Y
	bJ = m.Env.PyObject_VectorcallMethod(m, k0, b+260, int32(-2147483647), gg)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gh {
		goto aS
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gi
	if gi != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aS:
	if bJ != 0 {
		goto cY
	}
	l = 399
	n = b
	o = d
	p = e
	q = c
	goto a
E:
	gl = m.G5
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < gm {
		aN = gl
		aO = b
		aP = d
		aQ = e
		aR = c
		goto r
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = gm + 1
	aN = gn
	aO = b
	aP = d
	aQ = e
	aR = c
	goto r
cY:
	gj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gj {
		goto E
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gk
	if gk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto E
}
func Fn9964(m *base.Module) int32 {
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
	bV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[174])))
	bY = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[175])))
	bZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[176])))
	aD = Fn9993(m, b+284, b+288, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[177]))) = aD
	if aD == 0 {
		goto a
	}
	w = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[183])))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[184])))
	aE = Fn9993(m, b+280, b+288, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185]))) = aE
	if aE == 0 {
		goto a
	}
	am = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[174])))
	cb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[175])))
	cc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[188])))
	aF = Fn9993(m, b+276, b+288, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[189]))) = aF
	if aF == 0 {
		goto a
	}
	D = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[174])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[194])))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[195])))
	aG = Fn9993(m, b+272, b+288, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[196]))) = aG
	if aG == 0 {
		goto a
	}
	E = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[174])))
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[202])))
	aH = Fn9993(m, b+268, b+288, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[203]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	aI = Fn9993(m, b+264, b+288, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211]))) = aI
	if aI == 0 {
		goto a
	}
	x = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216])))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[217])))
	aJ = Fn9993(m, b+260, b+288, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[218]))) = aJ
	if aJ == 0 {
		goto a
	}
	F = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[223])))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[224])))
	aK = Fn9993(m, b+256, b+288, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[225]))) = aK
	if aK == 0 {
		goto a
	}
	y = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[228])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[229])))
	aL = Fn9993(m, b+252, b+288, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[230]))) = aL
	if aL == 0 {
		goto a
	}
	q = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174])))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237])))
	aM = Fn9993(m, b+248, b+288, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238]))) = aM
	if aM == 0 {
		goto a
	}
	r = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = da
	db = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[243])))
	df = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[244])))
	aN = Fn9993(m, b+244, b+288, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[245]))) = aN
	if aN == 0 {
		goto a
	}
	f = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[252])))
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253])))
	aO = Fn9993(m, b+240, b+288, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[254]))) = aO
	if aO == 0 {
		goto a
	}
	G = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[174])))
	dA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[258])))
	dB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[259])))
	aP = Fn9993(m, b+236, b+288, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[260]))) = aP
	if aP == 0 {
		goto a
	}
	W = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[174])))
	dG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[262])))
	dH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[263])))
	aQ = Fn9993(m, b+232, b+288, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[264]))) = aQ
	if aQ == 0 {
		goto a
	}
	an = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[174])))
	dL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[266])))
	dM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[267])))
	aR = Fn9993(m, b+228, b+288, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[268]))) = aR
	if aR == 0 {
		goto a
	}
	ao = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[174])))
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[270])))
	dR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[271])))
	aS = Fn9993(m, b+224, b+288, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[272]))) = aS
	if aS == 0 {
		goto a
	}
	ap = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[174])))
	dV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[179])))
	dW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[274])))
	aT = Fn9993(m, b+220, b+288, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[275]))) = aT
	if aT == 0 {
		goto a
	}
	aq = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[174])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[277])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[278])))
	aU = Fn9993(m, b+216, b+288, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[279]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[174])))
	d7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[283])))
	d8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[284])))
	aV = Fn9993(m, b+212, b+288, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[285]))) = aV
	if aV == 0 {
		goto a
	}
	I = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[174])))
	ee = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[288])))
	ef = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[289])))
	aW = Fn9993(m, b+208, b+288, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[290]))) = aW
	if aW == 0 {
		goto a
	}
	J = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[174])))
	el = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[293])))
	em = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[294])))
	aX = Fn9993(m, b+204, b+288, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[295]))) = aX
	if aX == 0 {
		goto a
	}
	z = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = er
	es = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	et = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[299])))
	eu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[300])))
	aY = Fn9993(m, b+200, b+288, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[301]))) = aY
	if aY == 0 {
		goto a
	}
	X = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[174])))
	ez = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[304])))
	eA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[305])))
	aZ = Fn9993(m, b+196, b+288, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[306]))) = aZ
	if aZ == 0 {
		goto a
	}
	s = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	eI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[310])))
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[311])))
	a0 = Fn9993(m, b+192, b+288, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[312]))) = a0
	if a0 == 0 {
		goto a
	}
	i = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eU
	a1 = Fn9993(m, b+188, b+288, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319]))) = a1
	if a1 == 0 {
		goto a
	}
	t = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[323])))
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[324])))
	a2 = Fn9993(m, b+184, b+288, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[325]))) = a2
	if a2 == 0 {
		goto a
	}
	A = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	fa = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[327])))
	fb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[328])))
	a3 = Fn9993(m, b+180, b+288, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[329]))) = a3
	if a3 == 0 {
		goto a
	}
	K = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[174])))
	fh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[332])))
	fi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[333])))
	a4 = Fn9993(m, b+176, b+288, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[334]))) = a4
	if a4 == 0 {
		goto a
	}
	Y = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[174])))
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[336])))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[337])))
	a5 = Fn9993(m, b+172, b+288, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[338]))) = a5
	if a5 == 0 {
		goto a
	}
	L = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[174])))
	fu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[341])))
	fv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[342])))
	a6 = Fn9993(m, b+168, b+288, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[343]))) = a6
	if a6 == 0 {
		goto a
	}
	B = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	fC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[345])))
	fD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[346])))
	a7 = Fn9993(m, b+164, b+288, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[347]))) = a7
	if a7 == 0 {
		goto a
	}
	N = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174])))
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[349])))
	fK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[350])))
	a8 = Fn9993(m, b+160, b+288, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[351]))) = a8
	if a8 == 0 {
		goto a
	}
	ar = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[174])))
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[353])))
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[354])))
	a9 = Fn9993(m, b+156, b+288, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[355]))) = a9
	if a9 == 0 {
		goto a
	}
	C = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174])))
	fW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[358])))
	fX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[359])))
	ba = Fn9993(m, b+152, b+288, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[360]))) = ba
	if ba == 0 {
		goto a
	}
	as = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[174])))
	f1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[362])))
	f2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[363])))
	bb = Fn9993(m, b+148, b+288, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[364]))) = bb
	if bb == 0 {
		goto a
	}
	at = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[174])))
	f6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[366])))
	f7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[367])))
	bc = Fn9993(m, b+144, b+288, f5, f6, f7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[368]))) = bc
	if bc == 0 {
		goto a
	}
	au = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[174])))
	gb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[370])))
	gc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[371])))
	bd = Fn9993(m, b+140, b+288, ga, gb, gc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[372]))) = bd
	if bd == 0 {
		goto a
	}
	av = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[174])))
	gg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[374])))
	gh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[375])))
	be = Fn9993(m, b+136, b+288, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[376]))) = be
	if be == 0 {
		goto a
	}
	aw = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[174])))
	gl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[378])))
	gm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[379])))
	bf = Fn9993(m, b+132, b+288, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[380]))) = bf
	if bf == 0 {
		goto a
	}
	Z = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[174])))
	gs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[384])))
	gt = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[385])))
	bg = Fn9993(m, b+128, b+288, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[386]))) = bg
	if bg == 0 {
		goto a
	}
	ax = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[174])))
	gx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[389])))
	gy = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[390])))
	bh = Fn9993(m, b+124, b+288, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[391]))) = bh
	if bh == 0 {
		goto a
	}
	O = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[174])))
	gE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[395])))
	gF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[396])))
	bi = Fn9993(m, b+120, b+288, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[397]))) = bi
	if bi == 0 {
		goto a
	}
	j = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	gO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	gP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[404])))
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gQ
	bj = Fn9993(m, b+116, b+288, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[406]))) = bj
	if bj == 0 {
		goto a
	}
	l = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gV
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bk
	gW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	gY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[409])))
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[410])))
	bl = Fn9993(m, b+112, b+288, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[411]))) = bl
	if bl == 0 {
		goto a
	}
	u = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	g7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[414])))
	g8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[415])))
	bm = Fn9993(m, b+108, b+288, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[416]))) = bm
	if bm == 0 {
		goto a
	}
	aa = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[174])))
	hd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[419])))
	he = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[420])))
	bn = Fn9993(m, b+104, b+288, hc, hd, he, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[421]))) = bn
	if bn == 0 {
		goto a
	}
	ab = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[174])))
	hj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[424])))
	hk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[425])))
	bo = Fn9993(m, b+100, b+288, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[426]))) = bo
	if bo == 0 {
		goto a
	}
	g = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	hy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[434])))
	hz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[435])))
	bp = Fn9993(m, b+96, b+288, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[436]))) = bp
	if bp == 0 {
		goto a
	}
	ay = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[174])))
	hD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[438])))
	hE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[439])))
	bq = Fn9993(m, b+92, b+288, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[440]))) = bq
	if bq == 0 {
		goto a
	}
	ac = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[174])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[427])))
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[443])))
	br = Fn9993(m, b+88, b+288, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[444]))) = br
	if br == 0 {
		goto a
	}
	P = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[174])))
	hQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[266])))
	hR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[446])))
	bs = Fn9993(m, b+84, b+288, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[447]))) = bs
	if bs == 0 {
		goto a
	}
	v = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	hZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[450])))
	h0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[451])))
	bt = Fn9993(m, b+80, b+288, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[452]))) = bt
	if bt == 0 {
		goto a
	}
	ad = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[174])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[454])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[455])))
	bu = Fn9993(m, b+76, b+288, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[456]))) = bu
	if bu == 0 {
		goto a
	}
	n = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174])))
	ig = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[463])))
	ih = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[464])))
	bv = Fn9993(m, b+72, b+288, ie, ig, ih, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[465]))) = bv
	if bv == 0 {
		goto a
	}
	d = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = il
	im = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = im
	in = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = in
	io = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = is
	it = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	iw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[474])))
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[475])))
	bw = Fn9993(m, b+68, b+288, iv, iw, ix, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[476]))) = bw
	if bw == 0 {
		goto a
	}
	ae = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[174])))
	iC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[478])))
	iD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[479])))
	bx = Fn9993(m, b+64, b+288, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[480]))) = bx
	if bx == 0 {
		goto a
	}
	Q = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[174])))
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[483])))
	iK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[484])))
	by = Fn9993(m, b+60, b+288, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[485]))) = by
	if by == 0 {
		goto a
	}
	R = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[174])))
	iQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[487])))
	iR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[488])))
	bz = Fn9993(m, b+56, b+288, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[489]))) = bz
	if bz == 0 {
		goto a
	}
	S = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[174])))
	iX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[491])))
	iY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[488])))
	bA = Fn9993(m, b+52, b+288, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[492]))) = bA
	if bA == 0 {
		goto a
	}
	o = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	i7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[496])))
	i8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[497])))
	bB = Fn9993(m, b+48, b+288, i6, i7, i8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[498]))) = bB
	if bB == 0 {
		goto a
	}
	T = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[174])))
	je = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[500])))
	jf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[501])))
	bC = Fn9993(m, b+44, b+288, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[502]))) = bC
	if bC == 0 {
		goto a
	}
	p = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	jo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[468])))
	jp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[504])))
	bD = Fn9993(m, b+40, b+288, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[505]))) = bD
	if bD == 0 {
		goto a
	}
	e = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jA
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bE
	jB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	jD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[510])))
	jE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[511])))
	bF = Fn9993(m, b+36, b+288, jC, jD, jE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[512]))) = bF
	if bF == 0 {
		goto a
	}
	af = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[174])))
	jJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[514])))
	jK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[515])))
	bG = Fn9993(m, b+32, b+288, jI, jJ, jK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[516]))) = bG
	if bG == 0 {
		goto a
	}
	h = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	jU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	jV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[517])))
	jW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jW
	bH = Fn9993(m, b+28, b+288, jT, jU, jV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[519]))) = bH
	if bH == 0 {
		goto a
	}
	ag = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[174])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[427])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[522])))
	bI = Fn9993(m, b+24, b+288, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[523]))) = bI
	if bI == 0 {
		goto a
	}
	ah = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[174])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[236])))
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[525])))
	bJ = Fn9993(m, b+20, b+288, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[526]))) = bJ
	if bJ == 0 {
		goto a
	}
	U = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[174])))
	ke = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[236])))
	kf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[530])))
	bK = Fn9993(m, b+16, b+288, kd, ke, kf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[531]))) = bK
	if bK == 0 {
		goto a
	}
	ai = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[174])))
	kk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[533])))
	kl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[534])))
	bL = Fn9993(m, b+12, b+288, kj, kk, kl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[535]))) = bL
	if bL == 0 {
		goto a
	}
	aj = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[174])))
	kq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[236])))
	kr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[537])))
	bM = Fn9993(m, b+8, b+288, kp, kq, kr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[538]))) = bM
	if bM == 0 {
		goto a
	}
	ak = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[174])))
	kw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[236])))
	kx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[541])))
	bN = Fn9993(m, b+4, b+288, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[542]))) = bN
	if bN == 0 {
		goto a
	}
	V = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[174])))
	kD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[236])))
	kE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[546])))
	bO = Fn9993(m, b, b+288, kC, kD, kE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[547]))) = bO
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
