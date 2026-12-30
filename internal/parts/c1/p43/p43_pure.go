//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p42"
	"unsafe"
)

func Fn1892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn2179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cF, hw, c, b, cG, hx, hy, cH, hz, hA, hB, cI, hC, bF, hD, aA int32
	var cJ, cK, hE, hF, hG, cL, bG, cM, cN, cO, cP, cQ, a3, cR, hH, hI int32
	var hJ, hK, cS, cT, bH, hL, hM, z, hN, hO, bI, bJ, cU, cV, cW, cX int32
	var aB, cY, Y, cZ, hP, hQ, c0, r, c1, c2, c3, c4, c5, hR, hS, c6 int32
	var c7, c8, c9, da, a4, db, hT, dc, hU, bK, a5, a6, a7, dd, A, aC int32
	var Z, I, aa, hV, hW, de, hX, bL, df, bM, dg, dh, bN, bO, di, dj int32
	var hY, hZ, h0, ab, dk, dl, dm, dn, h1, j, d, J, K, do, h2, h3 int32
	var dp, dq, a8, dr, h4, bP, a9, ds, h5, dt, bQ, du, dv, aD, h6, h7 int32
	var h8, h9, bR, dw, dx, dy, ia, ib, ic, ba, dz, bb, dA, bS, dB, dC int32
	var dD, dE, bT, aE, aF, aG, dF, dG, q, dH, dI, id, dJ, ie, bc, ac int32
	var ig, ad, ih, aH, ii, ij, dK, dL, dM, dN, dO, dP, aI, aJ, S, bd int32
	var dQ, dR, be, dS, dT, bf, dU, dV, ik, ae, il, im, dW, in, dX, io int32
	var ip, B, dY, iq, bU, ir, aK, dZ, d0, is, it, iu, d1, C, iv, d2 int32
	var iw, d3, ix, iy, T, d4, d5, d6, d7, d8, d9, ea, eb, ec, iz, bV int32
	var iA, aL, ed, ee, iB, iC, iD, ef, s, iE, eg, bW, iF, eh, iG, iH int32
	var t, ei, iI, ej, iJ, ek, iK, iL, af, el, em, en, iM, iN, bX, bY int32
	var eo, ep, eq, er, es, ag, et, aM, eu, u, ev, ew, ex, ey, ez, eA int32
	var U, eB, iO, iP, iQ, iR, eC, eD, eE, eF, eG, eH, iS, iT, ah, iU int32
	var eI, eJ, eK, bZ, iV, iW, L, iX, iY, b0, b1, eL, eM, eN, eO, aN int32
	var eP, b2, eQ, iZ, aO, eR, eS, b3, eT, eU, eV, i0, b4, aP, aQ, aR int32
	var b5, eW, eX, b6, i1, i2, v, i3, eY, b7, i4, eZ, i5, i6, D, i7 int32
	var e0, i8, e1, i9, ja, ai, e2, e3, jb, jc, b8, b9, e4, e5, e6, e7 int32
	var ca, e8, e9, aS, w, fa, fb, fc, fd, cb, jd, je, jf, jg, fe, ff int32
	var fg, fh, fi, cc, jh, ji, N, jj, jk, cd, ce, fj, fk, fl, fm, aT int32
	var fn, fo, cf, jl, x, fp, fq, bg, jm, jn, jo, jp, fr, fs, ft, fu int32
	var fv, jq, jr, cg, js, jt, aj, ju, fw, fx, fy, bh, jv, jw, bi, fz int32
	var jx, ak, fA, jy, jz, fB, fC, fD, bj, fE, jA, fF, ch, ci, cj, fG int32
	var fH, p, aU, aV, o, bk, fI, al, fJ, ck, O, jB, jC, fK, jD, cl int32
	var fL, cm, fM, fN, cn, co, fO, fP, jE, jF, jG, fQ, fR, fS, jH, jI int32
	var P, jJ, jK, cp, cq, fT, fU, fV, fW, bl, fX, am, fY, jL, jM, jN int32
	var V, fZ, f0, f1, f2, f3, f4, f5, f6, f7, cr, f8, f9, aW, ga, bm int32
	var gb, gc, gd, jO, cs, jP, aX, ge, gf, jQ, jR, jS, gg, W, jT, gh int32
	var gi, gj, gk, gl, jU, ct, jV, aY, gm, gn, jW, jX, jY, gp, E, jZ int32
	var j0, aZ, a0, gq, gr, cu, cv, gs, gt, bn, X, Q, bo, j1, gu, a1 int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, bp, gE, gF, j2, bq, a2, gG int32
	var br, gH, j3, j4, gI, j5, j6, gJ, gK, gL, gM, gN, gO, y, F, G int32
	var R, gP, gQ, cw, gR, j7, gS, cx, gT, j8, gU, cy, gV, j9, gW, bs int32
	var gX, gY, ka, gZ, g0, g1, g2, kb, kc, g3, cz, g4, g5, bt, g6, g7 int32
	var g8, g9, k, l, n, ha, hb, hc, hd, cA, cB, cC, he, hf, kd, ke int32
	var kf, kg, kh, bu, bv, bw, bx, by, cD, an, ao, ap, aq, ar, as, hg int32
	var hh, hi, hj, hk, bz, bA, bB, bC, at, au, av, aw, ax, cE, hl, hm int32
	var e, f, g, h, i, hn, ho, hp, hq, hr, hs, ht, hu, H, ki, hv int32
	var bD, bE, kj, ay, az int32
	_, _, _ = h9, ic, kh
	cF = 0
	hw = m.G0
	c = hw - 64
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cF
	cG = c + 52
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hx {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	default:
		ay = c
		az = cF
	}
e:
	m.G0 = ay + 64
	return az
n:
	kj = *(*int32)(unsafe.Add(a, uint32(bE)+60))
	ay = bE
	az = kj
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	bE = bD
	goto n
c:
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ki == 0 {
		bD = c
		goto f
	}
	Fn2095(m, 1)
	a = m.M
	hv = m.G1
	Fn1806(m, hv+5087, H, hv+2056)
	a = m.M
	bD = c
	goto f
a:
	if f == 0 {
		goto o
	}
	hn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hn {
		goto o
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ho
	if ho != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	hp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hp {
		goto p
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hq
	if hq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	hr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hr {
		goto q
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hs
	if hs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if g == 0 {
		H = e
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ht {
		H = e
		goto c
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hu
	if hu != 0 {
		H = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = e
	goto c
g:
	cE = 0
	hl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hl {
		e = au
		f = av
		g = cE
		h = aw
		i = ax
		goto a
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hm
	if hm != 0 {
		e = au
		f = av
		g = cE
		h = aw
		i = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = au
	f = av
	g = cE
	h = aw
	i = ax
	goto a
h:
	at = bz
	au = bA
	av = bB
	aw = bC
	ax = 0
	goto g
E:
	hk = 0
	at = hi
	au = hj
	av = d
	aw = hk
	ax = hk
	goto g
i:
	hg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hg {
		e = ao
		f = ap
		g = aq
		h = ar
		i = as
		goto a
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hh
	if hh != 0 {
		e = ao
		f = ap
		g = aq
		h = ar
		i = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	e = ao
	f = ap
	g = aq
	h = ar
	i = as
	goto a
r:
	cD = 0
	if bu == cD {
		e = bv
		f = bw
		g = bx
		h = by
		i = cD
		goto a
	}
	an = bu
	ao = bv
	ap = bw
	aq = bx
	ar = by
	as = cD
	goto i
s:
	he = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < he {
		goto F
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hf
	if hf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	kd = Fn2077(m)
	a = m.M
	if kd != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cA
	ke = m.G1
	kf = m.G24
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, ke+48057, c+32)
	a = m.M
a2:
	bu = ac
	bv = 1247
	bw = d
	bx = 0
	by = cC
	goto r
G:
	hi = B
	hj = 1248
	goto E
H:
	at = hb
	au = hc
	av = d
	aw = 0
	ax = hd
	goto g
b:
	ha = 0
	e = k
	f = l
	g = n
	h = ha
	i = ha
	goto a
I:
	k = 1249
	l = d
	n = 0
	goto b
J:
	g9 = 0
	e = 1259
	f = p
	g = g9
	h = o
	i = g9
	goto a
K:
	e = 1260
	f = g6
	g = g7
	h = g8
	i = 0
	goto a
L:
	g6 = p
	g7 = 0
	g8 = o
	goto K
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gR {
		gS = cw
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = gR + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gS = j7
a4:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = gS
	cx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gT {
		gU = cx
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gT + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gU = j8
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = gU
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gV {
		gW = cy
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = gV + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gW = j9
a6:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bs == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gX {
		goto t
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gY
	if gY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ka = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[0])))
	if gZ == 0 {
		goto a7
	}
	g0 = m.G1
	g1 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[0]))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(g0+826084+g1<<2)+uint32(_consts[1])))
	m.Env.X_Py_NewReference(m, g2)
	a = m.M
	bt = g2
a8:
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = R
	m.Env.PyObject_GC_Track(m, bt)
	a = m.M
	ay = c
	az = bt
	goto e
M:
	k = 1264
	l = gP
	n = gQ
	goto b
d:
	R = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if R != 0 {
		goto a3
	}
	gP = y
	gQ = 0
	goto M
N:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	y = gM
	F = gN
	G = gO
	goto d
O:
	al = fG
	fJ = fH
	ck = fI
P:
	switch ck {
	case 0:
		goto a9
	default:
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j6 = Fn2098(m, j5, al)
	a = m.M
	if j6 != -1 {
		goto ba
	}
	bu = al
	bv = 1260
	bw = p
	bx = 0
	by = o
	goto r
Q:
	b6 = 1253
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[2])))
	v = Fn1801(m, i2)
	a = m.M
	if v == 0 {
		k = b6
		l = d
		n = U
		goto b
	}
	i3 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[3])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if eZ == 0 {
		goto bb
	}
	i5 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, b7, eY)
	a = m.M
	D = i5
bc:
	if D != 0 {
		goto bd
	}
	e = 1254
	f = d
	g = U
	h = 0
	i = v
	goto a
u:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	eW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eW {
		y = aP
		F = aQ
		G = aR
		goto d
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = eX
	if eX == 0 {
		gL = b5
		gM = aP
		gN = aQ
		gO = aR
		goto N
	}
	y = aP
	F = aQ
	G = aR
	goto d
R:
	do = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h2 = m.G31
	if do == h2 {
		goto be
	}
	h3 = m.G30
	if do != h3 {
		goto bf
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dp != 3 {
		aD = dp
		goto S
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dr {
		bP = dq
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dr + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = h4
bg:
	a9 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ds {
		dt = bP
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ds + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dt = h5
bh:
	bQ = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	du = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if du <= 1073741823 {
		dC = a8
		dD = du
		dE = a9
		bT = bQ
		goto T
	}
	aE = a8
	aF = a9
	aG = bQ
U:
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		aI = aE
		aJ = aF
		S = aG
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG == 0 {
		dM = aE
		dN = j
		dO = aF
		dP = aG
		goto V
	}
	aI = aE
	aJ = aF
	S = aG
j:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	if bd == 0 {
		goto v
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dQ {
		goto v
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dR
	if dR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
v:
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	if be == 0 {
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dT
	if dT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	if bf == 0 {
		ae = S
		goto W
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dU {
		ae = S
		goto W
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dV
	if dV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bi:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = ik
W:
	il = m.G5
	if ae == il {
		y = d
		F = J
		G = K
		goto d
	}
	im = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[3])))
	in = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if dX == 0 {
		goto bj
	}
	io = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, ae, dW)
	a = m.M
	B = io
bk:
	if B != 0 {
		goto bl
	}
	k = 1248
	l = d
	n = 0
	goto b
k:
	dk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dk {
		goto X
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dl
	if dl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < dn {
		bD = c
		goto f
	}
	h1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h1))) = dn + 1
	bD = c
	goto f
bm:
	di = m.T0[Z].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if di != 0 {
		j = di
		d = A
		J = aC
		K = Z
		goto R
	}
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		ab = A
		goto k
	}
	hY = m.G25
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = Fn1841(m, dj, hZ)
	a = m.M
	if h0 != 0 {
		goto bn
	}
	k = 1247
	l = A
	n = 0
	goto b
Y:
	hV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hW = m.G30
	de = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if hV != hW {
		goto bo
	}
	if de <= aa {
		ab = I
		goto k
	}
	hX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(hX+aa<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(bL)))
	if df < 1073741824 {
		dh = df
		bN = bL
		goto Z
	}
	bO = bL
aa:
	j = bO
	d = I
	J = aa + 1
	K = 0
	goto R
l:
	if Z != 0 {
		goto bm
	}
	I = A
	aa = aC
	goto Y
x:
	hN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hO = m.G21
	if hN == hO {
		goto bp
	}
	aB = z
	cY = c + 52
	Y = 0
	cZ = -2147483646
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Y
	hP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hQ
	c0 = 0
	r = Fn1802(m, aB, cY, cZ, c0)
	a = m.M
	if Y == c0 {
		goto y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		goto y
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ab:
	if r != 0 {
		goto br
	}
	H = 1247
	goto c
ac:
	fG = l2
	fH = hJ
	p = cQ
	aU = hI
	aV = hH
	o = cR
	bk = hK
	fI = 1
	goto O
a1:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	if l2 == bH {
		gP = cT
		gQ = bH
		goto M
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = cT
	aC = hM
	Z = hL
	goto l
a0:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	cR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	if l2 == a3 {
		g6 = cQ
		g7 = a3
		g8 = cR
		goto K
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cS + 1
	goto ac
aZ:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM
	if l2 != 0 {
		goto bs
	}
	k = 1252
	l = bG
	n = cM
	goto b
aY:
	hy = m.G5
	if l2 == hy {
		goto bt
	}
	cH = 1243
	if l2 == 0 {
		H = cH
		goto c
	}
	hz = m.G1
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetString(m, hB, hz+33026)
	a = m.M
	H = cH
	goto c
bt:
	cI = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[4])))
	bF = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[5])))
	hD = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bF, hD)
	a = m.M
	if aA == 0 {
		goto bu
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cJ {
		z = aA
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cJ + 1
	z = aA
	goto x
bu:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto ad
	}
	hE = m.G15
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, cK, hF)
	a = m.M
	if hG != 0 {
		goto bv
	}
	H = 1247
	goto c
ad:
	cL = Fn1813(m, bF)
	a = m.M
	if cL != 0 {
		z = cL
		goto x
	}
	H = 1247
	goto c
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bs:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cP {
		b4 = l2
		aP = bG
		aQ = cN
		aR = cO
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cP + 1
	b4 = l2
	aP = bG
	aQ = cN
	aR = cO
	goto u
bp:
	bI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cU {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cU + 1
bw:
	cV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cV + 1
bx:
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto ae
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	aB = bI
	cY = c + 48
	Y = bJ
	cZ = 3
	goto bq
br:
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hR = m.G30
	if c5 == hR {
		goto by
	}
	hS = m.G31
	if c5 != hS {
		goto bz
	}
by:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c6 <= 1073741823 {
		goto bA
	}
	I = r
	aa = 0
	goto Y
af:
	if 1073741823 < bK {
		A = a5
		aC = a6
		Z = a7
		goto l
	}
	dd = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		A = a5
		aC = a6
		Z = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	A = a5
	aC = a6
	Z = a7
	goto l
bz:
	c9 = 1247
	da = 0
	a4 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if a4 != 0 {
		goto bB
	}
	db = 0
	at = r
	au = c9
	av = db
	aw = da
	ax = db
	goto g
bA:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c7
	c8 = 0
	bK = c7
	a5 = r
	a6 = c8
	a7 = c8
	goto af
bB:
	hT = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hT)+112))
	if dc == 0 {
		bz = r
		bA = c9
		bB = a4
		bC = da
		goto h
	}
	hU = *(*int32)(unsafe.Add(a, uint32(r)))
	bK = hU
	a5 = a4
	a6 = -1
	a7 = dc
	goto af
Z:
	*(*int32)(unsafe.Add(a, uint32(bN))) = dh + 1
	bO = bN
	goto aa
bo:
	if de <= aa {
		ab = I
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I+aa<<2+16)))
	dg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dg {
		bO = bM
		goto aa
	}
	dh = dg
	bN = bM
	goto Z
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	ab = A
	goto k
V:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	aI = dM
	aJ = dO
	S = dP
	goto j
bC:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto ag
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	id = m.G1
	dJ = 0
	ie = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ie)+112))
	ac = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ac != 0 {
		goto bD
	}
	cA = id + 24961
	cB = 0
	cC = dJ
	goto s
ah:
	hi = j
	hj = 1247
	goto E
bf:
	q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if q != 0 {
		goto bC
	}
	goto ah
T:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dD + 1
	aE = dC
	aF = dE
	aG = bT
	goto U
bE:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dz + 1
bF:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dA {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dA + 1
bG:
	bS = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= dB {
		aE = ba
		aF = bb
		aG = bS
		goto U
	}
	dC = ba
	dD = dB
	dE = bb
	bT = bS
	goto T
S:
	if aD < 4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	h6 = m.G1
	h7 = m.G24
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+94881, c)
	a = m.M
	goto ah
be:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dv == 3 {
		goto bE
	}
	aD = dv
	goto S
bH:
	bR = 0
	dw = 1247
	if aD < bR {
		bz = j
		bA = dw
		bB = d
		bC = bR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	dx = m.G1
	if aD == 1 {
		goto bI
	}
	dy = 24961
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dx + dy
	ia = m.G24
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, dx+48057, c+16)
	a = m.M
	bz = j
	bA = dw
	bB = d
	bC = bR
	goto h
bI:
	dy = 95378
	goto bJ
bD:
	ig = m.G1
	ad = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ad == 0 {
		cA = ig + 95378
		cB = 1
		cC = dJ
		goto s
	}
	ih = m.G1
	aH = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aH == 0 {
		cA = ih + 24961
		cB = 2
		cC = ad
		goto s
	}
	ii = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ij = Fn2080(m, ii, 3)
	a = m.M
	if !(0 <= ij) {
		an = ac
		ao = 1247
		ap = d
		aq = q
		ar = ad
		as = aH
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dK {
		aI = ac
		aJ = ad
		S = aH
		goto j
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dL
	if dL != 0 {
		aI = ac
		aJ = ad
		S = aH
		goto j
	}
	dM = ac
	dN = q
	dO = ad
	dP = aH
	goto V
bj:
	ip = m.Env.PyObject_GetAttr(m, ae, dW)
	a = m.M
	B = ip
	goto bk
bl:
	dY = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[4])))
	bU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[6])))
	ir = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bU, ir)
	a = m.M
	if aK == 0 {
		goto bK
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dZ {
		C = aK
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dZ + 1
	C = aK
ai:
	iv = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[7])))
	iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if d3 == 0 {
		goto bL
	}
	ix = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, C, d2)
	a = m.M
	T = ix
bM:
	d4 = 1248
	if T == 0 {
		hb = B
		hc = d4
		hd = C
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d5 {
		goto aj
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d6
	if d6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	d7 = m.Env.PyObject_IsInstance(m, B, T)
	a = m.M
	if d7 == -1 {
		bz = B
		bA = d4
		bB = d
		bC = T
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto ak
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	ea = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ea {
		goto al
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eb
	if eb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	if d7 == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	ec = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[4])))
	bV = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[8])))
	iA = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bV, iA)
	a = m.M
	if aL == 0 {
		goto bN
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		s = aL
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ed + 1
	s = aL
am:
	iE = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[3])))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if eh == 0 {
		goto bO
	}
	iG = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, bW, eg)
	a = m.M
	t = iG
bP:
	if t != 0 {
		goto bQ
	}
	ei = 0
	e = 1250
	f = d
	g = ei
	h = ei
	i = s
	goto a
bK:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bR
	}
	is = m.G15
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, d0, it)
	a = m.M
	if iu == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	d1 = Fn1813(m, bU)
	a = m.M
	if d1 == 0 {
		goto G
	}
	C = d1
	goto ai
bL:
	iy = m.Env.PyObject_GetAttr(m, C, d2)
	a = m.M
	T = iy
	goto bM
bN:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bS
	}
	iB = m.G15
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, ee, iC)
	a = m.M
	if iD == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	ef = Fn1813(m, bV)
	a = m.M
	if ef == 0 {
		goto I
	}
	s = ef
	goto am
bO:
	iH = m.Env.PyObject_GetAttr(m, bW, eg)
	a = m.M
	t = iH
	goto bP
bQ:
	iI = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[9])))
	iJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ek == 0 {
		goto bT
	}
	iK = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, t, ej)
	a = m.M
	af = iK
bU:
	if af != 0 {
		goto bV
	}
	el = 0
	an = t
	ao = 1250
	ap = d
	aq = el
	ar = el
	as = s
	goto i
bT:
	iL = m.Env.PyObject_GetAttr(m, t, ej)
	a = m.M
	af = iL
	goto bU
bV:
	em = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	iM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iN = m.G21
	if iM == iN {
		goto bW
	}
	es = -2147483647
	ag = 0
	et = c + 52
	aM = s
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ag
	eu = 0
	u = Fn1802(m, aM, et, es, eu)
	a = m.M
	if ag == eu {
		goto z
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ex {
		goto ao
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ey
	if ey != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ez {
		goto ap
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eA
	if eA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	U = 0
	eB = 1249
	if u == U {
		k = eB
		l = d
		n = U
		goto b
	}
	iO = m.G12
	if u == iO {
		goto aq
	}
	iP = m.G11
	if u == iP {
		goto aq
	}
	iQ = m.G5
	if u != iQ {
		goto bY
	}
aq:
	iR = m.G12
	eE = base.B2i32(u == iR)
bZ:
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eF {
		goto ar
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eG
	if eG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	if eE == 0 {
		goto Q
	}
	eH = 1251
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[10])))
	ah = Fn1801(m, iT)
	a = m.M
	if ah == 0 {
		k = eH
		l = d
		n = U
		goto b
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eI = m.Env.PyObject_IsInstance(m, iU, ah)
	a = m.M
	if eI != -1 {
		goto b0
	}
	e = eH
	f = d
	g = U
	h = ah
	i = 0
	goto a
bW:
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eo {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eo + 1
b1:
	ep = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ep {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ep + 1
b2:
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	es = 2
	ag = bY
	et = c + 48
	aM = bX
	goto bX
bY:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if eC <= eD {
		eE = eD
		goto bZ
	}
	e = eB
	f = d
	g = 0
	h = u
	i = eC
	goto a
b0:
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eJ {
		goto at
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eK
	if eK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
at:
	if eI == 0 {
		goto Q
	}
	bZ = 1252
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[11])))
	L = Fn1801(m, iW)
	a = m.M
	if L == 0 {
		k = bZ
		l = d
		n = U
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iY = m.G21
	if iX == iY {
		goto b3
	}
	aN = L
	eP = c + 52
	b2 = 0
	eQ = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = iZ
	aO = Fn1802(m, aN, eP, eQ, 0)
	a = m.M
	Fn1763(m, b2)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eR {
		goto au
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eS
	if eS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
au:
	b3 = 0
	if aO == b3 {
		k = bZ
		l = d
		n = b3
		goto b
	}
	eT = Fn2140(m, l0, aO, c+60)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eU {
		goto av
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eV
	if eV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
av:
	if eT == 1 {
		goto b5
	}
	if eT != 0 {
		k = bZ
		l = d
		n = b3
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	b4 = i0
	aP = d
	aQ = J
	aR = K
	goto u
b3:
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eL {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eL + 1
b6:
	eM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eM {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eM + 1
b7:
	eN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	aN = b0
	eP = c + 48
	b2 = b1
	eQ = 2
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn1828(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bE = c
	goto n
bb:
	i6 = m.Env.PyObject_GetAttr(m, b7, eY)
	a = m.M
	D = i6
	goto bc
bd:
	i7 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[9])))
	i8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if e1 == 0 {
		goto b8
	}
	i9 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, D, e0)
	a = m.M
	ai = i9
b9:
	if ai != 0 {
		goto ca
	}
	hb = D
	hc = 1254
	hd = v
	goto H
b8:
	ja = m.Env.PyObject_GetAttr(m, D, e0)
	a = m.M
	ai = ja
	goto b9
ca:
	e2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e2 {
		goto ax
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e3
	if e3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	jb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jc = m.G21
	if jb == jc {
		goto cb
	}
	ca = 0
	e8 = c + 52
	e9 = -2147483647
	aS = v
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	w = Fn1802(m, aS, e8, e9, 0)
	a = m.M
	Fn1763(m, ca)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fa {
		goto ay
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fb
	if fb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ay:
	fc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fc {
		goto az
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fd
	if fd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
az:
	cb = 0
	if w == cb {
		k = b6
		l = d
		n = cb
		goto b
	}
	jd = m.G12
	if w == jd {
		goto aA
	}
	je = m.G11
	if w == je {
		goto aA
	}
	jf = m.G5
	if w != jf {
		goto cd
	}
aA:
	jg = m.G12
	fg = base.B2i32(w == jg)
ce:
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fh {
		goto aB
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fi
	if fi != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	if fg == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	cc = 1255
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[12])))
	N = Fn1801(m, ji)
	a = m.M
	if N == 0 {
		k = cc
		l = d
		n = cb
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jk = m.G21
	if jj == jk {
		goto cf
	}
	aT = N
	fn = -2147483647
	fo = c + 52
	cf = 0
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cf
	jl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jl
	x = Fn1802(m, aT, fo, fn, 0)
	a = m.M
	Fn1763(m, cf)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fp {
		goto aC
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fq
	if fq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aC:
	bg = 0
	if x == bg {
		k = cc
		l = d
		n = bg
		goto b
	}
	jm = m.G12
	if x == jm {
		goto aD
	}
	jn = m.G11
	if x == jn {
		goto aD
	}
	jo = m.G5
	if x != jo {
		goto ch
	}
aD:
	jp = m.G12
	ft = base.B2i32(x == jp)
ci:
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		goto aE
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	if ft == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[13])))
	if jr == 0 {
		goto aF
	}
	cg = 1256
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[14])))
	aj = Fn1801(m, jt)
	a = m.M
	if aj == 0 {
		k = cg
		l = d
		n = bg
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fw = m.Env.PyObject_IsInstance(m, ju, aj)
	a = m.M
	if fw != -1 {
		goto cj
	}
	e = cg
	f = d
	g = bg
	h = aj
	i = 0
	goto a
cb:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = e4 + 1
ck:
	e5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e5 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e5 + 1
cl:
	e6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	ca = b9
	e8 = c + 48
	e9 = 2
	aS = b8
	goto cc
cd:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if fe <= ff {
		fg = ff
		goto ce
	}
	e = b6
	f = d
	g = 0
	h = w
	i = fe
	goto a
cf:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fj {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fj + 1
cm:
	fk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fk {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fk + 1
cn:
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	aT = cd
	fn = 2
	fo = c + 48
	cf = ce
	goto cg
ch:
	fr = 0
	fs = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if fr <= fs {
		ft = fs
		goto ci
	}
	e = cc
	f = d
	g = 0
	h = x
	i = fr
	goto a
aF:
	bi = 0
	fz = m.Env.PyList_New(m, bi)
	a = m.M
	if fz != 0 {
		goto co
	}
	k = 1257
	l = d
	n = bi
	goto b
cj:
	fx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fx {
		goto aI
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aI:
	if fw != 0 {
		goto aF
	}
	bh = 0
	jv = m.G51
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	Fn1840(m, jw, bh, bh, bh)
	a = m.M
	k = cg
	l = d
	n = bh
	goto b
co:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fz
	Fn1763(m, jx)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fA = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jy = m.G30
	if fA == jy {
		goto cp
	}
	jz = m.G31
	if fA != jz {
		goto cq
	}
cp:
	fB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fB <= 1073741823 {
		goto cr
	}
	ch = 0
	ci = ak
	cj = 0
aJ:
	fG = t
	fH = ch
	p = d
	aU = J
	aV = K
	o = ci
	bk = cj
	fI = 0
	goto O
cq:
	fD = 1258
	bj = m.Env.PyObject_GetIter(m, ak)
	a = m.M
	if bj == 0 {
		k = fD
		l = d
		n = bi
		goto b
	}
	fE = 0
	jA = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(jA)+112))
	if fF == fE {
		e = fD
		f = d
		g = bi
		h = bj
		i = fE
		goto a
	}
	ch = -1
	ci = bj
	cj = fF
	goto aJ
cr:
	*(*int32)(unsafe.Add(a, uint32(ak))) = fB + 1
	fC = 0
	ch = fC
	ci = ak
	cj = fC
	goto aJ
a9:
	O = fJ
aK:
	if bk != 0 {
		goto cs
	}
	jB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jC = m.G30
	fK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jB != jC {
		goto ct
	}
	if fK <= O {
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(jD+O<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if fL < 1073741824 {
		fN = fL
		cn = cl
		goto aL
	}
	co = cl
aM:
	aW = O + 1
	ga = co
cu:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ga
	if bm == 0 {
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gb {
		goto A
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gc
	if gc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
A:
	gd = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[4])))
	cs = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[10])))
	jP = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, jO, cs, jP)
	a = m.M
	if aX == 0 {
		goto cv
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ge {
		W = aX
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ge + 1
	W = aX
aN:
	jT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gh = m.Env.PyObject_IsInstance(m, jT, W)
	a = m.M
	if gh != -1 {
		goto cw
	}
	gi = 0
	an = W
	ao = 1259
	ap = p
	aq = gi
	ar = o
	as = gi
	goto i
cx:
	gI = 0
	e = 1262
	f = p
	g = gI
	h = o
	i = gI
	goto a
m:
	fR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fR {
		goto aO
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fS
	if fS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aO:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[15])))
	P = Fn1801(m, jI)
	a = m.M
	if P != 0 {
		goto cy
	}
	k = 1263
	l = p
	n = 0
	goto b
cs:
	fO = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if fO != 0 {
		aW = O
		ga = fO
		goto cu
	}
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto m
	}
	jE = m.G25
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = Fn1841(m, fP, jF)
	a = m.M
	if jG != 0 {
		goto cz
	}
	fQ = 0
	e = 1258
	f = p
	g = fQ
	h = o
	i = fQ
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(cn))) = fN + 1
	co = cn
	goto aM
ct:
	if fK <= O {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o+16+O<<2)))
	fM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fM {
		co = cm
		goto aM
	}
	fN = fM
	cn = cm
	goto aL
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
cy:
	jJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jK = m.G21
	if jJ == jK {
		goto cA
	}
	bl = 0
	fX = cG
	am = P
	fY = -2147483648
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bl
	jL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jM
	jN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[16])))
	if V == 0 {
		f6 = bl
		f7 = am
		goto cC
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fZ {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fZ + 1
cD:
	f0 = m.Env.PyObject_Vectorcall(m, am, fX, fY, V)
	a = m.M
	Fn1763(m, bl)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto aP
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	f3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f3 {
		goto aQ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f4
	if f4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	if f0 != 0 {
		goto cE
	}
	f5 = 0
	f6 = f5
	f7 = f5
cC:
	bu = f6
	bv = 1263
	bw = p
	bx = f7
	by = 0
	goto r
cA:
	cp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fT {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fT + 1
cF:
	fU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fU {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fU + 1
cG:
	fV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fV {
		goto aR
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fW
	if fW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aR:
	bl = cq
	fX = c + 48
	am = cp
	fY = 1
	goto cB
cE:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f0
	f8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < f8 {
		y = p
		F = aU
		G = aV
		goto d
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = f9
	if f9 != 0 {
		y = p
		F = aU
		G = aV
		goto d
	}
	gL = cr
	gM = p
	gN = aU
	gO = aV
	goto N
cv:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto cH
	}
	jQ = m.G15
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, gf, jR)
	a = m.M
	if jS == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	gg = Fn1813(m, cs)
	a = m.M
	if gg == 0 {
		goto J
	}
	W = gg
	goto aN
cw:
	gj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gj {
		goto aS
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gk
	if gk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	if gh == 0 {
		goto cI
	}
	gl = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[4])))
	ct = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[11])))
	jV = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jU, ct, jV)
	a = m.M
	if aY == 0 {
		goto cJ
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gm {
		E = aY
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gm + 1
	E = aY
aT:
	jZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j0 = m.G21
	if jZ == j0 {
		goto cK
	}
	bn = -2147483647
	X = E
	Q = 0
	bo = cG
B:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j1
	gu = 0
	a1 = Fn1802(m, X, bo, bn, gu)
	a = m.M
	if Q == gu {
		goto C
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto C
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	gx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gx {
		goto aU
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gy
	if gy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	gz = 0
	gA = 1260
	if a1 != 0 {
		goto cL
	}
	e = gA
	f = p
	g = gz
	h = o
	i = 0
	goto a
cI:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gG = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	br = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if gG <= br {
		goto aV
	}
	if br <= gG>>1 {
		goto aV
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gH {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gH + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = br + 1
	j3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(j3+br<<2))) = bq
	O = aW
	goto aK
cJ:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cN
	}
	jW = m.G15
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, gn, jX)
	a = m.M
	if jY == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	gp = Fn1813(m, ct)
	a = m.M
	if gp == 0 {
		goto L
	}
	E = gp
	goto aT
cK:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gq {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gq + 1
cO:
	gr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gr {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gr + 1
cP:
	cu = 2
	cv = c + 48
	gs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gs {
		bn = cu
		X = aZ
		Q = a0
		bo = cv
		goto B
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gt
	if gt != 0 {
		bn = cu
		X = aZ
		Q = a0
		bo = cv
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bn = cu
	X = aZ
	Q = a0
	bo = cv
	goto B
cL:
	gB = Fn2140(m, l0, a1, c+60)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gC {
		goto aW
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gD
	if gD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aW:
	if gB == 1 {
		goto cQ
	}
	if gB != 0 {
		e = gA
		f = p
		g = gz
		h = o
		i = 0
		goto a
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	al = j2
	fJ = aW
	ck = 1
	goto P
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bp == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bE = c
	goto n
aV:
	j4 = m.Env.PyList_Append(m, a2, bq)
	a = m.M
	if j4 != -1 {
		O = aW
		goto aK
	}
	goto cx
ba:
	gJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gJ {
		goto aX
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gK
	if gK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	ck = 0
	goto P
a7:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[17])))
	g3 = m.Env.X_PyObject_GC_New(m, kc)
	a = m.M
	if g3 != 0 {
		bt = g3
		goto a8
	}
	cz = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g4 {
		ay = c
		az = cz
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g5
	if g5 != 0 {
		ay = c
		az = cz
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ay = c
	az = cz
	goto e
}
func Fn4412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hR, b, a0, hS, cQ, bL, bM, cR, bN, cS, bO, cT, bP, cU, bQ, cV int32
	var bR, cW, hT, hU, cX, a1, cY, a2, cZ, hV, c0, hW, c1, a3, c2, hX int32
	var c3, hY, c4, a4, c5, hZ, a5, c6, a6, h0, bS, h1, r, a7, c7, c8 int32
	var a8, c9, da, db, a9, dc, dd, de, df, ba, dg, bT, bU, bV, bW, bX int32
	var dh, bY, di, bb, dj, bZ, h2, dk, h3, dl, b0, h4, dm, h5, dn, b1 int32
	var h6, bc, do, aj, h7, dp, dq, h8, h9, ia, ak, c, al, am, bd, ib int32
	var dr, ds, ic, b2, id, an, dt, du, ie, ig, ih, dv, y, ii, ij, b3 int32
	var b4, dw, dx, dy, dz, ac, ao, dA, dB, s, dC, dD, dE, dF, ik, il int32
	var im, in, dG, dH, ad, dI, dJ, dK, io, ip, n, iq, dL, be, ir, is int32
	var it, dM, dN, I, dO, iu, iv, iw, dP, ap, aq, ar, dQ, as, dR, dS int32
	var ix, iy, b5, b6, dT, dU, dV, dW, dX, dY, b7, at, au, dZ, d0, d1 int32
	var d2, d3, d4, d5, iz, iA, iB, iC, d6, d7, j, d8, d9, ea, eb, iD int32
	var b8, iE, av, ec, ed, iF, iG, iH, ee, z, iI, iJ, b9, ca, ef, eg int32
	var eh, ei, ej, L, ek, ae, iK, N, el, af, em, en, eo, ep, eq, er int32
	var es, et, eu, ag, aw, iL, bf, cb, ev, A, o, iM, cc, O, iN, ew int32
	var cd, ex, ce, ey, iO, cf, B, C, ez, iP, cg, iQ, ax, eA, eB, iR int32
	var iS, iT, eC, t, iU, eD, iV, eE, iW, iX, D, bg, eF, iY, iZ, ay int32
	var az, eG, eH, ch, ci, eI, eJ, u, k, bh, bi, i0, P, eK, aA, eL int32
	var eM, eN, eO, eP, eQ, eR, bj, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, J, e4, aB, e5, aC, e6, d, v, e7, i1, cj, i2, aD int32
	var e8, e9, i3, i4, i5, fa, e, i6, i7, i8, i9, fb, ja, fc, ck, fd int32
	var fe, cl, ff, jb, fg, cm, fh, jc, aE, fi, cn, co, fj, jd, fk, cp int32
	var ah, je, jf, jg, bk, cq, fl, cr, fm, jh, fn, cs, fo, ji, fp, aF int32
	var ct, jj, bl, fq, fr, jk, jl, bm, fs, ft, fu, fv, fw, fx, bn, fy int32
	var p, fz, fA, jm, fB, l, fC, q, fD, fE, fF, fG, aG, fH, fI, fJ int32
	var fK, w, E, x, fL, fM, fN, jn, cu, jo, aH, fO, fP, jp, jq, jr int32
	var fQ, F, js, fR, jt, fS, ju, jv, f, bo, fT, fU, fV, fW, jw, cv int32
	var jx, aI, fX, fY, jy, jz, jA, fZ, G, jB, f0, jC, f1, jD, jE, H int32
	var f2, f3, f4, f5, jF, jG, cw, cx, f6, f7, f8, f9, ga, ai, Q, gb int32
	var jH, R, gc, aJ, gd, ge, gf, gg, gh, gi, gj, gk, gl, jI, jJ, aK int32
	var gm, gn, gp, gq, gr, gs, aL, jK, gt, gu, cy, aM, cz, cA, cB, cC int32
	var cD, cE, bp, bq, br, bs, bt, bu, bv, bw, gv, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, bx, gF, gG, gH, gI, gJ, gK, aN, gL, gM, gN, cF int32
	var gO, gP, gQ, gR, gS, gT, gU, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, S, T, U, V, W, X, Y, Z, aa, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var g, h, ho, K, i, ab, hp, hq, by, hr, hs, bz, ht, hu, bA, hv int32
	var hw, bB, hx, hy, bC, hz, hA, bD, hB, hC, hD, bE, jL, jM, jN, bF int32
	var hE, hF, bG, hG, hH, bH, hI, hJ, bI, hK, hL, bJ, hM, hN, bK, hO int32
	var hP, hQ, aY, aZ int32
	var cP, jO, jP, jQ int64
	_, _, _, _ = h7, ia, jl, jN
	hR = m.G0
	b = hR - 128
	m.G0 = b
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	a0 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hS
	jO = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jQ
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ab
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto o
	}
	if bL == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 63020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 24961
	h7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto be
	}
	dp = aj + 7248
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	if l2 < 2 {
		goto bg
	}
	dq = 6
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	h8 = m.G10
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, aj+94797, b)
	a = m.M
i:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bG == 0 {
		goto p
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hG {
		goto p
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hH
	if hH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
p:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH == 0 {
		goto q
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hI {
		goto q
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hJ
	if hJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bI == 0 {
		goto r
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hK {
		goto r
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hL
	if hL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bJ == 0 {
		goto s
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hM {
		goto s
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hN
	if hN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bK == 0 {
		goto t
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hO {
		goto t
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hP
	if hP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
t:
	hQ = m.G1
	Fn4355(m, hQ+63006, 58, hQ+2115)
	a = m.M
	aY = 0
	aZ = b
j:
	m.G0 = aZ + 128
	return aY
o:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bF == 0 {
		goto i
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hE {
		goto i
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hF
	if hF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto i
ai:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE + 63020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE + 24961
	jL = m.G10
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, bE+94797, b+32)
	a = m.M
	goto o
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
bi:
	ds = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[22])))
	b2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[23])))
	id = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ic, b2, id)
	a = m.M
	if an == 0 {
		goto bj
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		y = an
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dt + 1
	y = an
aj:
	ii = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ij = m.G21
	if ii == ij {
		goto bk
	}
	ac = 0
	ao = y
	dA = b + 68
	dB = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	s = Fn4382(m, ao, dA, dB)
	a = m.M
	if ac == 0 {
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto u
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dE {
		goto ak
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dF
	if dF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ak:
	if s != 0 {
		goto bm
	}
	g = 66
	h = c
a:
	ho = m.G1
	Fn4355(m, ho+63006, g, ho+2115)
	a = m.M
	K = 0
	i = b
	ab = h
k:
	hp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hp {
		goto al
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hq
	if hq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
al:
	by = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if by == 0 {
		goto v
	}
	hr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hr {
		goto v
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hs
	if hs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if bz == 0 {
		goto w
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ht {
		goto w
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hu
	if hu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if bA == 0 {
		goto x
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hv {
		goto x
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hw
	if hw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if bB == 0 {
		goto y
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hx {
		goto y
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hy
	if hy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
y:
	bC = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if bC == 0 {
		goto z
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hz {
		goto z
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hA
	if hA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
z:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if bD == 0 {
		aY = K
		aZ = i
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hB {
		aY = K
		aZ = i
		goto j
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hC
	if hC != 0 {
		aY = K
		aZ = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aY = K
	aZ = i
	goto j
ab:
	r = 0
	switch l2 + -2 {
	case 0:
		bT = r
		bU = r
		bV = r
		bW = r
		goto am
	case 1:
		dd = r
		de = r
		df = r
		goto an
	case 2:
		da = r
		db = r
		goto ao
	case 3:
		c8 = r
		goto ap
	case 4:
		goto bn
	default:
		goto bd
	}
ac:
	hT = m.G1
	hU = Fn4402(m, l3, l1+l2<<2, b+64, b+96, l2, bL, hT+63020)
	a = m.M
	if hU < 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cX != 0 {
		a2 = cX
		goto bo
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cY {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cY + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = a1
bo:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cZ != 0 {
		a3 = cZ
		goto bq
	}
	hV = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < c0 {
		goto br
	}
	hW = m.G5
	*(*int32)(unsafe.Add(a, uint32(hW))) = c0 + 1
br:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	a3 = c1
bq:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c2 != 0 {
		a4 = c2
		goto bs
	}
	hX = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < c3 {
		goto bt
	}
	hY = m.G5
	*(*int32)(unsafe.Add(a, uint32(hY))) = c3 + 1
bt:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c4
	a4 = c4
bs:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c5 != 0 {
		a6 = c5
		goto bu
	}
	hZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[24])))
	c6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c6 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = c6 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	a6 = a5
bu:
	if 1 < uint32(l2) {
		ak = a2
		c = a3
		al = a6
		am = a4
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if h0 == 0 {
		hD = l2
		goto ai
	}
	bS = l2 + 1
	if bS == 2 {
		ak = a2
		c = a3
		al = a6
		am = a4
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b+96+bS<<2)))
	if h1 == 0 {
		hD = bS
		goto ai
	}
	ak = a2
	c = a3
	al = a6
	am = a4
	goto c
ad:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cW {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cW + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	goto ac
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cV + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	goto ad
af:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cU {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cU + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	goto ae
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	goto af
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cS {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cS + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	goto ag
bc:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cR {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cR + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	goto ah
am:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dh {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dh + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < di {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = di + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	if bT != 0 {
		bZ = bT
		goto bE
	}
	bb = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dj {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dj + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bZ = bb
bE:
	if bU != 0 {
		b0 = bU
		goto bG
	}
	h2 = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < dk {
		goto bH
	}
	h3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h3))) = dk + 1
bH:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
	b0 = dl
bG:
	if bW != 0 {
		b1 = bW
		goto bI
	}
	h4 = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < dm {
		goto bJ
	}
	h5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h5))) = dm + 1
bJ:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dn
	b1 = dn
bI:
	if bV != 0 {
		ak = bZ
		c = b0
		al = bV
		am = b1
		goto c
	}
	h6 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[24])))
	do = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < do {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = do + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	ak = bZ
	c = b0
	al = bc
	am = b1
	goto c
an:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bT = ba
	bU = dd
	bV = de
	bW = df
	goto am
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dc {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dc + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	dd = a9
	de = da
	df = db
	goto an
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c9 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c9 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	da = c8
	db = a8
	goto ao
bn:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c7 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c7 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	c8 = a7
	goto ap
be:
	dp = aj + 7675
	goto bf
bg:
	dq = 2
	goto bh
bj:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto aq
	}
	ie = m.G15
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, du, ig)
	a = m.M
	if ih != 0 {
		goto bP
	}
	g = 66
	h = c
	goto a
aq:
	dv = Fn4357(m, b2)
	a = m.M
	if dv != 0 {
		y = dv
		goto aj
	}
	g = 66
	h = c
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bk:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dw {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dw + 1
bQ:
	dx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dx {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dx + 1
bR:
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dy {
		goto ar
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dz
	if dz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	ac = b4
	ao = b3
	dA = b + 64
	dB = 2
	goto bl
bm:
	ik = m.G12
	if s == ik {
		goto as
	}
	il = m.G11
	if s == il {
		goto as
	}
	im = m.G5
	if s != im {
		goto bS
	}
as:
	in = m.G12
	dI = base.B2i32(s == in)
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	if dI == 0 {
		goto bU
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[25])))
	n = Fn4352(m, ip)
	a = m.M
	if n != 0 {
		goto bV
	}
	g = 67
	h = c
	goto a
au:
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
	g = hm
	h = hn
	goto a
l:
	if Y == 0 {
		goto A
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g7 {
		goto A
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g8
	if g8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	if U == 0 {
		goto B
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g9 {
		goto B
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ha
	if ha != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if S == 0 {
		goto C
	}
	hb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hb {
		goto C
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hc
	if hc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	if Z == 0 {
		goto D
	}
	hd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hd {
		goto D
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = he
	if he != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if aa == 0 {
		goto E
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hf {
		goto E
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hg
	if hg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	if X == 0 {
		goto F
	}
	hh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hh {
		goto F
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hi
	if hi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if T == 0 {
		g = V
		h = W
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hj {
		g = V
		h = W
		goto a
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hk
	if hk != 0 {
		g = V
		h = W
		goto a
	}
	hl = T
	hm = V
	hn = W
	goto au
G:
	S = cL
	T = cM
	U = cG
	V = cH
	W = cI
	X = cN
	Y = cJ
	Z = cK
	aa = cO
	goto l
av:
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	cG = gX
	cH = gY
	cI = gZ
	cJ = g0
	cK = g1
	cL = g2
	cM = g4
	cN = g5
	cO = g6
	goto G
aw:
	if aU == 0 {
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aV
		cN = aW
		cO = aX
		goto G
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gV {
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aV
		cN = aW
		cO = aX
		goto G
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gW
	if gW != 0 {
		S = aT
		T = aV
		U = aO
		V = aP
		W = aQ
		X = aW
		Y = aR
		Z = aS
		aa = aX
		goto l
	}
	gX = aO
	gY = aP
	gZ = aQ
	g0 = aR
	g1 = aS
	g2 = aT
	g3 = aU
	g4 = aV
	g5 = aW
	g6 = aX
	goto av
ax:
	if aN == 0 {
		goto H
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gT {
		goto H
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gU
	if gU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	aO = cF
	aP = gL
	aQ = gM
	aR = gN
	aS = cF
	aT = gO
	aU = gP
	aV = gQ
	aW = gR
	aX = gS
	goto aw
bS:
	dG = 0
	dH = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dG <= dH {
		dI = dH
		goto bT
	}
	ad = 0
	aN = s
	gL = 66
	gM = c
	gN = ad
	cF = ad
	gO = ad
	gP = dG
	gQ = ad
	gR = ad
	gS = ad
	goto ax
ay:
	if d8 == 0 {
		goto bW
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d9 <= 1073741823 {
		goto bX
	}
	A = c
I:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(o)+92))
	cc = iM
bY:
	O = *(*int32)(unsafe.Add(a, uint32(cc)))
	if O == 0 {
		goto bZ
	}
	iN = m.G5
	if O != iN {
		goto b0
	}
bZ:
	ew = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if ew != 0 {
		cc = ew
		goto bY
	}
	cd = 0
	cf = cd
	B = cd
	C = cd
b1:
	ez = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[22])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[26])))
	iQ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iP, cg, iQ)
	a = m.M
	if ax == 0 {
		goto b2
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eA {
		t = ax
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eA + 1
	t = ax
az:
	iU = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[27])))
	iV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eE == 0 {
		goto b3
	}
	iW = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, t, eD)
	a = m.M
	D = iW
b4:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if D == 0 {
		goto b5
	}
	if 1073741823 < bg {
		goto aA
	}
	eF = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eF
	if eF != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	iY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iZ = m.G21
	if iY == iZ {
		goto b6
	}
	u = D
	k = 0
	bh = b + 64 | 4
	bi = -2147483648
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	i0 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[28])))
	if P == 0 {
		goto b7
	}
	eK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eK {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eK + 1
b8:
	aA = m.Env.PyObject_Vectorcall(m, u, bh, bi, P)
	a = m.M
	if k == 0 {
		goto K
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eL {
		goto K
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	if eM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eN {
		goto aB
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eO
	if eO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aB:
	eP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eP {
		goto aC
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eQ
	if eQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	if aA == 0 {
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = cf
	if bj == 0 {
		goto L
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eS {
		goto L
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eT
	if eT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
L:
	if C == 0 {
		goto M
	}
	eU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eU {
		goto M
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eV
	if eV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if B != 0 {
		goto b9
	}
	K = aA
	i = b
	ab = A
	goto k
ca:
	d7 = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d7
	j = 0
	if d7 == j {
		gX = j
		gY = aq
		gZ = c
		g0 = ar
		g1 = j
		g2 = j
		g3 = n
		g4 = j
		g5 = j
		g6 = j
		goto av
	}
	S = j
	T = j
	U = j
	V = aq
	W = c
	X = j
	Y = ar
	Z = j
	aa = j
	goto l
bU:
	iz = m.G12
	if c == iz {
		goto aD
	}
	iA = m.G11
	if c == iA {
		goto aD
	}
	iB = m.G5
	if c != iB {
		goto cb
	}
aD:
	iC = m.G12
	d8 = base.B2i32(c == iC)
	goto ay
bV:
	iq = m.G1
	dL = 69
	be = m.Env.PyObject_Repr(m, bd)
	a = m.M
	if be != 0 {
		goto cc
	}
	aq = dL
	ar = 0
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if dQ <= 1073741823 {
		goto ca
	}
	as = 0
	S = as
	T = as
	U = 0
	V = aq
	W = c
	X = as
	Y = ar
	Z = as
	aa = as
	goto l
cd:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto aF
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	ix = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iy = m.G21
	if ix == iy {
		goto ce
	}
	dX = -2147483647
	dY = b + 124
	b7 = 0
	at = n
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	au = Fn4382(m, at, dY, dX)
	a = m.M
	Fn4343(m, b7)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dZ {
		goto aG
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d0
	if d0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	d1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d1 {
		goto aH
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d2
	if d2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aH:
	if au != 0 {
		goto cg
	}
	g = 67
	h = c
	goto a
cc:
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[29])))
	is = *(*int32)(unsafe.Add(a, uint32(be)+4))
	it = m.G20
	if is == it {
		I = be
		goto ch
	}
	dM = 0
	dN = Fn4413(m, be, ir)
	a = m.M
	if dN == dM {
		aq = dL
		ar = dM
		goto aE
	}
	I = dN
ch:
	dO = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	iw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ap = Fn4414(m, b+64, iw+89, dP<<25>>31+int32(uint32(dP)>>2)&7)
	a = m.M
	if ap != 0 {
		goto cd
	}
	aq = 68
	ar = I
	goto aE
ce:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dT + 1
ci:
	dU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dU {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = dU + 1
cj:
	dV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dV {
		goto aI
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dW
	if dW != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	dX = 2
	dY = b + 120
	b7 = b6
	at = b5
	goto cf
cg:
	Fn4415(m, au, 0)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if !(d3 <= 1073741823) {
		g = 67
		h = c
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d4
	d5 = 67
	if d4 == 0 {
		hl = au
		hm = d5
		hn = c
		goto au
	}
	g = d5
	h = c
	goto a
cb:
	d6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= d6 {
		d8 = d6
		goto ay
	}
	g = 71
	h = c
	goto a
aJ:
	if 1073741823 < cb {
		A = bf
		goto I
	}
	ev = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	if ev != 0 {
		A = bf
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = bf
	goto I
bW:
	eb = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[22])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[32])))
	iE = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b8, iE)
	a = m.M
	if av == 0 {
		goto ck
	}
	ec = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ec {
		z = av
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ec + 1
	z = av
aK:
	iI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iJ = m.G21
	if iI == iJ {
		goto cl
	}
	ej = b + 64 | 4
	L = 0
	ek = -2147483648
	ae = z
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	iK = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[33])))
	if N == 0 {
		et = L
		eu = ae
		goto cn
	}
	el = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < el {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = el + 1
co:
	af = m.Env.PyObject_Vectorcall(m, ae, ej, ek, N)
	a = m.M
	if L == 0 {
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < em {
		goto N
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto aL
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ep
	if ep != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	eq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eq {
		goto aM
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = er
	if er != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aM:
	if af != 0 {
		goto cp
	}
	es = 0
	et = es
	eu = es
cn:
	ag = 0
	aO = et
	aP = 71
	aQ = c
	aR = ag
	aS = ag
	aT = ag
	aU = eu
	aV = ag
	aW = ag
	aX = ag
	goto aw
bX:
	ea = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ea
	bf = c
	cb = ea
	goto aJ
ck:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto aN
	}
	iF = m.G15
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, ed, iG)
	a = m.M
	if iH != 0 {
		goto cq
	}
	g = 71
	h = c
	goto a
aN:
	ee = Fn4357(m, b8)
	a = m.M
	if ee != 0 {
		z = ee
		goto aK
	}
	g = 71
	h = c
	goto a
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cl:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ef {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ef + 1
cr:
	eg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eg {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eg + 1
cs:
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto aO
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aO:
	ej = b + 64
	L = ca
	ek = 1
	ae = b9
	goto cm
cp:
	aw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aw {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aw + 1
	if aw == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aw
	if aw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	iL = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = af
	cb = iL
	goto aJ
b0:
	ex = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ex {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ex + 1
ct:
	ce = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ey {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ey + 1
cu:
	iO = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	cf = O
	B = iO
	C = ce
	goto b1
b:
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	if J != 0 {
		goto cv
	}
	e4 = 0
	d = e4
	v = e4
P:
	e7 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[22])))
	cj = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[34])))
	i2 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i1, cj, i2)
	a = m.M
	if aD == 0 {
		goto cw
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e8 {
		e = aD
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = e8 + 1
	e = aD
aP:
	if d == e {
		bl = 1
		goto m
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if -1 < i7 {
		goto Q
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if i8&64 == 0 {
		goto Q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(i9)+84))
	if -1 < fb {
		goto aQ
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ja&64 == 0 {
		goto aQ
	}
	fc = 1
	if d == e {
		aE = fc
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ck == 0 {
		goto cx
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if fe < 1 {
		aE = fd
		goto d
	}
	cl = ck + 16
	ff = fe
cy:
	jb = *(*int32)(unsafe.Add(a, uint32(cl)))
	if jb == e {
		goto cz
	}
	fg = ff + -1
	if fg == 0 {
		aE = fd
		goto d
	}
	cl = cl + 4
	ff = fg
	goto cy
b2:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto cA
	}
	iR = m.G15
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, eB, iS)
	a = m.M
	if iT == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	eC = Fn4357(m, cg)
	a = m.M
	if eC == 0 {
		goto b
	}
	t = eC
	goto az
b3:
	iX = m.Env.PyObject_GetAttr(m, t, eD)
	a = m.M
	D = iX
	goto b4
aR:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	goto b
b5:
	if 1073741823 < bg {
		goto b
	}
	e2 = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e2
	if e2 != 0 {
		goto b
	}
	e3 = t
	goto aR
b6:
	ay = *(*int32)(unsafe.Add(a, uint32(D)+8))
	az = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eG {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eG + 1
cB:
	eH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eH {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eH + 1
cC:
	ch = 1
	ci = b + 64
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		u = ay
		k = az
		bh = ci
		bi = ch
		goto J
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		u = ay
		k = az
		bh = ci
		bi = ch
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = ay
	k = az
	bh = ci
	bi = ch
	goto J
b7:
	if k == 0 {
		goto R
	}
	eY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eY {
		goto R
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eZ
	if eZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	e0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e0 {
		goto b
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e1
	if e1 == 0 {
		e3 = u
		goto aR
	}
	goto b
b9:
	eW = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(eW <= 1073741823) {
		K = aA
		i = b
		ab = A
		goto k
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eX
	if eX != 0 {
		K = aA
		i = b
		ab = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	K = aA
	i = b
	ab = A
	goto k
cv:
	aB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e5 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = e5 + 1
cD:
	aC = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aC == 0 {
		d = aB
		v = 0
		goto P
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		d = aB
		v = aC
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = e6 + 1
	d = aB
	v = aC
	goto P
aS:
	gE = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = cf
	if bx == 0 {
		goto S
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gF {
		goto S
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gG
	if gG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
S:
	if C == 0 {
		goto T
	}
	gH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gH {
		goto T
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gI
	if gI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if B == 0 {
		goto U
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gJ {
		goto U
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gK
	if gK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	aN = gv
	gL = gw
	gM = A
	gN = gx
	cF = gy
	gO = gz
	gP = gA
	gQ = gB
	gR = gC
	gS = gD
	goto ax
n:
	gv = bp
	gw = bq
	gx = br
	gy = bs
	gz = 0
	gA = bt
	gB = bu
	gC = bv
	gD = bw
	goto aS
V:
	cE = 0
	bp = cz
	bq = cA
	br = cB
	bs = cE
	bt = cC
	bu = cD
	bv = cE
	bw = cE
	goto n
aT:
	cz = d
	cA = 74
	cB = J
	cC = v
	cD = 0
	goto V
cw:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cE
	}
	i3 = m.G15
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, e9, i4)
	a = m.M
	if i5 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fa = Fn4357(m, cj)
	a = m.M
	if fa == 0 {
		goto aT
	}
	e = fa
	goto aP
m:
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fq {
		goto aU
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fr
	if fr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aU:
	if J == 0 {
		goto aV
	}
	jk = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if jk == v {
		goto aV
	}
	jl = m.Env.PyException_SetTraceback(m, J, v)
	a = m.M
aV:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = J
	if bm == 0 {
		goto W
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fs {
		goto W
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ft
	if ft != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
W:
	if d == 0 {
		goto X
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto X
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	if fv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if v == 0 {
		goto Y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fw {
		goto Y
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fx
	if fx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	if bl != 0 {
		goto cF
	}
	bn = 0
	cz = bn
	cA = 73
	cB = bn
	cC = bn
	cD = bn
	goto V
Q:
	jj = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	bl = jj
	goto m
aQ:
	if fb&67108864 == 0 {
		goto Q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= cn {
		goto cG
	}
	ct = 0
aW:
	bl = ct
	goto m
aX:
	bl = fi
	goto m
d:
	fi = aE
	goto aX
cx:
	cm = d
cH:
	if cm == 0 {
		goto cI
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cm)+128))
	if fh != e {
		cm = fh
		goto cH
	}
	aE = fc
	goto d
cz:
	fi = 1
	goto aX
cI:
	jc = m.G18
	aE = base.B2i32(e == jc)
	goto d
cG:
	co = e + 16
	fj = cn
cJ:
	jd = *(*int32)(unsafe.Add(a, uint32(co)))
	if d == jd {
		goto cK
	}
	fk = fj + -1
	if fk != 0 {
		co = co + 4
		fj = fk
		goto cJ
	}
	cp = 0
cL:
	ah = *(*int32)(unsafe.Add(a, uint32(e+16+cp<<2)))
	je = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+84))
	if -1 < jf {
		goto e
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if jg&64 == 0 {
		goto e
	}
	bk = 1
	if d == ah {
		aF = bk
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cq == 0 {
		goto cM
	}
	fl = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if fl < 1 {
		goto e
	}
	cr = cq + 16
	fm = fl
cN:
	jh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if jh == ah {
		aF = bk
		goto f
	}
	fn = fm + -1
	if fn == 0 {
		goto e
	}
	cr = cr + 4
	fm = fn
	goto cN
cK:
	ct = 1
	goto aW
f:
	ct = aF
	goto aW
cO:
	aF = 0
	goto f
e:
	fp = cp + 1
	if fp != cn {
		cp = fp
		goto cL
	}
	goto cO
cM:
	cs = d
cP:
	if cs == 0 {
		goto cQ
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cs)+128))
	if fo != ah {
		cs = fo
		goto cP
	}
	aF = bk
	goto f
cQ:
	ji = m.G18
	if ah == ji {
		aF = bk
		goto f
	}
	goto e
cF:
	fy = m.G1
	Fn4355(m, fy+63006, 73, fy+2115)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(o)+88))
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = fz
	if p != 0 {
		goto cR
	}
	fA = *(*int32)(unsafe.Add(a, uint32(o)+92))
	jm = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	w = fz
	E = jm
	x = fB
g:
	if E == 0 {
		goto Z
	}
	fL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fL {
		goto Z
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fM
	if fM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	fN = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[22])))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[35])))
	jo = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cu, jo)
	a = m.M
	if aH == 0 {
		goto cS
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fO {
		F = aH
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fO + 1
	F = aH
aY:
	js = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[36])))
	jt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fS == 0 {
		goto cT
	}
	ju = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, F, fR)
	a = m.M
	f = ju
cU:
	if f != 0 {
		goto cV
	}
	bo = 0
	gv = w
	gw = 75
	gx = p
	gy = bo
	gz = F
	gA = x
	gB = bo
	gC = bo
	gD = bo
	goto aS
cR:
	l = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fC {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fC + 1
cW:
	q = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if q == 0 {
		goto aZ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fD + 1
aZ:
	fE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fE {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fE + 1
cX:
	fF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fF {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fF + 1
cY:
	fG = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = p
	fH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fH {
		goto a0
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fI
	if fI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	if q == 0 {
		w = 0
		E = aG
		x = l
		goto g
	}
cZ:
	fJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fJ {
		w = q
		E = aG
		x = l
		goto g
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fK
	if fK != 0 {
		w = q
		E = aG
		x = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = q
	E = aG
	x = l
	goto g
a0:
	if q != 0 {
		goto cZ
	}
	w = 0
	E = aG
	x = l
	goto g
h:
	cz = w
	cA = 75
	cB = p
	cC = x
	cD = aM
	goto V
a1:
	aM = 0
	goto h
cS:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto c0
	}
	jp = m.G15
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, fP, jq)
	a = m.M
	if jr == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fQ = Fn4357(m, cu)
	a = m.M
	if fQ == 0 {
		goto a1
	}
	F = fQ
	goto aY
cT:
	jv = m.Env.PyObject_GetAttr(m, F, fR)
	a = m.M
	f = jv
	goto cU
cV:
	fT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fT {
		goto a2
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fU
	if fU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a2:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fV + 1
c1:
	fW = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[22])))
	cv = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[37])))
	jx = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jw, cv, jx)
	a = m.M
	if aI == 0 {
		goto c2
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fX {
		G = aI
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fX + 1
	G = aI
a3:
	jB = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[38])))
	jC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if f1 == 0 {
		goto c3
	}
	jD = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, G, f0)
	a = m.M
	H = jD
c4:
	f2 = 76
	if H != 0 {
		goto c5
	}
	f3 = 0
	bp = w
	bq = f2
	br = p
	bs = f
	bt = x
	bu = f3
	bv = G
	bw = f3
	goto n
a4:
	cy = 0
	bp = w
	bq = 76
	br = p
	bs = f
	bt = x
	bu = cy
	bv = cy
	bw = cy
	goto n
c2:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto c6
	}
	jy = m.G15
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_GivenExceptionMatches(m, fY, jz)
	a = m.M
	if jA == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	fZ = Fn4357(m, cv)
	a = m.M
	if fZ == 0 {
		goto a4
	}
	G = fZ
	goto a3
c3:
	jE = m.Env.PyObject_GetAttr(m, G, f0)
	a = m.M
	H = jE
	goto c4
c5:
	f4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f4 {
		goto a5
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f5
	if f5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a5:
	jF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jG = m.G21
	if jF == jG {
		goto c7
	}
	ga = -2147483648
	ai = H
	Q = 0
	gb = b + 68
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	jH = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[39])))
	if R == 0 {
		gk = ai
		gl = Q
		goto c9
	}
	gc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gc {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gc + 1
da:
	aJ = m.Env.PyObject_Vectorcall(m, ai, gb, ga, R)
	a = m.M
	if Q == 0 {
		goto aa
	}
	gd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gd {
		goto aa
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ge
	if ge != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	gf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gf {
		goto a6
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gg
	if gg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a6:
	gh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gh {
		goto a7
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gi
	if gi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a7:
	if aJ != 0 {
		goto db
	}
	gj = 0
	gk = gj
	gl = gj
c9:
	bp = w
	bq = f2
	br = p
	bs = f
	bt = x
	bu = gk
	bv = 0
	bw = gl
	goto n
c7:
	cw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < f6 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = f6 + 1
dc:
	f7 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < f7 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = f7 + 1
dd:
	f8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f8 {
		goto a8
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f9
	if f9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a8:
	ga = 1
	ai = cw
	Q = cx
	gb = b + 64
	goto c8
db:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aK = m.Env.PyObject_VectorcallMethod(m, jJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gm {
		goto a9
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gn
	if gn != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a9:
	gp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gp {
		goto ba
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gq
	if gq != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ba:
	gr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gr {
		goto bb
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gs
	if gs != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bb:
	aL = 0
	if aK == aL {
		aM = aL
		goto h
	}
	jK = m.G5
	Fn4415(m, aK, jK)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gt {
		aM = aL
		goto h
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gu
	if gu != 0 {
		aM = aL
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aM = aL
	goto h
}
func Fn6683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, jr, b, er, cD, dC, dD, es, dE, et, dF, eu, js, jt, a5, ju int32
	var cE, ev, cF, ew, cG, ex, cH, ey, cI, ez, cJ, eA, eB, cK, eC, dG int32
	var dH, bO, eD, jv, cL, eE, eF, eG, cM, eH, cN, dI, cO, cP, eI, bP int32
	var jw, eJ, eK, jx, jy, jz, eL, eM, cQ, eN, eO, cR, eP, eQ, eR, cS int32
	var bQ, cT, a6, a7, dJ, eS, jA, eT, u, eU, eV, cU, bR, jB, eW, jC int32
	var jD, dK, jE, jF, jG, a8, eX, bS, bT, jH, jI, cV, dL, dM, eY, jJ int32
	var a9, bU, bV, bW, c, bX, jK, eZ, jL, jM, dN, jN, jO, jP, dO, e0 int32
	var bY, jQ, jR, cW, dP, jS, e1, e2, cX, dQ, dR, dS, d, bZ, e3, e4 int32
	var e5, jT, jU, b0, b1, e6, e7, dT, dU, e8, e9, ad, cY, aF, cZ, fa int32
	var n, fb, fc, fd, fe, ff, x, fg, b2, Y, jV, jW, b3, b4, fh, fi int32
	var dV, dW, fj, fk, c0, ae, c1, aG, e, fl, fm, fn, fo, fp, fq, Z int32
	var fr, jX, jY, fs, ft, c2, fu, jZ, dX, c3, fv, j0, dY, c4, fw, j1 int32
	var dZ, c5, fx, j2, d0, c6, fy, j3, d1, c7, fz, j4, d2, c8, fA, j5 int32
	var d3, c9, fB, j6, fC, d4, fD, fE, b5, j7, j8, j9, ka, d5, fF, fG int32
	var fH, kb, kc, kd, da, fI, db, fJ, dc, fK, dd, fL, de, fM, df, fN int32
	var dg, fO, dh, fP, d6, fQ, fR, fS, fT, fU, fV, fW, fX, d7, fY, fZ int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, f0, f1, o, f2, f3, ke, kf int32
	var V, aH, af, kg, d8, v, kh, y, f4, f5, f6, ki, W, kj, aa, kk int32
	var ag, kl, aI, km, ba, kn, cf, ko, kp, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, f, g, h, i, k, j, l, p, q, gj, gk int32
	var gl, gm, kq, kr, ks, kt, ah, ku, gn, di, kv, kw, kx, gp, s, gq int32
	var gr, gs, ky, gt, gu, gv, dj, kz, kA, gw, gx, d9, kB, kC, kD, kE int32
	var aJ, kF, kG, t, gy, gz, gA, gB, gC, gD, kH, kI, kJ, kK, ai, bb int32
	var bc, dk, cg, kL, kM, w, gE, gF, gG, gH, gI, kN, gJ, gK, gL, dl int32
	var kO, kP, gM, kQ, kR, kS, kT, aK, kU, kV, z, gN, gO, gP, kW, gQ int32
	var ea, gR, gS, dm, kX, kY, gT, kZ, k0, k1, k2, aL, k3, k4, X, gU int32
	var gV, gW, k5, gX, gY, gZ, g0, dn, k6, k7, g1, k8, k9, la, lb, aM int32
	var lc, ld, ab, g2, g3, g4, le, g5, g6, g7, do, lf, lg, g8, lh, li int32
	var lj, lk, aN, ll, lm, aj, g9, ha, dp, ln, eb, hb, lo, hc, hd, he int32
	var hf, hg, hh, lp, lq, lr, ls, lt, lu, lv, aO, aP, aQ, aR, hi, dq int32
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, ec, ch int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var bd, be, ci, bf, cj, bg, bh, bi, bj, hN, hO, lw, lx, ly, lz, lA int32
	var ck, ed, ee, ef, cl, eg, eh, ei, ej, ek, el, hP, hQ, dr, cm, ds int32
	var cn, dt, du, dv, dw, dx, hR, hS, hT, hU, hV, hW, r, ak, em, en int32
	var co, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, eo, ep, lB, lC int32
	var lD, lE, al, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ac, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw int32
	var ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, bk, bl, am, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, an, ao, ap, aq, by, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, iS, iT, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, aS, dy, iU, iV, iW, eq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, iX, iY, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, aE, dz, jl int32
	var jm, dA, jn, jo, dB, jp, jq, cB int32
	var lF, lG int64
	_, _, _, _, _, _ = jw, jz, ka, kd, lA, lE
	cC = 0
	jr = m.G0
	b = jr - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	er = m.G1
	lF = *(*int64)(unsafe.Add(a, uint32(er)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(er)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lG
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == cC {
		goto ae
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dC <= -1 {
		goto b
	}
	if dC == 0 {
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
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bP + 53463
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP + 24961
	jw = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto a8
	}
	eJ = bP + 7248
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eJ
	if l2 < 0 {
		goto ba
	}
	eK = 3
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eK
	jx = m.G10
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_Format(m, jy, bP+94797, b)
	a = m.M
b:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cQ == 0 {
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eN {
		goto o
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eO
	if eO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
o:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cR == 0 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eP {
		goto p
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = eQ
	if eQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
p:
	eR = m.G1
	Fn6578(m, eR+53450, 238, eR+2443)
	a = m.M
	cB = 0
e:
	m.G0 = b + 176
	return cB
q:
	eS = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jA
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eT
	u = Fn6562(m, eT, b+112, 2)
	a = m.M
	if u != 0 {
		goto bc
	}
	eU = m.G1
	Fn6578(m, eU+53450, 239, eU+2443)
	a = m.M
	aE = 0
f:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dz == 0 {
		goto r
	}
	jl = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < jl {
		goto r
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = jm
	if jm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
r:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dA == 0 {
		goto s
	}
	jn = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jn {
		goto s
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = jo
	if jo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
s:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dB == 0 {
		cB = aE
		goto e
	}
	jp = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < jp {
		cB = aE
		goto e
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = jq
	if jq != 0 {
		cB = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	cB = aE
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	a6 = cS
	a7 = bQ
	dJ = cT
	goto q
bd:
	if a5 == 0 {
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eL {
		goto b
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eM
	if eM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto b
ae:
	switch l2 {
	case 0:
		goto be
	case 1:
		dG = 0
		dH = cC
		goto ai
	case 2:
		eB = cC
		goto aj
	case 3:
		goto bf
	default:
		goto a7
	}
af:
	js = m.G1
	jt = Fn6669(m, l3, l1+l2<<2, b+112, b+96, l2, dC, js+53463)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if jt < 0 {
		goto bd
	}
	if a5 != 0 {
		cF = a5
		goto bg
	}
	ju = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[43])))
	ev = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ev {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ev + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = cE
bg:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ew != 0 {
		cH = ew
		goto bi
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ex {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ex + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = cG
bi:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ey != 0 {
		a6 = cH
		a7 = ey
		dJ = cF
		goto q
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ez {
		cS = cH
		bQ = cI
		cT = cF
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ez + 1
	cS = cH
	bQ = cI
	cT = cF
	goto g
ag:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	eu = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < eu {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = eu + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	goto af
ah:
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < et {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = et + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dE
	goto ag
a6:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	es = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < es {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = es + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	goto ah
ak:
	if dI != 0 {
		a6 = cN
		a7 = dI
		dJ = cO
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eI {
		cS = cN
		bQ = cP
		cT = cO
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eI + 1
	cS = cN
	bQ = cP
	cT = cO
	goto g
al:
	cM = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eH {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eH + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cM
	cN = cM
	dI = eF
	cO = eG
	goto ak
be:
	jv = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[43])))
	eE = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eE {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eE + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	eF = 0
	eG = cL
	goto al
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	eD = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eD + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	if dG == 0 {
		eF = dH
		eG = bO
		goto al
	}
	cN = dG
	dI = dH
	cO = bO
	goto ak
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < eC {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = eC + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	dG = cK
	dH = eB
	goto ai
bf:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eA {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eA + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	eB = cJ
	goto aj
a8:
	eJ = bP + 7675
	goto a9
ba:
	eK = 0
	goto bb
bc:
	eV = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[45])))
	bR = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[44])))
	jB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eW == 0 {
		goto bs
	}
	jC = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, u, bR)
	a = m.M
	dK = jC
bt:
	if dK != 0 {
		c = dK
		goto am
	}
	jE = m.G4
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_ExceptionMatches(m, jF)
	a = m.M
	if jG != 0 {
		goto bu
	}
	eo = bR
	ep = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eo
	lB = m.G1
	lC = m.G3
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_Format(m, lD, lB+84550, b+32)
	a = m.M
	al = 0
	h8 = al
	h9 = u
	ia = al
	ib = al
	ic = al
	id = ep
	ie = al
	ig = al
	ih = al
	ii = al
	ij = 239
bv:
	ac = 0
	A = h8
	B = h9
	C = ia
	D = ib
	E = ic
	F = id
	G = ac
	H = ac
	I = ac
	J = ac
	K = ac
	L = ac
	N = ac
	O = ac
	P = ac
	Q = ie
	R = ig
	S = ih
	T = ii
	U = ij
a:
	ik = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ik {
		bk = A
		bl = C
		am = D
		bm = E
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		bu = N
		bv = O
		bw = P
		bx = 0
		an = Q
		ao = R
		ap = S
		aq = T
		by = U
		goto h
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = il
	im = 0
	if il != 0 {
		bk = A
		bl = C
		am = D
		bm = E
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		bu = N
		bv = O
		bw = P
		bx = im
		an = Q
		ao = R
		ap = S
		aq = T
		by = U
		goto h
	}
	in = A
	io = B
	ip = C
	iq = D
	ir = E
	is = F
	it = G
	iu = H
	iv = I
	iw = J
	ix = K
	iy = L
	iz = N
	iA = O
	iB = P
	iC = im
	iD = Q
	iE = R
	iF = S
	iG = T
	iH = U
bw:
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
	bk = in
	bl = ip
	am = iq
	bm = ir
	bn = is
	bo = it
	bp = iu
	bq = iv
	br = iw
	bs = ix
	bt = iy
	bu = iz
	bv = iA
	bw = iB
	bx = iC
	an = iD
	ao = iE
	ap = iF
	aq = iG
	by = iH
h:
	if aq == 0 {
		goto t
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iI {
		goto t
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iJ
	if iJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	if ap == 0 {
		goto u
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iK {
		goto u
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iL
	if iL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if ao == 0 {
		goto v
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iM {
		goto v
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iN
	if iN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	iO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iO {
		goto w
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iP
	if iP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if an == 0 {
		goto x
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iQ {
		goto x
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iR
	if iR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	if bk == 0 {
		cp = bl
		cq = bm
		cr = bn
		cs = bo
		ct = bp
		cu = bq
		cv = br
		cw = bs
		cx = bt
		cy = bu
		cz = bv
		cA = bw
		aS = bx
		dy = by
		goto y
	}
	bz = bk
	bA = bl
	bB = bm
	bC = bn
	bD = bo
	bE = bp
	bF = bq
	bG = br
	bH = bs
	bI = bt
	bJ = bu
	bK = bv
	bL = bw
	bM = bx
	bN = by
z:
	iS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iS {
		cp = bA
		cq = bB
		cr = bC
		cs = bD
		ct = bE
		cu = bF
		cv = bG
		cw = bH
		cx = bI
		cy = bJ
		cz = bK
		cA = bL
		aS = bM
		dy = bN
		goto y
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iT
	if iT != 0 {
		cp = bA
		cq = bB
		cr = bC
		cs = bD
		ct = bE
		cu = bF
		cv = bG
		cw = bH
		cx = bI
		cy = bJ
		cz = bK
		cA = bL
		aS = bM
		dy = bN
		goto y
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	cp = bA
	cq = bB
	cr = bC
	cs = bD
	ct = bE
	cu = bF
	cv = bG
	cw = bH
	cx = bI
	cy = bJ
	cz = bK
	cA = bL
	aS = bM
	dy = bN
y:
	if aS == 0 {
		goto A
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iU {
		goto A
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iV
	if iV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
A:
	iW = m.G1
	Fn6578(m, iW+53450, dy, iW+2443)
	a = m.M
	eq = 0
	if cr == eq {
		aT = cp
		aU = eq
		aV = cq
		aW = cs
		aX = ct
		aY = cu
		aZ = cv
		a0 = cw
		a1 = cx
		a2 = cy
		a3 = cz
		a4 = cA
		goto B
	}
	ar = cp
	as = eq
	at = cq
	au = cr
	av = cs
	aw = ct
	ax = cu
	ay = cv
	az = cw
	aA = cx
	aB = cy
	aC = cz
	aD = cA
c:
	iX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iX {
		aT = ar
		aU = as
		aV = at
		aW = av
		aX = aw
		aY = ax
		aZ = ay
		a0 = az
		a1 = aA
		a2 = aB
		a3 = aC
		a4 = aD
		goto B
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iY
	if iY != 0 {
		aT = ar
		aU = as
		aV = at
		aW = av
		aX = aw
		aY = ax
		aZ = ay
		a0 = az
		a1 = aA
		a2 = aB
		a3 = aC
		a4 = aD
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aT = ar
	aU = as
	aV = at
	aW = av
	aX = aw
	aY = ax
	aZ = ay
	a0 = az
	a1 = aA
	a2 = aB
	a3 = aC
	a4 = aD
B:
	if aT == 0 {
		goto C
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iZ {
		goto C
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = i0
	if i0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	if aV == 0 {
		goto D
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i1 {
		goto D
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i2
	if i2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
D:
	if aY == 0 {
		goto E
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < i3 {
		goto E
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = i4
	if i4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
E:
	if a0 == 0 {
		goto F
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i5 {
		goto F
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i6
	if i6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
F:
	if aX == 0 {
		goto G
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i7 {
		goto G
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i8
	if i8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
G:
	if aW == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i9 {
		goto H
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ja
	if ja != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
H:
	if aZ == 0 {
		goto I
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jb {
		goto I
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jc
	if jc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	if a1 == 0 {
		goto J
	}
	jd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jd {
		goto J
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = je
	if je != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
J:
	if a2 == 0 {
		goto K
	}
	jf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jf {
		goto K
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jg
	if jg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
K:
	if a4 == 0 {
		goto L
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jh {
		goto L
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ji
	if ji != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
L:
	if a3 == 0 {
		aE = aU
		goto f
	}
	jj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jj {
		aE = aU
		goto f
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jk
	if jk != 0 {
		aE = aU
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aE = aU
	goto f
bs:
	jD = m.Env.PyObject_GetAttr(m, u, bR)
	a = m.M
	dK = jD
	goto bt
am:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
	if bX == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	jK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if eZ == 0 {
		goto bx
	}
	jL = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, u, cU)
	a = m.M
	dN = jL
by:
	if dN != 0 {
		d = dN
		goto bz
	}
	jN = m.G4
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_ExceptionMatches(m, jO)
	a = m.M
	if jP == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	dO = 0
	e0 = m.Env.PyModule_GetName(m, u)
	a = m.M
	if e0 == dO {
		goto ap
	}
	bY = m.Env.PyUnicode_FromString(m, e0)
	a = m.M
	if bY == 0 {
		goto ap
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[46])))
	cW = m.Env.PyUnicode_Concat(m, bY, jR)
	a = m.M
	if cW == 0 {
		e1 = bY
		goto aq
	}
	dP = m.Env.PyUnicode_Concat(m, cW, cU)
	a = m.M
	if dP != 0 {
		goto bA
	}
	cX = dO
	dQ = 0
	dR = bY
	dS = cW
ar:
	Fn6552(m, dQ)
	a = m.M
	Fn6552(m, dS)
	a = m.M
	Fn6552(m, dR)
	a = m.M
	if cX == 0 {
		goto ao
	}
	d = cX
bz:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
	if bZ == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	e3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= e3 {
		goto as
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e4
	if e4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e5 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e5 + 1
bB:
	jT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jU = m.G21
	if jT == jU {
		goto bC
	}
	ad = 0
	cY = b + 116
	aF = d
	cZ = -2147483648
O:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	n = Fn6570(m, aF, cY, cZ)
	a = m.M
	if ad == fa {
		goto P
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fb {
		goto P
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fc
	if fc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	fd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fd {
		goto at
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fe
	if fe != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
at:
	if n != 0 {
		goto bD
	}
	ff = m.G1
	Fn6578(m, ff+53450, 240, ff+2443)
	a = m.M
	x = 0
	ar = d
	as = x
	at = x
	au = c
	av = x
	aw = x
	ax = x
	ay = x
	az = x
	aA = x
	aB = x
	aC = x
	aD = x
	goto c
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = 0
	eX = m.Env.PyModule_GetName(m, u)
	a = m.M
	if eX == a8 {
		a9 = a8
		bU = a8
		bV = a8
		bW = a8
		goto i
	}
	bS = 0
	bT = m.Env.PyUnicode_FromString(m, eX)
	a = m.M
	if bT == bS {
		a9 = bS
		bU = bS
		bV = bS
		bW = bS
		goto i
	}
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[46])))
	cV = m.Env.PyUnicode_Concat(m, bT, jI)
	a = m.M
	if cV != 0 {
		goto bE
	}
	dL = 0
	a9 = dL
	bU = bT
	bV = dL
	bW = dL
i:
	Fn6552(m, bW)
	a = m.M
	Fn6552(m, bV)
	a = m.M
	Fn6552(m, bU)
	a = m.M
	if a9 == 0 {
		eo = bR
		ep = a8
		goto an
	}
	c = a9
	goto am
bE:
	dM = m.Env.PyUnicode_Concat(m, cV, bR)
	a = m.M
	if dM == 0 {
		eY = 0
		a9 = eY
		bU = bT
		bV = cV
		bW = eY
		goto i
	}
	jJ = m.Env.PyImport_GetModule(m, dM)
	a = m.M
	a9 = jJ
	bU = bT
	bV = cV
	bW = dM
	goto i
bx:
	jM = m.Env.PyObject_GetAttr(m, u, cU)
	a = m.M
	dN = jM
	goto by
ao:
	eo = cU
	ep = c
	goto an
aq:
	e2 = 0
	cX = dO
	dQ = e2
	dR = e1
	dS = e2
	goto ar
ap:
	e1 = 0
	goto aq
bA:
	jS = m.Env.PyImport_GetModule(m, dP)
	a = m.M
	cX = jS
	dQ = dP
	dR = bY
	dS = cW
	goto ar
bC:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < e6 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = e6 + 1
bF:
	e7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < e7 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = e7 + 1
bG:
	dT = 1
	dU = b + 112
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e8 {
		ad = b1
		cY = dU
		aF = b0
		cZ = dT
		goto O
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e9
	if e9 != 0 {
		ad = b1
		cY = dU
		aF = b0
		cZ = dT
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ad = b1
	cY = dU
	aF = b0
	cZ = dT
	goto O
bD:
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fg + 1
bH:
	b2 = Fn6569(m, n, dJ)
	a = m.M
	if b2 != 0 {
		goto bI
	}
	Y = 0
	ed = Y
	ee = Y
	ef = Y
	cl = c
	eg = Y
	eh = Y
	ei = Y
	ej = Y
	ek = Y
	el = Y
au:
	hP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hP {
		goto av
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hQ
	if hQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
av:
	dr = eg
	cm = ed
	ds = ee
	cn = ef
	dt = eh
	du = ei
	dv = ej
	dw = ek
	dx = el
bJ:
	if cn == 0 {
		goto Q
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hR {
		goto Q
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hS
	if hS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
Q:
	hT = 0
	if cm == hT {
		goto aw
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hU {
		goto aw
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hV
	hW = 241
	r = 0
	if hV != 0 {
		bk = dr
		bl = d
		am = ds
		bm = n
		bn = c
		bo = r
		bp = r
		bq = r
		br = r
		bs = r
		bt = r
		bu = r
		bv = r
		bw = r
		bx = dt
		an = du
		ao = dv
		ap = dw
		aq = dx
		by = hW
		goto h
	}
	in = dr
	io = cm
	ip = d
	iq = ds
	ir = n
	is = c
	it = r
	iu = r
	iv = r
	iw = r
	ix = r
	iy = r
	iz = r
	iA = r
	iB = r
	iC = dt
	iD = du
	iE = dv
	iF = dw
	iG = dx
	iH = hW
	goto bw
ax:
	h7 = m.G1
	Fn6578(m, h7+53450, hX, h7+2443)
	a = m.M
	ar = d
	as = 0
	at = n
	au = c
	av = hY
	aw = hZ
	ax = h0
	ay = h1
	az = h2
	aA = h3
	aB = h4
	aC = h5
	aD = h6
	goto c
R:
	co = 0
	h8 = co
	h9 = e
	ia = d
	ib = co
	ic = n
	id = c
	ie = co
	ig = co
	ih = co
	ii = em
	ij = en
	goto bv
bI:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jW = m.G21
	if jV == jW {
		goto bK
	}
	c0 = b + 116
	ae = 0
	c1 = -2147483647
	aG = c
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	e = Fn6570(m, aG, c0, c1)
	a = m.M
	if ae == 0 {
		goto T
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fl {
		goto T
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fm
	if fm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
T:
	fn = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fn {
		goto ay
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fo
	if fo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ay:
	fp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fp {
		goto az
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fq
	if fq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
az:
	if e != 0 {
		goto bL
	}
	Z = 0
	hX = 241
	hY = Z
	hZ = Z
	h0 = Z
	h1 = Z
	h2 = Z
	h3 = Z
	h4 = Z
	h5 = Z
	h6 = Z
	goto ax
bK:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fh {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fh + 1
bM:
	fi = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fi {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fi + 1
bN:
	dV = 2
	dW = b + 112
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		c0 = dW
		ae = b4
		c1 = dV
		aG = b3
		goto S
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fk
	if fk != 0 {
		c0 = dW
		ae = b4
		c1 = dV
		aG = b3
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c0 = dW
	ae = b4
	c1 = dV
	aG = b3
	goto S
bL:
	fr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jX = m.G31
	if fr == jX {
		goto bO
	}
	jY = m.G30
	if fr != jY {
		goto bP
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fs != 9 {
		b5 = fs
		goto aA
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fu {
		dX = ft
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fu + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dX = jZ
bQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fv {
		dY = dX
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fv + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dY = j0
bR:
	c4 = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fw {
		dZ = dY
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fw + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dZ = j1
bS:
	c5 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fx {
		d0 = dZ
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fx + 1
	j2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d0 = j2
bT:
	c6 = *(*int32)(unsafe.Add(a, uint32(d0)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fy {
		d1 = d0
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fy + 1
	j3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d1 = j3
bU:
	c7 = *(*int32)(unsafe.Add(a, uint32(d1)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fz {
		d2 = d1
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fz + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d2 = j4
bV:
	c8 = *(*int32)(unsafe.Add(a, uint32(d2)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fA {
		d3 = d2
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fA + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d3 = j5
bW:
	c9 = *(*int32)(unsafe.Add(a, uint32(d3)+28))
	fB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fB {
		fC = d3
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fB + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fC = j6
bX:
	d4 = *(*int32)(unsafe.Add(a, uint32(fC)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(d4)))
	if fD <= 1073741823 {
		fR = c5
		fS = c4
		fT = c2
		fU = c6
		fV = c3
		fW = c7
		fX = c8
		d7 = d4
		fY = c9
		fZ = fD
		goto aB
	}
	b6 = c5
	b7 = c4
	b8 = c2
	b9 = c6
	ca = c3
	cb = c7
	cc = c8
	cd = d4
	ce = c9
aC:
	f0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f0 {
		f = b6
		g = b7
		h = b8
		i = b9
		k = ca
		j = cb
		l = cc
		p = cd
		q = ce
		goto j
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f1
	if f1 == 0 {
		f9 = e
		ga = b6
		gb = b7
		gc = b8
		gd = b9
		ge = ca
		gf = cb
		gg = cc
		gh = cd
		gi = ce
		goto aD
	}
	f = b6
	g = b7
	h = b8
	i = b9
	k = ca
	j = cb
	l = cc
	p = cd
	q = ce
j:
	gj = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+52))
	gl = *(*int32)(unsafe.Add(a, uint32(gj)+56))
	if gl == 0 {
		goto aE
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	if gm == 0 {
		goto aE
	}
	kq = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, a6, l)
	a = m.M
	ah = kq
aF:
	if ah != 0 {
		goto bY
	}
	hX = 243
	hY = f
	hZ = g
	h0 = h
	h1 = i
	h2 = k
	h3 = j
	h4 = l
	h5 = p
	h6 = q
	goto ax
d:
	hN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hN {
		goto aG
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hO
	if hO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	lw = Fn6689(m)
	a = m.M
	if lw != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	lx = m.G1
	ly = m.G24
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, lx+48057, b+80)
	a = m.M
bZ:
	ck = 0
	if aH == ck {
		dr = ck
		cm = bd
		ds = be
		cn = bf
		dt = ck
		du = bg
		dv = bh
		dw = bi
		dx = bj
		goto bJ
	}
	ed = bd
	ee = be
	ef = bf
	cl = aH
	eg = ck
	eh = ck
	ei = bg
	ej = bh
	ek = bi
	el = bj
	goto au
aH:
	hM = 0
	bd = hG
	be = hM
	ci = hH
	bf = hI
	cj = hJ
	bg = d8
	bh = hM
	bi = hK
	bj = hL
	goto d
aI:
	hG = hB
	hH = hC
	hI = hD
	hJ = hE
	hK = 0
	hL = hF
	goto aH
aJ:
	hB = hx
	hC = hy
	hD = hz
	hE = hA
	hF = 0
	goto aI
aD:
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	f = ga
	g = gb
	h = gc
	i = gd
	k = ge
	j = gf
	l = gg
	p = gh
	q = gi
	goto j
b0:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f2 {
		goto aK
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f3
	if f3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aK:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	V = *(*int32)(unsafe.Add(a, uint32(kf)+112))
	aH = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aH != 0 {
		goto b1
	}
	af = 0
	bd = af
	be = af
	ci = ke + 24961
	bf = af
	cj = af
	bg = af
	bh = af
	bi = af
	bj = af
	goto d
aL:
	em = 0
	en = 241
	goto R
bP:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto b0
	}
	goto aL
aB:
	*(*int32)(unsafe.Add(a, uint32(d7))) = fZ + 1
	b6 = fR
	b7 = fS
	b8 = fT
	b9 = fU
	ca = fV
	cb = fW
	cc = fX
	cd = d7
	ce = fY
	goto aC
b2:
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fI {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fI + 1
b3:
	db = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = fJ + 1
b4:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fK = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < fK {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = fK + 1
b5:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fL {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fL + 1
b6:
	de = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fM = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fM {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fM + 1
b7:
	df = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fN = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fN {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fN + 1
b8:
	dg = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fO = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < fO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = fO + 1
b9:
	dh = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fP = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < fP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = fP + 1
ca:
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741824 <= fQ {
		b6 = dd
		b7 = dc
		b8 = da
		b9 = de
		ca = db
		cb = df
		cc = dg
		cd = d6
		ce = dh
		goto aC
	}
	fR = dd
	fS = dc
	fT = da
	fU = de
	fV = db
	fW = df
	fX = dg
	d7 = d6
	fY = dh
	fZ = fQ
	goto aB
aA:
	if b5 < 10 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 9
	j7 = m.G1
	j8 = m.G24
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+94881, b+48)
	a = m.M
	goto aL
bO:
	fE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fE == 9 {
		goto b2
	}
	b5 = fE
	goto aA
cb:
	d5 = 0
	fF = 241
	if b5 < d5 {
		em = d5
		en = fF
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	fG = m.G1
	if b5 == 1 {
		goto cc
	}
	fH = 24961
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fG + fH
	kb = m.G24
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, fG+48057, b+64)
	a = m.M
	em = d5
	en = fF
	goto R
cc:
	fH = 95378
	goto cd
b1:
	kg = m.G1
	d8 = 0
	v = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if v != 0 {
		goto ce
	}
	f4 = 0
	f5 = kg + 95378
	f6 = 1
cf:
	hx = f4
	hy = f5
	hz = 0
	hA = f6
	goto aJ
cg:
	ki = m.G1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if W != 0 {
		goto ch
	}
	hx = v
	hy = ki + 24961
	hz = y
	hA = 3
	goto aJ
ce:
	kh = m.G1
	y = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if y != 0 {
		goto cg
	}
	f4 = v
	f5 = kh + 24961
	f6 = 2
	goto cf
ch:
	kj = m.G1
	aa = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aa == 0 {
		hB = v
		hC = kj + 24961
		hD = y
		hE = 4
		hF = W
		goto aI
	}
	kk = m.G1
	ag = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ag == 0 {
		hG = v
		hH = kk + 24961
		hI = y
		hJ = 5
		hK = aa
		hL = W
		goto aH
	}
	kl = m.G1
	aI = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aI == 0 {
		bd = v
		be = 0
		ci = kl + 24961
		bf = y
		cj = 6
		bg = d8
		bh = ag
		bi = aa
		bj = W
		goto d
	}
	km = m.G1
	ba = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ba == 0 {
		bd = v
		be = aI
		ci = km + 24961
		bf = y
		cj = 7
		bg = d8
		bh = ag
		bi = aa
		bj = W
		goto d
	}
	kn = m.G1
	cf = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if cf == 0 {
		bd = v
		be = aI
		ci = kn + 24961
		bf = y
		cj = 8
		bg = ba
		bh = ag
		bi = aa
		bj = W
		goto d
	}
	ko = m.T0[V].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	kp = Fn6684(m, ko, 9)
	a = m.M
	if !(0 <= kp) {
		ed = v
		ee = aI
		ef = y
		cl = aH
		eg = cf
		eh = o
		ei = ba
		ej = ag
		ek = aa
		el = W
		goto au
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f7 {
		f = W
		g = y
		h = aH
		i = aa
		k = v
		j = ag
		l = aI
		p = cf
		q = ba
		goto j
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f8
	if f8 != 0 {
		f = W
		g = y
		h = aH
		i = aa
		k = v
		j = ag
		l = aI
		p = cf
		q = ba
		goto j
	}
	f9 = o
	ga = W
	gb = y
	gc = aH
	gd = aa
	ge = v
	gf = ag
	gg = aI
	gh = cf
	gi = ba
	goto aD
aE:
	if gk == 0 {
		goto ci
	}
	kr = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	if kr != 0 {
		ks = Fn6685(m, a6, l)
		a = m.M
		ah = ks
		goto aF
	}
ci:
	kt = Fn6686(m, a6, l)
	a = m.M
	ah = kt
	goto aF
bY:
	ku = m.G1
	gn = 0
	di = m.Env.PyObject_Str(m, ah)
	a = m.M
	if di == gn {
		goto aM
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[47])))
	kw = *(*int32)(unsafe.Add(a, uint32(di)+4))
	kx = m.G20
	if kw == kx {
		s = di
		goto cj
	}
	gp = Fn6687(m, di, kv)
	a = m.M
	if gp == 0 {
		goto aM
	}
	s = gp
cj:
	gq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gq {
		goto aN
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gr
	if gr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	gs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+87)))
	if ky&1 == 0 {
		goto ck
	}
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		aJ = g
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gt + 1
	aJ = g
U:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[48])))
	t = m.Env.PyObject_Format(m, aJ, kG)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gy {
		goto aO
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gz
	if gz != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	if t == 0 {
		goto aP
	}
	gA = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+52))
	gC = *(*int32)(unsafe.Add(a, uint32(gA)+56))
	if gC == 0 {
		goto aQ
	}
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	if gD == 0 {
		goto aQ
	}
	kH = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, a7, k)
	a = m.M
	ai = kH
aR:
	bb = 243
	bc = 0
	if ai != 0 {
		goto cl
	}
	dk = 0
	A = s
	B = t
	C = d
	D = dk
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = dk
	R = dk
	S = dk
	T = bc
	U = bb
	goto a
aM:
	ch = 0
	A = ch
	B = ah
	C = d
	D = ch
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = ch
	R = ch
	S = ch
	T = gn
	U = 243
	goto a
aQ:
	if gB == 0 {
		goto aS
	}
	kI = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	if kI == 0 {
		goto aS
	}
	kJ = Fn6685(m, a7, k)
	a = m.M
	ai = kJ
	goto aR
aP:
	bz = s
	bA = d
	bB = n
	bC = c
	bD = f
	bE = g
	bF = h
	bG = i
	bH = k
	bI = j
	bJ = l
	bK = p
	bL = q
	bM = 0
	bN = 243
	goto z
ck:
	gu = *(*int32)(unsafe.Add(a, uint32(gs)+48))
	if gu == 0 {
		goto V
	}
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+64))
	if gv == 0 {
		goto V
	}
	dj = m.T0[gv].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dj == 0 {
		goto V
	}
	kz = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	kA = m.G34
	if kz == kA {
		aJ = dj
		goto U
	}
	gw = Fn6680(m, dj)
	a = m.M
	if gw != 0 {
		aJ = gw
		goto U
	}
	goto aP
V:
	gx = 243
	d9 = 0
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB != d9 {
		bz = s
		bA = d
		bB = n
		bC = c
		bD = f
		bE = g
		bF = h
		bG = i
		bH = k
		bI = j
		bJ = l
		bK = p
		bL = q
		bM = d9
		bN = gx
		goto z
	}
	kC = m.G1
	kD = m.G10
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	m.Env.PyErr_SetString(m, kE, kC+64035)
	a = m.M
	bz = s
	bA = d
	bB = n
	bC = c
	bD = f
	bE = g
	bF = h
	bG = i
	bH = k
	bI = j
	bJ = l
	bK = p
	bL = q
	bM = d9
	bN = gx
	goto z
aS:
	kK = Fn6686(m, a7, k)
	a = m.M
	ai = kK
	goto aR
cl:
	cg = m.Env.PyObject_Str(m, ai)
	a = m.M
	if cg == 0 {
		goto aT
	}
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[49])))
	w = m.Env.PyObject_Format(m, cg, kM)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gE {
		goto aU
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gF
	if gF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aU:
	if w == 0 {
		goto aT
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gG {
		goto aV
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gH
	if gH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	gI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+87)))
	if kN&1 == 0 {
		goto cm
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gJ {
		aK = h
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gJ + 1
	aK = h
W:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[50])))
	z = m.Env.PyObject_Format(m, aK, kV)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gN {
		goto aW
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gO
	if gO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aW:
	if z == 0 {
		goto k
	}
	gP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+87)))
	if kW&1 == 0 {
		goto cn
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gQ {
		aL = f
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gQ + 1
	aL = f
X:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[48])))
	X = m.Env.PyObject_Format(m, aL, k4)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gU {
		goto aX
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gV
	if gV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aX:
	if X == 0 {
		goto l
	}
	gW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+87)))
	if k5&1 == 0 {
		goto co
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		aM = i
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gX + 1
	aM = i
Y:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[48])))
	ab = m.Env.PyObject_Format(m, aM, ld)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g2 {
		goto aY
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g3
	if g3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aY:
	if ab == 0 {
		goto m
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+87)))
	if le&1 == 0 {
		goto cp
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		aN = j
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = g5 + 1
	aN = j
Z:
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[48])))
	aj = m.Env.PyObject_Format(m, aN, lm)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g9 {
		goto aZ
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ha
	if ha != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aZ:
	if aj == 0 {
		goto n
	}
	dp = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ln
	eb = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eb
	hb = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hb
	lo = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lo
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	hc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	hd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	he = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	hf = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	hg = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	hh = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	lp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(X)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aO = 25
	aP = 31
	aQ = 2
	aR = 7
	hi = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dq = Fn6688(m, b+112, 14, lp+lq+lr+ls+lt+lu+lv+11, hd<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hd)>>(uint(aQ)%32))&aR|(hc<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hc)>>(uint(aQ)%32))&aR)|(he<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(he)>>(uint(aQ)%32))&aR)|(hf<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hf)>>(uint(aQ)%32))&aR)|(hg<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hg)>>(uint(aQ)%32))&aR)|(hh<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hh)>>(uint(aQ)%32))&aR)|(hi<<(uint(aO)%32)>>(uint(aP)%32)+int32(uint32(hi)>>(uint(aQ)%32))&aR))
	a = m.M
	if dq != 0 {
		goto cq
	}
	A = s
	B = t
	C = d
	D = w
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = z
	R = X
	S = ab
	T = aj
	U = 242
	goto a
aT:
	ec = 0
	A = s
	B = t
	C = d
	D = ec
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = ai
	R = ec
	S = ec
	T = bc
	U = bb
	goto a
cq:
	hj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hj {
		goto a0
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hk
	if hk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a0:
	hl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hl {
		goto a1
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hm
	if hm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a1:
	hn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hn {
		goto a2
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ho
	if ho != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	hp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hp {
		goto a3
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hq
	if hq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a3:
	hr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hr {
		goto a4
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hs
	if hs != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	ht = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ht {
		goto a5
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hu
	if hu != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a5:
	hv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if hv <= 1073741823 {
		goto cr
	}
	ar = d
	as = dq
	at = n
	au = c
	av = f
	aw = g
	ax = h
	ay = i
	az = k
	aA = j
	aB = l
	aC = p
	aD = q
	goto c
n:
	A = s
	B = t
	C = d
	D = w
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = z
	R = X
	S = ab
	T = bc
	U = bb
	goto a
cp:
	g6 = *(*int32)(unsafe.Add(a, uint32(g4)+48))
	if g6 == 0 {
		goto aa
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+64))
	if g7 == 0 {
		goto aa
	}
	do = m.T0[g7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if do == 0 {
		goto aa
	}
	lf = *(*int32)(unsafe.Add(a, uint32(do)+4))
	lg = m.G34
	if lf == lg {
		aN = do
		goto Z
	}
	g8 = Fn6680(m, do)
	a = m.M
	if g8 != 0 {
		aN = g8
		goto Z
	}
	goto n
m:
	A = s
	B = t
	C = d
	D = w
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = z
	R = X
	S = 0
	T = bc
	U = bb
	goto a
co:
	gZ = *(*int32)(unsafe.Add(a, uint32(gW)+48))
	if gZ == 0 {
		goto ab
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+64))
	if g0 == 0 {
		goto ab
	}
	dn = m.T0[g0].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dn == 0 {
		goto ab
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	k7 = m.G34
	if k6 == k7 {
		aM = dn
		goto Y
	}
	g1 = Fn6680(m, dn)
	a = m.M
	if g1 != 0 {
		aM = g1
		goto Y
	}
	goto m
l:
	gY = 0
	A = s
	B = t
	C = d
	D = w
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = z
	R = gY
	S = gY
	T = bc
	U = bb
	goto a
cn:
	gR = *(*int32)(unsafe.Add(a, uint32(gP)+48))
	if gR == 0 {
		goto ac
	}
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+64))
	if gS == 0 {
		goto ac
	}
	dm = m.T0[gS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if dm == 0 {
		goto ac
	}
	kX = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	kY = m.G34
	if kX == kY {
		aL = dm
		goto X
	}
	gT = Fn6680(m, dm)
	a = m.M
	if gT != 0 {
		aL = gT
		goto X
	}
	goto l
k:
	ea = 0
	A = s
	B = t
	C = d
	D = w
	E = n
	F = c
	G = f
	H = g
	I = h
	J = i
	K = k
	L = j
	N = l
	O = p
	P = q
	Q = ea
	R = ea
	S = ea
	T = bc
	U = bb
	goto a
cm:
	gK = *(*int32)(unsafe.Add(a, uint32(gI)+48))
	if gK == 0 {
		goto ad
	}
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if gL == 0 {
		goto ad
	}
	dl = m.T0[gL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dl == 0 {
		goto ad
	}
	kO = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	kP = m.G34
	if kO == kP {
		aK = dl
		goto W
	}
	gM = Fn6680(m, dl)
	a = m.M
	if gM != 0 {
		aK = gM
		goto W
	}
	goto k
ad:
	kQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kQ != 0 {
		goto k
	}
	kR = m.G1
	kS = m.G10
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	m.Env.PyErr_SetString(m, kT, kR+64035)
	a = m.M
	goto k
ac:
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		goto l
	}
	k0 = m.G1
	k1 = m.G10
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	m.Env.PyErr_SetString(m, k2, k0+64035)
	a = m.M
	goto l
ab:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 != 0 {
		goto m
	}
	k9 = m.G1
	la = m.G10
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	m.Env.PyErr_SetString(m, lb, k9+64035)
	a = m.M
	goto m
aa:
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh != 0 {
		goto n
	}
	li = m.G1
	lj = m.G10
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	m.Env.PyErr_SetString(m, lk, li+64035)
	a = m.M
	goto n
cr:
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hw
	if hw != 0 {
		ar = d
		as = dq
		at = n
		au = c
		av = f
		aw = g
		ax = h
		ay = i
		az = k
		aA = j
		aB = l
		aC = p
		aD = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ar = d
	as = dq
	at = n
	au = c
	av = f
	aw = g
	ax = h
	ay = i
	az = k
	aA = j
	aB = l
	aC = p
	aD = q
	goto c
aw:
	ak = 0
	bk = dr
	bl = d
	am = ds
	bm = n
	bn = c
	bo = ak
	bp = ak
	bq = ak
	br = ak
	bs = ak
	bt = ak
	bu = ak
	bv = ak
	bw = hT
	bx = dt
	an = du
	ao = dv
	ap = dw
	aq = dx
	by = 241
	goto h
}
func Fn6704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dl, b, a6, dm, ag, a7, aH, a8, aI, a9, dn, do, aJ, ba, aK, bb int32
	var ah, dp, dq, dr, ds, dt, bc, aL, aM, bd, du, be, bf, aN, B, C int32
	var dv, dw, dx, dy, bg, dz, ai, aO, t, aP, aj, dA, j, bh, bi, dB int32
	var P, bj, ak, o, p, dC, dD, aQ, bk, dE, l, aR, bl, dF, d, bm int32
	var bn, bo, bp, bq, br, dG, dH, c, bs, bt, aS, bu, bv, dI, bw, dJ int32
	var bx, dK, dL, u, by, aT, bz, bA, bB, al, Q, dM, dN, n, dO, am int32
	var dP, dQ, dR, bC, D, dS, dT, R, bD, bE, dU, dV, E, S, bF, bG int32
	var aU, aV, bH, bI, v, an, T, ao, F, bJ, bK, bL, bM, ap, bN, bO int32
	var bP, dW, aW, dX, U, bQ, bR, dY, dZ, d0, bS, q, d1, d2, aX, aY int32
	var bT, bU, bV, bW, G, V, bX, bY, d3, bZ, b0, b1, b2, b3, W, r int32
	var d4, d5, d6, d7, b4, b5, b6, b7, d8, b8, d9, ea, eb, b9, ca, aq int32
	var cb, ec, cc, ed, cd, ce, cf, cg, ch, ci, cj, ee, ef, eg, ck, cl int32
	var cm, cn, co, aZ, eh, ei, k, ej, X, ek, el, em, a0, cp, en, w int32
	var eo, ar, ep, eq, er, cq, s, cr, es, et, cs, eu, ev, ct, cu, cv int32
	var cw, cx, Y, cy, cz, cA, cB, cC, ew, ex, Z, aa, cD, cE, a1, a2 int32
	var cF, cG, x, as, ab, at, H, cH, cI, cJ, cK, au, cL, cM, cN, cO int32
	var cP, cQ, I, J, K, cR, cS, cT, e, f, g, h, i, cU, cV, av int32
	var aw, ax, ay, az, aA, cW, cX, a3, ac, a4, cY, ad, aB, cZ, c0, c1 int32
	var c2, c3, c4, c5, a5, L, N, O, c6, c7, y, z, A, c8, c9, da int32
	var db, aC, dc, dd, aD, de, df, ae, aE, ey, ez, eA, aF, dg, dh, aG int32
	var di, dj, dk, af int32
	var eB int64
	_, _ = dr, eA
	dl = m.G0
	b = dl - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a6 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dm
	eB = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eB
	if l3 == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto d
	}
	if ag == 0 {
		goto y
	}
	a7 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto z
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 53651
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 24961
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ah+94797, b)
	a = m.M
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
h:
	dk = m.G1
	Fn6578(m, dk+53571, 335, dk+2443)
	a = m.M
	af = 0
f:
	m.G0 = b + 112
	return af
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aF == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 53651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 24961
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, aE+94797, b+32)
	a = m.M
	goto d
ac:
	ae = B + 2
	goto c
ad:
	ae = B + 3
	goto c
g:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto ae
	}
	aP = 0
	av = aO
	aw = aP
	ax = aP
	ay = 336
	az = aP
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cW {
		goto j
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cX
	if cX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	a3 = av
	ac = aw
	a4 = ax
	cY = ay
	ad = az
af:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aB == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	if ad == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	if ac == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c3 {
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c4
	if c4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	c5 = m.G1
	Fn6578(m, c5+53571, cY, c5+2443)
	a = m.M
	a5 = 0
	if t == a5 {
		y = a3
		z = a5
		A = a4
		goto n
	}
	L = a3
	N = a5
	O = a4
o:
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c6 {
		y = L
		z = N
		A = O
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	if c7 != 0 {
		y = L
		z = N
		A = O
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	y = L
	z = N
	A = O
n:
	if y == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c8 {
		goto p
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c9
	if c9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < da {
		goto q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = db
	if db != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC == 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dc {
		goto r
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dd
	if dd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == 0 {
		af = z
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < de {
		af = z
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		af = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	af = z
	goto f
A:
	bc = (2 - l2) & 3
	if bc == 0 {
		aN = l2
		goto ag
	}
	aL = l2
	aM = b + 64 + l2<<2
	bd = bc
ah:
	du = *(*int32)(unsafe.Add(a, uint32(aM)))
	if du == 0 {
		ae = aL
		goto c
	}
	be = aL + 1
	bf = bd + -1
	if bf != 0 {
		aL = be
		aM = aM + 4
		bd = bf
		goto ah
	}
	aN = be
ag:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = aN
	C = b + 64 + aN<<2
ai:
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	if dv == 0 {
		ae = B
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dw != 0 {
		goto aj
	}
	ae = B + 1
	goto c
Z:
	ds = m.G1
	dt = Fn6669(m, l3, a7, b+80, b+64, l2, ag, ds+53651)
	a = m.M
	if dt < 0 {
		goto d
	}
	goto A
y:
	if l2 != 2 {
		goto ab
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ba {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ba + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bb + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	goto g
z:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a9 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a9 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	dn = m.G1
	do = Fn6669(m, l3, a7, b+80, b+64, l2, ag, dn+53651)
	a = m.M
	if do < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto A
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a8 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	goto z
aj:
	dx = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dx == 0 {
		goto ac
	}
	dy = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dy == 0 {
		goto ad
	}
	bg = B + 4
	if bg != 2 {
		B = bg
		C = C + 16
		goto ai
	}
	goto g
ae:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	dA = m.G9
	j = Fn6570(m, dA, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	if j == 0 {
		bh = m.G1
		Fn6578(m, bh+53571, 337, bh+2443)
		a = m.M
		bi = 0
		L = aj
		N = bi
		O = bi
		goto o
	}
	dB = m.Env.PyDict_Size(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	if P == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bj = b + 84
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	o = ak
	p = ak
ao:
	dC = m.Env.PyDict_Size(m, j)
	a = m.M
	if dB != dC {
		goto ap
	}
	dD = m.Env.PyDict_Next(m, j, b+108, b+80, b+72)
	a = m.M
	if dD == 0 {
		goto aq
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		l = aQ
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
	dE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = dE
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		d = aR
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
	dF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = dF
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	if o == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bq + 1
at:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	c = m.Env.PyObject_VectorcallMethod(m, dH, b+80, int32(-2147483647), br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	if c != 0 {
		goto au
	}
	e = l
	f = aS
	g = d
	h = 338
	i = 0
a:
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		av = e
		aw = f
		ax = g
		ay = h
		az = i
		goto i
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		av = e
		aw = f
		ax = g
		ay = h
		az = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	av = e
	aw = f
	ax = g
	ay = h
	az = i
	goto i
C:
	cT = 0
	e = c
	f = cT
	g = d
	h = cS
	i = cT
	goto a
D:
	e = c
	f = aT
	g = d
	h = 341
	i = 0
	goto a
b:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = cR
	e = c
	f = cR
	g = d
	h = J
	i = K
	goto a
E:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	I = b + 104
	J = cQ
	K = 0
	goto b
F:
	eo = m.G1
	ar = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ar != 0 {
		goto av
	}
	e = c
	f = W
	g = d
	h = 343
	i = k
	goto a
aw:
	e = c
	f = cp
	g = d
	h = 344
	i = 0
	goto a
G:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cm {
		goto H
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = co
	if cl == co {
		goto ax
	}
	aZ = 342
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[58])))
	k = Fn6568(m, ei)
	a = m.M
	if k != 0 {
		goto ay
	}
	e = c
	f = W
	g = d
	h = aZ
	i = 0
	goto a
ap:
	ee = m.G1
	ef = m.G6
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetString(m, eg, ee+42663)
	a = m.M
	ck = 0
	e = o
	f = ck
	g = p
	h = 337
	i = ck
	goto a
az:
	ci = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	cj = 340
	if ci != 0 {
		I = bN
		J = cj
		K = ap
		goto b
	}
	cP = F
	cQ = cj
	goto E
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		goto I
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b7
	if b7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	d8 = m.G9
	b8 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < b8 {
		goto aA
	}
	d9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(d9))) = b8 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[59])))
	b9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = 0
	aq = m.Env.PyObject_VectorcallMethod(m, eb, b+80, int32(-2147483645), ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < cb {
		goto J
	}
	ec = m.G9
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = cc
	if cc != 0 {
		goto J
	}
	ed = m.G9
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aq != 0 {
		goto aB
	}
	a3 = o
	ac = ca
	a4 = p
	cY = 345
	ad = 0
	goto af
au:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dI = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[60])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bx == 0 {
		goto aC
	}
	dK = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, ai, bw)
	a = m.M
	u = dK
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	by = 339
	if u != 0 {
		goto aE
	}
	e = c
	f = aS
	g = d
	h = by
	i = 0
	goto a
aC:
	dL = m.Env.PyObject_GetAttr(m, ai, bw)
	a = m.M
	u = dL
	goto aD
aE:
	aT = 0
	bz = m.Env.PySequence_Contains(m, u, c)
	a = m.M
	if !(aT <= bz) {
		e = c
		f = aT
		g = d
		h = by
		i = 0
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bz != 0 {
		goto aF
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	Q = 340
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[58])))
	n = Fn6568(m, dN)
	a = m.M
	if n != 0 {
		goto aG
	}
	e = c
	f = al
	g = d
	h = Q
	i = 0
	goto a
aF:
	bP = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[61])))
	aW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[62])))
	dX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aW, dX)
	a = m.M
	if U == 0 {
		goto aH
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		q = U
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ + 1
	q = U
M:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d2 = m.G21
	if d1 == d2 {
		goto aI
	}
	G = 0
	V = q
	bX = -2147483646
	bY = bj
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	d3 = Fn6570(m, V, bY, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d3
	if G == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
N:
	b3 = 341
	W = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r != 0 {
		goto aK
	}
	e = c
	f = W
	g = d
	h = b3
	i = 0
	goto a
aG:
	dO = m.G1
	am = m.Env.PyObject_Repr(m, c)
	a = m.M
	if am == 0 {
		e = c
		f = al
		g = d
		h = Q
		i = n
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[47])))
	dQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dR = m.G20
	if dQ == dR {
		D = am
		goto aL
	}
	bC = Fn6687(m, am, dP)
	a = m.M
	if bC == 0 {
		e = c
		f = al
		g = d
		h = Q
		i = n
		goto a
	}
	D = bC
aL:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[63])))
	R = m.Env.PyUnicode_Concat(m, dT, D)
	a = m.M
	if R == 0 {
		e = c
		f = D
		g = d
		h = Q
		i = n
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	dU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dV = m.G21
	if dU == dV {
		goto aM
	}
	v = n
	an = -2147483647
	T = 0
	ao = bj
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	F = Fn6570(m, v, ao, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	Fn6552(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if F == 0 {
		cS = Q
		goto C
	}
	ap = 0
	Fn6609(m, F, ap, ap)
	a = m.M
	bN = b + 104
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if bO <= 1073741823 {
		goto az
	}
	I = bN
	J = 340
	K = ap
	goto b
aM:
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bF + 1
aN:
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bG + 1
aO:
	aU = 2
	aV = b + 80
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		v = S
		an = aU
		T = E
		ao = aV
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		v = S
		an = aU
		T = E
		ao = aV
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = S
	an = aU
	T = E
	ao = aV
	goto w
aH:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aP
	}
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bR, dZ)
	a = m.M
	if d0 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bS = Fn6571(m, aW)
	a = m.M
	if bS == 0 {
		goto D
	}
	q = bS
	goto M
aI:
	aX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bT + 1
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bU + 1
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	G = aY
	V = aX
	bX = 3
	bY = b + 80
	goto aJ
aK:
	d4 = m.G12
	if r == d4 {
		goto S
	}
	d5 = m.G11
	if r == d5 {
		goto S
	}
	d6 = m.G5
	if r != d6 {
		goto aS
	}
S:
	d7 = m.G12
	cl = base.B2i32(r == d7)
	goto G
aS:
	b4 = 0
	b5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if b4 <= b5 {
		cl = b5
		goto G
	}
	e = c
	f = 0
	g = d
	h = b3
	i = b4
	goto a
aB:
	cd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		L = o
		N = cf
		O = p
		goto o
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	L = o
	N = ch
	O = p
	goto o
ax:
	cp = 0
	en = m.Env.PyDict_SetItem(m, t, c, d)
	a = m.M
	if cp <= en {
		o = c
		p = d
		goto ao
	}
	goto aw
ay:
	ej = m.G1
	X = m.Env.PyObject_Repr(m, c)
	a = m.M
	if X == 0 {
		I = b + 100
		J = 343
		K = k
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[47])))
	el = *(*int32)(unsafe.Add(a, uint32(X)+4))
	em = m.G20
	if el == em {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
		w = X
		goto F
	}
	a0 = Fn6687(m, X, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	if a0 != 0 {
		w = a0
		goto F
	}
	e = c
	f = W
	g = d
	h = 343
	i = k
	goto a
av:
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[47])))
	eq = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	er = m.G20
	if eq == er {
		s = ar
		goto U
	}
	cq = Fn6687(m, ar, ep)
	a = m.M
	if cq != 0 {
		s = cq
		goto U
	}
	e = c
	f = W
	g = d
	h = 343
	i = k
	goto a
U:
	cr = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = es
	et = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	cs = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	eu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cu = 25
	cv = 31
	cw = 2
	cx = 7
	Y = Fn6688(m, b+80, 4, eu+ev+47, ct<<(uint(cu)%32)>>(uint(cv)%32)+int32(uint32(ct)>>(uint(cw)%32))&cx|(cs<<(uint(cu)%32)>>(uint(cv)%32)+int32(uint32(cs)>>(uint(cw)%32))&cx))
	a = m.M
	if Y == 0 {
		e = c
		f = s
		g = d
		h = aZ
		i = k
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto V
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cz
	if cz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto W
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	ew = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ex = m.G21
	if ew == ex {
		goto aT
	}
	x = k
	as = -2147483647
	ab = cA
	at = b + 76
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	H = Fn6570(m, x, at, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	Fn6552(m, ab)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto X
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cJ {
		goto Y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cK
	if cK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if H == 0 {
		cS = aZ
		goto C
	}
	au = 0
	Fn6609(m, H, au, au)
	a = m.M
	cL = b + 104
	cM = *(*int32)(unsafe.Add(a, uint32(H)))
	if cM <= 1073741823 {
		goto aU
	}
	I = cL
	J = 342
	K = au
	goto b
aT:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cD {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD + 1
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE + 1
aW:
	a1 = 2
	a2 = b + 72
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		x = Z
		as = a1
		ab = aa
		at = a2
		goto x
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		x = Z
		as = a1
		ab = aa
		at = a2
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	x = Z
	as = a1
	ab = aa
	at = a2
	goto x
aU:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cN
	cO = 342
	if cN != 0 {
		I = cL
		J = cO
		K = au
		goto b
	}
	cP = H
	cQ = cO
	goto E
}
func Fn8999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cd, gV, b, gW, bi, bj, ce, gX, gY, J, bk, cf, bl, cg, K, gZ int32
	var ch, ci, g0, g1, g2, cj, ck, bm, cl, bn, aK, af, L, aL, cm, g3 int32
	var bo, g4, ag, cn, co, g5, g6, g7, cp, v, g8, cq, g9, cr, ha, hb int32
	var w, cs, ct, hc, cu, hd, cv, he, hf, l, cw, cx, hg, hh, hi, hj int32
	var cy, cz, cA, cB, cC, bp, hk, hl, j, cD, cE, hm, bq, hn, ah, cF int32
	var cG, ho, hp, hq, cH, N, br, hr, hs, ht, aM, cI, cJ, cK, cL, cM int32
	var cN, c, cO, hu, bs, hv, ai, cP, cQ, hw, hx, hy, cR, x, hz, cS int32
	var hA, cT, hB, hC, y, cU, cV, hD, cW, hE, cX, hF, hG, n, bt, cY int32
	var cZ, hH, hI, hJ, hK, c0, c1, c2, c3, c4, hL, bu, c5, hM, hN, hO int32
	var hP, hQ, hR, c6, c7, c8, hS, c9, hT, bv, hU, aj, da, db, hV, hW int32
	var hX, dc, z, hY, hZ, bw, bx, dd, de, df, dg, ak, dh, O, di, dj int32
	var dk, dl, dm, dn, do, dp, h0, by, h1, al, dq, dr, h2, h3, h4, ds int32
	var o, dt, h5, bz, h6, am, du, dv, h7, h8, h9, dw, P, ia, ib, bA int32
	var bB, dx, dy, dz, dA, an, dB, Q, dC, i, dD, dE, dF, dG, dH, dI int32
	var aN, A, ic, bC, H, id, dJ, bD, dK, bE, dL, ie, dM, dN, ig, bF int32
	var ih, ao, dO, dP, ii, ij, ik, dQ, k, dR, il, bG, im, ap, dS, dT int32
	var in, io, ip, dU, R, iq, ir, bH, bI, dV, dW, dX, dY, aq, S, dZ int32
	var d0, is, it, aO, d1, d2, d3, d4, d5, d6, d7, d8, aP, d9, ea, eb int32
	var aQ, ec, ed, ee, aR, ef, eg, eh, ei, F, ej, ar, ek, as, el, q int32
	var g, em, iu, bJ, iv, at, en, eo, iw, ix, iy, ep, h, iz, iA, iB int32
	var iC, eq, iD, er, bK, es, bL, bM, et, eu, bN, ev, iE, au, ew, bO int32
	var bP, ex, iF, ey, bQ, T, iG, iH, iI, aS, bR, ez, bS, eA, iJ, eB int32
	var bT, eC, iK, eD, av, bU, iL, aT, eE, eF, iM, iN, aU, eG, eH, eI int32
	var eJ, eK, eL, bV, aV, eM, eN, eO, eP, aW, iO, aX, aY, eQ, eR, eS int32
	var eT, eU, eV, eW, iP, bW, iQ, aw, eX, eY, iR, iS, iT, eZ, B, iU int32
	var iV, ax, ay, e0, e1, bX, bY, e2, e3, G, I, aZ, a0, e4, a1, e5 int32
	var e6, e7, e8, e9, iW, bZ, iX, az, fa, fb, iY, iZ, i0, fc, r, fd int32
	var i1, b0, i2, aA, fe, ff, i3, i4, i5, fg, U, i6, i7, b1, b2, fh int32
	var fi, fj, fk, aB, V, fl, fm, a2, fn, fo, fp, fq, fr, fs, ft, fu int32
	var b3, fv, fw, fx, fy, i8, i9, ja, aC, aD, fz, aE, W, a3, fA, fB int32
	var fC, fD, fE, fF, fG, C, b4, jb, fH, fI, b5, fJ, aF, fK, b6, fL int32
	var D, E, b7, fM, jc, b8, jd, aG, fN, fO, je, jf, jg, fP, p, fQ int32
	var jh, b9, ji, aH, fR, fS, jj, jk, jl, fT, X, jm, jn, ca, cb, fU int32
	var fV, fW, fX, aI, Y, fY, fZ, a4, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, a5, f9, ga, gb, gc, gd, ge, Z, a6, a7, jo, jp, a8, gf, gg int32
	var gh, gi, gj, gk, cc, aa, gl, a9, gm, gn, gp, gq, gr, gs, ba, gt int32
	var gu, gv, bb, gw, gx, gy, bc, gz, gA, gB, bd, gC, gD, ab, be, bf int32
	var gE, gF, gG, bg, gH, gI, gJ, ac, ad, ae, gK, gL, gM, d, e, f int32
	var gN, s, t, u, gO, gP, gQ, gR, bh, gS, gT, gU, aJ int32
	var jq int64
	_, _, _ = g2, iN, jp
	cd = 0
	gV = m.G0
	b = gV - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cd
	gW = m.G1
	jq = *(*int64)(unsafe.Add(a, uint32(gW)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jq
	if l3 == cd {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi <= -1 {
		goto d
	}
	if bi == 0 {
		goto ad
	}
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 50732
	gZ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gZ
	if -1 < l2 {
		goto bg
	}
	ch = K + 7675
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	if -1 < l2 {
		goto bi
	}
	ci = K + 24961
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ci
	g0 = m.G10
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_Format(m, g1, K+94797, b)
	a = m.M
d:
	gU = m.G1
	Fn8838(m, gU+50725, 651, gU+3178)
	a = m.M
	aJ = 0
h:
	m.G0 = b + 64
	return aJ
af:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	cm = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[66])))
	bo = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[67])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bo, g4)
	a = m.M
	if ag == aL {
		goto bk
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		v = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cn + 1
	v = ag
ag:
	g8 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[68])))
	g9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if cr == 0 {
		goto bl
	}
	ha = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, v, cq)
	a = m.M
	w = ha
bm:
	if w != 0 {
		goto bn
	}
	ac = v
	ad = 0
	ae = 655
k:
	gK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gK <= 1073741823 {
		goto bo
	}
	d = ad
	e = 0
	f = ae
a:
	gN = m.G1
	Fn8838(m, gN+50725, f, gN+3178)
	a = m.M
	s = 0
	t = d
	u = e
b:
	if t == 0 {
		goto l
	}
	gO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gO {
		goto l
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gP
	if gP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gQ {
		goto m
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gR
	if gR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bh == 0 {
		aJ = s
		goto h
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gS {
		aJ = s
		goto h
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gT
	if gT != 0 {
		aJ = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aJ = s
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	L = af
	goto af
n:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bn + 1
	af = aK
	goto i
bp:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= cl {
		af = bm
		goto i
	}
	bn = cl
	aK = bm
	goto n
bq:
	if J == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
ad:
	switch l2 {
	case 0:
		goto br
	case 1:
		goto bp
	default:
		goto bf
	}
ae:
	gX = m.G1
	gY = Fn8934(m, l3, l1+l2<<2, b+32, b+28, l2, bi, gX+50732)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gY < 0 {
		goto bq
	}
	if J != 0 {
		L = J
		goto af
	}
	bk = m.G12
	cf = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cf < 1073741824 {
		bn = cf
		aK = bk
		goto n
	}
	af = bk
	goto i
be:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ce {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ce + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	goto ae
br:
	bl = m.G12
	cg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cg < 1073741824 {
		bn = cg
		aK = bl
		goto n
	}
	af = bl
	goto i
bg:
	ch = K + 7248
	goto bh
bi:
	ci = K + 95378
	goto bj
ah:
	gM = 0
	d = gM
	e = gM
	f = 655
	goto a
bk:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bt
	}
	g5 = m.G15
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, co, g6)
	a = m.M
	if g7 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cp = Fn8858(m, bo)
	a = m.M
	if cp == 0 {
		goto ah
	}
	v = cp
	goto ag
bl:
	hb = m.Env.PyObject_GetAttr(m, v, cq)
	a = m.M
	w = hb
	goto bm
bn:
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	hc = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[69])))
	hd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if cv == 0 {
		goto bu
	}
	he = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, w, cu)
	a = m.M
	l = he
bv:
	if l != 0 {
		goto bw
	}
	gG = 0
	bg = w
	gH = 655
bx:
	gI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gI {
		goto aj
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gJ
	if gJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aj:
	d = gG
	e = 0
	f = gH
	goto a
bu:
	hf = m.Env.PyObject_GetAttr(m, w, cu)
	a = m.M
	l = hf
	goto bv
bw:
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cw {
		goto ak
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cx
	if cx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	hg = m.G12
	if l == hg {
		goto al
	}
	hh = m.G11
	if l == hh {
		goto al
	}
	hi = m.G5
	if l != hi {
		goto by
	}
al:
	hj = m.G12
	cA = base.B2i32(l == hj)
bz:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto am
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	if cA != 0 {
		goto bA
	}
	c = 0
o:
	cO = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[66])))
	bs = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[67])))
	hv = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bs, hv)
	a = m.M
	if ai == 0 {
		goto bB
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cP {
		x = ai
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP + 1
	x = ai
an:
	hz = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[68])))
	hA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if cT == 0 {
		goto bC
	}
	hB = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, x, cS)
	a = m.M
	y = hB
bD:
	if y != 0 {
		goto bE
	}
	ac = x
	ad = c
	ae = 661
	goto k
by:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cy <= cz {
		cA = cz
		goto bz
	}
	ac = l
	ad = cy
	ae = 655
	goto k
ao:
	gG = j
	bg = j
	gH = 660
	goto bx
bA:
	bp = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[70])))
	j = Fn8831(m, hl, bp, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	if j == 0 {
		d = 0
		e = bp
		f = 656
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cD + 1
bF:
	cE = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[66])))
	bq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[71])))
	hn = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bq, hn)
	a = m.M
	if ah == 0 {
		goto bG
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		N = ah
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF + 1
	N = ah
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	br = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	aM = m.Env.PyObject_VectorcallMethod(m, ht, b+32, int32(-2147483644), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto aq
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		goto ar
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cL
	if cL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	if aM != 0 {
		goto bH
	}
	d = j
	e = 0
	f = 657
	goto a
bG:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bI
	}
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cG, hp)
	a = m.M
	if hq == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cH = Fn8858(m, bq)
	a = m.M
	if cH == 0 {
		goto ao
	}
	N = cH
	goto ap
bH:
	cM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cM {
		c = j
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cN
	if cN != 0 {
		c = j
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	c = j
	goto o
as:
	d = c
	e = 0
	f = 661
	goto a
bB:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bJ
	}
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, cQ, hx)
	a = m.M
	if hy == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	cR = Fn8858(m, bs)
	a = m.M
	if cR == 0 {
		goto as
	}
	x = cR
	goto an
bC:
	hC = m.Env.PyObject_GetAttr(m, x, cS)
	a = m.M
	y = hC
	goto bD
bE:
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	hD = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[75])))
	hE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cX == 0 {
		goto bK
	}
	hF = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, y, cW)
	a = m.M
	n = hF
bL:
	bt = 0
	if n != 0 {
		goto bM
	}
	ab = y
	be = 661
	bf = bt
p:
	gE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gE {
		goto au
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gF
	if gF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	d = c
	e = bf
	f = be
	goto a
bK:
	hG = m.Env.PyObject_GetAttr(m, y, cW)
	a = m.M
	n = hG
	goto bL
bM:
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	hH = m.G12
	if n == hH {
		goto aw
	}
	hI = m.G11
	if n == hI {
		goto aw
	}
	hJ = m.G5
	if n != hJ {
		goto bN
	}
aw:
	hK = m.G12
	c1 = base.B2i32(n == hK)
bO:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto ax
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	if c1 == 0 {
		goto bP
	}
	c4 = 0
	hL = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[76])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c5 {
		s = bu
		t = c
		u = c4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = c5 + 1
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[76])))
	s = hN
	t = c
	u = c4
	goto b
bN:
	c0 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= c0 {
		c1 = c0
		goto bO
	}
	ac = n
	ad = c
	ae = 661
	goto k
bP:
	hO = m.G12
	if L == hO {
		goto ay
	}
	hP = m.G11
	if L == hP {
		goto ay
	}
	hQ = m.G5
	if L != hQ {
		goto bQ
	}
ay:
	hR = m.G12
	c8 = base.B2i32(L == hR)
bR:
	hS = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[66])))
	if c8 != 0 {
		goto bS
	}
	hT = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[77])))
	hU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, c9, bv, hU)
	a = m.M
	if aj == 0 {
		goto bT
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		z = aj
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = da + 1
	z = aj
az:
	hY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hZ = m.G21
	if hY == hZ {
		goto bU
	}
	ak = z
	dh = b + 36
	O = 0
	di = -2147483648
bV:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	dk = Fn8842(m, ak, dh, di)
	a = m.M
	if O == dj {
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dl {
		goto q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dm
	if dm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	dn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dn {
		goto aA
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = do
	if do != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aA:
	dp = 0
	if dk != 0 {
		s = dk
		t = c
		u = dp
		goto b
	}
	d = c
	e = dp
	f = 665
	goto a
bQ:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto bR
	}
	d = c
	e = c6
	f = 664
	goto a
aB:
	d = c
	e = 0
	f = 665
	goto a
bS:
	h0 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[78])))
	h1 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, c9, by, h1)
	a = m.M
	if al == 0 {
		goto bW
	}
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dq {
		o = al
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dq + 1
	o = al
aC:
	dt = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[66])))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[79])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bz, h6)
	a = m.M
	if am == 0 {
		goto bX
	}
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		P = am
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = du + 1
	P = am
aD:
	ia = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ib = m.G21
	if ia == ib {
		goto bY
	}
	an = o
	dB = b + 36
	Q = 0
	dC = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	i = Fn8842(m, an, dB, dC)
	a = m.M
	if Q == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		goto aE
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		goto aF
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aF:
	if i == 0 {
		goto s
	}
	aN = b + 36
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(A)+92))
	bC = ic
b0:
	H = *(*int32)(unsafe.Add(a, uint32(bC)))
	if H == 0 {
		goto b1
	}
	id = m.G5
	if H != id {
		goto b2
	}
b1:
	dJ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if dJ != 0 {
		bC = dJ
		goto b0
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	dM = bD
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM
	dN = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[66])))
	bF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[78])))
	ih = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ig, bF, ih)
	a = m.M
	if ao == 0 {
		goto b4
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		k = ao
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO + 1
	k = ao
aG:
	dR = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[66])))
	bG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[79])))
	im = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, il, bG, im)
	a = m.M
	if ap == 0 {
		goto b5
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dS {
		R = ap
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dS + 1
	R = ap
aH:
	iq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ir = m.G21
	if iq == ir {
		goto b6
	}
	aq = k
	S = 0
	dZ = aN
	d0 = -2147483646
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = it
	aO = Fn8842(m, aq, dZ, d0)
	a = m.M
	if S == 0 {
		goto t
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d1 {
		goto t
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d2
	if d2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	d3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d3 {
		goto aI
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d4
	if d4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aI:
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d5 {
		goto aJ
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d6
	if d6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aJ:
	if aO == 0 {
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d7 {
		goto aK
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d8
	if d8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d9 {
		goto u
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea
	if ea != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
u:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == eb {
		goto v
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ec {
		goto v
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed
	if ed != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR == ee {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ef {
		goto w
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eg
	if eg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
j:
	eW = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[66])))
	bW = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[77])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bW, iQ)
	a = m.M
	if aw == 0 {
		goto b8
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eX {
		B = aw
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eX + 1
	B = aw
aL:
	iU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iV = m.G21
	if iU == iV {
		goto b9
	}
	G = 0
	I = B
	aZ = -2147483648
	a0 = aN
x:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	a1 = Fn8842(m, I, a0, aZ)
	a = m.M
	if G == e4 {
		goto y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e5 {
		goto y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e6
	if e6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto aM
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	if a1 == 0 {
		goto z
	}
	e9 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[66])))
	bZ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[78])))
	iX = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iW, bZ, iX)
	a = m.M
	if az == 0 {
		goto ca
	}
	fa = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fa {
		r = az
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fa + 1
	r = az
aN:
	fd = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[66])))
	b0 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[79])))
	i2 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i1, b0, i2)
	a = m.M
	if aA == 0 {
		goto cb
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fe {
		U = aA
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fe + 1
	U = aA
aO:
	i6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i7 = m.G21
	if i6 == i7 {
		goto cc
	}
	aB = r
	V = 0
	fl = -2147483646
	fm = aN
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	a2 = Fn8842(m, aB, fm, fl)
	a = m.M
	if V == 0 {
		goto A
	}
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fn {
		goto A
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fo
	if fo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
A:
	fp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fp {
		goto aP
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fq
	if fq != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aP:
	fr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fr {
		goto aQ
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fs
	if fs != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aQ:
	if a2 != 0 {
		goto ce
	}
	d = c
	e = i
	f = 675
	goto a
bT:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto cf
	}
	hV = m.G15
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, db, hW)
	a = m.M
	if hX == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	dc = Fn8858(m, bv)
	a = m.M
	if dc == 0 {
		goto aB
	}
	z = dc
	goto az
bU:
	bw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dd {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dd + 1
cg:
	de = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < de {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = de + 1
ch:
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < df {
		goto aR
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dg
	if dg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aR:
	ak = bw
	dh = b + 32
	O = bx
	di = 1
	goto bV
s:
	d = c
	e = 0
	f = 667
	goto a
bW:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto ci
	}
	h2 = m.G15
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, dr, h3)
	a = m.M
	if h4 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ds = Fn8858(m, by)
	a = m.M
	if ds == 0 {
		goto s
	}
	o = ds
	goto aC
bX:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto aS
	}
	h7 = m.G15
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dv, h8)
	a = m.M
	if h9 != 0 {
		goto cj
	}
	ab = o
	be = 667
	bf = bt
	goto p
aS:
	dw = Fn8858(m, bz)
	a = m.M
	if dw != 0 {
		P = dw
		goto aD
	}
	ab = o
	be = 667
	bf = bt
	goto p
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
bY:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dx {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dx + 1
ck:
	dy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dy {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dy + 1
cl:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto aT
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	an = bA
	dB = b + 32
	Q = bB
	dC = 2
	goto bZ
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dK + 1
cm:
	bE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	dL = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dL {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dL + 1
cn:
	ie = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	dM = ie
	goto b3
aU:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	if aE == a3 {
		goto B
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fA {
		goto B
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fB
	if fB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if aC == 0 {
		goto C
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fC {
		goto C
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fD
	if fD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	if aD == 0 {
		goto D
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	fG = *(*int32)(unsafe.Add(a, uint32(W)+92))
	C = *(*int32)(unsafe.Add(a, uint32(fG)))
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(fG))) = b4
	if C == b4 {
		goto co
	}
	jb = m.G5
	if C != jb {
		goto cp
	}
co:
	if C == 0 {
		goto E
	}
	fH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fH {
		goto E
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fI
	if fI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	fL = 0
	D = fL
	E = fL
	b7 = b4
cq:
	Fn8839(m, W, b+52, b+56, b+60)
	a = m.M
	fM = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[66])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[78])))
	jd = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jc, b8, jd)
	a = m.M
	if aG == 0 {
		goto cr
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fN {
		p = aG
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN + 1
	p = aG
aV:
	fQ = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[66])))
	b9 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[79])))
	ji = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jh, b9, ji)
	a = m.M
	if aH == 0 {
		goto cs
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fR {
		X = aH
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fR + 1
	X = aH
aW:
	jm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jn = m.G21
	if jm == jn {
		goto ct
	}
	aI = p
	Y = 0
	fY = aN
	fZ = -2147483646
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	a4 = Fn8842(m, aI, fY, fZ)
	a = m.M
	if Y == 0 {
		goto F
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f0 {
		goto F
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f1
	if f1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	f2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f2 {
		goto aX
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f3
	if f3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aX:
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f4 {
		goto aY
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f5
	if f5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aY:
	if a4 == 0 {
		goto G
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f6 {
		goto aZ
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f7
	if f7 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aZ:
	f8 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = b7
	if a5 == 0 {
		goto H
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f9 {
		goto H
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ga
	if ga != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	gb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gb {
		goto I
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gc
	if gc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	gd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gd {
		goto J
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ge
	if ge != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a7 == 0 {
		goto a0
	}
	jo = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if jo == Z {
		goto a0
	}
	jp = m.Env.PyException_SetTraceback(m, a7, Z)
	a = m.M
a0:
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = a7
	if a8 == 0 {
		goto K
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gf {
		goto K
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gg
	if gg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
K:
	if a6 == 0 {
		goto L
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gh {
		goto L
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gi
	if gi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
L:
	if Z == 0 {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gj {
		goto M
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gk
	if gk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
M:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	d = c
	e = i
	f = fz
	goto a
a1:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8840(m, A, i8, i9, ja)
	a = m.M
	aC = fv
	aD = fw
	fz = fx
	aE = fy
	goto aU
c:
	F = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	if F != 0 {
		goto cv
	}
	ej = 0
	q = ej
	g = ej
N:
	em = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[66])))
	bJ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[81])))
	iv = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iu, bJ, iv)
	a = m.M
	if at == 0 {
		goto cw
	}
	en = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < en {
		h = at
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = en + 1
	h = at
a2:
	if g == h {
		aT = 1
		goto O
	}
	iz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+84))
	if -1 < iA {
		goto P
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iB&64 == 0 {
		goto P
	}
	iC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iC)+84))
	if -1 < eq {
		goto a3
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if iD&64 == 0 {
		goto a3
	}
	er = 1
	if g == h {
		au = er
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bK == 0 {
		goto cx
	}
	es = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if 1 <= es {
		goto cy
	}
	ew = 0
cz:
	aT = ew
O:
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto a4
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eF
	if eF != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	if F == 0 {
		goto a5
	}
	iM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if iM == q {
		goto a5
	}
	iN = m.Env.PyException_SetTraceback(m, F, q)
	a = m.M
a5:
	aU = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = F
	if aU == 0 {
		goto Q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eG {
		goto Q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eH
	if eH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	if g == 0 {
		goto R
	}
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		goto R
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ
	if eJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if q == 0 {
		goto S
	}
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eK {
		goto S
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	if eL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if aT != 0 {
		goto cA
	}
	bV = 0
	fv = bV
	fw = bV
	fx = 670
	fy = bV
	goto a1
b4:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cB
	}
	ii = m.G15
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, dP, ij)
	a = m.M
	if ik == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	dQ = Fn8858(m, bF)
	a = m.M
	if dQ == 0 {
		goto c
	}
	k = dQ
	goto aG
a6:
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto c
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
b5:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto cC
	}
	in = m.G15
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_GivenExceptionMatches(m, dT, io)
	a = m.M
	if ip == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	dU = Fn8858(m, bG)
	a = m.M
	if dU == 0 {
		goto a6
	}
	R = dU
	goto aH
b6:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dV {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dV + 1
cD:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cE:
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto a7
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a7:
	aq = bH
	S = bI
	dZ = b + 32
	d0 = 3
	goto b7
cv:
	ar = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ek {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ek + 1
cF:
	as = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if as == 0 {
		q = 0
		g = ar
		goto N
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < el {
		q = as
		g = ar
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = el + 1
	q = as
	g = ar
	goto N
cw:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto cG
	}
	iw = m.G15
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.Env.PyErr_GivenExceptionMatches(m, eo, ix)
	a = m.M
	if iy == 0 {
		goto cH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	ep = Fn8858(m, bJ)
	a = m.M
	if ep != 0 {
		h = ep
		goto a2
	}
cH:
	fv = q
	fw = F
	fx = 671
	fy = g
	goto a1
P:
	iL = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	aT = iL
	goto O
a3:
	if eq&67108864 == 0 {
		goto P
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bO {
		goto cI
	}
	bU = 0
a8:
	aT = bU
	goto O
e:
	ew = au
	goto cz
cx:
	bN = g
cJ:
	if bN == 0 {
		goto cK
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if ev != h {
		bN = ev
		goto cJ
	}
	au = er
	goto e
cy:
	bL = bK + 16
	bM = es + -1
cL:
	et = *(*int32)(unsafe.Add(a, uint32(bL)))
	eu = base.B2i32(et == h)
	if et == h {
		au = eu
		goto e
	}
	if bM != 0 {
		bL = bL + 4
		bM = bM + -1
		goto cL
	}
	au = eu
	goto e
cK:
	iE = m.G18
	au = base.B2i32(h == iE)
	goto e
cI:
	bP = h + 16
	ex = bO
cM:
	iF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if g == iF {
		goto cN
	}
	ey = ex + -1
	if ey != 0 {
		bP = bP + 4
		ex = ey
		goto cM
	}
	bQ = 0
cO:
	T = *(*int32)(unsafe.Add(a, uint32(h+16+bQ<<2)))
	iG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+84))
	if -1 < iH {
		goto f
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if iI&64 == 0 {
		goto f
	}
	aS = 1
	if g == T {
		av = aS
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bR == 0 {
		goto cP
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if ez < 1 {
		goto f
	}
	bS = bR + 16
	eA = ez
cQ:
	iJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if iJ == T {
		av = aS
		goto g
	}
	eB = eA + -1
	if eB == 0 {
		goto f
	}
	bS = bS + 4
	eA = eB
	goto cQ
cN:
	bU = 1
	goto a8
g:
	bU = av
	goto a8
cR:
	av = 0
	goto g
f:
	eD = bQ + 1
	if eD != bO {
		bQ = eD
		goto cO
	}
	goto cR
cP:
	bT = g
cS:
	if bT == 0 {
		goto cT
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if eC != T {
		bT = eC
		goto cS
	}
	av = aS
	goto g
cT:
	iK = m.G18
	if T == iK {
		av = aS
		goto g
	}
	goto f
cA:
	aV = *(*int32)(unsafe.Add(a, uint32(A)+88))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = eM
	if aV == eM {
		goto T
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eN {
		goto T
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eO
	if eO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	eP = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(eP)))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(eP))) = iO
	aX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW == 0 {
		goto U
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eQ {
		goto U
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eR
	if eR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
U:
	if aY == 0 {
		goto V
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eS {
		goto V
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eT
	if eT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
V:
	if aX == 0 {
		goto j
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eU {
		goto j
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eV
	if eV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto j
z:
	b3 = 0
	aC = b3
	aD = b3
	fz = 673
	aE = b3
	goto aU
b8:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto cU
	}
	iR = m.G15
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, eY, iS)
	a = m.M
	if iT == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	eZ = Fn8858(m, bW)
	a = m.M
	if eZ == 0 {
		goto z
	}
	B = eZ
	goto aL
b9:
	ax = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = e0 + 1
cV:
	e1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e1 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = e1 + 1
cW:
	bX = 1
	bY = b + 32
	e2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e2 {
		G = ay
		I = ax
		aZ = bX
		a0 = bY
		goto x
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e3
	if e3 != 0 {
		G = ay
		I = ax
		aZ = bX
		a0 = bY
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	G = ay
	I = ax
	aZ = bX
	a0 = bY
	goto x
ca:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto a9
	}
	iY = m.G15
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, fb, iZ)
	a = m.M
	if i0 != 0 {
		goto cX
	}
	d = c
	e = i
	f = 675
	goto a
a9:
	fc = Fn8858(m, bZ)
	a = m.M
	if fc != 0 {
		r = fc
		goto aN
	}
	d = c
	e = i
	f = 675
	goto a
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
ba:
	ab = r
	be = 675
	bf = i
	goto p
cb:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto cY
	}
	i3 = m.G15
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, ff, i4)
	a = m.M
	if i5 == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	fg = Fn8858(m, b0)
	a = m.M
	if fg == 0 {
		goto ba
	}
	U = fg
	goto aO
cc:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fh {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fh + 1
cZ:
	fi = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fi {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fi + 1
c0:
	fj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fj {
		goto bb
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fk
	if fk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bb:
	aB = b1
	V = b2
	fl = 3
	fm = b + 32
	goto cd
ce:
	ft = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ft {
		s = a1
		t = c
		u = i
		goto b
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fu
	if fu != 0 {
		s = a1
		t = c
		u = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	s = a1
	t = c
	u = i
	goto b
cp:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fJ {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fJ + 1
c1:
	aF = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aF != 0 {
		goto c2
	}
	b6 = 0
bc:
	D = b6
	E = b5
	b7 = C
	goto cq
c2:
	fK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fK {
		b6 = aF
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fK + 1
	b6 = aF
	goto bc
W:
	gl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = b7
	if a9 == 0 {
		goto X
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gm {
		goto X
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gn
	if gn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
X:
	if E == 0 {
		goto Y
	}
	gp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gp {
		goto Y
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gq
	if gq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	if D == 0 {
		goto Z
	}
	gr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gr {
		goto Z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gs
	if gs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ba == 0 {
		goto aa
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gt {
		goto aa
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gu
	if gu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aa:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gv
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb == gv {
		goto ab
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gw {
		goto ab
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gx
	if gx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ab:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gy
	bc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc == gy {
		goto ac
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gz {
		goto ac
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gA
	if gA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ac:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gB
	bd = 675
	if aa == gB {
		d = c
		e = i
		f = bd
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gC {
		d = c
		e = i
		f = bd
		goto a
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gD
	if gD != 0 {
		d = c
		e = i
		f = bd
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = c
	e = i
	f = bd
	goto a
G:
	aa = 0
	goto W
cr:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto c3
	}
	je = m.G15
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, fO, jf)
	a = m.M
	if jg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fP = Fn8858(m, b8)
	a = m.M
	if fP == 0 {
		goto G
	}
	p = fP
	goto aV
cs:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto c4
	}
	jj = m.G15
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, fS, jk)
	a = m.M
	if jl == 0 {
		aa = p
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fT = Fn8858(m, b9)
	a = m.M
	if fT == 0 {
		aa = p
		goto W
	}
	X = fT
	goto aW
ct:
	ca = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fU {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fU + 1
c5:
	fV = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fV {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fV + 1
c6:
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto bd
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bd:
	aI = ca
	Y = cb
	fY = b + 32
	fZ = 3
	goto cu
bo:
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gL
	if gL != 0 {
		d = ad
		e = 0
		f = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ad
	e = 0
	f = ae
	goto a
}
func Fn10159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, ar, gr, as, a8, bU, a9, bV, ba, bW, bb, bX, bc, bY, gs int32
	var gt, bd, bZ, be, bf, bg, b0, b1, bh, bi, b2, gu, b3, b4, gv, gw int32
	var bj, b5, bk, b6, gx, b7, gy, gz, b8, gA, b9, gB, ca, at, cb, gC int32
	var au, cc, av, cd, gD, aw, ce, ax, cf, gE, cg, gF, ch, ay, ci, bl int32
	var cj, bm, gG, ck, cl, bn, D, E, gH, gI, gJ, gK, cm, F, az, cn int32
	var co, aA, cp, cq, cr, aB, cs, bo, bp, bq, br, ct, bs, cu, gL, cv int32
	var gM, cw, cx, gN, aC, cy, cz, gO, aD, cA, cB, gP, cC, gQ, cD, P int32
	var Q, R, S, cE, j, bt, gR, cF, gS, cG, gT, T, gU, cH, cI, gV int32
	var gW, gX, gY, n, gZ, cJ, cK, v, g0, cL, cM, cN, c, g1, cO, cP int32
	var w, cQ, cR, cS, aE, g2, x, cT, g3, aF, bu, cU, cV, cW, cX, U int32
	var cY, cZ, G, bv, V, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, W int32
	var g4, bw, y, g5, da, bx, db, by, dc, g6, aG, e, f, g7, dd, g8 int32
	var de, g9, ha, k, hb, hc, hd, he, df, dg, hf, hg, bz, dh, di, hh int32
	var hi, dj, dk, dl, dm, dn, hj, do, hk, dp, hl, hm, o, bA, bB, hn int32
	var dq, ho, dr, hp, hq, g, ds, dt, du, dv, hr, bC, hs, X, dw, dx int32
	var ht, hu, hv, dy, p, hw, hx, bD, bE, dz, dA, dB, dC, dD, H, z int32
	var dE, hy, A, dF, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, hz, hA int32
	var hB, hC, hD, hE, hF, hG, Y, dP, dQ, dR, dS, bF, hH, bG, dT, dU int32
	var Z, hI, hJ, hK, aH, bH, dV, dW, dX, dY, aa, dZ, d0, d1, hL, aI int32
	var d2, d3, bI, d4, d5, d6, d7, d8, d9, hM, bJ, hN, ab, ea, eb, hO int32
	var hP, hQ, ec, bK, ed, t, hR, hS, aJ, bL, ee, ef, eg, eh, B, ac int32
	var ei, ej, hT, u, ek, el, em, en, eo, ep, eq, er, es, et, hU, eu int32
	var h, hV, ev, hW, hX, i, hY, hZ, ew, aK, ex, h0, ey, h1, h2, h3 int32
	var bM, aL, ez, eA, eB, eC, eD, I, ad, eE, aM, eF, eG, eH, eI, eJ int32
	var eK, h4, eL, h5, eM, h6, h7, h8, eN, h9, ia, ib, ic, J, eO, eP int32
	var eQ, eR, eS, bN, eT, eU, eV, eW, ae, af, bO, ag, ah, ai, aj, ak int32
	var eX, al, am, eY, an, eZ, aN, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var bP, bQ, C, ao, e9, aO, fa, fb, fc, fd, fe, aP, ff, fg, fh, K int32
	var L, N, O, id, fi, ie, ig, ih, fj, ii, ij, ik, il, l, fk, fl int32
	var fm, fn, im, in, io, ip, iq, bR, fo, fp, ir, bS, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, aQ, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, aR, fK, fL, fM, fN, fO, fP, q, aS, fQ, fR, fS, aT, fT, fU int32
	var aU, fV, fW, fX, r, s, fY, fZ, aV, f0, f1, aW, f2, f3, aX, f4 int32
	var f5, aY, f6, f7, aZ, f8, f9, a0, ga, gb, ap, a1, is, it, iu, a2 int32
	var gc, gd, a3, ge, gf, a4, gg, gh, a5, gi, gj, a6, gk, gl, a7, gm int32
	var gn, gp, aq int32
	var bT, iv, iw, ix int64
	_, _, _ = gU, gX, iu
	gq = m.G0
	b = gq - 144
	m.G0 = b
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	ar = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gr
	iv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 35278
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 24961
	gU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cH = T + 7248
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 2 {
		goto a0
	}
	cI = 5
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, T+94797, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gg {
		goto m
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gh
	if gh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gi {
		goto n
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	if gj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gk {
		goto o
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	gp = m.G1
	Fn10076(m, gp+35102, 633, gp+4010)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gc {
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gd
	if gd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 35278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 24961
	is = m.G10
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, a1+94797, b+32)
	a = m.M
	goto g
a2:
	ap = D + 2
	goto b
a3:
	ap = D + 3
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a4
	}
	fS = 0
a5:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		goto r
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	fX = m.G1
	Fn10076(m, fX+35102, 643, fX+4010)
	a = m.M
	r = 0
	s = fS
c:
	if s == 0 {
		goto s
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto s
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == 0 {
		goto t
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f0 {
		goto t
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f1
	if f1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto u
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f2 {
		goto u
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f3
	if f3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto v
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto v
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		aq = r
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ga {
		aq = r
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gb
	if gb != 0 {
		aq = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aq = r
	goto i
a6:
	gY = m.Env.PyObject_GetAttr(m, j, cF)
	a = m.M
	n = gY
	goto ae
j:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[86])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cG == bt {
		goto a6
	}
	gT = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, j, cF)
	a = m.M
	n = gT
	goto ae
Y:
	F = 0
	switch l2 + -2 {
	case 0:
		bo = F
		bp = F
		bq = F
		goto af
	case 1:
		cq = F
		cr = F
		goto ag
	case 2:
		co = F
		goto ah
	case 3:
		goto a7
	default:
		goto aX
	}
Z:
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+87)))
	if gt&4 == 0 {
		goto a8
	}
	bd = l2 << 2
	bZ = l1 + bd
	be = b + 64 + bd
	bf = 0
a9:
	bg = bf << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(l3+16+bg)))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if b1 == 0 {
		goto ba
	}
	bh = be + 4
	bi = b + 96 + bd
	b2 = b1
bb:
	gu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gu == b0 {
		goto bc
	}
	b3 = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if b4 != 0 {
		bh = bh + b3
		bi = bi + b3
		b2 = b4
		goto bb
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gv = m.G1
	gw = Fn10123(m, b0, b+64, be, b+140, gv+35278)
	a = m.M
	switch gw + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bd
	}
ai:
	b7 = bf + 1
	if b7 != as {
		bf = b7
		goto a9
	}
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 0 {
		at = b8
		goto bf
	}
	gA = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < b9 {
		goto bg
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = b9 + 1
bg:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	at = ca
bf:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cb != 0 {
		av = cb
		goto bh
	}
	gC = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[87])))
	cc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cc + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd != 0 {
		ax = cd
		goto bj
	}
	gD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[87])))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = aw
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf != 0 {
		ay = cf
		goto bl
	}
	gE = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < cg {
		goto bm
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = cg + 1
bm:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	ay = ch
bl:
	if 1 < l2 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	ci = (2 - l2) & 3
	if ci == 0 {
		bn = l2
		goto bn
	}
	bl = l2
	cj = ci
	bm = b + 96 + l2<<2
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gG == 0 {
		ap = bl
		goto b
	}
	ck = bl + 1
	cl = cj + -1
	if cl != 0 {
		bl = ck
		cj = cl
		bm = bm + 4
		goto bo
	}
	bn = ck
bn:
	if uint32(l2+1) < 3 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	D = bn
	E = b + 96 + bn<<2
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if gH == 0 {
		ap = D
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gI != 0 {
		goto bq
	}
	ap = D + 1
	goto b
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	goto aa
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	goto ab
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	goto ac
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	goto ad
a8:
	gy = m.G1
	gz = Fn10124(m, l3, b+64, b+96, l2, as, gy+35278, 1)
	a = m.M
	if gz < 0 {
		goto g
	}
	goto be
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b6 + 1
bw:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gx<<2))) = bk
	goto ai
bc:
	bj = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b5 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	goto ai
bq:
	gJ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gJ == 0 {
		goto a2
	}
	gK = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gK == 0 {
		goto a3
	}
	cm = D + 4
	if cm != 2 {
		D = cm
		E = E + 16
		goto bp
	}
	P = av
	Q = ax
	R = at
	S = ay
	goto j
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cu {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	if bq != 0 {
		cx = bq
		goto bA
	}
	gL = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bB
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bB:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = cw
bA:
	if bo != 0 {
		cz = bo
		goto bC
	}
	gN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[87])))
	cy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	cz = aC
bC:
	if bp != 0 {
		cB = bp
		goto bE
	}
	gO = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[87])))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cA + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cB = aD
bE:
	gP = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cC {
		goto bG
	}
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cC + 1
bG:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	P = cz
	Q = cB
	R = cx
	S = cD
	goto j
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bo = cq
	bp = cr
	bq = aB
	goto af
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	cq = aA
	cr = co
	goto ag
a7:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	co = az
	goto ah
aY:
	cH = T + 7675
	goto aZ
a0:
	cI = 2
	goto a1
a4:
	gZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[88])))
	v = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if v == 0 {
		goto bK
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g0)+136))
	if cL != 0 {
		goto bL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		c = v
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cM + 1
	c = v
aj:
	g1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[89])))
	w = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if w == 0 {
		goto bM
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if cR != 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cS + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cT = cQ
bP:
	g3 = m.G21
	if cT == g3 {
		goto bQ
	}
	U = x
	cY = b + 68
	cZ = -2147483648
	G = 0
bR:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	V = Fn10068(m, U, cY, cZ, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	if G == bv {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	if V == c4 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto am
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	c9 = b + 64 | 4
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = g4
bS:
	y = *(*int32)(unsafe.Add(a, uint32(bw)))
	if y == 0 {
		goto bT
	}
	g5 = m.G5
	if y != g5 {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if da != 0 {
		bw = da
		goto bS
	}
	bx = 0
	aG = bx
	e = bx
	f = bx
bV:
	g7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[90])))
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if de == 0 {
		goto bW
	}
	g9 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, j, dd)
	a = m.M
	k = g9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bY
	}
	bP = 0
	bQ = 644
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bP
	ao = 0
	e9 = bQ
bZ:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fa {
		goto A
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fb
	if fb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if ao == fc {
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto B
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto C
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ff {
		goto C
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg
	if fg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	fh = m.G1
	Fn10076(m, fh+35102, e9, fh+4010)
	a = m.M
	Fn10131(m, W, b+140, b+132, b+136)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if O == 0 {
		goto D
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(id)+64))
	if fi != 0 {
		goto b0
	}
	ie = m.Env.PyObject_Call(m, c, O, int32(0))
	a = m.M
	l = ie
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto ap
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	if l == 0 {
		goto D
	}
	im = m.G12
	if l == im {
		goto ar
	}
	in = m.G11
	if l == in {
		goto ar
	}
	io = m.G5
	if l != io {
		goto b1
	}
ar:
	ip = m.G12
	bR = base.B2i32(l == ip)
b2:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto as
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if bR < 0 {
		goto D
	}
	if bR != 0 {
		goto b3
	}
	ir = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10132(m, ir, K, L, N)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aG
	if aR == 0 {
		goto E
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fK {
		goto E
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fL
	if fL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		q = C
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	fS = q
	goto a5
at:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e0 {
		goto H
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e2
	if al == e2 {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		goto I
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto J
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto K
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	C = eY
	ao = eX
	e9 = eZ
	goto bZ
d:
	eX = ag
	al = ah
	am = ai
	eY = 0
	an = aj
	eZ = ak
	goto at
e:
	bO = 0
	ag = bO
	ah = bO
	ai = ae
	aj = bO
	ak = af
	goto d
au:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	if dj == dm {
		goto b4
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dn
	hj = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[90])))
	hk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dp == dn {
		goto b5
	}
	hl = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, j, do)
	a = m.M
	o = hl
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bA = 0
	bB = 645
	if o == bA {
		ae = bA
		af = bB
		goto e
	}
	hn = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[91])))
	ho = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dr == 0 {
		goto b7
	}
	hp = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, o, dq)
	a = m.M
	g = hp
b8:
	if g == 0 {
		ae = bA
		af = bB
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto aw
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dt
	if dt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = du
	dv = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[92])))
	bC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[93])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if X == du {
		goto b9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		p = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	p = X
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hx = m.G21
	if hw == hx {
		goto ca
	}
	dD = -2147483648
	H = p
	z = 0
	dE = b + 68
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	hy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[94])))
	if A == 0 {
		dN = H
		dO = z
		goto cc
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dF + 1
cd:
	d = m.Env.PyObject_Vectorcall(m, H, dE, dD, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if d != 0 {
		goto ce
	}
	dM = 0
	dN = dM
	dO = dM
cc:
	ag = g
	ah = 0
	ai = dN
	aj = dO
	ak = 650
	goto d
aA:
	q = 0
	goto a
bK:
	hh = m.G4
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetObject(m, hi, cK)
	a = m.M
	goto aA
bL:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cJ)
	a = m.M
	if cN == 0 {
		goto aA
	}
	c = cN
	goto aj
z:
	bz = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		q = bz
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		q = bz
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bz
	goto a
bM:
	hf = m.G4
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetObject(m, hg, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bN:
	aE = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	if aE == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	x = aE
	cT = g2
	goto bP
bQ:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cU + 1
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto aB
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	U = aF
	cY = b + 64
	cZ = 1
	G = bu
	goto bR
bU:
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = db + 1
ch:
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
ci:
	g6 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aG = y
	e = by
	f = g6
	goto bV
bW:
	ha = m.Env.PyObject_GetAttr(m, j, dd)
	a = m.M
	k = ha
	goto bX
bY:
	hb = m.G12
	if k == hb {
		goto aC
	}
	hc = m.G11
	if k == hc {
		goto aC
	}
	hd = m.G5
	if k != hd {
		goto cj
	}
aC:
	he = m.G12
	dj = base.B2i32(k == he)
	goto au
cj:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if df <= dg {
		dj = dg
		goto au
	}
	ae = df
	af = 644
	goto e
aD:
	eW = 0
	ag = eT
	ah = eW
	ai = eU
	aj = eW
	ak = eV
	goto d
aE:
	eT = g
	eU = 0
	eV = 650
	goto aD
aF:
	bN = 0
	eX = bN
	al = bN
	am = eS
	eY = h
	an = bN
	eZ = 655
	goto at
M:
	eE = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aG
	if aM == 0 {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto P
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	h4 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[95])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(h5)+64))
	if eM != 0 {
		goto ck
	}
	h6 = m.Env.PyObject_Call(m, c, eL, int32(0))
	a = m.M
	J = h6
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if J != 0 {
		goto cl
	}
	q = I
	goto a
aI:
	hR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hS = m.G21
	if hR == hS {
		goto cm
	}
	B = 0
	ac = t
	ei = c9
	ej = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hT = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		et = B
		goto co
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
cp:
	el = m.Env.PyObject_Vectorcall(m, ac, ei, ej, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	if B == 0 {
		goto Q
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if el != 0 {
		goto cq
	}
	et = eq
co:
	eT = et
	eU = 0
	eV = 652
	goto aD
cr:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	I = ed
	ad = d8
	goto M
b4:
	d9 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[92])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[97])))
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bJ, hN)
	a = m.M
	if ab == 0 {
		goto cs
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	t = ab
	goto aI
b5:
	hm = m.Env.PyObject_GetAttr(m, j, do)
	a = m.M
	o = hm
	goto b6
b7:
	hq = m.Env.PyObject_GetAttr(m, o, dq)
	a = m.M
	g = hq
	goto b8
b9:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto cu
	}
	ht = m.G15
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dx, hu)
	a = m.M
	if hv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	dy = Fn10078(m, bC)
	a = m.M
	if dy == 0 {
		goto aE
	}
	p = dy
	goto ax
ca:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz + 1
cv:
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
cw:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	dD = 1
	H = bD
	z = bE
	dE = b + 64
	goto cb
ce:
	hz = m.G5
	if d != hz {
		goto cx
	}
	hA = m.G1
	hB = m.G10
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+55662)
	a = m.M
	hD = m.G5
	dP = hD
cy:
	dQ = 0
	ag = g
	ah = dP
	ai = dQ
	aj = dQ
	ak = 650
	goto d
f:
	hI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G21
	if hI == hJ {
		goto cz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = g
	dZ = -2147483644
	d0 = hK
	d1 = c9
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	hL = m.Env.PyObject_VectorcallDict(m, aa, d1, dZ, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hL
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aI == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d4 {
		goto aM
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5
	if d5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d8 != 0 {
		goto cr
	}
	bP = 0
	bQ = 645
	goto an
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	hH = m.G9
	bG = Fn10068(m, hH, b+68, -2147483647, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	if bG != 0 {
		goto cC
	}
	ag = g
	ah = d
	ai = bF
	aj = 0
	ak = bB
	goto d
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR <= 1073741823 {
		goto cE
	}
	Z = Y
	goto f
cx:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hF = m.G9
	if hE != hF {
		goto cB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if hG == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Z = d
		goto f
	}
	Y = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if Y != 0 {
		goto cD
	}
	dP = d
	goto cy
cE:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		Z = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = Y
	goto f
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto aO
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	Z = bG
	goto f
cz:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV + 1
cF:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cG:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	aa = bH
	dZ = 5
	d0 = aH
	d1 = b + 64
	goto cA
cs:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aQ
	}
	hO = m.G15
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, eb, hP)
	a = m.M
	if hQ != 0 {
		goto cH
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ae = ec
	af = 652
	goto e
aQ:
	bK = Fn10078(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	if bK != 0 {
		t = bK
		goto aI
	}
	ae = 0
	af = 652
	goto e
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cm:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ee + 1
cI:
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	B = bL
	ac = aJ
	ei = b + 64
	ej = 3
	goto cn
cq:
	hU = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[98])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if ev == 0 {
		goto cK
	}
	hW = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	i = hW
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cM
	}
	bP = h
	bQ = 655
	goto an
cK:
	hX = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	i = hX
	goto cL
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hZ = m.G30
	if hY != hZ {
		goto cN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ew <= aK {
		goto aS
	}
	if aK <= ew>>1 {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ex + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(h0+aK<<2))) = h
k:
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if eD <= 1073741823 {
		goto cP
	}
	I = h
	ad = h
	goto M
cN:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bM = 0
	aL = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483646), bM)
	a = m.M
	if aL == bM {
		eS = bM
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto k
aS:
	ey = 0
	h1 = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ey <= h1 {
		goto k
	}
	eS = ey
	goto aF
cP:
	*(*int32)(unsafe.Add(a, uint32(h))) = eD + 1
	I = h
	ad = h
	goto M
ck:
	h7 = m.G1
	h8 = m.Env.Py_EnterRecursiveCall(m, h7+12646)
	a = m.M
	if h8 != 0 {
		goto aU
	}
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, c, eL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		J = eN
		goto aG
	}
	h9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h9 != 0 {
		goto aU
	}
	ia = m.G1
	ib = m.G14
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetString(m, ic, ia+45831)
	a = m.M
aU:
	J = 0
	goto aG
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(eQ <= 1073741823) {
		r = ad
		s = I
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eR
	if eR != 0 {
		r = ad
		s = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = ad
	s = I
	goto c
b0:
	ig = m.G1
	ih = m.Env.Py_EnterRecursiveCall(m, ig+12646)
	a = m.M
	if ih != 0 {
		goto aV
	}
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		l = fj
		goto ao
	}
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto aV
	}
	ij = m.G1
	ik = m.G14
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+45831)
	a = m.M
aV:
	l = 0
	goto ao
b1:
	iq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bR = iq
	goto b2
b3:
	if K == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fs
	if L == fs {
		goto T
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto T
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fv
	if N == fv {
		goto U
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	fy = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aG
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fz
	if aQ == fz {
		goto V
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fA {
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fB
	if fB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fG = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if !(fH <= 1073741823) {
		r = fG
		s = C
		goto c
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	r = fI
	s = C
	goto c
}
func Fn10162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, ar, gr, as, a8, bU, a9, bV, ba, bW, bb, bX, bc, bY, gs int32
	var gt, bd, bZ, be, bf, bg, b0, b1, bh, bi, b2, gu, b3, b4, gv, gw int32
	var bj, b5, bk, b6, gx, b7, gy, gz, b8, gA, b9, gB, ca, at, cb, gC int32
	var au, cc, av, cd, gD, aw, ce, ax, cf, gE, cg, gF, ch, ay, ci, bl int32
	var cj, bm, gG, ck, cl, bn, D, E, gH, gI, gJ, gK, cm, F, az, cn int32
	var co, aA, cp, cq, cr, aB, cs, bo, bp, bq, br, ct, bs, cu, gL, cv int32
	var gM, cw, cx, gN, aC, cy, cz, gO, aD, cA, cB, gP, cC, gQ, cD, P int32
	var Q, R, S, cE, j, bt, gR, cF, gS, cG, gT, T, gU, cH, cI, gV int32
	var gW, gX, gY, n, gZ, cJ, cK, v, g0, cL, cM, cN, c, g1, cO, cP int32
	var w, cQ, cR, cS, aE, g2, x, cT, g3, aF, bu, cU, cV, cW, cX, U int32
	var cY, cZ, G, bv, V, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, W int32
	var g4, bw, y, g5, da, bx, db, by, dc, g6, aG, e, f, g7, dd, g8 int32
	var de, g9, ha, k, hb, hc, hd, he, df, dg, hf, hg, bz, dh, di, hh int32
	var hi, dj, dk, dl, dm, dn, hj, do, hk, dp, hl, hm, o, bA, bB, hn int32
	var dq, ho, dr, hp, hq, g, ds, dt, du, dv, hr, bC, hs, X, dw, dx int32
	var ht, hu, hv, dy, p, hw, hx, bD, bE, dz, dA, dB, dC, dD, H, z int32
	var dE, hy, A, dF, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, hz, hA int32
	var hB, hC, hD, hE, hF, hG, Y, dP, dQ, dR, dS, bF, hH, bG, dT, dU int32
	var Z, hI, hJ, hK, aH, bH, dV, dW, dX, dY, aa, dZ, d0, d1, hL, aI int32
	var d2, d3, bI, d4, d5, d6, d7, d8, d9, hM, bJ, hN, ab, ea, eb, hO int32
	var hP, hQ, ec, bK, ed, t, hR, hS, aJ, bL, ee, ef, eg, eh, B, ac int32
	var ei, ej, hT, u, ek, el, em, en, eo, ep, eq, er, es, et, hU, eu int32
	var h, hV, ev, hW, hX, i, hY, hZ, ew, aK, ex, h0, ey, h1, h2, h3 int32
	var bM, aL, ez, eA, eB, eC, eD, I, ad, eE, aM, eF, eG, eH, eI, eJ int32
	var eK, h4, eL, h5, eM, h6, h7, h8, eN, h9, ia, ib, ic, J, eO, eP int32
	var eQ, eR, eS, bN, eT, eU, eV, eW, ae, af, bO, ag, ah, ai, aj, ak int32
	var eX, al, am, eY, an, eZ, aN, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var bP, bQ, C, ao, e9, aO, fa, fb, fc, fd, fe, aP, ff, fg, fh, K int32
	var L, N, O, id, fi, ie, ig, ih, fj, ii, ij, ik, il, l, fk, fl int32
	var fm, fn, im, in, io, ip, iq, bR, fo, fp, ir, bS, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, aQ, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, aR, fK, fL, fM, fN, fO, fP, q, aS, fQ, fR, fS, aT, fT, fU int32
	var aU, fV, fW, fX, r, s, fY, fZ, aV, f0, f1, aW, f2, f3, aX, f4 int32
	var f5, aY, f6, f7, aZ, f8, f9, a0, ga, gb, ap, a1, is, it, iu, a2 int32
	var gc, gd, a3, ge, gf, a4, gg, gh, a5, gi, gj, a6, gk, gl, a7, gm int32
	var gn, gp, aq int32
	var bT, iv, iw, ix int64
	_, _, _ = gU, gX, iu
	gq = m.G0
	b = gq - 144
	m.G0 = b
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	ar = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gr
	iv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 59304
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 24961
	gU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cH = T + 7248
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 2 {
		goto a0
	}
	cI = 5
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, T+94797, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gg {
		goto m
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gh
	if gh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gi {
		goto n
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	if gj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gk {
		goto o
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	gp = m.G1
	Fn10076(m, gp+59132, 706, gp+4010)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gc {
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gd
	if gd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 59304
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 24961
	is = m.G10
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, a1+94797, b+32)
	a = m.M
	goto g
a2:
	ap = D + 2
	goto b
a3:
	ap = D + 3
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a4
	}
	fS = 0
a5:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		goto r
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	fX = m.G1
	Fn10076(m, fX+59132, 716, fX+4010)
	a = m.M
	r = 0
	s = fS
c:
	if s == 0 {
		goto s
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto s
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == 0 {
		goto t
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f0 {
		goto t
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f1
	if f1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto u
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f2 {
		goto u
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f3
	if f3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto v
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto v
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		aq = r
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ga {
		aq = r
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gb
	if gb != 0 {
		aq = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aq = r
	goto i
a6:
	gY = m.Env.PyObject_GetAttr(m, j, cF)
	a = m.M
	n = gY
	goto ae
j:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[86])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cG == bt {
		goto a6
	}
	gT = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, j, cF)
	a = m.M
	n = gT
	goto ae
Y:
	F = 0
	switch l2 + -2 {
	case 0:
		bo = F
		bp = F
		bq = F
		goto af
	case 1:
		cq = F
		cr = F
		goto ag
	case 2:
		co = F
		goto ah
	case 3:
		goto a7
	default:
		goto aX
	}
Z:
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+87)))
	if gt&4 == 0 {
		goto a8
	}
	bd = l2 << 2
	bZ = l1 + bd
	be = b + 64 + bd
	bf = 0
a9:
	bg = bf << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(l3+16+bg)))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if b1 == 0 {
		goto ba
	}
	bh = be + 4
	bi = b + 96 + bd
	b2 = b1
bb:
	gu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gu == b0 {
		goto bc
	}
	b3 = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if b4 != 0 {
		bh = bh + b3
		bi = bi + b3
		b2 = b4
		goto bb
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gv = m.G1
	gw = Fn10123(m, b0, b+64, be, b+140, gv+59304)
	a = m.M
	switch gw + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bd
	}
ai:
	b7 = bf + 1
	if b7 != as {
		bf = b7
		goto a9
	}
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 0 {
		at = b8
		goto bf
	}
	gA = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < b9 {
		goto bg
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = b9 + 1
bg:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	at = ca
bf:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cb != 0 {
		av = cb
		goto bh
	}
	gC = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[87])))
	cc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cc + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd != 0 {
		ax = cd
		goto bj
	}
	gD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[87])))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = aw
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf != 0 {
		ay = cf
		goto bl
	}
	gE = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < cg {
		goto bm
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = cg + 1
bm:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	ay = ch
bl:
	if 1 < l2 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	ci = (2 - l2) & 3
	if ci == 0 {
		bn = l2
		goto bn
	}
	bl = l2
	cj = ci
	bm = b + 96 + l2<<2
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gG == 0 {
		ap = bl
		goto b
	}
	ck = bl + 1
	cl = cj + -1
	if cl != 0 {
		bl = ck
		cj = cl
		bm = bm + 4
		goto bo
	}
	bn = ck
bn:
	if uint32(l2+1) < 3 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	D = bn
	E = b + 96 + bn<<2
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if gH == 0 {
		ap = D
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gI != 0 {
		goto bq
	}
	ap = D + 1
	goto b
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	goto aa
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	goto ab
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	goto ac
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	goto ad
a8:
	gy = m.G1
	gz = Fn10124(m, l3, b+64, b+96, l2, as, gy+59304, 1)
	a = m.M
	if gz < 0 {
		goto g
	}
	goto be
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b6 + 1
bw:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gx<<2))) = bk
	goto ai
bc:
	bj = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b5 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	goto ai
bq:
	gJ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gJ == 0 {
		goto a2
	}
	gK = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gK == 0 {
		goto a3
	}
	cm = D + 4
	if cm != 2 {
		D = cm
		E = E + 16
		goto bp
	}
	P = av
	Q = ax
	R = at
	S = ay
	goto j
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cu {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	if bq != 0 {
		cx = bq
		goto bA
	}
	gL = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bB
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bB:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = cw
bA:
	if bo != 0 {
		cz = bo
		goto bC
	}
	gN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[87])))
	cy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	cz = aC
bC:
	if bp != 0 {
		cB = bp
		goto bE
	}
	gO = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[87])))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cA + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cB = aD
bE:
	gP = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cC {
		goto bG
	}
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cC + 1
bG:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	P = cz
	Q = cB
	R = cx
	S = cD
	goto j
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bo = cq
	bp = cr
	bq = aB
	goto af
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	cq = aA
	cr = co
	goto ag
a7:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	co = az
	goto ah
aY:
	cH = T + 7675
	goto aZ
a0:
	cI = 2
	goto a1
a4:
	gZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[88])))
	v = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if v == 0 {
		goto bK
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g0)+136))
	if cL != 0 {
		goto bL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		c = v
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cM + 1
	c = v
aj:
	g1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[89])))
	w = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if w == 0 {
		goto bM
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if cR != 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cS + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cT = cQ
bP:
	g3 = m.G21
	if cT == g3 {
		goto bQ
	}
	U = x
	cY = b + 68
	cZ = -2147483648
	G = 0
bR:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	V = Fn10068(m, U, cY, cZ, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	if G == bv {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	if V == c4 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto am
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	c9 = b + 64 | 4
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = g4
bS:
	y = *(*int32)(unsafe.Add(a, uint32(bw)))
	if y == 0 {
		goto bT
	}
	g5 = m.G5
	if y != g5 {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if da != 0 {
		bw = da
		goto bS
	}
	bx = 0
	aG = bx
	e = bx
	f = bx
bV:
	g7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[90])))
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if de == 0 {
		goto bW
	}
	g9 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, j, dd)
	a = m.M
	k = g9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bY
	}
	bP = 0
	bQ = 717
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bP
	ao = 0
	e9 = bQ
bZ:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fa {
		goto A
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fb
	if fb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if ao == fc {
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto B
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto C
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ff {
		goto C
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg
	if fg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	fh = m.G1
	Fn10076(m, fh+59132, e9, fh+4010)
	a = m.M
	Fn10131(m, W, b+140, b+132, b+136)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if O == 0 {
		goto D
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(id)+64))
	if fi != 0 {
		goto b0
	}
	ie = m.Env.PyObject_Call(m, c, O, int32(0))
	a = m.M
	l = ie
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto ap
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	if l == 0 {
		goto D
	}
	im = m.G12
	if l == im {
		goto ar
	}
	in = m.G11
	if l == in {
		goto ar
	}
	io = m.G5
	if l != io {
		goto b1
	}
ar:
	ip = m.G12
	bR = base.B2i32(l == ip)
b2:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto as
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if bR < 0 {
		goto D
	}
	if bR != 0 {
		goto b3
	}
	ir = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10132(m, ir, K, L, N)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aG
	if aR == 0 {
		goto E
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fK {
		goto E
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fL
	if fL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		q = C
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	fS = q
	goto a5
at:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e0 {
		goto H
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e2
	if al == e2 {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		goto I
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto J
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto K
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	C = eY
	ao = eX
	e9 = eZ
	goto bZ
d:
	eX = ag
	al = ah
	am = ai
	eY = 0
	an = aj
	eZ = ak
	goto at
e:
	bO = 0
	ag = bO
	ah = bO
	ai = ae
	aj = bO
	ak = af
	goto d
au:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	if dj == dm {
		goto b4
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dn
	hj = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[90])))
	hk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dp == dn {
		goto b5
	}
	hl = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, j, do)
	a = m.M
	o = hl
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bA = 0
	bB = 718
	if o == bA {
		ae = bA
		af = bB
		goto e
	}
	hn = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[100])))
	ho = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dr == 0 {
		goto b7
	}
	hp = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, o, dq)
	a = m.M
	g = hp
b8:
	if g == 0 {
		ae = bA
		af = bB
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto aw
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dt
	if dt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = du
	dv = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[92])))
	bC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[93])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if X == du {
		goto b9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		p = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	p = X
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hx = m.G21
	if hw == hx {
		goto ca
	}
	dD = -2147483648
	H = p
	z = 0
	dE = b + 68
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	hy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[94])))
	if A == 0 {
		dN = H
		dO = z
		goto cc
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dF + 1
cd:
	d = m.Env.PyObject_Vectorcall(m, H, dE, dD, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if d != 0 {
		goto ce
	}
	dM = 0
	dN = dM
	dO = dM
cc:
	ag = g
	ah = 0
	ai = dN
	aj = dO
	ak = 723
	goto d
aA:
	q = 0
	goto a
bK:
	hh = m.G4
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetObject(m, hi, cK)
	a = m.M
	goto aA
bL:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cJ)
	a = m.M
	if cN == 0 {
		goto aA
	}
	c = cN
	goto aj
z:
	bz = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		q = bz
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		q = bz
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bz
	goto a
bM:
	hf = m.G4
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetObject(m, hg, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bN:
	aE = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	if aE == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	x = aE
	cT = g2
	goto bP
bQ:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cU + 1
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto aB
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	U = aF
	cY = b + 64
	cZ = 1
	G = bu
	goto bR
bU:
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = db + 1
ch:
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
ci:
	g6 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aG = y
	e = by
	f = g6
	goto bV
bW:
	ha = m.Env.PyObject_GetAttr(m, j, dd)
	a = m.M
	k = ha
	goto bX
bY:
	hb = m.G12
	if k == hb {
		goto aC
	}
	hc = m.G11
	if k == hc {
		goto aC
	}
	hd = m.G5
	if k != hd {
		goto cj
	}
aC:
	he = m.G12
	dj = base.B2i32(k == he)
	goto au
cj:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if df <= dg {
		dj = dg
		goto au
	}
	ae = df
	af = 717
	goto e
aD:
	eW = 0
	ag = eT
	ah = eW
	ai = eU
	aj = eW
	ak = eV
	goto d
aE:
	eT = g
	eU = 0
	eV = 723
	goto aD
aF:
	bN = 0
	eX = bN
	al = bN
	am = eS
	eY = h
	an = bN
	eZ = 728
	goto at
M:
	eE = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aG
	if aM == 0 {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto P
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	h4 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[95])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(h5)+64))
	if eM != 0 {
		goto ck
	}
	h6 = m.Env.PyObject_Call(m, c, eL, int32(0))
	a = m.M
	J = h6
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if J != 0 {
		goto cl
	}
	q = I
	goto a
aI:
	hR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hS = m.G21
	if hR == hS {
		goto cm
	}
	B = 0
	ac = t
	ei = c9
	ej = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hT = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		et = B
		goto co
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
cp:
	el = m.Env.PyObject_Vectorcall(m, ac, ei, ej, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	if B == 0 {
		goto Q
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if el != 0 {
		goto cq
	}
	et = eq
co:
	eT = et
	eU = 0
	eV = 725
	goto aD
cr:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	I = ed
	ad = d8
	goto M
b4:
	d9 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[92])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[101])))
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bJ, hN)
	a = m.M
	if ab == 0 {
		goto cs
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	t = ab
	goto aI
b5:
	hm = m.Env.PyObject_GetAttr(m, j, do)
	a = m.M
	o = hm
	goto b6
b7:
	hq = m.Env.PyObject_GetAttr(m, o, dq)
	a = m.M
	g = hq
	goto b8
b9:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto cu
	}
	ht = m.G15
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dx, hu)
	a = m.M
	if hv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	dy = Fn10078(m, bC)
	a = m.M
	if dy == 0 {
		goto aE
	}
	p = dy
	goto ax
ca:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz + 1
cv:
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
cw:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	dD = 1
	H = bD
	z = bE
	dE = b + 64
	goto cb
ce:
	hz = m.G5
	if d != hz {
		goto cx
	}
	hA = m.G1
	hB = m.G10
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+55662)
	a = m.M
	hD = m.G5
	dP = hD
cy:
	dQ = 0
	ag = g
	ah = dP
	ai = dQ
	aj = dQ
	ak = 723
	goto d
f:
	hI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G21
	if hI == hJ {
		goto cz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = g
	dZ = -2147483644
	d0 = hK
	d1 = c9
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	hL = m.Env.PyObject_VectorcallDict(m, aa, d1, dZ, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hL
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aI == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d4 {
		goto aM
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5
	if d5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d8 != 0 {
		goto cr
	}
	bP = 0
	bQ = 718
	goto an
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	hH = m.G9
	bG = Fn10068(m, hH, b+68, -2147483647, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	if bG != 0 {
		goto cC
	}
	ag = g
	ah = d
	ai = bF
	aj = 0
	ak = bB
	goto d
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR <= 1073741823 {
		goto cE
	}
	Z = Y
	goto f
cx:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hF = m.G9
	if hE != hF {
		goto cB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if hG == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Z = d
		goto f
	}
	Y = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if Y != 0 {
		goto cD
	}
	dP = d
	goto cy
cE:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		Z = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = Y
	goto f
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto aO
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	Z = bG
	goto f
cz:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV + 1
cF:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cG:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	aa = bH
	dZ = 5
	d0 = aH
	d1 = b + 64
	goto cA
cs:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aQ
	}
	hO = m.G15
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, eb, hP)
	a = m.M
	if hQ != 0 {
		goto cH
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ae = ec
	af = 725
	goto e
aQ:
	bK = Fn10078(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	if bK != 0 {
		t = bK
		goto aI
	}
	ae = 0
	af = 725
	goto e
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cm:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ee + 1
cI:
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	B = bL
	ac = aJ
	ei = b + 64
	ej = 3
	goto cn
cq:
	hU = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[98])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if ev == 0 {
		goto cK
	}
	hW = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	i = hW
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cM
	}
	bP = h
	bQ = 728
	goto an
cK:
	hX = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	i = hX
	goto cL
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hZ = m.G30
	if hY != hZ {
		goto cN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ew <= aK {
		goto aS
	}
	if aK <= ew>>1 {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ex + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(h0+aK<<2))) = h
k:
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if eD <= 1073741823 {
		goto cP
	}
	I = h
	ad = h
	goto M
cN:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bM = 0
	aL = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483646), bM)
	a = m.M
	if aL == bM {
		eS = bM
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto k
aS:
	ey = 0
	h1 = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ey <= h1 {
		goto k
	}
	eS = ey
	goto aF
cP:
	*(*int32)(unsafe.Add(a, uint32(h))) = eD + 1
	I = h
	ad = h
	goto M
ck:
	h7 = m.G1
	h8 = m.Env.Py_EnterRecursiveCall(m, h7+12646)
	a = m.M
	if h8 != 0 {
		goto aU
	}
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, c, eL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		J = eN
		goto aG
	}
	h9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h9 != 0 {
		goto aU
	}
	ia = m.G1
	ib = m.G14
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetString(m, ic, ia+45831)
	a = m.M
aU:
	J = 0
	goto aG
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(eQ <= 1073741823) {
		r = ad
		s = I
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eR
	if eR != 0 {
		r = ad
		s = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = ad
	s = I
	goto c
b0:
	ig = m.G1
	ih = m.Env.Py_EnterRecursiveCall(m, ig+12646)
	a = m.M
	if ih != 0 {
		goto aV
	}
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		l = fj
		goto ao
	}
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto aV
	}
	ij = m.G1
	ik = m.G14
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+45831)
	a = m.M
aV:
	l = 0
	goto ao
b1:
	iq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bR = iq
	goto b2
b3:
	if K == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fs
	if L == fs {
		goto T
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto T
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fv
	if N == fv {
		goto U
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	fy = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aG
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fz
	if aQ == fz {
		goto V
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fA {
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fB
	if fB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fG = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if !(fH <= 1073741823) {
		r = fG
		s = C
		goto c
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	r = fI
	s = C
	goto c
}
func Fn10163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, ar, gr, as, a8, bU, a9, bV, ba, bW, bb, bX, bc, bY, gs int32
	var gt, bd, bZ, be, bf, bg, b0, b1, bh, bi, b2, gu, b3, b4, gv, gw int32
	var bj, b5, bk, b6, gx, b7, gy, gz, b8, gA, b9, gB, ca, at, cb, gC int32
	var au, cc, av, cd, gD, aw, ce, ax, cf, gE, cg, gF, ch, ay, ci, bl int32
	var cj, bm, gG, ck, cl, bn, D, E, gH, gI, gJ, gK, cm, F, az, cn int32
	var co, aA, cp, cq, cr, aB, cs, bo, bp, bq, br, ct, bs, cu, gL, cv int32
	var gM, cw, cx, gN, aC, cy, cz, gO, aD, cA, cB, gP, cC, gQ, cD, P int32
	var Q, R, S, cE, j, bt, gR, cF, gS, cG, gT, T, gU, cH, cI, gV int32
	var gW, gX, gY, n, gZ, cJ, cK, v, g0, cL, cM, cN, c, g1, cO, cP int32
	var w, cQ, cR, cS, aE, g2, x, cT, g3, aF, bu, cU, cV, cW, cX, U int32
	var cY, cZ, G, bv, V, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, W int32
	var g4, bw, y, g5, da, bx, db, by, dc, g6, aG, e, f, g7, dd, g8 int32
	var de, g9, ha, k, hb, hc, hd, he, df, dg, hf, hg, bz, dh, di, hh int32
	var hi, dj, dk, dl, dm, dn, hj, do, hk, dp, hl, hm, o, bA, bB, hn int32
	var dq, ho, dr, hp, hq, g, ds, dt, du, dv, hr, bC, hs, X, dw, dx int32
	var ht, hu, hv, dy, p, hw, hx, bD, bE, dz, dA, dB, dC, dD, H, z int32
	var dE, hy, A, dF, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, hz, hA int32
	var hB, hC, hD, hE, hF, hG, Y, dP, dQ, dR, dS, bF, hH, bG, dT, dU int32
	var Z, hI, hJ, hK, aH, bH, dV, dW, dX, dY, aa, dZ, d0, d1, hL, aI int32
	var d2, d3, bI, d4, d5, d6, d7, d8, d9, hM, bJ, hN, ab, ea, eb, hO int32
	var hP, hQ, ec, bK, ed, t, hR, hS, aJ, bL, ee, ef, eg, eh, B, ac int32
	var ei, ej, hT, u, ek, el, em, en, eo, ep, eq, er, es, et, hU, eu int32
	var h, hV, ev, hW, hX, i, hY, hZ, ew, aK, ex, h0, ey, h1, h2, h3 int32
	var bM, aL, ez, eA, eB, eC, eD, I, ad, eE, aM, eF, eG, eH, eI, eJ int32
	var eK, h4, eL, h5, eM, h6, h7, h8, eN, h9, ia, ib, ic, J, eO, eP int32
	var eQ, eR, eS, bN, eT, eU, eV, eW, ae, af, bO, ag, ah, ai, aj, ak int32
	var eX, al, am, eY, an, eZ, aN, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var bP, bQ, C, ao, e9, aO, fa, fb, fc, fd, fe, aP, ff, fg, fh, K int32
	var L, N, O, id, fi, ie, ig, ih, fj, ii, ij, ik, il, l, fk, fl int32
	var fm, fn, im, in, io, ip, iq, bR, fo, fp, ir, bS, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, aQ, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, aR, fK, fL, fM, fN, fO, fP, q, aS, fQ, fR, fS, aT, fT, fU int32
	var aU, fV, fW, fX, r, s, fY, fZ, aV, f0, f1, aW, f2, f3, aX, f4 int32
	var f5, aY, f6, f7, aZ, f8, f9, a0, ga, gb, ap, a1, is, it, iu, a2 int32
	var gc, gd, a3, ge, gf, a4, gg, gh, a5, gi, gj, a6, gk, gl, a7, gm int32
	var gn, gp, aq int32
	var bT, iv, iw, ix int64
	_, _, _ = gU, gX, iu
	gq = m.G0
	b = gq - 144
	m.G0 = b
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	ar = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gr
	iv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 34899
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 24961
	gU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cH = T + 7248
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 2 {
		goto a0
	}
	cI = 5
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, T+94797, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gg {
		goto m
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gh
	if gh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gi {
		goto n
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	if gj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gk {
		goto o
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	gp = m.G1
	Fn10076(m, gp+34707, 731, gp+4010)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gc {
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gd
	if gd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 34899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 24961
	is = m.G10
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, a1+94797, b+32)
	a = m.M
	goto g
a2:
	ap = D + 2
	goto b
a3:
	ap = D + 3
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a4
	}
	fS = 0
a5:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		goto r
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	fX = m.G1
	Fn10076(m, fX+34707, 741, fX+4010)
	a = m.M
	r = 0
	s = fS
c:
	if s == 0 {
		goto s
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto s
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == 0 {
		goto t
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f0 {
		goto t
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f1
	if f1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto u
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f2 {
		goto u
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f3
	if f3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto v
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto v
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		aq = r
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ga {
		aq = r
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gb
	if gb != 0 {
		aq = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aq = r
	goto i
a6:
	gY = m.Env.PyObject_GetAttr(m, j, cF)
	a = m.M
	n = gY
	goto ae
j:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[86])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cG == bt {
		goto a6
	}
	gT = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, j, cF)
	a = m.M
	n = gT
	goto ae
Y:
	F = 0
	switch l2 + -2 {
	case 0:
		bo = F
		bp = F
		bq = F
		goto af
	case 1:
		cq = F
		cr = F
		goto ag
	case 2:
		co = F
		goto ah
	case 3:
		goto a7
	default:
		goto aX
	}
Z:
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+87)))
	if gt&4 == 0 {
		goto a8
	}
	bd = l2 << 2
	bZ = l1 + bd
	be = b + 64 + bd
	bf = 0
a9:
	bg = bf << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(l3+16+bg)))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if b1 == 0 {
		goto ba
	}
	bh = be + 4
	bi = b + 96 + bd
	b2 = b1
bb:
	gu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gu == b0 {
		goto bc
	}
	b3 = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if b4 != 0 {
		bh = bh + b3
		bi = bi + b3
		b2 = b4
		goto bb
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gv = m.G1
	gw = Fn10123(m, b0, b+64, be, b+140, gv+34899)
	a = m.M
	switch gw + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bd
	}
ai:
	b7 = bf + 1
	if b7 != as {
		bf = b7
		goto a9
	}
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 0 {
		at = b8
		goto bf
	}
	gA = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < b9 {
		goto bg
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = b9 + 1
bg:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	at = ca
bf:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cb != 0 {
		av = cb
		goto bh
	}
	gC = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[87])))
	cc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cc + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd != 0 {
		ax = cd
		goto bj
	}
	gD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[87])))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = aw
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf != 0 {
		ay = cf
		goto bl
	}
	gE = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < cg {
		goto bm
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = cg + 1
bm:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	ay = ch
bl:
	if 1 < l2 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	ci = (2 - l2) & 3
	if ci == 0 {
		bn = l2
		goto bn
	}
	bl = l2
	cj = ci
	bm = b + 96 + l2<<2
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gG == 0 {
		ap = bl
		goto b
	}
	ck = bl + 1
	cl = cj + -1
	if cl != 0 {
		bl = ck
		cj = cl
		bm = bm + 4
		goto bo
	}
	bn = ck
bn:
	if uint32(l2+1) < 3 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	D = bn
	E = b + 96 + bn<<2
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if gH == 0 {
		ap = D
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gI != 0 {
		goto bq
	}
	ap = D + 1
	goto b
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	goto aa
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	goto ab
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	goto ac
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	goto ad
a8:
	gy = m.G1
	gz = Fn10124(m, l3, b+64, b+96, l2, as, gy+34899, 1)
	a = m.M
	if gz < 0 {
		goto g
	}
	goto be
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b6 + 1
bw:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gx<<2))) = bk
	goto ai
bc:
	bj = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b5 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	goto ai
bq:
	gJ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gJ == 0 {
		goto a2
	}
	gK = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gK == 0 {
		goto a3
	}
	cm = D + 4
	if cm != 2 {
		D = cm
		E = E + 16
		goto bp
	}
	P = av
	Q = ax
	R = at
	S = ay
	goto j
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cu {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	if bq != 0 {
		cx = bq
		goto bA
	}
	gL = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bB
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bB:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = cw
bA:
	if bo != 0 {
		cz = bo
		goto bC
	}
	gN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[87])))
	cy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	cz = aC
bC:
	if bp != 0 {
		cB = bp
		goto bE
	}
	gO = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[87])))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cA + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cB = aD
bE:
	gP = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cC {
		goto bG
	}
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cC + 1
bG:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	P = cz
	Q = cB
	R = cx
	S = cD
	goto j
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bo = cq
	bp = cr
	bq = aB
	goto af
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	cq = aA
	cr = co
	goto ag
a7:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	co = az
	goto ah
aY:
	cH = T + 7675
	goto aZ
a0:
	cI = 2
	goto a1
a4:
	gZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[88])))
	v = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if v == 0 {
		goto bK
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g0)+136))
	if cL != 0 {
		goto bL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		c = v
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cM + 1
	c = v
aj:
	g1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[89])))
	w = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if w == 0 {
		goto bM
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if cR != 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cS + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cT = cQ
bP:
	g3 = m.G21
	if cT == g3 {
		goto bQ
	}
	U = x
	cY = b + 68
	cZ = -2147483648
	G = 0
bR:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	V = Fn10068(m, U, cY, cZ, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	if G == bv {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	if V == c4 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto am
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	c9 = b + 64 | 4
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = g4
bS:
	y = *(*int32)(unsafe.Add(a, uint32(bw)))
	if y == 0 {
		goto bT
	}
	g5 = m.G5
	if y != g5 {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if da != 0 {
		bw = da
		goto bS
	}
	bx = 0
	aG = bx
	e = bx
	f = bx
bV:
	g7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[90])))
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if de == 0 {
		goto bW
	}
	g9 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, j, dd)
	a = m.M
	k = g9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bY
	}
	bP = 0
	bQ = 742
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bP
	ao = 0
	e9 = bQ
bZ:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fa {
		goto A
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fb
	if fb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if ao == fc {
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto B
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto C
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ff {
		goto C
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg
	if fg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	fh = m.G1
	Fn10076(m, fh+34707, e9, fh+4010)
	a = m.M
	Fn10131(m, W, b+140, b+132, b+136)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if O == 0 {
		goto D
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(id)+64))
	if fi != 0 {
		goto b0
	}
	ie = m.Env.PyObject_Call(m, c, O, int32(0))
	a = m.M
	l = ie
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto ap
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	if l == 0 {
		goto D
	}
	im = m.G12
	if l == im {
		goto ar
	}
	in = m.G11
	if l == in {
		goto ar
	}
	io = m.G5
	if l != io {
		goto b1
	}
ar:
	ip = m.G12
	bR = base.B2i32(l == ip)
b2:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto as
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if bR < 0 {
		goto D
	}
	if bR != 0 {
		goto b3
	}
	ir = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10132(m, ir, K, L, N)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aG
	if aR == 0 {
		goto E
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fK {
		goto E
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fL
	if fL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		q = C
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	fS = q
	goto a5
at:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e0 {
		goto H
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e2
	if al == e2 {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		goto I
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto J
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto K
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	C = eY
	ao = eX
	e9 = eZ
	goto bZ
d:
	eX = ag
	al = ah
	am = ai
	eY = 0
	an = aj
	eZ = ak
	goto at
e:
	bO = 0
	ag = bO
	ah = bO
	ai = ae
	aj = bO
	ak = af
	goto d
au:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	if dj == dm {
		goto b4
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dn
	hj = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[90])))
	hk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dp == dn {
		goto b5
	}
	hl = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, j, do)
	a = m.M
	o = hl
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bA = 0
	bB = 743
	if o == bA {
		ae = bA
		af = bB
		goto e
	}
	hn = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[102])))
	ho = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dr == 0 {
		goto b7
	}
	hp = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, o, dq)
	a = m.M
	g = hp
b8:
	if g == 0 {
		ae = bA
		af = bB
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto aw
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dt
	if dt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = du
	dv = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[92])))
	bC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[93])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if X == du {
		goto b9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		p = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	p = X
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hx = m.G21
	if hw == hx {
		goto ca
	}
	dD = -2147483648
	H = p
	z = 0
	dE = b + 68
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	hy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[94])))
	if A == 0 {
		dN = H
		dO = z
		goto cc
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dF + 1
cd:
	d = m.Env.PyObject_Vectorcall(m, H, dE, dD, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if d != 0 {
		goto ce
	}
	dM = 0
	dN = dM
	dO = dM
cc:
	ag = g
	ah = 0
	ai = dN
	aj = dO
	ak = 748
	goto d
aA:
	q = 0
	goto a
bK:
	hh = m.G4
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetObject(m, hi, cK)
	a = m.M
	goto aA
bL:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cJ)
	a = m.M
	if cN == 0 {
		goto aA
	}
	c = cN
	goto aj
z:
	bz = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		q = bz
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		q = bz
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bz
	goto a
bM:
	hf = m.G4
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetObject(m, hg, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bN:
	aE = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	if aE == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	x = aE
	cT = g2
	goto bP
bQ:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cU + 1
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto aB
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	U = aF
	cY = b + 64
	cZ = 1
	G = bu
	goto bR
bU:
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = db + 1
ch:
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
ci:
	g6 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aG = y
	e = by
	f = g6
	goto bV
bW:
	ha = m.Env.PyObject_GetAttr(m, j, dd)
	a = m.M
	k = ha
	goto bX
bY:
	hb = m.G12
	if k == hb {
		goto aC
	}
	hc = m.G11
	if k == hc {
		goto aC
	}
	hd = m.G5
	if k != hd {
		goto cj
	}
aC:
	he = m.G12
	dj = base.B2i32(k == he)
	goto au
cj:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if df <= dg {
		dj = dg
		goto au
	}
	ae = df
	af = 742
	goto e
aD:
	eW = 0
	ag = eT
	ah = eW
	ai = eU
	aj = eW
	ak = eV
	goto d
aE:
	eT = g
	eU = 0
	eV = 748
	goto aD
aF:
	bN = 0
	eX = bN
	al = bN
	am = eS
	eY = h
	an = bN
	eZ = 753
	goto at
M:
	eE = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aG
	if aM == 0 {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto P
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	h4 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[95])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(h5)+64))
	if eM != 0 {
		goto ck
	}
	h6 = m.Env.PyObject_Call(m, c, eL, int32(0))
	a = m.M
	J = h6
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if J != 0 {
		goto cl
	}
	q = I
	goto a
aI:
	hR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hS = m.G21
	if hR == hS {
		goto cm
	}
	B = 0
	ac = t
	ei = c9
	ej = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hT = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		et = B
		goto co
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
cp:
	el = m.Env.PyObject_Vectorcall(m, ac, ei, ej, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	if B == 0 {
		goto Q
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if el != 0 {
		goto cq
	}
	et = eq
co:
	eT = et
	eU = 0
	eV = 750
	goto aD
cr:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	I = ed
	ad = d8
	goto M
b4:
	d9 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[92])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[103])))
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bJ, hN)
	a = m.M
	if ab == 0 {
		goto cs
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	t = ab
	goto aI
b5:
	hm = m.Env.PyObject_GetAttr(m, j, do)
	a = m.M
	o = hm
	goto b6
b7:
	hq = m.Env.PyObject_GetAttr(m, o, dq)
	a = m.M
	g = hq
	goto b8
b9:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto cu
	}
	ht = m.G15
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dx, hu)
	a = m.M
	if hv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	dy = Fn10078(m, bC)
	a = m.M
	if dy == 0 {
		goto aE
	}
	p = dy
	goto ax
ca:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz + 1
cv:
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
cw:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	dD = 1
	H = bD
	z = bE
	dE = b + 64
	goto cb
ce:
	hz = m.G5
	if d != hz {
		goto cx
	}
	hA = m.G1
	hB = m.G10
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+55662)
	a = m.M
	hD = m.G5
	dP = hD
cy:
	dQ = 0
	ag = g
	ah = dP
	ai = dQ
	aj = dQ
	ak = 748
	goto d
f:
	hI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G21
	if hI == hJ {
		goto cz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = g
	dZ = -2147483644
	d0 = hK
	d1 = c9
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	hL = m.Env.PyObject_VectorcallDict(m, aa, d1, dZ, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hL
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aI == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d4 {
		goto aM
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5
	if d5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d8 != 0 {
		goto cr
	}
	bP = 0
	bQ = 743
	goto an
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	hH = m.G9
	bG = Fn10068(m, hH, b+68, -2147483647, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	if bG != 0 {
		goto cC
	}
	ag = g
	ah = d
	ai = bF
	aj = 0
	ak = bB
	goto d
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR <= 1073741823 {
		goto cE
	}
	Z = Y
	goto f
cx:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hF = m.G9
	if hE != hF {
		goto cB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if hG == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Z = d
		goto f
	}
	Y = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if Y != 0 {
		goto cD
	}
	dP = d
	goto cy
cE:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		Z = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = Y
	goto f
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto aO
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	Z = bG
	goto f
cz:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV + 1
cF:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cG:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	aa = bH
	dZ = 5
	d0 = aH
	d1 = b + 64
	goto cA
cs:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aQ
	}
	hO = m.G15
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, eb, hP)
	a = m.M
	if hQ != 0 {
		goto cH
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ae = ec
	af = 750
	goto e
aQ:
	bK = Fn10078(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	if bK != 0 {
		t = bK
		goto aI
	}
	ae = 0
	af = 750
	goto e
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cm:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ee + 1
cI:
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	B = bL
	ac = aJ
	ei = b + 64
	ej = 3
	goto cn
cq:
	hU = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[98])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if ev == 0 {
		goto cK
	}
	hW = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	i = hW
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cM
	}
	bP = h
	bQ = 753
	goto an
cK:
	hX = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	i = hX
	goto cL
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hZ = m.G30
	if hY != hZ {
		goto cN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ew <= aK {
		goto aS
	}
	if aK <= ew>>1 {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ex + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(h0+aK<<2))) = h
k:
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if eD <= 1073741823 {
		goto cP
	}
	I = h
	ad = h
	goto M
cN:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bM = 0
	aL = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483646), bM)
	a = m.M
	if aL == bM {
		eS = bM
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto k
aS:
	ey = 0
	h1 = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ey <= h1 {
		goto k
	}
	eS = ey
	goto aF
cP:
	*(*int32)(unsafe.Add(a, uint32(h))) = eD + 1
	I = h
	ad = h
	goto M
ck:
	h7 = m.G1
	h8 = m.Env.Py_EnterRecursiveCall(m, h7+12646)
	a = m.M
	if h8 != 0 {
		goto aU
	}
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, c, eL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		J = eN
		goto aG
	}
	h9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h9 != 0 {
		goto aU
	}
	ia = m.G1
	ib = m.G14
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetString(m, ic, ia+45831)
	a = m.M
aU:
	J = 0
	goto aG
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(eQ <= 1073741823) {
		r = ad
		s = I
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eR
	if eR != 0 {
		r = ad
		s = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = ad
	s = I
	goto c
b0:
	ig = m.G1
	ih = m.Env.Py_EnterRecursiveCall(m, ig+12646)
	a = m.M
	if ih != 0 {
		goto aV
	}
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		l = fj
		goto ao
	}
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto aV
	}
	ij = m.G1
	ik = m.G14
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+45831)
	a = m.M
aV:
	l = 0
	goto ao
b1:
	iq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bR = iq
	goto b2
b3:
	if K == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fs
	if L == fs {
		goto T
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto T
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fv
	if N == fv {
		goto U
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	fy = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aG
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fz
	if aQ == fz {
		goto V
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fA {
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fB
	if fB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fG = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if !(fH <= 1073741823) {
		r = fG
		s = C
		goto c
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	r = fI
	s = C
	goto c
}
