//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p53"
	"unsafe"
)

func Fn2334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, g3, d, g4, bG, bH, cq, g5, g6, S, bb, g7, g8, g9, bc, cr int32
	var E, cs, e, ct, bd, ha, hb, hc, cu, cv, hd, be, cw, he, ay, cx int32
	var hf, hg, bf, bg, cy, hh, hi, cz, cA, cB, bh, hj, cC, cD, B, bi int32
	var bI, bJ, b, f, k, g, l, h, q, T, p, i, y, j, F, x int32
	var hk, hl, cE, hm, bK, cF, bL, cG, bM, cH, bN, cI, cJ, hn, ho, hp int32
	var cK, cL, cM, cN, cO, bO, hq, bP, cP, cQ, az, hr, H, cR, cS, cT int32
	var bj, cU, hs, ht, U, hu, hv, hw, hx, hy, cV, cW, cX, r, cY, aA int32
	var bQ, cZ, c0, hz, aB, V, bR, C, I, aC, J, K, c1, hA, n, c2 int32
	var c3, c4, c5, c6, hB, hC, s, c7, c8, bk, an, c9, hD, hE, da, db int32
	var bl, dc, hF, bS, bm, dd, hG, de, bT, df, dg, aD, hH, hI, hJ, hK int32
	var bU, dh, di, hL, hM, hN, bn, dj, bo, dk, bV, dl, dm, dn, do, bW int32
	var aE, aF, aG, dp, dq, D, bp, dr, ds, hO, hP, bq, ao, dt, hQ, ap int32
	var hR, aH, du, hS, hT, dv, dw, dx, dy, dz, dA, v, t, u, dB, dC int32
	var dD, dE, dF, dG, hU, hV, hW, hX, dH, dI, dJ, dK, dL, hY, hZ, G int32
	var dM, dN, bX, dO, dP, h0, h1, aq, dQ, bY, dR, dS, dT, h2, h3, ar int32
	var dU, dV, dW, dX, h4, h5, as, dY, dZ, d0, d1, br, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, z, ea, eb, ec, ed, h6, h7, L, ee, ef, eg, eh int32
	var bs, ei, h8, h9, ej, ek, el, ia, ib, bZ, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, b0, b1, b2, eC, eD, ic int32
	var id, ie, ig, ih, eE, b3, b4, b5, b6, b7, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var b8, b9, aI, c, A, eR, eS, eT, eU, eV, eW, ii, ij, at, ca, eX int32
	var eY, eZ, ik, il, im, in, io, ip, iq, ir, e0, e1, is, au, av, w int32
	var e2, e3, e4, cb, e5, it, e6, iu, iv, iw, ix, aJ, cc, e7, e8, iy int32
	var e9, iz, iA, iB, iC, iD, fa, iE, fb, iF, aK, fc, iG, fd, iH, fe int32
	var iI, iJ, iK, iL, aL, cd, ff, fg, iM, fh, iN, iO, iP, iQ, iR, fi int32
	var iS, fj, iT, aM, fk, iU, fl, iV, iW, iX, iY, fm, iZ, i0, i1, fn int32
	var i2, aN, ce, fo, fp, i3, fq, i4, i5, i6, i7, i8, fr, i9, fs, ja int32
	var aO, ft, fu, jb, fv, cf, fw, cg, jc, ch, aP, jd, aQ, je, N, fx int32
	var fy, fz, bD, fA, jf, jg, jh, ji, jj, jk, jl, Q, fB, fC, fD, jm int32
	var jn, aw, ci, fE, fF, fG, jo, jp, jq, jr, js, jt, ju, jv, fH, fI int32
	var jw, ax, W, X, aR, fJ, fK, fL, fM, fN, fO, fP, fQ, bE, aS, cj int32
	var fR, fS, fT, ck, cl, cm, cn, co, fU, o, Y, Z, O, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, fV, fW, aT, fX, fY, aU int32
	var fZ, f0, f1, f2, f3, aV, aW, f4, f5, f6, aX, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, P, R, bF, gW, gX, gY, a9, ba int32
	var jx, jy, jz, gZ, g0, jA, jB, g1, g2 int64
	var jC, jD float64
	_, _, _, _, _, _, _ = g9, hc, hy, hK, hN, ih, jk
	cp = 0
	g3 = m.G0
	d = g3 - 144
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = cp
	g4 = m.G1
	jx = *(*int64)(unsafe.Add(a, uint32(g4)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = jx
	if l3 == cp {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto d
	}
	if bG == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(d+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bd + 35639
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bd + 2681
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bd + 89434
	ha = m.G13
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, bd+88888, d+80)
	a = m.M
d:
	gY = m.G1
	Fn2215(m, gY+35612, 199, gY+741)
	a = m.M
	a9 = d
	ba = 0
i:
	m.G0 = a9 + 144
	return ba
e:
	bF = *(*int32)(unsafe.Add(a, uint32(P)+132))
	if bF == 0 {
		a9 = P
		ba = R
		goto i
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gW {
		a9 = P
		ba = R
		goto i
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gX
	if gX != 0 {
		a9 = P
		ba = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	a9 = P
	ba = R
	goto i
aP:
	hd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[1])))
	cw = *(*int32)(unsafe.Add(a, uint32(be)))
	if cw <= 1073741823 {
		goto aQ
	}
	bf = be
	bg = be
U:
	cy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hh = m.G20
	if cy == hh {
		goto aR
	}
	hi = m.G21
	if cy != hi {
		goto aS
	}
aR:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cA {
		B = E
		bi = cz
		bI = cz
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cA + 1
	cB = 0
	B = E
	bi = cB
	bI = cB
V:
	bJ = 0
	f = bf
	g = bJ
	h = bJ
	T = bg
	i = bI
	j = 1
	x = bJ
	b = f
	k = g
	l = h
	q = T
	p = i
	y = j
	F = x
a:
	if bi != 0 {
		goto aT
	}
	hk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hl = m.G20
	cE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if hk != hl {
		goto aU
	}
	if cE <= p {
		goto j
	}
	hm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(hm+p<<2)))
	cF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if cF < 1073741824 {
		bM = bK
		cH = cF
		goto W
	}
	bN = bK
X:
	c = bN
	A = p + 1
aV:
	if k == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto s
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eT + 1
aW:
	if l == 0 {
		goto t
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eU {
		goto t
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eV
	if eV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ii = m.G26
	ij = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[2])))
	if eW != ii {
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ca&1 == 0 {
		goto aY
	}
	eX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eX {
		w = at
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eX + 1
	w = at
Y:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e2 {
		goto Z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e3
	if e3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Z:
	e4 = 1
	if y&e4 == 0 {
		f = w
		g = c
		h = b
		i = A
		j = e4
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	if F == 0 {
		goto u
	}
	cb = 1
	e5 = 0
	it = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[3])))
	if c == e6 {
		f = w
		g = c
		h = b
		i = A
		j = e5
		x = cb
		b = f
		k = g
		l = h
		p = i
		y = j
		F = x
		goto a
	}
	iu = m.G5
	if c == iu {
		goto aZ
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iw = m.G10
	if iv != iw {
		goto a0
	}
	ix = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ix != 1 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = aJ & 32
	e7 = int32(uint32(aJ)>>2) & 7
	if e7 == 1 {
		goto a1
	}
	if e7 != 2 {
		goto a2
	}
	if cc == 0 {
		goto a3
	}
	if aJ&64 != 0 {
		goto a4
	}
	e8 = 28
a5:
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(c+e8))))
	aK = iy
k:
	if aK == 92 {
		f = w
		g = c
		h = b
		i = A
		j = e5
		x = cb
		b = f
		k = g
		l = h
		p = i
		y = j
		F = x
		goto a
	}
u:
	iH = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[4])))
	if c == fe {
		goto l
	}
	iI = m.G5
	if c == iI {
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iK = m.G10
	if iJ != iK {
		goto a6
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iL != 1 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = aL & 32
	ff = int32(uint32(aL)>>2) & 7
	if ff == 1 {
		goto a7
	}
	if ff != 2 {
		goto a8
	}
	if cd == 0 {
		goto a9
	}
	if aL&64 != 0 {
		goto ba
	}
	fg = 28
bb:
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(c+fg))))
	aM = iM
n:
	if aM == 34 {
		goto l
	}
m:
	iY = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[5])))
	if c == fm {
		cf = 1
		goto aa
	}
	iZ = m.G5
	if c == iZ {
		f = w
		g = c
		h = b
		i = A
		j = 1
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i1 = m.G10
	if i0 != i1 {
		goto bc
	}
	fn = 1
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i2 != fn {
		f = w
		g = c
		h = b
		i = A
		j = fn
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = aN & 32
	fo = int32(uint32(aN)>>2) & 7
	if fo == 1 {
		goto bd
	}
	if fo != 2 {
		goto be
	}
	if ce == 0 {
		goto bf
	}
	if aN&64 != 0 {
		goto bg
	}
	fp = 28
bh:
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+fp))))
	aO = i3
o:
	ft = 1
	if aO != 59 {
		f = w
		g = c
		h = b
		i = A
		j = ft
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	cf = ft
aa:
	if F != 0 {
		f = w
		g = c
		h = b
		i = A
		j = 1
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	if cf == 0 {
		f = w
		g = c
		h = b
		i = A
		j = 1
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fw)+56))
	if cg == 0 {
		goto ab
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if jc == 0 {
		goto ab
	}
	ch = 212
	aP = 0
	jd = m.G5
	aQ = m.Env.PySlice_New(m, q, b, jd)
	a = m.M
	if aQ == aP {
		W = aP
		X = ch
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	N = m.T0[je].(func(*base.Module, int32, int32) int32)(m, E, aQ)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fx {
		goto ac
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fy
	if fy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ac:
	if N == 0 {
		W = aP
		X = ch
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fz <= bD {
		goto ad
	}
	if bD <= fz>>1 {
		goto ad
	}
	fA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fA {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fA + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bD + 1
	jf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jf+bD<<2))) = N
bj:
	fB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fB {
		goto ae
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fC
	if fC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jm = m.G26
	jn = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[2])))
	if fD != jm {
		goto bk
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ci&1 == 0 {
		goto bl
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fE {
		aS = aw
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fE + 1
	aS = aw
af:
	cj = 0
	fR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fR {
		f = w
		g = c
		h = b
		T = aS
		i = A
		j = 1
		x = cj
		b = f
		k = g
		l = h
		q = T
		p = i
		y = j
		F = x
		goto a
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fS
	if fS != 0 {
		f = w
		g = c
		h = b
		T = aS
		i = A
		j = 1
		x = cj
		b = f
		k = g
		l = h
		q = T
		p = i
		y = j
		F = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = w
	g = c
	h = b
	T = aS
	i = A
	j = 1
	x = cj
	b = f
	k = g
	l = h
	q = T
	p = i
	y = j
	F = x
	goto a
bm:
	if S == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cu {
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cv
	if cv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
v:
	cs = 0
	e = m.Env.PyList_New(m, cs)
	a = m.M
	if e != 0 {
		goto aP
	}
	ct = m.G1
	Fn2215(m, ct+35612, 201, ct+741)
	a = m.M
	P = d
	R = cs
	goto e
S:
	if l2 != 1 {
		goto aO
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cr {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cr + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = bc
	E = bc
	goto v
T:
	g5 = m.G1
	g6 = Fn2322(m, l3, l1+l2<<2, d+136, d+132, l2, bG, g5+35639)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if g6 < 0 {
		goto bm
	}
	if l2 != 0 {
		E = S
		goto v
	}
	if S != 0 {
		E = S
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bb + 35639
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = bb + 2681
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = bb + 89434
	g7 = m.G13
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, bb+88888, d+112)
	a = m.M
	goto d
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cq {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cq + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = bH
	goto T
aQ:
	*(*int32)(unsafe.Add(a, uint32(be))) = cw + 1
	he = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[1])))
	cx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if !(cx <= 1073741823) {
		bf = ay
		bg = ay
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cx + 1
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[1])))
	bf = hg
	bg = ay
	goto U
ag:
	gC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gC {
		goto ah
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if a6 == 0 {
		goto w
	}
	gE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gE {
		goto w
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gF
	if gF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
w:
	if a2 == 0 {
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gG {
		goto x
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gH
	if gH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
x:
	if a1 == 0 {
		goto y
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gI {
		goto y
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gJ
	if gJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
y:
	if aY == 0 {
		goto z
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gK {
		goto z
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gL
	if gL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
z:
	if a5 == 0 {
		goto A
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gM {
		goto A
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gN
	if gN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
A:
	if a7 == 0 {
		goto B
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gO {
		goto B
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gP
	if gP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
B:
	if a4 == 0 {
		goto C
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gQ {
		goto C
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gR
	if gR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
C:
	if a8 == 0 {
		goto D
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gS {
		goto D
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gT
	if gT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
D:
	if aZ == 0 {
		P = a0
		R = a3
		goto e
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gU {
		P = a0
		R = a3
		goto e
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gV
	if gV != 0 {
		P = a0
		R = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	P = a0
	R = a3
	goto e
ai:
	aY = gt
	aZ = gu
	a0 = d
	a1 = gv
	a2 = gw
	a3 = 0
	a4 = gx
	a5 = gy
	a6 = gz
	a7 = gA
	a8 = gB
	goto ag
aj:
	gs = m.G1
	Fn2215(m, gs+35612, gr, gs+741)
	a = m.M
	gt = gh
	gu = gi
	gv = gj
	gw = gk
	gx = gl
	gy = gm
	gz = gn
	gA = gp
	gB = gq
	goto ai
ak:
	if aT == 0 {
		goto E
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f7 {
		goto E
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = f8
	if f8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
E:
	if aX == 0 {
		goto F
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f9 {
		goto F
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ga
	if ga != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
F:
	if aV == 0 {
		goto G
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gb {
		goto G
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gc
	if gc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
G:
	if aW == 0 {
		goto H
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gd {
		goto H
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ge
	if ge != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
H:
	if aU == 0 {
		goto I
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gf {
		goto I
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg
	if gg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
I:
	gh = f0
	gi = fY
	gj = fX
	gk = fZ
	gl = f6
	gm = f4
	gn = f1
	gp = f5
	gq = f2
	gr = f3
	goto aj
c:
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		goto al
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
al:
	aT = Y
	fX = Z
	fY = al
	aU = am
	fZ = aa
	f0 = ac
	f1 = ag
	f2 = ah
	f3 = ak
	aV = ad
	aW = aj
	f4 = af
	f5 = ae
	f6 = ab
	aX = ai
	goto ak
am:
	fU = 204
	o = 0
	if cm == o {
		aT = ck
		fX = cl
		fY = o
		aU = o
		fZ = cn
		f0 = o
		f1 = co
		f2 = o
		f3 = fU
		aV = o
		aW = o
		f4 = o
		f5 = o
		f6 = o
		aX = o
		goto ak
	}
	Y = ck
	Z = cl
	O = cm
	aa = cn
	ab = o
	ac = o
	ad = o
	ae = o
	af = o
	ag = co
	ah = o
	ai = o
	aj = o
	ak = fU
	al = o
	am = o
	goto c
aS:
	bh = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if bh != 0 {
		goto bp
	}
	cD = 0
bq:
	ck = cD
	cl = 0
	cm = bf
	cn = 0
	co = bg
	goto am
bp:
	hj = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(hj)+112))
	if cC != 0 {
		B = bh
		bi = cC
		bI = -1
		goto V
	}
	cD = bh
	goto bq
j:
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto an
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cM {
		goto ao
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	if cN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(cO)+56))
	if bO == 0 {
		goto ap
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if hq == 0 {
		goto ap
	}
	bP = 0
	cP = 214
	cQ = m.G5
	az = m.Env.PySlice_New(m, q, cQ, cQ)
	a = m.M
	if az == bP {
		b8 = bP
		b9 = cP
		goto J
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	H = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, E, az)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cR {
		goto aq
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cS
	if cS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	if H == 0 {
		b8 = bP
		b9 = cP
		goto J
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cT <= bj {
		goto ar
	}
	if bj <= cT>>1 {
		goto ar
	}
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cU {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cU + 1
br:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bj + 1
	hs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(hs+bj<<2))) = H
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto as
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	cX = 0
	r = m.Env.PyList_New(m, cX)
	a = m.M
	if r != 0 {
		goto bt
	}
	cY = m.G1
	Fn2215(m, cY+35612, 216, cY+741)
	a = m.M
	aA = 0
	gt = cX
	gu = aA
	gv = k
	gw = l
	gx = aA
	gy = aA
	gz = q
	gA = aA
	gB = aA
	goto ai
aT:
	cI = m.T0[bi].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cI != 0 {
		c = cI
		A = p
		goto aV
	}
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto j
	}
	hn = m.G37
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = Fn2241(m, cJ, ho)
	a = m.M
	if hp != 0 {
		goto bu
	}
	ck = B
	cl = k
	cm = b
	cn = l
	co = q
	goto am
W:
	*(*int32)(unsafe.Add(a, uint32(bM))) = cH + 1
	bN = bM
	goto X
aU:
	if cE <= p {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B+16+p<<2)))
	cG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cG {
		bN = bL
		goto X
	}
	bM = bL
	cH = cG
	goto W
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
J:
	aI = 0
	gh = aI
	gi = b8
	gj = k
	gk = l
	gl = aI
	gm = aI
	gn = q
	gp = aI
	gq = aI
	gr = b9
	goto aj
at:
	eQ = 0
	Y = eF
	Z = k
	O = eG
	aa = l
	ab = eH
	ac = eI
	ad = eQ
	ae = eJ
	af = eK
	ag = q
	ah = eL
	ai = eQ
	aj = eM
	ak = eN
	al = eO
	am = eP
	goto c
p:
	eF = bt
	eG = bu
	eH = bv
	eI = bw
	eJ = bx
	eK = by
	eL = bz
	eM = 0
	eN = bA
	eO = bB
	eP = bC
	goto at
K:
	bt = 0
	bu = e
	bv = b3
	bw = r
	bx = b4
	by = n
	bz = b5
	bA = b6
	bB = b7
	bC = an
	goto p
L:
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto au
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eD
	if eD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	ic = Fn2337(m)
	a = m.M
	if ic != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = b0
	id = m.G1
	ie = m.G38
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, id+37992, d+64)
	a = m.M
bv:
	eE = 0
	Y = 0
	Z = k
	O = e
	aa = l
	ab = I
	ac = r
	ad = b1
	ae = J
	af = n
	ag = q
	ah = K
	ai = ao
	aj = eE
	ak = bk
	al = C
	am = eE
	goto c
av:
	b3 = v
	b4 = t
	b5 = u
	b6 = bX
	b7 = C
	goto K
aw:
	bt = et
	bu = eu
	bv = ev
	bw = ew
	bx = ex
	by = ey
	bz = ez
	bA = eA
	bB = eB
	bC = 0
	goto p
ap:
	hu = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hu
	hv = m.G1
	hw = m.G13
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, hv+52105, d+16)
	a = m.M
	b8 = 0
	b9 = 214
	goto J
ar:
	ht = m.Env.PyList_Append(m, e, H)
	a = m.M
	if ht != -1 {
		goto bs
	}
	U = 0
	et = U
	eu = H
	ev = U
	ew = U
	ex = U
	ey = U
	ez = U
	eA = 214
	eB = U
	goto aw
bt:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		c0 = bQ
		goto bw
	}
	cZ = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	c0 = cZ
bw:
	hz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= hz {
		goto bx
	}
	aB = 0
	bZ = c0
	em = aB
	en = aB
	eo = aB
	ep = aB
	eq = aB
by:
	if 1073741823 < bZ {
		goto ax
	}
	er = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	if er != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = es + 1
bz:
	aY = r
	aZ = em
	a0 = d
	a1 = k
	a2 = l
	a3 = r
	a4 = en
	a5 = eo
	a6 = q
	a7 = ep
	a8 = eq
	goto ag
bx:
	V = 0
	bR = V
	C = V
	I = V
	aC = V
	J = V
	K = V
	c1 = V
bA:
	hA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(hA+bR)))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c2 + 1
bB:
	if aC == 0 {
		goto M
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c5 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c5 + 1
bC:
	c6 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = n
	s = m.Env.PyObject_VectorcallMethod(m, hC, d+136, int32(-2147483646), int32(0))
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto ay
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	bk = 218
	an = 0
	if s != 0 {
		goto bD
	}
	b3 = I
	b4 = J
	b5 = K
	b6 = bk
	b7 = C
	goto K
bE:
	ib = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = ib
	em = z
	en = v
	eo = n
	ep = t
	eq = u
	goto by
bD:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hD = m.G21
	if c9 == hD {
		goto bF
	}
	hE = m.G20
	if c9 != hE {
		goto bG
	}
	da = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if da != 3 {
		aD = da
		goto az
	}
	db = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dc {
		bS = db
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dc + 1
	hF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bS = hF
bH:
	bm = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dd {
		de = bS
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dd + 1
	hG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	de = hG
bI:
	bT = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = *(*int32)(unsafe.Add(a, uint32(bT)))
	if df <= 1073741823 {
		dm = df
		dn = bm
		do = bl
		bW = bT
		goto aA
	}
	aE = bm
	aF = bl
	aG = bT
aB:
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dp {
		v = aE
		t = aF
		u = aG
		goto q
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dq
	if dq == 0 {
		dx = s
		dy = aE
		dz = aF
		dA = aG
		goto aC
	}
	v = aE
	t = aF
	u = aG
q:
	if J == 0 {
		goto N
	}
	dB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dB {
		goto N
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dC
	if dC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	if I == 0 {
		goto O
	}
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		goto O
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	if dE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if K == 0 {
		goto P
	}
	dF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dF {
		goto P
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dG
	if dG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	hU = m.G11
	if v == hU {
		goto aD
	}
	hV = m.G12
	if v == hV {
		goto aD
	}
	hW = m.G5
	if v != hW {
		goto bJ
	}
aD:
	hX = m.G11
	dJ = base.B2i32(v == hX)
bK:
	if dJ == 0 {
		goto bL
	}
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dK + 1
bM:
	dL = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = t
	G = m.Env.PyObject_VectorcallMethod(m, hZ, d+136, int32(-2147483646), int32(0))
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		goto aE
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aE:
	bX = 219
	if G == 0 {
		goto av
	}
	dO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dO {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dO + 1
bN:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = dP
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = G
	aq = m.Env.PyObject_VectorcallMethod(m, h1, d+136, int32(-2147483647), dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dQ {
		goto Q
	}
	bY = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bY
	if bY != 0 {
		dS = bY
		goto bO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto Q
	}
	dS = dR
bO:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	if aq == 0 {
		goto av
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[6])))
	ar = m.Env.PyNumber_Add(m, aq, h3)
	a = m.M
	if ar != 0 {
		goto bP
	}
	eF = 0
	eG = e
	eH = v
	eI = r
	eJ = t
	eK = n
	eL = u
	eM = aq
	eN = bX
	eO = C
	eP = an
	goto at
aC:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	v = dy
	t = dz
	u = dA
	goto q
bQ:
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto aF
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(hP)+112))
	ao = m.T0[bq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ao != 0 {
		goto bR
	}
	dt = 0
	b0 = hO + 18628
	b1 = dt
	b2 = dt
	goto L
r:
	bt = s
	bu = e
	bv = I
	bw = r
	bx = J
	by = n
	bz = K
	bA = bk
	bB = C
	bC = bp
	goto p
bG:
	D = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if D != 0 {
		goto bQ
	}
	bp = an
	goto r
aA:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dm + 1
	aE = dn
	aF = do
	aG = bW
	goto aB
bS:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dj {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dj + 1
bT:
	bo = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dk + 1
bU:
	bV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741824 <= dl {
		aE = bo
		aF = bn
		aG = bV
		goto aB
	}
	dm = dl
	dn = bo
	do = bn
	bW = bV
	goto aA
az:
	if aD < 4 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	hH = m.G1
	hI = m.G38
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, hH+88972, d+32)
	a = m.M
	bp = an
	goto r
bF:
	dg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dg == 3 {
		goto bS
	}
	aD = dg
	goto az
bV:
	bU = 0
	if aD < bU {
		bp = bU
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aD
	dh = m.G1
	if aD == 1 {
		goto bW
	}
	di = 18628
bX:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dh + di
	hL = m.G38
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, dh+37992, d+48)
	a = m.M
	bp = bU
	goto r
bW:
	di = 89434
	goto bX
bR:
	hQ = m.G1
	ap = m.T0[bq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ap == 0 {
		b0 = hQ + 89434
		b1 = 0
		b2 = 1
		goto L
	}
	hR = m.G1
	aH = m.T0[bq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if aH == 0 {
		b0 = hR + 18628
		b1 = ap
		b2 = 2
		goto L
	}
	du = 0
	hS = m.T0[bq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	hT = Fn2335(m, hS, 3)
	a = m.M
	if !(du <= hT) {
		Y = du
		Z = k
		O = e
		aa = l
		ab = I
		ac = r
		ad = ap
		ae = J
		af = n
		ag = q
		ah = K
		ai = ao
		aj = aH
		ak = bk
		al = C
		am = D
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		v = ap
		t = ao
		u = aH
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		v = ap
		t = ao
		u = aH
		goto q
	}
	dx = D
	dy = ap
	dz = ao
	dA = aH
	goto aC
bJ:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto bK
	}
	et = dH
	eu = e
	ev = v
	ew = r
	ex = t
	ey = n
	ez = u
	eA = 219
	eB = C
	goto aw
f:
	if C == 0 {
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ea {
		goto R
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eb
	if eb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	ec = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ec {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ec + 1
bY:
	ed = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = z
	L = m.Env.PyObject_VectorcallMethod(m, h7, d+136, int32(-2147483646), int32(0))
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ee {
		goto aG
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ef
	if ef != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	eg = 220
	if L != 0 {
		goto bZ
	}
	b3 = v
	b4 = t
	b5 = u
	b6 = eg
	b7 = z
	goto K
bL:
	d9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d9 {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = d9 + 1
	z = n
	goto f
bP:
	dU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dU {
		goto aH
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dV
	if dV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aH:
	dW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dW {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dW + 1
b0:
	dX = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = u
	as = m.Env.PyObject_VectorcallMethod(m, h5, d+136, int32(-2147483646), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto aI
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	if as != 0 {
		goto b1
	}
	d0 = 0
	d2 = d0
	d3 = d0
	d4 = an
b2:
	Y = d2
	Z = k
	O = e
	aa = l
	ab = v
	ac = r
	ad = 0
	ae = t
	af = n
	ag = q
	ah = u
	ai = ar
	aj = d3
	ak = bX
	al = C
	am = d4
	goto c
b3:
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d5 {
		goto aJ
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d6
	if d6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d7 {
		z = br
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d8
	if d8 != 0 {
		z = br
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	z = br
	goto f
b1:
	d1 = 0
	br = Fn2336(m, ar, as, d1)
	a = m.M
	if br != 0 {
		goto b3
	}
	d2 = d1
	d3 = as
	d4 = 0
	goto b2
bZ:
	eh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if eh <= bs {
		goto aK
	}
	if bs <= eh>>1 {
		goto aK
	}
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ei + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bs + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(h8+bs<<2))) = L
b5:
	ej = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ej {
		goto aL
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ek
	if ek != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	el = c1 + 1
	ia = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if el < ia {
		bR = bR + 4
		C = z
		I = v
		aC = n
		J = t
		K = u
		c1 = el
		goto bA
	}
	goto bE
aK:
	h9 = m.Env.PyList_Append(m, r, L)
	a = m.M
	if h9 != -1 {
		goto b5
	}
	bt = L
	bu = e
	bv = v
	bw = r
	bx = t
	by = n
	bz = u
	bA = eg
	bB = z
	bC = an
	goto p
l:
	fT = 1
	f = w
	g = c
	h = b
	i = A
	j = fT
	x = F ^ fT
	b = f
	k = g
	l = h
	p = i
	y = j
	F = x
	goto a
aM:
	bE = 0
	Y = B
	Z = c
	O = fJ
	aa = b
	ab = fK
	ac = fL
	ad = bE
	ae = fM
	af = fN
	ag = q
	ah = fO
	ai = bE
	aj = bE
	ak = fP
	al = fQ
	am = bE
	goto c
g:
	if au != 0 {
		w = au
		goto Y
	}
	av = 0
	fJ = b
	fK = av
	fL = av
	fM = av
	fN = av
	fO = av
	fP = 204
	fQ = av
	goto aM
b6:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eY != 0 {
		goto b7
	}
	e1 = e0
b8:
	is = m.Env.PyLong_FromLong(m, e1+1)
	a = m.M
	au = is
	goto g
aX:
	ip = m.G27
	if eW != ip {
		goto b9
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+8))
	iq = m.Env.PyFloat_FromDouble(m, base.F64_add(jC, float64(1)))
	a = m.M
	au = iq
	goto g
aY:
	eY = ca & 2
	eZ = int32(uint32(ca) >> 3)
	if eZ == 1 {
		goto b6
	}
	if eZ != 2 {
		goto ca
	}
	jy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	jz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	gZ = jy<<30 | jz
	if eY != 0 {
		goto cb
	}
	g0 = gZ
cc:
	ik = m.Env.PyLong_FromLongLong(m, g0+1)
	a = m.M
	au = ik
	goto g
ca:
	il = m.G26
	im = *(*int32)(unsafe.Add(a, uint32(il)+48))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.T0[in].(func(*base.Module, int32, int32) int32)(m, b, at)
	a = m.M
	au = io
	goto g
cb:
	g0 = 0 - gZ
	goto cc
b9:
	ir = m.Env.PyNumber_Add(m, b, at)
	a = m.M
	au = ir
	goto g
b7:
	e1 = 0 - e0
	goto b8
b:
	aR = 0
	fJ = w
	fK = aR
	fL = W
	fM = aR
	fN = aR
	fO = aR
	fP = X
	fQ = aR
	goto aM
aZ:
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[4])))
	iX = m.G5
	if iW == iX {
		goto l
	}
	goto m
a0:
	fc = 0
	iG = m.Env.PyObject_RichCompare(m, c, e6, int32(2))
	a = m.M
	fd = Fn2338(m, iG)
	a = m.M
	if fc <= fd {
		goto cd
	}
	W = fc
	X = 207
	goto b
a2:
	if cc == 0 {
		goto ce
	}
	if aJ&64 != 0 {
		goto cf
	}
	fa = 28
cg:
	fb = c + fa
ch:
	iF = *(*int32)(unsafe.Add(a, uint32(fb)))
	aK = iF
	goto k
a3:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(iC))))
	aK = iD
	goto k
a1:
	if cc == 0 {
		goto ci
	}
	if aJ&64 != 0 {
		goto cj
	}
	e9 = 28
ck:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c+e9))))
	aK = iz
	goto k
a4:
	e8 = 20
	goto a5
ci:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA))))
	aK = iB
	goto k
cj:
	e9 = 20
	goto ck
ce:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fb = iE
	goto ch
cf:
	fa = 20
	goto cg
cd:
	if fd != 0 {
		f = w
		g = c
		h = b
		i = A
		j = 0
		x = cb
		b = f
		k = g
		l = h
		p = i
		y = j
		F = x
		goto a
	}
	goto u
a6:
	fk = 0
	iU = m.Env.PyObject_RichCompare(m, c, fe, int32(2))
	a = m.M
	fl = Fn2338(m, iU)
	a = m.M
	if fk <= fl {
		goto cl
	}
	W = fk
	X = 209
	goto b
a8:
	if cd == 0 {
		goto cm
	}
	if aL&64 != 0 {
		goto cn
	}
	fi = 28
co:
	fj = c + fi
cp:
	iT = *(*int32)(unsafe.Add(a, uint32(fj)))
	aM = iT
	goto n
a9:
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	aM = iR
	goto n
a7:
	if cd == 0 {
		goto cq
	}
	if aL&64 != 0 {
		goto cr
	}
	fh = 28
cs:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(c+fh))))
	aM = iN
	goto n
ba:
	fg = 20
	goto bb
cq:
	iO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	aM = iP
	goto n
cr:
	fh = 20
	goto cs
cm:
	iS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fj = iS
	goto cp
cn:
	fi = 20
	goto co
cl:
	if fl == 0 {
		goto m
	}
	goto l
bc:
	fu = 0
	jb = m.Env.PyObject_RichCompare(m, c, fm, int32(2))
	a = m.M
	fv = Fn2338(m, jb)
	a = m.M
	if fu <= fv {
		cf = fv
		goto aa
	}
	W = fu
	X = 211
	goto b
be:
	if ce == 0 {
		goto ct
	}
	if aN&64 != 0 {
		goto cu
	}
	fr = 28
cv:
	fs = c + fr
cw:
	ja = *(*int32)(unsafe.Add(a, uint32(fs)))
	aO = ja
	goto o
bf:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(i7))))
	aO = i8
	goto o
bd:
	if ce == 0 {
		goto cx
	}
	if aN&64 != 0 {
		goto cy
	}
	fq = 28
cz:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+fq))))
	aO = i4
	goto o
bg:
	fp = 20
	goto bh
cx:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	aO = i6
	goto o
cy:
	fq = 20
	goto cz
ct:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fs = i9
	goto cw
cu:
	fr = 20
	goto cv
ad:
	jl = m.Env.PyList_Append(m, e, N)
	a = m.M
	if jl != -1 {
		goto bj
	}
	Q = 0
	Y = B
	Z = c
	O = w
	aa = b
	ab = Q
	ac = aP
	ad = Q
	ae = Q
	af = Q
	ag = q
	ah = Q
	ai = N
	aj = Q
	ak = ch
	al = Q
	am = Q
	goto c
ab:
	jg = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = jg
	jh = m.G1
	ji = m.G13
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_Format(m, jj, jh+52105, d)
	a = m.M
	W = 0
	X = 212
	goto b
h:
	if ax != 0 {
		aS = ax
		goto af
	}
	W = aP
	X = 213
	goto b
cA:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fF != 0 {
		goto cB
	}
	fI = fH
cC:
	jw = m.Env.PyLong_FromLong(m, fI+1)
	a = m.M
	ax = jw
	goto h
bk:
	jt = m.G27
	if fD != jt {
		goto cD
	}
	jD = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ju = m.Env.PyFloat_FromDouble(m, base.F64_add(jD, float64(1)))
	a = m.M
	ax = ju
	goto h
bl:
	fF = ci & 2
	fG = int32(uint32(ci) >> 3)
	if fG == 1 {
		goto cA
	}
	if fG != 2 {
		goto cE
	}
	jA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	jB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	g1 = jA<<30 | jB
	if fF != 0 {
		goto cF
	}
	g2 = g1
cG:
	jo = m.Env.PyLong_FromLongLong(m, g2+1)
	a = m.M
	ax = jo
	goto h
cE:
	jp = m.G26
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+48))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.T0[jr].(func(*base.Module, int32, int32) int32)(m, b, aw)
	a = m.M
	ax = js
	goto h
cF:
	g2 = 0 - g1
	goto cG
cD:
	jv = m.Env.PyNumber_Add(m, b, aw)
	a = m.M
	ax = jv
	goto h
cB:
	fI = 0 - fH
	goto cC
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, bV, fr, aD, bW, bb, bX, bc, bY, fs, bZ, ft, bd, b0, be int32
	var b1, aE, fu, fv, fw, fx, b2, fy, b3, bf, bg, b4, fz, b5, b6, bh int32
	var F, G, fA, fB, fC, fD, b7, o, e, p, c, b8, fE, b9, ca, fF int32
	var fG, fH, fI, cb, fJ, cc, bi, fK, cd, ce, fL, fM, fN, cf, fO, fP int32
	var cg, ch, aF, ci, fQ, bj, aG, cj, fR, ck, aH, cl, cm, T, fS, fT int32
	var fU, fV, bk, cn, co, cp, fW, fX, fY, U, cq, V, cr, W, cs, f int32
	var fZ, aI, H, f0, bl, f1, bm, f2, ct, f3, f4, cu, cv, q, w, t int32
	var cw, cx, bn, f5, cy, f6, cz, f7, f8, cA, cB, cC, cD, cE, A, f9 int32
	var ga, gb, cF, cG, cH, aJ, bo, gc, gd, ge, cI, cJ, gf, gg, h, cK int32
	var cL, cM, cN, gh, gi, X, cO, bp, cP, cQ, cR, cS, cT, cU, gj, cV int32
	var gk, cW, bq, cX, gl, gm, cY, cZ, aK, c0, gn, br, aL, c1, gp, c2 int32
	var aM, c3, c4, Y, gq, gr, gs, gt, bs, c5, c6, c7, gu, gv, gw, Z int32
	var c8, aa, c9, ab, da, g, gx, aN, bt, gy, db, ac, gz, bu, gA, dc int32
	var gB, gC, dd, de, r, x, s, df, dg, bv, gD, dh, gE, di, gF, gG int32
	var dj, dk, dl, dm, aO, gH, bw, B, gI, dn, bx, do, by, dp, gJ, I int32
	var J, K, dq, aP, dr, gK, ds, dt, C, gL, gM, du, dv, dw, dx, dy int32
	var gN, ad, gO, gP, gQ, bz, dz, dA, D, gR, dB, gS, dC, gT, gU, y int32
	var bA, aQ, bB, bC, gV, aR, gW, gX, gY, dD, z, dE, dF, dG, gZ, g0 int32
	var dH, bD, g1, g2, dI, dJ, dK, dL, dM, ae, dN, dO, dP, dQ, dR, g3 int32
	var g4, L, dS, dT, af, dU, aS, dV, dW, dX, v, dY, ag, aT, aU, aV int32
	var aW, g5, d, g6, dZ, aX, d0, d1, d2, d3, d4, d5, g7, g8, d6, ah int32
	var d7, bE, d8, d9, ea, bF, g9, aY, bG, eb, u, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, E, ha, hb, hc, el, em, en, aZ, bH, hd, he, hf int32
	var eo, ep, hg, hh, i, eq, er, es, et, hi, hj, ai, eu, bI, ev, ew int32
	var ex, bJ, ey, ez, eA, eB, eC, a0, hk, a1, hl, hm, hn, ho, eD, N int32
	var eE, hp, hq, bK, a2, eF, eG, hr, hs, ht, hu, hv, hw, O, hx, eH int32
	var eI, bL, bM, a3, eJ, eK, eL, eM, hy, hz, hA, hB, hC, aj, ak, eN int32
	var eO, eP, eQ, eR, eS, eT, al, am, an, ao, j, k, l, n, bN, bO int32
	var eU, eV, eW, eX, hD, hE, hF, hG, hH, P, Q, R, S, ap, bP, bQ int32
	var bR, bS, aq, bT, eY, eZ, ar, as, at, au, av, a4, e0, e1, aw, e2 int32
	var e3, ax, e4, a5, e5, e6, e7, e8, e9, fa, fb, ay, az, aA, fc, fd int32
	var fe, ff, a6, fg, fh, a7, fi, fj, aB, a8, hI, hJ, hK, a9, fk, fl int32
	var ba, fm, fn, fo, aC int32
	var hL, bU, fp int64
	var hM, hN float64
	_, _, _, _, _, _, _, _, _ = fw, fV, fY, gt, gw, gL, hC, hH, hK
	fq = m.G0
	b = fq - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	bV = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fr
	hL = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hL
	if l3 == 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto g
	}
	if aD == 0 {
		goto H
	}
	bW = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto I
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE + 43553
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE + 18628
	fu = m.G13
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aE+88888, b+96)
	a = m.M
h:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fm {
		goto n
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn
	if fn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
n:
	fo = m.G1
	Fn2755(m, fo+43539, 180, fo+1948)
	a = m.M
	aC = 0
i:
	m.G0 = b + 240
	return aC
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a9 == 0 {
		goto h
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fk {
		goto h
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fl
	if fl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8 + 43553
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a8 + 18628
	hI = m.G13
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, a8+88888, b+128)
	a = m.M
	goto g
ay:
	aB = F + 2
	goto b
az:
	aB = F + 3
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e = *(*int32)(unsafe.Add(a, uint32(b)+164))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	c = Fn2847(m, e, p, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	if c != 0 {
		goto aA
	}
	b8 = 0
	j = b8
	k = p
	l = b8
	n = 182
a:
	ar = j
	as = k
	at = l
	au = 0
	av = n
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if a4 == 0 {
		goto o
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e0 {
		goto o
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e1
	if e1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
o:
	aw = ar
	e2 = at
	e3 = as
	ax = au
	e4 = av
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if a5 == 0 {
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e5 {
		goto p
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e6
	if e6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
p:
	if aw == 0 {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e7 {
		goto q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e8
	if e8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
q:
	if ax == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fa
	if fa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	fb = m.G1
	Fn2755(m, fb+43539, e4, fb+1948)
	a = m.M
	ay = 0
	az = e2
	aA = e3
aC:
	if az == 0 {
		goto s
	}
	fc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fc {
		goto s
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fd
	if fd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	if aA == 0 {
		goto t
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fe {
		goto t
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ff
	if ff != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a6 == 0 {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fg {
		goto u
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fh
	if fh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a7 == 0 {
		aC = ay
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fi {
		aC = ay
		goto i
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fj
	if fj != 0 {
		aC = ay
		goto i
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aC = ay
	goto i
J:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bh = l2
		goto aD
	}
	bf = l2
	bg = b + 160 + l2<<2
	b4 = b3
aE:
	fz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fz == 0 {
		aB = bf
		goto b
	}
	b5 = bf + 1
	b6 = b4 + -1
	if b6 != 0 {
		bf = b5
		bg = bg + 4
		b4 = b6
		goto aE
	}
	bh = b5
aD:
	if uint32(l2+1) < 3 {
		goto j
	}
	F = bh
	G = b + 160 + bh<<2
aF:
	fA = *(*int32)(unsafe.Add(a, uint32(G)))
	if fA == 0 {
		aB = F
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if fB != 0 {
		goto aG
	}
	aB = F + 1
	goto b
av:
	fx = m.G1
	b2 = 0
	fy = Fn2840(m, l3, bW, b+176, b+160, l2, aD, fx+43553, b2)
	a = m.M
	if fy < b2 {
		goto g
	}
	goto J
H:
	if l2 != 2 {
		goto ax
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b0 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b1 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	goto j
I:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	fs = m.G1
	bZ = 0
	ft = Fn2840(m, l3, bW, b+176, b+160, l2, aD, fs+43553, bZ)
	a = m.M
	if ft < bZ {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto J
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	goto I
aG:
	fC = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if fC == 0 {
		goto ay
	}
	fD = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if fD == 0 {
		goto az
	}
	b7 = F + 4
	if b7 != 2 {
		F = b7
		G = G + 16
		goto aF
	}
	goto j
v:
	eY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	ar = bP
	as = bQ
	at = bR
	au = bT
	av = bS
	goto k
c:
	ap = 0
	if S == ap {
		ar = ap
		as = P
		at = Q
		au = ap
		av = R
		goto k
	}
	bP = ap
	bQ = P
	bR = Q
	bS = R
	aq = S
	bT = ap
	goto v
w:
	eU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eU {
		goto L
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eV
	if eV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	eW = 0
	eX = 184
	hD = Fn2867(m)
	a = m.M
	if hD != 0 {
		P = eW
		Q = c
		R = eX
		S = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	hE = m.G1
	hF = m.G38
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, hE+37992, b+32)
	a = m.M
	P = eW
	Q = c
	R = eX
	S = H
	goto c
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fE = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[15])))
	if c == b9 {
		goto M
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = m.G26
	if ca != fF {
		goto aL
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fG&-6 != 8 {
		goto aM
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = base.B2i32(fH == 3)
N:
	if bi != 0 {
		goto M
	}
aM:
	fK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[16])))
	if c == cd {
		goto aN
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = m.G26
	if ce != fL {
		goto aO
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fM&-6 != 8 {
		goto O
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = base.B2i32(fN == 2)
P:
	if bq == 0 {
		goto O
	}
aN:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gl = m.G21
	if cX == gl {
		goto aP
	}
	gm = m.G20
	if cX != gm {
		goto aQ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cY != 3 {
		Y = cY
		goto Q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c0 {
		br = cZ
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = c0 + 1
	gn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = gn
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c1 {
		c2 = br
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c1 + 1
	gp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c2 = gp
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aM
	r = aL
	x = aM
	s = aK
x:
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bv
	gD = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[17])))
	gE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gE)+76))
	if di == bv {
		goto aU
	}
	gF = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, o, dh, x)
	a = m.M
	dj = gF
aV:
	dk = 0
	if dk <= dj {
		goto aW
	}
	j = dk
	k = r
	l = s
	n = 187
	goto a
d:
	j = al
	k = am
	l = ao
	n = an
	goto a
S:
	al = 0
	am = eR
	an = eS
	ao = eT
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	eN = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < eO {
		eQ = eN
		goto aX
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = eO + 1
	eQ = eP
aX:
	ay = eQ
	az = ak
	aA = aj
	goto aC
y:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	eL = 0
	eM = 187
	hy = Fn2867(m)
	a = m.M
	if hy != 0 {
		P = eL
		Q = c
		R = eM
		S = a3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	hz = m.G1
	hA = m.G38
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+37992, b+80)
	a = m.M
	P = eL
	Q = c
	R = eM
	S = a3
	goto c
l:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn2728(m, hk)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a1
	Fn2728(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a1
	hl = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn2728(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a1
	hm = m.G38
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = Fn2857(m, aO, hn)
	a = m.M
	if ho != 0 {
		goto aY
	}
	eH = 193
	eI = a1
aZ:
	Fn2851(m, aO, J, I, K)
	a = m.M
	P = r
	Q = s
	R = eH
	S = eI
	goto c
U:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	aj = eB
	ak = eC
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto V
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ee
	if J == ee {
		goto z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto z
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	if I == 0 {
		goto A
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto A
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if K == 0 {
		goto B
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto B
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto a0
	}
	ha = m.G1
	hb = m.G6
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+36336)
	a = m.M
	al = 0
	am = u
	an = 196
	ao = s
	goto d
W:
	if 1073741823 < bG {
		u = aY
		goto m
	}
	eb = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		u = aY
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = aY
	goto m
a1:
	bF = m.Env.PySequence_Tuple(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bF
	if bF == 0 {
		a0 = d
		goto l
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = bF
	bG = g9
	goto W
a2:
	ea = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	aY = d
	bG = ea
	goto W
C:
	d7 = m.G1
	Fn2755(m, d7+21477, 193, d7+1948)
	a = m.M
	bE = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d8 {
		a0 = bE
		goto l
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d9
	if d9 != 0 {
		a0 = bE
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	a0 = bE
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dY {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dY + 1
a3:
	ag = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[19])))
	aV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20])))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	d = m.Env.X_PyObject_GC_New(m, g5)
	a = m.M
	if d == 0 {
		ah = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	g6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g6 + 1465
	dZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dZ + 1
a4:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aX
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aX)
	fp = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fp
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fp
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aX
	if aU == aX {
		goto Y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d0 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aU
	if aV == 0 {
		goto Z
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d1 + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aV
	if aT == 0 {
		goto aa
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d2 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d2 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aT
	if aW == 0 {
		goto ab
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = d3 + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aW
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d4 {
		goto ac
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d5
	if d5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g8 = m.G21
	if g7 != g8 {
		goto a1
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6 <= 1073741823 {
		goto a2
	}
	u = d
	goto m
a5:
	aS = 0
	Fn2788(m, L, aS, aS, aS)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dV {
		goto ad
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dW
	if dW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dX
	j = dX
	k = aS
	l = c
	n = bD
	goto a
f:
	dU = 0
	j = dU
	k = dU
	l = c
	n = af
	goto a
a6:
	gV = m.G1
	aR = m.Env.PyObject_Str(m, y)
	a = m.M
	if aR == 0 {
		j = y
		k = aQ
		l = c
		n = bA
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[23])))
	gX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gY = m.G10
	if gX == gY {
		z = aR
		goto a7
	}
	dD = Fn2863(m, aR, gW)
	a = m.M
	if dD == 0 {
		j = y
		k = aQ
		l = c
		n = bA
		goto a
	}
	z = dD
a7:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	dG = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	dH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z
	bD = 198
	g1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dJ = 25
	dK = 31
	dL = 2
	dM = 7
	ae = Fn2864(m, b+176, 4, g1+g2+59, dI<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dI)>>(uint(dL)%32))&dM|(dH<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dH)>>(uint(dL)%32))&dM))
	a = m.M
	if ae != 0 {
		goto a8
	}
	ar = 0
	as = aQ
	at = c
	au = z
	av = bD
	goto k
D:
	j = 0
	k = bB
	l = c
	n = bC
	goto a
O:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dy
	gN = m.G1
	ad = m.Env.PyObject_Str(m, c)
	a = m.M
	if ad != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dz = dy
ba:
	dA = 0
	aw = dA
	e2 = c
	e3 = dA
	ax = dz
	e4 = 200
	goto aB
aO:
	gj = m.G27
	if ce != gj {
		goto bb
	}
	hN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bq = base.F64_eq(hN, float64(2))
	goto P
M:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fO = m.G21
	if cf == fO {
		goto bc
	}
	fP = m.G20
	if cf != fP {
		goto bd
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cg != 3 {
		T = cg
		goto af
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ci {
		bj = ch
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ci + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = fQ
be:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cj {
		ck = bj
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cj + 1
	fR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ck = fR
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cl {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cl + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aH
	q = aG
	w = aH
	t = aF
E:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bn
	f5 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[17])))
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(f6)+76))
	if cz == bn {
		goto bh
	}
	f7 = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, o, cy, w)
	a = m.M
	cA = f7
bi:
	cB = 0
	if cB <= cA {
		goto bj
	}
	al = cB
	am = q
	an = 184
	ao = t
	goto d
aL:
	fI = m.G27
	if ca == fI {
		hM = *(*float64)(unsafe.Add(a, uint32(c)+8))
		bi = base.F64_eq(hM, float64(3))
		goto N
	}
	cb = 0
	fJ = m.Env.PyObject_RichCompare(m, c, b9, int32(2))
	a = m.M
	cc = Fn2846(m, fJ)
	a = m.M
	if cb <= cc {
		bi = cc
		goto N
	}
	j = 0
	k = cb
	l = c
	n = 183
	goto a
bd:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto bk
	}
	af = 184
	goto f
bl:
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = U
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cq + 1
bm:
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = V
	cr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cr {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cr + 1
bn:
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = W
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		q = V
		w = W
		t = U
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cs + 1
	q = V
	w = W
	t = U
	goto E
af:
	if T < 4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	fS = m.G1
	fT = m.G38
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, fS+88972, b)
	a = m.M
	af = 184
	goto f
bc:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cm == 3 {
		goto bl
	}
	T = cm
	goto af
bo:
	bk = 0
	cn = 184
	if T < bk {
		bB = bk
		bC = cn
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	co = m.G1
	if T == 1 {
		goto bp
	}
	cp = 18628
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co + cp
	fW = m.G38
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, co+37992, b+16)
	a = m.M
	j = 0
	k = bk
	l = c
	n = cn
	goto a
bp:
	cp = 89434
	goto bq
bk:
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(fZ)+112))
	H = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = H
	f0 = m.G1
	if H == 0 {
		bN = f0 + 18628
		bO = 0
		goto w
	}
	bl = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bl
	f1 = m.G1
	if bl == 0 {
		bN = f1 + 89434
		bO = 1
		goto w
	}
	bm = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bm
	f2 = m.G1
	if bm == 0 {
		bN = f2 + 18628
		bO = 2
		goto w
	}
	ct = 0
	f3 = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	f4 = Fn2862(m, f3, 3)
	a = m.M
	if !(ct <= f4) {
		bP = f
		bQ = ct
		bR = c
		bS = 184
		aq = H
		bT = 0
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto ah
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	q = bl
	w = bm
	t = H
	goto E
bh:
	f8 = m.Env.PyObject_SetAttr(m, o, cy, w)
	a = m.M
	cA = f8
	goto bi
bj:
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cC {
		goto ai
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cE
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A == 0 {
		f9 = m.G1
		ga = m.G6
		gb = *(*int32)(unsafe.Add(a, uint32(ga)))
		m.Env.PyErr_SetString(m, gb, f9+36336)
		a = m.M
		al = cE
		am = q
		an = 185
		ao = t
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cF + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	cG = b + 180
	cH = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[26])))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[27])))
	if bo != gc {
		goto bs
	}
	cI = 24
bt:
	cJ = *(*int32)(unsafe.Add(a, uint32(aJ+cI)))
	if cJ == 0 {
		goto aj
	}
	gf = m.T0[cJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, cG, -2147483646, 0)
	a = m.M
	h = gf
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	cM = 185
	if h == 0 {
		eR = q
		eS = cM
		eT = t
		goto S
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cN + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	X = m.Env.PyObject_VectorcallMethod(m, gi, b+176, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = X
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if cO < 1073741824 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
F:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cS
	if X != 0 {
		goto bx
	}
	ar = 0
	as = q
	at = t
	au = cS
	av = cM
	goto k
aj:
	gg = m.Env.PyObject_VectorcallDict(m, aJ, cG, int32(-2147483646), int32(0))
	a = m.M
	h = gg
	goto bu
bs:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+85)))
	if gd&8 == 0 {
		goto aj
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	cI = ge
	goto bt
bw:
	bp = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	cQ = bp
bz:
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto F
by:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP
	goto bz
bx:
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		aj = q
		ak = t
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU == 0 {
		eA = X
		eB = q
		eC = t
		goto U
	}
	aj = q
	ak = t
	goto e
bb:
	cV = 0
	gk = m.Env.PyObject_RichCompare(m, c, cd, int32(2))
	a = m.M
	cW = Fn2846(m, gk)
	a = m.M
	if cV <= cW {
		bq = cW
		goto P
	}
	j = 0
	k = cV
	l = c
	n = 186
	goto a
aQ:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto bA
	}
	af = 187
	goto f
bB:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c8 + 1
bC:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c9 + 1
bD:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		r = aa
		x = ab
		s = Z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = da + 1
	r = aa
	x = ab
	s = Z
	goto x
Q:
	if Y < 4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	gq = m.G1
	gr = m.G38
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, gq+88972, b+48)
	a = m.M
	af = 187
	goto f
aP:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c4 == 3 {
		goto bB
	}
	Y = c4
	goto Q
bE:
	bs = 0
	c5 = 187
	if Y < bs {
		bB = bs
		bC = c5
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	c6 = m.G1
	if Y == 1 {
		goto bF
	}
	c7 = 18628
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6 + c7
	gu = m.G38
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, c6+37992, b+64)
	a = m.M
	j = 0
	k = bs
	l = c
	n = c5
	goto a
bF:
	c7 = 89434
	goto bG
bA:
	gx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(gx)+112))
	bt = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bt
	gy = m.G1
	if bt == 0 {
		db = 0
		bL = gy + 18628
		bM = db
		a3 = db
		goto y
	}
	ac = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ac
	gz = m.G1
	if ac == 0 {
		bL = gz + 89434
		bM = 1
		a3 = 0
		goto y
	}
	bu = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bu
	gA = m.G1
	if bu == 0 {
		bL = gA + 18628
		bM = 2
		a3 = ac
		goto y
	}
	dc = 0
	gB = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	gC = Fn2862(m, gB, 3)
	a = m.M
	if !(dc <= gC) {
		bP = 0
		bQ = dc
		bR = c
		bS = 187
		aq = ac
		bT = g
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	r = ac
	x = bu
	s = bt
	goto x
aU:
	gG = m.Env.PyObject_SetAttr(m, o, dh, x)
	a = m.M
	dj = gG
	goto aV
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bw = gH
bH:
	B = *(*int32)(unsafe.Add(a, uint32(bw)))
	if B == 0 {
		goto bI
	}
	gI = m.G5
	if B != gI {
		goto bJ
	}
bI:
	dn = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dn != 0 {
		bw = dn
		goto bH
	}
	bx = 0
	I = bx
	J = bx
	K = bx
bK:
	dq = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[29])))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	if dr < 1 {
		goto an
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if gK != 28 {
		goto an
	}
	ds = m.G1
	dt = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[30]))) = dt
	C = *(*int32)(unsafe.Add(a, uint32(ds+778756+dt<<2)+2164))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bU
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(C))) = bU
	gL = m.Env.PyObject_Init(m, C, aP)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	v = C
	goto X
bJ:
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = do + 1
bL:
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dp + 1
bM:
	gJ = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	I = B
	J = by
	K = gJ
	goto bK
an:
	gM = *(*int32)(unsafe.Add(a, uint32(aP)+152))
	du = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, aP, 0)
	a = m.M
	if du != 0 {
		v = du
		goto X
	}
	dv = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < dw {
		ah = dv
		goto C
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = dw + 1
	ah = dx
	goto C
ao:
	gR = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[31])))
	gS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dC == 0 {
		goto bN
	}
	gT = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, o, dB)
	a = m.M
	y = gT
bO:
	bA = 200
	aQ = 0
	if y != 0 {
		goto a6
	}
	bB = aQ
	bC = bA
	goto D
a9:
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[23])))
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gQ = m.G10
	if gP == gQ {
		*(*int32)(unsafe.Add(a, uint32(b)+232)) = ad
		D = ad
		goto ao
	}
	bz = Fn2863(m, ad, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bz
	if bz != 0 {
		D = bz
		goto ao
	}
	dz = 0
	goto ba
bN:
	gU = m.Env.PyObject_GetAttr(m, o, dB)
	a = m.M
	y = gU
	goto bO
a8:
	dN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dN {
		goto ap
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dO
	if dO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	g3 = m.G38
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	L = Fn2741(m, g4, b+172, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = L
	dS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ar:
	if L != 0 {
		goto a5
	}
	af = bD
	goto f
a0:
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = el + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	em = b + 180
	en = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[26])))
	bH = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[27])))
	if bH != hd {
		goto bQ
	}
	eo = 24
bR:
	ep = *(*int32)(unsafe.Add(a, uint32(aZ+eo)))
	if ep == 0 {
		goto as
	}
	hg = m.T0[ep].(func(*base.Module, int32, int32, int32, int32) int32)(m, aZ, em, -2147483646, 0)
	a = m.M
	i = hg
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = i
	eq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eq {
		goto at
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = er
	if er != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
at:
	es = 196
	if i == 0 {
		eR = u
		eS = es
		eT = s
		goto S
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = et + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i
	ai = m.Env.PyObject_VectorcallMethod(m, hj, b+176, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ai
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if eu < 1073741824 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
G:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bJ
	if ai == bJ {
		al = bJ
		am = u
		an = es
		ao = s
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ey {
		aj = u
		ak = s
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ez
	if ez != 0 {
		aj = u
		ak = s
		goto e
	}
	eA = ai
	eB = u
	eC = s
	goto U
as:
	hh = m.Env.PyObject_VectorcallDict(m, aZ, em, int32(-2147483646), int32(0))
	a = m.M
	i = hh
	goto bS
bQ:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+85)))
	if he&8 == 0 {
		goto as
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	eo = hf
	goto bR
bU:
	bI = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ew = bI
bW:
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ex
	if ex != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto G
bV:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ev {
		goto G
	}
	ew = ev
	goto bW
aY:
	eD = m.G1
	Fn2755(m, eD+43539, 193, eD+1948)
	a = m.M
	Fn2850(m, aO, b+236, b+232, b+228)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eE + 1
bX:
	hp = m.G13
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	bK = 0
	Fn2788(m, hq, bK, bK, N)
	a = m.M
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK
	Fn2866(m, a2, b+212, b+208, b+204)
	a = m.M
	Fn2850(m, a2, b+224, b+220, b+216)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eF {
		goto au
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eG
	if eG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2851(m, a2, hr, hs, ht)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn2778(m, a2, hu, hv, hw)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = O
	hx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eH = 195
	eI = hx
	goto aZ
}
func Fn4912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a2, b, O, r, P, z, Q, A, R, B, S, C, a3, a4, D int32
	var T, E, U, F, V, s, a5, a6, a7, G, a8, a9, W, X, H, I int32
	var ba, J, K, n, o, bb, bc, bd, be, Y, g, Z, e, j, aa, bf int32
	var bg, f, ab, ac, ad, ae, bh, bi, k, af, L, ag, ah, ai, aj, ak int32
	var bj, bk, h, al, am, bl, an, bm, ao, bn, bo, c, d, ap, aq, bp int32
	var bq, ar, t, as, br, bs, bt, at, u, au, av, bu, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, l, aL, aM, aN, aO int32
	var i, aP, aQ, aR, aS, aT, aU, p, v, bv, bw, bx, w, aV, aW, x int32
	var aX, aY, y, aZ, a0, a1, q int32
	var by, bz int64
	_, _ = a7, bx
	N = 0
	a2 = m.G0
	b = a2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	if l3 == N {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto o
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 55404
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+88888, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	a1 = m.G1
	Fn4649(m, a1+55364, 673, a1+1526)
	a = m.M
	q = 0
e:
	m.G0 = b + 96
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 55404
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, v+88888, b+32)
	a = m.M
	goto c
E:
	p = o + 2
	goto a
F:
	p = o + 3
	goto a
G:
	p = l2 + I
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
H:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	f = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
I:
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	k = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto j
	}
	L = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		ah = L
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag
J:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if k == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
K:
	ak = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	h = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if h != 0 {
		goto L
	}
	aJ = 678
M:
	aK = m.G1
	Fn4649(m, aK+55364, aJ, aK+1526)
	a = m.M
	l = 0
k:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if h == 0 {
		i = l
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		i = l
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		i = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = l
g:
	if j == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if e == 0 {
		q = i
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		q = i
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		q = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = i
	goto e
w:
	W = 3
	X = l2 & W
	if X == W {
		K = l2
		goto N
	}
	H = b + 80 + l2<<2
	I = 0
O:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		goto G
	}
	J = I + 1
	if X^J != 3 {
		H = H + 4
		I = J
		goto O
	}
	K = l2 + J
N:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 80 + K<<2
	o = K
P:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if bb == 0 {
		p = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bc != 0 {
		goto Q
	}
	p = o + 1
	goto a
B:
	G = 0
	a8 = m.G1
	a9 = Fn4767(m, l3, P, b+64, G, b+80, l2, r, a8+55404, G)
	a = m.M
	if a9 < G {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto f
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = 0
	a3 = m.G1
	a4 = Fn4767(m, l3, P, b+64, C, b+80, l2, r, a3+55404, C)
	a = m.M
	if a4 < C {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto p
C:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto q
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bd == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if be == 0 {
		goto F
	}
	Y = o + 4
	if Y != 3 {
		n = n + 16
		o = Y
		goto P
	}
	goto f
b:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		l = aG
		goto k
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	l = aI
	goto k
s:
	aB = m.G1
	Fn4649(m, aB+55364, 677, aB+1526)
	a = m.M
	i = 0
	goto g
L:
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[37])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ao == 0 {
		goto X
	}
	bn = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, j, an)
	a = m.M
	c = bn
Y:
	if c != 0 {
		goto Z
	}
	aJ = 679
	goto M
X:
	bo = m.Env.PyObject_GetAttr(m, j, an)
	a = m.M
	c = bo
	goto Y
Z:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G20
	if bp != bq {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar <= t {
		goto z
	}
	if t <= ar>>1 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(br+t<<2))) = d
	goto b
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if d == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aA = m.G1
	Fn4649(m, aA+55364, 679, aA+1526)
	a = m.M
	l = 0
	goto k
z:
	bu = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= bu {
		goto b
	}
	goto m
ac:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	at = 0
	u = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483646), at)
	a = m.M
	if u == at {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
}
func Fn6818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, fJ, b, b1, aG, b2, bd, b3, be, b4, bf, b5, fK, fL, bg, b6 int32
	var bh, b7, bi, b8, aH, fM, fN, fO, fP, fQ, b9, ca, bj, bk, fR, bl int32
	var bm, W, X, fS, fT, fU, fV, cb, x, cc, Y, cd, fW, fX, ce, e int32
	var cf, cg, bn, ch, ci, fY, fZ, f0, f1, cj, ck, f2, bo, cl, cm, cn int32
	var aI, f3, f4, h, co, cp, f5, cq, bp, f6, f7, f8, f9, ai, bq, cr int32
	var cs, ga, ct, gb, gc, gd, ge, gf, cu, gg, cv, gh, aj, cw, gi, cx int32
	var cy, B, gj, br, L, gk, cz, bs, cA, bt, cB, gl, C, i, j, cC int32
	var gm, bu, gn, ak, cD, cE, gp, gq, gr, cF, o, cG, gs, gt, cH, gu int32
	var gv, gw, Z, gx, gy, bv, bw, cI, cJ, cK, cL, aa, cM, al, cN, c int32
	var cO, cP, cQ, cR, cS, cT, ab, cU, gz, bx, gA, am, cV, cW, gB, gC int32
	var gD, cX, cY, cZ, aJ, c0, p, c1, gE, gF, c2, gG, gH, gI, ac, gJ int32
	var gK, by, bz, c3, c4, c5, c6, c7, an, ad, c8, d, c9, da, db, dc int32
	var dd, de, gL, gM, ao, gN, df, gO, gP, bA, gQ, dg, y, gR, gS, gT int32
	var gU, gV, aK, dh, di, gW, dj, gX, ap, bB, dk, bC, dl, dm, dn, do int32
	var aq, dp, bD, bE, bF, gY, gZ, bG, dq, g0, bH, g1, dr, z, g2, g3 int32
	var g4, g5, g6, aL, ds, dt, g7, g8, g9, du, ha, hb, dv, hc, hd, he int32
	var hf, hg, dw, hh, hi, hj, hk, A, hl, hm, hn, ho, hp, aM, dx, dy int32
	var bI, bJ, D, dz, dA, dB, dC, dD, dE, hq, hr, ar, dF, aN, N, hs int32
	var dG, ht, dH, aO, dI, dJ, dK, dL, hu, dM, hv, dN, hw, hx, dO, dP int32
	var dQ, dR, dS, dT, dU, f, g, k, as, hy, O, E, hz, dV, hA, hB int32
	var hC, hD, hE, bK, dW, bL, dX, hF, dY, bM, dZ, hG, hH, bN, hI, aP int32
	var d0, aQ, d1, d2, d3, aR, d4, d5, d6, d7, d8, d9, ea, aS, eb, ec int32
	var ed, ee, ef, eg, eh, ei, F, G, ej, ek, el, at, em, en, eo, ep int32
	var eq, er, hJ, hK, es, hL, hM, hN, P, et, n, eu, ev, ew, hO, hP int32
	var q, ex, ey, bO, ez, hQ, hR, eA, eB, eC, aT, hS, eD, hT, bP, aU int32
	var aV, aW, eE, aX, l, au, H, Q, hU, hV, eF, hW, bQ, eG, bR, eH int32
	var bS, eI, bT, eJ, eK, hX, hY, hZ, eL, eM, eN, eO, eP, eQ, h0, h1 int32
	var av, eR, eS, r, eT, eU, eV, eW, eX, h2, h3, s, eY, eZ, e0, e1 int32
	var h4, h5, R, e2, bU, e3, e4, e5, h6, bV, h7, bW, e6, e7, aY, ae int32
	var af, e8, e9, aw, ax, S, T, U, fa, t, u, v, fb, fc, fd, fe int32
	var bX, ff, aZ, a0, a1, a2, bY, a3, ay, az, fg, fh, fi, fj, fk, fl int32
	var fm, fn, bZ, a4, a5, fo, fp, fq, fr, fs, ft, I, J, K, aA, aB int32
	var aC, fu, fv, w, V, a6, fw, fx, a7, fy, fz, a8, fA, fB, aD, a9 int32
	var h8, h9, ia, ba, fC, fD, bb, fE, fF, bc, fG, fH, fI, aE, aF int32
	var ib, ic int64
	var id, ie, ag, ah float64
	_, _ = fO, ia
	b0 = 0
	fJ = m.G0
	b = fJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b1 = m.G1
	ib = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ic
	if l3 == b0 {
		goto Z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto m
	}
	if aG == 0 {
		goto Z
	}
	b2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aN
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 57459
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH + 18628
	fM = m.G13
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, aH+88888, b)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bb == 0 {
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fE {
		goto x
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fF
	if fF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
x:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
y:
	fI = m.G1
	Fn6677(m, fI+57425, 211, fI+1615)
	a = m.M
	aE = b
	aF = 0
o:
	m.G0 = aE + 96
	return aF
m:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ba == 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fC {
		goto n
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fD
	if fD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 57459
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9 + 18628
	h8 = m.G13
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, a9+88888, b+32)
	a = m.M
	goto m
aQ:
	aD = X + 2
	goto k
aR:
	aD = X + 3
	goto k
aS:
	aD = l2 + bk
	goto k
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cc + 1
aT:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cd = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	ce = 0
	e = m.Env.PyObject_VectorcallMethod(m, fX, b+64, int32(-2147483646), ce)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	if e != 0 {
		goto aU
	}
	S = ce
	T = 0
	U = 216
f:
	fa = m.G1
	Fn6677(m, fa+57425, U, fa+1615)
	a = m.M
	t = S
	u = 0
	v = T
g:
	if v == 0 {
		goto z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fb {
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fc
	if fc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if t == 0 {
		I = e
		J = b
		K = u
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fd {
		I = e
		J = b
		K = u
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fe
	if fe != 0 {
		I = e
		J = b
		K = u
		goto h
	}
	fq = t
	fr = e
	fs = b
	ft = u
aV:
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	I = fr
	J = fs
	K = ft
h:
	if I == 0 {
		w = J
		V = K
		goto A
	}
	aA = I
	aB = J
	aC = K
ad:
	fu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fu {
		w = aB
		V = aC
		goto A
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fv
	if fv != 0 {
		w = aB
		V = aC
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = aB
	V = aC
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+80))
	if a6 == 0 {
		goto B
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fw {
		goto B
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fx
	if fx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if a7 == 0 {
		goto C
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fy {
		goto C
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fz
	if fz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if a8 == 0 {
		aE = w
		aF = V
		goto o
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fA {
		aE = w
		aF = V
		goto o
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fB
	if fB != 0 {
		aE = w
		aF = V
		goto o
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aE = w
	aF = V
	goto o
ae:
	b9 = 3
	ca = l2 & b9
	if ca == b9 {
		bm = l2
		goto aW
	}
	bj = b + 80 + l2<<2
	bk = 0
aX:
	fR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fR == 0 {
		goto aS
	}
	bl = bk + 1
	if ca^bl != 3 {
		bj = bj + 4
		bk = bl
		goto aX
	}
	bm = l2 + bl
aW:
	if uint32(l2) < 3 {
		goto p
	}
	W = b + 80 + bm<<2
	X = bm
aY:
	fS = *(*int32)(unsafe.Add(a, uint32(W)))
	if fS == 0 {
		aD = X
		goto k
	}
	fT = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if fT != 0 {
		goto aZ
	}
	aD = X + 1
	goto k
aN:
	fP = m.G1
	fQ = Fn6784(m, l3, b2, b+64, b+80, l2, aG, fP+57459)
	a = m.M
	if fQ < 0 {
		goto m
	}
	goto ae
Z:
	if l2 != 3 {
		goto aP
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b6 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b7 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b8 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	goto p
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b5 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	fK = m.G1
	fL = Fn6784(m, l3, b2, b+64, b+80, l2, aG, fK+57459)
	a = m.M
	if fL < 0 {
		goto m
	}
	if 2 < uint32(l2) {
		goto p
	}
	goto ae
ab:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b4 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	goto aa
aO:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b3 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b3 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	goto ab
aZ:
	fU = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if fU == 0 {
		goto aQ
	}
	fV = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if fV == 0 {
		goto aR
	}
	cb = X + 4
	if cb != 3 {
		W = W + 16
		X = cb
		goto aY
	}
	goto p
af:
	fo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fo {
		I = e
		J = b
		K = a5
		goto h
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fp
	if fp != 0 {
		I = e
		J = b
		K = a5
		goto h
	}
	fq = a4
	fr = e
	fs = b
	ft = a5
	goto aV
ag:
	fh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fh {
		goto ah
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fi
	if fi != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ah:
	if ay == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	if az == 0 {
		goto E
	}
	fl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fl {
		goto E
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fm
	if fm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	fn = m.G1
	Fn6677(m, fn+57425, fg, fn+1615)
	a = m.M
	bZ = 0
	if bY == bZ {
		I = e
		J = b
		K = bZ
		goto h
	}
	a4 = bY
	a5 = bZ
	goto af
q:
	bY = aZ
	a3 = a0
	ay = a1
	az = 0
	fg = a2
	goto ag
ai:
	aZ = P
	a0 = n
	a1 = ff
	a2 = bO
	goto q
F:
	a4 = P
	a5 = bX
	goto af
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		ci = bn
		goto a6
	}
	ch = bn + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	ci = ch
a6:
	fY = m.G11
	if e == fY {
		goto aj
	}
	fZ = m.G12
	if e == fZ {
		goto aj
	}
	f0 = m.G5
	if e != f0 {
		goto a7
	}
aj:
	f1 = m.G11
	bo = ci
	cl = base.B2i32(e != f1)
a8:
	if 1073741823 < bo {
		goto ak
	}
	cm = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	if cl != 0 {
		goto a9
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cn + 1
ba:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	h = m.Env.PyObject_VectorcallMethod(m, f4, b+64, int32(-2147483647), aI)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		goto al
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	if h != 0 {
		goto bb
	}
	S = aI
	T = 0
	U = 217
	goto f
a7:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if !(cj <= ck) {
		aZ = cj
		a0 = e
		a1 = 0
		a2 = 216
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = f2
	cl = base.B2i32(ck == 0)
	goto a8
l:
	em = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < em {
		goto am
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = en
	if en != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	if at == 0 {
		goto bc
	}
	eo = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ep {
		aA = e
		aB = b
		aC = eo
		goto ad
	}
	eq = m.G11
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep + 1
	aA = e
	aB = b
	aC = eq
	goto ad
an:
	at = 1
	goto l
a9:
	cy = b + 68
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(B)+92))
	br = gj
bd:
	L = *(*int32)(unsafe.Add(a, uint32(br)))
	if L == 0 {
		goto be
	}
	gk = m.G5
	if L != gk {
		goto bf
	}
be:
	cz = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if cz != 0 {
		br = cz
		goto bd
	}
	bs = 0
	C = bs
	i = bs
	j = bs
bg:
	cC = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[44])))
	bu = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[45])))
	gn = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bu, gn)
	a = m.M
	if ak == 0 {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		o = ak
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cD + 1
	o = ak
ao:
	cG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gs = m.G9
	gt = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[46])))
	if cG == gs {
		goto bi
	}
	gu = m.G22
	if cG != gu {
		goto bj
	}
bi:
	gv = Fn6799(m, x, cH)
	a = m.M
	Z = gv
bk:
	if Z == 0 {
		goto bl
	}
	gx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gy = m.G28
	if gx == gy {
		goto bm
	}
	aa = 0
	cM = cy
	al = o
	cN = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	c = Fn6683(m, al, cM, cN)
	a = m.M
	if aa == 0 {
		goto G
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cO {
		goto G
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cP
	if cP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cQ {
		goto ap
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cR
	if cR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto aq
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aq:
	ab = 0
	if c == ab {
		dU = ab
		goto ar
	}
	cU = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[44])))
	bx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[45])))
	gA = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bx, gA)
	a = m.M
	if am == 0 {
		goto bo
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		p = am
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cV + 1
	p = am
as:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gE = m.G9
	gF = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[47])))
	if c1 == gE {
		goto bp
	}
	gG = m.G22
	if c1 != gG {
		goto bq
	}
bp:
	gH = Fn6799(m, Y, c2)
	a = m.M
	ac = gH
br:
	if ac == 0 {
		goto bs
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gK = m.G28
	if gJ == gK {
		goto bt
	}
	c7 = -2147483647
	an = p
	ad = 0
	c8 = cy
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	d = Fn6683(m, an, c8, c7)
	a = m.M
	if ad == 0 {
		goto H
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c9 {
		goto H
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = da
	if da != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	db = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < db {
		goto at
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dc
	if dc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	dd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dd {
		goto au
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = de
	if de != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
au:
	if d != 0 {
		goto bv
	}
	f = 0
	g = c
	k = 225
b:
	as = *(*int32)(unsafe.Add(a, uint32(B)+88))
	hy = m.G46
	if as == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(as)+4))
	E = *(*int32)(unsafe.Add(a, uint32(hy)))
	if O != E {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = 0
	aQ = as
bx:
	d1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
I:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = C
	if aR == 0 {
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d4 {
		goto J
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d5
	if d5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto K
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		F = f
		G = g
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d8 {
		F = f
		G = g
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d9
	if d9 == 0 {
		eh = f
		ei = g
		goto av
	}
	F = f
	G = g
i:
	ej = m.G12
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ek {
		t = F
		u = ej
		v = G
		goto g
	}
	el = m.G12
	*(*int32)(unsafe.Add(a, uint32(el))) = ek + 1
	t = F
	u = el
	v = G
	goto g
bb:
	f5 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[48])))
	if h == cq {
		goto an
	}
	bp = 0
	f6 = m.G5
	if h == f6 {
		at = bp
		goto l
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f8 = m.G10
	if f7 != f8 {
		goto by
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if f9 != 1 {
		at = bp
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bq = ai & 32
	cr = int32(uint32(ai)>>2) & 7
	if cr == 1 {
		goto bz
	}
	if cr != 2 {
		goto bA
	}
	if bq == 0 {
		goto bB
	}
	if ai&64 != 0 {
		goto bC
	}
	cs = 28
bD:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(h+cs))))
	aj = ga
s:
	if aj == 42 {
		goto an
	}
	at = bp
	goto l
by:
	cw = 0
	gi = m.Env.PyObject_RichCompare(m, h, cq, int32(2))
	a = m.M
	cx = Fn6805(m, gi)
	a = m.M
	if cw <= cx {
		at = cx
		goto l
	}
	aZ = 0
	a0 = h
	a1 = cw
	a2 = 217
	goto q
bA:
	if bq == 0 {
		goto bE
	}
	if ai&64 != 0 {
		goto bF
	}
	cu = 28
bG:
	cv = h + cu
bH:
	gh = *(*int32)(unsafe.Add(a, uint32(cv)))
	aj = gh
	goto s
bB:
	ge = *(*int32)(unsafe.Add(a, uint32(h)+28))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(ge))))
	aj = gf
	goto s
bz:
	if bq == 0 {
		goto bI
	}
	if ai&64 != 0 {
		goto bJ
	}
	ct = 28
bK:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(h+ct))))
	aj = gb
	goto s
bC:
	cs = 20
	goto bD
bI:
	gc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	aj = gd
	goto s
bJ:
	ct = 20
	goto bK
bE:
	gg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cv = gg
	goto bH
bF:
	cu = 20
	goto bG
bf:
	cA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cA + 1
bL:
	bt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cB {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cB + 1
bM:
	gl = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	C = L
	i = bt
	j = gl
	goto bg
av:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	F = eh
	G = ei
	goto i
ar:
	f = dU
	g = 0
	k = 224
	goto b
L:
	dU = 0
	goto ar
bh:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bN
	}
	gp = m.G15
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cE, gq)
	a = m.M
	if gr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	cF = Fn6680(m, bu)
	a = m.M
	if cF == 0 {
		goto L
	}
	o = cF
	goto ao
bj:
	gw = m.Env.PyObject_GetItem(m, x, cH)
	a = m.M
	Z = gw
	goto bk
c:
	if i == 0 {
		goto M
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if C == 0 {
		goto N
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dR
	if dR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if j == 0 {
		F = d
		G = c
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dS {
		F = d
		G = c
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	if dT != 0 {
		F = d
		G = c
		goto i
	}
	eh = d
	ei = c
	goto av
a:
	hs = m.G11
	dG = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < dG {
		goto bO
	}
	ht = m.G11
	*(*int32)(unsafe.Add(a, uint32(ht))) = dG + 1
bO:
	dH = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = C
	if aO == 0 {
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dI {
		goto O
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dJ
	if dJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	if i == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	hu = m.G11
	if j == 0 {
		t = d
		u = hu
		v = c
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(j)))
	hv = m.G11
	if 1073741823 < dM {
		t = d
		u = hv
		v = c
		goto g
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	hw = m.G11
	if dN != 0 {
		t = d
		u = hw
		v = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	hx = m.G11
	t = d
	u = hx
	v = c
	goto g
d:
	if N == 0 {
		goto c
	}
	goto a
t:
	N = int32(uint32(aN^-1) >> 31)
	goto d
Q:
	if ar == 0 {
		goto a
	}
	if ap&2 != 0 {
		goto bP
	}
	dF = ar
bQ:
	aN = dF
	goto t
bR:
	hq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = hq - hr
	goto Q
aw:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	f = 0
	g = dC
	k = dE
	goto b
bl:
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cZ
	aJ = 0
	c0 = 224
	if cZ == aJ {
		dC = aJ
		dD = o
		dE = c0
		goto aw
	}
	f = aJ
	g = aJ
	k = c0
	goto b
bm:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cI {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cI + 1
bS:
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cJ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cJ + 1
bT:
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cK {
		goto ax
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	aa = bw
	cM = b + 64
	al = bv
	cN = 2
	goto bn
bo:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ay
	}
	gB = m.G15
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, cW, gC)
	a = m.M
	if gD != 0 {
		goto bU
	}
	f = ab
	g = c
	k = 225
	goto b
ay:
	cX = Fn6680(m, bx)
	a = m.M
	if cX != 0 {
		p = cX
		goto as
	}
	f = ab
	g = c
	k = 225
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bq:
	gI = m.Env.PyObject_GetItem(m, Y, c2)
	a = m.M
	ac = gI
	goto br
bs:
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	if dz <= 1073741823 {
		goto bV
	}
	f = ab
	g = c
	k = 225
	goto b
bt:
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c3 + 1
bW:
	c4 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < c4 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = c4 + 1
bX:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto az
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	c7 = 2
	an = by
	ad = bz
	c8 = b + 64
	goto bu
bv:
	gL = m.G5
	if c == gL {
		goto c
	}
	gM = m.G5
	if d == gM {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G27
	if ao != gN {
		goto bY
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gO = m.G27
	if df != gO {
		goto bZ
	}
	id = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ie = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(id, ie) == 0 {
		goto c
	}
	goto a
aA:
	N = int32(uint32(du^-1) >> 31)
	goto d
e:
	if 0 <= D {
		N = D
		goto d
	}
	f = d
	g = c
	k = 226
	goto b
R:
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	D = bJ
	goto e
j:
	A = m.Env.PyObject_RichCompare(m, c, d, int32(5))
	a = m.M
	if A != 0 {
		goto b0
	}
	f = d
	g = c
	k = 226
	goto b
bY:
	gW = m.G26
	if ao != gW {
		goto b1
	}
	if c == d {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G26
	if dj != gX {
		goto b2
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap != bB {
		goto b3
	}
	aq = int32(uint32(ap) >> 3)
b4:
	if aq == 0 {
		goto a
	}
	if aq == 1 {
		goto bR
	}
	dp = aq<<2 + 8
	bD = aq
	bE = c + dp
	bF = d + dp
b5:
	gY = *(*int32)(unsafe.Add(a, uint32(bE)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = gY - gZ
	if uint32(bD) < 2 {
		ar = bG
		goto Q
	}
	dq = -4
	if bG == 0 {
		bD = bD + -1
		bE = bE + dq
		bF = bF + dq
		goto b5
	}
	ar = bG
	goto Q
bZ:
	gP = m.G26
	if df != gP {
		goto j
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bA) {
		goto b6
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ge(ag, base.F64_convert_i32_s(gQ*(1-bA&3))) == 0 {
		goto c
	}
	goto a
b6:
	if uint64(base.I64_reinterpret_f64(ag)<<1) < 18437736874454810624 {
		goto b7
	}
	if base.F64_ge(ag, float64(0)) == 0 {
		goto c
	}
	goto a
b7:
	dg = bA & 3
	if base.F64_ge(ag, float64(0)) == 0 {
		goto b8
	}
	if 1 < uint32(dg) {
		goto a
	}
	if base.F64_lt(ag, float64(1.073741824e+09)) != 0 {
		goto c
	}
b9:
	y = m.Env.PyObject_RichCompare(m, c, d, int32(5))
	a = m.M
	if y != 0 {
		goto ca
	}
	f = d
	g = c
	k = 226
	goto b
b8:
	if dg == 0 {
		goto c
	}
	if base.F64_gt(ag, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto b9
ca:
	gR = m.G11
	if y == gR {
		goto aB
	}
	gS = m.G12
	if y == gS {
		goto aB
	}
	gT = m.G5
	if y != gT {
		goto cb
	}
aB:
	gU = m.G11
	aK = base.B2i32(y == gU)
cc:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		D = aK
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di == 0 {
		bI = y
		bJ = aK
		goto R
	}
	D = aK
	goto e
cb:
	gV = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aK = gV
	goto cc
b1:
	g7 = m.G10
	if ao != g7 {
		goto cd
	}
	if c == d {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g9 = m.G10
	if g8 != g9 {
		goto j
	}
	du = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if du != -1 {
		goto aA
	}
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto aA
	}
	f = d
	g = c
	k = 226
	goto b
b2:
	g0 = m.G27
	if dj != g0 {
		goto j
	}
	ah = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bH) {
		goto ce
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(ah, base.F64_convert_i32_s(g1*(1-bH&3))) != 0 {
		goto a
	}
	goto c
b3:
	dk = 3
	bC = ap & dk
	dl = bB & dk
	if !(uint32(bC) <= uint32(dl)) {
		aN = -1
		goto t
	}
	if !(uint32(dl) <= uint32(bC)) {
		aN = 1
		goto t
	}
	dm = 3
	dn = int32(uint32(ap) >> (uint(dm) % 32))
	do = (dn - int32(uint32(bB)>>(uint(dm)%32))) * (1 - bC)
	if do != 0 {
		aN = do
		goto t
	}
	aq = dn
	goto b4
ce:
	if uint64(base.I64_reinterpret_f64(ah)<<1) < 18437736874454810624 {
		goto cf
	}
	if base.F64_le(ah, float64(0)) == 0 {
		goto c
	}
	goto a
cf:
	dr = bH & 3
	if base.F64_ge(ah, float64(0)) == 0 {
		goto cg
	}
	if 1 < uint32(dr) {
		goto c
	}
	if base.F64_lt(ah, float64(1.073741824e+09)) != 0 {
		goto a
	}
ch:
	z = m.Env.PyObject_RichCompare(m, c, d, int32(5))
	a = m.M
	if z != 0 {
		goto ci
	}
	f = d
	g = c
	k = 226
	goto b
cg:
	if dr == 0 {
		goto a
	}
	if base.F64_gt(ah, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto ch
ci:
	g2 = m.G11
	if z == g2 {
		goto aC
	}
	g3 = m.G12
	if z == g3 {
		goto aC
	}
	g4 = m.G5
	if z != g4 {
		goto cj
	}
aC:
	g5 = m.G11
	aL = base.B2i32(z == g5)
ck:
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		D = aL
		goto e
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt == 0 {
		bI = z
		bJ = aL
		goto R
	}
	D = aL
	goto e
cj:
	g6 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	aL = g6
	goto ck
cd:
	hb = m.G32
	if ao != hb {
		goto cl
	}
	if c == d {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hc = m.G32
	if dv != hc {
		goto cm
	}
	hd = Fn6819(m, c, d)
	a = m.M
	N = hd
	goto d
cl:
	hg = m.G41
	if ao != hg {
		goto j
	}
	if c == d {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hh = m.G41
	if dw != hh {
		goto cn
	}
	hi = Fn6821(m, c, d)
	a = m.M
	N = hi
	goto d
cm:
	he = m.G41
	if dv != he {
		goto j
	}
	hf = Fn6820(m, c, d)
	a = m.M
	N = hf
	goto d
cn:
	hj = m.G32
	if dw != hj {
		goto j
	}
	hk = Fn6822(m, c, d)
	a = m.M
	N = hk
	goto d
b0:
	hl = m.G11
	if A == hl {
		goto aD
	}
	hm = m.G12
	if A == hm {
		goto aD
	}
	hn = m.G5
	if A != hn {
		goto co
	}
aD:
	ho = m.G11
	aM = base.B2i32(A == ho)
cp:
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		D = aM
		goto e
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		D = aM
		goto e
	}
	bI = A
	bJ = aM
	goto R
co:
	hp = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	aM = hp
	goto cp
bV:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dA
	dB = 225
	if dA != 0 {
		f = ab
		g = c
		k = dB
		goto b
	}
	dC = c
	dD = p
	dE = dB
	goto aw
bP:
	dF = 0 - ar
	goto bQ
r:
	ea = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = C
	if aS == 0 {
		goto S
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eb {
		goto S
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ec
	if ec != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
S:
	if i == 0 {
		goto T
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	if j == 0 {
		S = f
		T = g
		U = k
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ef {
		S = f
		T = g
		U = k
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eg
	if eg != 0 {
		S = f
		T = g
		U = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	S = f
	T = g
	U = k
	goto f
bw:
	hz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hz)+84))
	if dV&67108864 == 0 {
		goto cq
	}
	hA = Fn6809(m, O, E)
	a = m.M
	bN = hA
aE:
	if bN == 0 {
		goto r
	}
	hI = *(*int32)(unsafe.Add(a, uint32(B)+88))
	aP = hI
aF:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = d0
	if aP == d0 {
		goto I
	}
	aQ = aP
	goto bx
cq:
	hB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+84))
	if -1 < hC {
		goto u
	}
	if -1 < dV {
		goto u
	}
	hD = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if hD&1073741824 == 0 {
		goto u
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if hE&64 == 0 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)+172))
	if bK == 0 {
		goto cr
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if dW < 1 {
		goto r
	}
	bL = bK + 16
	dX = dW
cs:
	hF = *(*int32)(unsafe.Add(a, uint32(bL)))
	if hF == E {
		aP = as
		goto aF
	}
	dY = dX + -1
	if dY == 0 {
		goto r
	}
	bL = bL + 4
	dX = dY
	goto cs
u:
	hH = m.Env.PyErr_GivenExceptionMatches(m, O, E)
	a = m.M
	bN = hH
	goto aE
cr:
	bM = O
ct:
	if bM == 0 {
		goto cu
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	if dZ != E {
		bM = dZ
		goto ct
	}
	aP = as
	goto aF
cu:
	hG = m.G18
	bN = base.B2i32(E == hG)
	goto aE
bc:
	er = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hJ = m.G9
	hK = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[49])))
	if er == hJ {
		goto cv
	}
	hL = m.G22
	if er != hL {
		goto cw
	}
cv:
	hM = Fn6799(m, Y, es)
	a = m.M
	P = hM
cx:
	if P != 0 {
		goto cy
	}
	S = aI
	T = 0
	U = 220
	goto f
cw:
	hN = m.Env.PyObject_GetItem(m, Y, es)
	a = m.M
	P = hN
	goto cx
cy:
	et = 0
	n = m.Env.PyList_New(m, et)
	a = m.M
	if n == 0 {
		eu = m.G1
		Fn6677(m, eu+57425, 221, eu+1615)
		a = m.M
		bX = et
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ev {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ev + 1
cz:
	ew = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	q = m.Env.PyObject_VectorcallMethod(m, hP, b+64, int32(-2147483646), int32(0))
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto aG
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ey
	if ey != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	bO = 221
	if q == 0 {
		aZ = P
		a0 = n
		a1 = 0
		a2 = bO
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hQ = m.G20
	if ez == hQ {
		goto cA
	}
	hR = m.G21
	if ez != hR {
		goto cB
	}
cA:
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if eA <= 1073741823 {
		goto cC
	}
	aX = 0
	l = q
	au = 0
U:
	H = 0
	Q = aX
cD:
	if au != 0 {
		goto cE
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hV = m.G20
	eF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hU != hV {
		goto cF
	}
	if eF <= Q {
		goto v
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hW+Q<<2)))
	eG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if eG < 1073741824 {
		bS = bQ
		eI = eG
		goto aH
	}
	bT = bQ
aI:
	r = bT
	eT = Q + 1
cG:
	if H == 0 {
		goto V
	}
	eU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eU {
		goto V
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eV
	if eV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	eW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eW {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eW + 1
cH:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eX
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483647), eX)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eY {
		goto aJ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eZ
	if eZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	if s != 0 {
		goto cI
	}
	ae = r
	af = 0
W:
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e8 {
		aw = af
		ax = l
		goto w
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e9
	if e9 != 0 {
		aw = af
		ax = l
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aw = af
	ax = l
w:
	bY = P
	a3 = n
	ay = aw
	az = ax
	fg = bO
	goto ag
aK:
	if 1073741823 < bP {
		aX = aU
		l = aV
		au = aW
		goto U
	}
	eE = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eE
	if eE != 0 {
		aX = aU
		l = aV
		au = aW
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aX = aU
	l = aV
	au = aW
	goto U
cB:
	aT = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if aT == 0 {
		ff = q
		goto ai
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	if eD == 0 {
		aw = q
		ax = aT
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(q)))
	bP = hT
	aU = -1
	aV = aT
	aW = eD
	goto aK
cC:
	eB = eA + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = eB
	eC = 0
	bP = eB
	aU = eC
	aV = q
	aW = eC
	goto aK
cJ:
	ae = r
	af = R
	goto W
cK:
	eS = 0
	if H != 0 {
		ae = H
		af = eS
		goto W
	}
	aw = eS
	ax = l
	goto w
v:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto aL
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eM
	if eM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	Fn6657(m, H)
	a = m.M
	eN = 0
	eO = m.Env.PySequence_Contains(m, n, P)
	a = m.M
	if eO < eN {
		ff = eN
		goto ai
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto aM
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	h0 = m.G12
	h1 = m.G11
	if eO == 1 {
		goto cL
	}
	av = h0
cM:
	eR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eR {
		bX = av
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eR + 1
	bX = av
	goto F
cE:
	eJ = m.T0[au].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if eJ != 0 {
		r = eJ
		eT = Q
		goto cG
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto v
	}
	hX = m.G37
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = Fn6714(m, eK, hY)
	a = m.M
	if hZ == 0 {
		goto cK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
aH:
	*(*int32)(unsafe.Add(a, uint32(bS))) = eI + 1
	bT = bS
	goto aI
cF:
	if eF <= Q {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l+16+Q<<2)))
	eH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eH {
		bT = bR
		goto aI
	}
	bS = bR
	eI = eH
	goto aH
cL:
	av = h1
	goto cM
cI:
	e0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e0 + 1
cN:
	e1 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	R = m.Env.PyObject_VectorcallMethod(m, h5, b+64, int32(-2147483646), int32(0))
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto X
	}
	bU = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		e4 = bU
		goto cO
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3
cO:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e5
	if e5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	if R == 0 {
		ae = r
		af = 0
		goto W
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if h6 <= bV {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bV + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(h7+bV<<2))) = R
	aY = 0
Y:
	if aY == 0 {
		H = r
		Q = eT
		goto cD
	}
	goto cJ
cP:
	bW = m.Env.PyList_Append(m, n, R)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e6 {
		aY = bW
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e7
	if e7 != 0 {
		aY = bW
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aY = bW
	goto Y
}
func Fn8722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, hb, b, hc, bX, bY, cW, bZ, hd, he, J, br, hf, hg, hh, bs int32
	var cX, aJ, hi, cY, hj, cZ, hk, bt, hl, hm, hn, c0, c1, ho, u, hp int32
	var hq, b0, c2, hr, hs, c3, c4, ht, hu, c5, g, c6, c7, c8, c9, hv int32
	var hw, da, db, bu, dc, hx, b1, bv, dd, hy, de, b2, df, dg, aK, hz int32
	var hA, hB, hC, b3, dh, di, dj, dk, hD, hE, hF, dl, bw, dm, bx, dn int32
	var b4, do, b5, dp, dq, dr, aL, aM, aN, ds, dt, o, b6, du, dv, hG int32
	var dw, hH, by, X, hI, Y, hJ, aO, dx, hK, hL, aP, dy, dz, dA, dB int32
	var dC, dD, c, p, K, dE, dF, dG, dH, hM, hN, dI, h, dJ, dK, dL int32
	var dM, dN, dO, b7, dP, hO, hP, dQ, dR, bz, dS, hQ, b8, bA, dT, hR int32
	var dU, b9, dV, dW, aQ, hS, hT, hU, hV, ca, dX, dY, dZ, hW, hX, hY int32
	var bB, d0, bC, d1, cb, d2, d3, d4, cc, d5, aR, aS, aT, d6, d7, q int32
	var d8, d9, hZ, ea, h0, bD, Z, h1, aa, h2, aU, eb, h3, h4, cd, ec int32
	var ed, ee, ef, eg, eh, e, d, k, ei, ej, h5, h6, h7, h8, ek, el int32
	var em, en, eo, ep, h9, ia, eq, i, er, es, et, ib, ic, eu, ev, bE int32
	var ew, id, ce, bF, ex, ie, ey, cf, ez, eA, aV, ig, ih, ii, ij, cg int32
	var eB, eC, eD, ik, il, im, bG, eE, bH, eF, ch, eG, eH, ci, eI, eJ int32
	var aW, aX, aY, eK, eL, r, eM, eN, in, io, bI, ab, eO, ip, ac, iq int32
	var aZ, eP, ir, is, eQ, eR, eS, eT, eU, eV, l, v, w, eW, eX, eY int32
	var eZ, it, iu, j, e0, e1, e2, iv, iw, e3, e4, bJ, e5, ix, cj, bK int32
	var e6, iy, e7, ck, e8, e9, a0, iz, iA, iB, iC, fa, fb, iD, iE, iF int32
	var bL, fc, bM, fd, cl, fe, ff, fg, fh, cm, a1, a2, a3, fi, fj, s int32
	var fk, fl, iG, iH, bN, ad, fm, iI, ae, iJ, a4, iK, iL, fn, fo, fp int32
	var fq, fr, fs, L, N, O, ft, fu, fv, fw, fx, fy, fz, fA, iM, iN int32
	var fB, f, fC, fD, fE, iO, iP, fF, fG, bO, fH, iQ, cn, bP, fI, iR int32
	var fJ, co, fK, fL, a5, iS, iT, iU, iV, cp, fM, fN, fO, iW, iX, iY int32
	var bQ, fP, bR, fQ, cq, fR, fS, fT, fU, cr, a6, a7, a8, fV, fW, t int32
	var fX, fY, iZ, i0, bS, P, fZ, i1, af, i2, a9, f0, i3, i4, f1, f2 int32
	var f3, f4, f5, f6, Q, R, S, f7, f8, f9, ga, gb, gc, T, x, n int32
	var i5, i6, i7, i8, gd, ge, i9, gf, ja, gg, jb, gh, jc, jd, G, bT int32
	var gi, gj, bU, cs, ct, gk, gl, gm, je, jf, jg, jh, ji, cu, cv, cw int32
	var gn, gp, jj, jk, jl, jm, jn, cx, cy, cz, gq, gr, jo, jp, jq, jr int32
	var js, cA, cB, cC, cD, cE, gs, gt, gu, cF, cG, cH, cI, cJ, gv, gw int32
	var jt, ju, jv, jw, jx, bV, ag, ah, ai, aj, ak, gx, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, gy, gz, cK, cL, cM int32
	var gA, gB, jy, jz, jA, jB, jC, cN, cO, cP, cQ, cR, cS, cT, cU, F int32
	var al, am, an, H, ao, ap, aq, ar, as, at, au, gC, gD, U, av, aw int32
	var V, ax, ay, az, aA, aB, W, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, y, z, A, B, C, D, E, gS, gT, bp, aC int32
	var aD, aE, aF, aG, aH, aI, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, I, bW, g8, g9, ha, bq int32
	var jD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hh, hn, hC, hF, hV, hY, ij, im, iC, iF, iV, iY, ji, jn, js, jx
	_ = jC
	cV = 0
	hb = m.G0
	b = hb - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cV
	hc = m.G1
	jD = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jD
	if l3 == cV {
		goto G
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX < 0 {
		goto b
	}
	if bX == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bt + 30609
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bt + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bt + 89434
	hl = m.G13
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, bt+88888, b+240)
	a = m.M
b:
	ha = m.G1
	Fn8555(m, ha+30574, 229, ha+2168)
	a = m.M
	bq = 0
g:
	m.G0 = b + 304
	return bq
I:
	if u == 0 {
		goto aO
	}
	hp = m.G5
	if u != hp {
		goto aP
	}
	hq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[61])))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		gT = b0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[61])))
	gT = hs
aQ:
	bp = 0
	aC = bp
	aD = gT
	aE = 0
	aF = bp
	aG = bp
	aH = bp
	aI = bp
J:
	gU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gU {
		goto K
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gV
	if gV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if aE == 0 {
		goto o
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gW {
		goto o
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gX
	if gX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	if aC == 0 {
		goto p
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gY {
		goto p
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gZ
	if gZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if aF == 0 {
		goto q
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g0 {
		goto q
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g1
	if g1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	if aH == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g2 {
		goto r
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g3
	if g3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aI == 0 {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g4 {
		goto s
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g5
	if g5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aG == 0 {
		I = aD
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		I = aD
		goto h
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		I = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	I = aD
h:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bW == 0 {
		bq = I
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < g8 {
		bq = I
		goto g
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = g9
	if g9 != 0 {
		bq = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bq = I
	goto g
aR:
	ho = m.Env.PyObject_GetAttr(m, aJ, cY)
	a = m.M
	u = ho
	goto I
aS:
	if J == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
t:
	hi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[55])))
	hj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if cZ == 0 {
		goto aR
	}
	hk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, aJ, cY)
	a = m.M
	u = hk
	goto I
G:
	if l2 != 1 {
		goto aN
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bs
	aJ = bs
	goto t
H:
	bZ = 0
	hd = m.G1
	he = Fn8685(m, l3, l1+l2<<2, b+296, bZ, b+292, l2, bX, hd+30609, bZ)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if he < bZ {
		goto aS
	}
	if l2 != 0 {
		aJ = J
		goto t
	}
	if J != 0 {
		aJ = J
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+288))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = br + 30609
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = br + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = br + 89434
	hf = m.G13
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, br+88888, b+272)
	a = m.M
	goto b
aM:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cW + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bY
	goto H
a:
	gS = m.G1
	Fn8555(m, gS+30574, C, gS+2168)
	a = m.M
	aC = y
	aD = 0
	aE = z
	aF = A
	aG = B
	aH = D
	aI = E
	goto J
L:
	y = ay
	z = ax
	A = az
	B = av
	C = aw
	D = aA
	E = aB
	goto a
M:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	y = gK
	z = gM
	A = gN
	B = gO
	C = gP
	D = gQ
	E = gR
	goto a
i:
	if V == 0 {
		goto u
	}
	gE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gE {
		goto u
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gF
	if gF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if W == 0 {
		goto v
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto v
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gH
	if gH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if U == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gJ
	if gJ != 0 {
		y = ay
		z = ax
		A = az
		B = av
		C = aw
		D = aA
		E = aB
		goto a
	}
	gK = ay
	gL = U
	gM = ax
	gN = az
	gO = av
	gP = aw
	gQ = aA
	gR = aB
	goto M
c:
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	U = ao
	av = au
	aw = an
	V = ap
	ax = aq
	ay = ar
	az = as
	aA = at
	aB = am
	W = al
	goto i
O:
	F = 0
	if cP == F {
		U = F
		av = F
		aw = cO
		V = cQ
		ax = cR
		ay = cS
		az = cT
		aA = cU
		aB = F
		W = F
		goto i
	}
	al = F
	am = F
	an = cO
	H = cP
	ao = F
	ap = cQ
	aq = cR
	ar = cS
	as = cT
	at = cU
	au = F
	goto c
w:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gA {
		goto P
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gB
	if gB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	jy = Fn8717(m)
	a = m.M
	if jy != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cK
	jz = m.G1
	jA = m.G38
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, jz+37992, b+224)
	a = m.M
aV:
	cN = 0
	cO = 234
	cP = X
	cQ = cM
	cR = cN
	cS = cN
	cT = cN
	cU = 0
	goto O
x:
	gy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gy {
		y = bh
		z = bj
		A = bk
		B = bl
		C = bm
		D = bn
		E = bo
		goto a
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gz
	if gz == 0 {
		gK = bh
		gL = bi
		gM = bj
		gN = bk
		gO = bl
		gP = bm
		gQ = bn
		gR = bo
		goto M
	}
	y = bh
	z = bj
	A = bk
	B = bl
	C = bm
	D = bn
	E = bo
	goto a
e:
	bh = ba
	bi = bb
	bj = bc
	bk = bd
	bl = 0
	bm = be
	bn = bf
	bo = bg
	goto x
d:
	gx = 0
	ba = ag
	bb = ah
	bc = ai
	bd = aj
	be = ak
	bf = gx
	bg = gx
	goto e
y:
	gv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	jt = Fn8717(m)
	a = m.M
	if jt != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cH
	ju = m.G1
	jv = m.G38
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, ju+37992, b+176)
	a = m.M
aW:
	bV = 0
	U = 0
	av = bV
	aw = 235
	V = cI
	ax = p
	ay = c
	az = bV
	aA = bV
	aB = bV
	W = Z
	goto i
z:
	y = c
	z = k
	A = e
	B = 0
	C = cF
	D = d
	E = cG
	goto a
R:
	if en == 0 {
		goto aX
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eo + 1
aY:
	ep = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	eq = 0
	i = m.Env.PyObject_VectorcallMethod(m, ia, b+296, int32(-2147483646), eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto S
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if i != 0 {
		goto aZ
	}
	cF = 237
	cG = eq
	goto z
aO:
	em = m.G1
	Fn8555(m, em+30574, 231, em+2168)
	a = m.M
	I = 0
	goto h
aP:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c3 + 1
a0:
	c4 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = u
	c5 = 0
	g = m.Env.PyObject_VectorcallMethod(m, hu, b+296, int32(-2147483646), c5)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto T
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if g != 0 {
		goto a1
	}
	c8 = 0
	dL = c8
	dM = c5
	dN = c8
	dO = 234
a2:
	b7 = 0
	y = dL
	z = dM
	A = dN
	B = b7
	C = dO
	D = b7
	E = b7
	goto a
a3:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hO = m.G21
	if dP == hO {
		goto a4
	}
	hP = m.G20
	if dP != hP {
		goto a5
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dQ != 3 {
		aQ = dQ
		goto U
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dS {
		b8 = dR
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dS + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = hQ
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dT {
		dU = b8
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dT + 1
	hR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dU = hR
a7:
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if dV <= 1073741823 {
		d3 = bA
		d4 = dV
		cc = b9
		d5 = bz
		goto V
	}
	aR = bA
	aS = b9
	aT = bz
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		e = aR
		d = aS
		k = aT
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 == 0 {
		ee = h
		ef = aR
		eg = aS
		eh = aT
		goto X
	}
	e = aR
	d = aS
	k = aT
j:
	ei = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ei {
		goto Y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ej
	if ej != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	h5 = m.G11
	if e == h5 {
		goto Z
	}
	h6 = m.G12
	if e == h6 {
		goto Z
	}
	h7 = m.G5
	if e != h7 {
		goto a8
	}
Z:
	h8 = m.G11
	en = base.B2i32(e == h8)
	goto R
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hv = m.G21
	if c9 == hv {
		goto a9
	}
	hw = m.G20
	if c9 != hw {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if da != 3 {
		aK = da
		goto aa
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dc {
		b1 = db
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dc + 1
	hx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = hx
bb:
	bv = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dd {
		de = b1
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dd + 1
	hy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	de = hy
bc:
	b2 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = *(*int32)(unsafe.Add(a, uint32(b2)))
	if df <= 1073741823 {
		b5 = b2
		dp = bv
		dq = df
		dr = bu
		goto ab
	}
	aL = b2
	aM = bv
	aN = bu
ac:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		c = aL
		p = aM
		K = aN
		goto k
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt == 0 {
		dA = aL
		dB = g
		dC = aM
		dD = aN
		goto ad
	}
	c = aL
	p = aM
	K = aN
k:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bd:
	dH = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	dI = 0
	h = m.Env.PyObject_VectorcallMethod(m, hN, b+296, int32(-2147483646), dI)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto af
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if h != 0 {
		goto a3
	}
	dL = c
	dM = p
	dN = dI
	dO = 235
	goto a2
ad:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	c = dA
	p = dC
	K = dD
	goto k
be:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	hG = m.G1
	dw = 0
	hH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(hH)+112))
	X = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if X != 0 {
		goto bf
	}
	cK = hG + 18628
	cL = 0
	cM = dw
	goto w
ah:
	b6 = 0
	ag = b6
	ah = g
	ai = b6
	aj = b6
	ak = 234
	goto d
ba:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto be
	}
	goto ah
ab:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dq + 1
	aL = b5
	aM = dp
	aN = dr
	goto ac
bg:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dm {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dm + 1
bh:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dn {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dn + 1
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	do = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= do {
		aL = b4
		aM = bx
		aN = bw
		goto ac
	}
	b5 = b4
	dp = bx
	dq = do
	dr = bw
	goto ab
aa:
	if aK < 4 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	hz = m.G1
	hA = m.G38
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+88972, b+192)
	a = m.M
	goto ah
a9:
	dg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dg == 3 {
		goto bg
	}
	aK = dg
	goto aa
bj:
	b3 = 0
	dh = 234
	if !(b3 <= aK) {
		di = 0
		ag = di
		ah = g
		ai = b3
		aj = di
		ak = dh
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aK
	dj = m.G1
	if aK == 1 {
		goto bk
	}
	dk = 18628
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dj + dk
	hD = m.G38
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, dj+37992, b+208)
	a = m.M
	dl = 0
	ag = dl
	ah = g
	ai = b3
	aj = dl
	ak = dh
	goto d
bk:
	dk = 89434
	goto bl
bf:
	hI = m.G1
	Y = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Y == 0 {
		cK = hI + 89434
		cL = 1
		cM = dw
		goto w
	}
	hJ = m.G1
	aO = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aO == 0 {
		cK = hJ + 18628
		cL = 2
		cM = Y
		goto w
	}
	dx = 0
	hK = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hL = Fn8715(m, hK, 3)
	a = m.M
	if !(dx <= hL) {
		aP = 0
		al = aO
		am = aP
		an = 234
		H = X
		ao = o
		ap = Y
		aq = dx
		ar = aP
		as = aP
		at = aP
		au = aP
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		c = aO
		p = Y
		K = X
		goto k
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		c = aO
		p = Y
		K = X
		goto k
	}
	dA = aO
	dB = o
	dC = Y
	dD = X
	goto ad
X:
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	e = ef
	d = eg
	k = eh
	goto j
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d8 {
		goto ai
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d9
	if d9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	hZ = m.G1
	ea = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(h0)+112))
	Z = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if Z != 0 {
		goto bn
	}
	cH = hZ + 18628
	cI = ea
	cJ = 0
	goto y
aj:
	ag = c
	ah = h
	ai = p
	aj = 0
	ak = 235
	goto d
a5:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if q != 0 {
		goto bm
	}
	goto aj
V:
	*(*int32)(unsafe.Add(a, uint32(cc))) = d4 + 1
	aR = d3
	aS = cc
	aT = d5
	goto W
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d0 + 1
bp:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d1 + 1
bq:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741824 <= d2 {
		aR = bC
		aS = cb
		aT = bB
		goto W
	}
	d3 = bC
	d4 = d2
	cc = cb
	d5 = bB
	goto V
U:
	if aQ < 4 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	hS = m.G1
	hT = m.G38
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+88972, b+144)
	a = m.M
	goto aj
a4:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dW == 3 {
		goto bo
	}
	aQ = dW
	goto U
br:
	ca = 0
	dX = 235
	if aQ < ca {
		ag = c
		ah = h
		ai = p
		aj = ca
		ak = dX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aQ
	dY = m.G1
	if aQ == 1 {
		goto bs
	}
	dZ = 18628
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY + dZ
	hW = m.G38
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, dY+37992, b+160)
	a = m.M
	ag = c
	ah = h
	ai = p
	aj = ca
	ak = dX
	goto d
bs:
	dZ = 89434
	goto bt
bn:
	h1 = m.G1
	aa = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aa == 0 {
		cH = h1 + 89434
		cI = ea
		cJ = 1
		goto y
	}
	h2 = m.G1
	aU = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aU == 0 {
		cH = h2 + 18628
		cI = aa
		cJ = 2
		goto y
	}
	eb = 0
	h3 = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	h4 = Fn8715(m, h3, 3)
	a = m.M
	if !(eb <= h4) {
		cd = 0
		al = Z
		am = cd
		an = 235
		H = aU
		ao = q
		ap = aa
		aq = p
		ar = c
		as = eb
		at = cd
		au = cd
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ec {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ed
	if ed != 0 {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ee = q
	ef = aa
	eg = aU
	eh = Z
	goto X
a8:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ek <= el {
		en = el
		goto R
	}
	cF = 236
	cG = ek
	goto z
ak:
	ba = c
	bb = gs
	bc = k
	bd = e
	be = gt
	bf = d
	bg = gu
	goto e
A:
	ba = c
	bb = cD
	bc = k
	bd = e
	be = cE
	bf = d
	bg = 0
	goto e
B:
	cO = cA
	cP = cC
	cQ = cB
	cR = k
	cS = c
	cT = e
	cU = d
	goto O
C:
	gq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gq {
		goto al
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gr
	if gr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	jo = Fn8717(m)
	a = m.M
	if jo != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	jp = m.G1
	jq = m.G38
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, jp+37992, b+128)
	a = m.M
bu:
	cA = 237
	cB = cz
	cC = ab
	goto B
D:
	gn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gn {
		goto am
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gp
	if gp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	jj = Fn8717(m)
	a = m.M
	if jj != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	jk = m.G1
	jl = m.G38
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+37992, b+80)
	a = m.M
bv:
	U = 0
	av = l
	aw = 238
	V = cu
	ax = w
	ay = c
	az = e
	aA = d
	aB = v
	W = ad
	goto i
E:
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gk {
		goto an
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gl
	if gl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	gm = 240
	je = Fn8717(m)
	a = m.M
	if je == 0 {
		goto bw
	}
	cA = gm
	cB = bU
	cC = P
	goto B
f:
	i5 = m.G11
	if n == i5 {
		goto ao
	}
	i6 = m.G12
	if n == i6 {
		goto ao
	}
	i7 = m.G5
	if n != i7 {
		goto bx
	}
ao:
	i8 = m.G11
	ge = base.B2i32(n == i8)
by:
	if ge == 0 {
		goto bz
	}
	G = n
F:
	bT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bT != 0 {
		goto bA
	}
	y = c
	z = T
	A = e
	B = G
	C = 243
	D = d
	E = x
	goto a
ap:
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	T = f9
	x = gb
	n = gc
	goto f
aX:
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
bB:
	fA = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	fB = 0
	f = m.Env.PyObject_VectorcallMethod(m, iN, b+296, int32(-2147483646), fB)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto aq
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if f != 0 {
		goto bC
	}
	cF = 240
	cG = fB
	goto z
aZ:
	et = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ib = m.G21
	if et == ib {
		goto bD
	}
	ic = m.G20
	if et != ic {
		goto bE
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eu != 3 {
		aV = eu
		goto ar
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ew {
		ce = ev
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ew + 1
	id = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = id
bF:
	bF = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ex {
		ey = ce
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ex + 1
	ie = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ey = ie
bG:
	cf = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ez <= 1073741823 {
		eH = ez
		ci = cf
		eI = bE
		eJ = bF
		goto as
	}
	aW = cf
	aX = bE
	aY = bF
at:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		l = aW
		v = aX
		w = aY
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	if eL == 0 {
		eS = i
		eT = aW
		eU = aX
		eV = aY
		goto au
	}
	l = aW
	v = aX
	w = aY
l:
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eW {
		goto av
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eX
	if eX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eY + 1
bH:
	eZ = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	j = m.Env.PyObject_VectorcallMethod(m, iu, b+296, int32(-2147483646), int32(0))
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto aw
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e1
	if e1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	if j != 0 {
		goto bI
	}
	y = c
	z = w
	A = e
	B = l
	C = 238
	D = d
	E = v
	goto a
au:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	l = eT
	v = eU
	w = eV
	goto l
bJ:
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eM {
		goto ax
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eN
	if eN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(io)+112))
	ab = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ab != 0 {
		goto bK
	}
	eO = 0
	cx = in + 18628
	cy = eO
	cz = eO
	goto C
ay:
	cD = i
	cE = 237
	goto A
bE:
	r = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if r != 0 {
		goto bJ
	}
	goto ay
as:
	*(*int32)(unsafe.Add(a, uint32(ci))) = eH + 1
	aW = ci
	aX = eI
	aY = eJ
	goto at
bL:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eE {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eE + 1
bM:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eF {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eF + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= eG {
		aW = ch
		aX = bG
		aY = bH
		goto at
	}
	eH = eG
	ci = ch
	eI = bG
	eJ = bH
	goto as
ar:
	if aV < 4 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	ig = m.G1
	ih = m.G38
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, ig+88972, b+96)
	a = m.M
	goto ay
bD:
	eA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eA == 3 {
		goto bL
	}
	aV = eA
	goto ar
bO:
	cg = 0
	eB = 237
	if aV < cg {
		gs = i
		gt = eB
		gu = cg
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	eC = m.G1
	if aV == 1 {
		goto bP
	}
	eD = 18628
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eC + eD
	ik = m.G38
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, eC+37992, b+112)
	a = m.M
	ba = c
	bb = i
	bc = k
	bd = e
	be = eB
	bf = d
	bg = cg
	goto e
bP:
	eD = 89434
	goto bQ
bK:
	ip = m.G1
	ac = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ac == 0 {
		cx = ip + 89434
		cy = 1
		cz = 0
		goto C
	}
	iq = m.G1
	aZ = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aZ == 0 {
		cx = iq + 18628
		cy = 2
		cz = ac
		goto C
	}
	eP = 0
	ir = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	is = Fn8715(m, ir, 3)
	a = m.M
	if !(eP <= is) {
		al = aZ
		am = eP
		an = 237
		H = ab
		ao = r
		ap = ac
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eS = r
	eT = aZ
	eU = ab
	eV = ac
	goto au
bI:
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iv = m.G21
	if e2 == iv {
		goto bR
	}
	iw = m.G20
	if e2 != iw {
		goto bS
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e3 != 3 {
		a0 = e3
		goto az
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e5 {
		cj = e4
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e5 + 1
	ix = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = ix
bT:
	bK = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e6 {
		e7 = cj
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e6 + 1
	iy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e7 = iy
bU:
	ck = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if e8 <= 1073741823 {
		ff = bK
		fg = e8
		fh = bJ
		cm = ck
		goto aA
	}
	a1 = bK
	a2 = bJ
	a3 = ck
aB:
	fi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fi {
		L = a1
		N = a2
		O = a3
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fj
	if fj == 0 {
		fp = j
		fq = a1
		fr = a2
		fs = a3
		goto aC
	}
	L = a1
	N = a2
	O = a3
m:
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto aD
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fu
	if fu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fv {
		goto aE
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fw
	if fw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aE:
	fx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fx {
		T = L
		x = v
		n = O
		goto f
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fy
	if fy == 0 {
		f9 = L
		ga = l
		gb = v
		gc = O
		goto ap
	}
	T = L
	x = v
	n = O
	goto f
aC:
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
	L = fq
	N = fr
	O = fs
	goto m
bV:
	fk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fk {
		goto aF
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fl
	if fl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	ad = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ad != 0 {
		goto bW
	}
	fm = 0
	cu = fm
	cv = iG + 18628
	cw = fm
	goto D
aG:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 238
	bn = d
	bo = v
	goto x
bS:
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto bV
	}
	goto aG
aA:
	*(*int32)(unsafe.Add(a, uint32(cm))) = fg + 1
	a1 = ff
	a2 = fh
	a3 = cm
	goto aB
bX:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fc {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fc + 1
bY:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fd {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fd + 1
bZ:
	cl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= fe {
		a1 = bM
		a2 = bL
		a3 = cl
		goto aB
	}
	ff = bM
	fg = fe
	fh = bL
	cm = cl
	goto aA
az:
	if a0 < 4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	iz = m.G1
	iA = m.G38
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+88972, b+48)
	a = m.M
	goto aG
bR:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e9 == 3 {
		goto bX
	}
	a0 = e9
	goto az
b0:
	if a0 < 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fa = m.G1
	if a0 == 1 {
		goto b2
	}
	fb = 18628
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fa + fb
	iD = m.G38
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, fa+37992, b+64)
	a = m.M
b1:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 238
	bn = d
	bo = v
	goto x
b2:
	fb = 89434
	goto b3
bW:
	iI = m.G1
	ae = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ae == 0 {
		cu = 0
		cv = iI + 89434
		cw = 1
		goto D
	}
	iJ = m.G1
	a4 = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if a4 == 0 {
		cu = ae
		cv = iJ + 18628
		cw = 2
		goto D
	}
	iK = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iL = Fn8715(m, iK, 3)
	a = m.M
	if !(0 <= iL) {
		al = ad
		am = v
		an = 238
		H = a4
		ao = s
		ap = ae
		aq = w
		ar = c
		as = e
		at = d
		au = l
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fp = s
	fq = ae
	fr = ad
	fs = a4
	goto aC
bC:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iO = m.G21
	if fE == iO {
		goto b4
	}
	iP = m.G20
	if fE != iP {
		goto b5
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fF != 3 {
		a5 = fF
		goto aH
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fH {
		cn = fG
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fH + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = iQ
b6:
	bP = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fI {
		fJ = cn
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fI + 1
	iR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fJ = iR
b7:
	co = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(co)))
	if fK <= 1073741823 {
		fS = bP
		fT = fK
		fU = bO
		cr = co
		goto aI
	}
	a6 = bP
	a7 = bO
	a8 = co
aJ:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		Q = a6
		R = a7
		S = a8
		goto n
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fW
	if fW == 0 {
		f3 = f
		f4 = a6
		f5 = a7
		f6 = a8
		goto aK
	}
	Q = a6
	R = a7
	S = a8
n:
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		T = Q
		x = R
		n = S
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	if f8 != 0 {
		T = Q
		x = R
		n = S
		goto f
	}
	f9 = Q
	ga = k
	gb = R
	gc = S
	goto ap
aK:
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	Q = f4
	R = f5
	S = f6
	goto n
b5:
	t = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if t != 0 {
		goto b8
	}
	cD = f
	cE = 240
	goto A
aI:
	*(*int32)(unsafe.Add(a, uint32(cr))) = fT + 1
	a6 = fS
	a7 = fU
	a8 = cr
	goto aJ
b9:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fP + 1
ca:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fQ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fQ + 1
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741824 <= fR {
		a6 = bR
		a7 = bQ
		a8 = cq
		goto aJ
	}
	fS = bR
	fT = fR
	fU = bQ
	cr = cq
	goto aI
aH:
	if a5 < 4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iS = m.G1
	iT = m.G38
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+88972, b)
	a = m.M
	cD = f
	cE = 240
	goto A
b4:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fL == 3 {
		goto b9
	}
	a5 = fL
	goto aH
cc:
	cp = 0
	fM = 240
	if a5 < cp {
		gs = f
		gt = fM
		gu = cp
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	fN = m.G1
	if a5 == 1 {
		goto cd
	}
	fO = 18628
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fN + fO
	iW = m.G38
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fN+37992, b+16)
	a = m.M
	ba = c
	bb = f
	bc = k
	bd = e
	be = fM
	bf = d
	bg = cp
	goto e
cd:
	fO = 89434
	goto ce
b8:
	fX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fX {
		goto aL
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fY
	if fY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(i0)+112))
	P = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if P == 0 {
		fZ = 0
		bU = fZ
		cs = iZ + 18628
		ct = fZ
		goto E
	}
	i1 = m.G1
	af = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if af == 0 {
		bU = 0
		cs = i1 + 89434
		ct = 1
		goto E
	}
	i2 = m.G1
	a9 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if a9 == 0 {
		bU = af
		cs = i2 + 18628
		ct = 2
		goto E
	}
	f0 = 0
	i3 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	i4 = Fn8715(m, i3, 3)
	a = m.M
	if !(f0 <= i4) {
		al = a9
		am = f0
		an = 240
		H = P
		ao = t
		ap = af
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f1 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f2
	if f2 != 0 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f3 = t
	f4 = af
	f5 = P
	f6 = a9
	goto aK
bx:
	gd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= gd {
		ge = gd
		goto by
	}
	y = c
	z = T
	A = e
	B = n
	C = 241
	D = d
	E = x
	goto a
bz:
	i9 = m.G5
	gf = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < gf {
		goto cf
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = gf + 1
cf:
	gg = *(*int32)(unsafe.Add(a, uint32(n)))
	jb = m.G5
	if 1073741823 < gg {
		G = jb
		goto F
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gh
	jc = m.G5
	if gh != 0 {
		G = jc
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	jd = m.G5
	G = jd
	goto F
bA:
	gi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gi {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gi + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = x
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gj + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = G
	aC = c
	aD = bT
	aE = T
	aF = e
	aG = G
	aH = d
	aI = x
	goto J
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	jf = m.G1
	jg = m.G38
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+37992, b+32)
	a = m.M
	cA = gm
	cB = bU
	cC = P
	goto B
}
func Fn8724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, hb, b, hc, bX, bY, cW, bZ, hd, he, J, br, hf, hg, hh, bs int32
	var cX, aJ, hi, cY, hj, cZ, hk, bt, hl, hm, hn, c0, c1, ho, u, hp int32
	var hq, b0, c2, hr, hs, c3, c4, ht, hu, c5, g, c6, c7, c8, c9, hv int32
	var hw, da, db, bu, dc, hx, b1, bv, dd, hy, de, b2, df, dg, aK, hz int32
	var hA, hB, hC, b3, dh, di, dj, dk, hD, hE, hF, dl, bw, dm, bx, dn int32
	var b4, do, b5, dp, dq, dr, aL, aM, aN, ds, dt, o, b6, du, dv, hG int32
	var dw, hH, by, X, hI, Y, hJ, aO, dx, hK, hL, aP, dy, dz, dA, dB int32
	var dC, dD, c, p, K, dE, dF, dG, dH, hM, hN, dI, h, dJ, dK, dL int32
	var dM, dN, dO, b7, dP, hO, hP, dQ, dR, bz, dS, hQ, b8, bA, dT, hR int32
	var dU, b9, dV, dW, aQ, hS, hT, hU, hV, ca, dX, dY, dZ, hW, hX, hY int32
	var bB, d0, bC, d1, cb, d2, d3, d4, cc, d5, aR, aS, aT, d6, d7, q int32
	var d8, d9, hZ, ea, h0, bD, Z, h1, aa, h2, aU, eb, h3, h4, cd, ec int32
	var ed, ee, ef, eg, eh, e, d, k, ei, ej, h5, h6, h7, h8, ek, el int32
	var em, en, eo, ep, h9, ia, eq, i, er, es, et, ib, ic, eu, ev, bE int32
	var ew, id, ce, bF, ex, ie, ey, cf, ez, eA, aV, ig, ih, ii, ij, cg int32
	var eB, eC, eD, ik, il, im, bG, eE, bH, eF, ch, eG, eH, ci, eI, eJ int32
	var aW, aX, aY, eK, eL, r, eM, eN, in, io, bI, ab, eO, ip, ac, iq int32
	var aZ, eP, ir, is, eQ, eR, eS, eT, eU, eV, l, v, w, eW, eX, eY int32
	var eZ, it, iu, j, e0, e1, e2, iv, iw, e3, e4, bJ, e5, ix, cj, bK int32
	var e6, iy, e7, ck, e8, e9, a0, iz, iA, iB, iC, fa, fb, iD, iE, iF int32
	var bL, fc, bM, fd, cl, fe, ff, fg, fh, cm, a1, a2, a3, fi, fj, s int32
	var fk, fl, iG, iH, bN, ad, fm, iI, ae, iJ, a4, iK, iL, fn, fo, fp int32
	var fq, fr, fs, L, N, O, ft, fu, fv, fw, fx, fy, fz, fA, iM, iN int32
	var fB, f, fC, fD, fE, iO, iP, fF, fG, bO, fH, iQ, cn, bP, fI, iR int32
	var fJ, co, fK, fL, a5, iS, iT, iU, iV, cp, fM, fN, fO, iW, iX, iY int32
	var bQ, fP, bR, fQ, cq, fR, fS, fT, fU, cr, a6, a7, a8, fV, fW, t int32
	var fX, fY, iZ, i0, bS, P, fZ, i1, af, i2, a9, f0, i3, i4, f1, f2 int32
	var f3, f4, f5, f6, Q, R, S, f7, f8, f9, ga, gb, gc, T, x, n int32
	var i5, i6, i7, i8, gd, ge, i9, gf, ja, gg, jb, gh, jc, jd, G, bT int32
	var gi, gj, bU, cs, ct, gk, gl, gm, je, jf, jg, jh, ji, cu, cv, cw int32
	var gn, gp, jj, jk, jl, jm, jn, cx, cy, cz, gq, gr, jo, jp, jq, jr int32
	var js, cA, cB, cC, cD, cE, gs, gt, gu, cF, cG, cH, cI, cJ, gv, gw int32
	var jt, ju, jv, jw, jx, bV, ag, ah, ai, aj, ak, gx, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, gy, gz, cK, cL, cM int32
	var gA, gB, jy, jz, jA, jB, jC, cN, cO, cP, cQ, cR, cS, cT, cU, F int32
	var al, am, an, H, ao, ap, aq, ar, as, at, au, gC, gD, U, av, aw int32
	var V, ax, ay, az, aA, aB, W, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, y, z, A, B, C, D, E, gS, gT, bp, aC int32
	var aD, aE, aF, aG, aH, aI, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, I, bW, g8, g9, ha, bq int32
	var jD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hh, hn, hC, hF, hV, hY, ij, im, iC, iF, iV, iY, ji, jn, js, jx
	_ = jC
	cV = 0
	hb = m.G0
	b = hb - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cV
	hc = m.G1
	jD = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jD
	if l3 == cV {
		goto G
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX < 0 {
		goto b
	}
	if bX == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bt + 30609
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bt + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bt + 89434
	hl = m.G13
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, bt+88888, b+240)
	a = m.M
b:
	ha = m.G1
	Fn8555(m, ha+30527, 263, ha+2168)
	a = m.M
	bq = 0
g:
	m.G0 = b + 304
	return bq
I:
	if u == 0 {
		goto aO
	}
	hp = m.G5
	if u != hp {
		goto aP
	}
	hq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[61])))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		gT = b0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[61])))
	gT = hs
aQ:
	bp = 0
	aC = bp
	aD = gT
	aE = 0
	aF = bp
	aG = bp
	aH = bp
	aI = bp
J:
	gU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gU {
		goto K
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gV
	if gV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if aE == 0 {
		goto o
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gW {
		goto o
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gX
	if gX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	if aC == 0 {
		goto p
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gY {
		goto p
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gZ
	if gZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if aF == 0 {
		goto q
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g0 {
		goto q
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g1
	if g1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	if aH == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g2 {
		goto r
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g3
	if g3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aI == 0 {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g4 {
		goto s
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g5
	if g5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aG == 0 {
		I = aD
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		I = aD
		goto h
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		I = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	I = aD
h:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bW == 0 {
		bq = I
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < g8 {
		bq = I
		goto g
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = g9
	if g9 != 0 {
		bq = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bq = I
	goto g
aR:
	ho = m.Env.PyObject_GetAttr(m, aJ, cY)
	a = m.M
	u = ho
	goto I
aS:
	if J == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
t:
	hi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[55])))
	hj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if cZ == 0 {
		goto aR
	}
	hk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, aJ, cY)
	a = m.M
	u = hk
	goto I
G:
	if l2 != 1 {
		goto aN
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bs
	aJ = bs
	goto t
H:
	bZ = 0
	hd = m.G1
	he = Fn8685(m, l3, l1+l2<<2, b+296, bZ, b+292, l2, bX, hd+30609, bZ)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if he < bZ {
		goto aS
	}
	if l2 != 0 {
		aJ = J
		goto t
	}
	if J != 0 {
		aJ = J
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+288))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = br + 30609
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = br + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = br + 89434
	hf = m.G13
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, br+88888, b+272)
	a = m.M
	goto b
aM:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cW + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bY
	goto H
a:
	gS = m.G1
	Fn8555(m, gS+30527, C, gS+2168)
	a = m.M
	aC = y
	aD = 0
	aE = z
	aF = A
	aG = B
	aH = D
	aI = E
	goto J
L:
	y = ay
	z = ax
	A = az
	B = av
	C = aw
	D = aA
	E = aB
	goto a
M:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	y = gK
	z = gM
	A = gN
	B = gO
	C = gP
	D = gQ
	E = gR
	goto a
i:
	if V == 0 {
		goto u
	}
	gE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gE {
		goto u
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gF
	if gF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if W == 0 {
		goto v
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto v
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gH
	if gH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if U == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gJ
	if gJ != 0 {
		y = ay
		z = ax
		A = az
		B = av
		C = aw
		D = aA
		E = aB
		goto a
	}
	gK = ay
	gL = U
	gM = ax
	gN = az
	gO = av
	gP = aw
	gQ = aA
	gR = aB
	goto M
c:
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	U = ao
	av = au
	aw = an
	V = ap
	ax = aq
	ay = ar
	az = as
	aA = at
	aB = am
	W = al
	goto i
O:
	F = 0
	if cP == F {
		U = F
		av = F
		aw = cO
		V = cQ
		ax = cR
		ay = cS
		az = cT
		aA = cU
		aB = F
		W = F
		goto i
	}
	al = F
	am = F
	an = cO
	H = cP
	ao = F
	ap = cQ
	aq = cR
	ar = cS
	as = cT
	at = cU
	au = F
	goto c
w:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gA {
		goto P
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gB
	if gB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	jy = Fn8717(m)
	a = m.M
	if jy != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cK
	jz = m.G1
	jA = m.G38
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, jz+37992, b+224)
	a = m.M
aV:
	cN = 0
	cO = 268
	cP = X
	cQ = cM
	cR = cN
	cS = cN
	cT = cN
	cU = 0
	goto O
x:
	gy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gy {
		y = bh
		z = bj
		A = bk
		B = bl
		C = bm
		D = bn
		E = bo
		goto a
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gz
	if gz == 0 {
		gK = bh
		gL = bi
		gM = bj
		gN = bk
		gO = bl
		gP = bm
		gQ = bn
		gR = bo
		goto M
	}
	y = bh
	z = bj
	A = bk
	B = bl
	C = bm
	D = bn
	E = bo
	goto a
e:
	bh = ba
	bi = bb
	bj = bc
	bk = bd
	bl = 0
	bm = be
	bn = bf
	bo = bg
	goto x
d:
	gx = 0
	ba = ag
	bb = ah
	bc = ai
	bd = aj
	be = ak
	bf = gx
	bg = gx
	goto e
y:
	gv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	jt = Fn8717(m)
	a = m.M
	if jt != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cH
	ju = m.G1
	jv = m.G38
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, ju+37992, b+176)
	a = m.M
aW:
	bV = 0
	U = 0
	av = bV
	aw = 269
	V = cI
	ax = p
	ay = c
	az = bV
	aA = bV
	aB = bV
	W = Z
	goto i
z:
	y = c
	z = k
	A = e
	B = 0
	C = cF
	D = d
	E = cG
	goto a
R:
	if en == 0 {
		goto aX
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eo + 1
aY:
	ep = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	eq = 0
	i = m.Env.PyObject_VectorcallMethod(m, ia, b+296, int32(-2147483646), eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto S
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if i != 0 {
		goto aZ
	}
	cF = 271
	cG = eq
	goto z
aO:
	em = m.G1
	Fn8555(m, em+30527, 265, em+2168)
	a = m.M
	I = 0
	goto h
aP:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c3 + 1
a0:
	c4 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = u
	c5 = 0
	g = m.Env.PyObject_VectorcallMethod(m, hu, b+296, int32(-2147483646), c5)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto T
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if g != 0 {
		goto a1
	}
	c8 = 0
	dL = c8
	dM = c5
	dN = c8
	dO = 268
a2:
	b7 = 0
	y = dL
	z = dM
	A = dN
	B = b7
	C = dO
	D = b7
	E = b7
	goto a
a3:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hO = m.G21
	if dP == hO {
		goto a4
	}
	hP = m.G20
	if dP != hP {
		goto a5
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dQ != 3 {
		aQ = dQ
		goto U
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dS {
		b8 = dR
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dS + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = hQ
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dT {
		dU = b8
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dT + 1
	hR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dU = hR
a7:
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if dV <= 1073741823 {
		d3 = bA
		d4 = dV
		cc = b9
		d5 = bz
		goto V
	}
	aR = bA
	aS = b9
	aT = bz
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		e = aR
		d = aS
		k = aT
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 == 0 {
		ee = h
		ef = aR
		eg = aS
		eh = aT
		goto X
	}
	e = aR
	d = aS
	k = aT
j:
	ei = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ei {
		goto Y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ej
	if ej != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	h5 = m.G11
	if e == h5 {
		goto Z
	}
	h6 = m.G12
	if e == h6 {
		goto Z
	}
	h7 = m.G5
	if e != h7 {
		goto a8
	}
Z:
	h8 = m.G11
	en = base.B2i32(e == h8)
	goto R
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hv = m.G21
	if c9 == hv {
		goto a9
	}
	hw = m.G20
	if c9 != hw {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if da != 3 {
		aK = da
		goto aa
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dc {
		b1 = db
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dc + 1
	hx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = hx
bb:
	bv = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dd {
		de = b1
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dd + 1
	hy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	de = hy
bc:
	b2 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = *(*int32)(unsafe.Add(a, uint32(b2)))
	if df <= 1073741823 {
		b5 = b2
		dp = bv
		dq = df
		dr = bu
		goto ab
	}
	aL = b2
	aM = bv
	aN = bu
ac:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		c = aL
		p = aM
		K = aN
		goto k
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt == 0 {
		dA = aL
		dB = g
		dC = aM
		dD = aN
		goto ad
	}
	c = aL
	p = aM
	K = aN
k:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bd:
	dH = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	dI = 0
	h = m.Env.PyObject_VectorcallMethod(m, hN, b+296, int32(-2147483646), dI)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto af
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if h != 0 {
		goto a3
	}
	dL = c
	dM = p
	dN = dI
	dO = 269
	goto a2
ad:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	c = dA
	p = dC
	K = dD
	goto k
be:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	hG = m.G1
	dw = 0
	hH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(hH)+112))
	X = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if X != 0 {
		goto bf
	}
	cK = hG + 18628
	cL = 0
	cM = dw
	goto w
ah:
	b6 = 0
	ag = b6
	ah = g
	ai = b6
	aj = b6
	ak = 268
	goto d
ba:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto be
	}
	goto ah
ab:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dq + 1
	aL = b5
	aM = dp
	aN = dr
	goto ac
bg:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dm {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dm + 1
bh:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dn {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dn + 1
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	do = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= do {
		aL = b4
		aM = bx
		aN = bw
		goto ac
	}
	b5 = b4
	dp = bx
	dq = do
	dr = bw
	goto ab
aa:
	if aK < 4 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	hz = m.G1
	hA = m.G38
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+88972, b+192)
	a = m.M
	goto ah
a9:
	dg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dg == 3 {
		goto bg
	}
	aK = dg
	goto aa
bj:
	b3 = 0
	dh = 268
	if !(b3 <= aK) {
		di = 0
		ag = di
		ah = g
		ai = b3
		aj = di
		ak = dh
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aK
	dj = m.G1
	if aK == 1 {
		goto bk
	}
	dk = 18628
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dj + dk
	hD = m.G38
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, dj+37992, b+208)
	a = m.M
	dl = 0
	ag = dl
	ah = g
	ai = b3
	aj = dl
	ak = dh
	goto d
bk:
	dk = 89434
	goto bl
bf:
	hI = m.G1
	Y = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Y == 0 {
		cK = hI + 89434
		cL = 1
		cM = dw
		goto w
	}
	hJ = m.G1
	aO = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aO == 0 {
		cK = hJ + 18628
		cL = 2
		cM = Y
		goto w
	}
	dx = 0
	hK = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hL = Fn8715(m, hK, 3)
	a = m.M
	if !(dx <= hL) {
		aP = 0
		al = aO
		am = aP
		an = 268
		H = X
		ao = o
		ap = Y
		aq = dx
		ar = aP
		as = aP
		at = aP
		au = aP
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		c = aO
		p = Y
		K = X
		goto k
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		c = aO
		p = Y
		K = X
		goto k
	}
	dA = aO
	dB = o
	dC = Y
	dD = X
	goto ad
X:
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	e = ef
	d = eg
	k = eh
	goto j
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d8 {
		goto ai
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d9
	if d9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	hZ = m.G1
	ea = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(h0)+112))
	Z = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if Z != 0 {
		goto bn
	}
	cH = hZ + 18628
	cI = ea
	cJ = 0
	goto y
aj:
	ag = c
	ah = h
	ai = p
	aj = 0
	ak = 269
	goto d
a5:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if q != 0 {
		goto bm
	}
	goto aj
V:
	*(*int32)(unsafe.Add(a, uint32(cc))) = d4 + 1
	aR = d3
	aS = cc
	aT = d5
	goto W
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d0 + 1
bp:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d1 + 1
bq:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741824 <= d2 {
		aR = bC
		aS = cb
		aT = bB
		goto W
	}
	d3 = bC
	d4 = d2
	cc = cb
	d5 = bB
	goto V
U:
	if aQ < 4 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	hS = m.G1
	hT = m.G38
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+88972, b+144)
	a = m.M
	goto aj
a4:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dW == 3 {
		goto bo
	}
	aQ = dW
	goto U
br:
	ca = 0
	dX = 269
	if aQ < ca {
		ag = c
		ah = h
		ai = p
		aj = ca
		ak = dX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aQ
	dY = m.G1
	if aQ == 1 {
		goto bs
	}
	dZ = 18628
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY + dZ
	hW = m.G38
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, dY+37992, b+160)
	a = m.M
	ag = c
	ah = h
	ai = p
	aj = ca
	ak = dX
	goto d
bs:
	dZ = 89434
	goto bt
bn:
	h1 = m.G1
	aa = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aa == 0 {
		cH = h1 + 89434
		cI = ea
		cJ = 1
		goto y
	}
	h2 = m.G1
	aU = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aU == 0 {
		cH = h2 + 18628
		cI = aa
		cJ = 2
		goto y
	}
	eb = 0
	h3 = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	h4 = Fn8715(m, h3, 3)
	a = m.M
	if !(eb <= h4) {
		cd = 0
		al = Z
		am = cd
		an = 269
		H = aU
		ao = q
		ap = aa
		aq = p
		ar = c
		as = eb
		at = cd
		au = cd
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ec {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ed
	if ed != 0 {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ee = q
	ef = aa
	eg = aU
	eh = Z
	goto X
a8:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ek <= el {
		en = el
		goto R
	}
	cF = 270
	cG = ek
	goto z
ak:
	ba = c
	bb = gs
	bc = k
	bd = e
	be = gt
	bf = d
	bg = gu
	goto e
A:
	ba = c
	bb = cD
	bc = k
	bd = e
	be = cE
	bf = d
	bg = 0
	goto e
B:
	cO = cA
	cP = cC
	cQ = cB
	cR = k
	cS = c
	cT = e
	cU = d
	goto O
C:
	gq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gq {
		goto al
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gr
	if gr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	jo = Fn8717(m)
	a = m.M
	if jo != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	jp = m.G1
	jq = m.G38
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, jp+37992, b+128)
	a = m.M
bu:
	cA = 271
	cB = cz
	cC = ab
	goto B
D:
	gn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gn {
		goto am
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gp
	if gp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	jj = Fn8717(m)
	a = m.M
	if jj != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	jk = m.G1
	jl = m.G38
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+37992, b+80)
	a = m.M
bv:
	U = 0
	av = l
	aw = 272
	V = cu
	ax = w
	ay = c
	az = e
	aA = d
	aB = v
	W = ad
	goto i
E:
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gk {
		goto an
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gl
	if gl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	gm = 274
	je = Fn8717(m)
	a = m.M
	if je == 0 {
		goto bw
	}
	cA = gm
	cB = bU
	cC = P
	goto B
f:
	i5 = m.G11
	if n == i5 {
		goto ao
	}
	i6 = m.G12
	if n == i6 {
		goto ao
	}
	i7 = m.G5
	if n != i7 {
		goto bx
	}
ao:
	i8 = m.G11
	ge = base.B2i32(n == i8)
by:
	if ge == 0 {
		goto bz
	}
	G = n
F:
	bT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bT != 0 {
		goto bA
	}
	y = c
	z = T
	A = e
	B = G
	C = 277
	D = d
	E = x
	goto a
ap:
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	T = f9
	x = gb
	n = gc
	goto f
aX:
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
bB:
	fA = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	fB = 0
	f = m.Env.PyObject_VectorcallMethod(m, iN, b+296, int32(-2147483646), fB)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto aq
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if f != 0 {
		goto bC
	}
	cF = 274
	cG = fB
	goto z
aZ:
	et = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ib = m.G21
	if et == ib {
		goto bD
	}
	ic = m.G20
	if et != ic {
		goto bE
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eu != 3 {
		aV = eu
		goto ar
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ew {
		ce = ev
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ew + 1
	id = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = id
bF:
	bF = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ex {
		ey = ce
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ex + 1
	ie = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ey = ie
bG:
	cf = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ez <= 1073741823 {
		eH = ez
		ci = cf
		eI = bE
		eJ = bF
		goto as
	}
	aW = cf
	aX = bE
	aY = bF
at:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		l = aW
		v = aX
		w = aY
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	if eL == 0 {
		eS = i
		eT = aW
		eU = aX
		eV = aY
		goto au
	}
	l = aW
	v = aX
	w = aY
l:
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eW {
		goto av
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eX
	if eX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eY + 1
bH:
	eZ = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	j = m.Env.PyObject_VectorcallMethod(m, iu, b+296, int32(-2147483646), int32(0))
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto aw
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e1
	if e1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	if j != 0 {
		goto bI
	}
	y = c
	z = w
	A = e
	B = l
	C = 272
	D = d
	E = v
	goto a
au:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	l = eT
	v = eU
	w = eV
	goto l
bJ:
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eM {
		goto ax
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eN
	if eN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(io)+112))
	ab = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ab != 0 {
		goto bK
	}
	eO = 0
	cx = in + 18628
	cy = eO
	cz = eO
	goto C
ay:
	cD = i
	cE = 271
	goto A
bE:
	r = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if r != 0 {
		goto bJ
	}
	goto ay
as:
	*(*int32)(unsafe.Add(a, uint32(ci))) = eH + 1
	aW = ci
	aX = eI
	aY = eJ
	goto at
bL:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eE {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eE + 1
bM:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eF {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eF + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= eG {
		aW = ch
		aX = bG
		aY = bH
		goto at
	}
	eH = eG
	ci = ch
	eI = bG
	eJ = bH
	goto as
ar:
	if aV < 4 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	ig = m.G1
	ih = m.G38
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, ig+88972, b+96)
	a = m.M
	goto ay
bD:
	eA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eA == 3 {
		goto bL
	}
	aV = eA
	goto ar
bO:
	cg = 0
	eB = 271
	if aV < cg {
		gs = i
		gt = eB
		gu = cg
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	eC = m.G1
	if aV == 1 {
		goto bP
	}
	eD = 18628
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eC + eD
	ik = m.G38
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, eC+37992, b+112)
	a = m.M
	ba = c
	bb = i
	bc = k
	bd = e
	be = eB
	bf = d
	bg = cg
	goto e
bP:
	eD = 89434
	goto bQ
bK:
	ip = m.G1
	ac = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ac == 0 {
		cx = ip + 89434
		cy = 1
		cz = 0
		goto C
	}
	iq = m.G1
	aZ = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aZ == 0 {
		cx = iq + 18628
		cy = 2
		cz = ac
		goto C
	}
	eP = 0
	ir = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	is = Fn8715(m, ir, 3)
	a = m.M
	if !(eP <= is) {
		al = aZ
		am = eP
		an = 271
		H = ab
		ao = r
		ap = ac
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eS = r
	eT = aZ
	eU = ab
	eV = ac
	goto au
bI:
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iv = m.G21
	if e2 == iv {
		goto bR
	}
	iw = m.G20
	if e2 != iw {
		goto bS
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e3 != 3 {
		a0 = e3
		goto az
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e5 {
		cj = e4
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e5 + 1
	ix = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = ix
bT:
	bK = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e6 {
		e7 = cj
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e6 + 1
	iy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e7 = iy
bU:
	ck = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if e8 <= 1073741823 {
		ff = bK
		fg = e8
		fh = bJ
		cm = ck
		goto aA
	}
	a1 = bK
	a2 = bJ
	a3 = ck
aB:
	fi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fi {
		L = a1
		N = a2
		O = a3
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fj
	if fj == 0 {
		fp = j
		fq = a1
		fr = a2
		fs = a3
		goto aC
	}
	L = a1
	N = a2
	O = a3
m:
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto aD
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fu
	if fu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fv {
		goto aE
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fw
	if fw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aE:
	fx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fx {
		T = L
		x = v
		n = O
		goto f
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fy
	if fy == 0 {
		f9 = L
		ga = l
		gb = v
		gc = O
		goto ap
	}
	T = L
	x = v
	n = O
	goto f
aC:
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
	L = fq
	N = fr
	O = fs
	goto m
bV:
	fk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fk {
		goto aF
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fl
	if fl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	ad = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ad != 0 {
		goto bW
	}
	fm = 0
	cu = fm
	cv = iG + 18628
	cw = fm
	goto D
aG:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 272
	bn = d
	bo = v
	goto x
bS:
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto bV
	}
	goto aG
aA:
	*(*int32)(unsafe.Add(a, uint32(cm))) = fg + 1
	a1 = ff
	a2 = fh
	a3 = cm
	goto aB
bX:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fc {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fc + 1
bY:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fd {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fd + 1
bZ:
	cl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= fe {
		a1 = bM
		a2 = bL
		a3 = cl
		goto aB
	}
	ff = bM
	fg = fe
	fh = bL
	cm = cl
	goto aA
az:
	if a0 < 4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	iz = m.G1
	iA = m.G38
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+88972, b+48)
	a = m.M
	goto aG
bR:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e9 == 3 {
		goto bX
	}
	a0 = e9
	goto az
b0:
	if a0 < 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fa = m.G1
	if a0 == 1 {
		goto b2
	}
	fb = 18628
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fa + fb
	iD = m.G38
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, fa+37992, b+64)
	a = m.M
b1:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 272
	bn = d
	bo = v
	goto x
b2:
	fb = 89434
	goto b3
bW:
	iI = m.G1
	ae = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ae == 0 {
		cu = 0
		cv = iI + 89434
		cw = 1
		goto D
	}
	iJ = m.G1
	a4 = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if a4 == 0 {
		cu = ae
		cv = iJ + 18628
		cw = 2
		goto D
	}
	iK = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iL = Fn8715(m, iK, 3)
	a = m.M
	if !(0 <= iL) {
		al = ad
		am = v
		an = 272
		H = a4
		ao = s
		ap = ae
		aq = w
		ar = c
		as = e
		at = d
		au = l
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fp = s
	fq = ae
	fr = ad
	fs = a4
	goto aC
bC:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iO = m.G21
	if fE == iO {
		goto b4
	}
	iP = m.G20
	if fE != iP {
		goto b5
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fF != 3 {
		a5 = fF
		goto aH
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fH {
		cn = fG
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fH + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = iQ
b6:
	bP = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fI {
		fJ = cn
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fI + 1
	iR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fJ = iR
b7:
	co = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(co)))
	if fK <= 1073741823 {
		fS = bP
		fT = fK
		fU = bO
		cr = co
		goto aI
	}
	a6 = bP
	a7 = bO
	a8 = co
aJ:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		Q = a6
		R = a7
		S = a8
		goto n
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fW
	if fW == 0 {
		f3 = f
		f4 = a6
		f5 = a7
		f6 = a8
		goto aK
	}
	Q = a6
	R = a7
	S = a8
n:
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		T = Q
		x = R
		n = S
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	if f8 != 0 {
		T = Q
		x = R
		n = S
		goto f
	}
	f9 = Q
	ga = k
	gb = R
	gc = S
	goto ap
aK:
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	Q = f4
	R = f5
	S = f6
	goto n
b5:
	t = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if t != 0 {
		goto b8
	}
	cD = f
	cE = 274
	goto A
aI:
	*(*int32)(unsafe.Add(a, uint32(cr))) = fT + 1
	a6 = fS
	a7 = fU
	a8 = cr
	goto aJ
b9:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fP + 1
ca:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fQ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fQ + 1
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741824 <= fR {
		a6 = bR
		a7 = bQ
		a8 = cq
		goto aJ
	}
	fS = bR
	fT = fR
	fU = bQ
	cr = cq
	goto aI
aH:
	if a5 < 4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iS = m.G1
	iT = m.G38
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+88972, b)
	a = m.M
	cD = f
	cE = 274
	goto A
b4:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fL == 3 {
		goto b9
	}
	a5 = fL
	goto aH
cc:
	cp = 0
	fM = 274
	if a5 < cp {
		gs = f
		gt = fM
		gu = cp
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	fN = m.G1
	if a5 == 1 {
		goto cd
	}
	fO = 18628
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fN + fO
	iW = m.G38
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fN+37992, b+16)
	a = m.M
	ba = c
	bb = f
	bc = k
	bd = e
	be = fM
	bf = d
	bg = cp
	goto e
cd:
	fO = 89434
	goto ce
b8:
	fX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fX {
		goto aL
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fY
	if fY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(i0)+112))
	P = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if P == 0 {
		fZ = 0
		bU = fZ
		cs = iZ + 18628
		ct = fZ
		goto E
	}
	i1 = m.G1
	af = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if af == 0 {
		bU = 0
		cs = i1 + 89434
		ct = 1
		goto E
	}
	i2 = m.G1
	a9 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if a9 == 0 {
		bU = af
		cs = i2 + 18628
		ct = 2
		goto E
	}
	f0 = 0
	i3 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	i4 = Fn8715(m, i3, 3)
	a = m.M
	if !(f0 <= i4) {
		al = a9
		am = f0
		an = 274
		H = P
		ao = t
		ap = af
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f1 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f2
	if f2 != 0 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f3 = t
	f4 = af
	f5 = P
	f6 = a9
	goto aK
bx:
	gd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= gd {
		ge = gd
		goto by
	}
	y = c
	z = T
	A = e
	B = n
	C = 275
	D = d
	E = x
	goto a
bz:
	i9 = m.G5
	gf = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < gf {
		goto cf
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = gf + 1
cf:
	gg = *(*int32)(unsafe.Add(a, uint32(n)))
	jb = m.G5
	if 1073741823 < gg {
		G = jb
		goto F
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gh
	jc = m.G5
	if gh != 0 {
		G = jc
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	jd = m.G5
	G = jd
	goto F
bA:
	gi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gi {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gi + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = x
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gj + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = G
	aC = c
	aD = bT
	aE = T
	aF = e
	aG = G
	aH = d
	aI = x
	goto J
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	jf = m.G1
	jg = m.G38
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+37992, b+32)
	a = m.M
	cA = gm
	cB = bU
	cC = P
	goto B
}
func Fn8740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hd, b, bR, he, c4, bS, bT, c5, bU, c6, bV, c7, bW, hf, hg, c8 int32
	var hh, c9, hi, da, bX, db, hj, dc, hk, dd, bY, de, a4, df, bZ, hl int32
	var a5, hm, hn, ho, a6, dg, dh, b0, a7, di, dj, a8, dk, b1, b2, b3 int32
	var dl, hp, dm, hq, dn, do, hr, dp, hs, dq, dr, a9, ds, g, l, b4 int32
	var i, dt, du, dv, ht, b5, hu, ao, dw, T, hv, dx, dy, dz, hw, hx int32
	var hy, ba, dA, dB, bb, dC, dD, bc, dE, dF, dG, dH, hz, hA, hB, dI int32
	var n, hC, hD, b6, b7, dJ, dK, dL, dM, U, dN, ap, dO, d, dP, dQ int32
	var dR, dS, dT, hE, hF, dU, dV, bd, dW, hG, b8, be, dX, hH, dY, b9 int32
	var dZ, d0, aq, hI, hJ, hK, hL, ca, d1, d2, d3, hM, hN, hO, bf, d4 int32
	var bg, d5, cb, d6, d7, d8, cc, d9, ar, as, at, ea, eb, h, ec, ed int32
	var hP, hQ, bh, V, ee, hR, W, hS, au, ef, hT, hU, cd, eg, eh, ei int32
	var ej, ek, el, X, e, j, em, en, eo, ep, hV, hW, ce, eq, hX, hY int32
	var bi, hZ, er, h0, es, h1, k, et, h2, cf, h3, av, eu, ev, h4, h5 int32
	var h6, ew, o, h7, h8, cg, ch, ex, ey, ez, eA, eB, eC, Y, aw, c int32
	var eD, eE, eF, eG, bj, eH, h9, ia, eI, eJ, bk, eK, ib, ci, bl, eL int32
	var ic, cj, bm, eM, id, ck, bn, eN, ie, cl, bo, eO, ig, eP, cm, eQ int32
	var eR, ax, ih, ii, ij, ik, eS, eT, eU, il, im, in, bp, eV, bq, eW int32
	var br, eX, bs, eY, bt, eZ, cn, e0, e1, e2, e3, e4, co, e5, e6, ay int32
	var az, aA, aB, aC, aD, e7, e8, f, e9, fa, io, ip, F, Z, aE, iq int32
	var cp, p, ir, x, fb, fc, fd, fe, is, G, it, aa, iu, aF, iv, iw int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, y, z, A, B, H, C, fo int32
	var fp, fq, fr, ix, iy, iz, iA, fs, ft, fu, iB, iC, cq, fv, iD, iE int32
	var bu, iF, fw, iG, fx, iH, I, iI, iJ, cr, fy, iK, iL, bv, iM, fz int32
	var iN, fA, iO, J, iP, iQ, cs, fB, iR, iS, bw, iT, fC, iU, fD, iV int32
	var K, iW, iX, ct, fE, iY, iZ, bx, i0, fF, i1, fG, i2, L, i3, i4 int32
	var cu, fH, i5, i6, by, i7, fI, i8, fJ, i9, q, r, s, t, u, fK int32
	var ja, cv, jb, aG, fL, fM, jc, jd, je, fN, v, jf, jg, cw, cx, fO int32
	var fP, fQ, fR, fS, fT, aH, ab, ac, fU, fV, fW, fX, fY, jh, ji, aI int32
	var aJ, fZ, f0, cy, cz, f1, f2, bz, N, bA, D, w, f3, f4, f5, f6 int32
	var f7, f8, jj, f9, jk, ga, jl, jm, gb, gc, cA, bB, bC, bD, bE, bF int32
	var bG, bH, aK, aL, aM, aN, aO, aP, gd, ge, jn, jo, jp, jq, jr, bI int32
	var gf, bJ, gg, gh, gi, gj, gk, gl, gm, gn, gp, cB, cC, cD, gq, gr int32
	var js, jt, ju, jv, jw, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, aQ int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aR, gs, gt, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, ad, ae, af, ag, ah, gG, gH, gI, gJ, gK, gL, gM, O int32
	var P, ai, Q, gN, E, cY, cZ, aj, c0, ak, a2, al, am, an, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, c1, c2, c3, bK, bL, bM int32
	var g0, g1, R, S, g2, g3, bN, g4, g5, bO, g6, g7, bP, g8, g9, bQ int32
	var ha, hb, a3 int32
	var hc, jx, jy int64
	_, _, _, _, _, _, _, _, _ = ho, hv, hy, hL, hO, ik, in, jr, jw
	hd = m.G0
	b = hd - 208
	m.G0 = b
	hc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hc
	bR = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = he
	jx = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jy
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS < 0 {
		goto l
	}
	if bS == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 44754
	hv = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aP
	}
	dx = T + 4318
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dx
	if l2 < 1 {
		goto aR
	}
	dy = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	if l2 < 1 {
		goto aT
	}
	dz = T + 18628
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dz
	hw = m.G13
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, T+88888, b)
	a = m.M
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dA {
		goto m
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dB
	if dB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bb == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dC {
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dD
	if dD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bc == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
o:
	dG = m.G1
	Fn8555(m, dG+44741, 447, dG+2168)
	a = m.M
	a3 = 0
d:
	m.G0 = b + 208
	return a3
e:
	if S == 0 {
		goto p
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g2 {
		goto p
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g3
	if g3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bN == 0 {
		goto q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g4 {
		goto q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g5
	if g5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
q:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bO == 0 {
		goto r
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g6 {
		goto r
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g7
	if g7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bP == 0 {
		goto s
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g8 {
		goto s
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = g9
	if g9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bQ == 0 {
		a3 = R
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ha {
		a3 = R
		goto d
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hb
	if hb != 0 {
		a3 = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	a3 = R
	goto d
X:
	g0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g0 {
		R = bL
		S = bM
		goto e
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g1
	if g1 != 0 {
		R = bL
		S = bM
		goto e
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	R = bL
	S = bM
	goto e
Y:
	if c1 == 0 {
		R = c2
		S = c3
		goto e
	}
	bK = c1
	bL = c2
	bM = c3
	goto X
t:
	gO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gO {
		goto Z
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gP
	if gP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Z:
	if aj == 0 {
		goto u
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gQ {
		goto u
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gR
	if gR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	if al == 0 {
		goto v
	}
	gS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gS {
		goto v
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gT
	if gT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	gU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gU {
		goto w
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gV
	if gV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if an == 0 {
		goto x
	}
	gW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gW {
		goto x
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gX
	if gX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gY {
		goto y
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gZ
	if gZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	c1 = cY
	c2 = cZ
	c3 = c0
	goto Y
a:
	gN = m.G1
	Fn8555(m, gN+44741, ai, gN+2168)
	a = m.M
	E = 0
	if Q == E {
		c1 = O
		c2 = E
		c3 = P
		goto Y
	}
	cY = O
	cZ = E
	aj = E
	c0 = P
	ak = E
	a2 = Q
	al = E
	am = E
	an = E
	goto t
aa:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	O = gI
	P = gK
	ai = gL
	Q = gM
	goto a
f:
	gG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gG {
		O = ad
		P = af
		ai = ag
		Q = ah
		goto a
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gH
	if gH != 0 {
		O = ad
		P = af
		ai = ag
		Q = ah
		goto a
	}
	gI = ad
	gJ = ae
	gK = af
	gL = ag
	gM = ah
	goto aa
ab:
	if a1 == 0 {
		goto z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gu {
		goto z
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gv
	if gv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
z:
	if aV == 0 {
		goto A
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gw {
		goto A
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gx
	if gx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gy {
		goto B
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gz
	if gz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	if a0 == 0 {
		goto C
	}
	gA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gA {
		goto C
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gB
	if gB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	if aS == 0 {
		goto D
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gC {
		goto D
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gD
	if gD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
D:
	if aU != 0 {
		goto aV
	}
	O = aT
	P = aW
	ai = aX
	Q = aY
	goto a
E:
	gs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gs {
		goto ac
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gt
	if gt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ac:
	aS = cW
	aT = cO
	aU = cP
	aV = cQ
	aW = cR
	aX = cS
	aY = cT
	aZ = cU
	a0 = cV
	a1 = cX
	goto ab
ad:
	aQ = 0
	if cN == aQ {
		aS = aQ
		aT = cF
		aU = aQ
		aV = cG
		aW = cH
		aX = cI
		aY = cJ
		aZ = cK
		a0 = cL
		a1 = cM
		goto ab
	}
	cO = cF
	cP = aQ
	cQ = cG
	cR = cH
	cS = cI
	cT = cJ
	cU = cK
	cV = cL
	cW = aQ
	cX = cM
	aR = cN
	goto E
F:
	gq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gq {
		goto ae
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gr
	if gr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	js = Fn8717(m)
	a = m.M
	if js != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cB
	jt = m.G1
	ju = m.G38
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, jt+37992, b+112)
	a = m.M
aW:
	cE = 0
	cF = i
	cG = 0
	cH = g
	cI = 469
	cJ = cE
	cK = cE
	cL = cE
	cM = V
	cN = cD
	goto ad
af:
	gp = m.G1
	Fn8555(m, gp+44741, gj, gp+2168)
	a = m.M
	cY = gg
	cZ = 0
	aj = gh
	c0 = gi
	ak = gk
	a2 = e
	al = gl
	am = gm
	an = gn
	goto t
ag:
	bJ = 0
	gg = k
	gh = bJ
	gi = j
	gj = 472
	gk = gf
	gl = bJ
	gm = bJ
	gn = bJ
	goto af
ah:
	gf = 0
	goto ag
g:
	ad = k
	ae = c
	af = j
	ag = bI
	ah = e
	goto f
b:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto ai
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ge
	if ge != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	jn = Fn8717(m)
	a = m.M
	if jn != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	jo = m.G1
	jp = m.G38
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, jo+37992, b+64)
	a = m.M
aX:
	cF = k
	cG = aL
	cH = j
	cI = 472
	cJ = e
	cK = aN
	cL = aK
	cM = aP
	cN = Z
	goto ad
h:
	gg = H
	gh = bB
	gi = bH
	gj = bC
	gk = bD
	gl = bE
	gm = bF
	gn = bG
	goto af
aj:
	if fu != 0 {
		q = y
		r = z
		s = A
		t = B
		u = C
		goto i
	}
	iB = m.G5
	if C != iB {
		I = C
		goto G
	}
	iC = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[72])))
	fv = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fv {
		bu = cq
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fv + 1
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[72])))
	bu = iE
aY:
	iF = m.G5
	fw = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < fw {
		I = bu
		goto G
	}
	iG = m.G5
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = fx
	if fx != 0 {
		I = bu
		goto G
	}
	iH = m.G5
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
	I = bu
G:
	iI = m.G5
	if y != iI {
		J = y
		goto H
	}
	iJ = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[72])))
	fy = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fy {
		bv = cr
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fy + 1
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[72])))
	bv = iL
aZ:
	iM = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < fz {
		J = bv
		goto H
	}
	iN = m.G5
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = fA
	if fA != 0 {
		J = bv
		goto H
	}
	iO = m.G5
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
	J = bv
H:
	iP = m.G5
	if z != iP {
		K = z
		goto I
	}
	iQ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[72])))
	fB = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fB {
		bw = cs
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fB + 1
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[72])))
	bw = iS
a0:
	iT = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < fC {
		K = bw
		goto I
	}
	iU = m.G5
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = fD
	if fD != 0 {
		K = bw
		goto I
	}
	iV = m.G5
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
	K = bw
I:
	iW = m.G5
	if A != iW {
		L = A
		goto J
	}
	iX = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[72])))
	fE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fE {
		bx = ct
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fE + 1
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[72])))
	bx = iZ
a1:
	i0 = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < fF {
		L = bx
		goto J
	}
	i1 = m.G5
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = fG
	if fG != 0 {
		L = bx
		goto J
	}
	i2 = m.G5
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
	L = bx
J:
	i3 = m.G5
	if B != i3 {
		q = J
		r = K
		s = L
		t = B
		u = I
		goto i
	}
	i4 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[72])))
	fH = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fH {
		by = cu
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fH + 1
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[72])))
	by = i6
a2:
	i7 = m.G5
	fI = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < fI {
		q = J
		r = K
		s = L
		t = by
		u = I
		goto i
	}
	i8 = m.G5
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = fJ
	if fJ != 0 {
		q = J
		r = K
		s = L
		t = by
		u = I
		goto i
	}
	i9 = m.G5
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
	q = J
	r = K
	s = L
	t = by
	u = I
i:
	fK = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[70])))
	cv = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[73])))
	jb = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, ja, cv, jb)
	a = m.M
	if aG == 0 {
		goto a3
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fL {
		v = aG
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fL + 1
	v = aG
ak:
	jf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jg = m.G28
	if jf == jg {
		goto a4
	}
	fS = -2147483642
	fT = b + 176 | 4
	aH = v
	ab = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = Fn8545(m, aH, fT, fS)
	a = m.M
	if ab == 0 {
		goto K
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fU {
		goto K
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fV
	if fV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	fW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fW {
		goto al
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fX
	if fX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
al:
	if ac != 0 {
		goto a6
	}
	cA = 0
am:
	bB = q
	bC = 479
	bD = cA
	bE = r
	bF = s
	bG = t
	bH = u
	goto h
L:
	ft = m.G1
	Fn8555(m, ft+44741, 469, ft+2168)
	a = m.M
	bK = i
	bL = 0
	bM = g
	goto X
M:
	hC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hD = m.G28
	if hC == hD {
		goto a7
	}
	U = 0
	dN = b + 180
	ap = n
	dO = -2147483646
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	d = Fn8545(m, ap, dN, dO)
	a = m.M
	if U == 0 {
		goto N
	}
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto N
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		goto an
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dS
	if dS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	if d == 0 {
		goto L
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hE = m.G21
	if dT == hE {
		goto a9
	}
	hF = m.G20
	if dT != hF {
		goto ba
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dU != 3 {
		aq = dU
		goto ao
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dW {
		b8 = dV
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dW + 1
	hG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = hG
bb:
	be = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dX {
		dY = b8
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dX + 1
	hH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dY = hH
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if dZ <= 1073741823 {
		d7 = bd
		d8 = dZ
		cc = b9
		d9 = be
		goto ap
	}
	ar = bd
	as = b9
	at = be
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		X = ar
		e = as
		j = at
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb == 0 {
		ei = ar
		ej = d
		ek = as
		el = at
		goto ar
	}
	X = ar
	e = as
	j = at
j:
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < em {
		goto as
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = en
	if en != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eo {
		goto at
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ep
	if ep != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	hV = m.G5
	if X != hV {
		k = X
		goto O
	}
	hW = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[72])))
	eq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eq {
		bi = ce
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eq + 1
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[72])))
	bi = hY
bd:
	hZ = m.G5
	er = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < er {
		k = bi
		goto O
	}
	h0 = m.G5
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = es
	if es != 0 {
		k = bi
		goto O
	}
	h1 = m.G5
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
	k = bi
O:
	et = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[70])))
	cf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[74])))
	h3 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, h2, cf, h3)
	a = m.M
	if av == 0 {
		goto be
	}
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		o = av
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eu + 1
	o = av
au:
	h7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h8 = m.G28
	if h7 == h8 {
		goto bf
	}
	eB = -2147483645
	eC = b + 176 | 4
	Y = 0
	aw = o
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Y
	c = Fn8545(m, aw, eC, eB)
	a = m.M
	if Y == 0 {
		goto P
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eD {
		goto P
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eE
	if eE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		goto av
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	bj = 0
	if c == bj {
		gf = bj
		goto ag
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = m.G21
	if eH == h9 {
		goto bh
	}
	ia = m.G20
	if eH != ia {
		goto bi
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eI != 6 {
		ax = eI
		goto aw
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eK {
		ci = eJ
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eK + 1
	ib = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = ib
bj:
	bl = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eL {
		cj = ci
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eL + 1
	ic = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cj = ic
bk:
	bm = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eM {
		ck = cj
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eM + 1
	id = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = id
bl:
	bn = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eN {
		cl = ck
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eN + 1
	ie = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cl = ie
bm:
	bo = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eO {
		eP = cl
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eO + 1
	ig = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eP = ig
bn:
	cm = *(*int32)(unsafe.Add(a, uint32(eP)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if eQ <= 1073741823 {
		e1 = bl
		e2 = eQ
		e3 = bn
		e4 = bo
		co = cm
		e5 = bm
		e6 = bk
		goto ax
	}
	ay = bl
	az = bn
	aA = bo
	aB = cm
	aC = bm
	aD = bk
ay:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		y = ay
		z = az
		A = aA
		B = aB
		H = aC
		C = aD
		goto k
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e8
	if e8 == 0 {
		fh = c
		fi = ay
		fj = az
		fk = aA
		fl = aB
		fm = aC
		fn = aD
		goto az
	}
	y = ay
	z = az
	A = aA
	B = aB
	H = aC
	C = aD
k:
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	fq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fq {
		goto aB
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fr
	if fr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	ix = m.G11
	if l == ix {
		goto aC
	}
	iy = m.G12
	if l == iy {
		goto aC
	}
	iz = m.G5
	if l != iz {
		goto bo
	}
aC:
	iA = m.G11
	fu = base.B2i32(l == iA)
	goto aj
bp:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bq
	}
	hz = m.G15
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, dH, hA)
	a = m.M
	if hB == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dI = Fn8562(m, b5)
	a = m.M
	if dI == 0 {
		goto L
	}
	n = dI
	goto M
Q:
	i = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dt + 1
br:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = du + 1
bs:
	dv = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[70])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[71])))
	hu = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ht, b5, hu)
	a = m.M
	if ao == 0 {
		goto bp
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		n = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dw + 1
	n = ao
	goto M
T:
	b0 = 0
	switch l2 + -1 {
	case 0:
		b1 = b0
		b2 = b0
		goto aD
	case 1:
		dj = b0
		goto aE
	case 2:
		goto bt
	default:
		goto aO
	}
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a6 == 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dg {
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dh
	if dh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto c
U:
	bW = 0
	hf = m.G1
	hg = Fn8685(m, l3, l1+l2<<2, b+176, bW, b+160, l2, bS, hf+44754, bW)
	a = m.M
	if hg < bW {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c8 != 0 {
		bX = c8
		goto bu
	}
	hh = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < c9 {
		goto bv
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(hi))) = c9 + 1
bv:
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = da
	bX = da
bu:
	db = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if db != 0 {
		bY = db
		goto bw
	}
	hj = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < dc {
		goto bx
	}
	hk = m.G11
	*(*int32)(unsafe.Add(a, uint32(hk))) = dc + 1
bx:
	dd = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	bY = dd
bw:
	de = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if de != 0 {
		bZ = de
		goto by
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < df {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = df + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	bZ = a4
by:
	if l2 != 0 {
		g = bX
		l = bZ
		b4 = bY
		goto Q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hl != 0 {
		g = bX
		l = bZ
		b4 = bY
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5 + 44754
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5 + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5 + 89434
	hm = m.G13
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, a5+88888, b+128)
	a = m.M
	goto l
V:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c7 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c7 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	goto U
W:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c6 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c6 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	goto V
aN:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c5 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c5 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bT
	goto W
aD:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dl {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dl + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	if b1 != 0 {
		do = b1
		goto bE
	}
	hp = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < dm {
		goto bF
	}
	hq = m.G5
	*(*int32)(unsafe.Add(a, uint32(hq))) = dm + 1
bF:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dn
	do = dn
bE:
	if b2 != 0 {
		dr = b2
		goto bG
	}
	hr = m.G11
	dp = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < dp {
		goto bH
	}
	hs = m.G11
	*(*int32)(unsafe.Add(a, uint32(hs))) = dp + 1
bH:
	dq = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = dq
bG:
	a9 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ds {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ds + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	g = do
	l = a9
	b4 = dr
	goto Q
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dk {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dk + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	b1 = a8
	b2 = dj
	goto aD
bt:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	di = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < di {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = di + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	dj = a7
	goto aE
aP:
	dx = T + 5029
	goto aQ
aR:
	dy = 1
	goto aS
aT:
	dz = T + 89434
	goto aU
a7:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dJ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dJ + 1
bL:
	dK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dK {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dK + 1
bM:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto aF
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aF:
	U = b7
	dN = b + 176
	ap = b6
	dO = 3
	goto a8
ar:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	X = ei
	e = ek
	j = el
	goto j
bN:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto aG
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	V = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if V != 0 {
		goto bO
	}
	ee = 0
	cB = hP + 18628
	cC = ee
	cD = ee
	goto F
aH:
	ad = i
	ae = d
	af = g
	ag = 469
	ah = 0
	goto f
ba:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto bN
	}
	goto aH
ap:
	*(*int32)(unsafe.Add(a, uint32(cc))) = d8 + 1
	ar = d7
	as = cc
	at = d9
	goto aq
bP:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d4 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = d4 + 1
bQ:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d5 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = d5 + 1
bR:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741824 <= d6 {
		ar = bf
		as = cb
		at = bg
		goto aq
	}
	d7 = bf
	d8 = d6
	cc = cb
	d9 = bg
	goto ap
ao:
	if aq < 4 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	hI = m.G1
	hJ = m.G38
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, hI+88972, b+80)
	a = m.M
	goto aH
a9:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d0 == 3 {
		goto bP
	}
	aq = d0
	goto ao
bS:
	ca = 0
	d1 = 469
	if aq < ca {
		ad = i
		ae = d
		af = g
		ag = d1
		ah = ca
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	d2 = m.G1
	if aq == 1 {
		goto bT
	}
	d3 = 18628
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d2 + d3
	hM = m.G38
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, d2+37992, b+96)
	a = m.M
	ad = i
	ae = d
	af = g
	ag = d1
	ah = ca
	goto f
bT:
	d3 = 89434
	goto bU
bO:
	hR = m.G1
	W = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		cB = hR + 89434
		cC = 1
		cD = 0
		goto F
	}
	hS = m.G1
	au = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if au == 0 {
		cB = hS + 18628
		cC = 2
		cD = W
		goto F
	}
	ef = 0
	hT = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hU = Fn8715(m, hT, 3)
	a = m.M
	if !(ef <= hU) {
		cd = 0
		cO = i
		cP = ef
		cQ = au
		cR = g
		cS = 469
		cT = cd
		cU = h
		cV = cd
		cW = cd
		cX = V
		aR = W
		goto E
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		X = V
		e = au
		j = W
		goto j
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	if eh != 0 {
		X = V
		e = au
		j = W
		goto j
	}
	ei = V
	ej = h
	ek = au
	el = W
	goto ar
be:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto bV
	}
	h4 = m.G15
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, ev, h5)
	a = m.M
	if h6 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ew = Fn8562(m, cf)
	a = m.M
	if ew == 0 {
		goto ah
	}
	o = ew
	goto au
bf:
	cg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ex {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = ex + 1
bW:
	ey = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ey {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ey + 1
bX:
	ez = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ez {
		goto aI
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eA
	if eA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	eB = 4
	eC = b + 176
	Y = ch
	aw = cg
	goto bg
az:
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	y = fi
	z = fj
	A = fk
	B = fl
	H = fm
	C = fn
	goto k
bi:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto bY
	}
	bI = 472
	goto g
ax:
	*(*int32)(unsafe.Add(a, uint32(co))) = e2 + 1
	ay = e1
	az = e3
	aA = e4
	aB = co
	aC = e5
	aD = e6
	goto ay
bZ:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = eV + 1
b0:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = eW + 1
b1:
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eX {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eX + 1
b2:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eY + 1
b3:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eZ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eZ + 1
b4:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741824 <= e0 {
		ay = bq
		az = bs
		aA = bt
		aB = cn
		aC = br
		aD = bp
		goto ay
	}
	e1 = bq
	e2 = e0
	e3 = bs
	e4 = bt
	co = cn
	e5 = br
	e6 = bp
	goto ax
aw:
	if ax < 7 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 6
	ih = m.G1
	ii = m.G38
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, ih+88972, b+32)
	a = m.M
	bI = 472
	goto g
bh:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eR == 6 {
		goto bZ
	}
	ax = eR
	goto aw
b5:
	eS = 472
	if ax < 0 {
		bI = eS
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	eT = m.G1
	if ax == 1 {
		goto b6
	}
	eU = 18628
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT + eU
	il = m.G38
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, eT+37992, b+48)
	a = m.M
	bI = eS
	goto g
b6:
	eU = 89434
	goto b7
bY:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto aJ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ip)+112))
	Z = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if Z == 0 {
		aE = 0
		aK = aE
		aL = aE
		aM = io + 18628
		aN = aE
		aO = aE
		aP = aE
		goto b
	}
	iq = m.G1
	cp = 0
	p = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if p != 0 {
		goto b8
	}
	fb = 0
	fc = iq + 89434
	fd = 1
b9:
	fe = 0
	aK = cp
	aL = fb
	aM = fc
	aN = fe
	aO = fd
	aP = fe
	goto b
ca:
	is = m.G1
	G = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if G != 0 {
		goto cb
	}
	aK = cp
	aL = p
	aM = is + 18628
	aN = 0
	aO = 3
	aP = x
	goto b
b8:
	ir = m.G1
	x = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x != 0 {
		goto ca
	}
	fb = p
	fc = ir + 18628
	fd = 2
	goto b9
cb:
	it = m.G1
	aa = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aa == 0 {
		aK = cp
		aL = p
		aM = it + 18628
		aN = G
		aO = 4
		aP = x
		goto b
	}
	iu = m.G1
	aF = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aF == 0 {
		aK = aa
		aL = p
		aM = iu + 18628
		aN = G
		aO = 5
		aP = x
		goto b
	}
	iv = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	iw = Fn8715(m, iv, 6)
	a = m.M
	if !(0 <= iw) {
		cO = k
		cP = f
		cQ = p
		cR = j
		cS = 472
		cT = e
		cU = G
		cV = aa
		cW = aF
		cX = x
		aR = Z
		goto E
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ff {
		y = p
		z = G
		A = aa
		B = aF
		H = x
		C = Z
		goto k
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fg
	if fg != 0 {
		y = p
		z = G
		A = aa
		B = aF
		H = x
		C = Z
		goto k
	}
	fh = f
	fi = p
	fj = G
	fk = aa
	fl = aF
	fm = x
	fn = Z
	goto az
bo:
	fs = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= fs {
		fu = fs
		goto aj
	}
	bB = y
	bC = 473
	bD = 0
	bE = z
	bF = A
	bG = B
	bH = C
	goto h
a3:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto cc
	}
	jc = m.G15
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, fM, jd)
	a = m.M
	if je == 0 {
		cA = bj
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	fN = Fn8562(m, cv)
	a = m.M
	if fN == 0 {
		cA = bj
		goto am
	}
	v = fN
	goto ak
a4:
	cw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fO {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fO + 1
cd:
	fP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fP {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fP + 1
ce:
	fQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fQ {
		goto aK
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fR
	if fR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aK:
	fS = 7
	fT = b + 176
	aH = cw
	ab = cx
	goto a5
a6:
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fY {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fY + 1
cf:
	jh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ji = m.G28
	if jh == ji {
		goto cg
	}
	bz = -2147483647
	N = e
	bA = b + 180
	D = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	w = Fn8545(m, N, bA, bz)
	a = m.M
	if D == 0 {
		goto S
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f3 {
		goto S
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f4
	if f4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	f5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f5 {
		goto aL
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f6
	if f6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	if w != 0 {
		goto ch
	}
	bB = q
	bC = 480
	bD = ac
	bE = r
	bF = s
	bG = t
	bH = u
	goto h
cg:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fZ + 1
ci:
	f0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = f0 + 1
cj:
	cy = 2
	cz = b + 176
	f1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f1 {
		bz = cy
		N = aI
		bA = cz
		D = aJ
		goto R
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f2
	if f2 != 0 {
		bz = cy
		N = aI
		bA = cz
		D = aJ
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bz = cy
	N = aI
	bA = cz
	D = aJ
	goto R
ch:
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto aM
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	jj = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[75])))
	jk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(jk)+76))
	if ga == 0 {
		goto ck
	}
	jl = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, w, f9, l)
	a = m.M
	gb = jl
cl:
	if 0 <= gb {
		goto cm
	}
	bB = q
	bC = 481
	bD = w
	bE = r
	bF = s
	bG = t
	bH = u
	goto h
ck:
	jm = m.Env.PyObject_SetAttr(m, w, f9, l)
	a = m.M
	gb = jm
	goto cl
cm:
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gc + 1
cn:
	cY = H
	cZ = w
	aj = q
	c0 = u
	ak = w
	a2 = e
	al = r
	am = s
	an = t
	goto t
aV:
	gE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if !(gE <= 1073741823) {
		O = aT
		P = aW
		ai = aX
		Q = aY
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gF
	if gF != 0 {
		O = aT
		P = aW
		ai = aX
		Q = aY
		goto a
	}
	gI = aT
	gJ = aU
	gK = aW
	gL = aX
	gM = aY
	goto aa
}
func Fn9054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, hp, b, cL, cM, H, hq, b3, b4, cN, cO, cP, hr, hs, I, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, bw, cY, g, cZ, b5, ht, hu, D, c0 int32
	var bx, hv, hw, hx, c1, c2, b6, hy, hz, c, c3, c4, b7, hA, hB, k int32
	var b8, hC, hD, d, F, hE, b9, aa, hF, c5, ca, c6, cb, c7, hG, by int32
	var x, y, hH, c8, hI, c9, hJ, hK, w, da, db, hL, dc, hM, dd, hN int32
	var hO, am, de, hP, hQ, z, df, dg, dh, di, dj, dk, dl, hR, dm, hS int32
	var dn, hT, hU, an, ao, hV, hW, e, do, dp, dq, dr, ds, dt, du, ab int32
	var aE, hX, cc, dv, hY, hZ, dw, dx, h0, cd, dy, h1, h2, h3, dz, dA int32
	var h4, h5, bz, dB, dC, dD, dE, aF, dF, dG, dH, h6, dI, h7, dJ, h8 int32
	var h9, E, dK, ia, ib, dL, ap, dM, ce, dN, dO, dP, dQ, cf, ic, ac int32
	var dR, id, ie, h, dS, dT, dU, dV, dW, dX, dY, dZ, d0, bA, ig, aq int32
	var d1, d2, ih, d3, ii, d4, ij, ik, ar, d5, il, u, d6, d7, cg, ch int32
	var d8, im, in, io, d9, ip, iq, J, ir, is, it, iu, iv, ci, ea, eb int32
	var as, V, ec, iw, ed, ix, bB, ee, ef, eg, eh, aG, ei, ej, ek, el int32
	var j, em, iy, en, iz, eo, iA, iB, W, iC, ep, iD, eq, iE, iF, ad int32
	var er, es, iG, ae, et, iH, iI, f, eu, ev, ew, ex, ey, ez, eA, eB int32
	var cj, eC, eD, eE, iJ, iK, iL, iM, eF, eG, eH, eI, bC, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, ck, iN, iO, l, eU, eV, eW, iP int32
	var iQ, eX, eY, bD, eZ, iR, e0, cl, e1, e2, aH, iS, iT, iU, iV, e3 int32
	var e4, e5, iW, iX, iY, bE, e6, cm, e7, cn, e8, e9, aI, aJ, fa, fb int32
	var A, fc, fd, iZ, co, X, aK, fe, i0, i1, ff, fg, fh, fi, fj, at int32
	var af, fk, i2, i3, fl, fm, fn, fo, fp, fq, i4, fr, fs, i5, i6, i7 int32
	var ft, au, cp, cq, cr, cs, aL, ct, cu, cv, cw, cx, fu, fv, ag, ah int32
	var ai, aj, fw, fx, fy, av, aw, fz, bF, bG, bH, bI, bJ, bK, fA, bL int32
	var fB, fC, fD, fE, fF, fG, bM, bN, bO, bP, bQ, bR, bS, bT, bU, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, fH, fI, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, fJ, fK, ax, ay, az, aA int32
	var aB, aC, ak, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, cy, aD, n, o, B, p, q, r, s, t, Y int32
	var f3, bb, f4, bc, f5, i, G, i8, f6, i9, f7, ja, jb, v, jc, cz int32
	var al, jd, je, jf, bd, cA, cB, f8, f9, cC, cD, ga, cE, jg, cF, gb int32
	var jh, gc, cG, gd, cH, cI, ge, gf, cJ, gg, ji, C, bV, jj, jk, be int32
	var gh, gi, jl, jm, bW, gj, gk, gl, gm, gn, gp, cK, bX, gq, gr, gs int32
	var jn, gt, jo, gu, bY, gv, gw, gx, gy, jp, gz, jq, gA, jr, js, bf int32
	var bg, bh, bi, gB, bZ, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, gV, K, Z, L, N, O, P, Q, R, S, T, U int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, b0, hi, hj, hk, hl, b1, jt, ju, jv, hm int32
	var hn, ho, bv int32
	var jw int64
	_, _, _, _, _, _ = hx, iV, iY, i7, jm, jv
	b2 = 0
	hp = m.G0
	b = hp - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	cL = 1
	if cL < l2 {
		goto aN
	}
	cM = cL
aO:
	H = m.Env.PyTuple_FromArray(m, l1+4, cM+-1)
	a = m.M
	if H == 0 {
		bv = b2
		goto h
	}
	hq = m.G1
	jw = *(*int64)(unsafe.Add(a, uint32(hq)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jw
	if l3 == 0 {
		goto T
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 < 0 {
		goto c
	}
	if b3 == 0 {
		goto T
	}
	if l2 == 0 {
		goto aP
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < cN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = cN + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
aP:
	cO = 1
	if l2 < cO {
		goto aR
	}
	cP = cO
aS:
	hr = m.G1
	hs = Fn8960(m, l3, l1+l2<<2, b+112, b+108, cP, b3, hr+4298)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hs < 0 {
		goto aT
	}
	if 0 < l2 {
		g = I
		goto m
	}
	cQ = (1 - l2) & 7
	if cQ == 0 {
		cV = l2
		goto aU
	}
	cR = l2
	cS = cQ
aV:
	if I == 0 {
		goto U
	}
	cT = cR + 1
	cU = cS + -1
	if cU != 0 {
		cR = cT
		cS = cU
		goto aV
	}
	cV = cT
aU:
	if uint32(l2+6) < 7 {
		g = I
		goto m
	}
	cW = cV + -1
aW:
	if I == 0 {
		goto U
	}
	cX = cW + 8
	if cX != 0 {
		cW = cX
		goto aW
	}
	g = I
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ + 1
aX:
	b5 = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[77])))
	D = Fn8846(m, hu, b5, b5)
	a = m.M
	if D != 0 {
		goto aY
	}
	c0 = 0
	c3 = c0
	c4 = c0
aZ:
	gO = c3
	gP = c4
	gQ = 0
a0:
	gR = gO
	gS = 0
	gT = gP
	gU = gQ
a1:
	bj = 0
	bk = bj
	bl = gR
	bm = gS
	bn = 425
	bo = g
	bp = gT
	bq = gU
	br = bj
	bs = bj
	bt = bj
	bu = bj
i:
	gV = m.G1
	Fn8860(m, gV+4293, bn, gV+2241)
	a = m.M
	K = bk
	Z = b5
	L = bl
	N = bm
	O = bo
	P = bp
	Q = bq
	R = br
	S = bs
	T = bt
	U = bu
e:
	if D == 0 {
		goto n
	}
	gW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gW {
		goto n
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gX
	if gX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if L == 0 {
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gY {
		goto o
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gZ
	if gZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	if P == 0 {
		goto p
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g0 {
		goto p
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g1
	if g1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if Q == 0 {
		goto q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g2 {
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g3
	if g3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if N == 0 {
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g4 {
		goto r
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g5
	if g5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	if T == 0 {
		goto s
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g6 {
		goto s
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g7
	if g7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	if S == 0 {
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g8 {
		goto t
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g9
	if g9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if R == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ha {
		goto u
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hb
	if hb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	if U == 0 {
		goto v
	}
	hc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hc {
		goto v
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hd
	if hd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < he {
		goto w
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hf
	if hf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	if O == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b0 == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
y:
	hk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hk {
		bv = Z
		goto h
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hl
	if hl != 0 {
		bv = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bv = Z
h:
	m.G0 = b + 144
	return bv
aN:
	cM = l2
	goto aO
c:
	hm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hm {
		goto V
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hn
	if hn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	ho = m.G1
	Fn8860(m, ho+4293, 424, ho+2241)
	a = m.M
	bv = b2
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1 + 4298
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1 + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b1 + 89434
	jt = m.G13
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_Format(m, ju, b1+88888, b+80)
	a = m.M
	goto c
a2:
	b7 = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[78])))
	k = Fn8846(m, hB, b7, b7)
	a = m.M
	if k != 0 {
		goto a3
	}
	gO = c
	gP = 0
	gQ = b7
	goto a0
aY:
	b6 = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[79])))
	c = Fn8846(m, hz, b6, b6)
	a = m.M
	if c != 0 {
		goto a2
	}
	c3 = 0
	c4 = b6
	goto aZ
aT:
	if I == 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c1 {
		goto c
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c2
	if c2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 4298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx + 89434
	hv = m.G13
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, bx+88888, b)
	a = m.M
	goto c
T:
	if l2 < 1 {
		goto a4
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cY + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	g = bw
	goto m
aR:
	cP = l2
	goto aS
a3:
	b8 = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[80])))
	d = Fn8846(m, hD, b8, b8)
	a = m.M
	if d == 0 {
		gR = c
		gS = b8
		gT = k
		gU = 0
		goto a1
	}
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(F)+92))
	b9 = hE
a6:
	aa = *(*int32)(unsafe.Add(a, uint32(b9)))
	if aa == 0 {
		goto a7
	}
	hF = m.G5
	if aa != hF {
		goto a8
	}
a7:
	c5 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if c5 != 0 {
		b9 = c5
		goto a6
	}
	ca = 0
	by = ca
	x = ca
	y = ca
a9:
	hH = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[81])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if c9 == 0 {
		goto ba
	}
	hJ = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	w = hJ
bb:
	da = 428
	if w == 0 {
		cy = da
		goto z
	}
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = db + 1
bc:
	hL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[82])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if dd == 0 {
		goto bd
	}
	hN = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	am = hN
be:
	if am == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	de = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	z = m.Env.PyObject_VectorcallMethod(m, hQ, b+112, int32(-2147483645), int32(0))
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < df {
		goto W
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dg
	if dg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	dh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto Y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	if dk != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	if z == 0 {
		cy = da
		goto z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dl + 1
bg:
	hR = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[85])))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if dn == 0 {
		goto bh
	}
	hT = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	an = hT
bi:
	if an != 0 {
		goto bj
	}
	ao = 0
	cp = ao
	cq = ao
	cr = 428
	cs = g
	aL = z
	ct = z
	cu = ao
	cv = ao
	cw = ao
	cx = ao
Z:
	fu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fu {
		goto aa
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fv
	if fv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	bM = cp
	bN = cs
	bO = cq
	bP = cr
	bQ = ct
	bR = cv
	bS = cw
	bT = cx
	bU = cu
ab:
	if bQ == 0 {
		aV = bM
		aW = bN
		aX = bO
		aY = bP
		aZ = bR
		a0 = bS
		a1 = bT
		a2 = bU
		goto A
	}
	aM = bM
	aN = bN
	aO = bO
	aP = bP
	aQ = bQ
	aR = bR
	aS = bS
	aT = bT
	aU = bU
ac:
	fH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fH {
		aV = aM
		aW = aN
		aX = aO
		aY = aP
		aZ = aR
		a0 = aS
		a1 = aT
		a2 = aU
		goto A
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fI
	if fI != 0 {
		aV = aM
		aW = aN
		aX = aO
		aY = aP
		aZ = aR
		a0 = aS
		a1 = aT
		a2 = aU
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aV = aM
	aW = aN
	aX = aO
	aY = aP
	aZ = aR
	a0 = aS
	a1 = aT
	a2 = aU
A:
	if aV == 0 {
		ax = aW
		ay = aX
		az = aY
		aA = aZ
		aB = a0
		aC = a1
		ak = a2
		goto B
	}
	a3 = aV
	a4 = aW
	a5 = aX
	a6 = aY
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
ad:
	fJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fJ {
		ax = a4
		ay = a5
		az = a6
		aA = a7
		aB = a8
		aC = a9
		ak = ba
		goto B
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fK
	if fK != 0 {
		ax = a4
		ay = a5
		az = a6
		aA = a7
		aB = a8
		aC = a9
		ak = ba
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ax = a4
	ay = a5
	az = a6
	aA = a7
	aB = a8
	aC = a9
	ak = ba
B:
	if ak == 0 {
		goto ae
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fL {
		goto ae
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fM
	fN = 0
	if fM != 0 {
		n = fN
		o = ay
		B = az
		p = ax
		q = aA
		r = aB
		s = aC
		t = fN
		goto a
	}
	fO = ay
	fP = az
	fQ = ax
	fR = aA
	fS = aB
	fT = aC
	fU = ak
bk:
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	fV = 0
	fW = fO
	fX = fP
	fY = fQ
	fZ = fR
	f0 = fS
	f1 = fT
bl:
	n = fV
	o = fW
	B = fX
	p = fY
	q = fZ
	r = f0
	s = f1
	t = 0
a:
	Y = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = 0
	if Y != 0 {
		goto bm
	}
	f3 = 0
	i = f3
	G = f3
C:
	i8 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[86])))
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if f7 == 0 {
		goto bn
	}
	ja = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, d, f6)
	a = m.M
	v = ja
bo:
	if v != 0 {
		goto bp
	}
	bf = Y
	bg = 451
	bh = i
	bi = G
bq:
	gB = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = by
	if bZ == 0 {
		goto D
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gC {
		goto D
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gD
	if gD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
D:
	if x == 0 {
		goto E
	}
	gE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gE {
		goto E
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gF
	if gF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if y == 0 {
		goto F
	}
	gG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gG {
		goto F
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gH
	if gH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if bh == 0 {
		goto G
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gI {
		goto G
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gJ
	if gJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
G:
	if bi == 0 {
		goto H
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gK {
		goto H
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gL
	if gL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
H:
	if bf == 0 {
		bk = n
		bl = c
		bm = o
		bn = bg
		bo = p
		bp = k
		bq = d
		br = q
		bs = r
		bt = s
		bu = t
		goto i
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gM {
		bk = n
		bl = c
		bm = o
		bn = bg
		bo = p
		bp = k
		bq = d
		br = q
		bs = r
		bt = s
		bu = t
		goto i
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gN
	if gN != 0 {
		bk = n
		bl = c
		bm = o
		bn = bg
		bo = p
		bp = k
		bq = d
		br = q
		bs = r
		bt = s
		bu = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bk = n
	bl = c
	bm = o
	bn = bg
	bo = p
	bp = k
	bq = d
	br = q
	bs = r
	bt = s
	bu = t
	goto i
a8:
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6 + 1
br:
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < c7 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = c7 + 1
bs:
	hG = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	by = aa
	x = cb
	y = hG
	goto a9
ba:
	hK = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	w = hK
	goto bb
z:
	aD = 0
	n = aD
	o = aD
	B = cy
	p = g
	q = aD
	r = aD
	s = aD
	t = aD
	goto a
bd:
	hO = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	am = hO
	goto be
ae:
	f2 = 0
	n = f2
	o = ay
	B = az
	p = ax
	q = aA
	r = aB
	s = aC
	t = f2
	goto a
j:
	fA = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = by
	if bL == 0 {
		goto I
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fB {
		goto I
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fC
	if fC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	if x == 0 {
		goto J
	}
	fD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fD {
		goto J
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fE
	if fE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	if y == 0 {
		goto K
	}
	fF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fF {
		goto K
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fG
	if fG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	K = bF
	Z = bH
	L = c
	N = e
	O = bG
	P = k
	Q = d
	R = bJ
	S = bI
	T = h
	U = bK
	goto e
d:
	fz = 0
	n = av
	o = e
	B = aw
	p = g
	q = fz
	r = u
	s = h
	t = fz
	goto a
f:
	fw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fw {
		fV = as
		fW = e
		fX = ag
		fY = ah
		fZ = ai
		f0 = u
		f1 = h
		goto bl
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fx
	fy = 0
	if fx == fy {
		fO = e
		fP = ag
		fQ = ah
		fR = ai
		fS = u
		fT = h
		fU = aj
		goto bk
	}
	n = as
	o = e
	B = ag
	p = ah
	q = ai
	r = u
	s = h
	t = fy
	goto a
bt:
	eT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eT {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eT + 1
bu:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	l = m.Env.PyObject_VectorcallMethod(m, iO, b+112, int32(-2147483647), ck)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eU {
		goto af
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eV
	if eV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	if l != 0 {
		goto bv
	}
	n = 0
	o = e
	B = 449
	p = j
	q = f
	r = u
	s = h
	t = ck
	goto a
ag:
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(eR))) = eO + 1
	eS = 0
	bF = eS
	bG = eN
	bH = eR
	bI = eQ
	bJ = eP
	bK = eS
	goto j
ah:
	if eJ != 0 {
		goto bt
	}
	eK = 0
	eL = m.G5
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741824 <= eM {
		bF = eK
		bG = j
		bH = eL
		bI = u
		bJ = f
		bK = eK
		goto j
	}
	eN = j
	eO = eM
	eP = f
	eQ = u
	goto ag
bf:
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto ai
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	bC = 0
	a3 = w
	a4 = g
	a5 = 0
	a6 = 428
	a7 = bC
	a8 = bC
	a9 = bC
	ba = bC
	goto ad
bh:
	hU = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	an = hU
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	e = m.Env.PyObject_VectorcallMethod(m, hW, b+112, int32(-2147483646), int32(0))
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		goto al
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	if e == 0 {
		cy = 428
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = du + 1
bw:
	ab = m.Env.PyList_New(m, int32(2))
	a = m.M
	if ab == 0 {
		aE = 0
		aM = aE
		aN = g
		aO = e
		aP = 429
		aQ = e
		aR = aE
		aS = aE
		aT = aE
		aU = aE
		goto ac
	}
	hX = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[89])))
	dv = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dv {
		dw = cc
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dv + 1
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[89])))
	dw = hZ
bx:
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dw
	h0 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[90])))
	dy = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dy {
		dz = cd
		dA = dx
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dy + 1
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[90])))
	h3 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dz = h2
	dA = h3
by:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	bz = m.Env.PyObject_VectorcallMethod(m, h5, b+112, int32(-2147483646), int32(0))
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	dD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dD {
		goto an
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE
	if dE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	if bz == 0 {
		aF = 0
		n = aF
		o = e
		B = 429
		p = g
		q = aF
		r = aF
		s = aF
		t = aF
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dF {
		goto ao
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dG
	if dG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ao:
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dH + 1
bz:
	h6 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[85])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if dJ == 0 {
		goto bA
	}
	h8 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, dI)
	a = m.M
	E = h8
bB:
	if E != 0 {
		goto bC
	}
	dQ = 0
bD:
	cf = 0
	a3 = k
	a4 = g
	a5 = e
	a6 = 430
	a7 = cf
	a8 = cf
	a9 = dQ
	ba = cf
	goto ad
bA:
	h9 = m.Env.PyObject_GetAttr(m, c, dI)
	a = m.M
	E = h9
	goto bB
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	ic = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[92])))
	if ac != 0 {
		goto bF
	}
	dZ = k
	d0 = ap
bG:
	bA = 0
	bM = dZ
	bN = g
	bO = e
	bP = 430
	bQ = d0
	bR = bA
	bS = bA
	bT = bA
	bU = bA
	goto ab
bC:
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dK + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	dL = 0
	ap = m.Env.PyObject_VectorcallMethod(m, ib, b+112, int32(-2147483646), dL)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dM {
		goto L
	}
	ce = dM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		dO = ce
		goto bI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto L
	}
	dO = dN
bI:
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if ap != 0 {
		goto bE
	}
	dQ = dL
	goto bD
bJ:
	ig = m.G5
	if h != ig {
		goto bK
	}
	aq = 0
	d1 = m.G5
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d2 < 1073741824 {
		eN = g
		eO = d2
		eP = aq
		eQ = aq
		goto ag
	}
	bF = aq
	bG = g
	bH = d1
	bI = aq
	bJ = aq
	bK = aq
	goto j
bF:
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dR {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dR + 1
bL:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[94])))
	h = m.Env.PyObject_VectorcallMethod(m, ie, b+112, int32(-2147483646), ac)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	dU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ar:
	if h != 0 {
		goto bJ
	}
	dY = 0
	dZ = dY
	d0 = dY
	goto bG
bK:
	ih = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[81])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if d4 == 0 {
		goto bM
	}
	ij = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, c, d3)
	a = m.M
	ar = ij
bN:
	d5 = 0
	if ar == d5 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	il = m.G9
	u = Fn8850(m, il, b+116, -2147483647)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
as:
	if u != 0 {
		goto bP
	}
bO:
	cg = 0
	n = d5
	o = e
	B = 436
	p = g
	q = cg
	r = cg
	s = h
	t = cg
	goto a
bM:
	ik = m.Env.PyObject_GetAttr(m, c, d3)
	a = m.M
	ar = ik
	goto bN
bP:
	ch = 0
	d8 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[95])))
	in = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[96])))
	io = m.Env.PyDict_SetItem(m, u, im, in)
	a = m.M
	if !(ch <= io) {
		av = ch
		aw = 437
		goto d
	}
	d9 = 439
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[97])))
	J = m.Env.PyObject_RichCompare(m, H, iq, int32(3))
	a = m.M
	if J == 0 {
		av = ch
		aw = d9
		goto d
	}
	ir = m.G11
	if J == ir {
		goto at
	}
	is = m.G12
	if J == is {
		goto at
	}
	it = m.G5
	if J != it {
		goto bQ
	}
at:
	iu = m.G11
	ci = base.B2i32(J == iu)
bR:
	ea = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ea {
		goto au
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eb
	if eb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	as = 0
	if ci < as {
		av = as
		aw = d9
		goto d
	}
	if ci == 0 {
		goto bS
	}
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	if V != 0 {
		goto bT
	}
	av = as
	aw = 440
	goto d
bQ:
	iv = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	ci = iv
	goto bR
g:
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = em + 1
bU:
	iy = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[98])))
	iz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if eo == 0 {
		goto bV
	}
	iA = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, d, en)
	a = m.M
	W = iA
bW:
	if W != 0 {
		goto bX
	}
	er = 444
	es = 0
bY:
	aM = 0
	aN = j
	aO = e
	aP = er
	aQ = d
	aR = 0
	aS = u
	aT = h
	aU = es
	goto ac
av:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = el
	goto g
bS:
	aG = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if aG != 0 {
		goto bZ
	}
	av = as
	aw = 442
	goto d
bT:
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ec + 1
b0:
	iw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(iw))) = h
	ed = 0
	ix = m.Env.PyList_Extend(m, V, H)
	a = m.M
	if !(ed <= ix) {
		ag = 440
		ah = g
		ai = ed
		aj = V
		goto f
	}
	bB = m.Env.PyList_AsTuple(m, V)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ee {
		goto aw
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ef
	if ef != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	if bB == 0 {
		av = 0
		aw = 440
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		j = bB
		goto g
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
	if eh == 0 {
		el = bB
		goto av
	}
	j = bB
	goto g
bZ:
	ei = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ei {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ei + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = h
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		j = aG
		goto g
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ek
	if ek != 0 {
		j = aG
		goto g
	}
	el = aG
	goto av
bV:
	iB = m.Env.PyObject_GetAttr(m, d, en)
	a = m.M
	W = iB
	goto bW
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	iG = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[99])))
	if ae != 0 {
		goto b3
	}
	eC = ad
	eD = d
	eE = W
b4:
	bM = eC
	bN = j
	bO = e
	bP = 443
	bQ = eD
	bR = 0
	bS = u
	bT = h
	bU = eE
	goto ab
bX:
	iC = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[100])))
	iD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if eq == 0 {
		goto b5
	}
	iE = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, d, ep)
	a = m.M
	ad = iE
b6:
	if ad != 0 {
		goto b2
	}
	er = 445
	es = W
	goto bY
b5:
	iF = m.Env.PyObject_GetAttr(m, d, ep)
	a = m.M
	ad = iF
	goto b6
b7:
	iJ = m.G11
	if f == iJ {
		goto ax
	}
	iK = m.G12
	if f == iK {
		goto ax
	}
	iL = m.G5
	if f != iL {
		goto b8
	}
ax:
	iM = m.G11
	eJ = base.B2i32(f == iM)
	goto ah
b3:
	et = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < et {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = et + 1
b9:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[101])))
	f = m.Env.PyObject_VectorcallMethod(m, iI, b+112, int32(-2147483646), ae)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto ay
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	ew = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ew {
		goto az
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ex
	if ex != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
az:
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	eA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	if f != 0 {
		goto b7
	}
	cj = 0
	eC = cj
	eD = cj
	eE = cj
	goto b4
b8:
	eF = 0
	eG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if eF <= eG {
		eJ = eG
		goto ah
	}
	n = 0
	o = e
	B = 447
	p = j
	q = f
	r = u
	s = h
	t = eF
	goto a
bv:
	eW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iP = m.G21
	if eW == iP {
		goto ca
	}
	iQ = m.G20
	if eW != iQ {
		goto cb
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eX != 2 {
		aH = eX
		goto aC
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eZ {
		e0 = eY
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eZ + 1
	iR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e0 = iR
cc:
	cl = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if e1 <= 1073741823 {
		cn = cl
		e8 = e1
		e9 = bD
		goto aD
	}
	aI = cl
	aJ = bD
aE:
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		at = aI
		af = aJ
		goto k
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fb
	if fb == 0 {
		fh = aI
		fi = aJ
		fj = l
		goto aF
	}
	at = aI
	af = aJ
k:
	fk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fk {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fk + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	fl = m.Env.PyObject_VectorcallMethod(m, i3, b+112, int32(-2147483646), int32(0))
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fm {
		goto aG
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fn
	if fn != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aG:
	if fl == 0 {
		goto ce
	}
	bF = at
	bG = j
	bH = fl
	bI = u
	bJ = f
	bK = af
	goto j
aH:
	fp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fp {
		goto aI
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fq
	if fq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	i4 = Fn8969(m)
	a = m.M
	if i4 != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fo
	fr = m.G1
	if X != 0 {
		goto cg
	}
	fs = 18628
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fr + fs
	i5 = m.G38
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_Format(m, i6, fr+37992, b+64)
	a = m.M
cf:
	ft = 449
	au = 0
	if X == au {
		n = au
		o = e
		B = ft
		p = j
		q = f
		r = u
		s = h
		t = au
		goto a
	}
	cp = au
	cq = e
	cr = ft
	cs = j
	aL = X
	ct = au
	cu = au
	cv = f
	cw = u
	cx = h
	goto Z
aF:
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
	at = fh
	af = fi
	goto k
cb:
	A = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if A != 0 {
		goto ci
	}
	ag = 449
	ah = j
	ai = f
	aj = l
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(cn))) = e8 + 1
	aI = cn
	aJ = e9
	goto aE
cj:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < e6 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = e6 + 1
ck:
	cm = *(*int32)(unsafe.Add(a, uint32(l)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741824 <= e7 {
		aI = cm
		aJ = bE
		goto aE
	}
	cn = cm
	e8 = e7
	e9 = bE
	goto aD
aC:
	if aH < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	iS = m.G1
	iT = m.G38
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+88972, b+32)
	a = m.M
	ag = 449
	ah = j
	ai = f
	aj = l
	goto f
ca:
	e2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e2 == 2 {
		goto cj
	}
	aH = e2
	goto aC
cl:
	e3 = 449
	if aH < 0 {
		ag = e3
		ah = j
		ai = f
		aj = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	e4 = m.G1
	if aH == 1 {
		goto cm
	}
	e5 = 18628
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e4 + e5
	iW = m.G38
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, e4+37992, b+48)
	a = m.M
	ag = e3
	ah = j
	ai = f
	aj = l
	goto f
cm:
	e5 = 89434
	goto cn
ci:
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	iZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	co = *(*int32)(unsafe.Add(a, uint32(iZ)+112))
	X = m.T0[co].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if X == 0 {
		fo = 0
		goto aH
	}
	aK = m.T0[co].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aK == 0 {
		fo = 1
		goto aH
	}
	fe = 0
	i0 = m.T0[co].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	i1 = Fn8968(m, i0, 2)
	a = m.M
	if !(fe <= i1) {
		cp = aK
		cq = e
		cr = 449
		cs = j
		aL = X
		ct = fe
		cu = A
		cv = f
		cw = u
		cx = h
		goto Z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ff {
		at = aK
		af = X
		goto k
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fg
	if fg != 0 {
		at = aK
		af = X
		goto k
	}
	fh = aK
	fi = X
	fj = A
	goto aF
ce:
	n = at
	o = e
	B = 450
	p = j
	q = f
	r = u
	s = h
	t = af
	goto a
cg:
	fs = 89434
	goto ch
bm:
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f4 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = f4 + 1
co:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if bc == 0 {
		i = bb
		G = 0
		goto C
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f5 {
		i = bb
		G = bc
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = f5 + 1
	i = bb
	G = bc
	goto C
bn:
	jb = m.Env.PyObject_GetAttr(m, d, f6)
	a = m.M
	v = jb
	goto bo
bp:
	jc = m.G54
	cz = 0
	if i == v {
		be = cz
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(jc)))
	if i == al {
		be = cz
		goto l
	}
	jd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+84))
	if -1 < je {
		goto aK
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jf&64 == 0 {
		goto aK
	}
	if al == 0 {
		goto cp
	}
	bd = 1
	if i == al {
		C = bd
		goto b
	}
	if i == v {
		C = bd
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cA != 0 {
		goto cq
	}
	cB = i
cr:
	if cB == 0 {
		goto cs
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if f8 != al {
		cB = f8
		goto cr
	}
	C = bd
b:
	bV = C
M:
	be = base.B2i32(bV == 0)
l:
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gh {
		goto aL
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	if gi != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	if Y == 0 {
		goto aM
	}
	jl = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if jl == G {
		goto aM
	}
	jm = m.Env.PyException_SetTraceback(m, Y, G)
	a = m.M
aM:
	bW = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = Y
	if bW == 0 {
		goto N
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gj {
		goto N
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gk
	if gk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	gl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gl {
		goto O
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gm
	if gm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if G == 0 {
		goto P
	}
	gn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gn {
		goto P
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gp
	if gp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	if be == 0 {
		goto ct
	}
	cK = 0
	bf = cK
	bg = B
	bh = cK
	bi = cK
	goto bq
aK:
	jj = m.Env.PyErr_GivenExceptionMatches(m, i, al)
	a = m.M
	if jj != 0 {
		be = cz
		goto l
	}
	jk = m.Env.PyErr_GivenExceptionMatches(m, i, v)
	a = m.M
	be = base.B2i32(jk == 0)
	goto l
cp:
	gc = 1
	if i == v {
		C = gc
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cG == 0 {
		goto cu
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if 1 <= gd {
		goto cv
	}
	bV = 0
	goto M
cs:
	jg = m.G18
	if al == jg {
		C = bd
		goto b
	}
	cF = i
cw:
	if cF == 0 {
		goto cx
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cF)+128))
	if gb != v {
		cF = gb
		goto cw
	}
	C = bd
	goto b
cq:
	f9 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if !(1 <= f9) {
		bV = 0
		goto M
	}
	cC = cA + 16
	cD = f9 + -1
cy:
	ga = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = base.B2i32(ga == al) | base.B2i32(ga == v)
	if cE != 0 {
		C = cE
		goto b
	}
	if cD != 0 {
		cC = cC + 4
		cD = cD + -1
		goto cy
	}
	C = cE
	goto b
cx:
	jh = m.G18
	bV = base.B2i32(v == jh)
	goto M
cu:
	cJ = i
cz:
	if cJ == 0 {
		goto cA
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cJ)+128))
	if gg != v {
		cJ = gg
		goto cz
	}
	C = gc
	goto b
cv:
	cH = cG + 16
	cI = gd + -1
cB:
	ge = *(*int32)(unsafe.Add(a, uint32(cH)))
	gf = base.B2i32(ge == v)
	if ge == v {
		C = gf
		goto b
	}
	if cI != 0 {
		cH = cH + 4
		cI = cI + -1
		goto cB
	}
	C = gf
	goto b
cA:
	ji = m.G18
	C = base.B2i32(v == ji)
	goto b
ct:
	bX = *(*int32)(unsafe.Add(a, uint32(F)+88))
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = gq
	if bX == gq {
		goto Q
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gr {
		goto Q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gs
	if gs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
Q:
	jn = m.G5
	gt = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < gt {
		goto cC
	}
	jo = m.G5
	*(*int32)(unsafe.Add(a, uint32(jo))) = gt + 1
cC:
	gu = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = by
	if bY == 0 {
		goto R
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gv {
		goto R
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gw
	if gw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
R:
	if x == 0 {
		goto S
	}
	gx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gx {
		goto S
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gy
	if gy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	jp = m.G5
	if y == 0 {
		K = n
		Z = jp
		L = c
		N = o
		O = p
		P = k
		Q = d
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	gz = *(*int32)(unsafe.Add(a, uint32(y)))
	jq = m.G5
	if 1073741823 < gz {
		K = n
		Z = jq
		L = c
		N = o
		O = p
		P = k
		Q = d
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gA
	jr = m.G5
	if gA != 0 {
		K = n
		Z = jr
		L = c
		N = o
		O = p
		P = k
		Q = d
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	js = m.G5
	K = n
	Z = js
	L = c
	N = o
	O = p
	P = k
	Q = d
	R = q
	S = r
	T = s
	U = t
	goto e
}
func Fn9990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, hf, b, c, c3, c4, d, c5, c6, c7, bH, bI, c8, bJ, c9, da int32
	var db, hg, hh, dc, hi, a0, dd, a1, de, hj, df, hk, dg, a2, dh, bK int32
	var bL, di, hl, dj, dk, bM, ab, ac, hm, hn, ho, hp, dl, a3, dm, bN int32
	var bO, dn, hq, a4, do, dp, hr, dq, hs, dr, j, a5, ds, g, dt, du int32
	var ao, ht, hu, y, dv, dw, a6, hv, hw, hx, hy, hz, hA, hB, dx, dy int32
	var dz, dA, dB, dC, bP, dD, hC, hD, ap, aq, dE, dF, dG, J, E, hE int32
	var hF, hG, bQ, dH, hH, hI, hJ, bR, dI, dJ, bS, hK, hL, hM, hN, hO int32
	var bT, ar, bU, dK, dL, hP, hQ, hR, hS, bV, as, bW, dM, dN, hT, dO int32
	var dP, dQ, hU, dR, dS, hV, dT, dU, hW, hX, u, dV, dW, e, hY, dX int32
	var hZ, h0, h1, h2, at, bX, dY, dZ, h3, d0, h4, h5, h6, h7, h8, d1 int32
	var h9, d2, ia, au, d3, ib, d4, d5, bY, ic, id, z, d6, d7, ie, ig int32
	var ih, ii, d8, d9, ea, eb, ec, bZ, ed, ij, ik, av, b0, ee, ef, eg int32
	var aw, eh, il, ei, im, ej, in, io, k, ek, ip, el, iq, em, ir, is int32
	var K, a7, it, L, en, iu, iv, f, eo, ep, eq, er, es, et, eu, ev int32
	var b1, ew, ex, ey, b2, b3, iw, ix, ez, iy, iz, iA, iB, eA, eB, eC int32
	var iC, b4, iD, ax, eD, eE, iE, iF, iG, eF, x, iH, iI, eG, eH, A int32
	var iJ, iK, eI, eJ, iL, eK, eL, eM, F, iM, eN, iN, iO, eO, iP, eP int32
	var b5, iQ, iR, eQ, h, eR, eS, eT, eU, eV, eW, eX, iS, iT, eY, eZ int32
	var a8, e0, iU, b6, a9, e1, iV, e2, b7, e3, e4, ay, iW, iX, iY, iZ int32
	var b8, e5, e6, e7, i0, i1, i2, ba, e8, bb, e9, b9, fa, ca, fb, fc int32
	var fd, az, aA, aB, fe, ff, v, fg, fh, i3, i4, bc, ad, fi, i5, ae int32
	var i6, aC, fj, i7, i8, fk, fl, fm, fn, fo, fp, l, i, n, fq, fr int32
	var fs, ft, fu, i9, cb, ja, aD, fv, fw, jb, jc, jd, fx, B, je, fy int32
	var jf, fz, jg, jh, w, fA, fB, fC, fD, C, fE, fF, fG, ji, jj, fH int32
	var fI, fJ, fK, N, D, fL, fM, fN, fO, jk, fP, jl, jm, jn, fQ, fR int32
	var jo, fS, fT, G, jp, fU, cc, jq, jr, fV, js, fW, jt, ju, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, cd, ce, cf, cg, ch, ci, cj, ck, cl, jv int32
	var cm, cn, f5, f6, f7, co, cp, cq, f8, f9, jw, jx, jy, jz, jA, cr int32
	var cs, ga, gb, ct, cu, cv, cw, cx, cy, cz, gc, jB, jC, jD, jE, gd int32
	var ge, gf, cA, jF, jG, gg, jH, jI, aE, cB, gh, gi, gj, cC, gk, gl int32
	var aF, aG, cD, cE, cF, cG, cH, cI, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, aH, O, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, gx, gy, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, gz, gA, af, ag, ah, ai, aj, ak, H, al, am, gB, gC int32
	var aR, aS, aT, aU, aV, aW, aX, aY, gD, gE, P, Q, R, S, T, U int32
	var V, gF, gG, bn, bo, bp, bq, br, bs, bt, cT, cU, cV, cW, gH, o int32
	var p, q, r, s, t, gI, cX, cY, cZ, c0, c1, c2, bu, bv, bw, bx int32
	var by, bz, gJ, gK, W, X, an, Y, Z, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, bA, gT, gU, bB, gV, gW, bC, gX, gY, gZ, g0, g1, g2, g3, aZ int32
	var bD, jJ, jK, jL, bE, g4, g5, bF, g6, g7, bG, g8, g9, ha, hb, hc int32
	var hd, he, aa int32
	var jM, jN int64
	_, _, _, _, _ = hx, iZ, i2, jA, jL
	I = 0
	hf = m.G0
	b = hf - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == I {
		aa = I
		goto c
	}
	c3 = 2
	if c3 < l2 {
		goto aS
	}
	c4 = c3
aT:
	d = m.Env.PyTuple_FromArray(m, l1+8, c4+-2)
	a = m.M
	if d != 0 {
		goto aU
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		aa = I
		goto c
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 == 0 {
		g3 = I
		goto M
	}
	aa = I
c:
	m.G0 = b + 144
	return aa
d:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bF == 0 {
		goto p
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g6 {
		goto p
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g7
	if g7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
p:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bG == 0 {
		goto q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g8 {
		goto q
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g9
	if g9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
q:
	ha = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= ha {
		goto N
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hb
	if hb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	hc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hc {
		goto O
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hd
	if hd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	he = m.G1
	Fn9872(m, he+35073, 337, he+2403)
	a = m.M
	aa = I
	goto c
r:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bE == 0 {
		goto d
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g4 {
		goto d
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g5
	if g5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD + 35113
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD + 89434
	jJ = m.G13
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_Format(m, jK, bD+88888, b+80)
	a = m.M
	goto r
aV:
	aZ = ab + 2
	goto e
aW:
	aZ = ab + 3
	goto e
M:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aa = g3
	goto c
aU:
	c7 = m.G1
	jM = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jN
	if l3 == 0 {
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH < 0 {
		goto r
	}
	if bH == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < c8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = c8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
aX:
	da = 2
	if l2 < da {
		goto a1
	}
	db = da
a2:
	hg = m.G1
	hh = Fn9955(m, l3, l1+l2<<2, b+128, c, b+112, db, bH, hg+35113, 1)
	a = m.M
	if hh < 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dc != 0 {
		a1 = dc
		goto a3
	}
	hi = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[105])))
	dd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	a1 = a0
a3:
	de = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if de != 0 {
		a2 = de
		goto a5
	}
	hj = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < df {
		goto a6
	}
	hk = m.G5
	*(*int32)(unsafe.Add(a, uint32(hk))) = df + 1
a6:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dg
	a2 = dg
a5:
	if 0 < l2 {
		j = a1
		a5 = a2
		goto h
	}
	dh = (1 - l2) & 3
	if dh == 0 {
		bM = l2
		goto a7
	}
	bK = l2
	bL = b + 112 + l2<<2
	di = dh
a8:
	hl = *(*int32)(unsafe.Add(a, uint32(bL)))
	if hl == 0 {
		aZ = bK
		goto e
	}
	dj = bK + 1
	dk = di + -1
	if dk != 0 {
		bK = dj
		bL = bL + 4
		di = dk
		goto a8
	}
	bM = dj
a7:
	if uint32(l2+2) < 3 {
		j = a1
		a5 = a2
		goto h
	}
	ab = bM
	ac = b + 112 + bM<<2
a9:
	hm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hm == 0 {
		aZ = ab
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if hn != 0 {
		goto ba
	}
	aZ = ab + 1
	goto e
aS:
	c4 = l2
	goto aT
i:
	if W == 0 {
		goto s
	}
	gL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gL {
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gM
	if gM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if X == 0 {
		goto t
	}
	gN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gN {
		goto t
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gO
	if gO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if Y == 0 {
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gP {
		goto u
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gQ
	if gQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if Z == 0 {
		goto v
	}
	gR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gR {
		goto v
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gS
	if gS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bA == 0 {
		goto w
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gT {
		goto w
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gU
	if gU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
w:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bB == 0 {
		goto x
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gV {
		goto x
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gW
	if gW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
x:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bC == 0 {
		goto y
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gX {
		goto y
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gY
	if gY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= gZ {
		goto Q
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g0
	if g0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g1 {
		aa = an
		goto c
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g2
	if g2 != 0 {
		aa = an
		goto c
	}
	g3 = an
	goto M
R:
	gJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gJ {
		W = bu
		X = bv
		an = bw
		Y = bx
		Z = bz
		goto i
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gK
	if gK != 0 {
		W = bu
		X = bv
		an = bw
		Y = bx
		Z = bz
		goto i
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	W = bu
	X = bv
	an = bw
	Y = bx
	Z = bz
	goto i
S:
	if c1 == 0 {
		W = cX
		X = cY
		an = cZ
		Y = c0
		Z = c2
		goto i
	}
	bu = cX
	bv = cY
	bw = cZ
	bx = c0
	by = c1
	bz = c2
	goto R
a:
	gI = m.G1
	Fn9872(m, gI+35073, t, gI+2403)
	a = m.M
	cX = o
	cY = p
	cZ = 0
	c0 = q
	c1 = r
	c2 = s
	goto S
z:
	gH = 0
	o = c
	p = gH
	q = cV
	r = d
	s = gH
	t = cW
	goto a
bb:
	hy = m.G11
	if y == hy {
		goto T
	}
	hz = m.G12
	if y == hz {
		goto T
	}
	hA = m.G5
	if y != hA {
		goto bc
	}
T:
	hB = m.G11
	dA = base.B2i32(y == hB)
bd:
	dB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dB {
		goto U
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if dA == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
	dD = 344
	hC = m.G61
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	ap = Fn9866(m, hD, b+132, -2147483647)
	a = m.M
	if ap == bP {
		cV = bP
		cW = dD
		goto z
	}
	aq = 0
	Fn9905(m, ap, aq, aq)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dE {
		o = c
		p = aq
		q = aq
		r = d
		s = aq
		t = dD
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dF
	dG = 344
	J = 0
	if dF == J {
		bn = c
		bo = J
		bp = J
		bq = d
		br = J
		bs = dG
		bt = ap
		goto j
	}
	o = c
	p = J
	q = J
	r = d
	s = J
	t = dG
	goto a
bf:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 35113
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 89434
	hv = m.G13
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, a6+88888, b+48)
	a = m.M
	goto d
h:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ds + 1
bg:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bh:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = du + 1
bi:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	y = m.Env.PyObject_VectorcallMethod(m, hu, b+128, int32(-2147483647), ao)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dv {
		goto V
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dw
	if dw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if y != 0 {
		goto bb
	}
	cV = ao
	cW = 343
	goto z
P:
	switch l2 {
	case 0:
		goto bf
	case 1:
		bN = 0
		goto bj
	default:
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dm + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	bN = a3
bj:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dn + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	if bN != 0 {
		dp = bN
		goto bm
	}
	hq = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[105])))
	do = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < do {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = do + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	dp = a4
bm:
	hr = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < dq {
		goto bo
	}
	hs = m.G5
	*(*int32)(unsafe.Add(a, uint32(hs))) = dq + 1
bo:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dr
	j = dp
	a5 = dr
	goto h
a1:
	db = l2
	goto a2
ba:
	ho = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if ho == 0 {
		goto aV
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if hp == 0 {
		goto aW
	}
	dl = ab + 4
	if dl != 1 {
		ab = dl
		ac = ac + 16
		goto a9
	}
	j = a1
	a5 = a2
	goto h
A:
	o = c
	p = e
	q = cT
	r = d
	s = 0
	t = cU
	goto a
j:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	o = bn
	p = bo
	q = bp
	r = bq
	s = br
	t = bs
	goto a
k:
	if V == 0 {
		o = P
		p = Q
		q = R
		r = S
		s = T
		t = U
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gF {
		o = P
		p = Q
		q = R
		r = S
		s = T
		t = U
		goto a
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gG
	if gG != 0 {
		o = P
		p = Q
		q = R
		r = S
		s = T
		t = U
		goto a
	}
	bn = P
	bo = Q
	bp = R
	bq = S
	br = T
	bs = U
	bt = V
	goto j
B:
	gD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gD {
		P = aS
		Q = aT
		R = aU
		S = aV
		T = aW
		U = aX
		V = aY
		goto k
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gE
	if gE != 0 {
		P = aS
		Q = aT
		R = aU
		S = aV
		T = aW
		U = aX
		V = aY
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	P = aS
	Q = aT
	R = aU
	S = aV
	T = aW
	U = aX
	V = aY
	goto k
f:
	if H == 0 {
		goto C
	}
	gB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gB {
		goto C
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gC
	if gC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	if af == 0 {
		P = ag
		Q = ah
		R = ai
		S = aj
		T = ak
		U = al
		V = am
		goto k
	}
	aR = af
	aS = ag
	aT = ah
	aU = ai
	aV = aj
	aW = ak
	aX = al
	aY = am
	goto B
W:
	gz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gz {
		af = bd
		ag = be
		ah = bf
		ai = bh
		aj = bi
		ak = bj
		H = bk
		al = bl
		am = bm
		goto f
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gA
	if gA != 0 {
		af = bd
		ag = be
		ah = bf
		ai = bh
		aj = bi
		ak = bj
		H = bk
		al = bl
		am = bm
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	af = bd
	ag = be
	ah = bf
	ai = bh
	aj = bi
	ak = bj
	H = bk
	al = bl
	am = bm
	goto f
X:
	if cM == 0 {
		af = cJ
		ag = cK
		ah = cL
		ai = cN
		aj = cO
		ak = cP
		H = cQ
		al = cR
		am = cS
		goto f
	}
	bd = cJ
	be = cK
	bf = cL
	bg = cM
	bh = cN
	bi = cO
	bj = cP
	bk = cQ
	bl = cR
	bm = cS
	goto W
g:
	gx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gx {
		goto Y
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gy
	if gy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	cJ = aH
	cK = aP
	cL = aI
	cM = aJ
	cN = aK
	cO = aL
	cP = aM
	cQ = aN
	cR = aO
	cS = aQ
	goto X
Z:
	aH = gm
	O = gn
	aI = gp
	aJ = 0
	aK = gq
	aL = gr
	aM = gs
	aN = gt
	aO = gu
	aP = gv
	aQ = gw
	goto g
D:
	cI = 0
	gm = cI
	gn = cD
	gp = cE
	gq = cF
	gr = d
	gs = cG
	gt = cI
	gu = cH
	gv = c
	gw = cI
	goto Z
bc:
	dx = 0
	dy = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if dx <= dy {
		dA = dy
		goto bd
	}
	dz = 0
	cD = y
	cE = dx
	cF = dz
	cG = dz
	cH = 343
	goto D
be:
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hE = m.G20
	if E != hE {
		goto bp
	}
	hF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hF == 0 {
		goto bq
	}
	hG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hG)))
	dH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dH < 1073741824 {
		dJ = dH
		bS = bQ
		goto aa
	}
	e = bQ
E:
	hY = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[105])))
	if e == dX {
		goto F
	}
	hZ = m.G5
	if e == hZ {
		goto l
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h1 = m.G10
	if h0 != h1 {
		goto br
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h2 != 1 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bX = at & 32
	dY = int32(uint32(at)>>2) & 7
	if dY == 1 {
		goto bs
	}
	if dY != 2 {
		goto bt
	}
	if bX == 0 {
		goto bu
	}
	if at&64 != 0 {
		goto bv
	}
	dZ = 28
bw:
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(e+dZ))))
	au = h3
m:
	if au == 114 {
		goto F
	}
l:
	il = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[107])))
	im = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if ej == 0 {
		goto bx
	}
	in = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, g, ei)
	a = m.M
	k = in
by:
	if k != 0 {
		goto bz
	}
	cT = ao
	cU = 348
	goto A
ab:
	dW = 0
	o = c
	p = dV
	q = dW
	r = d
	s = dW
	t = 345
	goto a
b:
	if u != 0 {
		e = u
		goto E
	}
	cV = ao
	cW = 345
	goto z
bA:
	hL = m.G9
	if E != hL {
		goto bB
	}
	hM = m.G9
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+56))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	bT = 0
	ar = m.Env.PyLong_FromSsize_t(m, bT)
	a = m.M
	if ar == bT {
		dV = bT
		goto ab
	}
	bU = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dK {
		u = bU
		goto b
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL
	if dL != 0 {
		u = bU
		goto b
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	u = bU
	goto b
bC:
	hK = Fn9991(m, j, 0)
	a = m.M
	u = hK
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(bS))) = dJ + 1
	e = bS
	goto E
bp:
	hI = m.G21
	if E != hI {
		goto bA
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hJ == 0 {
		goto bC
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741824 <= dI {
		e = bR
		goto E
	}
	dJ = dI
	bS = bR
	goto aa
bq:
	hH = Fn9991(m, j, 0)
	a = m.M
	u = hH
	goto b
bB:
	hP = m.G22
	if E != hP {
		goto bD
	}
	hQ = m.G22
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+56))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	bV = 0
	as = m.Env.PyLong_FromSsize_t(m, bV)
	a = m.M
	if as == bV {
		dV = bV
		goto ab
	}
	bW = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, j, as)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dM {
		u = bW
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dN
	if dN != 0 {
		u = bW
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	u = bW
	goto b
bD:
	hT = *(*int32)(unsafe.Add(a, uint32(E)+84))
	dO = hT & 96
	if dO == 32 {
		goto ac
	}
	dP = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if dP == 0 {
		goto ac
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if dQ != 0 {
		hU = Fn9992(m, j, dQ, 0)
		a = m.M
		u = hU
		goto b
	}
ac:
	dR = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if dR == 0 {
		goto bE
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	if dS != 0 {
		hV = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, j, 0)
		a = m.M
		u = hV
		goto b
	}
bE:
	if dO != 32 {
		goto ad
	}
	dT = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if dT == 0 {
		goto ad
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dU != 0 {
		hW = Fn9992(m, j, dU, 0)
		a = m.M
		u = hW
		goto b
	}
ad:
	hX = Fn9991(m, j, 0)
	a = m.M
	u = hX
	goto b
ae:
	o = c
	p = e
	q = 0
	r = d
	s = eh
	t = 346
	goto a
F:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d5 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d5 + 1
bF:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	z = m.Env.PyObject_VectorcallMethod(m, id, b+128, int32(-2147483647), bY)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		goto af
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d7
	if d7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	if z == 0 {
		eh = bY
		goto ae
	}
	ie = m.G11
	if z == ie {
		goto ag
	}
	ig = m.G12
	if z == ig {
		goto ag
	}
	ih = m.G5
	if z != ih {
		goto bG
	}
ag:
	ii = m.G11
	ea = base.B2i32(z == ii)
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto ah
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	if ea != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	ed = 347
	ij = m.G62
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	av = Fn9866(m, ik, b+132, -2147483647)
	a = m.M
	if av == bZ {
		cT = bZ
		cU = ed
		goto A
	}
	b0 = 0
	Fn9905(m, av, b0, b0)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ee {
		cT = b0
		cU = ed
		goto A
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ef
	eg = 347
	aw = 0
	if ef == aw {
		bn = c
		bo = e
		bp = aw
		bq = d
		br = aw
		bs = eg
		bt = av
		goto j
	}
	o = c
	p = e
	q = aw
	r = d
	s = aw
	t = eg
	goto a
br:
	d3 = 0
	ib = m.Env.PyObject_RichCompare(m, e, dX, int32(2))
	a = m.M
	d4 = Fn9993(m, ib)
	a = m.M
	if d4 < d3 {
		eh = d3
		goto ae
	}
	if d4 == 0 {
		goto l
	}
	goto F
bt:
	if bX == 0 {
		goto bI
	}
	if at&64 != 0 {
		goto bJ
	}
	d1 = 28
bK:
	d2 = e + d1
bL:
	ia = *(*int32)(unsafe.Add(a, uint32(d2)))
	au = ia
	goto m
bu:
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(h7))))
	au = h8
	goto m
bs:
	if bX == 0 {
		goto bM
	}
	if at&64 != 0 {
		goto bN
	}
	d0 = 28
bO:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+d0))))
	au = h4
	goto m
bv:
	dZ = 20
	goto bw
bM:
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	au = h6
	goto m
bN:
	d0 = 20
	goto bO
bI:
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d2 = h9
	goto bL
bJ:
	d1 = 20
	goto bK
bG:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bH
	}
	cD = z
	cE = e
	cF = 0
	cG = d8
	cH = 346
	goto D
bx:
	io = m.Env.PyObject_GetAttr(m, g, ei)
	a = m.M
	k = io
	goto by
bz:
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ek {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ek + 1
bP:
	ip = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[109])))
	iq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	em = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if em == 0 {
		goto bQ
	}
	ir = m.T0[em].(func(*base.Module, int32, int32) int32)(m, g, el)
	a = m.M
	K = ir
bR:
	if K != 0 {
		goto bS
	}
	a7 = 0
	bd = a7
	be = c
	bf = e
	bg = k
	bh = a7
	bi = d
	bj = a7
	bk = k
	bl = 348
	bm = a7
	goto W
bQ:
	is = m.Env.PyObject_GetAttr(m, g, el)
	a = m.M
	K = is
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	it = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[110])))
	if L != 0 {
		goto bT
	}
	ew = K
	ex = k
	ey = k
bU:
	b2 = 0
	cJ = ew
	cK = c
	cL = e
	cM = ex
	cN = b2
	cO = d
	cP = b2
	cQ = ey
	cR = 348
	cS = b2
	goto X
bV:
	b3 = 0
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[111])))
	ez = m.Env.PySequence_Contains(m, j, ix)
	a = m.M
	if b3 <= ez {
		goto bW
	}
	aF = b3
	aG = 349
n:
	o = c
	p = e
	q = f
	r = d
	s = aF
	t = aG
	goto a
bT:
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = en + 1
bX:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[112])))
	f = m.Env.PyObject_VectorcallMethod(m, iv, b+128, int32(-2147483645), L)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto ai
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	eq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eq {
		goto aj
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = er
	if er != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto ak
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = et
	if et != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eu {
		goto al
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	if ev != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	if f != 0 {
		goto bV
	}
	b1 = 0
	ew = b1
	ex = b1
	ey = b1
	goto bU
bW:
	if ez != 1 {
		goto bY
	}
	iy = m.G11
	if d == iy {
		goto am
	}
	iz = m.G12
	if d == iz {
		goto am
	}
	iA = m.G5
	if d != iA {
		goto bZ
	}
am:
	iB = m.G11
	gc = base.B2i32(d == iB)
b0:
	if gc != 0 {
		goto b1
	}
	jB = m.G11
	if c == jB {
		goto an
	}
	jC = m.G12
	if c == jC {
		goto an
	}
	jD = m.G5
	if c != jD {
		goto b2
	}
an:
	jE = m.G11
	gf = base.B2i32(c == jE)
b3:
	if gf == 0 {
		goto b4
	}
b1:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cA
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jG
	gg = 351
	jH = m.G38
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	aE = Fn9866(m, jI, b+132, -2147483647)
	a = m.M
	if aE == cA {
		aF = cA
		aG = gg
		goto n
	}
	cB = 0
	Fn9905(m, aE, cB, cB)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gh {
		aF = cB
		aG = gg
		goto n
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gi
	gj = 351
	cC = 0
	if gi == cC {
		bn = c
		bo = e
		bp = f
		bq = d
		br = cC
		bs = gj
		bt = aE
		goto j
	}
	o = c
	p = e
	q = f
	r = d
	s = cC
	t = gj
	goto a
ao:
	aF = gl
	aG = 350
	goto n
bY:
	eC = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[114])))
	b4 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[115])))
	iD = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iC, b4, iD)
	a = m.M
	if ax == 0 {
		goto b5
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eD {
		x = ax
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eD + 1
	x = ax
ap:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iI = m.G21
	if iH != iI {
		goto b6
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		A = d
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eG + 1
	A = d
aq:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iK = m.G9
	if iJ != iK {
		goto b7
	}
	eI = m.Env.PyDict_Copy(m, c)
	a = m.M
	if eI != 0 {
		F = eI
		goto ar
	}
	eL = 0
	eM = 354
b8:
	ct = x
	cu = d
	cv = eL
	cw = A
	cx = eM
	cy = c
	cz = 0
as:
	gm = 0
	gn = ct
	gp = e
	gq = f
	gr = cu
	gs = cv
	gt = cw
	gu = cx
	gv = cy
	gw = cz
	goto Z
bZ:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if eA <= eB {
		gc = eB
		goto b0
	}
	gl = eA
	goto ao
at:
	aF = b3
	aG = 354
	goto n
b5:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto b9
	}
	iE = m.G15
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, eE, iF)
	a = m.M
	if iG == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eF = Fn9879(m, b4)
	a = m.M
	if eF == 0 {
		goto at
	}
	x = eF
	goto ap
b6:
	eH = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if eH != 0 {
		A = eH
		goto aq
	}
	cD = x
	cE = e
	cF = f
	cG = 0
	cH = 354
	goto D
ar:
	iM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(iM)+64))
	if eN == 0 {
		goto ca
	}
	iN = m.G1
	iO = m.Env.Py_EnterRecursiveCall(m, iN+9520)
	a = m.M
	if iO != 0 {
		goto au
	}
	eO = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, x, A, F)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eO != 0 {
		h = eO
		goto av
	}
	iP = m.G1
	eP = 354
	b5 = 0
	iQ = m.G16
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == b5 {
		goto cb
	}
	ga = b5
	gb = eP
cc:
	ct = x
	cu = d
	cv = ga
	cw = A
	cx = gb
	cy = c
	cz = F
	goto as
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eJ
	iL = m.G9
	eK = Fn9866(m, iL, b+132, -2147483647)
	a = m.M
	if eK != 0 {
		F = eK
		goto ar
	}
	eL = eJ
	eM = 354
	goto b8
au:
	ga = 0
	gb = 354
	goto cc
G:
	aR = h
	aS = c
	aT = e
	aU = f
	aV = d
	aW = 0
	aX = cr
	aY = cs
	goto B
H:
	f8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f8 {
		goto aw
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f9
	if f9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	jw = Fn9965(m)
	a = m.M
	if jw != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co
	jx = m.G1
	jy = m.G38
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_Format(m, jz, jx+37992, b+32)
	a = m.M
cd:
	af = 0
	ag = c
	ah = e
	ai = f
	aj = d
	ak = 0
	H = cq
	al = 354
	am = ad
	goto f
ax:
	o = l
	p = e
	q = f
	r = i
	s = n
	t = 355
	goto a
ay:
	aH = f5
	O = w
	aI = e
	aJ = 0
	aK = f
	aL = i
	aM = n
	aN = f6
	aO = f7
	aP = l
	aQ = D
	goto g
I:
	f5 = cm
	f6 = G
	f7 = cn
	goto ay
J:
	bu = l
	bv = e
	bw = fY
	bx = f
	by = i
	bz = n
	goto R
K:
	jv = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, jv, cd)
	a = m.M
	ct = ce
	cu = cg
	cv = ch
	cw = ci
	cx = cj
	cy = ck
	cz = cl
	goto as
L:
	D = m.Env.PyNumber_Add(m, C, N)
	a = m.M
	if D != 0 {
		goto ce
	}
	aH = C
	O = w
	aI = e
	aJ = fC
	aK = f
	aL = i
	aM = n
	aN = N
	aO = fD
	aP = l
	aQ = 0
	goto g
cb:
	cd = iP + 36487
	ce = x
	cf = iQ
	cg = d
	ch = b5
	ci = A
	cj = eP
	ck = c
	cl = F
	goto K
av:
	eR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eR {
		goto az
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eS
	if eS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	eT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eT {
		goto aA
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eU
	if eU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	eV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eV {
		goto aB
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eW
	if eW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aB:
	eX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iS = m.G21
	if eX == iS {
		goto cf
	}
	iT = m.G20
	if eX != iT {
		goto cg
	}
	eY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eY != 3 {
		ay = eY
		goto aC
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e0 {
		b6 = eZ
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = e0 + 1
	iU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = iU
ch:
	a9 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e1 {
		e2 = b6
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e1 + 1
	iV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e2 = iV
ci:
	b7 = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if e3 <= 1073741823 {
		ca = b7
		fb = e3
		fc = a9
		fd = a8
		goto aD
	}
	az = b7
	aA = a9
	aB = a8
aE:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		l = az
		i = aA
		n = aB
		goto o
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff == 0 {
		fm = h
		fn = az
		fo = aA
		fp = aB
		goto aF
	}
	l = az
	i = aA
	n = aB
o:
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fq {
		goto aG
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fr
	if fr != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	fu = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[114])))
	cb = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[116])))
	ja = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i9, cb, ja)
	a = m.M
	if aD == 0 {
		goto cj
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fv {
		B = aD
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fv + 1
	B = aD
aI:
	je = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[117])))
	jf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if fz == 0 {
		goto ck
	}
	jg = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, B, fy)
	a = m.M
	w = jg
cl:
	if w != 0 {
		goto cm
	}
	aR = B
	aS = l
	aT = e
	aU = f
	aV = i
	aW = n
	aX = 355
	aY = 0
	goto B
ca:
	eQ = m.Env.PyObject_Call(m, x, A, F)
	a = m.M
	if eQ == 0 {
		goto au
	}
	h = eQ
	goto av
aF:
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	l = fn
	i = fo
	n = fp
	goto o
cn:
	fg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fg {
		goto aJ
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fh
	if fh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(i4)+112))
	ad = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ad != 0 {
		goto co
	}
	fi = 0
	co = i3 + 18628
	cp = fi
	cq = fi
	goto H
aK:
	cr = 354
	cs = 0
	goto G
cg:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if v != 0 {
		goto cn
	}
	goto aK
aD:
	*(*int32)(unsafe.Add(a, uint32(ca))) = fb + 1
	az = ca
	aA = fc
	aB = fd
	goto aE
cp:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e8 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = e8 + 1
cq:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e9 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = e9 + 1
cr:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fa = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741824 <= fa {
		az = b9
		aA = bb
		aB = ba
		goto aE
	}
	ca = b9
	fb = fa
	fc = bb
	fd = ba
	goto aD
aC:
	if ay < 4 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iW = m.G1
	iX = m.G38
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, iW+88972, b)
	a = m.M
	goto aK
cf:
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e4 == 3 {
		goto cp
	}
	ay = e4
	goto aC
cs:
	b8 = 0
	e5 = 354
	if ay < b8 {
		cr = e5
		cs = b8
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	e6 = m.G1
	if ay == 1 {
		goto ct
	}
	e7 = 18628
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e6 + e7
	i0 = m.G38
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, e6+37992, b+16)
	a = m.M
	cr = e5
	cs = b8
	goto G
ct:
	e7 = 89434
	goto cu
co:
	i5 = m.G1
	ae = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ae == 0 {
		co = i5 + 89434
		cp = 1
		cq = 0
		goto H
	}
	i6 = m.G1
	aC = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aC == 0 {
		co = i6 + 18628
		cp = 2
		cq = ae
		goto H
	}
	fj = 0
	i7 = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	i8 = Fn9964(m, i7, 3)
	a = m.M
	if !(fj <= i8) {
		aH = 0
		O = aC
		aI = e
		aJ = v
		aK = f
		aL = d
		aM = fj
		aN = ae
		aO = 354
		aP = c
		aQ = ad
		goto g
	}
	fk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fk {
		l = aC
		i = ae
		n = ad
		goto o
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fl
	if fl != 0 {
		l = aC
		i = ae
		n = ad
		goto o
	}
	fm = v
	fn = aC
	fo = ae
	fp = ad
	goto aF
cj:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cv
	}
	jb = m.G15
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, fw, jc)
	a = m.M
	if jd == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fx = Fn9879(m, cb)
	a = m.M
	if fx == 0 {
		goto ax
	}
	B = fx
	goto aI
ck:
	jh = m.Env.PyObject_GetAttr(m, B, fy)
	a = m.M
	w = jh
	goto cl
cm:
	fA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	fC = 0
	fD = 355
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C != 0 {
		goto cw
	}
	fE = 0
	fJ = fE
	fK = fE
cx:
	aH = fJ
	O = w
	aI = e
	aJ = fC
	aK = f
	aL = i
	aM = n
	aN = 0
	aO = fD
	aP = l
	aQ = fK
	goto g
cw:
	fF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fF + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = f
	fG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fG {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fG + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	ji = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jj = m.G21
	if ji != jj {
		goto cA
	}
	fH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fH {
		N = i
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fH + 1
	N = i
	goto L
cA:
	fI = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if fI != 0 {
		N = fI
		goto L
	}
	fJ = C
	fK = 0
	goto cx
ce:
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fL {
		goto aM
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fM
	if fM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	fN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fN {
		goto aN
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fO
	if fO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	jk = m.G1
	fP = m.G5
	jl = m.G13
	if l == fP {
		cd = jk + 48097
		ce = w
		cf = jl
		cg = i
		ch = n
		ci = 0
		cj = 355
		ck = fP
		cl = D
		goto K
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jn = m.G9
	if jm != jn {
		goto cB
	}
	fQ = m.Env.PyDict_Copy(m, l)
	a = m.M
	if fQ != 0 {
		G = fQ
		goto aO
	}
	fT = 0
cC:
	f5 = fT
	f6 = 0
	f7 = 355
	goto ay
aO:
	jp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(jp)+64))
	if fU == 0 {
		goto cD
	}
	cc = 0
	jq = m.G1
	jr = m.Env.Py_EnterRecursiveCall(m, jq+9520)
	a = m.M
	if jr == cc {
		goto cE
	}
	cm = cc
	cn = 355
	goto I
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fR
	jo = m.G9
	fS = Fn9866(m, jo, b+132, -2147483647)
	a = m.M
	if fS != 0 {
		G = fS
		goto aO
	}
	fT = fR
	goto cC
aP:
	fZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fZ {
		goto aQ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f0
	if f0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	f1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f1 {
		goto aR
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f2
	if f2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aR:
	f3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f3 {
		goto J
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f4
	if f4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto J
cD:
	fX = m.Env.PyObject_Call(m, w, D, G)
	a = m.M
	if fX != 0 {
		fY = fX
		goto aP
	}
	cm = 0
	cn = 355
	goto I
cE:
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, w, D, G)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fV != 0 {
		fY = fV
		goto aP
	}
	js = m.G1
	fW = 355
	jt = m.G16
	ju = m.Env.PyErr_Occurred(m)
	a = m.M
	if ju != 0 {
		cm = cc
		cn = fW
		goto I
	}
	cd = js + 36487
	ce = w
	cf = jt
	cg = i
	ch = n
	ci = G
	cj = fW
	ck = l
	cl = D
	goto K
b4:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gk + 1
cF:
	cX = c
	cY = e
	cZ = f
	c0 = f
	c1 = d
	c2 = 0
	goto S
b2:
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ge < gd {
		gl = gd
		goto ao
	}
	gf = ge
	goto b3
}
