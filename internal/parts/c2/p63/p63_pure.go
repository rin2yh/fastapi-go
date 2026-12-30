//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p62"
	"unsafe"
)

func Fn385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, gR, b, cg, bA, bB, ch, bC, ci, bD, cj, gS, gT, ck, gU, cl int32
	var gV, cm, bE, cn, gW, co, gX, cp, bF, gY, bf, gZ, g0, g1, bg, cq int32
	var cr, bh, cs, ct, bi, cu, bG, bH, bI, cv, g2, cw, g3, cx, bJ, g4 int32
	var cy, g5, cz, l, n, d, cA, cB, g6, g7, cC, cD, ai, g8, cE, cF int32
	var cG, g9, ha, hb, bj, cH, cI, bk, cJ, cK, cL, hc, ar, bl, hd, he int32
	var e, cM, cN, hf, hg, as, c, cO, cP, hh, hi, hj, hk, cQ, hl, hm int32
	var k, hn, ho, hp, hq, cR, cS, cT, cU, hr, bK, hs, at, cV, cW, ht int32
	var hu, hv, cX, A, hw, hx, bm, au, cY, cZ, c0, c1, hy, c2, bL, hz int32
	var c3, c4, c5, T, av, aw, c6, h, c7, c8, c9, da, db, dc, dd, hA int32
	var hB, de, df, bn, dg, hC, dh, bM, di, dj, ax, hD, hE, hF, hG, bN int32
	var dk, dl, dm, hH, hI, hJ, bo, dn, bO, do, dp, dq, bP, ay, az, dr int32
	var ds, o, dt, du, hK, bQ, U, aA, dv, hL, hM, dw, dx, dy, dz, dA int32
	var aB, aC, dB, dC, dD, dE, V, p, hN, hO, hP, hQ, dF, dG, bR, dH int32
	var dI, dJ, hR, bS, hS, aD, dK, dL, hT, hU, hV, dM, H, hW, hX, bT int32
	var bU, dN, dO, dP, dQ, dR, dS, aE, aj, bp, dT, dU, dV, dW, dX, dY int32
	var dZ, bq, d0, d1, d2, d3, d4, hY, d5, d6, hZ, h0, h1, d7, d8, h2 int32
	var bV, h3, aF, d9, ea, h4, h5, h6, eb, x, bW, br, L, h7, h8, bs int32
	var W, ec, ed, ee, ef, h9, eg, bX, ia, eh, ei, ej, aG, aH, X, ek int32
	var i, el, em, en, eo, ep, eq, er, es, et, ib, ic, eu, ev, bt, ew int32
	var id, ex, bY, ey, ez, aI, ie, ig, ih, ii, bZ, eA, eB, eC, ij, ik int32
	var il, bu, eD, b0, eE, eF, b1, eG, aJ, aK, eH, eI, q, eJ, eK, im int32
	var b2, N, aL, in, io, eL, eM, eN, eO, eP, f, y, ak, ip, iq, eQ int32
	var eR, b3, eS, eT, ir, is, it, iu, eU, aM, b4, eV, eW, iv, eX, eY int32
	var eZ, e0, aN, b5, e1, e2, e3, e4, iw, e5, e6, ix, e7, aO, b6, e8 int32
	var e9, z, fa, fb, fc, fd, fe, ff, fg, g, fh, iy, b7, iz, aP, fi int32
	var fj, iA, iB, iC, fk, I, iD, iE, b8, b9, fl, fm, fn, fo, aQ, al int32
	var fp, fq, fr, B, fs, ft, fu, fv, iF, iG, iH, iI, fw, fx, fy, iJ int32
	var aR, iK, iL, iM, iN, fz, fA, fB, fC, ca, fD, fE, cb, fF, fG, fH int32
	var fI, iO, J, fJ, fK, fL, fM, iP, iQ, iR, iS, j, fN, fO, fP, fQ int32
	var fR, iT, iU, Y, fS, fT, fU, fV, iV, iW, iX, iY, fW, fX, fY, iZ int32
	var cc, i0, aS, fZ, f0, i1, i2, i3, f1, K, i4, i5, cd, ce, f2, f3 int32
	var f4, f5, f6, am, aT, f7, bv, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, C, Z, aa, ab, gj, gk, gl, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, gm, gn, gp, gq, gr, gs, gt, i6, gu, gv, i7, i8 int32
	var i9, ac, ad, ae, af, ag, cf, r, s, t, u, v, w, gw, gx, a5 int32
	var a6, a7, a8, ah, gy, gz, an, ao, ap, aq, gA, gB, D, E, F, G int32
	var O, P, Q, R, S, gC, bw, a9, ba, bb, bc, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, bx, gL, gM, by, gN, gO, bz, gP, gQ, bd int32
	var ja, jb int64
	_, _, _, _, _, _, _, _, _ = g1, g8, hb, hG, hJ, h1, ii, il, i9
	be = 0
	gR = m.G0
	b = gR - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	cg = m.G1
	ja = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jb
	if l3 == be {
		goto K
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto q
	}
	if bA == 0 {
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
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 58075
	g8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a3
	}
	cE = ai + 6718
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	if l2 < 1 {
		goto a5
	}
	cF = 3
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	if l2 < 1 {
		goto a7
	}
	cG = ai + 27538
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG
	g9 = m.G15
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, ai+124398, b)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bj == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bk == 0 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cJ {
		goto s
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = cK
	if cK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
s:
	cL = m.G1
	Fn248(m, cL+58068, 191, cL+3496)
	a = m.M
	bd = 0
i:
	m.G0 = b + 192
	return bd
O:
	if a9 == 0 {
		goto t
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gD {
		goto t
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gE
	if gE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
t:
	if ba == 0 {
		goto u
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gF {
		goto u
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gG
	if gG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
u:
	if bc == 0 {
		goto v
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gH {
		goto v
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gI
	if gI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	gJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gJ {
		goto P
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gK
	if gK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
P:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bx == 0 {
		goto w
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gL {
		goto w
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gM
	if gM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if by == 0 {
		goto x
	}
	gN = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gN {
		goto x
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gO
	if gO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
x:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bz == 0 {
		bd = bb
		goto i
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gP {
		bd = bb
		goto i
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gQ
	if gQ != 0 {
		bd = bb
		goto i
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	bd = bb
	goto i
d:
	gC = m.G1
	Fn248(m, gC+58068, R, gC+3496)
	a = m.M
	bw = O
	a9 = P
	ba = Q
	bb = cB
	bc = S
	goto O
b:
	O = D
	P = E
	Q = F
	R = G
	S = 0
	goto d
a9:
	hc = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[3])))
	bl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cC != 1 {
		goto ba
	}
	if 1073741823 < bl {
		e = ar
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl + 1
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[3])))
	e = he
bb:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
bc:
	cN = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	as = 0
	c = m.Env.PyObject_VectorcallMethod(m, hg, b+160, int32(-2147483646), as)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto Q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if c != 0 {
		goto bd
	}
	O = d
	P = e
	Q = 0
	R = 195
	S = as
	goto d
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+176))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
be:
	cB = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[2])))
	cC = m.Env.PySequence_Contains(m, d, g7)
	a = m.M
	if cB <= cC {
		goto a9
	}
	cD = 0
	D = d
	E = cD
	F = cD
	G = 193
	goto b
K:
	switch l2 + -1 {
	case 0:
		bG = 0
		bH = be
		goto R
	case 1:
		ct = be
		goto S
	case 2:
		goto bf
	default:
		goto a2
	}
q:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bg == 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cq {
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cr
	if cr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto h
L:
	gS = m.G1
	gT = Fn344(m, l3, l1+l2<<2, b+160, b+176, l2, bA, gS+58075)
	a = m.M
	if gT < 0 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ck != 0 {
		bE = ck
		goto bg
	}
	gU = m.G17
	cl = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < cl {
		goto bh
	}
	gV = m.G17
	*(*int32)(unsafe.Add(a, uint32(gV))) = cl + 1
bh:
	cm = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cm
	bE = cm
bg:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cn != 0 {
		bF = cn
		goto bi
	}
	gW = m.G17
	co = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < co {
		goto bj
	}
	gX = m.G17
	*(*int32)(unsafe.Add(a, uint32(gX))) = co + 1
bj:
	cp = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cp
	bF = cp
bi:
	if l2 != 0 {
		l = bE
		n = bF
		goto j
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if gY != 0 {
		l = bE
		n = bF
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf + 58075
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf + 124857
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, bf+124398, b+128)
	a = m.M
	goto q
M:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cj + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bD
	goto L
N:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ci {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ci + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	goto M
a1:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ch {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ch + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bB
	goto N
R:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cv {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cv + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	if bG != 0 {
		bJ = bG
		goto bo
	}
	g2 = m.G17
	cw = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < cw {
		goto bp
	}
	g3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(g3))) = cw + 1
bp:
	cx = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cx
	bJ = cx
bo:
	if bH != 0 {
		l = bJ
		n = bH
		goto j
	}
	g4 = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < cy {
		goto bq
	}
	g5 = m.G17
	*(*int32)(unsafe.Add(a, uint32(g5))) = cy + 1
bq:
	cz = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cz
	l = bJ
	n = cz
	goto j
S:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cu + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bi
	bG = bi
	bH = ct
	goto R
bf:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cs {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cs + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bh
	ct = bh
	goto S
a3:
	cE = ai + 7192
	goto a4
a5:
	cF = 1
	goto a6
a7:
	cG = ai + 124857
	goto a8
k:
	gA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gA {
		D = d
		E = ao
		F = ap
		G = aq
		goto b
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gB
	if gB != 0 {
		D = d
		E = ao
		F = ap
		G = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	D = d
	E = ao
	F = ap
	G = aq
	goto b
l:
	if ah == 0 {
		goto y
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gy {
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	if gz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	if a5 == 0 {
		D = d
		E = a6
		F = a7
		G = a8
		goto b
	}
	an = a5
	ao = a6
	ap = a7
	aq = a8
	goto k
c:
	gw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gw {
		a5 = s
		a6 = t
		a7 = u
		a8 = v
		ah = w
		goto l
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gx
	if gx != 0 {
		a5 = s
		a6 = t
		a7 = u
		a8 = v
		ah = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	a5 = s
	a6 = t
	a7 = u
	a8 = v
	ah = w
	goto l
f:
	cf = 0
	if ac == cf {
		a5 = cf
		a6 = ad
		a7 = ae
		a8 = af
		ah = ag
		goto l
	}
	r = ac
	s = cf
	t = ad
	u = ae
	v = af
	w = ag
	goto c
T:
	gq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gq {
		goto U
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gr
	if gr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	gs = 0
	gt = 197
	i6 = Fn255(m)
	a = m.M
	if i6 != 0 {
		ac = N
		ad = e
		ae = c
		af = gt
		ag = gs
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gp
	gu = m.G1
	if N != 0 {
		goto bt
	}
	gv = 27538
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gu + gv
	i7 = m.G9
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, gu+52812, b+64)
	a = m.M
	ac = N
	ad = e
	ae = c
	af = gt
	ag = gs
	goto f
V:
	O = d
	P = g
	Q = c
	R = 198
	S = as
	goto d
z:
	gm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gm {
		ac = aZ
		ad = a0
		ae = a1
		af = a2
		ag = a4
		goto f
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gn
	if gn != 0 {
		ac = aZ
		ad = a0
		ae = a1
		af = a2
		ag = a4
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ac = aZ
	ad = a0
	ae = a1
	af = a2
	ag = a4
	goto f
g:
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = 0
	goto z
W:
	aU = gl
	aV = g
	aW = c
	aX = 198
	aY = B
	goto g
X:
	O = Y
	P = g
	Q = c
	R = gk
	S = j
	goto d
A:
	gk = 202
	goto X
e:
	gj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gj {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gj + 1
bv:
	bw = C
	a9 = Z
	ba = aa
	bb = C
	bc = ab
	goto O
Y:
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	C = gf
	Z = gg
	aa = gh
	ab = gi
	goto e
Z:
	if d7 != 0 {
		goto bw
	}
	g = e
B:
	fh = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[4])))
	b7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[8])))
	iz = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iy, b7, iz)
	a = m.M
	if aP == 0 {
		goto bx
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fi {
		I = aP
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fi + 1
	I = aP
aa:
	iD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iE = m.G12
	if iD == iE {
		goto by
	}
	aQ = I
	al = 0
	fp = b + 164
	fq = -2147483648
bz:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	B = Fn252(m, aQ, fp, fq)
	a = m.M
	if al == fr {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fu {
		goto ab
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv
	if fv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	if B != 0 {
		goto bA
	}
	O = d
	P = g
	Q = c
	R = 198
	S = 0
	goto d
ba:
	if 1073741823 < bl {
		k = ar
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl + 1
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[3])))
	k = hm
bB:
	hn = m.G18
	if l == hn {
		goto ac
	}
	ho = m.G17
	if l == ho {
		goto ac
	}
	hp = m.G5
	if l != hp {
		goto bC
	}
ac:
	hq = m.G18
	cT = base.B2i32(l == hq)
bD:
	if cT != 0 {
		goto bE
	}
	V = d
	p = k
bF:
	hN = m.G18
	if p == hN {
		goto ad
	}
	hO = m.G17
	if p == hO {
		goto ad
	}
	hP = m.G5
	if p != hP {
		goto bG
	}
ad:
	hQ = m.G18
	dH = base.B2i32(p == hQ)
bH:
	if dH != 0 {
		goto bI
	}
	dI = 0
	C = V
	Z = p
	aa = dI
	ab = dI
	goto e
bd:
	hh = m.G18
	if l == hh {
		goto ae
	}
	hi = m.G17
	if l == hi {
		goto ae
	}
	hj = m.G5
	if l != hj {
		goto bJ
	}
ae:
	hk = m.G18
	d7 = base.B2i32(l == hk)
	goto Z
bJ:
	cQ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cQ {
		d7 = cQ
		goto Z
	}
	D = d
	E = e
	F = c
	G = 196
	goto b
bC:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cR <= cS {
		cT = cS
		goto bD
	}
	D = d
	E = k
	F = cR
	G = 205
	goto b
D:
	D = d
	E = k
	F = 0
	G = 206
	goto b
af:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d3 {
		goto ag
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d4
	if d4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	hY = Fn255(m)
	a = m.M
	if hY != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d2
	d5 = m.G1
	if U != 0 {
		goto bL
	}
	d6 = 27538
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d5 + d6
	hZ = m.G9
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, d5+52812, b+112)
	a = m.M
bK:
	ac = U
	ad = k
	ae = 0
	af = 206
	ag = 0
	goto f
ah:
	D = V
	E = p
	F = d0
	G = d1
	goto b
bN:
	bR = 0
	r = A
	s = bR
	t = k
	u = bR
	v = 206
	w = bR
	goto c
bO:
	aU = bm
	aV = k
	aW = 0
	aX = 206
	aY = au
	goto g
bE:
	cU = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[4])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[5])))
	hs = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bK, hs)
	a = m.M
	if at == 0 {
		goto bP
	}
	cV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cV {
		A = at
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cV + 1
	A = at
ai:
	hw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hx = m.G12
	if hw != hx {
		goto bQ
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	au = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cY {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cY + 1
bR:
	cZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cZ + 1
bS:
	c0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = au
	hy = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[6])))
	if c2 == 0 {
		goto bO
	}
	c4 = b + 160
	c5 = 2
	T = c2
	av = bm
	aw = au
bT:
	c6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c6 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c6 + 1
bU:
	h = m.Env.PyObject_Vectorcall(m, av, c4, c5, T)
	a = m.M
	if aw == 0 {
		goto E
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = da
	if da != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	db = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < db {
		goto al
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dc
	if dc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
al:
	if h == 0 {
		goto D
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hA = m.G13
	if dd == hA {
		goto bV
	}
	hB = m.G14
	if dd != hB {
		goto bW
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if de != 2 {
		ax = de
		goto am
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dg {
		dh = df
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dg + 1
	hC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dh = hC
bX:
	bM = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bM)))
	if di <= 1073741823 {
		dp = bn
		dq = di
		bP = bM
		goto an
	}
	ay = bn
	az = bM
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dr {
		aB = ay
		aC = az
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ds
	if ds == 0 {
		dy = ay
		dz = h
		dA = az
		goto ap
	}
	aB = ay
	aC = az
m:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto aq
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto ar
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dE
	if dE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	V = aB
	p = aC
	goto bF
bP:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bY
	}
	ht = m.G22
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cW, hu)
	a = m.M
	if hv == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	cX = Fn268(m, bK)
	a = m.M
	if cX == 0 {
		goto D
	}
	A = cX
	goto ai
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	hz = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[6])))
	if c3 == bL {
		goto bN
	}
	c4 = b + 164
	c5 = -2147483647
	T = c3
	av = A
	aw = bL
	goto bT
ap:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	aB = dy
	aC = dA
	goto m
bZ:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto as
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	hK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hK)+112))
	U = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if U != 0 {
		goto b0
	}
	d2 = 0
	goto af
at:
	an = h
	ao = k
	ap = 0
	aq = 206
	goto k
bW:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o != 0 {
		goto bZ
	}
	goto at
an:
	*(*int32)(unsafe.Add(a, uint32(bP))) = dq + 1
	ay = dp
	az = bP
	goto ao
b1:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dn {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dn + 1
b2:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	do = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= do {
		ay = bo
		az = bO
		goto ao
	}
	dp = bo
	dq = do
	bP = bO
	goto an
am:
	if ax < 3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	hD = m.G1
	hE = m.G9
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, hD+124482, b+80)
	a = m.M
	goto at
bV:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dj == 2 {
		goto b1
	}
	ax = dj
	goto am
b3:
	bN = 0
	dk = 206
	if ax < bN {
		an = h
		ao = k
		ap = bN
		aq = dk
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	dl = m.G1
	if ax == 1 {
		goto b4
	}
	dm = 27538
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl + dm
	hH = m.G9
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, dl+52812, b+96)
	a = m.M
	an = h
	ao = k
	ap = bN
	aq = dk
	goto k
b4:
	dm = 124857
	goto b5
b0:
	aA = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aA == 0 {
		d2 = 1
		goto af
	}
	dv = 0
	hL = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hM = Fn256(m, hL, 2)
	a = m.M
	if !(dv <= hM) {
		aZ = U
		a0 = k
		a1 = dv
		a2 = 206
		a3 = o
		a4 = aA
		goto z
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		aB = U
		aC = aA
		goto m
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		aB = U
		aC = aA
		goto m
	}
	dy = U
	dz = o
	dA = aA
	goto ap
bG:
	dF = 0
	dG = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dF <= dG {
		dH = dG
		goto bH
	}
	d0 = dF
	d1 = 207
	goto ah
bI:
	dJ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[4])))
	bS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[9])))
	hS = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bS, hS)
	a = m.M
	if aD == 0 {
		goto b6
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dK {
		H = aD
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1
	H = aD
au:
	hW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hX = m.G12
	if hW == hX {
		goto b7
	}
	dR = b + 164
	dS = -2147483646
	aE = H
	aj = 0
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	bp = Fn252(m, aE, dR, dS)
	a = m.M
	if aj == 0 {
		goto F
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dT {
		goto F
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto av
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dW
	if dW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	if bp == 0 {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(V)))
	if dX <= 1073741823 {
		goto b9
	}
	dY = 0
	C = bp
	Z = p
	aa = dY
	ab = dY
	goto e
G:
	d0 = 0
	d1 = 208
	goto ah
b6:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto ca
	}
	hT = m.G22
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dL, hU)
	a = m.M
	if hV == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	dM = Fn268(m, bS)
	a = m.M
	if dM == 0 {
		goto G
	}
	H = dM
	goto au
b7:
	bT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dN {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dN + 1
cb:
	dO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dO {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dO + 1
cc:
	dP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dP {
		goto aw
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ
	if dQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	dR = b + 160
	dS = 3
	aE = bT
	aj = bU
	goto b8
b9:
	dZ = dX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	bq = 0
	if dZ != 0 {
		C = bp
		Z = p
		aa = bq
		ab = bq
		goto e
	}
	ge = V
	gf = bp
	gg = p
	gh = bq
	gi = bq
	goto Y
bL:
	d6 = 124857
	goto bM
bw:
	d8 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[4])))
	bV = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[5])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bV, h3)
	a = m.M
	if aF == 0 {
		goto cd
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		x = aF
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = d9 + 1
	x = aF
ax:
	bW = 197
	br = 0
	L = Fn376(m, c, br, br)
	a = m.M
	if L != 0 {
		goto ce
	}
	r = x
	s = br
	t = e
	u = c
	v = bW
	w = 0
	goto c
cd:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto ay
	}
	h4 = m.G22
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, ea, h5)
	a = m.M
	if h6 != 0 {
		goto cf
	}
	O = d
	P = e
	Q = c
	R = 197
	S = as
	goto d
ay:
	eb = Fn268(m, bV)
	a = m.M
	if eb != 0 {
		x = eb
		goto ax
	}
	O = d
	P = e
	Q = c
	R = 197
	S = as
	goto d
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
ce:
	h7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h8 = m.G12
	if h7 != h8 {
		goto cg
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)+8))
	W = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ec + 1
ch:
	ed = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ed {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ed + 1
ci:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto az
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = W
	h9 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[6])))
	if eg == 0 {
		goto cj
	}
	ei = b + 160
	ej = 2
	aG = bs
	aH = W
	X = eg
ck:
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ek {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ek + 1
cl:
	i = m.Env.PyObject_Vectorcall(m, aG, ei, ej, X)
	a = m.M
	if aH == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
H:
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aC:
	if i != 0 {
		goto cm
	}
	D = d
	E = e
	F = c
	G = 197
	goto b
n:
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto aD
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ff {
		g = y
		goto B
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fg
	if fg != 0 {
		g = y
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = y
	goto B
cn:
	r = x
	s = 0
	t = e
	u = c
	v = bW
	w = L
	goto c
cj:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto aE
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aE:
	r = bs
	s = br
	t = e
	u = c
	v = bW
	w = L
	goto c
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	ia = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[6])))
	if eh == bX {
		goto cn
	}
	ei = b + 164
	ej = -2147483647
	aG = x
	aH = bX
	X = eh
	goto ck
cm:
	et = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ib = m.G13
	if et == ib {
		goto co
	}
	ic = m.G14
	if et != ic {
		goto cp
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eu != 2 {
		aI = eu
		goto aF
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ew {
		ex = ev
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ew + 1
	id = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ex = id
cq:
	bY = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(bY)))
	if ey <= 1073741823 {
		eF = bt
		b1 = bY
		eG = ey
		goto aG
	}
	aJ = bt
	aK = bY
aH:
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eH {
		f = aJ
		y = aK
		goto o
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eI
	if eI == 0 {
		eN = aJ
		eO = aK
		eP = i
		goto aI
	}
	f = aJ
	y = aK
o:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ip = m.G14
	if ak != ip {
		goto cr
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iq == 0 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ + 1
cs:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = f
	eS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eS {
		goto n
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = eT
	if eT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto n
aI:
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
	f = eN
	y = eO
	goto o
ct:
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eJ {
		goto aJ
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	if eK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aJ:
	im = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(im)+112))
	N = m.T0[b2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if N != 0 {
		goto cu
	}
	gp = 0
	goto T
aK:
	aU = 0
	aV = e
	aW = c
	aX = 197
	aY = i
	goto g
cp:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto ct
	}
	goto aK
aG:
	*(*int32)(unsafe.Add(a, uint32(b1))) = eG + 1
	aJ = eF
	aK = b1
	goto aH
cv:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eD {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eD + 1
cw:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= eE {
		aJ = bu
		aK = b0
		goto aH
	}
	eF = bu
	b1 = b0
	eG = eE
	goto aG
aF:
	if aI < 3 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ie = m.G1
	ig = m.G9
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, ie+124482, b+32)
	a = m.M
	goto aK
co:
	ez = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ez == 2 {
		goto cv
	}
	aI = ez
	goto aF
cx:
	bZ = 0
	eA = 197
	if aI < bZ {
		aU = bZ
		aV = e
		aW = c
		aX = eA
		aY = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	eB = m.G1
	if aI == 1 {
		goto cy
	}
	eC = 27538
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB + eC
	ij = m.G9
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, eB+52812, b+48)
	a = m.M
	aU = bZ
	aV = e
	aW = c
	aX = eA
	aY = i
	goto g
cy:
	eC = 124857
	goto cz
cu:
	aL = m.T0[b2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aL == 0 {
		gp = 1
		goto T
	}
	in = m.T0[b2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	io = Fn256(m, in, 2)
	a = m.M
	if !(0 <= io) {
		r = N
		s = aL
		t = e
		u = c
		v = 197
		w = q
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		f = N
		y = aL
		goto o
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		f = N
		y = aL
		goto o
	}
	eN = N
	eO = aL
	eP = q
	goto aI
a:
	fa = 0
	if fa <= z {
		goto n
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = fa
	goto c
p:
	e7 = 0
	aO = m.Env.PyLong_FromSsize_t(m, e7)
	a = m.M
	if aO != 0 {
		goto cA
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = e7
	goto c
cr:
	ir = m.G16
	if ak != ir {
		goto cB
	}
	is = m.G16
	it = *(*int32)(unsafe.Add(a, uint32(is)+56))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+8))
	eU = 0
	aM = m.Env.PyLong_FromSsize_t(m, eU)
	a = m.M
	if aM != 0 {
		goto cC
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = eU
	goto c
cB:
	iv = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	eX = iv & 96
	if eX == 32 {
		goto I
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if eY == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	if eZ == 0 {
		goto I
	}
	e0 = 0
	aN = m.Env.PyLong_FromSsize_t(m, e0)
	a = m.M
	if aN != 0 {
		goto cD
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = e0
	goto c
cC:
	b4 = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, f)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eV {
		z = b4
		goto a
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eW
	if eW != 0 {
		z = b4
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	z = b4
	goto a
I:
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if e3 == 0 {
		goto aL
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+20))
	if e4 == 0 {
		goto aL
	}
	iw = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, c, 0, f)
	a = m.M
	z = iw
	goto a
cD:
	b5 = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, f)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e1 {
		z = b5
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e2
	if e2 != 0 {
		z = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	z = b5
	goto a
aL:
	if eX != 32 {
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if e5 == 0 {
		goto p
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	if e6 == 0 {
		goto p
	}
	ix = Fn386(m, c, e6, 0, f)
	a = m.M
	z = ix
	goto a
cA:
	b6 = m.Env.PyObject_SetItem(m, c, aO, f)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e8 {
		z = b6
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e9
	if e9 != 0 {
		z = b6
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	z = b6
	goto a
bx:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cE
	}
	iA = m.G22
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, fj, iB)
	a = m.M
	if iC == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fk = Fn268(m, b7)
	a = m.M
	if fk == 0 {
		goto V
	}
	I = fk
	goto aa
by:
	b8 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fl {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fl + 1
cF:
	fm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fm {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fm + 1
cG:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto aM
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	aQ = b8
	al = b9
	fp = b + 160
	fq = 1
	goto bz
bA:
	iF = m.G18
	if n == iF {
		goto aN
	}
	iG = m.G17
	if n == iG {
		goto aN
	}
	iH = m.G5
	if n != iH {
		goto cH
	}
aN:
	iI = m.G18
	fy = base.B2i32(n == iI)
cI:
	if fy == 0 {
		goto aO
	}
	iJ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[10])))
	iK = m.G18
	if aR == iK {
		goto aP
	}
	iL = m.G17
	if aR == iL {
		goto aP
	}
	iM = m.G5
	if aR != iM {
		goto cJ
	}
aP:
	iN = m.G18
	fB = base.B2i32(aR == iN)
cK:
	if fB == 0 {
		goto aO
	}
	fC = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[10])))
	fD = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741824 <= fD {
		J = ca
		goto aQ
	}
	fG = ca
	fH = fC + 945112
	fI = fD
cL:
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 1
	iO = *(*int32)(unsafe.Add(a, uint32(fH)))
	J = iO
aQ:
	fJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+52))
	fL = *(*int32)(unsafe.Add(a, uint32(fJ)+56))
	if fL == 0 {
		goto aR
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if fM == 0 {
		goto aR
	}
	iP = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, B, J)
	a = m.M
	j = iP
aS:
	if j != 0 {
		goto cM
	}
	aZ = J
	a0 = g
	a1 = c
	a2 = 198
	a3 = B
	a4 = 0
	goto z
cH:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if fx < fw {
		gl = fw
		goto W
	}
	fy = fx
	goto cI
aO:
	fE = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[11])))
	fF = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fF {
		J = cb
		goto aQ
	}
	fG = cb
	fH = fE + 943400
	fI = fF
	goto cL
cJ:
	fz = 0
	fA = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if fA < fz {
		gl = fz
		goto W
	}
	fB = fA
	goto cK
aR:
	if fK == 0 {
		goto cN
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	if iQ != 0 {
		iR = Fn374(m, B, J)
		a = m.M
		j = iR
		goto aS
	}
cN:
	iS = Fn375(m, B, J)
	a = m.M
	j = iS
	goto aS
cM:
	fN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fN {
		goto aT
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fO
	if fO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fP {
		goto aU
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ
	if fQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	fR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fR {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fR + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	Y = m.Env.PyObject_VectorcallMethod(m, iU, b+160, int32(-2147483646), int32(0))
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fS {
		goto aV
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fT
	if fT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aV:
	if Y == 0 {
		O = d
		P = g
		Q = c
		R = 200
		S = j
		goto d
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fU {
		goto aW
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fV
	if fV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	iV = m.G18
	if g == iV {
		goto aX
	}
	iW = m.G17
	if g == iW {
		goto aX
	}
	iX = m.G5
	if g != iX {
		goto cP
	}
aX:
	iY = m.G18
	fX = base.B2i32(g == iY)
cQ:
	if fX != 0 {
		goto cR
	}
	C = Y
	Z = g
	aa = c
	ab = j
	goto e
cP:
	fW = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= fW {
		fX = fW
		goto cQ
	}
	gk = 201
	goto X
cR:
	fY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[4])))
	cc = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[9])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, cc, i0)
	a = m.M
	if aS == 0 {
		goto cS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fZ {
		K = aS
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fZ + 1
	K = aS
aY:
	i4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i5 = m.G12
	if i4 == i5 {
		goto cT
	}
	f6 = b + 164
	am = 0
	aT = K
	f7 = -2147483646
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	bv = Fn252(m, aT, f6, f7)
	a = m.M
	if am == 0 {
		goto J
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f8 {
		goto J
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f9
	if f9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	ga = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ga {
		goto aZ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gb
	if gb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aZ:
	if bv == 0 {
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gc {
		C = bv
		Z = g
		aa = c
		ab = j
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gd
	if gd != 0 {
		C = bv
		Z = g
		aa = c
		ab = j
		goto e
	}
	ge = Y
	gf = bv
	gg = g
	gh = c
	gi = j
	goto Y
cS:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto cV
	}
	i1 = m.G22
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, f0, i2)
	a = m.M
	if i3 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	f1 = Fn268(m, cc)
	a = m.M
	if f1 == 0 {
		goto A
	}
	K = f1
	goto aY
cT:
	cd = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < f2 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = f2 + 1
cW:
	f3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < f3 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = f3 + 1
cX:
	f4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f4 {
		goto a0
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f5
	if f5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	f6 = b + 160
	am = ce
	aT = cd
	f7 = 3
	goto cU
bt:
	gv = 124857
	goto bu
}
func Fn486(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, f4, b, a2, aq, a3, bM, a4, bN, a5, bO, a6, bP, f5, f6, a7 int32
	var bQ, a8, a9, ba, bR, bS, bT, bb, bc, f7, bU, bV, f8, f9, bd, bW int32
	var be, bX, ga, bY, gb, gc, bZ, gd, ar, b0, as, b1, ge, at, b2, au int32
	var b3, gf, b4, gg, b5, av, b6, bf, bg, b7, gh, b8, b9, bh, D, E int32
	var gi, gj, gk, gl, ca, aw, cb, cc, ax, cd, bi, bj, bk, ce, bl, cf int32
	var gm, ay, cg, ch, gn, az, ci, cj, gp, ck, gq, cl, O, P, Q, cm int32
	var j, bm, gr, cn, gs, co, gt, R, gu, cp, cq, gv, gw, gx, gy, n int32
	var gz, cr, cs, v, gA, ct, cu, cv, c, gB, cw, cx, w, cy, cz, cA int32
	var aA, gC, x, cB, gD, aB, bn, cC, cD, cE, cF, S, cG, cH, F, bo int32
	var T, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, U, gE, bp, y, gF int32
	var cS, bq, cT, br, cU, gG, aC, e, f, gH, cV, gI, cW, gJ, gK, k int32
	var gL, gM, gN, gO, cX, cY, gP, gQ, bs, cZ, c0, gR, gS, c1, c2, c3 int32
	var c4, c5, gT, c6, gU, c7, gV, gW, o, bt, bu, gX, c8, gY, c9, gZ int32
	var g0, g, da, db, dc, dd, g1, bv, g2, V, de, df, g3, g4, g5, dg int32
	var p, g6, g7, bw, bx, dh, di, dj, dk, z, dl, G, dm, g8, A, dn int32
	var d, do, dp, dq, dr, ds, dt, du, dv, dw, g9, ha, hb, hc, hd, he int32
	var hf, hg, W, dx, dy, dz, dA, by, hh, bz, dB, dC, X, hi, hj, hk int32
	var aD, bA, dD, dE, dF, dG, Y, dH, dI, dJ, hl, aE, dK, dL, bB, dM int32
	var dN, dO, dP, dQ, dR, hm, bC, hn, Z, dS, dT, ho, hp, hq, dU, bD int32
	var dV, t, hr, hs, aF, bE, dW, dX, dY, dZ, B, d0, aa, d1, ht, u int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, hu, ec, h, hv, ed, hw int32
	var hx, i, hy, hz, ee, aG, ef, hA, eg, hB, hC, hD, bF, aH, eh, ei int32
	var ej, ek, el, H, ab, em, aI, en, eo, ep, eq, er, es, hE, et, hF int32
	var eu, hG, hH, hI, ev, hJ, hK, hL, hM, I, ew, ex, ey, ez, eA, bG int32
	var eB, eC, eD, eE, ac, ad, bH, ae, af, ag, ah, ai, eF, aj, ak, al int32
	var eG, eH, aJ, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bI, bJ, C, am int32
	var eR, aK, eS, eT, eU, eV, eW, aL, eX, eY, eZ, J, K, L, N, hN int32
	var e0, hO, hP, hQ, e1, hR, hS, hT, hU, l, e2, e3, e4, e5, hV, hW int32
	var hX, hY, hZ, bK, e6, e7, h0, bL, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, aM, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, aN, fs, ft int32
	var fu, fv, fw, fx, q, aO, fy, fz, fA, aP, fB, fC, aQ, fD, fE, fF int32
	var r, s, fG, fH, aR, fI, fJ, aS, fK, fL, aT, fM, fN, aU, fO, fP int32
	var aV, fQ, fR, an, aW, h1, h2, h3, aX, fS, fT, aY, fU, fV, aZ, fW int32
	var fX, a0, fY, fZ, a1, f0, f1, f2, ao int32
	var f3, h4, h5, h6 int64
	_, _, _ = gu, gx, h3
	ap = 0
	f4 = m.G0
	b = f4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f3
	a2 = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == ap {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 40453
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27538
	gu = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aU
	}
	cp = R + 6718
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	if l2 < 2 {
		goto aW
	}
	cq = 4
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	gv = m.G15
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, R+124398, b)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aY == 0 {
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fU {
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fV
	if fV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fW {
		goto m
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fX
	if fX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto n
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fY {
		goto n
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ
	if fZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 == 0 {
		goto o
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	f2 = m.G1
	Fn1486(m, f2+40299, 591, f2+4243)
	a = m.M
	ao = 0
i:
	m.G0 = b + 128
	return ao
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 40453
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 27538
	h1 = m.G15
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, aW+124398, b+32)
	a = m.M
	goto g
aY:
	an = E + 2
	goto b
aZ:
	an = E + 3
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto a0
	}
	fA = 0
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == 0 {
		goto p
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fB {
		goto p
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC
	if fC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	fF = m.G1
	Fn1486(m, fF+40299, 600, fF+4243)
	a = m.M
	r = fA
	s = 0
c:
	if r == 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fG {
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fH
	if fH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV == 0 {
		ao = s
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fQ {
		ao = s
		goto i
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fR
	if fR != 0 {
		ao = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ao = s
	goto i
a2:
	gy = m.Env.PyObject_GetAttr(m, j, cn)
	a = m.M
	n = gy
	goto ab
j:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	gr = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[16])))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if co == bm {
		goto a2
	}
	gt = m.T0[co].(func(*base.Module, int32, int32) int32)(m, j, cn)
	a = m.M
	n = gt
	goto ab
W:
	switch l2 + -2 {
	case 0:
		bi = ap
		bj = 0
		goto ac
	case 1:
		cc = ap
		goto ad
	case 2:
		goto a3
	default:
		goto aT
	}
X:
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+87)))
	if f6&4 == 0 {
		goto a4
	}
	a7 = l2 << 2
	bQ = l1 + a7
	a8 = b + 64 + a7
	a9 = 0
a5:
	ba = a9 << 2
	bR = *(*int32)(unsafe.Add(a, uint32(l3+16+ba)))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bS == 0 {
		goto a6
	}
	bT = bS
	bb = a8 + 4
	bc = b + 96 + a7
a7:
	f7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if f7 == bR {
		goto a8
	}
	bU = 4
	bV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bV != 0 {
		bT = bV
		bb = bb + bU
		bc = bc + bU
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f8 = m.G1
	f9 = Fn1533(m, bR, b+64, a8, b+124, f8+40453)
	a = m.M
	switch f9 + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto a9
	}
ae:
	bY = a9 + 1
	if bY != aq {
		a9 = bY
		goto a5
	}
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bZ != 0 {
		as = bZ
		goto bb
	}
	gd = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[17])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = ar
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 != 0 {
		au = b1
		goto bd
	}
	ge = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[17])))
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = at
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 != 0 {
		av = b3
		goto bf
	}
	gf = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < b4 {
		goto bg
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = b4 + 1
bg:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	av = b5
bf:
	if 1 < l2 {
		O = au
		P = as
		Q = av
		goto j
	}
	b6 = (2 - l2) & 3
	if b6 == 0 {
		bh = l2
		goto bh
	}
	bf = b + 96 + l2<<2
	bg = l2
	b7 = b6
bi:
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gh == 0 {
		an = bg
		goto b
	}
	b8 = bg + 1
	b9 = b7 + -1
	if b9 != 0 {
		bf = bf + 4
		bg = b8
		b7 = b9
		goto bi
	}
	bh = b8
bh:
	if uint32(l2+1) < 3 {
		O = au
		P = as
		Q = av
		goto j
	}
	D = b + 96 + bh<<2
	E = bh
bj:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if gi == 0 {
		an = E
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if gj != 0 {
		goto bk
	}
	an = E + 1
	goto b
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	goto X
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto Y
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	goto Z
aS:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto aa
a4:
	gb = m.G1
	gc = Fn1534(m, l3, b+64, b+96, l2, aq, gb+40453, 1)
	a = m.M
	if gc < 0 {
		goto g
	}
	goto ba
a9:
	be = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bX + 1
bp:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+ga<<2))) = be
	goto ae
a8:
	bd = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	goto ae
bk:
	gk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if gk == 0 {
		goto aY
	}
	gl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if gl == 0 {
		goto aZ
	}
	ca = E + 4
	if ca != 2 {
		D = D + 16
		E = ca
		goto bj
	}
	O = au
	P = as
	Q = av
	goto j
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ce {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ce + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	if bj != 0 {
		ch = bj
		goto bt
	}
	gm = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[17])))
	cg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	ch = ay
bt:
	if bi != 0 {
		cj = bi
		goto bv
	}
	gn = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[17])))
	ci = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ci {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ci + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	cj = az
bv:
	gp = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ck {
		goto bx
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = ck + 1
bx:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	O = cj
	P = ch
	Q = cl
	goto j
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	bi = cc
	bj = ax
	goto ac
a3:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cb + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	cc = aw
	goto ad
aU:
	cp = R + 7192
	goto aV
aW:
	cq = 2
	goto aX
a0:
	gz = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[18])))
	v = m.Env.X_PyType_Lookup(m, cr, cs)
	a = m.M
	if v == 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gA)+136))
	if ct != 0 {
		goto bB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		c = v
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
	c = v
af:
	gB = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[19])))
	w = m.Env.X_PyType_Lookup(m, cw, cx)
	a = m.M
	if w == 0 {
		goto bC
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+136))
	if cz != 0 {
		goto bD
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cA + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	x = w
	cB = cy
bF:
	gD = m.G12
	if cB == gD {
		goto bG
	}
	S = x
	cG = b + 68
	cH = -2147483648
	F = 0
bH:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	T = Fn1478(m, S, cG, cH, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if F == bo {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	if T == cM {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	cR = b + 64 | 4
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bp = gE
bI:
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	if y == 0 {
		goto bJ
	}
	gF = m.G5
	if y != gF {
		goto bK
	}
bJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cS != 0 {
		bp = cS
		goto bI
	}
	bq = 0
	aC = bq
	e = bq
	f = bq
bL:
	gH = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[20])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cW == 0 {
		goto bM
	}
	gJ = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, j, cV)
	a = m.M
	k = gJ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto bO
	}
	bI = 0
	bJ = 601
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	C = bI
	am = 0
	eR = bJ
bP:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto y
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eU
	if am == eU {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	eZ = m.G1
	Fn1486(m, eZ+40299, eR, eZ+4243)
	a = m.M
	Fn1541(m, U, b+124, b+116, b+120)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(hN)+64))
	if e0 != 0 {
		goto bQ
	}
	hO = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	l = hO
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	if l == 0 {
		goto B
	}
	hV = m.G18
	if l == hV {
		goto an
	}
	hW = m.G17
	if l == hW {
		goto an
	}
	hX = m.G5
	if l != hX {
		goto bR
	}
an:
	hY = m.G18
	bK = base.B2i32(l == hY)
bS:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e6 {
		goto ao
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if bK < 0 {
		goto B
	}
	if bK != 0 {
		goto bT
	}
	h0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1542(m, h0, J, K, L)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
B:
	fr = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = aC
	if aN == 0 {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	if e == 0 {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto D
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if f == 0 {
		q = C
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		q = C
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fy {
		goto E
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fz
	if fz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
E:
	fA = q
	goto a1
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		goto F
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eJ
	if eJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	if ak == eK {
		goto G
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto G
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eN {
		goto H
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO
	if eO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eP {
		goto I
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eQ
	if eQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	C = eG
	am = eF
	eR = eH
	goto bP
d:
	eF = ae
	aj = af
	ak = ag
	al = ah
	eG = 0
	eH = ai
	goto ap
e:
	bH = 0
	ae = bH
	af = bH
	ag = bH
	ah = ac
	ai = ad
	goto d
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto ar
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	if c1 == c4 {
		goto bU
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	gT = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[20])))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if c7 == c5 {
		goto bV
	}
	gV = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, j, c6)
	a = m.M
	o = gV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	bt = 0
	bu = 602
	if o == bt {
		ac = bt
		ad = bu
		goto e
	}
	gX = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[21])))
	gY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c9 == 0 {
		goto bX
	}
	gZ = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, o, c8)
	a = m.M
	g = gZ
bY:
	if g == 0 {
		ac = bt
		ad = bu
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	dd = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[22])))
	bv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[23])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bv, g2)
	a = m.M
	if V == dc {
		goto bZ
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		p = V
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
	p = V
at:
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G12
	if g6 == g7 {
		goto b0
	}
	z = 0
	dl = -2147483648
	G = p
	dm = b + 68
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[24])))
	if A == 0 {
		dv = z
		dw = G
		goto b2
	}
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dn + 1
b3:
	d = m.Env.PyObject_Vectorcall(m, G, dm, dl, A)
	a = m.M
	if z == 0 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	if d != 0 {
		goto b4
	}
	du = 0
	dv = du
	dw = du
b2:
	ae = g
	af = dv
	ag = 0
	ah = dw
	ai = 606
	goto d
aw:
	q = 0
	goto a
bA:
	gR = m.G4
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetObject(m, gS, cs)
	a = m.M
	goto aw
bB:
	cv = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cr)
	a = m.M
	if cv == 0 {
		goto aw
	}
	c = cv
	goto af
x:
	bs = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		q = bs
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		q = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bs
	goto a
bC:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto x
bD:
	aA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		goto x
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	x = aA
	cB = gC
	goto bF
bG:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
b5:
	cD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cD + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto ax
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	S = aB
	cG = b + 64
	cH = 1
	F = bn
	goto bH
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cT + 1
b7:
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
b8:
	gG = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aC = y
	e = br
	f = gG
	goto bL
bM:
	gK = m.Env.PyObject_GetAttr(m, j, cV)
	a = m.M
	k = gK
	goto bN
bO:
	gL = m.G18
	if k == gL {
		goto ay
	}
	gM = m.G17
	if k == gM {
		goto ay
	}
	gN = m.G5
	if k != gN {
		goto b9
	}
ay:
	gO = m.G18
	c1 = base.B2i32(k == gO)
	goto aq
b9:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cX <= cY {
		c1 = cY
		goto aq
	}
	ac = cX
	ad = 601
	goto e
az:
	eE = 0
	ae = eB
	af = eE
	ag = eE
	ah = eC
	ai = eD
	goto d
aA:
	eB = g
	eC = 0
	eD = 606
	goto az
aB:
	bG = 0
	eF = bG
	aj = bG
	ak = bG
	al = eA
	eG = h
	eH = 609
	goto ap
K:
	em = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aC
	if aI == 0 {
		goto L
	}
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	hE = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[25])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	if eu != 0 {
		goto ca
	}
	hG = m.Env.PyObject_Call(m, c, et, int32(0))
	a = m.M
	I = hG
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if I != 0 {
		goto cb
	}
	q = H
	goto a
aE:
	hr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hs = m.G12
	if hr == hs {
		goto cc
	}
	B = 0
	d0 = cR
	aa = t
	d1 = -2147483645
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	ht = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if u == 0 {
		eb = B
		goto ce
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d2 + 1
cf:
	d3 = m.Env.PyObject_Vectorcall(m, aa, d0, d1, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if B == 0 {
		goto O
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto aG
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if d3 != 0 {
		goto cg
	}
	eb = d8
ce:
	eB = eb
	eC = 0
	eD = 608
	goto az
ch:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dV
	H = dV
	ab = dQ
	goto K
bU:
	dR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[22])))
	bC = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[26])))
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bC, hn)
	a = m.M
	if Z == 0 {
		goto ci
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	t = Z
	goto aE
bV:
	gW = m.Env.PyObject_GetAttr(m, j, c6)
	a = m.M
	o = gW
	goto bW
bX:
	g0 = m.Env.PyObject_GetAttr(m, o, c8)
	a = m.M
	g = g0
	goto bY
bZ:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto ck
	}
	g3 = m.G22
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, df, g4)
	a = m.M
	if g5 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	dg = Fn1488(m, bv)
	a = m.M
	if dg == 0 {
		goto aA
	}
	p = dg
	goto at
b0:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dh + 1
cl:
	di = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < di {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = di + 1
cm:
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	z = bx
	dl = 1
	G = bw
	dm = b + 64
	goto b1
b4:
	g9 = m.G5
	if d != g9 {
		goto cn
	}
	ha = m.G1
	hb = m.G15
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+62359)
	a = m.M
	hd = m.G5
	dx = hd
co:
	dy = 0
	ae = g
	af = dy
	ag = dx
	ah = dy
	ai = 606
	goto d
f:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hj = m.G12
	if hi == hj {
		goto cp
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = g
	dH = -2147483645
	dI = hk
	dJ = cR
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	hl = m.Env.PyObject_VectorcallDict(m, Y, dJ, dH, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hl
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aE == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dM {
		goto aI
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
	if dN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dO {
		goto aJ
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dP
	if dP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dQ != 0 {
		goto ch
	}
	bI = 0
	bJ = 602
	goto aj
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	hh = m.G16
	bz = Fn1478(m, hh, b+68, -2147483647, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	if bz != 0 {
		goto cs
	}
	ae = g
	af = 0
	ag = d
	ah = by
	ai = bu
	goto d
ct:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if dz <= 1073741823 {
		goto cu
	}
	X = W
	goto f
cn:
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hf = m.G16
	if he != hf {
		goto cr
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if hg == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
		X = d
		goto f
	}
	W = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	if W != 0 {
		goto ct
	}
	dx = d
	goto co
cu:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		X = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = W
	goto f
cs:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto aK
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	X = bz
	goto f
cp:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD + 1
cv:
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dE + 1
cw:
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	Y = bA
	dH = 4
	dI = aD
	dJ = b + 64
	goto cq
ci:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aM
	}
	ho = m.G22
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dT, hp)
	a = m.M
	if hq != 0 {
		goto cx
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	ac = dU
	ad = 608
	goto e
aM:
	bD = Fn1488(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	if bD != 0 {
		t = bD
		goto aE
	}
	ac = 0
	ad = 608
	goto e
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cc:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dW {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dW + 1
cy:
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	B = bE
	d0 = b + 64
	aa = aF
	d1 = 4
	goto cd
cg:
	hu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[27])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ed == 0 {
		goto cA
	}
	hw = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, j, ec)
	a = m.M
	i = hw
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto cC
	}
	bI = h
	bJ = 609
	goto aj
cA:
	hx = m.Env.PyObject_GetAttr(m, j, ec)
	a = m.M
	i = hx
	goto cB
cC:
	hy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hz = m.G14
	if hy != hz {
		goto cD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee <= aG {
		goto aO
	}
	if aG <= ee>>1 {
		goto aO
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ef + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG + 1
	hA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+aG<<2))) = h
k:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if el <= 1073741823 {
		goto cF
	}
	H = h
	ab = h
	goto K
cD:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bF = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hD, b+64, int32(-2147483646), bF)
	a = m.M
	if aH == bF {
		eA = bF
		goto aB
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto k
aO:
	eg = 0
	hB = m.Env.PyList_Append(m, i, h)
	a = m.M
	if eg <= hB {
		goto k
	}
	eA = eg
	goto aB
cF:
	*(*int32)(unsafe.Add(a, uint32(h))) = el + 1
	H = h
	ab = h
	goto K
ca:
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12755)
	a = m.M
	if hI != 0 {
		goto aQ
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, c, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		I = ev
		goto aC
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		goto aQ
	}
	hK = m.G1
	hL = m.G20
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+51292)
	a = m.M
aQ:
	I = 0
	goto aC
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(ey <= 1073741823) {
		r = H
		s = ab
		goto c
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ez
	if ez != 0 {
		r = H
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = H
	s = ab
	goto c
bQ:
	hP = m.G1
	hQ = m.Env.Py_EnterRecursiveCall(m, hP+12755)
	a = m.M
	if hQ != 0 {
		goto aR
	}
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e1 != 0 {
		l = e1
		goto ak
	}
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR != 0 {
		goto aR
	}
	hS = m.G1
	hT = m.G20
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+51292)
	a = m.M
aR:
	l = 0
	goto ak
bR:
	hZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bK = hZ
	goto bS
bT:
	if J == 0 {
		goto Q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto Q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fa
	if K == fa {
		goto R
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fd
	if L == fd {
		goto S
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto S
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = aC
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fh
	if aM == fh {
		goto T
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	if e == 0 {
		goto U
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto U
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f == 0 {
		goto V
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fm {
		goto V
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	if fn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if !(fp <= 1073741823) {
		r = C
		s = fo
		goto c
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	r = C
	s = fq
	goto c
}
func Fn1568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, f4, b, a2, aq, a3, bM, a4, bN, a5, bO, a6, bP, f5, f6, a7 int32
	var bQ, a8, a9, ba, bR, bS, bT, bb, bc, f7, bU, bV, f8, f9, bd, bW int32
	var be, bX, ga, bY, gb, gc, bZ, gd, ar, b0, as, b1, ge, at, b2, au int32
	var b3, gf, b4, gg, b5, av, b6, bf, bg, b7, gh, b8, b9, bh, D, E int32
	var gi, gj, gk, gl, ca, aw, cb, cc, ax, cd, bi, bj, bk, ce, bl, cf int32
	var gm, ay, cg, ch, gn, az, ci, cj, gp, ck, gq, cl, O, P, Q, cm int32
	var j, bm, gr, cn, gs, co, gt, R, gu, cp, cq, gv, gw, gx, gy, n int32
	var gz, cr, cs, v, gA, ct, cu, cv, c, gB, cw, cx, w, cy, cz, cA int32
	var aA, gC, x, cB, gD, aB, bn, cC, cD, cE, cF, S, cG, cH, F, bo int32
	var T, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, U, gE, bp, y, gF int32
	var cS, bq, cT, br, cU, gG, aC, e, f, gH, cV, gI, cW, gJ, gK, k int32
	var gL, gM, gN, gO, cX, cY, gP, gQ, bs, cZ, c0, gR, gS, c1, c2, c3 int32
	var c4, c5, gT, c6, gU, c7, gV, gW, o, bt, bu, gX, c8, gY, c9, gZ int32
	var g0, g, da, db, dc, dd, g1, bv, g2, V, de, df, g3, g4, g5, dg int32
	var p, g6, g7, bw, bx, dh, di, dj, dk, z, dl, G, dm, g8, A, dn int32
	var d, do, dp, dq, dr, ds, dt, du, dv, dw, g9, ha, hb, hc, hd, he int32
	var hf, hg, W, dx, dy, dz, dA, by, hh, bz, dB, dC, X, hi, hj, hk int32
	var aD, bA, dD, dE, dF, dG, Y, dH, dI, dJ, hl, aE, dK, dL, bB, dM int32
	var dN, dO, dP, dQ, dR, hm, bC, hn, Z, dS, dT, ho, hp, hq, dU, bD int32
	var dV, t, hr, hs, aF, bE, dW, dX, dY, dZ, B, d0, aa, d1, ht, u int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, hu, ec, h, hv, ed, hw int32
	var hx, i, hy, hz, ee, aG, ef, hA, eg, hB, hC, hD, bF, aH, eh, ei int32
	var ej, ek, el, H, ab, em, aI, en, eo, ep, eq, er, es, hE, et, hF int32
	var eu, hG, hH, hI, ev, hJ, hK, hL, hM, I, ew, ex, ey, ez, eA, bG int32
	var eB, eC, eD, eE, ac, ad, bH, ae, af, ag, ah, ai, eF, aj, ak, al int32
	var eG, eH, aJ, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bI, bJ, C, am int32
	var eR, aK, eS, eT, eU, eV, eW, aL, eX, eY, eZ, J, K, L, N, hN int32
	var e0, hO, hP, hQ, e1, hR, hS, hT, hU, l, e2, e3, e4, e5, hV, hW int32
	var hX, hY, hZ, bK, e6, e7, h0, bL, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, aM, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, aN, fs, ft int32
	var fu, fv, fw, fx, q, aO, fy, fz, fA, aP, fB, fC, aQ, fD, fE, fF int32
	var r, s, fG, fH, aR, fI, fJ, aS, fK, fL, aT, fM, fN, aU, fO, fP int32
	var aV, fQ, fR, an, aW, h1, h2, h3, aX, fS, fT, aY, fU, fV, aZ, fW int32
	var fX, a0, fY, fZ, a1, f0, f1, f2, ao int32
	var f3, h4, h5, h6 int64
	_, _, _ = gu, gx, h3
	ap = 0
	f4 = m.G0
	b = f4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f3
	a2 = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == ap {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 40050
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27538
	gu = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aU
	}
	cp = R + 6718
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	if l2 < 2 {
		goto aW
	}
	cq = 4
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	gv = m.G15
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, R+124398, b)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aY == 0 {
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fU {
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fV
	if fV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fW {
		goto m
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fX
	if fX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto n
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fY {
		goto n
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ
	if fZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 == 0 {
		goto o
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	f2 = m.G1
	Fn1486(m, f2+39880, 612, f2+4243)
	a = m.M
	ao = 0
i:
	m.G0 = b + 128
	return ao
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 40050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 27538
	h1 = m.G15
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, aW+124398, b+32)
	a = m.M
	goto g
aY:
	an = E + 2
	goto b
aZ:
	an = E + 3
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto a0
	}
	fA = 0
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == 0 {
		goto p
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fB {
		goto p
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC
	if fC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	fF = m.G1
	Fn1486(m, fF+39880, 621, fF+4243)
	a = m.M
	r = fA
	s = 0
c:
	if r == 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fG {
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fH
	if fH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV == 0 {
		ao = s
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fQ {
		ao = s
		goto i
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fR
	if fR != 0 {
		ao = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ao = s
	goto i
a2:
	gy = m.Env.PyObject_GetAttr(m, j, cn)
	a = m.M
	n = gy
	goto ab
j:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	gr = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[16])))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if co == bm {
		goto a2
	}
	gt = m.T0[co].(func(*base.Module, int32, int32) int32)(m, j, cn)
	a = m.M
	n = gt
	goto ab
W:
	switch l2 + -2 {
	case 0:
		bi = ap
		bj = 0
		goto ac
	case 1:
		cc = ap
		goto ad
	case 2:
		goto a3
	default:
		goto aT
	}
X:
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+87)))
	if f6&4 == 0 {
		goto a4
	}
	a7 = l2 << 2
	bQ = l1 + a7
	a8 = b + 64 + a7
	a9 = 0
a5:
	ba = a9 << 2
	bR = *(*int32)(unsafe.Add(a, uint32(l3+16+ba)))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bS == 0 {
		goto a6
	}
	bT = bS
	bb = a8 + 4
	bc = b + 96 + a7
a7:
	f7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if f7 == bR {
		goto a8
	}
	bU = 4
	bV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bV != 0 {
		bT = bV
		bb = bb + bU
		bc = bc + bU
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f8 = m.G1
	f9 = Fn1533(m, bR, b+64, a8, b+124, f8+40050)
	a = m.M
	switch f9 + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto a9
	}
ae:
	bY = a9 + 1
	if bY != aq {
		a9 = bY
		goto a5
	}
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bZ != 0 {
		as = bZ
		goto bb
	}
	gd = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[17])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = ar
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 != 0 {
		au = b1
		goto bd
	}
	ge = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[17])))
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = at
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 != 0 {
		av = b3
		goto bf
	}
	gf = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < b4 {
		goto bg
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = b4 + 1
bg:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	av = b5
bf:
	if 1 < l2 {
		O = au
		P = as
		Q = av
		goto j
	}
	b6 = (2 - l2) & 3
	if b6 == 0 {
		bh = l2
		goto bh
	}
	bf = b + 96 + l2<<2
	bg = l2
	b7 = b6
bi:
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gh == 0 {
		an = bg
		goto b
	}
	b8 = bg + 1
	b9 = b7 + -1
	if b9 != 0 {
		bf = bf + 4
		bg = b8
		b7 = b9
		goto bi
	}
	bh = b8
bh:
	if uint32(l2+1) < 3 {
		O = au
		P = as
		Q = av
		goto j
	}
	D = b + 96 + bh<<2
	E = bh
bj:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if gi == 0 {
		an = E
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if gj != 0 {
		goto bk
	}
	an = E + 1
	goto b
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	goto X
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto Y
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	goto Z
aS:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto aa
a4:
	gb = m.G1
	gc = Fn1534(m, l3, b+64, b+96, l2, aq, gb+40050, 1)
	a = m.M
	if gc < 0 {
		goto g
	}
	goto ba
a9:
	be = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bX + 1
bp:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+ga<<2))) = be
	goto ae
a8:
	bd = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	goto ae
bk:
	gk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if gk == 0 {
		goto aY
	}
	gl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if gl == 0 {
		goto aZ
	}
	ca = E + 4
	if ca != 2 {
		D = D + 16
		E = ca
		goto bj
	}
	O = au
	P = as
	Q = av
	goto j
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ce {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ce + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	if bj != 0 {
		ch = bj
		goto bt
	}
	gm = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[17])))
	cg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	ch = ay
bt:
	if bi != 0 {
		cj = bi
		goto bv
	}
	gn = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[17])))
	ci = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ci {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ci + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	cj = az
bv:
	gp = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ck {
		goto bx
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = ck + 1
bx:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	O = cj
	P = ch
	Q = cl
	goto j
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	bi = cc
	bj = ax
	goto ac
a3:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cb + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	cc = aw
	goto ad
aU:
	cp = R + 7192
	goto aV
aW:
	cq = 2
	goto aX
a0:
	gz = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[18])))
	v = m.Env.X_PyType_Lookup(m, cr, cs)
	a = m.M
	if v == 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gA)+136))
	if ct != 0 {
		goto bB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		c = v
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
	c = v
af:
	gB = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[19])))
	w = m.Env.X_PyType_Lookup(m, cw, cx)
	a = m.M
	if w == 0 {
		goto bC
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+136))
	if cz != 0 {
		goto bD
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cA + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	x = w
	cB = cy
bF:
	gD = m.G12
	if cB == gD {
		goto bG
	}
	S = x
	cG = b + 68
	cH = -2147483648
	F = 0
bH:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	T = Fn1478(m, S, cG, cH, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if F == bo {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	if T == cM {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	cR = b + 64 | 4
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bp = gE
bI:
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	if y == 0 {
		goto bJ
	}
	gF = m.G5
	if y != gF {
		goto bK
	}
bJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cS != 0 {
		bp = cS
		goto bI
	}
	bq = 0
	aC = bq
	e = bq
	f = bq
bL:
	gH = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[20])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cW == 0 {
		goto bM
	}
	gJ = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, j, cV)
	a = m.M
	k = gJ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto bO
	}
	bI = 0
	bJ = 622
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	C = bI
	am = 0
	eR = bJ
bP:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto y
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eU
	if am == eU {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	eZ = m.G1
	Fn1486(m, eZ+39880, eR, eZ+4243)
	a = m.M
	Fn1541(m, U, b+124, b+116, b+120)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(hN)+64))
	if e0 != 0 {
		goto bQ
	}
	hO = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	l = hO
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	if l == 0 {
		goto B
	}
	hV = m.G18
	if l == hV {
		goto an
	}
	hW = m.G17
	if l == hW {
		goto an
	}
	hX = m.G5
	if l != hX {
		goto bR
	}
an:
	hY = m.G18
	bK = base.B2i32(l == hY)
bS:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e6 {
		goto ao
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if bK < 0 {
		goto B
	}
	if bK != 0 {
		goto bT
	}
	h0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1542(m, h0, J, K, L)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
B:
	fr = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = aC
	if aN == 0 {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	if e == 0 {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto D
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if f == 0 {
		q = C
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		q = C
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fy {
		goto E
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fz
	if fz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
E:
	fA = q
	goto a1
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		goto F
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eJ
	if eJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	if ak == eK {
		goto G
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto G
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eN {
		goto H
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO
	if eO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eP {
		goto I
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eQ
	if eQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	C = eG
	am = eF
	eR = eH
	goto bP
d:
	eF = ae
	aj = af
	ak = ag
	al = ah
	eG = 0
	eH = ai
	goto ap
e:
	bH = 0
	ae = bH
	af = bH
	ag = bH
	ah = ac
	ai = ad
	goto d
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto ar
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	if c1 == c4 {
		goto bU
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	gT = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[20])))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if c7 == c5 {
		goto bV
	}
	gV = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, j, c6)
	a = m.M
	o = gV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	bt = 0
	bu = 623
	if o == bt {
		ac = bt
		ad = bu
		goto e
	}
	gX = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[29])))
	gY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c9 == 0 {
		goto bX
	}
	gZ = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, o, c8)
	a = m.M
	g = gZ
bY:
	if g == 0 {
		ac = bt
		ad = bu
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	dd = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[22])))
	bv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[23])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bv, g2)
	a = m.M
	if V == dc {
		goto bZ
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		p = V
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
	p = V
at:
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G12
	if g6 == g7 {
		goto b0
	}
	z = 0
	dl = -2147483648
	G = p
	dm = b + 68
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[24])))
	if A == 0 {
		dv = z
		dw = G
		goto b2
	}
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dn + 1
b3:
	d = m.Env.PyObject_Vectorcall(m, G, dm, dl, A)
	a = m.M
	if z == 0 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	if d != 0 {
		goto b4
	}
	du = 0
	dv = du
	dw = du
b2:
	ae = g
	af = dv
	ag = 0
	ah = dw
	ai = 627
	goto d
aw:
	q = 0
	goto a
bA:
	gR = m.G4
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetObject(m, gS, cs)
	a = m.M
	goto aw
bB:
	cv = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cr)
	a = m.M
	if cv == 0 {
		goto aw
	}
	c = cv
	goto af
x:
	bs = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		q = bs
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		q = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bs
	goto a
bC:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto x
bD:
	aA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		goto x
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	x = aA
	cB = gC
	goto bF
bG:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
b5:
	cD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cD + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto ax
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	S = aB
	cG = b + 64
	cH = 1
	F = bn
	goto bH
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cT + 1
b7:
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
b8:
	gG = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aC = y
	e = br
	f = gG
	goto bL
bM:
	gK = m.Env.PyObject_GetAttr(m, j, cV)
	a = m.M
	k = gK
	goto bN
bO:
	gL = m.G18
	if k == gL {
		goto ay
	}
	gM = m.G17
	if k == gM {
		goto ay
	}
	gN = m.G5
	if k != gN {
		goto b9
	}
ay:
	gO = m.G18
	c1 = base.B2i32(k == gO)
	goto aq
b9:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cX <= cY {
		c1 = cY
		goto aq
	}
	ac = cX
	ad = 622
	goto e
az:
	eE = 0
	ae = eB
	af = eE
	ag = eE
	ah = eC
	ai = eD
	goto d
aA:
	eB = g
	eC = 0
	eD = 627
	goto az
aB:
	bG = 0
	eF = bG
	aj = bG
	ak = bG
	al = eA
	eG = h
	eH = 630
	goto ap
K:
	em = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aC
	if aI == 0 {
		goto L
	}
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	hE = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[25])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	if eu != 0 {
		goto ca
	}
	hG = m.Env.PyObject_Call(m, c, et, int32(0))
	a = m.M
	I = hG
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if I != 0 {
		goto cb
	}
	q = H
	goto a
aE:
	hr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hs = m.G12
	if hr == hs {
		goto cc
	}
	B = 0
	d0 = cR
	aa = t
	d1 = -2147483645
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	ht = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if u == 0 {
		eb = B
		goto ce
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d2 + 1
cf:
	d3 = m.Env.PyObject_Vectorcall(m, aa, d0, d1, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if B == 0 {
		goto O
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto aG
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if d3 != 0 {
		goto cg
	}
	eb = d8
ce:
	eB = eb
	eC = 0
	eD = 629
	goto az
ch:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dV
	H = dV
	ab = dQ
	goto K
bU:
	dR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[22])))
	bC = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[30])))
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bC, hn)
	a = m.M
	if Z == 0 {
		goto ci
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	t = Z
	goto aE
bV:
	gW = m.Env.PyObject_GetAttr(m, j, c6)
	a = m.M
	o = gW
	goto bW
bX:
	g0 = m.Env.PyObject_GetAttr(m, o, c8)
	a = m.M
	g = g0
	goto bY
bZ:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto ck
	}
	g3 = m.G22
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, df, g4)
	a = m.M
	if g5 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	dg = Fn1488(m, bv)
	a = m.M
	if dg == 0 {
		goto aA
	}
	p = dg
	goto at
b0:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dh + 1
cl:
	di = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < di {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = di + 1
cm:
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	z = bx
	dl = 1
	G = bw
	dm = b + 64
	goto b1
b4:
	g9 = m.G5
	if d != g9 {
		goto cn
	}
	ha = m.G1
	hb = m.G15
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+62359)
	a = m.M
	hd = m.G5
	dx = hd
co:
	dy = 0
	ae = g
	af = dy
	ag = dx
	ah = dy
	ai = 627
	goto d
f:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hj = m.G12
	if hi == hj {
		goto cp
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = g
	dH = -2147483645
	dI = hk
	dJ = cR
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	hl = m.Env.PyObject_VectorcallDict(m, Y, dJ, dH, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hl
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aE == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dM {
		goto aI
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
	if dN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dO {
		goto aJ
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dP
	if dP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dQ != 0 {
		goto ch
	}
	bI = 0
	bJ = 623
	goto aj
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	hh = m.G16
	bz = Fn1478(m, hh, b+68, -2147483647, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	if bz != 0 {
		goto cs
	}
	ae = g
	af = 0
	ag = d
	ah = by
	ai = bu
	goto d
ct:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if dz <= 1073741823 {
		goto cu
	}
	X = W
	goto f
cn:
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hf = m.G16
	if he != hf {
		goto cr
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if hg == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
		X = d
		goto f
	}
	W = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	if W != 0 {
		goto ct
	}
	dx = d
	goto co
cu:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		X = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = W
	goto f
cs:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto aK
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	X = bz
	goto f
cp:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD + 1
cv:
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dE + 1
cw:
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	Y = bA
	dH = 4
	dI = aD
	dJ = b + 64
	goto cq
ci:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aM
	}
	ho = m.G22
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dT, hp)
	a = m.M
	if hq != 0 {
		goto cx
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	ac = dU
	ad = 629
	goto e
aM:
	bD = Fn1488(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	if bD != 0 {
		t = bD
		goto aE
	}
	ac = 0
	ad = 629
	goto e
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cc:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dW {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dW + 1
cy:
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	B = bE
	d0 = b + 64
	aa = aF
	d1 = 4
	goto cd
cg:
	hu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[27])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ed == 0 {
		goto cA
	}
	hw = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, j, ec)
	a = m.M
	i = hw
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto cC
	}
	bI = h
	bJ = 630
	goto aj
cA:
	hx = m.Env.PyObject_GetAttr(m, j, ec)
	a = m.M
	i = hx
	goto cB
cC:
	hy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hz = m.G14
	if hy != hz {
		goto cD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee <= aG {
		goto aO
	}
	if aG <= ee>>1 {
		goto aO
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ef + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG + 1
	hA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+aG<<2))) = h
k:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if el <= 1073741823 {
		goto cF
	}
	H = h
	ab = h
	goto K
cD:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bF = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hD, b+64, int32(-2147483646), bF)
	a = m.M
	if aH == bF {
		eA = bF
		goto aB
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto k
aO:
	eg = 0
	hB = m.Env.PyList_Append(m, i, h)
	a = m.M
	if eg <= hB {
		goto k
	}
	eA = eg
	goto aB
cF:
	*(*int32)(unsafe.Add(a, uint32(h))) = el + 1
	H = h
	ab = h
	goto K
ca:
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12755)
	a = m.M
	if hI != 0 {
		goto aQ
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, c, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		I = ev
		goto aC
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		goto aQ
	}
	hK = m.G1
	hL = m.G20
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+51292)
	a = m.M
aQ:
	I = 0
	goto aC
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(ey <= 1073741823) {
		r = H
		s = ab
		goto c
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ez
	if ez != 0 {
		r = H
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = H
	s = ab
	goto c
bQ:
	hP = m.G1
	hQ = m.Env.Py_EnterRecursiveCall(m, hP+12755)
	a = m.M
	if hQ != 0 {
		goto aR
	}
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e1 != 0 {
		l = e1
		goto ak
	}
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR != 0 {
		goto aR
	}
	hS = m.G1
	hT = m.G20
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+51292)
	a = m.M
aR:
	l = 0
	goto ak
bR:
	hZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bK = hZ
	goto bS
bT:
	if J == 0 {
		goto Q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto Q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fa
	if K == fa {
		goto R
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fd
	if L == fd {
		goto S
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto S
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = aC
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fh
	if aM == fh {
		goto T
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	if e == 0 {
		goto U
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto U
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f == 0 {
		goto V
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fm {
		goto V
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	if fn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if !(fp <= 1073741823) {
		r = C
		s = fo
		goto c
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	r = C
	s = fq
	goto c
}
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, f4, b, a2, aq, a3, bM, a4, bN, a5, bO, a6, bP, f5, f6, a7 int32
	var bQ, a8, a9, ba, bR, bS, bT, bb, bc, f7, bU, bV, f8, f9, bd, bW int32
	var be, bX, ga, bY, gb, gc, bZ, gd, ar, b0, as, b1, ge, at, b2, au int32
	var b3, gf, b4, gg, b5, av, b6, bf, bg, b7, gh, b8, b9, bh, D, E int32
	var gi, gj, gk, gl, ca, aw, cb, cc, ax, cd, bi, bj, bk, ce, bl, cf int32
	var gm, ay, cg, ch, gn, az, ci, cj, gp, ck, gq, cl, O, P, Q, cm int32
	var j, bm, gr, cn, gs, co, gt, R, gu, cp, cq, gv, gw, gx, gy, n int32
	var gz, cr, cs, v, gA, ct, cu, cv, c, gB, cw, cx, w, cy, cz, cA int32
	var aA, gC, x, cB, gD, aB, bn, cC, cD, cE, cF, S, cG, cH, F, bo int32
	var T, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, U, gE, bp, y, gF int32
	var cS, bq, cT, br, cU, gG, aC, e, f, gH, cV, gI, cW, gJ, gK, k int32
	var gL, gM, gN, gO, cX, cY, gP, gQ, bs, cZ, c0, gR, gS, c1, c2, c3 int32
	var c4, c5, gT, c6, gU, c7, gV, gW, o, bt, bu, gX, c8, gY, c9, gZ int32
	var g0, g, da, db, dc, dd, g1, bv, g2, V, de, df, g3, g4, g5, dg int32
	var p, g6, g7, bw, bx, dh, di, dj, dk, z, dl, G, dm, g8, A, dn int32
	var d, do, dp, dq, dr, ds, dt, du, dv, dw, g9, ha, hb, hc, hd, he int32
	var hf, hg, W, dx, dy, dz, dA, by, hh, bz, dB, dC, X, hi, hj, hk int32
	var aD, bA, dD, dE, dF, dG, Y, dH, dI, dJ, hl, aE, dK, dL, bB, dM int32
	var dN, dO, dP, dQ, dR, hm, bC, hn, Z, dS, dT, ho, hp, hq, dU, bD int32
	var dV, t, hr, hs, aF, bE, dW, dX, dY, dZ, B, d0, aa, d1, ht, u int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, hu, ec, h, hv, ed, hw int32
	var hx, i, hy, hz, ee, aG, ef, hA, eg, hB, hC, hD, bF, aH, eh, ei int32
	var ej, ek, el, H, ab, em, aI, en, eo, ep, eq, er, es, hE, et, hF int32
	var eu, hG, hH, hI, ev, hJ, hK, hL, hM, I, ew, ex, ey, ez, eA, bG int32
	var eB, eC, eD, eE, ac, ad, bH, ae, af, ag, ah, ai, eF, aj, ak, al int32
	var eG, eH, aJ, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bI, bJ, C, am int32
	var eR, aK, eS, eT, eU, eV, eW, aL, eX, eY, eZ, J, K, L, N, hN int32
	var e0, hO, hP, hQ, e1, hR, hS, hT, hU, l, e2, e3, e4, e5, hV, hW int32
	var hX, hY, hZ, bK, e6, e7, h0, bL, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, aM, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, aN, fs, ft int32
	var fu, fv, fw, fx, q, aO, fy, fz, fA, aP, fB, fC, aQ, fD, fE, fF int32
	var r, s, fG, fH, aR, fI, fJ, aS, fK, fL, aT, fM, fN, aU, fO, fP int32
	var aV, fQ, fR, an, aW, h1, h2, h3, aX, fS, fT, aY, fU, fV, aZ, fW int32
	var fX, a0, fY, fZ, a1, f0, f1, f2, ao int32
	var f3, h4, h5, h6 int64
	_, _, _ = gu, gx, h3
	ap = 0
	f4 = m.G0
	b = f4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f3
	a2 = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == ap {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 66100
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27538
	gu = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aU
	}
	cp = R + 6718
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	if l2 < 2 {
		goto aW
	}
	cq = 4
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	gv = m.G15
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, R+124398, b)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aY == 0 {
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fU {
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fV
	if fV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fW {
		goto m
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fX
	if fX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto n
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fY {
		goto n
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ
	if fZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 == 0 {
		goto o
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	f2 = m.G1
	Fn1486(m, f2+65950, 685, f2+4243)
	a = m.M
	ao = 0
i:
	m.G0 = b + 128
	return ao
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 66100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 27538
	h1 = m.G15
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, aW+124398, b+32)
	a = m.M
	goto g
aY:
	an = E + 2
	goto b
aZ:
	an = E + 3
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto a0
	}
	fA = 0
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == 0 {
		goto p
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fB {
		goto p
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC
	if fC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	fF = m.G1
	Fn1486(m, fF+65950, 694, fF+4243)
	a = m.M
	r = fA
	s = 0
c:
	if r == 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fG {
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fH
	if fH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV == 0 {
		ao = s
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fQ {
		ao = s
		goto i
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fR
	if fR != 0 {
		ao = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ao = s
	goto i
a2:
	gy = m.Env.PyObject_GetAttr(m, j, cn)
	a = m.M
	n = gy
	goto ab
j:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	gr = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[16])))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if co == bm {
		goto a2
	}
	gt = m.T0[co].(func(*base.Module, int32, int32) int32)(m, j, cn)
	a = m.M
	n = gt
	goto ab
W:
	switch l2 + -2 {
	case 0:
		bi = ap
		bj = 0
		goto ac
	case 1:
		cc = ap
		goto ad
	case 2:
		goto a3
	default:
		goto aT
	}
X:
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+87)))
	if f6&4 == 0 {
		goto a4
	}
	a7 = l2 << 2
	bQ = l1 + a7
	a8 = b + 64 + a7
	a9 = 0
a5:
	ba = a9 << 2
	bR = *(*int32)(unsafe.Add(a, uint32(l3+16+ba)))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bS == 0 {
		goto a6
	}
	bT = bS
	bb = a8 + 4
	bc = b + 96 + a7
a7:
	f7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if f7 == bR {
		goto a8
	}
	bU = 4
	bV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bV != 0 {
		bT = bV
		bb = bb + bU
		bc = bc + bU
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f8 = m.G1
	f9 = Fn1533(m, bR, b+64, a8, b+124, f8+66100)
	a = m.M
	switch f9 + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto a9
	}
ae:
	bY = a9 + 1
	if bY != aq {
		a9 = bY
		goto a5
	}
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bZ != 0 {
		as = bZ
		goto bb
	}
	gd = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[17])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = ar
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 != 0 {
		au = b1
		goto bd
	}
	ge = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[17])))
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = at
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 != 0 {
		av = b3
		goto bf
	}
	gf = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < b4 {
		goto bg
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = b4 + 1
bg:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	av = b5
bf:
	if 1 < l2 {
		O = au
		P = as
		Q = av
		goto j
	}
	b6 = (2 - l2) & 3
	if b6 == 0 {
		bh = l2
		goto bh
	}
	bf = b + 96 + l2<<2
	bg = l2
	b7 = b6
bi:
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gh == 0 {
		an = bg
		goto b
	}
	b8 = bg + 1
	b9 = b7 + -1
	if b9 != 0 {
		bf = bf + 4
		bg = b8
		b7 = b9
		goto bi
	}
	bh = b8
bh:
	if uint32(l2+1) < 3 {
		O = au
		P = as
		Q = av
		goto j
	}
	D = b + 96 + bh<<2
	E = bh
bj:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if gi == 0 {
		an = E
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if gj != 0 {
		goto bk
	}
	an = E + 1
	goto b
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	goto X
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto Y
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	goto Z
aS:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto aa
a4:
	gb = m.G1
	gc = Fn1534(m, l3, b+64, b+96, l2, aq, gb+66100, 1)
	a = m.M
	if gc < 0 {
		goto g
	}
	goto ba
a9:
	be = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bX + 1
bp:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+ga<<2))) = be
	goto ae
a8:
	bd = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	goto ae
bk:
	gk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if gk == 0 {
		goto aY
	}
	gl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if gl == 0 {
		goto aZ
	}
	ca = E + 4
	if ca != 2 {
		D = D + 16
		E = ca
		goto bj
	}
	O = au
	P = as
	Q = av
	goto j
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ce {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ce + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	if bj != 0 {
		ch = bj
		goto bt
	}
	gm = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[17])))
	cg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	ch = ay
bt:
	if bi != 0 {
		cj = bi
		goto bv
	}
	gn = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[17])))
	ci = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ci {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ci + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	cj = az
bv:
	gp = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ck {
		goto bx
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = ck + 1
bx:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	O = cj
	P = ch
	Q = cl
	goto j
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	bi = cc
	bj = ax
	goto ac
a3:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cb + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	cc = aw
	goto ad
aU:
	cp = R + 7192
	goto aV
aW:
	cq = 2
	goto aX
a0:
	gz = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[18])))
	v = m.Env.X_PyType_Lookup(m, cr, cs)
	a = m.M
	if v == 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gA)+136))
	if ct != 0 {
		goto bB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		c = v
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
	c = v
af:
	gB = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[19])))
	w = m.Env.X_PyType_Lookup(m, cw, cx)
	a = m.M
	if w == 0 {
		goto bC
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+136))
	if cz != 0 {
		goto bD
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cA + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	x = w
	cB = cy
bF:
	gD = m.G12
	if cB == gD {
		goto bG
	}
	S = x
	cG = b + 68
	cH = -2147483648
	F = 0
bH:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	T = Fn1478(m, S, cG, cH, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if F == bo {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	if T == cM {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	cR = b + 64 | 4
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bp = gE
bI:
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	if y == 0 {
		goto bJ
	}
	gF = m.G5
	if y != gF {
		goto bK
	}
bJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cS != 0 {
		bp = cS
		goto bI
	}
	bq = 0
	aC = bq
	e = bq
	f = bq
bL:
	gH = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[20])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cW == 0 {
		goto bM
	}
	gJ = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, j, cV)
	a = m.M
	k = gJ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto bO
	}
	bI = 0
	bJ = 695
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	C = bI
	am = 0
	eR = bJ
bP:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto y
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eU
	if am == eU {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	eZ = m.G1
	Fn1486(m, eZ+65950, eR, eZ+4243)
	a = m.M
	Fn1541(m, U, b+124, b+116, b+120)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(hN)+64))
	if e0 != 0 {
		goto bQ
	}
	hO = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	l = hO
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	if l == 0 {
		goto B
	}
	hV = m.G18
	if l == hV {
		goto an
	}
	hW = m.G17
	if l == hW {
		goto an
	}
	hX = m.G5
	if l != hX {
		goto bR
	}
an:
	hY = m.G18
	bK = base.B2i32(l == hY)
bS:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e6 {
		goto ao
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if bK < 0 {
		goto B
	}
	if bK != 0 {
		goto bT
	}
	h0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1542(m, h0, J, K, L)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
B:
	fr = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = aC
	if aN == 0 {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	if e == 0 {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto D
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if f == 0 {
		q = C
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		q = C
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fy {
		goto E
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fz
	if fz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
E:
	fA = q
	goto a1
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		goto F
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eJ
	if eJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	if ak == eK {
		goto G
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto G
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eN {
		goto H
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO
	if eO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eP {
		goto I
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eQ
	if eQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	C = eG
	am = eF
	eR = eH
	goto bP
d:
	eF = ae
	aj = af
	ak = ag
	al = ah
	eG = 0
	eH = ai
	goto ap
e:
	bH = 0
	ae = bH
	af = bH
	ag = bH
	ah = ac
	ai = ad
	goto d
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto ar
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	if c1 == c4 {
		goto bU
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	gT = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[20])))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if c7 == c5 {
		goto bV
	}
	gV = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, j, c6)
	a = m.M
	o = gV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	bt = 0
	bu = 696
	if o == bt {
		ac = bt
		ad = bu
		goto e
	}
	gX = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[31])))
	gY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c9 == 0 {
		goto bX
	}
	gZ = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, o, c8)
	a = m.M
	g = gZ
bY:
	if g == 0 {
		ac = bt
		ad = bu
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	dd = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[22])))
	bv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[23])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bv, g2)
	a = m.M
	if V == dc {
		goto bZ
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		p = V
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
	p = V
at:
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G12
	if g6 == g7 {
		goto b0
	}
	z = 0
	dl = -2147483648
	G = p
	dm = b + 68
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[24])))
	if A == 0 {
		dv = z
		dw = G
		goto b2
	}
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dn + 1
b3:
	d = m.Env.PyObject_Vectorcall(m, G, dm, dl, A)
	a = m.M
	if z == 0 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	if d != 0 {
		goto b4
	}
	du = 0
	dv = du
	dw = du
b2:
	ae = g
	af = dv
	ag = 0
	ah = dw
	ai = 700
	goto d
aw:
	q = 0
	goto a
bA:
	gR = m.G4
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetObject(m, gS, cs)
	a = m.M
	goto aw
bB:
	cv = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cr)
	a = m.M
	if cv == 0 {
		goto aw
	}
	c = cv
	goto af
x:
	bs = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		q = bs
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		q = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bs
	goto a
bC:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto x
bD:
	aA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		goto x
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	x = aA
	cB = gC
	goto bF
bG:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
b5:
	cD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cD + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto ax
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	S = aB
	cG = b + 64
	cH = 1
	F = bn
	goto bH
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cT + 1
b7:
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
b8:
	gG = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aC = y
	e = br
	f = gG
	goto bL
bM:
	gK = m.Env.PyObject_GetAttr(m, j, cV)
	a = m.M
	k = gK
	goto bN
bO:
	gL = m.G18
	if k == gL {
		goto ay
	}
	gM = m.G17
	if k == gM {
		goto ay
	}
	gN = m.G5
	if k != gN {
		goto b9
	}
ay:
	gO = m.G18
	c1 = base.B2i32(k == gO)
	goto aq
b9:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cX <= cY {
		c1 = cY
		goto aq
	}
	ac = cX
	ad = 695
	goto e
az:
	eE = 0
	ae = eB
	af = eE
	ag = eE
	ah = eC
	ai = eD
	goto d
aA:
	eB = g
	eC = 0
	eD = 700
	goto az
aB:
	bG = 0
	eF = bG
	aj = bG
	ak = bG
	al = eA
	eG = h
	eH = 703
	goto ap
K:
	em = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aC
	if aI == 0 {
		goto L
	}
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	hE = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[25])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	if eu != 0 {
		goto ca
	}
	hG = m.Env.PyObject_Call(m, c, et, int32(0))
	a = m.M
	I = hG
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if I != 0 {
		goto cb
	}
	q = H
	goto a
aE:
	hr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hs = m.G12
	if hr == hs {
		goto cc
	}
	B = 0
	d0 = cR
	aa = t
	d1 = -2147483645
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	ht = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if u == 0 {
		eb = B
		goto ce
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d2 + 1
cf:
	d3 = m.Env.PyObject_Vectorcall(m, aa, d0, d1, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if B == 0 {
		goto O
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto aG
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if d3 != 0 {
		goto cg
	}
	eb = d8
ce:
	eB = eb
	eC = 0
	eD = 702
	goto az
ch:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dV
	H = dV
	ab = dQ
	goto K
bU:
	dR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[22])))
	bC = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[32])))
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bC, hn)
	a = m.M
	if Z == 0 {
		goto ci
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	t = Z
	goto aE
bV:
	gW = m.Env.PyObject_GetAttr(m, j, c6)
	a = m.M
	o = gW
	goto bW
bX:
	g0 = m.Env.PyObject_GetAttr(m, o, c8)
	a = m.M
	g = g0
	goto bY
bZ:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto ck
	}
	g3 = m.G22
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, df, g4)
	a = m.M
	if g5 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	dg = Fn1488(m, bv)
	a = m.M
	if dg == 0 {
		goto aA
	}
	p = dg
	goto at
b0:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dh + 1
cl:
	di = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < di {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = di + 1
cm:
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	z = bx
	dl = 1
	G = bw
	dm = b + 64
	goto b1
b4:
	g9 = m.G5
	if d != g9 {
		goto cn
	}
	ha = m.G1
	hb = m.G15
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+62359)
	a = m.M
	hd = m.G5
	dx = hd
co:
	dy = 0
	ae = g
	af = dy
	ag = dx
	ah = dy
	ai = 700
	goto d
f:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hj = m.G12
	if hi == hj {
		goto cp
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = g
	dH = -2147483645
	dI = hk
	dJ = cR
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	hl = m.Env.PyObject_VectorcallDict(m, Y, dJ, dH, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hl
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aE == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dM {
		goto aI
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
	if dN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dO {
		goto aJ
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dP
	if dP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dQ != 0 {
		goto ch
	}
	bI = 0
	bJ = 696
	goto aj
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	hh = m.G16
	bz = Fn1478(m, hh, b+68, -2147483647, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	if bz != 0 {
		goto cs
	}
	ae = g
	af = 0
	ag = d
	ah = by
	ai = bu
	goto d
ct:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if dz <= 1073741823 {
		goto cu
	}
	X = W
	goto f
cn:
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hf = m.G16
	if he != hf {
		goto cr
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if hg == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
		X = d
		goto f
	}
	W = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	if W != 0 {
		goto ct
	}
	dx = d
	goto co
cu:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		X = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = W
	goto f
cs:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto aK
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	X = bz
	goto f
cp:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD + 1
cv:
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dE + 1
cw:
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	Y = bA
	dH = 4
	dI = aD
	dJ = b + 64
	goto cq
ci:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aM
	}
	ho = m.G22
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dT, hp)
	a = m.M
	if hq != 0 {
		goto cx
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	ac = dU
	ad = 702
	goto e
aM:
	bD = Fn1488(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	if bD != 0 {
		t = bD
		goto aE
	}
	ac = 0
	ad = 702
	goto e
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cc:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dW {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dW + 1
cy:
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	B = bE
	d0 = b + 64
	aa = aF
	d1 = 4
	goto cd
cg:
	hu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[27])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ed == 0 {
		goto cA
	}
	hw = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, j, ec)
	a = m.M
	i = hw
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto cC
	}
	bI = h
	bJ = 703
	goto aj
cA:
	hx = m.Env.PyObject_GetAttr(m, j, ec)
	a = m.M
	i = hx
	goto cB
cC:
	hy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hz = m.G14
	if hy != hz {
		goto cD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee <= aG {
		goto aO
	}
	if aG <= ee>>1 {
		goto aO
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ef + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG + 1
	hA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+aG<<2))) = h
k:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if el <= 1073741823 {
		goto cF
	}
	H = h
	ab = h
	goto K
cD:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bF = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hD, b+64, int32(-2147483646), bF)
	a = m.M
	if aH == bF {
		eA = bF
		goto aB
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto k
aO:
	eg = 0
	hB = m.Env.PyList_Append(m, i, h)
	a = m.M
	if eg <= hB {
		goto k
	}
	eA = eg
	goto aB
cF:
	*(*int32)(unsafe.Add(a, uint32(h))) = el + 1
	H = h
	ab = h
	goto K
ca:
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12755)
	a = m.M
	if hI != 0 {
		goto aQ
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, c, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		I = ev
		goto aC
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		goto aQ
	}
	hK = m.G1
	hL = m.G20
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+51292)
	a = m.M
aQ:
	I = 0
	goto aC
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(ey <= 1073741823) {
		r = H
		s = ab
		goto c
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ez
	if ez != 0 {
		r = H
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = H
	s = ab
	goto c
bQ:
	hP = m.G1
	hQ = m.Env.Py_EnterRecursiveCall(m, hP+12755)
	a = m.M
	if hQ != 0 {
		goto aR
	}
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e1 != 0 {
		l = e1
		goto ak
	}
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR != 0 {
		goto aR
	}
	hS = m.G1
	hT = m.G20
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+51292)
	a = m.M
aR:
	l = 0
	goto ak
bR:
	hZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bK = hZ
	goto bS
bT:
	if J == 0 {
		goto Q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto Q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fa
	if K == fa {
		goto R
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fd
	if L == fd {
		goto S
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto S
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = aC
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fh
	if aM == fh {
		goto T
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	if e == 0 {
		goto U
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto U
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f == 0 {
		goto V
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fm {
		goto V
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	if fn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if !(fp <= 1073741823) {
		r = C
		s = fo
		goto c
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	r = C
	s = fq
	goto c
}
func Fn3724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, ha, b, hb, bG, bH, cK, bI, hc, hd, F, a1, he, hf, hg, a2 int32
	var cL, c, cM, p, hh, hi, u, cN, cO, a3, hj, hk, hl, cP, cQ, hm int32
	var hn, ho, hp, cR, cS, cT, cU, cV, cW, hq, cX, hr, cY, hs, ht, q int32
	var hu, hv, hw, hx, cZ, c0, c1, c2, c3, c4, hy, bJ, hz, aw, c5, c6 int32
	var hA, hB, hC, c7, hD, c8, hE, c9, hF, hG, r, hH, hI, hJ, hK, da int32
	var db, dc, dd, de, df, hL, a4, hM, v, dg, dh, hN, hO, hP, di, dj int32
	var dk, hQ, hR, hS, dl, w, hT, dm, hU, dn, hV, hW, x, do, dp, hX int32
	var hY, bK, bL, dq, dr, ds, dt, du, ax, V, dv, bM, dw, dx, dy, dz int32
	var dA, y, hZ, dB, h0, dC, h1, h2, i, dD, dE, dF, h3, dG, h4, dH int32
	var h5, h6, W, a5, h7, h8, dI, dJ, dK, dL, dM, dN, dO, e, h9, dP int32
	var ia, dQ, ib, ic, s, id, ie, ig, ih, dR, dS, dT, dU, dV, dW, ay int32
	var dX, dY, dZ, d0, ii, ij, d1, d2, d3, d4, d5, d6, ik, bN, il, az int32
	var d7, d8, im, in, io, d9, z, ip, ea, iq, eb, ir, is, t, ec, ed int32
	var ee, it, iu, f, ef, bO, eg, eh, ei, ej, iv, iw, ek, el, a6, em int32
	var ix, bP, a7, en, iy, eo, bQ, ep, eq, aA, iz, iA, iB, iC, bR, er int32
	var es, et, iD, iE, iF, a8, eu, a9, ev, bS, ew, ex, bT, ey, ez, aB int32
	var aC, aD, eA, eB, j, eC, eD, iG, iH, ba, X, eE, iI, Y, iJ, aE int32
	var eF, iK, iL, eG, eH, eI, eJ, eK, eL, eM, d, k, l, iM, iN, iO int32
	var iP, eN, eO, eP, eQ, iQ, eR, iR, eS, iS, iT, Z, bU, iU, iV, eT int32
	var eU, eV, eW, eX, bV, eY, iW, eZ, iX, e0, iY, iZ, A, bb, i0, e1 int32
	var i1, e2, i2, i3, aa, e3, e4, e5, i4, i5, n, e6, e7, e8, e9, fa int32
	var i6, fb, i7, fc, i8, i9, ab, ja, jb, bc, fd, fe, ff, fg, fh, fi int32
	var fj, jc, jd, fk, fl, fm, aF, aG, bW, bX, bY, fn, fo, je, jf, jg int32
	var jh, ji, bZ, b0, b1, aH, B, jj, fp, jk, fq, jl, jm, o, b2, b3 int32
	var ac, fr, fs, ft, fu, jn, b4, jo, aI, fv, fw, jp, jq, jr, fx, C int32
	var js, fy, jt, fz, ju, jv, D, fA, fB, fC, jw, jx, b5, b6, fD, fE int32
	var fF, fG, aJ, ad, fH, fI, b7, aK, fJ, fK, fL, fM, jy, jz, ae, fN int32
	var fO, fP, fQ, fR, fS, bd, fT, af, fU, fV, fW, jA, fX, jB, fY, jC int32
	var jD, G, fZ, f0, jE, f1, jF, f2, jG, jH, ag, be, jI, jJ, f3, f4 int32
	var f5, f6, f7, f8, f9, b8, b9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var g, h, gj, bf, ca, gk, gl, gm, gn, gp, gq, gr, cb, cc, ah, gs int32
	var gt, gu, cd, ce, cf, cg, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, aL, H, aM, aN, aO, aP, aQ, aR, aS, gK, gL int32
	var ch, ci, cj, ck, cl, cm, cn, co, aT, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, aU, gM, gN, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, gO, gP, ai, aj, ak, al, am int32
	var an, ao, ap, aq, bq, br, bs, bt, bu, bv, bw, bx, by, gQ, gR, aV int32
	var aW, I, aX, aY, aZ, bz, J, gS, gT, gU, gV, gW, cI, K, L, N int32
	var O, P, Q, gX, gY, ar, as, at, au, av, bA, bB, bC, bD, bE, gZ int32
	var g0, R, S, T, U, g1, g2, g3, g4, g5, g6, E, bF, g7, g8, g9 int32
	var a0 int32
	var jK int64
	_, _, _, _, _ = hg, hl, iC, iF, ji
	cJ = 0
	ha = m.G0
	b = ha - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	hb = m.G1
	jK = *(*int64)(unsafe.Add(a, uint32(hb)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jK
	if l3 == cJ {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto b
	}
	if bG == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3 + 59287
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3 + 124857
	hj = m.G15
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, a3+124398, b+48)
	a = m.M
b:
	g9 = m.G1
	Fn3445(m, g9+59274, 1093, g9+4445)
	a = m.M
	a0 = 0
i:
	m.G0 = b + 128
	return a0
c:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bF == 0 {
		a0 = E
		goto i
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g7 {
		a0 = E
		goto i
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g8
	if g8 != 0 {
		a0 = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	a0 = E
	goto i
j:
	if U == 0 {
		goto m
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g1 {
		goto m
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g2
	if g2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g3 {
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g4
	if g4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if R == 0 {
		E = S
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g5 {
		E = S
		goto c
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g6
	if g6 != 0 {
		E = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = S
	goto c
C:
	gZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gZ {
		R = bB
		S = bC
		T = bD
		U = bE
		goto j
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g0
	if g0 != 0 {
		R = bB
		S = bC
		T = bD
		U = bE
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bB
	S = bC
	T = bD
	U = bE
	goto j
d:
	if ar == 0 {
		R = as
		S = at
		T = au
		U = av
		goto j
	}
	bA = ar
	bB = as
	bC = at
	bD = au
	bE = av
	goto C
e:
	gX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gX {
		ar = K
		as = L
		at = N
		au = O
		av = P
		goto d
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gY
	if gY != 0 {
		ar = K
		as = L
		at = N
		au = O
		av = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ar = K
	as = L
	at = N
	au = O
	av = P
	goto d
k:
	if I == 0 {
		goto o
	}
	gS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gS {
		goto o
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gT
	if gT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	gU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gU {
		goto p
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gV
	if gV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	gW = m.G1
	Fn3445(m, gW+59274, bz, gW+4445)
	a = m.M
	cI = 0
	if aZ == cI {
		ar = aV
		as = aW
		at = cI
		au = aX
		av = aY
		goto d
	}
	K = aV
	L = aW
	N = cI
	O = aX
	P = aY
	Q = aZ
	goto e
D:
	gQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gQ {
		aV = bq
		aW = br
		I = bs
		aX = bu
		aY = bv
		aZ = bw
		bz = bx
		J = by
		goto k
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gR
	if gR != 0 {
		aV = bq
		aW = br
		I = bs
		aX = bu
		aY = bv
		aZ = bw
		bz = bx
		J = by
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aV = bq
	aW = br
	I = bs
	aX = bu
	aY = bv
	aZ = bw
	bz = bx
	J = by
	goto k
f:
	if al == 0 {
		aV = ai
		aW = aj
		I = ak
		aX = am
		aY = an
		aZ = ao
		bz = ap
		J = aq
		goto k
	}
	bq = ai
	br = aj
	bs = ak
	bt = al
	bu = am
	bv = an
	bw = ao
	bx = ap
	by = aq
	goto D
E:
	gO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gO {
		ai = bg
		aj = bh
		ak = bi
		al = bj
		am = bk
		an = bl
		ao = bm
		ap = bn
		aq = bp
		goto f
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gP
	if gP != 0 {
		ai = bg
		aj = bh
		ak = bi
		al = bj
		am = bk
		an = bl
		ao = bm
		ap = bn
		aq = bp
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ai = bg
	aj = bh
	ak = bi
	al = bj
	am = bk
	an = bl
	ao = bm
	ap = bn
	aq = bp
	goto f
F:
	cH = 0
	if cF == cH {
		ai = cy
		aj = cH
		ak = cz
		al = cA
		am = cB
		an = cC
		ao = cD
		ap = cE
		aq = cG
		goto f
	}
	bg = cy
	bh = cH
	bi = cz
	bj = cA
	bk = cB
	bl = cC
	bm = cD
	bn = cE
	bo = cF
	bp = cG
	goto E
q:
	gM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gM {
		goto G
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gN
	if gN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
G:
	cy = cp
	cz = cq
	cA = cr
	cB = cs
	cC = ct
	cD = cu
	cE = cv
	cF = cw
	cG = cx
	goto F
H:
	aT = 0
	if co == aT {
		cy = ch
		cz = aT
		cA = aT
		cB = ci
		cC = cj
		cD = ck
		cE = cl
		cF = cm
		cG = cn
		goto F
	}
	cp = ch
	cq = aT
	cr = aT
	cs = ci
	ct = cj
	cu = ck
	cv = cl
	cw = cm
	cx = cn
	aU = co
	goto q
g:
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gK {
		goto I
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gL
	if gL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	ch = aL
	ci = aM
	cj = aN
	ck = aO
	cl = aP
	cm = aS
	cn = aR
	co = aQ
	goto H
J:
	gJ = 0
	aL = gC
	H = gD
	aM = gE
	aN = gF
	aO = gG
	aP = gH
	aQ = gI
	aR = gJ
	aS = gJ
	goto g
K:
	gC = gw
	gD = gx
	gE = gy
	gF = gz
	gG = gA
	gH = gB
	gI = 0
	goto J
r:
	gv = 0
	gw = cd
	gx = ce
	gy = gv
	gz = gv
	gA = cf
	gB = cg
	goto K
L:
	cd = 0
	ce = gs
	cf = gt
	cg = gu
	goto r
s:
	ah = 0
	cp = ah
	cq = cb
	cr = o
	cs = ah
	ct = ah
	cu = ah
	cv = cc
	cw = ah
	cx = ah
	aU = o
	goto q
M:
	cb = 0
	cc = 1102
	goto s
N:
	gr = m.G1
	Fn3445(m, gr+59274, gm, gr+4445)
	a = m.M
	K = gk
	L = gl
	N = 0
	O = gn
	P = gp
	Q = gq
	goto e
aW:
	ca = 0
	gk = ca
	gl = b8
	gm = 1103
	gn = ca
	gp = ca
	gq = af
	goto N
a:
	gj = m.G1
	Fn3445(m, gj+59274, h, gj+4445)
	a = m.M
	bf = 0
	ar = g
	as = bf
	at = bf
	au = bf
	av = bf
	goto d
aX:
	hm = m.G18
	if u == hm {
		goto O
	}
	hn = m.G17
	if u == hn {
		goto O
	}
	ho = m.G5
	if u != ho {
		goto aY
	}
O:
	hp = m.G18
	cT = base.B2i32(u == hp)
aZ:
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cV
	if cV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if cT == 0 {
		goto a0
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		E = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
	E = c
	goto c
a1:
	if F == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
t:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cM + 1
a2:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	u = m.Env.PyObject_VectorcallMethod(m, hi, b+112, int32(-2147483647), p)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if u != 0 {
		goto aX
	}
	g = p
	h = 1099
	goto a
A:
	if l2 != 1 {
		goto aV
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cL {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cL + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	c = a2
	goto t
B:
	bI = 0
	hc = m.G1
	hd = Fn3571(m, l3, l1+l2<<2, b+112, bI, b+108, l2, bG, hc+59287, bI)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hd < bI {
		goto a1
	}
	if l2 != 0 {
		c = F
		goto t
	}
	if F != 0 {
		c = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1 + 59287
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1 + 124857
	he = m.G15
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, a1+124398, b+80)
	a = m.M
	goto b
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cK {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cK + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto B
aY:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cR <= cS {
		cT = cS
		goto aZ
	}
	gs = u
	gt = cR
	gu = 1099
	goto L
a0:
	hq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[35])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if cY == 0 {
		goto a5
	}
	hs = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	q = hs
a6:
	if q != 0 {
		goto a7
	}
	g = p
	h = 1101
	goto a
a5:
	ht = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	q = ht
	goto a6
a7:
	hu = m.G18
	if q == hu {
		goto R
	}
	hv = m.G17
	if q == hv {
		goto R
	}
	hw = m.G5
	if q != hw {
		goto a8
	}
R:
	hx = m.G18
	c1 = base.B2i32(q == hx)
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if c1 == 0 {
		goto ba
	}
	c4 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[37])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[38])))
	hz = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bJ, hz)
	a = m.M
	if aw == 0 {
		goto bb
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c5 {
		B = aw
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c5 + 1
	B = aw
T:
	jj = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[41])))
	jk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if fq == 0 {
		goto bc
	}
	jl = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, B, fp)
	a = m.M
	o = jl
bd:
	if o != 0 {
		goto be
	}
	b2 = 1102
	b3 = B
U:
	ac = 0
	ga = ac
	gb = ac
	gc = ac
	gd = ac
	ge = ac
	gf = b2
	gg = b3
	gh = ac
bf:
	gi = 0
	bg = ga
	bh = gb
	bi = gi
	bj = gi
	bk = gc
	bl = gd
	bm = ge
	bn = gf
	bo = gg
	bp = gh
	goto E
a8:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cZ <= c0 {
		c1 = c0
		goto a9
	}
	gs = q
	gt = cZ
	gu = 1101
	goto L
be:
	fr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fr {
		goto V
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fs
	if fs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ft = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ft {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ft + 1
bg:
	fu = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[37])))
	b4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[38])))
	jo = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jn, b4, jo)
	a = m.M
	if aI == 0 {
		goto bh
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fv {
		C = aI
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fv + 1
	C = aI
W:
	js = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[39])))
	jt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fz == 0 {
		goto bi
	}
	ju = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, C, fy)
	a = m.M
	D = ju
bj:
	fA = 1102
	if D == 0 {
		cb = C
		cc = fA
		goto s
	}
	fB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fB {
		goto X
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fC
	if fC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	jw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jx = m.G12
	if jw == jx {
		goto bk
	}
	aJ = D
	ad = 0
	fH = b + 116
	fI = -2147483648
bl:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	aK = Fn3456(m, aJ, fH, fI, b7)
	a = m.M
	if ad == b7 {
		goto u
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fJ {
		goto u
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fK
	if fK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	fL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fL {
		goto Y
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fM
	if fM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Y:
	if aK != 0 {
		goto bm
	}
	cb = 0
	cc = fA
	goto s
ba:
	hD = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[36])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if c9 == 0 {
		goto bn
	}
	hF = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	r = hF
bo:
	if r != 0 {
		goto bp
	}
	g = p
	h = 1104
	goto a
bb:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto Z
	}
	hA = m.G22
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, c6, hB)
	a = m.M
	if hC != 0 {
		goto bq
	}
	g = p
	h = 1102
	goto a
Z:
	c7 = Fn3464(m, bJ)
	a = m.M
	if c7 != 0 {
		B = c7
		goto T
	}
	g = p
	h = 1102
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bn:
	hG = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	r = hG
	goto bo
bp:
	hH = m.G18
	if r == hH {
		goto aa
	}
	hI = m.G17
	if r == hI {
		goto aa
	}
	hJ = m.G5
	if r != hJ {
		goto br
	}
aa:
	hK = m.G18
	dc = base.B2i32(r == hK)
bs:
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	df = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[37])))
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[38])))
	hM = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, hL, a4, hM)
	a = m.M
	if dc == 0 {
		goto bt
	}
	if v == 0 {
		goto bu
	}
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		y = v
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dg + 1
	y = v
ac:
	hZ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[41])))
	h0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dC == 0 {
		goto bv
	}
	h1 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, y, dB)
	a = m.M
	i = h1
bw:
	if i != 0 {
		goto bx
	}
	b2 = 1106
	b3 = y
	goto U
ad:
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dY {
		goto ae
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ
	if dZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if dX != 0 {
		goto by
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d0 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d1 = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, ij, b+112, int32(-2147483646), d1)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto af
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if d2 == 0 {
		goto bA
	}
	d5 = 0
	bA = e
	bB = d1
	bC = d2
	bD = d5
	bE = d5
	goto C
ag:
	ay = 0
	ai = dT
	aj = ay
	ak = ay
	al = dU
	am = ay
	an = ay
	ao = dV
	ap = dW
	aq = ay
	goto f
br:
	da = 0
	db = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if da <= db {
		dc = db
		goto bs
	}
	dT = 0
	dU = r
	dV = da
	dW = 1104
	goto ag
ah:
	h9 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[40])))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if dQ == 0 {
		goto bB
	}
	ib = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	s = ib
bC:
	if s != 0 {
		goto bD
	}
	g = e
	h = 1109
	goto a
bt:
	if v == 0 {
		goto bE
	}
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		w = v
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dj + 1
	w = v
ai:
	hT = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[39])))
	hU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dn == 0 {
		goto bF
	}
	hV = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, w, dm)
	a = m.M
	x = hV
bG:
	if x != 0 {
		goto bH
	}
	b2 = 1108
	b3 = w
	goto U
bu:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto aj
	}
	hN = m.G22
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dh, hO)
	a = m.M
	if hP != 0 {
		goto bI
	}
	g = p
	h = 1106
	goto a
aj:
	di = Fn3464(m, a4)
	a = m.M
	if di != 0 {
		y = di
		goto ac
	}
	g = p
	h = 1106
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bE:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto ak
	}
	hQ = m.G22
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, dk, hR)
	a = m.M
	if hS != 0 {
		goto bJ
	}
	g = p
	h = 1108
	goto a
ak:
	dl = Fn3464(m, a4)
	a = m.M
	if dl != 0 {
		w = dl
		goto ai
	}
	g = p
	h = 1108
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bF:
	hW = m.Env.PyObject_GetAttr(m, w, dm)
	a = m.M
	x = hW
	goto bG
bH:
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		goto al
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	hX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hY = m.G12
	if hX == hY {
		goto bK
	}
	du = b + 116
	ax = x
	V = 0
	dv = -2147483648
bL:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	dw = Fn3456(m, ax, du, dv, bM)
	a = m.M
	if V == bM {
		goto v
	}
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	if dw != 0 {
		e = dw
		goto ah
	}
	g = 0
	h = 1108
	goto a
bK:
	bK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dq {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dq + 1
bM:
	dr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dr + 1
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	du = b + 112
	ax = bK
	V = bL
	dv = 1
	goto bL
bv:
	h2 = m.Env.PyObject_GetAttr(m, y, dB)
	a = m.M
	i = h2
	goto bw
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto ao
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dF {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dF + 1
bO:
	h3 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[36])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if dH == 0 {
		goto bP
	}
	h5 = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, dG)
	a = m.M
	W = h5
bQ:
	if W != 0 {
		goto bR
	}
	a5 = 0
	gC = a5
	gD = i
	gE = a5
	gF = a5
	gG = a5
	gH = 1106
	gI = i
	goto J
bP:
	h6 = m.Env.PyObject_GetAttr(m, c, dG)
	a = m.M
	W = h6
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	dI = m.Env.PyObject_VectorcallMethod(m, h8, b+112, int32(-2147483646), int32(0))
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dJ {
		goto ap
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto aq
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto ar
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if dI != 0 {
		e = dI
		goto ah
	}
	g = 0
	h = 1106
	goto a
bB:
	ic = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	s = ic
	goto bC
bD:
	id = m.G18
	if s == id {
		goto as
	}
	ie = m.G17
	if s == ie {
		goto as
	}
	ig = m.G5
	if s != ig {
		goto bS
	}
as:
	ih = m.G18
	dX = base.B2i32(s == ih)
	goto ad
bS:
	dR = 0
	dS = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dR <= dS {
		dX = dS
		goto ad
	}
	dT = e
	dU = s
	dV = dR
	dW = 1109
	goto ag
w:
	ip = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[41])))
	iq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if eb == 0 {
		goto bT
	}
	ir = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, z, ea)
	a = m.M
	t = ir
bU:
	if t != 0 {
		goto bV
	}
	cd = e
	ce = z
	cf = 0
	cg = 1116
	goto r
bA:
	g = e
	h = 1115
	goto a
by:
	d6 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[37])))
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[38])))
	il = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ik, bN, il)
	a = m.M
	if az == 0 {
		goto bW
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		z = az
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d7 + 1
	z = az
	goto w
bW:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto at
	}
	im = m.G22
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, d8, in)
	a = m.M
	if io != 0 {
		goto bX
	}
	g = e
	h = 1116
	goto a
at:
	d9 = Fn3464(m, bN)
	a = m.M
	if d9 != 0 {
		z = d9
		goto w
	}
	g = e
	h = 1116
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bT:
	is = m.Env.PyObject_GetAttr(m, z, ea)
	a = m.M
	t = is
	goto bU
bV:
	ec = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ec {
		goto au
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ed
	if ed != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ee + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	f = m.Env.PyObject_VectorcallMethod(m, iu, b+112, int32(-2147483646), int32(0))
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ef {
		goto x
	}
	bO = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		eh = bO
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto x
	}
	eh = eg
bZ:
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ei
	if ei != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if f == 0 {
		g = e
		h = 1116
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iv = m.G13
	if ej == iv {
		goto b0
	}
	iw = m.G14
	if ej != iw {
		goto b1
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ek != 3 {
		aA = ek
		goto av
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < em {
		bP = el
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = em + 1
	ix = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = ix
b2:
	a7 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	en = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < en {
		eo = bP
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = en + 1
	iy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eo = iy
b3:
	bQ = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if ep <= 1073741823 {
		ex = ep
		bT = bQ
		ey = a7
		ez = a6
		goto aw
	}
	aB = bQ
	aC = a7
	aD = a6
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		d = aB
		k = aC
		l = aD
		goto l
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB == 0 {
		eJ = f
		eK = aB
		eL = aC
		eM = aD
		goto ay
	}
	d = aB
	k = aC
	l = aD
l:
	iM = m.G18
	if d == iM {
		goto az
	}
	iN = m.G17
	if d == iN {
		goto az
	}
	iO = m.G5
	if d != iO {
		goto b4
	}
az:
	iP = m.G18
	eP = base.B2i32(d == iP)
b5:
	if eP != 0 {
		goto b6
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
b7:
	iQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[40])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if eS == 0 {
		goto b8
	}
	iS = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, c, eR)
	a = m.M
	Z = iS
b9:
	if Z != 0 {
		goto ca
	}
	bU = 0
	aL = e
	H = c
	aM = d
	aN = k
	aO = l
	aP = 1118
	aQ = bU
	aR = bU
	aS = bU
	goto g
y:
	aH = 0
	bq = e
	br = aH
	bs = b0
	bt = f
	bu = aH
	bv = aH
	bw = aH
	bx = b1
	by = aH
	goto D
z:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		goto aA
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	je = Fn3640(m)
	a = m.M
	if je != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bW
	jf = m.G1
	jg = m.G9
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+52812, b+32)
	a = m.M
cb:
	bZ = 0
	ch = e
	ci = bZ
	cj = bZ
	ck = 0
	cl = 1116
	cm = X
	cn = bZ
	co = bY
	goto H
ay:
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	d = eK
	k = eL
	l = eM
	goto l
cc:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto aB
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	if eD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	X = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if X != 0 {
		goto cd
	}
	eE = 0
	bW = iG + 27538
	bX = eE
	bY = eE
	goto z
aC:
	b0 = 0
	b1 = 1116
	goto y
b1:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j != 0 {
		goto cc
	}
	goto aC
aw:
	*(*int32)(unsafe.Add(a, uint32(bT))) = ex + 1
	aB = bT
	aC = ey
	aD = ez
	goto ax
ce:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eu {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eu + 1
cf:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ev {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ev + 1
cg:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= ew {
		aB = bS
		aC = a9
		aD = a8
		goto ax
	}
	ex = ew
	bT = bS
	ey = a9
	ez = a8
	goto aw
av:
	if aA < 4 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iz = m.G1
	iA = m.G9
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+124482, b)
	a = m.M
	goto aC
b0:
	eq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eq == 3 {
		goto ce
	}
	aA = eq
	goto av
ch:
	bR = 0
	er = 1116
	if aA < bR {
		b0 = bR
		b1 = er
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	es = m.G1
	if aA == 1 {
		goto ci
	}
	et = 27538
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = es + et
	iD = m.G9
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, es+52812, b+16)
	a = m.M
	b0 = bR
	b1 = er
	goto y
ci:
	et = 124857
	goto cj
cd:
	iI = m.G1
	Y = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y == 0 {
		bW = iI + 124857
		bX = 1
		bY = 0
		goto z
	}
	iJ = m.G1
	aE = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aE == 0 {
		bW = iJ + 27538
		bX = 2
		bY = Y
		goto z
	}
	eF = 0
	iK = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	iL = Fn3639(m, iK, 3)
	a = m.M
	if !(eF <= iL) {
		eG = 0
		aL = e
		H = aE
		aM = eG
		aN = eG
		aO = eF
		aP = 1116
		aQ = Y
		aR = j
		aS = X
		goto g
	}
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eH {
		d = aE
		k = Y
		l = X
		goto l
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eI
	if eI != 0 {
		d = aE
		k = Y
		l = X
		goto l
	}
	eJ = j
	eK = aE
	eL = Y
	eM = X
	goto ay
h:
	gk = e
	gl = aF
	gm = aG
	gn = d
	gp = k
	gq = l
	goto N
b4:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if eN <= eO {
		eP = eO
		goto b5
	}
	aF = eN
	aG = 1117
	goto h
b6:
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eY + 1
ck:
	iW = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[45])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if e0 == 0 {
		goto cl
	}
	iY = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	A = iY
cm:
	if A != 0 {
		goto cn
	}
	bb = 0
	cp = e
	cq = bb
	cr = bb
	cs = d
	ct = k
	cu = l
	cv = 1119
	cw = bb
	cx = bb
	aU = d
	goto q
b8:
	iT = m.Env.PyObject_GetAttr(m, c, eR)
	a = m.M
	Z = iT
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	eT = m.Env.PyObject_VectorcallMethod(m, iV, b+112, int32(-2147483644), int32(0))
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto aD
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	eW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eW {
		goto aE
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eX
	if eX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	bV = 0
	if eT != bV {
		K = e
		L = bV
		N = eT
		O = d
		P = k
		Q = l
		goto e
	}
	aF = bV
	aG = 1118
	goto h
cl:
	iZ = m.Env.PyObject_GetAttr(m, c, eZ)
	a = m.M
	A = iZ
	goto cm
cn:
	i0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[47])))
	i1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if e2 == 0 {
		goto co
	}
	i2 = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, A, e1)
	a = m.M
	aa = i2
cp:
	if aa != 0 {
		goto cq
	}
	e3 = 0
	aL = e
	H = A
	aM = d
	aN = k
	aO = l
	aP = 1119
	aQ = d
	aR = e3
	aS = e3
	goto g
co:
	i3 = m.Env.PyObject_GetAttr(m, A, e1)
	a = m.M
	aa = i3
	goto cp
cq:
	e4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e4 {
		goto aF
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e5
	if e5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	n = m.Env.PyObject_VectorcallMethod(m, i5, b+112, int32(-2147483646), int32(0))
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	if n == 0 {
		aF = 0
		aG = 1119
		goto h
	}
	fa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fa {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fa + 1
cr:
	i6 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[40])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if fc == 0 {
		goto cs
	}
	i8 = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	ab = i8
ct:
	if ab != 0 {
		goto cu
	}
	ga = e
	gb = n
	gc = d
	gd = k
	ge = l
	gf = 1120
	gg = n
	gh = 0
	goto bf
cs:
	i9 = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	ab = i9
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	bc = m.Env.PyObject_VectorcallMethod(m, jb, b+112, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fd {
		goto aI
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fe
	if fe != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	ff = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	if bc == 0 {
		aF = n
		aG = 1120
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fj + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	fk = m.Env.PyObject_VectorcallMethod(m, jd, b+112, int32(-2147483644), int32(0))
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if fk != 0 {
		K = e
		L = n
		N = fk
		O = d
		P = k
		Q = l
		goto e
	}
	aF = n
	aG = 1121
	goto h
bc:
	jm = m.Env.PyObject_GetAttr(m, B, fp)
	a = m.M
	o = jm
	goto bd
bh:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cw
	}
	jp = m.G22
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, fw, jq)
	a = m.M
	if jr == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fx = Fn3464(m, b4)
	a = m.M
	if fx == 0 {
		goto M
	}
	C = fx
	goto W
bi:
	jv = m.Env.PyObject_GetAttr(m, C, fy)
	a = m.M
	D = jv
	goto bj
bk:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fD {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fD + 1
cx:
	fE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fE {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fE + 1
cy:
	fF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fF {
		goto aM
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fG
	if fG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aM:
	aJ = b5
	ad = b6
	fH = b + 112
	fI = 1
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ae = m.Env.PyObject_VectorcallMethod(m, jz, b+112, int32(-2147483646), int32(0))
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fN {
		goto aN
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fO
	if fO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aN:
	fP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fP {
		goto aO
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
	if fQ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aO:
	fR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fR {
		goto aP
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fS
	if fS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	bd = 0
	if ae == 0 {
		g = bd
		h = 1102
		goto a
	}
	fT = 0
	af = Fn3588(m, ae, fT, fT)
	a = m.M
	if af == 0 {
		cd = bd
		ce = ae
		cf = 0
		cg = 1102
		goto r
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fU {
		goto aQ
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fV
	if fV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
cz:
	jA = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[35])))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if fY == 0 {
		goto cA
	}
	jC = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, c, fX)
	a = m.M
	G = jC
cB:
	fZ = 1103
	if G != 0 {
		goto cC
	}
	f0 = 0
	gw = bd
	gx = c
	gy = f0
	gz = f0
	gA = af
	gB = fZ
	goto K
cA:
	jD = m.Env.PyObject_GetAttr(m, c, fX)
	a = m.M
	G = jD
	goto cB
cC:
	jE = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[40])))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if f2 == 0 {
		goto cD
	}
	jG = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, c, f1)
	a = m.M
	ag = jG
cE:
	if ag != 0 {
		goto cF
	}
	be = 0
	aL = bd
	H = c
	aM = be
	aN = be
	aO = af
	aP = fZ
	aQ = be
	aR = be
	aS = G
	goto g
cD:
	jH = m.Env.PyObject_GetAttr(m, c, f1)
	a = m.M
	ag = jH
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f3 = m.Env.PyObject_VectorcallMethod(m, jJ, b+112, int32(-2147483644), int32(0))
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f4 {
		goto aR
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	if f5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	f6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f6 {
		goto aS
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f7
	if f7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f8 {
		goto aT
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	b8 = 0
	if f3 == b8 {
		goto aW
	}
	b9 = 0
	K = b9
	L = b8
	N = f3
	O = b9
	P = b9
	Q = af
	goto e
}
func Fn6066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ht, b, c0, hu, bd, c1, b0, c2, b1, c3, hv, hw, b2, c4, b3, c5 int32
	var be, hx, hy, hz, hA, hB, c6, b4, b5, c7, hC, c8, c9, b6, Z, aa int32
	var hD, hE, hF, hG, da, b7, bf, F, hH, hI, db, hJ, ab, dc, hK, hL int32
	var e, b8, aA, dd, de, d, b9, bg, aB, hM, hN, hO, hP, ca, df, G int32
	var dg, hQ, dh, hR, hS, hT, cb, di, dj, dk, hU, cc, hV, aC, dl, dm int32
	var hW, hX, hY, dn, p, hZ, do, h0, dp, h1, h2, f, bh, dq, dr, ds int32
	var h3, cd, h4, aD, dt, du, h5, h6, h7, dv, q, h8, h9, ce, cf, dw int32
	var dx, dy, dz, aE, dA, ac, dB, ia, ib, H, dC, dD, dE, dF, dG, ic int32
	var cg, id, aF, dH, dI, ie, ig, ih, dJ, r, ii, dK, ij, dL, ik, il int32
	var s, dM, dN, dO, im, in, ch, ci, dP, dQ, dR, dS, ad, aG, dT, dU int32
	var dV, ae, dW, dX, dY, dZ, d0, io, ip, cj, ck, d1, d2, d3, d4, af int32
	var I, d5, d6, d7, iq, J, d8, c, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, bi, ej, ek, el, em, cl, en, ir, cm, is, aH, eo, ep, it int32
	var iu, iv, eq, t, iw, er, ix, es, iy, iz, ag, cn, co, cp, cq, cr int32
	var et, eu, ev, ew, ex, iA, cs, iB, aI, ey, ez, iC, iD, iE, eA, u int32
	var iF, eB, iG, eC, iH, iI, ah, bj, eD, eE, eF, eG, eH, iJ, ct, iK int32
	var aJ, eI, eJ, iL, iM, iN, eK, v, iO, eL, iP, eM, iQ, iR, g, eN int32
	var eO, iS, eP, iT, eQ, iU, iV, K, iW, iX, cu, cv, eR, eS, eT, eU int32
	var eV, L, eW, ai, iY, N, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var cw, e7, e8, e9, fa, fb, iZ, i0, O, fc, i1, i2, aj, fd, fe, ff int32
	var fg, fh, cx, aK, h, fi, fj, i3, i4, i5, i6, w, i7, fk, i8, fl int32
	var i9, ja, i, jb, fm, fn, jc, fo, jd, fp, je, jf, x, jg, jh, ji int32
	var cy, cz, fq, fr, fs, ft, aL, fu, fv, P, jj, Q, fw, fx, fy, fz int32
	var fA, fB, fC, fD, jk, fE, jl, jm, jn, jo, jp, y, jq, fF, jr, fG int32
	var js, jt, j, ju, cA, fH, fI, jv, fJ, jw, fK, jx, jy, R, jz, jA int32
	var jB, cB, cC, fL, fM, fN, fO, fP, fQ, ak, bk, jC, S, fR, fS, fT int32
	var fU, fV, fW, fX, fY, cD, fZ, f0, f1, jD, jE, jF, jG, k, jH, f2 int32
	var bl, jI, jJ, jK, f3, z, f4, jL, jM, jN, f5, aM, f6, f7, jO, jP int32
	var cE, cF, f8, f9, ga, gb, aN, gc, cG, gd, aO, ge, gf, gg, gh, bm int32
	var cH, gi, gj, gk, aP, gl, cI, cJ, cK, gm, bn, bo, bp, bq, br, bs int32
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var bt, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, gP, cV, cW, cX, gQ, gR, gS, gT, gU, gV int32
	var cY, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, gW, gX, bE, bF, T int32
	var bG, bH, bI, bJ, bK, bL, gY, gZ, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var aQ, al, am, an, ao, ap, aq, ar, as, g0, g1, at, au, av, aw, ax int32
	var ay, az, aR, aS, aT, aU, aV, aW, aX, g2, g3, U, aY, aZ, a0, a1 int32
	var a2, g4, g5, a3, a4, a5, a6, a7, g6, g7, a8, bU, a9, ba, g8, cZ int32
	var g9, ha, l, n, o, hb, A, B, C, D, hc, hd, V, W, X, Y int32
	var he, hf, hg, hh, hi, hj, E, bV, hk, hl, bW, hm, hn, bb, bX, jQ int32
	var jR, jS, bY, ho, hp, bZ, hq, hr, hs, bc int32
	var jT int64
	_, _ = hz, jS
	ht = m.G0
	b = ht - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	c0 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hu
	jT = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jT
	if l3 == 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto d
	}
	if bd == 0 {
		goto E
	}
	c1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aM
	case 1:
		goto F
	case 2:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 79029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be + 27538
	hx = m.G15
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, be+124398, b)
	a = m.M
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bZ == 0 {
		goto k
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hq {
		goto k
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hr
	if hr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
k:
	hs = m.G1
	Fn5680(m, hs+78978, 1927, hs+3791)
	a = m.M
	bc = 0
f:
	m.G0 = b + 96
	return bc
d:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bY == 0 {
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ho {
		goto e
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hp
	if hp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX + 79029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX + 27538
	jQ = m.G15
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, bX+124398, b+32)
	a = m.M
	goto d
aP:
	bb = Z + 2
	goto b
aQ:
	bb = Z + 3
	goto b
g:
	b7 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[53])))
	db = 1
	hJ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[54])))
	ab = Fn5659(m, hI, b+80, db, hJ, db)
	a = m.M
	if ab != 0 {
		goto aR
	}
	dc = m.G1
	Fn5680(m, dc+78978, 1928, dc+3791)
	a = m.M
	E = 0
h:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bV == 0 {
		goto l
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hk {
		goto l
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hl
	if hl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bW == 0 {
		bc = E
		goto f
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hm {
		bc = E
		goto f
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hn
	if hn != 0 {
		bc = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bc = E
	goto f
G:
	c6 = (2 - l2) & 3
	if c6 == 0 {
		b6 = l2
		goto aS
	}
	b4 = l2
	b5 = b + 64 + l2<<2
	c7 = c6
aT:
	hC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if hC == 0 {
		bb = b4
		goto b
	}
	c8 = b4 + 1
	c9 = c7 + -1
	if c9 != 0 {
		b4 = c8
		b5 = b5 + 4
		c7 = c9
		goto aT
	}
	b6 = c8
aS:
	if uint32(l2+1) < 3 {
		goto g
	}
	Z = b6
	aa = b + 64 + b6<<2
aU:
	hD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if hD == 0 {
		bb = Z
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if hE != 0 {
		goto aV
	}
	bb = Z + 1
	goto b
aM:
	hA = m.G1
	hB = Fn5882(m, l3, c1, b+80, b+64, l2, bd, hA+79029)
	a = m.M
	if hB < 0 {
		goto d
	}
	goto G
E:
	if l2 != 2 {
		goto aO
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c4 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c5 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	goto g
F:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c3 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	hv = m.G1
	hw = Fn5882(m, l3, c1, b+80, b+64, l2, bd, hv+79029)
	a = m.M
	if hw < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto G
aN:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	goto F
aV:
	hF = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if hF == 0 {
		goto aP
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if hG == 0 {
		goto aQ
	}
	da = Z + 4
	if da != 2 {
		Z = da
		aa = aa + 16
		goto aU
	}
	goto g
aR:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[52])))
	e = Fn5660(m, ab, hL)
	a = m.M
	if e != 0 {
		goto a0
	}
	b8 = 0
	cn = ab
	co = b8
	cp = 1928
	cq = b8
	cr = b8
H:
	bn = cn
	bo = 0
	bp = co
	bq = cp
	br = cq
	bs = cr
m:
	gn = bn
	gp = bo
	gq = 0
	gr = bp
	gs = bq
	gt = br
	gu = bs
a1:
	gv = gn
	gw = 0
	gx = gp
	gy = gq
	gz = gr
	gA = gs
	gB = gt
	gC = gu
a2:
	gD = 0
	bt = gv
	gE = gw
	gF = gx
	gG = gy
	gH = gD
	gI = gD
	gJ = gz
	gK = gA
	gL = gB
	gM = gC
a3:
	gN = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gN {
		goto I
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gO
	if gO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
I:
	cL = gE
	cM = gF
	cN = gG
	cO = gH
	cP = gI
	cQ = gJ
	cR = gK
	cS = gM
	cT = gL
a4:
	cU = 0
	if cM == cU {
		bE = cU
		bF = cL
		T = cN
		bG = cO
		bH = cP
		bI = cQ
		bJ = cR
		bK = cS
		bL = cT
		goto n
	}
	bu = cU
	bv = cL
	bw = cM
	bx = cN
	by = cO
	bz = cP
	bA = cQ
	bB = cR
	bC = cS
	bD = cT
a5:
	gW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gW {
		bE = bu
		bF = bv
		T = bx
		bG = by
		bH = bz
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto n
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gX
	if gX != 0 {
		bE = bu
		bF = bv
		T = bx
		bG = by
		bH = bz
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	bE = bu
	bF = bv
	T = bx
	bG = by
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
n:
	if T == 0 {
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gY {
		goto o
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gZ
	if gZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	bM = bF
	bN = bE
	bO = bG
	bP = bH
	bQ = bI
	bR = bJ
	bS = bK
	bT = bL
J:
	if bM == 0 {
		at = bN
		au = bO
		av = bP
		aw = bQ
		ax = bR
		ay = bS
		az = bT
		goto i
	}
	al = bM
	am = bN
	an = bO
	ao = bP
	ap = bQ
	aq = bR
	ar = bS
	as = bT
p:
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g0 {
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		az = as
		goto i
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g1
	if g1 != 0 {
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		az = as
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	at = am
	au = an
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
i:
	if au == 0 {
		U = at
		aY = av
		aZ = aw
		a0 = ax
		a1 = ay
		a2 = az
		goto q
	}
	aR = at
	aS = au
	aT = av
	aU = aw
	aV = ax
	aW = ay
	aX = az
K:
	g2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g2 {
		U = aR
		aY = aT
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aX
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g3
	if g3 != 0 {
		U = aR
		aY = aT
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aX
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	U = aR
	aY = aT
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
q:
	if U == 0 {
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g4 {
		goto r
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g5
	if g5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if aY == 0 {
		a8 = aZ
		bU = a0
		a9 = a1
		ba = a2
		goto s
	}
	a3 = aY
	a4 = aZ
	a5 = a0
	a6 = a1
	a7 = a2
L:
	g6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g6 {
		a8 = a4
		bU = a5
		a9 = a6
		ba = a7
		goto s
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g7
	if g7 != 0 {
		a8 = a4
		bU = a5
		a9 = a6
		ba = a7
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a8 = a4
	bU = a5
	a9 = a6
	ba = a7
s:
	g8 = m.G1
	Fn5680(m, g8+78978, bU, g8+3791)
	a = m.M
	cZ = 0
	if e == cZ {
		V = cZ
		W = a8
		X = a9
		Y = ba
		goto t
	}
	A = cZ
	B = a8
	C = a9
	D = ba
c:
	hc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hc {
		V = A
		W = B
		X = C
		Y = D
		goto t
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hd
	if hd != 0 {
		V = A
		W = B
		X = C
		Y = D
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = A
	W = B
	X = C
	Y = D
t:
	if Y == 0 {
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < he {
		goto u
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hf
	if hf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if X == 0 {
		goto v
	}
	hg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hg {
		goto v
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hh
	if hh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if W == 0 {
		E = V
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hi {
		E = V
		goto h
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hj
	if hj != 0 {
		E = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = V
	goto h
a:
	hb = m.G1
	Fn5680(m, hb+78978, l, hb+3791)
	a = m.M
	A = 0
	B = n
	C = o
	D = d
	goto c
M:
	ha = 0
	l = g9
	n = ha
	o = ha
	goto a
N:
	g9 = 1931
	goto M
w:
	aQ = 0
	al = f
	am = aQ
	an = aQ
	ao = aQ
	ap = aQ
	aq = 1932
	ar = aQ
	as = d
	goto p
O:
	cY = 0
	bu = gQ
	bv = gR
	bw = gS
	bx = cY
	by = gT
	bz = gU
	bA = cY
	bB = gV
	bC = cY
	bD = d
	goto a5
x:
	gQ = cV
	gR = f
	gS = H
	gT = 0
	gU = cW
	gV = cX
	goto O
P:
	gP = 0
	cV = gP
	cW = gP
	cX = 1932
	goto x
j:
	l = 1934
	n = 0
	o = c
	goto a
a6:
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		goto Q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto R
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	if bf == ag {
		goto S
	}
	ex = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[55])))
	cs = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[56])))
	iB = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cs, iB)
	a = m.M
	if aI == 0 {
		goto a7
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ey {
		u = aI
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey + 1
	u = aI
T:
	iF = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[57])))
	iG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eC == 0 {
		goto a8
	}
	iH = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, u, eB)
	a = m.M
	ah = iH
a9:
	if ah != 0 {
		goto ba
	}
	bj = 0
	al = u
	am = bj
	an = bj
	ao = bj
	ap = bj
	aq = 1934
	ar = c
	as = d
	goto p
a0:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
	if aA == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	dd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		g9 = 1930
		goto M
	}
	b9 = 1930
	bg = 0
	aB = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[58])))
	hN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[59])))
	hO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[55])))
	hP = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[60])))
	ca = Fn5668(m, aB+855032, bg, hM, bg, hN, hO, hP)
	a = m.M
	if ca == 0 {
		df = 0
		cn = d
		co = df
		cp = b9
		cq = bg
		cr = df
		goto H
	}
	G = m.Env.PyList_New(m, int32(1))
	a = m.M
	if G == 0 {
		dg = 0
		bn = d
		bo = ca
		bp = dg
		bq = b9
		br = bg
		bs = dg
		goto m
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = ca
	dh = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[61])))
	hT = m.Env.PyDict_SetItem(m, d, hS, G)
	a = m.M
	if !(dh <= hT) {
		cb = 0
		gn = d
		gp = cb
		gq = G
		gr = cb
		gs = b9
		gt = dh
		gu = cb
		goto a1
	}
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto V
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
V:
	dk = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[55])))
	cc = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[62])))
	hV = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hU, cc, hV)
	a = m.M
	if aC == 0 {
		goto bb
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dl {
		p = aC
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dl + 1
	p = aC
W:
	hZ = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[63])))
	h0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dp == 0 {
		goto bc
	}
	h1 = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, p, do)
	a = m.M
	f = h1
bd:
	if f != 0 {
		goto be
	}
	bh = 0
	gQ = bh
	gR = bh
	gS = p
	gT = bh
	gU = bh
	gV = 1931
	goto O
bb:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bf
	}
	hW = m.G22
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dm, hX)
	a = m.M
	if hY == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	dn = Fn5683(m, cc)
	a = m.M
	if dn == 0 {
		goto N
	}
	p = dn
	goto W
bc:
	h2 = m.Env.PyObject_GetAttr(m, p, do)
	a = m.M
	f = h2
	goto bd
be:
	dq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	ds = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[55])))
	cd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[64])))
	h4 = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, h3, cd, h4)
	a = m.M
	if aD == 0 {
		goto bg
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dt {
		q = aD
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dt + 1
	q = aD
Y:
	h8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h9 = m.G12
	if h8 == h9 {
		goto bh
	}
	aE = q
	dA = b + 84
	ac = 0
	dB = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ib
	H = Fn5667(m, aE, dA, dB)
	a = m.M
	if ac == 0 {
		goto z
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto z
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	dE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dE {
		goto Z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dF
	if dF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Z:
	if H == 0 {
		goto w
	}
	dG = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[55])))
	cg = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[62])))
	id = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ic, cg, id)
	a = m.M
	if aF == 0 {
		goto bj
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dH {
		r = aF
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH + 1
	r = aF
aa:
	ii = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[66])))
	ij = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if dL == 0 {
		goto bk
	}
	ik = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, r, dK)
	a = m.M
	s = ik
bl:
	dM = 1932
	if s != 0 {
		goto bm
	}
	cV = r
	cW = 0
	cX = dM
	goto x
bg:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bn
	}
	h5 = m.G22
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_GivenExceptionMatches(m, du, h6)
	a = m.M
	if h7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	dv = Fn5683(m, cd)
	a = m.M
	if dv == 0 {
		goto w
	}
	q = dv
	goto Y
bh:
	ce = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dw {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dw + 1
bo:
	dx = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dx {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dx + 1
bp:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	aE = ce
	dA = b + 80
	ac = cf
	dB = 2
	goto bi
bj:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bq
	}
	ie = m.G22
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dI, ig)
	a = m.M
	if ih == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dJ = Fn5683(m, cg)
	a = m.M
	if dJ == 0 {
		goto P
	}
	r = dJ
	goto aa
bk:
	il = m.Env.PyObject_GetAttr(m, r, dK)
	a = m.M
	s = il
	goto bl
bm:
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	im = *(*int32)(unsafe.Add(a, uint32(s)+4))
	in = m.G12
	if im == in {
		goto br
	}
	ad = 0
	aG = s
	dT = b + 84
	dU = -2147483648
bs:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = Fn5667(m, aG, dT, dU)
	a = m.M
	if ad == dV {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dY {
		goto ad
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ
	if dZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ad:
	if ae != 0 {
		goto bt
	}
	d0 = 0
	cV = d0
	cW = d0
	cX = dM
	goto x
br:
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dP {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dP + 1
bu:
	dQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dQ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dQ + 1
bv:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dS
	if dS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	ad = ci
	aG = ch
	dT = b + 80
	dU = 1
	goto bs
bt:
	io = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ip = m.G12
	if io == ip {
		goto bw
	}
	af = f
	I = 0
	d5 = -2147483647
	d6 = b + 80 | 4
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	d7 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iq
	J = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[68])))
	if J == 0 {
		ej = af
		ek = H
		el = I
		em = ae
		goto by
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d8 + 1
bz:
	c = m.Env.PyObject_Vectorcall(m, af, d6, d5, J)
	a = m.M
	if I == 0 {
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ea
	if ea != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	eb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eb {
		goto af
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ec
	if ec != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		goto ag
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee
	if ee != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto ah
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	eh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eh {
		goto ai
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ei
	if ei != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	if c != 0 {
		goto bA
	}
	bi = 0
	ej = bi
	ek = bi
	el = bi
	em = bi
by:
	cl = 0
	cL = ej
	cM = ek
	cN = el
	cO = em
	cP = cl
	cQ = cl
	cR = 1931
	cS = cl
	cT = d
	goto a4
bw:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < d1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = d1 + 1
bB:
	d2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < d2 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = d2 + 1
bC:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d3 {
		goto aj
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d4
	if d4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	af = cj
	I = ck
	d5 = 2
	d6 = b + 80
	goto bx
bA:
	en = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[55])))
	cm = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[69])))
	is = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cm, is)
	a = m.M
	if aH == 0 {
		goto bD
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eo {
		t = aH
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eo + 1
	t = aH
ak:
	iw = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[57])))
	ix = *(*int32)(unsafe.Add(a, uint32(t)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if es == 0 {
		goto bE
	}
	iy = m.T0[es].(func(*base.Module, int32, int32) int32)(m, t, er)
	a = m.M
	ag = iy
bF:
	if ag != 0 {
		goto a6
	}
	cn = t
	co = 0
	cp = 1934
	cq = d
	cr = c
	goto H
bD:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto bG
	}
	it = m.G22
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, ep, iu)
	a = m.M
	if iv == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	eq = Fn5683(m, cm)
	a = m.M
	if eq == 0 {
		goto j
	}
	t = eq
	goto ak
bE:
	iz = m.Env.PyObject_GetAttr(m, t, er)
	a = m.M
	ag = iz
	goto bF
al:
	l = 1936
	n = 0
	o = c
	goto a
C:
	gm = 0
	aR = gm
	aS = cI
	aT = gm
	aU = cJ
	aV = cK
	aW = c
	aX = d
	goto K
bH:
	fb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fb + 1
bI:
	iZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	i0 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[70])))
	if O != 0 {
		goto bJ
	}
	fh = F
bK:
	cx = 0
	at = cx
	au = fh
	av = cx
	aw = cx
	ax = 1940
	ay = c
	az = d
	goto i
S:
	eH = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[55])))
	ct = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[62])))
	iK = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, ct, iK)
	a = m.M
	if aJ == 0 {
		goto bL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		v = aJ
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eI + 1
	v = aJ
am:
	iO = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[71])))
	iP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if eM == 0 {
		goto bM
	}
	iQ = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, v, eL)
	a = m.M
	g = iQ
bN:
	if g != 0 {
		goto bO
	}
	a3 = v
	a4 = 0
	a5 = 1936
	a6 = c
	a7 = d
	goto L
a7:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto bP
	}
	iC = m.G22
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, ez, iD)
	a = m.M
	if iE == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	eA = Fn5683(m, cs)
	a = m.M
	if eA == 0 {
		goto j
	}
	u = eA
	goto T
a8:
	iI = m.Env.PyObject_GetAttr(m, u, eB)
	a = m.M
	ah = iI
	goto a9
ba:
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		goto an
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	eF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eF {
		goto ao
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG
	if eG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	if bf != ah {
		goto bH
	}
	goto S
bL:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto bQ
	}
	iL = m.G22
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, eJ, iM)
	a = m.M
	if iN == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eK = Fn5683(m, ct)
	a = m.M
	if eK == 0 {
		goto al
	}
	v = eK
	goto am
bM:
	iR = m.Env.PyObject_GetAttr(m, v, eL)
	a = m.M
	g = iR
	goto bN
bO:
	eN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eN {
		goto ap
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eO
	if eO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	iS = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[72])))
	iT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eQ == 0 {
		goto bR
	}
	iU = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, e, eP)
	a = m.M
	K = iU
bS:
	if K != 0 {
		goto bT
	}
	cI = g
	cJ = 0
	cK = 1937
	goto C
bR:
	iV = m.Env.PyObject_GetAttr(m, e, eP)
	a = m.M
	K = iV
	goto bS
bT:
	iW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iX = m.G12
	if iW == iX {
		goto bU
	}
	eV = b + 80 | 4
	L = 0
	eW = -2147483647
	ai = g
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	iY = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[73])))
	if N == 0 {
		e7 = L
		e8 = ai
		e9 = K
		goto bW
	}
	eX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eX + 1
bX:
	eY = m.Env.PyObject_Vectorcall(m, ai, eV, eW, N)
	a = m.M
	if L == 0 {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto aq
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	e3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e3 {
		goto ar
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e4
	if e4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e5 {
		goto as
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e6
	if e6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	if eY != 0 {
		goto bY
	}
	cw = 0
	e7 = cw
	e8 = cw
	e9 = cw
bW:
	fa = 0
	bM = e7
	bN = fa
	bO = e8
	bP = e9
	bQ = fa
	bR = 1936
	bS = c
	bT = d
	goto J
bU:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eR {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eR + 1
bZ:
	eS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eS {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eS + 1
b0:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	eV = b + 80
	L = cv
	eW = 2
	ai = cu
	goto bV
bY:
	A = eY
	B = 0
	C = c
	D = d
	goto c
b1:
	aK = 0
	h = Fn5877(m, aj, aK, aK)
	a = m.M
	if h != 0 {
		goto b2
	}
	bn = aj
	bo = aK
	bp = 0
	bq = 1943
	br = d
	bs = c
	goto m
bJ:
	fc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = fc + 1
b3:
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[74])))
	aj = m.Env.PyObject_VectorcallMethod(m, i2, b+80, int32(-2147483646), O)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fd {
		goto au
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fe
	if fe != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ff {
		goto av
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fg
	if fg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	if aj != 0 {
		goto b1
	}
	fh = 0
	goto bK
b2:
	fi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aw:
	i3 = m.G27
	if h != i3 {
		goto b4
	}
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[62])))
	i6 = m.G27
	w = Fn5661(m, i5)
	a = m.M
	if w != 0 {
		goto b5
	}
	l = 1945
	n = i6
	o = c
	goto a
ax:
	bn = k
	bo = aK
	bp = h
	bq = f2
	br = d
	bs = c
	goto m
b6:
	gk = 1945
	aP = 0
	gl = m.G27
	if aL == aP {
		aR = aP
		aS = x
		aT = P
		aU = gl
		aV = gk
		aW = c
		aX = d
		goto K
	}
	bt = aL
	gE = aP
	gF = aP
	gG = aP
	gH = x
	gI = P
	gJ = gl
	gK = gk
	gL = d
	gM = c
	goto a3
b4:
	jm = m.G31
	if h != jm {
		goto b7
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[62])))
	jp = m.G31
	y = Fn5661(m, jo)
	a = m.M
	if y != 0 {
		goto b8
	}
	l = 1949
	n = jp
	o = c
	goto a
b5:
	i7 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[71])))
	i8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fl == 0 {
		goto b9
	}
	i9 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, w, fk)
	a = m.M
	i = i9
ca:
	jb = m.G27
	if i != 0 {
		goto cb
	}
	cI = w
	cJ = jb
	cK = 1945
	goto C
b9:
	ja = m.Env.PyObject_GetAttr(m, w, fk)
	a = m.M
	i = ja
	goto ca
cb:
	fm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fm {
		goto ay
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fn
	if fn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	jc = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[75])))
	jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fp == 0 {
		goto cc
	}
	je = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, e, fo)
	a = m.M
	x = je
cd:
	jg = m.G27
	if x != 0 {
		goto ce
	}
	a3 = i
	a4 = jg
	a5 = 1946
	a6 = c
	a7 = d
	goto L
cc:
	jf = m.Env.PyObject_GetAttr(m, e, fo)
	a = m.M
	x = jf
	goto cd
ce:
	jh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ji = m.G12
	if jh == ji {
		goto cf
	}
	aL = 0
	fu = -2147483647
	fv = b + 80 | 4
	P = i
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	jj = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[73])))
	if Q == 0 {
		goto b6
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fw + 1
ch:
	fx = m.Env.PyObject_Vectorcall(m, P, fv, fu, Q)
	a = m.M
	Fn5630(m, aL)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fy {
		goto az
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fz
	if fz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	fA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fA {
		goto aA
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fB
	if fB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto aB
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fD
	if fD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aB:
	jk = m.G27
	if fx != 0 {
		A = fx
		B = jk
		C = c
		D = d
		goto c
	}
	fE = m.G1
	Fn5680(m, fE+78978, 1945, fE+3791)
	a = m.M
	jl = m.G27
	A = 0
	B = jl
	C = c
	D = d
	goto c
cf:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fq + 1
ci:
	fr = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fr + 1
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fs {
		goto aC
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	if ft != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aC:
	aL = cz
	fu = 2
	fv = b + 80
	P = cy
	goto cg
b7:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[76])))
	k = Fn5661(m, jG)
	a = m.M
	if k != 0 {
		goto ck
	}
	l = 1953
	n = h
	o = c
	goto a
b8:
	jq = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[71])))
	jr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if fG == 0 {
		goto cl
	}
	js = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, y, fF)
	a = m.M
	j = js
cm:
	ju = m.G31
	if j != 0 {
		goto cn
	}
	cA = 0
	al = y
	am = cA
	an = cA
	ao = cA
	ap = ju
	aq = 1949
	ar = c
	as = d
	goto p
cl:
	jt = m.Env.PyObject_GetAttr(m, y, fF)
	a = m.M
	j = jt
	goto cm
cn:
	fH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fH {
		goto aD
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	jv = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[77])))
	jw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fK == 0 {
		goto co
	}
	jx = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, e, fJ)
	a = m.M
	R = jx
cp:
	jz = m.G31
	if R != 0 {
		goto cq
	}
	cI = j
	cJ = jz
	cK = 1950
	goto C
co:
	jy = m.Env.PyObject_GetAttr(m, e, fJ)
	a = m.M
	R = jy
	goto cp
cq:
	jA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jB = m.G12
	if jA == jB {
		goto cr
	}
	fP = b + 80 | 4
	fQ = -2147483647
	ak = j
	bk = 0
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	jC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[73])))
	if S == 0 {
		fZ = R
		f0 = ak
		f1 = bk
		goto ct
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fR + 1
cu:
	fS = m.Env.PyObject_Vectorcall(m, ak, fP, fQ, S)
	a = m.M
	Fn5630(m, bk)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fT {
		goto aE
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fU
	if fU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	fV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	fX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fX {
		goto aG
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fY
	if fY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aG:
	if fS != 0 {
		goto cv
	}
	cD = 0
	fZ = cD
	f0 = cD
	f1 = cD
ct:
	jD = m.G31
	bM = fZ
	bN = 0
	bO = f0
	bP = f1
	bQ = jD
	bR = 1949
	bS = c
	bT = d
	goto J
cr:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fL {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fL + 1
cw:
	fM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fM {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fM + 1
cx:
	fN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fN {
		goto aH
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fO
	if fO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	fP = b + 80
	fQ = 2
	ak = cB
	bk = cC
	goto cs
cv:
	jE = m.G31
	A = fS
	B = jE
	C = c
	D = d
	goto c
ck:
	jH = m.G1
	f2 = 1953
	bl = m.Env.PyObject_Repr(m, bf)
	a = m.M
	if bl == 0 {
		goto ax
	}
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[78])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	jK = m.G27
	if jJ == jK {
		z = bl
		goto cy
	}
	f3 = Fn6003(m, bl, jI)
	a = m.M
	if f3 == 0 {
		goto ax
	}
	z = f3
cy:
	f4 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	jN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aM = Fn5891(m, b+80, 3, jN+45, f5<<25>>31+int32(uint32(f5)>>2)&7)
	a = m.M
	if aM == 0 {
		gv = k
		gw = z
		gx = aK
		gy = 0
		gz = h
		gA = f2
		gB = d
		gC = c
		goto a2
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f6 {
		goto aI
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f7
	if f7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	jO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jP = m.G12
	if jO == jP {
		goto cz
	}
	aN = k
	gc = b + 76
	cG = 0
	gd = -2147483647
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	aO = Fn5667(m, aN, gc, gd)
	a = m.M
	Fn5630(m, cG)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ge {
		goto aJ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gf
	if gf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aK:
	bm = 1953
	if aO == 0 {
		l = bm
		n = h
		o = c
		goto a
	}
	cH = 0
	Fn5715(m, aO, cH, cH, cH)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gi {
		l = bm
		n = h
		o = c
		goto a
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gj
	if gj != 0 {
		l = bm
		n = h
		o = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	l = bm
	n = h
	o = c
	goto a
cz:
	cE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f8 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = f8 + 1
cB:
	f9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < f9 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = f9 + 1
cC:
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	aN = cE
	gc = b + 72
	cG = cF
	gd = 2
	goto cA
}
func Fn7224(m *base.Module, l0 int32) int32 {
	a := m.M
	var eQ, e, eR, bt, eS, eT, eU, bu, bv, aC, aQ, bw, bx, by, bz, bA int32
	var bB, aR, eV, eW, eX, eY, aS, bC, aT, bD, eZ, bE, aU, e0, bF, e1 int32
	var bG, bH, bI, bJ, bK, bL, bM, aV, o, ag, bN, bO, aW, e2, e3, O int32
	var aD, G, e4, e5, bP, bQ, e6, bR, bS, aX, ah, e7, e8, aY, aE, aZ int32
	var a0, aF, aG, a1, aH, a2, a3, e9, fa, bT, bU, aI, fb, aJ, bV, bW int32
	var fc, bX, bY, fd, H, bZ, fe, b0, ff, b1, fg, b2, fh, b3, fi, b4 int32
	var fj, b5, b6, b7, a4, a5, a6, fk, fl, fm, b8, fn, b9, fo, ca, fp int32
	var fq, cb, ai, cc, cd, ce, cf, fr, fs, cg, ft, fu, fv, fw, a7, fx int32
	var fy, fz, fA, a8, fB, fC, ch, fD, fE, fF, fG, fH, fI, fJ, P, fK int32
	var fL, aK, Q, ci, cj, fM, fN, fO, ck, cl, cm, fP, a9, fQ, I, cn int32
	var fR, co, R, fS, fT, fU, cp, cq, cr, cs, aj, fV, fW, fX, ba, fY int32
	var i, ak, ct, cu, cv, cw, y, cx, S, fZ, f0, f1, cy, cz, T, f2 int32
	var f3, f4, cA, cB, U, f5, f6, f7, cC, cD, V, f8, f9, ga, cE, cF int32
	var W, gb, gc, gd, cG, cH, cI, cJ, bb, ge, gf, bc, gg, z, cK, cL int32
	var aL, cM, X, gh, gi, gj, cN, cO, Y, gk, gl, gm, cP, cQ, cR, cS int32
	var bd, gn, gp, cT, gq, J, cU, gr, cV, Z, gs, gt, gu, cW, cX, cY int32
	var cZ, be, gv, gw, c0, gx, K, c1, gy, c2, aa, gz, gA, gB, c3, c4 int32
	var c5, c6, bf, gC, gD, c7, gE, L, c8, gF, c9, ab, gG, gH, gI, da int32
	var db, dc, dd, gJ, gK, A, gL, gM, gN, gO, de, df, dg, dh, di, dj int32
	var gP, bg, gQ, N, dk, gR, dl, ac, gS, gT, gU, dm, dn, do, dp, v int32
	var dq, bh, dr, gV, gW, gX, ds, gY, gZ, g0, al, g1, g2, g3, g4, C int32
	var g5, am, dt, du, g6, g7, g8, dv, dw, p, dx, aM, dy, g9, ha, hb int32
	var dz, dA, hc, hd, he, bi, dB, hf, hg, hh, an, hi, hj, hk, hl, B int32
	var hm, hn, bj, dC, ao, dD, dE, ho, hp, hq, dF, dG, q, dH, aN, dI int32
	var hr, hs, ht, dJ, dK, hu, hv, hw, dL, hx, hy, hz, ap, hA, hB, hC int32
	var hD, D, hE, aq, dM, dN, hF, hG, hH, dO, dP, dQ, hI, hJ, ar, hK int32
	var hL, ad, dR, dS, dT, dU, hM, hN, hO, dV, dW, l, dX, ae, dY, hP int32
	var hQ, hR, dZ, d0, hS, hT, hU, d1, hV, hW, hX, as, hY, hZ, h0, h1 int32
	var r, h2, h3, h4, d2, d3, h5, h6, d4, h7, h8, at, d5, h9, ia, ib int32
	var d6, d7, n, aO, d8, ic, id, ie, d9, ig, ih, ii, ea, ij, ik, il int32
	var au, im, in, io, ip, s, iq, ir, is, eb, ec, bk, it, iu, ed, iv int32
	var iw, av, ee, ef, ix, iy, iz, eg, eh, w, ei, bl, ej, iA, iB, iC int32
	var ek, iD, iE, iF, aw, iG, iH, iI, iJ, E, iK, ax, el, iL, iM, iN int32
	var em, en, x, bm, eo, iO, iP, iQ, ep, iR, iS, iT, ay, iU, iV, iW int32
	var iX, F, iY, az, eq, er, iZ, i0, i1, es, et, af, eu, ev, i2, i3 int32
	var i4, ew, ex, d, f, g, ey, ez, aA, aB, j, k, h, eA, eB, t int32
	var u, eC, eD, eE, bn, bo, eF, eG, i5, i6, i7, bp, bq, eH, eI, eJ int32
	var eK, b, c, i8, eL, i9, ja, br, eM, aP, jb, eN, eO, jc, jd, je int32
	var jf, jg, jh, eP, bs int32
	var ji int64
	_, _, _, _, _, _, _, _ = eZ, g5, hm, hE, h2, iq, iK, iY
	eQ = m.G0
	e = eQ - 256
	m.G0 = e
	eR = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[81])))
	if bt == 0 {
		goto ad
	}
	if bt != l0 {
		goto ae
	}
	bs = 0
q:
	m.G0 = e + 256
	return bs
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bu {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bu + 1
af:
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[81]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[82]))) = aC
	aQ = 0
	if aC != 0 {
		goto ag
	}
	b = aQ
	c = 1
a:
	i8 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[81])))
	if eL == 0 {
		goto ah
	}
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[82])))
	if b^1|base.B2i32(ja == 0) != 0 {
		aP = eL
		goto ai
	}
	br = m.G1
	Fn7238(m, br+22204, c, br+2193)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[81])))
	if eM == 0 {
		goto f
	}
	aP = eM
ai:
	jb = m.G1
	*(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[81]))) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eN {
		goto f
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO
	if eO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
f:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[81])))
	if jh != 0 {
		goto aj
	}
	eP = -1
ak:
	bs = eP
	goto q
ae:
	eS = m.G1
	eT = m.G6
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+119938)
	a = m.M
	bs = -1
	goto q
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bw + 1
al:
	bx = m.G1
	by = m.Env.PyImport_AddModuleRef(m, bx+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[83]))) = by
	if by == 0 {
		b = aQ
		c = 1
		goto a
	}
	bz = m.G1
	bA = m.Env.PyImport_AddModuleRef(m, bz+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[84]))) = bA
	if bA == 0 {
		b = aQ
		c = 1
		goto a
	}
	bB = 0
	aR = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[81])))
	eW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[83])))
	eX = m.Env.PyObject_SetAttrString(m, eV, aR+95542, eW)
	a = m.M
	if !(bB <= eX) {
		b = bB
		c = 1
		goto a
	}
	eY = m.G7
	aS = *(*int32)(unsafe.Add(a, uint32(eY)))
	if aS&-65536 == 51314688 {
		goto am
	}
	bC = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(aS) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(aS)>>(uint(bC)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aT + 22209
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aT + 54148
	bD = e + 48
	eZ = m.Env.PyOS_snprintf(m, bD, int32(200), aT+72410, e+bC)
	a = m.M
	bE = 1
	aU = 0
	e0 = m.Env.PyErr_WarnEx(m, aU, bD, bE)
	a = m.M
	if e0 < aU {
		b = aU
		c = bE
		goto a
	}
am:
	bF = 0
	e1 = m.G1
	bG = m.Env.PyTuple_New(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[85]))) = bG
	if bG == 0 {
		b = bF
		c = 1
		goto a
	}
	bH = 0
	bI = m.G1
	bJ = m.Env.PyBytes_FromStringAndSize(m, bI+124857, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[86]))) = bJ
	if bJ == 0 {
		b = bH
		c = 1
		goto a
	}
	bK = 0
	bL = m.G1
	bM = m.Env.PyUnicode_FromStringAndSize(m, bL+124857, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[87]))) = bM
	if bM == 0 {
		b = bK
		c = 1
		goto a
	}
	aV = 0
	o = m.Env.PyBytes_FromStringAndSize(m, aV, int32(1760))
	a = m.M
	if o == aV {
		b = aV
		c = 1
		goto a
	}
	ag = o + 16
	bN = 0
	bO = bN
	aW = bN
an:
	e2 = m.G1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+480848+aW))))
	O = bO
	aD = e3 | 65280
	G = aW + 1
ao:
	if aD&1 == 0 {
		goto ap
	}
	e4 = m.G1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+480848+G))))
	*(*uint8)(unsafe.Add(a, uint32(ag+O))) = uint8(e5)
	bP = 1
	aF = O + bP
	aG = G + bP
aq:
	if 1760 <= uint32(aF) {
		goto ar
	}
	if aD&512 == 0 {
		bO = aF
		aW = aG
		goto an
	}
	O = aF
	aD = int32(uint32(aD) >> 1)
	G = aG
	goto ao
ar:
	if aG != 1258 {
		goto as
	}
	a1 = 0
	aH = a1
	a2 = a1
	a3 = a1
at:
	e9 = m.G1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+480480+aH))))
	bT = fa & 63
	bU = 0
	aI = m.Env.PyUnicode_DecodeUTF8(m, ag+a2, bT, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aI
	if aI == bU {
		aJ = aI
		goto r
	}
	if uint32(a3) < 27 {
		aJ = aI
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aJ = fb
r:
	if aJ != 0 {
		goto au
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	b = 0
	c = 1
	goto a
ap:
	bQ = G + 2
	e6 = m.G1
	bR = e6 + 480848 + G
	bS = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	aX = bS & 255
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bR+1))))
	if bS <= -1 {
		goto av
	}
	aY = bQ
	aE = ah
	aZ = aX
t:
	a0 = aE + 3
	if a0 == 0 {
		goto aw
	}
	base.MemoryCopy(m, ag+O, ag+(O-(aZ+aE))+-3, a0)
aw:
	aF = a0 + O
	aG = aY
	goto aq
av:
	if !(base.I32_extend8_s(ah) < 0) {
		aY = bQ
		aE = ah & 31
		aZ = ah<<2&384 + aX
		goto t
	}
	e7 = m.G1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+480848+G+2))))
	aY = G + 3
	aE = e8
	aZ = ah<<7&16256 + aX
	goto t
u:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	b = eJ
	c = eK
	goto a
as:
	i5 = m.G1
	i6 = m.G6
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	m.Env.PyErr_SetString(m, i7, i5+71391)
	a = m.M
	bp = 1
	bq = 0
	eH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eH {
		b = bq
		c = bp
		goto a
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eI
	if eI != 0 {
		b = bq
		c = bp
		goto a
	}
	eJ = bq
	eK = bp
	goto u
ax:
	fd = m.G1
	H = ag + bX
	bZ = m.Env.PyBytes_FromStringAndSize(m, H, int32(108))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[88]))) = bZ
	if bZ == 0 {
		goto g
	}
	fe = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, H+108, int32(172))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[89]))) = b0
	if b0 == 0 {
		goto g
	}
	ff = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, H+280, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[90]))) = b1
	if b1 == 0 {
		goto g
	}
	fg = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, H+343, int32(91))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[91]))) = b2
	if b2 == 0 {
		goto g
	}
	fh = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, H+434, int32(160))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[92]))) = b3
	if b3 == 0 {
		goto g
	}
	fi = m.G1
	b4 = m.Env.PyBytes_FromStringAndSize(m, H+594, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[93]))) = b4
	if b4 == 0 {
		goto g
	}
	fj = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, H+666, int32(120))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[94]))) = b5
	if b5 == 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	a4 = 128
ay:
	a5 = 1
	a6 = 0
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk+1012340+a4)))
	fm = m.Env.PyObject_Hash(m, fl)
	a = m.M
	if fm == -1 {
		b = a6
		c = a5
		goto a
	}
	b8 = a4 + 4
	if b8 != 516 {
		a4 = b8
		goto ay
	}
	fn = m.G1
	b9 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[95]))) = b9
	if b9 == 0 {
		b = a6
		c = a5
		goto a
	}
	fo = m.G1
	ca = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[96]))) = ca
	if ca == 0 {
		b = a6
		c = a5
		goto a
	}
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp != 0 {
		goto d
	}
	fq = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = fq
	cb = 1
	ai = m.Env.PyTuple_Pack(m, cb, e)
	a = m.M
	if ai == 0 {
		goto az
	}
	cc = m.G1
	cd = Fn7225(m, 0, cc+871200, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[97]))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ce {
		cg = cd
		goto aA
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf
	if cf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[97])))
	cg = fs
aA:
	if cg != 0 {
		goto w
	}
az:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto w
	}
	b = cb
	c = 1
	goto a
au:
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(fc+1012340+aH+128))) = aJ
	bX = a2 + bT
	bY = a3 + 1
	if bY != 90 {
		aH = aH + 4
		a2 = bX
		a3 = bY
		goto at
	}
	goto ax
g:
	bn = 1
	bo = 0
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eF {
		b = bo
		c = bn
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eG
	if eG == 0 {
		eJ = bo
		eK = bn
		goto u
	}
	b = bo
	c = bn
	goto a
d:
	eE = 1
	b = eE
	c = eE
	goto a
w:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto d
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[98])))
	if fw == 0 {
		goto aC
	}
	a7 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[81])))
	fy = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[99])))
	fz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[100])))
	fA = m.Env.PyObject_SetAttr(m, fx, fy, fz)
	a = m.M
	if fA < 0 {
		goto d
	}
aC:
	a8 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a8 == 0 {
		goto d
	}
	fB = m.G1
	fC = m.Env.PyDict_GetItemString(m, a8, fB+22209)
	a = m.M
	if fC != 0 {
		goto aD
	}
	ch = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[81])))
	fE = m.Env.PyDict_SetItemString(m, a8, ch+22209, fD)
	a = m.M
	if fE < 0 {
		goto d
	}
aD:
	fF = Fn7226(m)
	a = m.M
	if fF < 0 {
		goto d
	}
	fG = Fn7227(m)
	a = m.M
	if fG < 0 {
		goto d
	}
	fH = Fn7228(m)
	a = m.M
	if fH < 0 {
		goto d
	}
	fI = Fn7229(m)
	a = m.M
	if fI < 0 {
		goto d
	}
	fJ = Fn7230(m)
	a = m.M
	if fJ < 0 {
		goto d
	}
	P = 1
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[101])))
	aK = 0
	Q = Fn7231(m, fL, aK, aK, aK, aK)
	a = m.M
	if Q == 0 {
		b = P
		c = 5
		goto a
	}
	ci = 0
	cj = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[82])))
	fN = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[101])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, Q)
	a = m.M
	if ci <= fO {
		goto aE
	}
	d = Q
	f = 5
	g = ci
b:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if g == 0 {
		b = P
		c = f
		goto a
	}
	aA = f
	aB = g
h:
	j = aA
	k = 0
	h = aB
c:
	eA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eA {
		goto y
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eB
	if eB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if k == 0 {
		b = P
		c = j
		goto a
	}
	t = j
	u = k
e:
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		b = P
		c = t
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		b = P
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = P
	c = t
	goto a
aE:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	cm = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fP
	a9 = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[103])))
	I = Fn7231(m, fQ, e+48, 1, a9, a9)
	a = m.M
	if I == 0 {
		b = 1
		c = 6
		goto a
	}
	cn = 6
	fR = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[102])))
	R = Fn7232(m, I, co)
	a = m.M
	if R == 0 {
		d = I
		f = cn
		g = a9
		goto b
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[82])))
	fU = m.Env.PyDict_SetItem(m, fT, co, R)
	a = m.M
	if !(0 <= fU) {
		d = I
		f = cn
		g = R
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	cr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cr {
		goto B
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cs
	if cs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aj = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = fX
	ji = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = ji
	ba = 0
	fY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[108])))
	i = Fn7231(m, fY, e+48, 5, ba, ba)
	a = m.M
	if i == 0 {
		b = 1
		c = 7
		goto a
	}
	ak = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	cu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[107])))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[106])))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[105])))
	y = 7
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[104])))
	S = Fn7232(m, i, cx)
	a = m.M
	if S == 0 {
		d = i
		f = y
		g = ba
		goto b
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[82])))
	f1 = m.Env.PyDict_SetItem(m, f0, cx, S)
	a = m.M
	if !(0 <= f1) {
		d = i
		f = y
		g = S
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	T = Fn7232(m, i, cw)
	a = m.M
	if T == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[82])))
	f4 = m.Env.PyDict_SetItem(m, f3, cw, T)
	a = m.M
	if f4 < 0 {
		d = i
		f = y
		g = T
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cA {
		goto D
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cB
	if cB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	U = Fn7232(m, i, cv)
	a = m.M
	if U == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[82])))
	f7 = m.Env.PyDict_SetItem(m, f6, cv, U)
	a = m.M
	if f7 < 0 {
		d = i
		f = y
		g = U
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto E
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	V = Fn7232(m, i, cu)
	a = m.M
	if V == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[82])))
	ga = m.Env.PyDict_SetItem(m, f9, cu, V)
	a = m.M
	if ga < 0 {
		d = i
		f = y
		g = V
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	W = Fn7232(m, i, ct)
	a = m.M
	if W == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[82])))
	gd = m.Env.PyDict_SetItem(m, gc, ct, W)
	a = m.M
	if gd < 0 {
		d = i
		f = y
		g = W
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bb = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gf
	bc = 0
	gg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[112])))
	z = Fn7231(m, gg, e+48, 2, bc, bc)
	a = m.M
	if z == 0 {
		b = 1
		c = 9
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[111])))
	aL = 9
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[110])))
	X = Fn7232(m, z, cM)
	a = m.M
	if X == 0 {
		d = z
		f = aL
		g = bc
		goto b
	}
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[82])))
	gj = m.Env.PyDict_SetItem(m, gi, cM, X)
	a = m.M
	if !(0 <= gj) {
		d = z
		f = aL
		g = X
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cO
	if cO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	Y = Fn7232(m, z, cL)
	a = m.M
	if Y == 0 {
		d = z
		f = aL
		g = 0
		goto b
	}
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[82])))
	gm = m.Env.PyDict_SetItem(m, gl, cL, Y)
	a = m.M
	if gm < 0 {
		d = z
		f = aL
		g = Y
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cP {
		goto J
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cQ
	if cQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto K
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	bd = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[114])))
	cT = 1
	gq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[115])))
	J = Fn7231(m, gp, e+48, cT, gq, cT)
	a = m.M
	if J == 0 {
		b = 1
		c = 11
		goto a
	}
	cU = 11
	gr = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[113])))
	Z = Fn7232(m, J, cV)
	a = m.M
	if Z == 0 {
		d = J
		f = cU
		g = 0
		goto b
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[82])))
	gu = m.Env.PyDict_SetItem(m, gt, cV, Z)
	a = m.M
	if gu < 0 {
		d = J
		f = cU
		g = Z
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cW {
		goto L
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cX
	if cX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		goto M
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	be = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[117])))
	c0 = 1
	gx = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[118])))
	K = Fn7231(m, gw, e+48, c0, gx, c0)
	a = m.M
	if K == 0 {
		b = 1
		c = 12
		goto a
	}
	c1 = 12
	gy = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[116])))
	aa = Fn7232(m, K, c2)
	a = m.M
	if aa == 0 {
		d = K
		f = c1
		g = 0
		goto b
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[82])))
	gB = m.Env.PyDict_SetItem(m, gA, c2, aa)
	a = m.M
	if gB < 0 {
		d = K
		f = c1
		g = aa
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		goto O
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c6
	if c6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	bf = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[120])))
	c7 = 1
	gE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[121])))
	L = Fn7231(m, gD, e+48, c7, gE, c7)
	a = m.M
	if L == 0 {
		b = 1
		c = 13
		goto a
	}
	c8 = 13
	gF = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[119])))
	ab = Fn7232(m, L, c9)
	a = m.M
	if ab == 0 {
		d = L
		f = c8
		g = 0
		goto b
	}
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[82])))
	gI = m.Env.PyDict_SetItem(m, gH, c9, ab)
	a = m.M
	if gI < 0 {
		d = L
		f = c8
		g = ab
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		goto P
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = db
	if db != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto Q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[104])))
	A = Fn7233(m, gK)
	a = m.M
	if A == 0 {
		b = 1
		c = 15
		goto a
	}
	gL = m.G18
	if A == gL {
		goto R
	}
	gM = m.G17
	if A == gM {
		goto R
	}
	gN = m.G5
	if A != gN {
		goto aF
	}
R:
	gO = m.G18
	dg = base.B2i32(A == gO)
aG:
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if dg == 0 {
		goto i
	}
	dj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gP
	bg = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[123])))
	N = Fn7231(m, gQ, e+48, 1, bg, bg)
	a = m.M
	if N != 0 {
		goto aH
	}
	b = 1
	c = 16
	goto a
aF:
	de = 0
	df = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if de <= df {
		dg = df
		goto aG
	}
	d = A
	f = 15
	g = de
	goto b
i:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto aI
	}
	b = 1
	c = 19
	goto a
aH:
	dk = 16
	gR = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[122])))
	ac = Fn7232(m, N, dl)
	a = m.M
	if ac == 0 {
		d = N
		f = dk
		g = bg
		goto b
	}
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[82])))
	gU = m.Env.PyDict_SetItem(m, gT, dl, ac)
	a = m.M
	if !(0 <= gU) {
		d = N
		f = dk
		g = ac
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dm {
		goto T
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dn
	if dn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
T:
	do = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < do {
		goto i
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dp
	if dp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto i
aI:
	dq = 0
	bh = 19
	dr = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[124])))
	gW = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[125])))
	gX = m.Env.PyDict_SetItem(m, v, gV, gW)
	a = m.M
	if gX < dq {
		d = v
		f = bh
		g = dq
		goto b
	}
	ds = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[126])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[127])))
	g0 = m.Env.PyDict_SetItem(m, v, gY, gZ)
	a = m.M
	if !(0 <= g0) {
		d = v
		f = bh
		g = 0
		goto b
	}
	al = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[128])))
	g2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[129])))
	g3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[82])))
	g4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[130])))
	C = Fn7234(m, al+871088, g1, g2, g3, g4)
	a = m.M
	if C == 0 {
		d = v
		f = bh
		g = 0
		goto b
	}
	g5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = v
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am + 1
	if am == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	dt = 0
	du = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[82])))
	g7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[128])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, C)
	a = m.M
	if !(dt <= g8) {
		j = 19
		k = dt
		h = C
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dv {
		goto U
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dw
	if dw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 1
		c = 36
		goto a
	}
	dx = 0
	aM = 36
	dy = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[131])))
	ha = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[132])))
	hb = m.Env.PyDict_SetItem(m, p, g9, ha)
	a = m.M
	if hb < dx {
		j = aM
		k = dx
		h = p
		goto c
	}
	dz = 0
	dA = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[133])))
	hd = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[134])))
	he = m.Env.PyDict_SetItem(m, p, hc, hd)
	a = m.M
	if he < dz {
		j = aM
		k = dz
		h = p
		goto c
	}
	bi = 0
	dB = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[126])))
	hg = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[127])))
	hh = m.Env.PyDict_SetItem(m, p, hf, hg)
	a = m.M
	if hh < bi {
		j = aM
		k = bi
		h = p
		goto c
	}
	an = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[135])))
	hj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[129])))
	hk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[82])))
	hl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[136])))
	B = Fn7234(m, an+871104, hi, hj, hk, hl)
	a = m.M
	if B == 0 {
		j = aM
		k = bi
		h = p
		goto c
	}
	hm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	hn = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bj
	dC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dC + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = p
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	if ao == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	dD = 0
	dE = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[82])))
	hp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[135])))
	hq = m.Env.PyDict_SetItem(m, ho, hp, B)
	a = m.M
	if !(dD <= hq) {
		d = B
		f = 36
		g = dD
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dF {
		goto V
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dG
	if dG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		b = 1
		c = 57
		goto a
	}
	dH = 0
	aN = 57
	dI = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[131])))
	hs = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[105])))
	ht = m.Env.PyDict_SetItem(m, q, hr, hs)
	a = m.M
	if ht < dH {
		d = q
		f = aN
		g = dH
		goto b
	}
	dJ = 0
	dK = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[138])))
	hv = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[139])))
	hw = m.Env.PyDict_SetItem(m, q, hu, hv)
	a = m.M
	if hw < dJ {
		d = q
		f = aN
		g = dJ
		goto b
	}
	dL = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[126])))
	hy = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[127])))
	hz = m.Env.PyDict_SetItem(m, q, hx, hy)
	a = m.M
	if !(0 <= hz) {
		d = q
		f = aN
		g = 0
		goto b
	}
	ap = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[140])))
	hB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[129])))
	hC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[82])))
	hD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[141])))
	D = Fn7234(m, ap+871120, hA, hB, hC, hD)
	a = m.M
	if D == 0 {
		d = q
		f = aN
		g = 0
		goto b
	}
	hE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
	if aq == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	dM = 0
	dN = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[82])))
	hG = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[140])))
	hH = m.Env.PyDict_SetItem(m, hF, hG, D)
	a = m.M
	if !(dM <= hH) {
		j = 57
		k = dM
		h = D
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dO {
		goto W
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dP
	if dP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	dQ = 69
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[110])))
	ar = Fn7233(m, hJ)
	a = m.M
	if ar == 0 {
		b = 1
		c = dQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = hL
	ad = Fn7235(m, ar, e+52, -2147483647)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	if ad == 0 {
		b = 1
		c = dQ
		goto a
	}
	dT = 0
	dU = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[82])))
	hN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[142])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, ad)
	a = m.M
	if !(dT <= hO) {
		j = 69
		k = dT
		h = ad
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dW
	if dW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 1
		c = 72
		goto a
	}
	dX = 0
	ae = 72
	dY = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[131])))
	hQ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[105])))
	hR = m.Env.PyDict_SetItem(m, l, hP, hQ)
	a = m.M
	if hR < dX {
		j = ae
		k = dX
		h = l
		goto c
	}
	dZ = 0
	d0 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[138])))
	hT = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[143])))
	hU = m.Env.PyDict_SetItem(m, l, hS, hT)
	a = m.M
	if hU < dZ {
		j = ae
		k = dZ
		h = l
		goto c
	}
	d1 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[126])))
	hW = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[127])))
	hX = m.Env.PyDict_SetItem(m, l, hV, hW)
	a = m.M
	if hX < 0 {
		aA = ae
		aB = l
		goto h
	}
	as = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[144])))
	hZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[129])))
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[82])))
	h1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[145])))
	r = Fn7234(m, as+871136, hY, hZ, h0, h1)
	a = m.M
	if r == 0 {
		aA = ae
		aB = l
		goto h
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[146])))
	d2 = 0
	d3 = m.Env.PyObject_CallObject(m, h4, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = d3
	if d3 == d2 {
		j = ae
		k = r
		h = l
		goto c
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[142])))
	d4 = Fn7233(m, h6)
	a = m.M
	if d4 == 0 {
		j = ae
		k = r
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = l
	h7 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(h7)+8)) = d4
	h8 = m.G2
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = h8 + 3909
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
	if at == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	d5 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[82])))
	ia = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[144])))
	ib = m.Env.PyDict_SetItem(m, h9, ia, r)
	a = m.M
	if !(0 <= ib) {
		t = 72
		u = r
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto Z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 83
		goto a
	}
	aO = 83
	d8 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[131])))
	id = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[105])))
	ie = m.Env.PyDict_SetItem(m, n, ic, id)
	a = m.M
	if ie < 0 {
		t = aO
		u = n
		goto e
	}
	d9 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[138])))
	ih = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[147])))
	ii = m.Env.PyDict_SetItem(m, n, ig, ih)
	a = m.M
	if ii < 0 {
		t = aO
		u = n
		goto e
	}
	ea = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[126])))
	ik = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[127])))
	il = m.Env.PyDict_SetItem(m, n, ij, ik)
	a = m.M
	if il < 0 {
		t = aO
		u = n
		goto e
	}
	au = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[148])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	io = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[82])))
	ip = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[149])))
	s = Fn7234(m, au+871152, im, in, io, ip)
	a = m.M
	if s == 0 {
		t = aO
		u = n
		goto e
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[146])))
	eb = 0
	ec = m.Env.PyObject_CallObject(m, is, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = ec
	bk = 83
	if ec == eb {
		j = bk
		k = n
		h = s
		goto c
	}
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[142])))
	ed = Fn7233(m, iu)
	a = m.M
	if ed == 0 {
		j = bk
		k = n
		h = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = n
	iv = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(iv)+8)) = ed
	iw = m.G2
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = iw + 3910
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
	if av == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	ee = 0
	ef = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[82])))
	iy = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[148])))
	iz = m.Env.PyDict_SetItem(m, ix, iy, s)
	a = m.M
	if iz < ee {
		j = bk
		k = ee
		h = s
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = 1
		c = 105
		goto a
	}
	ei = 0
	bl = 105
	ej = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[131])))
	iB = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[150])))
	iC = m.Env.PyDict_SetItem(m, w, iA, iB)
	a = m.M
	if iC < ei {
		j = bl
		k = ei
		h = w
		goto c
	}
	ek = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[126])))
	iE = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[127])))
	iF = m.Env.PyDict_SetItem(m, w, iD, iE)
	a = m.M
	if iF < 0 {
		aA = bl
		aB = w
		goto h
	}
	aw = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[151])))
	iH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[129])))
	iI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[82])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[152])))
	E = Fn7234(m, aw+871168, iG, iH, iI, iJ)
	a = m.M
	if E == 0 {
		aA = bl
		aB = w
		goto h
	}
	iK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = w
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	if ax == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	el = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[82])))
	iM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[151])))
	iN = m.Env.PyDict_SetItem(m, iL, iM, E)
	a = m.M
	if !(0 <= iN) {
		t = 105
		u = E
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto ab
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		b = 1
		c = 115
		goto a
	}
	bm = 115
	eo = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[131])))
	iP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[111])))
	iQ = m.Env.PyDict_SetItem(m, x, iO, iP)
	a = m.M
	if iQ < 0 {
		t = bm
		u = x
		goto e
	}
	ep = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[126])))
	iS = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[127])))
	iT = m.Env.PyDict_SetItem(m, x, iR, iS)
	a = m.M
	if iT < 0 {
		t = bm
		u = x
		goto e
	}
	ay = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[153])))
	iV = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[129])))
	iW = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[82])))
	iX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[154])))
	F = Fn7234(m, ay+871184, iU, iV, iW, iX)
	a = m.M
	if F == 0 {
		t = bm
		u = x
		goto e
	}
	iY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = x
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
	if az == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	eq = 0
	er = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[82])))
	i0 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[153])))
	i1 = m.Env.PyDict_SetItem(m, iZ, i0, F)
	a = m.M
	if !(eq <= i1) {
		j = 115
		k = eq
		h = F
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < es {
		goto ac
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = et
	if et != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto d
	}
	eu = 0
	ev = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[82])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[155])))
	i4 = m.Env.PyDict_SetItem(m, i2, i3, af)
	a = m.M
	if !(eu <= i4) {
		j = 1
		k = eu
		h = af
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ew {
		goto f
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ex
	if ex != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
ah:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc != 0 {
		goto f
	}
	jd = m.G1
	je = m.G3
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.Env.PyErr_SetString(m, jf, jd+22204)
	a = m.M
	goto f
aj:
	eP = 0
	goto ak
}
func Fn10846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, fx, b, fy, bl, bm, b7, fz, fA, H, aK, fB, fC, fD, aL, b8 int32
	var c, I, b9, ca, fE, bn, fF, ag, cb, aM, fG, fH, fI, cc, cd, ce int32
	var fJ, fK, fL, cf, bo, cg, ah, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var fM, bp, fN, ai, cq, cr, fO, fP, fQ, cs, k, fR, fS, aN, bq, ct int32
	var cu, cv, cw, cx, aj, cy, cz, fT, fU, fV, aO, cA, cB, cC, cD, cE int32
	var ak, fW, cF, fX, br, fY, al, cG, cH, fZ, f0, f1, cI, bs, f2, f3 int32
	var cJ, bt, f4, f5, bu, cK, cL, f6, cM, cN, l, cO, cP, f7, bv, f8 int32
	var am, cQ, cR, f9, ga, gb, gc, gd, cS, n, ge, cT, gf, cU, gg, gh int32
	var i, gi, cV, cW, cX, gj, gk, aP, aQ, cY, cZ, c0, c1, T, an, c2 int32
	var c3, e, c4, c5, c6, c7, c8, gl, bw, gm, c9, gn, gp, r, gq, gr int32
	var da, gs, db, gt, gu, o, gv, dc, dd, gw, gx, aR, bx, de, df, dg int32
	var dh, di, ao, dj, dk, dl, gy, gz, dm, dn, ap, gA, do, dp, dq, gB int32
	var dr, aS, gC, gD, d, ds, dt, gE, aT, du, gF, gG, dv, gH, gI, gJ int32
	var f, gK, dw, gL, gM, gN, gO, dx, dy, gP, dz, dA, dB, dC, dD, gQ int32
	var gR, dE, gS, gT, gU, p, gV, by, aU, gW, dF, gX, dG, gY, gZ, J int32
	var g0, dH, dI, bz, g1, g2, U, g3, dJ, dK, dL, g4, g5, g6, g7, dM int32
	var dN, dO, g8, bA, g9, aq, dP, dQ, ha, hb, hc, dR, hd, bB, he, dS int32
	var dT, s, dU, dV, hf, hg, bC, V, dW, dX, hh, bD, hi, hj, hk, t int32
	var hl, dY, hm, dZ, hn, ho, K, hp, d0, d1, hq, hr, aV, bE, d2, d3 int32
	var d4, d5, bF, ar, d6, d7, W, d8, d9, ea, eb, ec, ed, bG, hs, L int32
	var aW, bH, ht, ee, hu, hv, hw, hx, hy, N, ef, bI, hz, hA, u, v int32
	var hB, aX, eg, eh, ei, j, ej, ek, hC, hD, hE, el, hF, w, hG, em int32
	var en, eo, ep, aY, hH, hI, hJ, hK, as, aZ, hL, hM, X, eq, Y, hN int32
	var hO, bJ, bK, a0, hP, hQ, hR, hS, er, es, et, eu, ev, ew, hT, hU int32
	var hV, hW, bL, a1, hX, x, hY, ex, hZ, ey, h0, h1, q, ez, eA, h2 int32
	var h3, at, au, eB, eC, bM, bN, eD, eE, a2, O, av, a3, eF, eG, eH int32
	var h4, Z, eI, eJ, eK, aw, ax, h5, h6, h7, h8, eL, eM, eN, ay, az int32
	var h9, eO, eP, aa, ab, ac, aA, aB, aC, aD, eQ, a4, aE, a5, eR, eS int32
	var bO, bP, bQ, bR, a6, y, ia, ib, a7, bS, eT, eU, eV, eW, aF, ad int32
	var eX, eY, bT, eZ, e0, e1, e2, e3, bU, e4, e5, e6, aG, aH, bV, bW int32
	var ae, z, A, g, B, C, D, h, E, F, a8, e7, e8, a9, e9, fa int32
	var fb, fc, ba, fd, fe, ff, fg, bb, fh, fi, fj, bX, bY, bZ, b0, b1 int32
	var b2, b3, bc, bd, be, bf, bg, bh, bi, fk, fl, af, P, Q, aI, R int32
	var S, fm, fn, fo, fp, fq, fr, fs, ft, ic, b4, b5, bj, fu, G, bk int32
	var fv, fw, aJ int32
	var id int64
	_, _, _ = fD, fI, hw
	b6 = 0
	fx = m.G0
	b = fx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	fy = m.G1
	id = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = id
	if l3 == b6 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto b
	}
	if bl == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM + 63263
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM + 124857
	fG = m.G15
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aM+124398, b+16)
	a = m.M
b:
	cg = m.G1
	Fn10755(m, cg+63236, 175, cg+3402)
	a = m.M
	aJ = 0
f:
	m.G0 = b + 128
	return aJ
d:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bk == 0 {
		aJ = G
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fv {
		aJ = G
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fw
	if fw != 0 {
		aJ = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aJ = G
	goto f
E:
	if 1073741823 < b5 {
		G = bj
		goto d
	}
	fu = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fu
	if fu != 0 {
		G = bj
		goto d
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	G = bj
	goto d
g:
	if P == 0 {
		goto j
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fm {
		goto j
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fn
	if fn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	if Q == 0 {
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fo {
		goto k
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fp
	if fp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if S == 0 {
		goto l
	}
	fq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fq {
		goto l
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fr
	if fr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	if R == 0 {
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fs {
		goto m
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ft
	if ft != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	if af != 0 {
		goto aG
	}
	G = aI
	goto d
F:
	fk = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fk {
		af = bc
		P = be
		Q = bf
		aI = bg
		R = bh
		S = bi
		goto g
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fl
	if fl != 0 {
		af = bc
		P = be
		Q = bf
		aI = bg
		R = bh
		S = bi
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	af = bc
	P = be
	Q = bf
	aI = bg
	R = bh
	S = bi
	goto g
G:
	if bY == 0 {
		af = bX
		P = bZ
		Q = b0
		aI = b1
		R = b2
		S = b3
		goto g
	}
	bc = bX
	bd = bY
	be = bZ
	bf = b0
	bg = b1
	bh = b2
	bi = b3
	goto F
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a8 == 0 {
		goto n
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e7 {
		goto n
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e8
	if e8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 == 0 {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto p
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ba == 0 {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fd {
		goto q
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fe
	if fe != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ff {
		goto r
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fg
	if fg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bb == 0 {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fh {
		goto s
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fi
	if fi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	fj = m.G1
	Fn10755(m, fj+63236, D, fj+3402)
	a = m.M
	bX = z
	bY = A
	bZ = B
	b0 = C
	b1 = 0
	b2 = E
	b3 = F
	goto G
t:
	ae = 0
	z = c
	A = ae
	g = bV
	B = ae
	C = ae
	D = bW
	h = ae
	E = ae
	F = ae
	goto a
aH:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	cp = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[157])))
	bp = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[158])))
	fN = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bp, fN)
	a = m.M
	if ai == co {
		goto aI
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cq {
		k = ai
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cq + 1
	k = ai
H:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fS = m.G12
	if fR == fS {
		goto aJ
	}
	cx = 0
	aj = k
	cy = b + 76
	cz = -2147483646
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cx
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	fV = Fn10750(m, aj, cy, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO == 0 {
		goto u
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cA {
		goto u
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cB
	if cB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
u:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		goto I
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
I:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ak != 0 {
		goto aL
	}
	bV = cC
	bW = 188
	goto t
J:
	bV = cn
	bW = 185
	goto t
K:
	cn = 0
	goto J
L:
	ch = m.Env.PyObject_IsInstance(m, c, ah)
	a = m.M
	if ch == -1 {
		goto K
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ck
	if ch == ck {
		goto aH
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		G = c
		goto d
	}
	cm = cl + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	b4 = c
	b5 = cm
	bj = c
	goto E
aM:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto N
	}
	fJ = m.G22
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, ce, fK)
	a = m.M
	if fL != 0 {
		goto aN
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cf
	cn = cf
	goto J
aO:
	if H == 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
v:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
aP:
	ca = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[157])))
	bn = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[159])))
	fF = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fE, bn, fF)
	a = m.M
	if ag == 0 {
		goto aM
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cb {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	ah = ag
	goto L
C:
	if l2 != 1 {
		goto aF
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b8 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b8 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	c = aL
	goto v
D:
	fz = m.G1
	fA = Fn10802(m, l3, l1+l2<<2, b+72, b+68, l2, bl, fz+63263)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fA < 0 {
		goto aO
	}
	if l2 != 0 {
		c = H
		goto v
	}
	if H != 0 {
		c = H
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 63263
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 124857
	fB = m.G15
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aK+124398, b+48)
	a = m.M
	goto b
aE:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	goto D
N:
	bo = Fn10757(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	if bo != 0 {
		ah = bo
		goto L
	}
	goto K
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
O:
	bV = 0
	bW = 188
	goto t
aI:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aT
	}
	fO = m.G22
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, cr, fP)
	a = m.M
	if fQ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	cs = Fn10757(m, bp)
	a = m.M
	if cs == 0 {
		goto O
	}
	k = cs
	goto H
aJ:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ct {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ct + 1
aU:
	cu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cu + 1
aV:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto P
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	cx = aN
	aj = bq
	cy = b + 72
	cz = 3
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fW = m.G5
	if ak == fW {
		goto aW
	}
	cF = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[157])))
	br = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[160])))
	fY = *(*int32)(unsafe.Add(a, uint32(br)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fX, br, fY)
	a = m.M
	if al == 0 {
		goto aX
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cG {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cG + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	y = al
aZ:
	ia = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ib = m.G12
	if ia == ib {
		goto a0
	}
	aF = y
	ad = 0
	eX = b + 76
	eY = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	bT = Fn10750(m, aF, eX, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bT
	if ad == 0 {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eZ {
		goto w
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e0
	if e0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	e1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e1 {
		goto Q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e2
	if e2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e3
	if bT != 0 {
		goto a2
	}
	bU = e3
R:
	e4 = ak
	e5 = bU
	e6 = 190
a3:
	aG = 0
	z = c
	A = e4
	g = e5
	B = aG
	C = aG
	D = e6
	h = aG
	E = aG
	F = aG
	goto a
a2:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	bX = c
	bY = ak
	bZ = aH
	b0 = aH
	b1 = bT
	b2 = aH
	b3 = aH
	goto G
aW:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+87)))
	if f3&8 != 0 {
		goto a4
	}
	l = c
a5:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[157])))
	bv = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[161])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bv, f8)
	a = m.M
	if am == cO {
		goto a6
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		n = am
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ + 1
	n = am
S:
	ge = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[162])))
	gf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cU == 0 {
		goto a7
	}
	gg = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, n, cT)
	a = m.M
	i = gg
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	gi = m.G5
	cV = 195
	if i != 0 {
		goto a9
	}
	bO = gi
	bP = 0
	bQ = cV
	bR = n
T:
	a6 = 0
	z = l
	A = bO
	g = bP
	B = a6
	C = a6
	D = bQ
	h = bR
	E = a6
	F = a6
	goto a
aX:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto U
	}
	fZ = m.G22
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, cH, f0)
	a = m.M
	if f1 != 0 {
		goto ba
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	bU = cI
	goto R
U:
	bs = Fn10757(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
	if bs != 0 {
		y = bs
		goto aZ
	}
	bU = 0
	goto R
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
bb:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bu = m.Env.PyObject_VectorcallMethod(m, f5, b+72, int32(-2147483647), bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f6 = m.G5
	if bu == 0 {
		e4 = f6
		e5 = bt
		e6 = 193
		goto a3
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto W
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	l = bu
	goto a5
X:
	eS = 0
	bO = eR
	bP = eS
	bQ = 195
	bR = eS
	goto T
a6:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bc
	}
	f9 = m.G22
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.G5
	gc = m.Env.PyErr_GivenExceptionMatches(m, cR, ga)
	a = m.M
	if gc == 0 {
		eR = gb
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	gd = m.G5
	cS = Fn10757(m, bv)
	a = m.M
	if cS == 0 {
		eR = gd
		goto X
	}
	n = cS
	goto S
a7:
	gh = m.Env.PyObject_GetAttr(m, n, cT)
	a = m.M
	i = gh
	goto a8
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cW {
		goto Y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cX
	if cX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	gj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gk = m.G12
	if gj == gk {
		goto bd
	}
	T = 0
	an = i
	c2 = b + 76
	c3 = -2147483647
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	e = Fn10750(m, an, c2, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if T == 0 {
		goto x
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c7 {
		goto Z
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c8
	if c8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gl = m.G5
	if e != 0 {
		goto bf
	}
	bO = gl
	bP = c6
	bQ = cV
	bR = 0
	goto T
bd:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cY {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cY + 1
bg:
	cZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cZ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cZ + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	T = aP
	an = aQ
	c2 = b + 72
	c3 = 2
	goto be
bf:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	gm = m.G5
	if e != gm {
		goto bi
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c9
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[164])))
	r = Fn10748(m, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	gq = m.G5
	if r == c9 {
		a4 = bw
		aE = gq
		goto y
	}
	gr = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[165])))
	gs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if db == 0 {
		goto bj
	}
	gt = m.T0[db].(func(*base.Module, int32, int32) int32)(m, r, da)
	a = m.M
	o = gt
bk:
	gv = m.G5
	if o == 0 {
		a4 = bw
		aE = gv
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto ab
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gx = m.G12
	if gw == gx {
		goto bl
	}
	di = 0
	ao = o
	dj = b + 76
	dk = -2147483648
bm:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = di
	gy = Fn10750(m, ao, dj, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10740(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gA = m.G5
	if ap != 0 {
		goto bn
	}
	a4 = 0
	aE = gA
y:
	a5 = 0
	z = l
	A = aE
	g = a4
	B = aE
	C = a5
	D = 197
	h = a5
	E = a5
	F = a5
	goto a
bi:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dr {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dr + 1
bo:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	d = m.Env.PyObject_VectorcallMethod(m, gD, b+72, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ds {
		goto ad
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	if dt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	gE = m.G5
	if d != 0 {
		goto bp
	}
	aT = 0
	z = l
	A = gE
	g = aS
	B = e
	C = aT
	D = 199
	h = aT
	E = aT
	F = aT
	goto a
bj:
	gu = m.Env.PyObject_GetAttr(m, r, da)
	a = m.M
	o = gu
	goto bk
bl:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < de {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = de + 1
bq:
	df = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < df {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = df + 1
br:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto ae
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	di = aR
	ao = bx
	dj = b + 72
	dk = 1
	goto bm
bn:
	Fn10808(m, ap)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto af
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dq
	gB = m.G5
	a4 = dq
	aE = gB
	goto y
bp:
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = m.G16
	gG = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[167])))
	if du == gF {
		goto bs
	}
	gH = m.G35
	if du != gH {
		goto bt
	}
bs:
	gI = Fn10845(m, d, dv)
	a = m.M
	f = gI
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	gK = m.G5
	dw = 200
	if f == 0 {
		aa = gK
		ab = aS
		ac = dw
		goto c
	}
	gL = m.G18
	if f == gL {
		goto ag
	}
	gM = m.G17
	if f == gM {
		goto ag
	}
	gN = m.G5
	if f != gN {
		goto bv
	}
ag:
	gO = m.G18
	dz = base.B2i32(f == gO)
bw:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		goto ah
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dB
	if dB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dC
	if dz == dC {
		goto bx
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gQ = m.G16
	gR = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[167])))
	if dD == gQ {
		goto by
	}
	gS = m.G35
	if dD != gS {
		goto bz
	}
by:
	gT = Fn10845(m, d, dE)
	a = m.M
	p = gT
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	gV = m.G5
	by = 0
	aU = 201
	if p == by {
		aa = gV
		ab = by
		ac = aU
		goto c
	}
	gW = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[168])))
	gX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dG == 0 {
		goto bB
	}
	gY = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, p, dF)
	a = m.M
	J = gY
bC:
	g0 = m.G5
	if J == 0 {
		aa = g0
		ab = by
		ac = aU
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dH {
		goto ai
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dI
	if dI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	bz = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[169])))
	U = Fn10752(m, J, g2, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	g3 = m.G5
	if U == bz {
		aA = g3
		aB = bz
		aC = aU
		aD = J
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dJ {
		goto aj
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dK
	if dK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	dL = 0
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[167])))
	g6 = m.Env.PyObject_SetItem(m, d, g5, U)
	a = m.M
	g7 = m.G5
	if g6 < dL {
		aa = g7
		ab = dL
		ac = aU
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dM {
		goto ak
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dN
	if dN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
bx:
	dO = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[157])))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[170])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bA, g9)
	a = m.M
	if aq == 0 {
		goto bD
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dP {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dP + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	s = aq
bF:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dU + 1
bG:
	dV = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	bC = 0
	V = m.Env.PyObject_VectorcallMethod(m, hg, b+72, int32(-2147483646), bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto al
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	hh = m.G5
	bD = 203
	if V == 0 {
		eP = hh
		goto am
	}
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[164])))
	hk = m.G5
	t = Fn10748(m, hj)
	a = m.M
	if t == 0 {
		eP = hk
		goto am
	}
	hl = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[165])))
	hm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dZ == 0 {
		goto bH
	}
	hn = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, t, dY)
	a = m.M
	K = hn
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	hp = m.G5
	if K == 0 {
		aA = hp
		aB = t
		aC = bD
		aD = bC
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto an
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d1
	if d1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	hq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hr = m.G12
	if hq == hr {
		goto bJ
	}
	bF = 0
	ar = s
	d6 = b + 76
	d7 = -2147483646
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	W = Fn10750(m, ar, d6, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	Fn10740(m, bF)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d8 {
		goto ao
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d9
	if d9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ea {
		goto ap
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eb
	if eb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aq:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	hs = m.G5
	if W == bG {
		aa = hs
		ab = bG
		ac = bD
		goto c
	}
	L = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	aW = 0
	if L == aW {
		ay = aW
		az = aW
		goto h
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	ht = m.G5
	if d != ht {
		goto bL
	}
	ee = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ee + 20011
	hu = m.G4
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, ee+124562, b)
	a = m.M
	ay = 0
	az = bH
h:
	Fn10740(m, ay)
	a = m.M
	Fn10740(m, az)
	a = m.M
	h9 = m.G5
	eO = 0
	z = l
	A = h9
	g = aW
	B = e
	C = d
	D = 204
	h = eO
	E = eO
	F = W
	goto a
bt:
	gJ = m.Env.PyObject_GetItem(m, d, dv)
	a = m.M
	f = gJ
	goto bu
e:
	eQ = 0
	z = l
	A = aA
	g = aB
	B = e
	C = d
	D = aC
	h = aD
	E = eQ
	F = eQ
	goto a
c:
	aA = aa
	aB = ab
	aC = ac
	aD = 0
	goto e
bv:
	dx = 0
	dy = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	gP = m.G5
	if dy < dx {
		aa = gP
		ab = dx
		ac = dw
		goto c
	}
	dz = dy
	goto bw
bz:
	gU = m.Env.PyObject_GetItem(m, d, dE)
	a = m.M
	p = gU
	goto bA
bB:
	gZ = m.Env.PyObject_GetAttr(m, p, dF)
	a = m.M
	J = gZ
	goto bC
bD:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ar
	}
	ha = m.G22
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, dQ, hb)
	a = m.M
	if hc != 0 {
		goto bM
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dR
	hd = m.G5
	dS = hd
	dT = dR
bN:
	aA = dS
	aB = dT
	aC = 203
	aD = 0
	goto e
ar:
	bB = Fn10757(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	he = m.G5
	if bB != 0 {
		s = bB
		goto bF
	}
	dS = he
	dT = 0
	goto bN
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
am:
	aA = eP
	aB = 0
	aC = bD
	aD = bC
	goto e
bH:
	ho = m.Env.PyObject_GetAttr(m, t, dY)
	a = m.M
	K = ho
	goto bI
bJ:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d2 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d2 + 1
bO:
	d3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d3 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d3 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	d4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d4 {
		goto as
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d5
	if d5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	bF = bE
	ar = aV
	d6 = b + 72
	d7 = 3
	goto bK
bL:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[173])))
	N = Fn10840(m, d, hy, b+104, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	ef = 0
	if N == ef {
		ay = ef
		az = bH
		goto h
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	hz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = bI
	v = bI
at:
	hB = Fn10839(m, N, hA, b+108, b+112, b+120, hz)
	a = m.M
	switch hB + 1 {
	case 0:
		ay = u
		az = v
		goto h
	case 1:
		goto bQ
	default:
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto z
	}
	eg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eg {
		goto z
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eh
	if eh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if v == ei {
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ej {
		goto A
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hC = m.G5
	if j == hC {
		u = aX
		v = j
		goto at
	}
	hD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hE = m.G26
	if hD != hE {
		goto bR
	}
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < el {
		w = j
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = el + 1
	w = j
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	if w == 0 {
		goto av
	}
	hG = m.Env.PyDict_SetItem(m, L, aX, w)
	a = m.M
	if hG != 0 {
		goto av
	}
	em = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < em {
		goto aw
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = en
	if en != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	u = aX
	v = j
	goto at
av:
	ay = aX
	az = j
	goto h
bQ:
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto ax
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ep
	if ep != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	Fn10740(m, u)
	a = m.M
	Fn10740(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[171])))
	hJ = m.Env.PyDict_SetItem(m, L, hI, W)
	a = m.M
	hK = m.G5
	if aY <= hJ {
		goto bS
	}
	eL = hK
	eM = aY
	eN = 205
bT:
	z = l
	A = eL
	g = eM
	B = e
	C = d
	D = eN
	h = 0
	E = L
	F = W
	goto a
bR:
	hF = m.Env.PyNumber_Long(m, j)
	a = m.M
	w = hF
	goto au
bS:
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10814(m, as, b+96, b+92, b+88)
	a = m.M
	aZ = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[159])))
	X = Fn10748(m, hM)
	a = m.M
	if X == aZ {
		bK = aZ
		goto ay
	}
	eq = 0
	Y = m.Env.PyDict_Copy(m, L)
	a = m.M
	if Y == eq {
		bK = eq
		goto ay
	}
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[174])))
	bJ = Fn10752(m, X, hO, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	if bJ != 0 {
		goto bU
	}
	bK = Y
ay:
	Fn10740(m, X)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	hP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10740(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn10740(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10740(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	hR = m.G9
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	er = Fn10806(m, as, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = er
	if er != 0 {
		goto bV
	}
	aw = aZ
	ax = 208
i:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10809(m, as, h5, h6, h7)
	a = m.M
	h8 = m.G5
	eL = h8
	eM = aw
	eN = ax
	goto bT
bV:
	bL = m.G1
	Fn10755(m, bL+63236, 208, bL+3402)
	a = m.M
	Fn10807(m, as, b+120, b+116, b+124)
	a = m.M
	a1 = 210
	hX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[164])))
	x = Fn10748(m, hX)
	a = m.M
	if x == 0 {
		aw = aZ
		ax = a1
		goto i
	}
	hY = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[165])))
	hZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if ey == 0 {
		goto bW
	}
	h0 = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, x, ex)
	a = m.M
	q = h0
bX:
	if q != 0 {
		goto bY
	}
	aw = x
	ax = a1
	goto i
bU:
	es = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < es {
		goto az
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = et
	if et != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eu {
		goto aA
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev
	if ev != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ew
	hT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10809(m, as, hT, hU, hV)
	a = m.M
	hW = m.G5
	bc = l
	bd = hW
	be = e
	bf = d
	bg = bJ
	bh = L
	bi = W
	goto F
bW:
	h1 = m.Env.PyObject_GetAttr(m, x, ex)
	a = m.M
	q = h1
	goto bX
bY:
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ez {
		goto aB
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eA
	if eA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	h2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h3 = m.G12
	if h2 == h3 {
		goto bZ
	}
	a2 = -2147483648
	O = q
	av = 0
	a3 = b + 76
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	eF = Fn10750(m, O, a3, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eF
	Fn10740(m, av)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eG {
		Z = eF
		goto b0
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eH
	if eH != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b1:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Z = h4
b0:
	if Z != 0 {
		goto b2
	}
	aw = 0
	ax = a1
	goto i
bZ:
	at = *(*int32)(unsafe.Add(a, uint32(q)+8))
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eB {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eB + 1
b3:
	eC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eC {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eC + 1
b4:
	bM = 1
	bN = b + 72
	eD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eD {
		a2 = bM
		O = at
		av = au
		a3 = bN
		goto B
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eE
	if eE != 0 {
		a2 = bM
		O = at
		av = au
		a3 = bN
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	a2 = bM
	O = at
	av = au
	a3 = bN
	goto B
b2:
	Fn10808(m, Z)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eI {
		goto aC
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eJ
	if eJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eK
	aw = eK
	ax = a1
	goto i
a0:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eT {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eT + 1
b5:
	eU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eU {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eU + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	eV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	aF = a7
	ad = bS
	eX = b + 72
	eY = 2
	goto a1
aG:
	ic = *(*int32)(unsafe.Add(a, uint32(af)))
	b4 = af
	b5 = ic
	bj = aI
	goto E
}
