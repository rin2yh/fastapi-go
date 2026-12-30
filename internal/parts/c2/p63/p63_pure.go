//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p62"
	"unsafe"
)

func Fn387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 58302
	g8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a3
	}
	cE = ai + 6745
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
	cG = ai + 27635
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG
	g9 = m.G15
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, ai+124861, b)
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
	Fn249(m, cL+58295, 191, cL+3523)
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
	Fn249(m, gC+58295, R, gC+3523)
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
	gT = Fn346(m, l3, l1+l2<<2, b+160, b+176, l2, bA, gS+58302)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf + 58302
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf + 125320
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, bf+124861, b+128)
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
	cE = ai + 7219
	goto a4
a5:
	cF = 1
	goto a6
a7:
	cG = ai + 125320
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
	i6 = Fn256(m)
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
	gv = 27635
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gu + gv
	i7 = m.G9
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, gu+53039, b+64)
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
	B = Fn253(m, aQ, fp, fq)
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
	hY = Fn256(m)
	a = m.M
	if hY != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d2
	d5 = m.G1
	if U != 0 {
		goto bL
	}
	d6 = 27635
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d5 + d6
	hZ = m.G9
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, d5+53039, b+112)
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
	cX = Fn269(m, bK)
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
	hG = m.Env.PyErr_Format(m, hF, hD+124945, b+80)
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
	dm = 27635
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl + dm
	hH = m.G9
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, dl+53039, b+96)
	a = m.M
	an = h
	ao = k
	ap = bN
	aq = dk
	goto k
b4:
	dm = 125320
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
	hM = Fn257(m, hL, 2)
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
	bp = Fn253(m, aE, dR, dS)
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
	dM = Fn269(m, bS)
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
	d6 = 125320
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
	L = Fn378(m, c, br, br)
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
	eb = Fn269(m, bV)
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
	ii = m.Env.PyErr_Format(m, ih, ie+124945, b+32)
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
	eC = 27635
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB + eC
	ij = m.G9
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, eB+53039, b+48)
	a = m.M
	aU = bZ
	aV = e
	aW = c
	aX = eA
	aY = i
	goto g
cy:
	eC = 125320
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
	io = Fn257(m, in, 2)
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
	ix = Fn388(m, c, e6, 0, f)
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
	fk = Fn269(m, b7)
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
	fH = fC + 949752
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
	fH = fE + 948040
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
		iR = Fn376(m, B, J)
		a = m.M
		j = iR
		goto aS
	}
cN:
	iS = Fn377(m, B, J)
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
	bv = Fn253(m, aT, f6, f7)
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
	f1 = Fn269(m, cc)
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
	gv = 125320
	goto bu
}
func Fn1572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 40550
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27635
	gu = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aU
	}
	cp = R + 6745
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
	gx = m.Env.PyErr_Format(m, gw, R+124861, b)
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
	Fn1491(m, f2+40396, 591, f2+4270)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 40550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 27635
	h1 = m.G15
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, aW+124861, b+32)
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
	Fn1491(m, fF+40396, 600, fF+4270)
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
	f9 = Fn1538(m, bR, b+64, a8, b+124, f8+40550)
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
	gc = Fn1539(m, l3, b+64, b+96, l2, aq, gb+40550, 1)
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
	cp = R + 7219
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
	T = Fn1483(m, S, cG, cH, bo)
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
	Fn1491(m, eZ+40396, eR, eZ+4270)
	a = m.M
	Fn1546(m, U, b+124, b+116, b+120)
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
	Fn1547(m, h0, J, K, L)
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
	dg = Fn1493(m, bv)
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
	m.Env.PyErr_SetString(m, hc, ha+62604)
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
	bz = Fn1483(m, hh, b+68, -2147483647, by)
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
	bD = Fn1493(m, bC)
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
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12782)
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
	m.Env.PyErr_SetString(m, hM, hK+51519)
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
	hQ = m.Env.Py_EnterRecursiveCall(m, hP+12782)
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
	m.Env.PyErr_SetString(m, hU, hS+51519)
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
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 40147
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27635
	gu = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aU
	}
	cp = R + 6745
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
	gx = m.Env.PyErr_Format(m, gw, R+124861, b)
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
	Fn1491(m, f2+39977, 612, f2+4270)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 40147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 27635
	h1 = m.G15
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, aW+124861, b+32)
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
	Fn1491(m, fF+39977, 621, fF+4270)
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
	f9 = Fn1538(m, bR, b+64, a8, b+124, f8+40147)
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
	gc = Fn1539(m, l3, b+64, b+96, l2, aq, gb+40147, 1)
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
	cp = R + 7219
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
	T = Fn1483(m, S, cG, cH, bo)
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
	Fn1491(m, eZ+39977, eR, eZ+4270)
	a = m.M
	Fn1546(m, U, b+124, b+116, b+120)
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
	Fn1547(m, h0, J, K, L)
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
	dg = Fn1493(m, bv)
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
	m.Env.PyErr_SetString(m, hc, ha+62604)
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
	bz = Fn1483(m, hh, b+68, -2147483647, by)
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
	bD = Fn1493(m, bC)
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
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12782)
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
	m.Env.PyErr_SetString(m, hM, hK+51519)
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
	hQ = m.Env.Py_EnterRecursiveCall(m, hP+12782)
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
	m.Env.PyErr_SetString(m, hU, hS+51519)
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
func Fn1576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 66345
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27635
	gu = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aU
	}
	cp = R + 6745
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
	gx = m.Env.PyErr_Format(m, gw, R+124861, b)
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
	Fn1491(m, f2+66195, 685, f2+4270)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 66345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 27635
	h1 = m.G15
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, aW+124861, b+32)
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
	Fn1491(m, fF+66195, 694, fF+4270)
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
	f9 = Fn1538(m, bR, b+64, a8, b+124, f8+66345)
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
	gc = Fn1539(m, l3, b+64, b+96, l2, aq, gb+66345, 1)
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
	cp = R + 7219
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
	T = Fn1483(m, S, cG, cH, bo)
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
	Fn1491(m, eZ+66195, eR, eZ+4270)
	a = m.M
	Fn1546(m, U, b+124, b+116, b+120)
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
	Fn1547(m, h0, J, K, L)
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
	dg = Fn1493(m, bv)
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
	m.Env.PyErr_SetString(m, hc, ha+62604)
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
	bz = Fn1483(m, hh, b+68, -2147483647, by)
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
	bD = Fn1493(m, bC)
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
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12782)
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
	m.Env.PyErr_SetString(m, hM, hK+51519)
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
	hQ = m.Env.Py_EnterRecursiveCall(m, hP+12782)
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
	m.Env.PyErr_SetString(m, hU, hS+51519)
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
func Fn1902(m *base.Module, l0 int32) int32 {
	a := m.M
	var gc, d, gd, ch, ge, gf, gg, ci, cj, bc, bF, ck, cl, cm, cn, co int32
	var cp, bG, gh, gi, gj, gk, bH, cq, bI, cr, gl, cs, bJ, gm, ct, gn int32
	var cu, cv, cw, cx, cy, cz, cA, bK, v, aF, cB, cC, bL, gp, gq, al int32
	var bd, S, gr, gs, cD, cE, gt, cF, cG, bM, aG, gu, gv, bN, be, bO int32
	var bP, bf, bg, bQ, bh, bR, bS, gw, cH, cI, bi, gx, bj, cJ, cK, gy int32
	var cL, cM, gz, bk, cN, gA, cO, gB, cP, gC, cQ, cR, cS, bT, gD, gE int32
	var gF, cT, gG, cU, aH, cV, cW, cX, cY, gH, gI, cZ, gJ, gK, gL, gM int32
	var bU, gN, gO, gP, gQ, bV, gR, gS, c0, gT, gU, gV, gW, gX, gY, gZ int32
	var am, g0, g1, c1, an, c2, c3, g2, g3, g4, c4, c5, bl, g5, g6, ao int32
	var c6, g7, g8, g9, c7, c8, c9, ha, hb, T, da, hc, db, ap, dc, hd int32
	var he, hf, dd, de, df, dg, dh, hg, hh, U, di, hi, dj, aq, dk, hj int32
	var hk, hl, dl, dm, dn, do, dp, hm, hn, V, dq, ho, dr, ar, ds, hp int32
	var hq, hr, dt, du, dv, dw, hs, ht, N, hu, dx, hv, dy, hw, hx, W int32
	var dz, dA, hy, hz, aI, as, dB, dC, dD, dE, bW, dF, hA, hB, hC, dG int32
	var dH, hD, hE, O, hF, dI, hG, dJ, hH, hI, X, dK, dL, r, dM, dN int32
	var dO, bm, c, bX, dP, dQ, dR, e, dS, bY, dT, hJ, hK, b, dU, hL int32
	var hM, dV, dW, x, dX, bZ, dY, hN, hO, hP, b0, dZ, hQ, hR, hS, aJ int32
	var hT, hU, hV, hW, F, hX, aK, hY, hZ, h0, d0, h1, h2, d1, d2, d3 int32
	var d4, at, h, d5, d6, h3, h4, h5, d7, d8, h6, h7, h8, d9, ea, h9 int32
	var ia, ib, b1, eb, ic, id, ie, aL, ig, ih, ii, ij, t, ik, bn, il int32
	var im, ec, ed, in, io, P, ip, ee, iq, ef, ir, is, b2, eg, eh, it int32
	var iu, aM, iv, iw, ix, ei, iy, iz, ej, ek, el, em, i, en, au, eo int32
	var iA, iB, iC, ep, eq, iD, iE, iF, er, es, iG, iH, iI, b3, et, iJ int32
	var iK, iL, aN, iM, iN, iO, iP, u, iQ, aO, iR, iS, eu, ev, iT, iU int32
	var Q, iV, ew, iW, ex, iX, iY, b4, ey, ez, iZ, i0, aP, i1, i2, i3 int32
	var eA, i4, i5, eB, eC, eD, eE, aQ, G, b5, eF, i6, i7, i8, aR, i9 int32
	var ja, jb, jc, Y, jd, aS, eG, je, jf, Z, eH, eI, jg, jh, ji, eJ int32
	var jj, jk, eK, eL, eM, eN, eO, jl, jm, aa, jn, eP, eQ, jo, jp, jq int32
	var eR, eS, eT, eU, eV, eW, eX, eY, jr, js, av, eZ, e0, s, e1, e2 int32
	var e3, b6, e4, e5, e6, w, e7, e8, e9, bo, fa, y, b7, fb, jt, ju int32
	var H, fc, jv, jw, fd, fe, ff, jx, jy, R, jz, jA, jB, aT, fg, jC int32
	var jD, aU, fh, fi, fj, aw, fk, fl, fm, fn, jE, jF, jG, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, fx, ax, fy, fz, jH, jI, jJ, fA, fB, fC int32
	var b8, fD, fE, b9, ab, ac, ad, ae, af, fF, bp, bq, br, fG, fH, ca int32
	var fI, fJ, fK, I, J, K, L, fL, z, A, B, C, D, E, bs, bt int32
	var bu, bv, bw, bx, by, ag, ay, az, aA, aB, aC, aD, aE, fM, fN, j int32
	var k, l, n, o, p, q, fO, fP, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, fQ, fR, a7, a8, a9, ba, bb, bz, bA, bB, bC, bD int32
	var fS, fT, ah, ai, aj, ak, fU, fV, fW, fX, fY, fZ, f0, cb, cc, f1 int32
	var f2, jK, jL, jM, cd, ce, f3, f4, f5, f6, f, g, jN, f7, jO, jP int32
	var cf, f8, bE, jQ, f9, ga, jR, jS, jT, jU, jV, jW, gb, cg int32
	_, _, _, _, _, _, _ = gl, hX, ik, iQ, jd, jn, jz
	gc = m.G0
	d = gc - 256
	m.G0 = d
	gd = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[33])))
	if ch == 0 {
		goto at
	}
	if ch != l0 {
		goto au
	}
	cg = 0
x:
	m.G0 = d + 256
	return cg
at:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ci {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci + 1
av:
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[33]))) = l0
	bc = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[34]))) = bc
	bF = 0
	if bc != 0 {
		goto aw
	}
	f = bF
	g = 1
a:
	jN = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[33])))
	if f7 == 0 {
		goto ax
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[34])))
	if f^1|base.B2i32(jP == 0) != 0 {
		bE = f7
		goto ay
	}
	cf = m.G1
	Fn1920(m, cf+59835, g, cf+3383)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[33])))
	if f8 == 0 {
		goto e
	}
	bE = f8
ay:
	jQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[33]))) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f9 {
		goto e
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ga
	if ga != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
e:
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[33])))
	if jW != 0 {
		goto az
	}
	gb = -1
aA:
	cg = gb
	goto x
au:
	ge = m.G1
	gf = m.G6
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+123229)
	a = m.M
	cg = -1
	goto x
aw:
	ck = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ck {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ck + 1
aB:
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[35]))) = cm
	if cm == 0 {
		f = bF
		g = 1
		goto a
	}
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[36]))) = co
	if co == 0 {
		f = bF
		g = 1
		goto a
	}
	cp = 0
	bG = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[33])))
	gi = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[35])))
	gj = m.Env.PyObject_SetAttrString(m, gh, bG+95811, gi)
	a = m.M
	if !(cp <= gj) {
		f = cp
		g = 1
		goto a
	}
	gk = m.G7
	bH = *(*int32)(unsafe.Add(a, uint32(gk)))
	if bH&-65536 == 51314688 {
		goto aC
	}
	cq = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bH) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bH)>>(uint(cq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bI + 59840
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bI + 54375
	cr = d + 48
	gl = m.Env.PyOS_snprintf(m, cr, int32(200), bI+72655, d+cq)
	a = m.M
	cs = 1
	bJ = 0
	gm = m.Env.PyErr_WarnEx(m, bJ, cr, cs)
	a = m.M
	if gm < bJ {
		f = bJ
		g = cs
		goto a
	}
aC:
	ct = 0
	gn = m.G1
	cu = m.Env.PyTuple_New(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[37]))) = cu
	if cu == 0 {
		f = ct
		g = 1
		goto a
	}
	cv = 0
	cw = m.G1
	cx = m.Env.PyBytes_FromStringAndSize(m, cw+125320, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[38]))) = cx
	if cx == 0 {
		f = cv
		g = 1
		goto a
	}
	cy = 0
	cz = m.G1
	cA = m.Env.PyUnicode_FromStringAndSize(m, cz+125320, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[39]))) = cA
	if cA == 0 {
		f = cy
		g = 1
		goto a
	}
	bK = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bK, int32(1430))
	a = m.M
	if v == bK {
		f = bK
		g = 1
		goto a
	}
	aF = v + 16
	cB = 0
	cC = cB
	bL = cB
aD:
	gp = m.G1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp+225600+bL))))
	al = cC
	bd = gq | 65280
	S = bL + 1
aE:
	if bd&1 == 0 {
		goto aF
	}
	gr = m.G1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr+225600+S))))
	*(*uint8)(unsafe.Add(a, uint32(aF+al))) = uint8(gs)
	cD = 1
	bf = al + cD
	bg = S + cD
aG:
	if 1430 <= uint32(bf) {
		goto aH
	}
	if bd&512 == 0 {
		cC = bf
		bL = bg
		goto aD
	}
	al = bf
	bd = int32(uint32(bd) >> 1)
	S = bg
	goto aE
aH:
	if bg != 840 {
		goto aI
	}
	bQ = 0
	bh = bQ
	bR = bQ
	bS = bQ
aJ:
	gw = m.G1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(gw+225296+bh))))
	cI = 0
	bi = m.Env.PyUnicode_DecodeUTF8(m, aF+bR, cH, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	if bi == cI {
		bj = bi
		goto y
	}
	if uint32(bS) < 16 {
		bj = bi
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bj = gx
y:
	if bj != 0 {
		goto aK
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	f = 0
	g = 1
	goto a
aF:
	cE = S + 2
	gt = m.G1
	cF = gt + 225600 + S
	cG = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	bM = cG & 255
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+1))))
	if cG <= -1 {
		goto aL
	}
	bN = cE
	be = aG
	bO = bM
z:
	bP = be + 3
	if bP == 0 {
		goto aM
	}
	base.MemoryCopy(m, aF+al, aF+(al-(bO+be))+-3, bP)
aM:
	bf = bP + al
	bg = bN
	goto aG
aL:
	if !(base.I32_extend8_s(aG) < 0) {
		bN = cE
		be = aG & 31
		bO = aG<<2&384 + bM
		goto z
	}
	gu = m.G1
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu+225600+S+2))))
	bN = S + 3
	be = gv
	bO = aG<<7&16256 + bM
	goto z
A:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = f5
	g = f6
	goto a
aI:
	jK = m.G1
	jL = m.G6
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetString(m, jM, jK+71636)
	a = m.M
	cd = 1
	ce = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f3 {
		f = ce
		g = cd
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f4
	if f4 != 0 {
		f = ce
		g = cd
		goto a
	}
	f5 = ce
	f6 = cd
	goto A
aN:
	gz = m.G1
	bk = aF + cL
	cN = m.Env.PyBytes_FromStringAndSize(m, bk, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[40]))) = cN
	if cN == 0 {
		goto h
	}
	gA = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, bk+44, int32(46))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[41]))) = cO
	if cO == 0 {
		goto h
	}
	gB = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, bk+90, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[42]))) = cP
	if cP == 0 {
		goto h
	}
	gC = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, bk+143, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[43]))) = cQ
	if cQ == 0 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bT = 116
aO:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD+967300+bT)))
	gF = m.Env.PyObject_Hash(m, gE)
	a = m.M
	if gF == -1 {
		goto k
	}
	cT = bT + 4
	if cT != 424 {
		bT = cT
		goto aO
	}
	gG = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	cU = 1
	aH = m.Env.PyTuple_Pack(m, cU, d)
	a = m.M
	if aH == 0 {
		goto aP
	}
	cV = m.G1
	cW = Fn1903(m, 0, cV+795968, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[44]))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cX {
		cZ = cW
		goto aQ
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cY
	if cY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aR:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[44])))
	cZ = gI
aQ:
	if cZ != 0 {
		goto C
	}
aP:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto C
	}
	f = cU
	g = 1
	goto a
aK:
	gy = m.G1
	*(*int32)(unsafe.Add(a, uint32(gy+967300+bh+116))) = bj
	cL = bR + cH
	cM = bS + 1
	if cM != 73 {
		bh = bh + 4
		bR = cL
		bS = cM
		goto aJ
	}
	goto aN
h:
	cb = 1
	cc = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f1 {
		f = cc
		g = cb
		goto a
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f2
	if f2 == 0 {
		f5 = cc
		f6 = cb
		goto A
	}
	f = cc
	g = cb
	goto a
C:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK != 0 {
		goto c
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[45])))
	if gM == 0 {
		goto aS
	}
	bU = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[33])))
	gO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[46])))
	gP = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[47])))
	gQ = m.Env.PyObject_SetAttr(m, gN, gO, gP)
	a = m.M
	if gQ < 0 {
		goto c
	}
aS:
	bV = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bV == 0 {
		goto c
	}
	gR = m.G1
	gS = m.Env.PyDict_GetItemString(m, bV, gR+59840)
	a = m.M
	if gS != 0 {
		goto aT
	}
	c0 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[33])))
	gU = m.Env.PyDict_SetItemString(m, bV, c0+59840, gT)
	a = m.M
	if gU < 0 {
		goto c
	}
aT:
	gV = Fn1904(m)
	a = m.M
	if gV < 0 {
		goto c
	}
	gW = Fn1905(m)
	a = m.M
	if gW < 0 {
		goto c
	}
	gX = Fn1906(m)
	a = m.M
	if gX < 0 {
		goto c
	}
	gY = Fn1907(m)
	a = m.M
	if gY < 0 {
		goto c
	}
	gZ = Fn1908(m)
	a = m.M
	if gZ < 0 {
		goto c
	}
	am = 1
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[48])))
	c1 = 0
	an = Fn1909(m, g1, c1, c1)
	a = m.M
	if an != 0 {
		goto aU
	}
	f = am
	g = 3
	goto a
c:
	f0 = 1
	f = f0
	g = f0
	goto a
aU:
	c2 = 0
	c3 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[34])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[49])))
	g4 = m.Env.PyDict_SetItem(m, g2, g3, an)
	a = m.M
	if c2 <= g4 {
		goto aV
	}
	I = an
	J = 3
	K = 0
	L = c2
f:
	fL = 0
	z = I
	A = J
	B = K
	C = L
	D = fL
	E = fL
d:
	bs = z
	bt = A
	bu = B
	bv = 0
	bw = C
	bx = D
	by = E
l:
	ag = bs
	ay = bt
	az = 0
	aA = bu
	aB = bv
	aC = bw
	aD = bx
	aE = by
i:
	fM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fM {
		goto D
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fN
	if fN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	if aC == 0 {
		aV = ay
		aW = az
		aX = aA
		aY = aB
		aZ = aD
		a0 = aE
		goto m
	}
	j = ay
	k = az
	l = aA
	n = aB
	o = aC
	p = aD
	q = aE
b:
	fO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fO {
		aV = j
		aW = k
		aX = l
		aY = n
		aZ = p
		a0 = q
		goto m
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fP
	if fP != 0 {
		aV = j
		aW = k
		aX = l
		aY = n
		aZ = p
		a0 = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aV = j
	aW = k
	aX = l
	aY = n
	aZ = p
	a0 = q
m:
	if aX == 0 {
		a7 = aV
		a8 = aW
		a9 = aY
		ba = aZ
		bb = a0
		goto n
	}
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
E:
	fQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fQ {
		a7 = a1
		a8 = a2
		a9 = a4
		ba = a5
		bb = a6
		goto n
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fR
	if fR != 0 {
		a7 = a1
		a8 = a2
		a9 = a4
		ba = a5
		bb = a6
		goto n
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a7 = a1
	a8 = a2
	a9 = a4
	ba = a5
	bb = a6
n:
	if ba == 0 {
		ah = a7
		ai = a8
		aj = a9
		ak = bb
		goto o
	}
	bz = a7
	bA = a8
	bB = a9
	bC = ba
	bD = bb
aW:
	fS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fS {
		ah = bz
		ai = bA
		aj = bB
		ak = bD
		goto o
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fT
	if fT != 0 {
		ah = bz
		ai = bA
		aj = bB
		ak = bD
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	ah = bz
	ai = bA
	aj = bB
	ak = bD
o:
	if ak == 0 {
		goto p
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fU {
		goto p
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fV
	if fV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fW {
		goto q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fX
	if fX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ai == 0 {
		f = am
		g = ah
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fY {
		f = am
		g = ah
		goto a
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fZ
	if fZ != 0 {
		f = am
		g = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	f = am
	g = ah
	goto a
aV:
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		goto F
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	bl = 0
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[50])))
	ao = Fn1909(m, g6, bl, bl)
	a = m.M
	if ao == 0 {
		f = am
		g = 4
		goto a
	}
	c6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[34])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[50])))
	g9 = m.Env.PyDict_SetItem(m, g7, g8, ao)
	a = m.M
	if !(0 <= g9) {
		I = ao
		J = 4
		K = 0
		L = bl
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	c9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[52])))
	T = Fn1909(m, hb, d+48, 1)
	a = m.M
	if T == 0 {
		f = 1
		g = 6
		goto a
	}
	da = 6
	hc = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[51])))
	ap = Fn1910(m, T, db)
	a = m.M
	if ap == 0 {
		I = T
		J = da
		K = 0
		L = bl
		goto f
	}
	dc = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[34])))
	hf = m.Env.PyDict_SetItem(m, he, db, ap)
	a = m.M
	if !(dc <= hf) {
		I = T
		J = da
		K = dc
		L = ap
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto I
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	dh = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[54])))
	U = Fn1909(m, hh, d+48, 1)
	a = m.M
	if U == 0 {
		f = 1
		g = 8
		goto a
	}
	di = 8
	hi = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[53])))
	aq = Fn1910(m, U, dj)
	a = m.M
	if aq == 0 {
		fI = U
		fJ = di
		goto J
	}
	dk = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[34])))
	hl = m.Env.PyDict_SetItem(m, hk, dj, aq)
	a = m.M
	if hl < dk {
		I = U
		J = di
		K = dk
		L = aq
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dl {
		goto K
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dm
	if dm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto L
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	dp = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[56])))
	V = Fn1909(m, hn, d+48, 1)
	a = m.M
	if V != 0 {
		goto aX
	}
	f = 1
	g = 9
	goto a
J:
	fK = 0
	I = fI
	J = fJ
	K = fK
	L = fK
	goto f
aX:
	dq = 9
	ho = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[55])))
	ar = Fn1910(m, V, dr)
	a = m.M
	if ar == 0 {
		fI = V
		fJ = dq
		goto J
	}
	ds = 0
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[34])))
	hr = m.Env.PyDict_SetItem(m, hq, dr, ar)
	a = m.M
	if hr < ds {
		I = V
		J = dq
		K = ds
		L = ar
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dt {
		goto M
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = du
	if du != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	dv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dv {
		goto N
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dw
	if dw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
N:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[50])))
	N = Fn1911(m, ht)
	a = m.M
	if N == 0 {
		goto O
	}
	hu = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[57])))
	hv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dy == 0 {
		goto aY
	}
	hw = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, N, dx)
	a = m.M
	W = hw
aZ:
	if W != 0 {
		goto a0
	}
	e1 = 11
	e2 = 0
	e3 = N
a1:
	b6 = 0
	a1 = e1
	a2 = e2
	a3 = e3
	a4 = b6
	a5 = b6
	a6 = b6
	goto E
O:
	f = 1
	g = 11
	goto a
aY:
	hx = m.Env.PyObject_GetAttr(m, N, dx)
	a = m.M
	W = hx
	goto aZ
P:
	ca = 0
	bz = fG
	bA = ca
	bB = ca
	bC = fH
	bD = ca
	goto aW
j:
	bs = bp
	bt = bq
	bu = c
	bv = br
	bw = b
	bx = e
	by = 0
	goto l
g:
	fF = 0
	j = ab
	k = fF
	l = ac
	n = fF
	o = ad
	p = ae
	q = af
	goto b
r:
	ab = b9
	ac = c
	ad = b
	ae = e
	af = 0
	goto g
a2:
	e4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e4 {
		goto Q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e5
	if e5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	e6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e6 + 1
a3:
	w = Fn1913(m, s)
	a = m.M
	if w != 0 {
		goto a4
	}
	e7 = 0
	a1 = e0
	a2 = eZ
	a3 = s
	a4 = e7
	a5 = s
	a6 = e7
	goto E
a0:
	dz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dz {
		goto R
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dA
	if dA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[46])))
	aI = Fn1911(m, hz)
	a = m.M
	if aI == 0 {
		fG = 11
		fH = W
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aI
	as = Fn1912(m, W, d+52, -2147483647)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		goto S
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	dD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dD {
		goto T
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dE
	if dE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if as == 0 {
		goto O
	}
	bW = 0
	dF = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[34])))
	hB = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[58])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, as)
	a = m.M
	if !(bW <= hC) {
		I = as
		J = 11
		K = 0
		L = bW
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dG {
		goto U
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dH
	if dH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
U:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[55])))
	O = Fn1911(m, hE)
	a = m.M
	if O == 0 {
		f = 1
		g = 14
		goto a
	}
	hF = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[59])))
	hG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dJ == 0 {
		goto a5
	}
	hH = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, O, dI)
	a = m.M
	X = hH
a6:
	if X != 0 {
		goto a7
	}
	I = O
	J = 14
	K = 0
	L = bW
	goto f
a5:
	hI = m.Env.PyObject_GetAttr(m, O, dI)
	a = m.M
	X = hI
	goto a6
a7:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		goto V
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	if dL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	r = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if r == 0 {
		fG = 14
		fH = X
		goto P
	}
	dM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dM {
		goto W
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dN
	if dN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + 1
a8:
	bm = 14
	c = Fn1913(m, r)
	a = m.M
	if c == 0 {
		bX = 0
		z = r
		A = bm
		B = bX
		C = bX
		D = r
		E = bX
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto X
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	if dQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	dR = 0
	e = Fn1914(m, c)
	a = m.M
	if e == 0 {
		dS = 0
		z = r
		A = bm
		B = c
		C = dS
		D = dS
		E = dR
		goto d
	}
	bY = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[60])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[61])))
	hK = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[62])))
	b = Fn1915(m, e, c, dT, dT, hJ, hK)
	a = m.M
	if b == 0 {
		z = r
		A = bm
		B = c
		C = 0
		D = e
		E = dR
		goto d
	}
	if c == r {
		goto a9
	}
	dU = 0
	hL = m.G1
	hM = m.Env.PyDict_SetItemString(m, b, hL+96764, r)
	a = m.M
	if hM < dU {
		z = r
		A = bm
		B = c
		C = b
		D = e
		E = dU
		goto d
	}
a9:
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dW
	if dW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		ab = 22
		ac = c
		ad = b
		ae = e
		af = 0
		goto g
	}
	dX = 0
	bZ = 22
	dY = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[63])))
	hO = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[64])))
	hP = m.Env.PyDict_SetItem(m, x, hN, hO)
	a = m.M
	if hP < dX {
		z = x
		A = bZ
		B = c
		C = b
		D = e
		E = dX
		goto d
	}
	b0 = 0
	dZ = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[65])))
	hR = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[66])))
	hS = m.Env.PyDict_SetItem(m, x, hQ, hR)
	a = m.M
	if hS < b0 {
		bp = x
		bq = bZ
		br = b0
		goto j
	}
	aJ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[67])))
	hU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[61])))
	hV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[34])))
	hW = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[68])))
	F = Fn1916(m, aJ+795904, hT, hU, hV, hW)
	a = m.M
	if F == 0 {
		bp = x
		bq = bZ
		br = b0
		goto j
	}
	hX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = x
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
	if aK == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hZ = m.G16
	h0 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[69])))
	if hY != hZ {
		goto ba
	}
	h1 = m.Env.PyDict_SetItem(m, b, d0, F)
	a = m.M
	d1 = h1
bb:
	d2 = 0
	if d2 <= d1 {
		goto bc
	}
	j = 22
	k = 0
	l = c
	n = d2
	o = b
	p = e
	q = F
	goto b
ba:
	h2 = m.Env.PyObject_SetItem(m, b, d0, F)
	a = m.M
	d1 = h2
	goto bb
bc:
	d3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d3 {
		goto Z
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d4
	if d4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	at = 25
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b9 = at
		goto r
	}
	d5 = 0
	d6 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[70])))
	h4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[71])))
	h5 = m.Env.PyDict_SetItem(m, h, h3, h4)
	a = m.M
	if !(d5 <= h5) {
		j = at
		k = 0
		l = c
		n = d5
		o = b
		p = e
		q = h
		goto b
	}
	d7 = 0
	d8 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[72])))
	h7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[73])))
	h8 = m.Env.PyDict_SetItem(m, h, h6, h7)
	a = m.M
	if !(d7 <= h8) {
		j = at
		k = 0
		l = c
		n = d7
		o = b
		p = e
		q = h
		goto b
	}
	d9 = 0
	ea = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[74])))
	ia = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[75])))
	ib = m.Env.PyDict_SetItem(m, h, h9, ia)
	a = m.M
	if !(d9 <= ib) {
		j = at
		k = 0
		l = c
		n = d9
		o = b
		p = e
		q = h
		goto b
	}
	b1 = 0
	eb = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[65])))
	id = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[53])))
	ie = m.Env.PyDict_SetItem(m, h, ic, id)
	a = m.M
	if !(b1 <= ie) {
		j = at
		k = 0
		l = c
		n = b1
		o = b
		p = e
		q = h
		goto b
	}
	aL = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[76])))
	ih = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[61])))
	ii = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[34])))
	ij = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[77])))
	t = Fn1916(m, aL+795920, ig, ih, ii, ij)
	a = m.M
	if t == 0 {
		j = at
		k = 0
		l = c
		n = b1
		o = b
		p = e
		q = h
		goto b
	}
	ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	bn = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[78])))
	ec = m.Env.PyObject_CallObject(m, im, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = ec
	ed = 25
	if ec == 0 {
		ag = t
		ay = ed
		az = bn
		aA = c
		aB = 0
		aC = b
		aD = e
		aE = h
		goto i
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[55])))
	P = Fn1911(m, io)
	a = m.M
	if P == 0 {
		ag = t
		ay = 29
		az = bn
		aA = c
		aB = 0
		aC = b
		aD = e
		aE = h
		goto i
	}
	ip = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[79])))
	iq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if ef == 0 {
		goto bd
	}
	ir = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, P, ee)
	a = m.M
	b2 = ir
be:
	if b2 != 0 {
		goto bf
	}
	ag = t
	ay = 29
	az = bn
	aA = c
	aB = P
	aC = b
	aD = e
	aE = h
	goto i
bd:
	is = m.Env.PyObject_GetAttr(m, P, ee)
	a = m.M
	b2 = is
	goto be
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = h
	it = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(it)+8)) = b2
	iu = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = iu + 928
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	if aM == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iw = m.G16
	ix = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[80])))
	if iv != iw {
		goto bg
	}
	iy = m.Env.PyDict_SetItem(m, b, ei, t)
	a = m.M
	ej = iy
bh:
	ek = 0
	if ej < ek {
		z = t
		A = ed
		B = c
		C = b
		D = e
		E = ek
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto ab
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto bi
	}
	ab = 42
	ac = c
	ad = b
	ae = e
	af = 0
	goto g
bg:
	iz = m.Env.PyObject_SetItem(m, b, ei, t)
	a = m.M
	ej = iz
	goto bh
bi:
	en = 0
	au = 42
	eo = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[70])))
	iB = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[71])))
	iC = m.Env.PyDict_SetItem(m, i, iA, iB)
	a = m.M
	if iC < en {
		z = i
		A = au
		B = c
		C = b
		D = e
		E = en
		goto d
	}
	ep = 0
	eq = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[72])))
	iE = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[73])))
	iF = m.Env.PyDict_SetItem(m, i, iD, iE)
	a = m.M
	if iF < ep {
		z = i
		A = au
		B = c
		C = b
		D = e
		E = ep
		goto d
	}
	er = 0
	es = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[81])))
	iH = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[82])))
	iI = m.Env.PyDict_SetItem(m, i, iG, iH)
	a = m.M
	if iI < er {
		z = i
		A = au
		B = c
		C = b
		D = e
		E = er
		goto d
	}
	b3 = 0
	et = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[65])))
	iK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[66])))
	iL = m.Env.PyDict_SetItem(m, i, iJ, iK)
	a = m.M
	if iL < b3 {
		bp = i
		bq = au
		br = b3
		goto j
	}
	aN = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[83])))
	iN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[61])))
	iO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[34])))
	iP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[84])))
	u = Fn1916(m, aN+795936, iM, iN, iO, iP)
	a = m.M
	if u == 0 {
		bp = i
		bq = au
		br = b3
		goto j
	}
	iQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	aO = 0
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[78])))
	eu = m.Env.PyObject_CallObject(m, iS, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = eu
	if eu == aO {
		bs = i
		bt = au
		bu = c
		bv = aO
		bw = b
		bx = e
		by = u
		goto l
	}
	ev = 46
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[55])))
	Q = Fn1911(m, iU)
	a = m.M
	if Q == 0 {
		bs = i
		bt = ev
		bu = c
		bv = aO
		bw = b
		bx = e
		by = u
		goto l
	}
	iV = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[85])))
	iW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if ex == 0 {
		goto bj
	}
	iX = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, Q, ew)
	a = m.M
	b4 = iX
bk:
	if b4 == 0 {
		ag = i
		ay = ev
		az = Q
		aA = c
		aB = aO
		aC = b
		aD = e
		aE = u
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ey {
		goto ac
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ez
	if ez != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = i
	iZ = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(iZ)+8)) = b4
	i0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = i0 + 929
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
	if aP == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i2 = m.G16
	i3 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[86])))
	if i1 != i2 {
		goto bl
	}
	i4 = m.Env.PyDict_SetItem(m, b, eA, u)
	a = m.M
	eB = i4
bm:
	eC = 0
	if eC <= eB {
		goto bn
	}
	j = 42
	k = 0
	l = c
	n = eC
	o = b
	p = e
	q = u
	goto b
bj:
	iY = m.Env.PyObject_GetAttr(m, Q, ew)
	a = m.M
	b4 = iY
	goto bk
bl:
	i5 = m.Env.PyObject_SetItem(m, b, eA, u)
	a = m.M
	eB = i5
	goto bm
bn:
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		goto ad
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	aQ = 58
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		b9 = aQ
		goto r
	}
	b5 = 0
	eF = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[65])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[87])))
	i8 = m.Env.PyDict_SetItem(m, G, i6, i7)
	a = m.M
	if !(b5 <= i8) {
		j = aQ
		k = 0
		l = c
		n = G
		o = b
		p = e
		q = b5
		goto b
	}
	aR = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[88])))
	ja = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[61])))
	jb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[34])))
	jc = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[89])))
	Y = Fn1916(m, aR+795952, i9, ja, jb, jc)
	a = m.M
	if Y == 0 {
		j = aQ
		k = 0
		l = c
		n = G
		o = b
		p = e
		q = b5
		goto b
	}
	jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = G
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS + 1
	if aS == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eG
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Y
	Z = Fn1912(m, jf, d+52, -2147483647)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eH {
		goto ae
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eI
	if eI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	if Z == 0 {
		ab = aQ
		ac = c
		ad = b
		ae = e
		af = eG
		goto g
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jh = m.G16
	ji = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[91])))
	if jg != jh {
		goto bo
	}
	jj = m.Env.PyDict_SetItem(m, b, eJ, Z)
	a = m.M
	eK = jj
bp:
	eL = 0
	if eL <= eK {
		goto bq
	}
	j = aQ
	k = 0
	l = c
	n = eL
	o = b
	p = e
	q = Z
	goto b
bo:
	jk = m.Env.PyObject_SetItem(m, b, eJ, Z)
	a = m.M
	eK = jk
	goto bp
bq:
	eM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eM {
		goto af
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eN
	if eN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	eO = 14
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[60])))
	aa = Fn1919(m, e, jm, c, b)
	a = m.M
	if aa == 0 {
		b9 = eO
		goto r
	}
	jn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	eP = 0
	eQ = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[34])))
	jp = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[60])))
	jq = m.Env.PyDict_SetItem(m, jo, jp, aa)
	a = m.M
	if !(eP <= jq) {
		j = eO
		k = 0
		l = c
		n = eP
		o = b
		p = e
		q = aa
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eR {
		goto ag
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eS
	if eS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eT {
		goto ah
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eU
	if eU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ah:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto ai
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aj
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[60])))
	av = Fn1911(m, js)
	a = m.M
	if av == 0 {
		f = 1
		g = 75
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = av
	eZ = 0
	e0 = 75
	s = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if s != 0 {
		goto a2
	}
	e1 = e0
	e2 = eZ
	e3 = av
	goto a1
a4:
	e8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e8 {
		goto ak
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e9
	if e9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	bo = 75
	fa = 0
	y = Fn1914(m, w)
	a = m.M
	if y == 0 {
		ab = bo
		ac = 0
		ad = w
		ae = s
		af = fa
		goto g
	}
	b7 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[92])))
	jt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[61])))
	ju = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[93])))
	H = Fn1915(m, y, w, fb, fb, jt, ju)
	a = m.M
	if H == 0 {
		ab = bo
		ac = y
		ad = w
		ae = s
		af = fa
		goto g
	}
	if w == s {
		goto br
	}
	fc = 0
	jv = m.G1
	jw = m.Env.PyDict_SetItemString(m, H, jv+96764, s)
	a = m.M
	if jw < fc {
		fD = fc
		fE = s
		goto bs
	}
br:
	fd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fd {
		goto al
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fe
	if fe != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	ff = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[92])))
	R = Fn1919(m, y, jy, w, H)
	a = m.M
	if R != 0 {
		goto bt
	}
	fD = ff
	fE = 0
bs:
	j = bo
	k = 0
	l = y
	n = fD
	o = w
	p = fE
	q = H
	goto b
bt:
	jz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[51])))
	aT = Fn1911(m, jB)
	a = m.M
	if aT == 0 {
		b8 = ff
		goto w
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fg
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jD
	aU = Fn1912(m, aT, d+52, -2147483647)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fh {
		goto am
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fi
	if fi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
am:
	if aU == 0 {
		b8 = fg
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = R
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fj
	aw = Fn1912(m, aU, d+52, -2147483647)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
an:
	if aw == 0 {
		b8 = fj
		goto w
	}
	fm = 0
	fn = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[34])))
	jF = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[92])))
	jG = m.Env.PyDict_SetItem(m, jE, jF, aw)
	a = m.M
	if fm <= jG {
		goto bu
	}
	j = bo
	k = aw
	l = y
	n = fm
	o = w
	p = R
	q = H
	goto b
w:
	j = 74
	k = 0
	l = y
	n = b8
	o = w
	p = R
	q = H
	goto b
bu:
	fo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fo {
		goto ao
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fp
	if fp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ao:
	fq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fq {
		goto ap
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fr
	if fr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	fs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fs {
		goto aq
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ft
	if ft != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	fu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fu {
		goto ar
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fv
	if fv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fw {
		goto as
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fx
	if fx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		goto c
	}
	fy = 0
	fz = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[34])))
	jI = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[95])))
	jJ = m.Env.PyDict_SetItem(m, jH, jI, ax)
	a = m.M
	if !(fy <= jJ) {
		fA = 0
		ab = 1
		ac = fy
		ad = ax
		ae = fA
		af = fA
		goto g
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fB {
		goto e
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fC
	if fC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
ax:
	jR = m.Env.PyErr_Occurred(m)
	a = m.M
	if jR != 0 {
		goto e
	}
	jS = m.G1
	jT = m.G3
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	m.Env.PyErr_SetString(m, jU, jS+59835)
	a = m.M
	goto e
az:
	gb = 0
	goto aA
}
func Fn7249(m *base.Module, l0 int32) int32 {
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
	bt = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[96]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[97]))) = aC
	aQ = 0
	if aC != 0 {
		goto ag
	}
	b = aQ
	c = 1
a:
	i8 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[96])))
	if eL == 0 {
		goto ah
	}
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[97])))
	if b^1|base.B2i32(ja == 0) != 0 {
		aP = eL
		goto ai
	}
	br = m.G1
	Fn7263(m, br+22295, c, br+2193)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[96])))
	if eM == 0 {
		goto f
	}
	aP = eM
ai:
	jb = m.G1
	*(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[96]))) = 0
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
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[96])))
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
	m.Env.PyErr_SetString(m, eU, eS+120324)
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
	by = m.Env.PyImport_AddModuleRef(m, bx+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[98]))) = by
	if by == 0 {
		b = aQ
		c = 1
		goto a
	}
	bz = m.G1
	bA = m.Env.PyImport_AddModuleRef(m, bz+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[99]))) = bA
	if bA == 0 {
		b = aQ
		c = 1
		goto a
	}
	bB = 0
	aR = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[96])))
	eW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[98])))
	eX = m.Env.PyObject_SetAttrString(m, eV, aR+95811, eW)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aT + 22300
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aT + 54375
	bD = e + 48
	eZ = m.Env.PyOS_snprintf(m, bD, int32(200), aT+72655, e+bC)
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
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[100]))) = bG
	if bG == 0 {
		b = bF
		c = 1
		goto a
	}
	bH = 0
	bI = m.G1
	bJ = m.Env.PyBytes_FromStringAndSize(m, bI+125320, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[101]))) = bJ
	if bJ == 0 {
		b = bH
		c = 1
		goto a
	}
	bK = 0
	bL = m.G1
	bM = m.Env.PyUnicode_FromStringAndSize(m, bL+125320, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[102]))) = bM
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
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+481312+aW))))
	O = bO
	aD = e3 | 65280
	G = aW + 1
ao:
	if aD&1 == 0 {
		goto ap
	}
	e4 = m.G1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+481312+G))))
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
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+480944+aH))))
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
	bR = e6 + 481312 + G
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
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+481312+G+2))))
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
	m.Env.PyErr_SetString(m, i7, i5+71636)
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
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[103]))) = bZ
	if bZ == 0 {
		goto g
	}
	fe = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, H+108, int32(172))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[104]))) = b0
	if b0 == 0 {
		goto g
	}
	ff = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, H+280, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[105]))) = b1
	if b1 == 0 {
		goto g
	}
	fg = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, H+343, int32(91))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[106]))) = b2
	if b2 == 0 {
		goto g
	}
	fh = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, H+434, int32(160))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[107]))) = b3
	if b3 == 0 {
		goto g
	}
	fi = m.G1
	b4 = m.Env.PyBytes_FromStringAndSize(m, H+594, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[108]))) = b4
	if b4 == 0 {
		goto g
	}
	fj = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, H+666, int32(120))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[109]))) = b5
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk+1016980+a4)))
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
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[110]))) = b9
	if b9 == 0 {
		b = a6
		c = a5
		goto a
	}
	fo = m.G1
	ca = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[111]))) = ca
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
	cd = Fn7250(m, 0, cc+874592, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[112]))) = cd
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(fc+1016980+aH+128))) = aJ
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
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[113])))
	if fw == 0 {
		goto aC
	}
	a7 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[96])))
	fy = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[114])))
	fz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[115])))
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
	fC = m.Env.PyDict_GetItemString(m, a8, fB+22300)
	a = m.M
	if fC != 0 {
		goto aD
	}
	ch = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[96])))
	fE = m.Env.PyDict_SetItemString(m, a8, ch+22300, fD)
	a = m.M
	if fE < 0 {
		goto d
	}
aD:
	fF = Fn7251(m)
	a = m.M
	if fF < 0 {
		goto d
	}
	fG = Fn7252(m)
	a = m.M
	if fG < 0 {
		goto d
	}
	fH = Fn7253(m)
	a = m.M
	if fH < 0 {
		goto d
	}
	fI = Fn7254(m)
	a = m.M
	if fI < 0 {
		goto d
	}
	fJ = Fn7255(m)
	a = m.M
	if fJ < 0 {
		goto d
	}
	P = 1
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[116])))
	aK = 0
	Q = Fn7256(m, fL, aK, aK, aK, aK)
	a = m.M
	if Q == 0 {
		b = P
		c = 5
		goto a
	}
	ci = 0
	cj = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[97])))
	fN = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[116])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fP
	a9 = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[118])))
	I = Fn7256(m, fQ, e+48, 1, a9, a9)
	a = m.M
	if I == 0 {
		b = 1
		c = 6
		goto a
	}
	cn = 6
	fR = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[117])))
	R = Fn7257(m, I, co)
	a = m.M
	if R == 0 {
		d = I
		f = cn
		g = a9
		goto b
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[97])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = fX
	ji = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = ji
	ba = 0
	fY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[123])))
	i = Fn7256(m, fY, e+48, 5, ba, ba)
	a = m.M
	if i == 0 {
		b = 1
		c = 7
		goto a
	}
	ak = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[124])))
	cu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[122])))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[120])))
	y = 7
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[119])))
	S = Fn7257(m, i, cx)
	a = m.M
	if S == 0 {
		d = i
		f = y
		g = ba
		goto b
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[97])))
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
	T = Fn7257(m, i, cw)
	a = m.M
	if T == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[97])))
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
	U = Fn7257(m, i, cv)
	a = m.M
	if U == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[97])))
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
	V = Fn7257(m, i, cu)
	a = m.M
	if V == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[97])))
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
	W = Fn7257(m, i, ct)
	a = m.M
	if W == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[97])))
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
	ge = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gf
	bc = 0
	gg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[127])))
	z = Fn7256(m, gg, e+48, 2, bc, bc)
	a = m.M
	if z == 0 {
		b = 1
		c = 9
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[126])))
	aL = 9
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[125])))
	X = Fn7257(m, z, cM)
	a = m.M
	if X == 0 {
		d = z
		f = aL
		g = bc
		goto b
	}
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[97])))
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
	Y = Fn7257(m, z, cL)
	a = m.M
	if Y == 0 {
		d = z
		f = aL
		g = 0
		goto b
	}
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[97])))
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
	gn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[129])))
	cT = 1
	gq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[130])))
	J = Fn7256(m, gp, e+48, cT, gq, cT)
	a = m.M
	if J == 0 {
		b = 1
		c = 11
		goto a
	}
	cU = 11
	gr = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[128])))
	Z = Fn7257(m, J, cV)
	a = m.M
	if Z == 0 {
		d = J
		f = cU
		g = 0
		goto b
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[97])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[132])))
	c0 = 1
	gx = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[133])))
	K = Fn7256(m, gw, e+48, c0, gx, c0)
	a = m.M
	if K == 0 {
		b = 1
		c = 12
		goto a
	}
	c1 = 12
	gy = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[131])))
	aa = Fn7257(m, K, c2)
	a = m.M
	if aa == 0 {
		d = K
		f = c1
		g = 0
		goto b
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[97])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[135])))
	c7 = 1
	gE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[136])))
	L = Fn7256(m, gD, e+48, c7, gE, c7)
	a = m.M
	if L == 0 {
		b = 1
		c = 13
		goto a
	}
	c8 = 13
	gF = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[134])))
	ab = Fn7257(m, L, c9)
	a = m.M
	if ab == 0 {
		d = L
		f = c8
		g = 0
		goto b
	}
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[97])))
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
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[119])))
	A = Fn7258(m, gK)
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
	gP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gP
	bg = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[138])))
	N = Fn7256(m, gQ, e+48, 1, bg, bg)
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
	dl = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[137])))
	ac = Fn7257(m, N, dl)
	a = m.M
	if ac == 0 {
		d = N
		f = dk
		g = bg
		goto b
	}
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[97])))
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
	gV = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[139])))
	gW = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[140])))
	gX = m.Env.PyDict_SetItem(m, v, gV, gW)
	a = m.M
	if gX < dq {
		d = v
		f = bh
		g = dq
		goto b
	}
	ds = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[141])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[142])))
	g0 = m.Env.PyDict_SetItem(m, v, gY, gZ)
	a = m.M
	if !(0 <= g0) {
		d = v
		f = bh
		g = 0
		goto b
	}
	al = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[143])))
	g2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[144])))
	g3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[97])))
	g4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[145])))
	C = Fn7259(m, al+874480, g1, g2, g3, g4)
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
	g6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[97])))
	g7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[143])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[146])))
	ha = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[147])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[148])))
	hd = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[149])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[141])))
	hg = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[142])))
	hh = m.Env.PyDict_SetItem(m, p, hf, hg)
	a = m.M
	if hh < bi {
		j = aM
		k = bi
		h = p
		goto c
	}
	an = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[150])))
	hj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[144])))
	hk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[97])))
	hl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[151])))
	B = Fn7259(m, an+874496, hi, hj, hk, hl)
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
	bj = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[152])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[97])))
	hp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[150])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[146])))
	hs = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[120])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[153])))
	hv = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[154])))
	hw = m.Env.PyDict_SetItem(m, q, hu, hv)
	a = m.M
	if hw < dJ {
		d = q
		f = aN
		g = dJ
		goto b
	}
	dL = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[141])))
	hy = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[142])))
	hz = m.Env.PyDict_SetItem(m, q, hx, hy)
	a = m.M
	if !(0 <= hz) {
		d = q
		f = aN
		g = 0
		goto b
	}
	ap = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[155])))
	hB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[144])))
	hC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[97])))
	hD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[156])))
	D = Fn7259(m, ap+874512, hA, hB, hC, hD)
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
	hF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[97])))
	hG = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[155])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[125])))
	ar = Fn7258(m, hJ)
	a = m.M
	if ar == 0 {
		b = 1
		c = dQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = hL
	ad = Fn7260(m, ar, e+52, -2147483647)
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
	hM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[97])))
	hN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[157])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[146])))
	hQ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[120])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[153])))
	hT = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[158])))
	hU = m.Env.PyDict_SetItem(m, l, hS, hT)
	a = m.M
	if hU < dZ {
		j = ae
		k = dZ
		h = l
		goto c
	}
	d1 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[141])))
	hW = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[142])))
	hX = m.Env.PyDict_SetItem(m, l, hV, hW)
	a = m.M
	if hX < 0 {
		aA = ae
		aB = l
		goto h
	}
	as = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[159])))
	hZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[144])))
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[97])))
	h1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[160])))
	r = Fn7259(m, as+874528, hY, hZ, h0, h1)
	a = m.M
	if r == 0 {
		aA = ae
		aB = l
		goto h
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[161])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[157])))
	d4 = Fn7258(m, h6)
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
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = h8 + 3933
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
	h9 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[97])))
	ia = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[159])))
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
	ic = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[146])))
	id = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[120])))
	ie = m.Env.PyDict_SetItem(m, n, ic, id)
	a = m.M
	if ie < 0 {
		t = aO
		u = n
		goto e
	}
	d9 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[153])))
	ih = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[162])))
	ii = m.Env.PyDict_SetItem(m, n, ig, ih)
	a = m.M
	if ii < 0 {
		t = aO
		u = n
		goto e
	}
	ea = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[141])))
	ik = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[142])))
	il = m.Env.PyDict_SetItem(m, n, ij, ik)
	a = m.M
	if il < 0 {
		t = aO
		u = n
		goto e
	}
	au = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[163])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[144])))
	io = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[97])))
	ip = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[164])))
	s = Fn7259(m, au+874544, im, in, io, ip)
	a = m.M
	if s == 0 {
		t = aO
		u = n
		goto e
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[161])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[157])))
	ed = Fn7258(m, iu)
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
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = iw + 3934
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
	ix = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[97])))
	iy = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[163])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[146])))
	iB = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[165])))
	iC = m.Env.PyDict_SetItem(m, w, iA, iB)
	a = m.M
	if iC < ei {
		j = bl
		k = ei
		h = w
		goto c
	}
	ek = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[141])))
	iE = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[142])))
	iF = m.Env.PyDict_SetItem(m, w, iD, iE)
	a = m.M
	if iF < 0 {
		aA = bl
		aB = w
		goto h
	}
	aw = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[166])))
	iH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[144])))
	iI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[97])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[167])))
	E = Fn7259(m, aw+874560, iG, iH, iI, iJ)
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
	iL = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[97])))
	iM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[166])))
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
	iO = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[146])))
	iP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[126])))
	iQ = m.Env.PyDict_SetItem(m, x, iO, iP)
	a = m.M
	if iQ < 0 {
		t = bm
		u = x
		goto e
	}
	ep = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[141])))
	iS = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[142])))
	iT = m.Env.PyDict_SetItem(m, x, iR, iS)
	a = m.M
	if iT < 0 {
		t = bm
		u = x
		goto e
	}
	ay = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[168])))
	iV = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[144])))
	iW = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[97])))
	iX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[169])))
	F = Fn7259(m, ay+874576, iU, iV, iW, iX)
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
	iZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[97])))
	i0 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[168])))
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
	i2 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[97])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[170])))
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
	m.Env.PyErr_SetString(m, jf, jd+22295)
	a = m.M
	goto f
aj:
	eP = 0
	goto ak
}
func Fn10768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, fC, b, fD, bm, bn, bZ, bo, fE, fF, K, aP, fG, fH, fI, aQ int32
	var b0, d, aR, fJ, bp, fK, fL, fM, b1, fN, aS, fO, fP, fQ, b2, b3 int32
	var fR, k, b4, fS, fT, fU, fV, b5, b6, b7, b8, b9, ca, cb, cc, fW int32
	var fX, fY, fZ, cd, f0, f1, l, ce, bq, f2, f3, cf, cg, al, L, ch int32
	var ci, c, cj, f4, ck, f5, cl, f6, f7, f, aT, aU, f8, cm, f9, ga int32
	var gb, cn, gc, gd, co, ge, gf, cp, cq, br, N, cr, cs, gg, gh, bs int32
	var bt, ct, cu, gi, F, T, cv, gj, cw, gk, cx, gl, gm, g, G, aV int32
	var gn, cy, gp, gq, gr, cz, gs, gt, cA, gu, gv, cB, cC, bu, O, cD int32
	var cE, gw, gx, bv, bw, cF, cG, gy, H, U, B, cH, cI, cJ, aW, q int32
	var r, gz, gA, V, cK, cL, am, cM, cN, bx, cO, gB, by, gC, an, cP int32
	var cQ, gD, gE, gF, bz, cR, cS, I, gG, gH, aX, aY, cT, cU, cV, cW int32
	var ao, cX, W, cY, cZ, s, c0, c1, c2, c3, c4, gI, gJ, gK, gL, c5 int32
	var c6, c7, c8, gM, X, Y, c9, da, ap, db, dc, C, dd, de, df, aZ int32
	var n, o, gN, gO, Z, dg, dh, di, aa, dj, dk, dl, gP, bA, gQ, aq int32
	var dm, dn, gR, gS, gT, bB, ar, a0, do, dp, dq, dr, ds, gU, bC, gV int32
	var as, dt, du, gW, gX, gY, bD, J, gZ, g0, a1, a2, dv, dw, dx, dy int32
	var at, dz, ab, dA, dB, t, dC, dD, dE, dF, dG, g1, g2, g3, g4, dH int32
	var dI, dJ, dK, g5, dL, dM, dN, dO, dP, au, av, g6, g7, D, a3, g8 int32
	var dQ, g9, dR, ha, hb, P, dS, hc, dT, hd, dU, he, hf, Q, hg, hh int32
	var a4, bE, dV, dW, dX, dY, a5, aw, dZ, d0, hi, R, d1, e, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, hj, hk, ed, ee, ax, ef, hl int32
	var bF, a6, eg, hm, eh, bG, ei, ej, ay, hn, ho, hp, hq, bH, ek, el int32
	var em, hr, hs, ht, az, en, a7, eo, bI, ep, bJ, eq, er, es, aA, aB int32
	var aC, et, eu, h, ev, ew, hu, a8, bK, hv, ex, hw, a9, bL, hx, ey int32
	var hy, hz, ez, eA, i, S, ac, eB, hA, hB, hC, hD, eC, eD, eE, bM int32
	var hE, eF, hF, eG, hG, hH, p, eH, hI, hJ, ba, eI, bN, eJ, eK, eL int32
	var eM, eN, hK, ad, eO, hL, eP, hM, hN, eQ, bb, eR, eS, eT, eU, eV int32
	var eW, eX, bc, bd, bO, bP, be, eY, eZ, bf, e0, hO, hP, hQ, hR, hS int32
	var bQ, bR, e1, ae, aD, aE, aF, e2, e3, aG, e4, e5, u, v, w, x int32
	var j, y, z, e6, e7, aH, e8, e9, fa, fb, aI, aJ, aK, aL, fc, bg int32
	var bh, bS, bT, bU, bV, bW, bX, bi, fd, fe, ff, fg, fh, fi, aM, fj int32
	var bj, fk, fl, bk, fm, fn, fo, fp, fq, af, ag, ah, ai, aj, ak, fr int32
	var fs, ft, fu, fv, fw, fx, fy, E, A, bl, fz, fA, fB, aN, aO int32
	var hT int64
	_, _, _, _, _, _, _ = fI, fQ, gb, gr, hq, ht, hS
	bY = 0
	fC = m.G0
	b = fC - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	fD = m.G1
	hT = *(*int64)(unsafe.Add(a, uint32(fD)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hT
	if l3 == bY {
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto c
	}
	if bm == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS + 22839
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS + 125320
	fO = m.G15
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, aS+124861, b+80)
	a = m.M
c:
	fB = m.G1
	Fn10601(m, fB+22815, 433, fB+2275)
	a = m.M
	aN = 0
	aO = b
j:
	m.G0 = aO + 192
	return aN
M:
	b4 = 0
	if k != 0 {
		goto aM
	}
	bg = 436
m:
	bh = 0
	bS = bh
	bT = bh
	bU = bh
	bV = b4
	bW = bg
	bX = bh
N:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bi == 0 {
		goto n
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fd {
		goto n
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fe
	if fe != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
n:
	ff = bX
	fg = bS
	fh = bT
	fi = bU
	aM = bV
	fj = bW
aN:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bj == 0 {
		goto o
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fk {
		goto o
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fl
	if fl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bk == 0 {
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fm {
		goto p
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fn
	if fn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	if aM == 0 {
		goto q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fo {
		goto q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fp
	if fp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	fq = m.G1
	Fn10601(m, fq+22815, fj, fq+2275)
	a = m.M
	af = 0
	ag = ff
	ah = fg
	ai = b
	aj = fh
	ak = fi
O:
	if ah == 0 {
		goto r
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fr {
		goto r
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fs
	if fs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ft {
		goto s
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fu
	if fu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	if ak == 0 {
		goto t
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fv {
		goto t
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fw
	if fw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	if ag == 0 {
		E = af
		A = ai
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fx {
		E = af
		A = ai
		goto e
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fy
	if fy != 0 {
		E = af
		A = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	E = af
	A = ai
e:
	bl = *(*int32)(unsafe.Add(a, uint32(A)+140))
	if bl == 0 {
		aN = E
		aO = A
		goto j
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fz {
		aN = E
		aO = A
		goto j
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fA
	if fA != 0 {
		aN = E
		aO = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aN = E
	aO = A
	goto j
P:
	fR = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	k = fR
	goto M
aO:
	if K == 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
u:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	fJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[172])))
	fK = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+87)))
	if fL&16 == aR {
		goto P
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if b1 == 0 {
		goto P
	}
	fN = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	k = fN
	goto M
K:
	if l2 != 1 {
		goto aL
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b0 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	d = aQ
	goto u
L:
	bo = 0
	fE = m.G1
	fF = Fn10720(m, l3, l1+l2<<2, b+144, bo, b+140, l2, bm, fE+22839, bo)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fF < bo {
		goto aO
	}
	if l2 != 0 {
		d = K
		goto u
	}
	if K != 0 {
		d = K
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP + 22839
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP + 125320
	fG = m.G15
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aP+124861, b+112)
	a = m.M
	goto c
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn
	goto L
aM:
	fS = m.G18
	if k == fS {
		goto Q
	}
	fT = m.G17
	if k == fT {
		goto Q
	}
	fU = m.G5
	if k != fU {
		goto aR
	}
Q:
	fV = m.G18
	b7 = base.B2i32(k == fV)
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if b7 == 0 {
		goto aT
	}
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		E = ca
		A = b
		goto e
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	E = cc
	A = b
	goto e
f:
	fc = 0
	bS = aI
	bT = fc
	bU = fc
	bV = aJ
	bW = aK
	bX = aL
	goto N
S:
	if aH == 0 {
		goto v
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fa {
		goto v
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fb
	if fb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	aI = e8
	aJ = b4
	aK = e9
	aL = 0
	goto f
a:
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e6 {
		goto T
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e7
	if e7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	aH = x
	e8 = y
	e9 = z
	goto S
b:
	x = 0
	j = u
	y = v
	z = w
	goto a
aR:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b5 <= b6 {
		b7 = b6
		goto aS
	}
	u = k
	v = b5
	w = 436
	goto b
aT:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[173])))
	fY = m.Env.PyObject_GetOptionalAttr(m, d, fX, b+144)
	a = m.M
	if fY != 0 {
		goto aU
	}
	fZ = m.G17
	cd = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < cd {
		goto aV
	}
	f0 = m.G17
	*(*int32)(unsafe.Add(a, uint32(f0))) = cd + 1
aV:
	f1 = m.G17
	al = 0
	L = f1
k:
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	c = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		goto aW
	}
	if c != 0 {
		goto aX
	}
	bg = 441
	goto m
aU:
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if l == 0 {
		bg = 438
		goto m
	}
	ce = m.G18
	bq = base.B2i32(l == ce)
	if l == ce {
		al = bq
		L = l
		goto k
	}
	f2 = m.G17
	if l == f2 {
		al = bq
		L = l
		goto k
	}
	f3 = m.G5
	if l == f3 {
		al = bq
		L = l
		goto k
	}
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cf <= cg {
		al = cg
		L = l
		goto k
	}
	u = l
	v = cf
	w = 438
	goto b
V:
	if aE == 0 {
		goto w
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e2 {
		goto w
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e3
	if e3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aG = 0
	if aD == aG {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e4 {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e5
	if e5 != 0 {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	x = C
	j = c
	y = aG
	z = aF
	goto a
d:
	aD = aa
	aE = Z
	aF = ae
	goto V
W:
	ae = 444
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	goto W
g:
	Fn10572(m, av)
	a = m.M
	Fn10572(m, au)
	a = m.M
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[174])))
	D = Fn10590(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	if D != 0 {
		goto aY
	}
	a3 = 0
	ff = a3
	fg = c
	fh = a3
	fi = a3
	aM = a3
	fj = 448
	goto aN
Y:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	au = dO
	av = dP
	goto g
Z:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto aa
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	n = aZ
	o = aZ
x:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gO = Fn10752(m, C, gN, b+188, b+176, b+180, dd)
	a = m.M
	switch gO + 1 {
	case 0:
		aD = n
		aE = o
		aF = 443
		goto V
	case 1:
		goto aZ
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if o == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = di
	aa = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if n == di {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	dl = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[175])))
	bA = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[176])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bA, gQ)
	a = m.M
	if aq == 0 {
		goto a0
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dm + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	ar = aq
a2:
	a0 = 444
	do = m.Env.PyObject_IsInstance(m, aa, ar)
	a = m.M
	if do == -1 {
		ae = a0
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto ab
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if do != 0 {
		n = aa
		o = Z
		goto x
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[175])))
	bC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[177])))
	gV = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bC, gV)
	a = m.M
	if as == dr {
		goto a3
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dt + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	J = as
a5:
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g0 = m.G12
	if gZ == g0 {
		goto a6
	}
	at = J
	dz = -2147483646
	ab = 0
	dA = b + 148
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	dB = 0
	t = Fn10598(m, at, dA, dz, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	if ab == dB {
		goto A
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dC {
		goto A
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dD
	if dD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto ac
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ac:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dG
	if t == dG {
		ae = a0
		goto d
	}
	g1 = m.G18
	if t == g1 {
		goto ad
	}
	g2 = m.G17
	if t == g2 {
		goto ad
	}
	g3 = m.G5
	if t != g3 {
		goto a8
	}
ad:
	g4 = m.G18
	dI = base.B2i32(t == g4)
a9:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dJ {
		goto ae
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dK
	if dK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if dI != 0 {
		n = aa
		o = Z
		goto x
	}
	g5 = m.Env.PyDict_SetItem(m, c, Z, aa)
	a = m.M
	if g5 == 0 {
		n = aa
		o = Z
		goto x
	}
	ae = 442
	goto d
af:
	C = N
	dd = 0
	goto Z
aW:
	if c != 0 {
		goto ba
	}
	bg = 447
	goto m
aX:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cj
	f4 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[178])))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cl == cj {
		goto bb
	}
	f6 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	f = f6
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	aT = 443
	aU = 0
	if f == aU {
		u = c
		v = aU
		w = aT
		goto b
	}
	f8 = m.G5
	if f != f8 {
		goto bd
	}
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm + 20102
	f9 = m.G4
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, cm+125025, b+64)
	a = m.M
	u = c
	v = aU
	w = aT
	goto b
bb:
	f7 = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	f = f7
	goto bc
bd:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gc = m.G16
	gd = m.G1
	if cn == gc {
		goto be
	}
	co = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[179])))
	ge = m.G35
	if cn != ge {
		goto bf
	}
be:
	gf = m.Env.PyDict_Size(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gf
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		F = f
		T = 1
		goto h
	}
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + cq
	F = f
	T = cq
h:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	if F == 0 {
		u = c
		v = aU
		w = aT
		goto b
	}
	C = F
	dd = T
	goto Z
bf:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	if co == br {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	N = m.Env.PyObject_VectorcallMethod(m, co, b+144, int32(-2147483647), int32(0))
	a = m.M
	if N != 0 {
		goto bh
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cr
	u = c
	v = cr
	w = aT
	goto b
bg:
	gi = m.Env.PyObject_GetIter(m, f)
	a = m.M
	F = gi
	T = br
	goto h
bh:
	cs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gg = m.G13
	if cs == gg {
		goto af
	}
	gh = m.G14
	if cs == gh {
		goto af
	}
	bs = m.Env.PyObject_GetIter(m, N)
	a = m.M
	bt = 0
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		F = bs
		T = bt
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		F = bs
		T = bt
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = bs
	T = bt
	goto h
ba:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cv
	gj = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[178])))
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cx == cv {
		goto bi
	}
	gl = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, d, cw)
	a = m.M
	g = gl
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	G = 447
	aV = 0
	if g == aV {
		u = c
		v = aV
		w = G
		goto b
	}
	gn = m.G5
	if g != gn {
		goto bk
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cy + 20102
	gp = m.G4
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, cy+125025, b)
	a = m.M
	u = c
	v = aV
	w = G
	goto b
bi:
	gm = m.Env.PyObject_GetAttr(m, d, cw)
	a = m.M
	g = gm
	goto bj
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gs = m.G16
	gt = m.G1
	if cz == gs {
		goto bl
	}
	cA = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[179])))
	gu = m.G35
	if cz != gu {
		goto bm
	}
bl:
	gv = m.Env.PyDict_Size(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gv
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		H = g
		U = 1
		goto i
	}
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB + cC
	H = g
	U = cC
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	if H == 0 {
		u = c
		v = aV
		w = G
		goto b
	}
	B = H
	cH = U
bn:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto ag
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	q = aW
	r = aW
ah:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gA = Fn10752(m, B, gz, b+184, b+172, b+180, cH)
	a = m.M
	switch gA + 1 {
	case 0:
		X = q
		Y = r
		goto ai
	case 1:
		goto bo
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if q == 0 {
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto C
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bx
	cO = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[175])))
	by = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[177])))
	gC = *(*int32)(unsafe.Add(a, uint32(by)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gB, by, gC)
	a = m.M
	if an == bx {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cP + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	I = an
br:
	gG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gH = m.G12
	if gG == gH {
		goto bs
	}
	ao = I
	cX = -2147483646
	W = 0
	cY = b + 148
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	cZ = 0
	s = Fn10598(m, ao, cY, cX, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	if W == cZ {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aj:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c4
	if s == c4 {
		goto l
	}
	gI = m.G18
	if s == gI {
		goto ak
	}
	gJ = m.G17
	if s == gJ {
		goto ak
	}
	gK = m.G5
	if s != gK {
		goto bu
	}
ak:
	gL = m.G18
	c6 = base.B2i32(s == gL)
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if c6 != 0 {
		q = am
		r = V
		goto ah
	}
	gM = m.Env.PyDict_SetItem(m, c, V, am)
	a = m.M
	if gM == 0 {
		q = am
		r = V
		goto ah
	}
	X = am
	Y = V
ai:
	if Y == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	ap = 0
	if X == ap {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < db {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dc
	if dc != 0 {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	x = B
	j = c
	y = ap
	z = G
	goto a
am:
	B = O
	cH = 0
	goto bn
bm:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bu
	if cA == bu {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	O = m.Env.PyObject_VectorcallMethod(m, cA, b+144, int32(-2147483647), int32(0))
	a = m.M
	if O != 0 {
		goto bx
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	u = c
	v = cD
	w = G
	goto b
bw:
	gy = m.Env.PyObject_GetIter(m, g)
	a = m.M
	H = gy
	U = bu
	goto i
bx:
	cE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gw = m.G13
	if cE == gw {
		goto am
	}
	gx = m.G14
	if cE == gx {
		goto am
	}
	bv = m.Env.PyObject_GetIter(m, O)
	a = m.M
	bw = 0
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cF {
		H = bv
		U = bw
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cG
	if cG != 0 {
		H = bv
		U = bw
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	H = bv
	U = bw
	goto i
l:
	X = am
	Y = V
	goto ai
bo:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		au = q
		av = r
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		au = q
		av = r
		goto g
	}
	dN = B
	dO = q
	dP = r
	goto Y
bp:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto an
	}
	gD = m.G22
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, cQ, gE)
	a = m.M
	if gF != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	goto l
an:
	bz = Fn10607(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bz
	if bz != 0 {
		I = bz
		goto br
	}
	goto l
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bs:
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cT + 1
bz:
	cU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cU {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cU + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aY
	cV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cV {
		goto ao
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cW
	if cW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	ao = aY
	cX = 3
	W = aX
	cY = b + 144
	goto bt
bu:
	c5 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if c5 < 0 {
		goto l
	}
	c6 = c5
	goto bv
aZ:
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		au = n
		av = o
		goto g
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		au = n
		av = o
		goto g
	}
	dN = C
	dO = n
	dP = o
	goto Y
a0:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto ap
	}
	gR = m.G22
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dn, gS)
	a = m.M
	if gT != 0 {
		goto bB
	}
	e1 = b + 180
	goto X
ap:
	bB = Fn10607(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	if bB == 0 {
		goto W
	}
	ar = bB
	goto a2
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
a3:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto aq
	}
	gW = m.G22
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, du, gX)
	a = m.M
	if gY != 0 {
		goto bC
	}
	e1 = b + 172
	goto X
aq:
	bD = Fn10607(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	if bD == 0 {
		ae = a0
		goto d
	}
	J = bD
	goto a5
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
a6:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dv {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dv + 1
bD:
	dw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dw + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		goto ar
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	if dy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	at = a2
	dz = 3
	ab = a1
	dA = b + 144
	goto a7
a8:
	dH = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if dH < 0 {
		ae = a0
		goto d
	}
	dI = dH
	goto a9
aY:
	g8 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[180])))
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dR == 0 {
		goto bF
	}
	ha = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, d, dQ)
	a = m.M
	P = ha
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	dS = 0
	if P == dS {
		goto as
	}
	hc = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[181])))
	hd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if dU == 0 {
		goto bH
	}
	he = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, d, dT)
	a = m.M
	Q = he
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	if Q == 0 {
		goto as
	}
	hg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hh = m.G12
	if hg == hh {
		goto bJ
	}
	a5 = 0
	aw = D
	dZ = b + 144 | 4
	d0 = -2147483646
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	hi = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[182])))
	if R == 0 {
		eb = a5
		goto bL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d1 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d1 + 1
bM:
	e = m.Env.PyObject_Vectorcall(m, aw, dZ, d0, R)
	a = m.M
	Fn10572(m, a5)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d4 {
		goto au
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d5
	if d5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aw:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ea
	if e != 0 {
		goto bN
	}
	eb = ea
bL:
	aH = eb
	e8 = c
	e9 = 448
	goto S
bF:
	hb = m.Env.PyObject_GetAttr(m, d, dQ)
	a = m.M
	P = hb
	goto bG
as:
	aI = c
	aJ = 0
	aK = 448
	aL = dS
	goto f
bH:
	hf = m.Env.PyObject_GetAttr(m, d, dT)
	a = m.M
	Q = hf
	goto bI
bJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dV + 1
bO:
	dW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dW + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	dX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	a5 = bE
	aw = a4
	dZ = b + 144
	d0 = 3
	goto bK
bN:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hj = m.G13
	if ec == hj {
		goto bQ
	}
	hk = m.G14
	if ec != hk {
		goto bR
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ed != 3 {
		ay = ed
		goto ay
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		bF = ee
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef + 1
	hl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = hl
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	a6 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eg {
		eh = bF
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eg + 1
	hm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eh = hm
bT:
	bG = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(bG)))
	if ei <= 1073741823 {
		bJ = bG
		eq = ax
		er = a6
		es = ei
		goto az
	}
	aA = bG
	aB = ax
	aC = a6
aA:
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < et {
		i = aA
		S = aB
		ac = aC
		goto F
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eu
	if eu != 0 {
		i = aA
		S = aB
		ac = aC
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = aA
	S = aB
	ac = aC
F:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	hA = m.G18
	if i == hA {
		goto aB
	}
	hB = m.G17
	if i == hB {
		goto aB
	}
	hC = m.G5
	if i != hC {
		goto bU
	}
aB:
	hD = m.G18
	eE = base.B2i32(i == hD)
bV:
	if eE == 0 {
		goto bW
	}
	bM = 0
	Fn10638(m, i, bM, bM)
	a = m.M
	bc = bM
	bd = 450
G:
	bS = c
	bT = S
	bU = ac
	bV = bc
	bW = bd
	bX = i
	goto N
H:
	x = bQ
	j = e
	y = c
	z = bR
	goto a
I:
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eY {
		goto aC
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eZ
	if eZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bf
	e0 = 448
	hO = Fn10753(m)
	a = m.M
	if hO == bf {
		goto bX
	}
	aI = c
	aJ = be
	aK = e0
	aL = bf
	goto f
bY:
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ev {
		goto aD
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ew
	if ew != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	hu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(hu)+112))
	bK = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bK
	hv = m.G1
	if bK != 0 {
		goto bZ
	}
	ex = 0
	bO = hv + 27635
	bP = ex
	be = ex
	goto I
aE:
	bQ = 0
	bR = 448
	goto H
bR:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	if h != 0 {
		goto bY
	}
	goto aE
az:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = es + 1
	aA = bJ
	aB = eq
	aC = er
	goto aA
b0:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = az
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < en {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = en + 1
b1:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eo {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eo + 1
b2:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741824 <= ep {
		aA = bI
		aB = az
		aC = a7
		goto aA
	}
	bJ = bI
	eq = az
	er = a7
	es = ep
	goto az
ay:
	if ay < 4 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	hn = m.G1
	ho = m.G9
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+124945, b+16)
	a = m.M
	goto aE
bQ:
	ej = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ej == 3 {
		goto b0
	}
	ay = ej
	goto ay
b3:
	bH = 0
	ek = 448
	if ay < bH {
		bQ = bH
		bR = ek
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	el = m.G1
	if ay == 1 {
		goto b4
	}
	em = 27635
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + em
	hr = m.G9
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, el+53039, b+32)
	a = m.M
	bQ = bH
	bR = ek
	goto H
b4:
	em = 125320
	goto b5
bZ:
	hw = m.G1
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if a9 == 0 {
		bO = hw + 125320
		bP = 1
		be = 0
		goto I
	}
	bL = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	hx = m.G1
	if bL == 0 {
		bO = hx + 27635
		bP = 2
		be = a9
		goto I
	}
	ey = 0
	hy = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hz = Fn10756(m, hy, 3)
	a = m.M
	if !(ey <= hz) {
		aI = c
		aJ = a9
		aK = 448
		aL = ey
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ez {
		goto aF
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eA
	if eA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	i = bL
	S = bK
	ac = a9
	goto F
bU:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if eC <= eD {
		eE = eD
		goto bV
	}
	bc = eC
	bd = 449
	goto G
bW:
	hE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[178])))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if eG == 0 {
		goto b6
	}
	hG = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, d, eF)
	a = m.M
	p = hG
b7:
	if p == 0 {
		goto aG
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eH {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eH + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	ba = m.Env.PyObject_VectorcallMethod(m, hJ, b+144, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(p)))
	if eI < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
J:
	if ba == 0 {
		goto aG
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eM {
		goto aH
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eN
	if eN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aH:
	hK = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[184])))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eO + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	hL = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hL
	eP = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	eQ = 0
	bb = m.Env.PyObject_VectorcallMethod(m, hN, b+144, int32(-2147483644), eQ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eR {
		goto aI
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eS
	if eS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aI:
	if bb != 0 {
		goto cb
	}
	bc = eQ
	bd = 452
	goto G
b6:
	hH = m.Env.PyObject_GetAttr(m, d, eF)
	a = m.M
	p = hH
	goto b7
aG:
	bc = 0
	bd = 451
	goto G
b9:
	bN = eI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	if bN == 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eK = bN
cd:
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eL
	if eL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto J
cc:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eJ {
		goto J
	}
	eK = eJ
	goto cd
cb:
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eT {
		goto aJ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eU
	if eU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aJ:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		af = eV
		ag = i
		ah = c
		ai = b
		aj = S
		ak = ac
		goto O
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	af = eX
	ag = i
	ah = c
	ai = b
	aj = S
	ak = ac
	goto O
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	hP = m.G1
	hQ = m.G9
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, hP+53039, b+48)
	a = m.M
	aI = c
	aJ = be
	aK = e0
	aL = bf
	goto f
}
func Fn11199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, ge, b, ci, aM, cj, bx, ck, by, cl, bz, cm, bA, gf, gg, bB int32
	var cn, bC, co, bD, cp, aN, gh, gi, gj, bE, gk, gl, cq, cr, bF, bG int32
	var gm, bH, bI, U, V, gn, gp, gq, gr, cs, p, bJ, q, bK, ct, aO int32
	var cu, gs, cv, cw, aq, gt, gu, cx, cy, cz, cA, cB, cC, g, cD, c int32
	var gv, cE, gw, cF, gx, gy, r, W, gz, cG, gA, cH, gB, gC, s, cI int32
	var cJ, cK, gD, gE, cL, gF, gG, gH, bL, cM, cN, J, cO, gI, gJ, cP int32
	var gK, cQ, cR, bM, gL, cS, aP, bN, cT, cU, cV, j, B, gM, gN, cW int32
	var X, gO, bO, cX, bP, cY, bQ, cZ, gP, aQ, bR, bS, c0, gQ, gR, gS int32
	var c1, c2, bT, c3, c4, d, bU, c5, gT, c6, gU, gV, gW, c7, gX, gY int32
	var c8, gZ, c9, da, db, dc, K, dd, de, g0, g1, bV, bW, df, dg, g2 int32
	var aR, aS, ar, bX, bY, l, dh, di, C, L, t, dj, u, v, w, D int32
	var N, g3, aT, g4, dk, dl, dm, O, dn, do, dp, aU, dq, g5, dr, ds int32
	var Y, g6, g7, dt, du, dv, dw, dx, dy, dz, E, dA, dB, g8, as, g9 int32
	var ha, hb, hc, hd, x, dC, dD, he, hf, dE, hg, hh, hi, dF, at, aV int32
	var dG, dH, dI, hj, hk, F, n, dJ, dK, dL, hl, hm, hn, ho, dM, dN int32
	var dO, dP, dQ, hp, dR, hq, dS, hr, hs, P, aW, dT, dU, bZ, ht, dV int32
	var au, hu, i, dW, dX, dY, dZ, d0, d1, d2, d3, hv, d4, hw, d5, hx int32
	var hy, Z, hz, hA, aa, d6, d7, d8, d9, k, ea, eb, ec, hB, hC, ab int32
	var ed, ee, ef, b0, b1, eg, eh, hD, hE, hF, aX, ei, ej, ek, el, hG int32
	var hH, hI, em, en, eo, b2, av, ep, eq, hJ, hK, hL, hM, hN, er, es int32
	var y, et, eu, ev, aY, ew, ex, ey, ez, eA, b3, eB, eC, hO, eD, eE int32
	var b4, aw, G, eF, hP, Q, eG, eH, eI, eJ, eK, ax, hQ, hR, hS, eL int32
	var aZ, a0, eM, eN, eO, eP, eQ, eR, eS, a1, hT, hU, b5, b6, b7, a2 int32
	var eT, b8, hV, hW, hX, hY, hZ, h0, R, ay, eU, ac, ad, f, eV, eW int32
	var b9, h1, eX, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, a3, eY int32
	var id, eZ, ie, e0, ig, ih, h, ca, ii, e1, e2, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, it, a4, iu, a5, cb, e3, e, o, a6, e4, a7 int32
	var e5, a8, e6, iv, iw, ix, iy, iz, iA, iB, cc, iC, iD, e7, e8, e9 int32
	var iE, iF, fa, iG, cd, fb, iH, iI, a9, ba, S, ce, fc, fd, fe, ff int32
	var iJ, cf, iK, iL, fg, fh, z, A, cg, fi, fj, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, T, ae, bk, bl, H, af, ag, ah, ai, aj, ak, I int32
	var al, am, an, ao, ap, fk, fl, fm, az, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, bm, fx, fy, bn, fz, fA, bo, fB, fC, fD, fE, fF, aA int32
	var aB, aC, aD, aE, aF, bp, aG, aH, aI, aJ, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, bq, f0 int32
	var f1, br, f2, f3, bs, f4, f5, aK, bt, iM, iN, iO, bu, f6, f7, bv int32
	var f8, f9, bw, ga, gb, gc, aL int32
	var iP, iQ, gd int64
	_, _, _, _, _, _, _, _, _ = gj, gt, gW, g6, hk, hI, hL, h0, iO
	ch = 0
	ge = m.G0
	b = ge - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	ci = m.G1
	iP = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iQ
	if l3 == ch {
		goto W
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto j
	}
	if aM == 0 {
		goto W
	}
	cj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN + 18789
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN + 27635
	gh = m.G15
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aN+124861, b+64)
	a = m.M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bv == 0 {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f8 {
		goto q
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f9
	if f9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bw == 0 {
		goto r
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ga {
		goto r
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gb
	if gb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	gc = m.G1
	Fn11051(m, gc+18746, 247, gc+2158)
	a = m.M
	aL = 0
l:
	m.G0 = b + 176
	return aL
j:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bu == 0 {
		goto k
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f6 {
		goto k
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f7
	if f7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt + 18789
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt + 27635
	iM = m.G15
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, bt+124861, b+96)
	a = m.M
	goto j
aS:
	aK = V + 2
	goto g
aT:
	aK = V + 3
	goto g
aU:
	aK = l2 + bG
	goto g
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bK
	ct = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[188])))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[189])))
	if cu < 1 {
		goto Z
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if gs != 12 {
		goto Z
	}
	cv = m.G1
	cw = cu + -1
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[189]))) = cw
	aq = *(*int32)(unsafe.Add(a, uint32(cv+1059060+cw<<2)+1432))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	gt = m.Env.PyObject_Init(m, aq, aO)
	a = m.M
	m.Env.PyObject_GC_Track(m, aq)
	a = m.M
	g = aq
aV:
	cD = 0
	c = m.Env.PyList_New(m, cD)
	a = m.M
	if c != 0 {
		goto aW
	}
	bb = cD
	bc = 0
	bd = g
	be = 253
s:
	bf = bb
	bg = bc
	bh = 0
	bi = bd
	bj = be
t:
	T = 0
	fm = T
	az = bf
	fn = bg
	fo = bh
	fp = T
	fq = T
	fr = bi
	fs = bj
	ft = T
	fu = T
	fv = T
	fw = T
aX:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bm == 0 {
		goto u
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fx {
		goto u
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fy
	if fy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bn == 0 {
		goto v
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fz {
		goto v
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fA
	if fA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bo == 0 {
		goto w
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fB {
		goto w
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fC
	if fC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
w:
	if az == 0 {
		goto x
	}
	fD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fD {
		goto x
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fE
	if fE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	fF = m.G1
	Fn11051(m, fF+18746, fs, fF+2158)
	a = m.M
	aA = fm
	aB = 0
	aC = fn
	aD = fo
	aE = fp
	aF = fq
	bp = fr
	aG = ft
	aH = fu
	aI = fv
	aJ = fw
aY:
	if aC == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	if aD == 0 {
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fI {
		goto z
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fJ
	if fJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	if aA == 0 {
		goto A
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fK {
		goto A
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fL
	if fL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
A:
	if aG == 0 {
		goto B
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fM {
		goto B
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN
	if fN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	if aH == 0 {
		goto C
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fO {
		goto C
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fP
	if fP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
C:
	if aI == 0 {
		goto D
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fQ {
		goto D
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fR
	if fR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
D:
	if aJ == 0 {
		goto E
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fS {
		goto E
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fT
	if fT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	if aF == 0 {
		goto F
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fU {
		goto F
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fV
	if fV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	if aE == 0 {
		goto G
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fW {
		goto G
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fX
	if fX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	fY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fY {
		goto aa
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fZ
	if fZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aa:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bq == 0 {
		goto H
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f0 {
		goto H
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f1
	if f1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br == 0 {
		goto I
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f2 {
		goto I
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f3
	if f3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bs == 0 {
		aL = aB
		goto l
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f4 {
		aL = aB
		goto l
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f5
	if f5 != 0 {
		aL = aB
		goto l
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aL = aB
	goto l
ab:
	cq = 3
	cr = l2 & cq
	if cr == cq {
		bI = l2
		goto aZ
	}
	bF = b + 144 + l2<<2
	bG = 0
a0:
	gm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gm == 0 {
		goto aU
	}
	bH = bG + 1
	if cr^bH != 3 {
		bF = bF + 4
		bG = bH
		goto a0
	}
	bI = l2 + bH
aZ:
	if uint32(l2) < 3 {
		goto m
	}
	U = b + 144 + bI<<2
	V = bI
a1:
	gn = *(*int32)(unsafe.Add(a, uint32(U)))
	if gn == 0 {
		aK = V
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if gp != 0 {
		goto a2
	}
	aK = V + 1
	goto g
aP:
	bE = 0
	gk = m.G1
	gl = Fn11157(m, l3, cj, b+128, bE, b+144, l2, aM, gk+18789, bE)
	a = m.M
	if gl < bE {
		goto j
	}
	goto ab
W:
	if l2 != 3 {
		goto aR
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cn + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cp + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	goto m
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cm {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cm + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = 0
	gf = m.G1
	gg = Fn11157(m, l3, cj, b+128, bA, b+144, l2, aM, gf+18789, bA)
	a = m.M
	if gg < bA {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto ab
Y:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cl + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	goto X
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ck + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	goto Y
a2:
	gq = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if gq == 0 {
		goto aS
	}
	gr = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if gr == 0 {
		goto aT
	}
	cs = V + 4
	if cs != 3 {
		U = U + 16
		V = cs
		goto a1
	}
	goto m
c:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fk {
		goto ac
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fl
	if fl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	fm = af
	az = ag
	fn = ah
	fo = ai
	fp = aj
	fq = ak
	fr = g
	fs = al
	ft = am
	fu = an
	fv = ao
	fw = ap
	goto aX
n:
	H = 0
	af = H
	ag = bk
	ah = bl
	ai = H
	aj = H
	ak = H
	I = c
	al = 253
	am = H
	an = H
	ao = H
	ap = H
	goto c
d:
	bk = ae
	bl = 0
	goto n
Z:
	gu = *(*int32)(unsafe.Add(a, uint32(aO)+152))
	cx = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, aO, 0)
	a = m.M
	if cx != 0 {
		g = cx
		goto aV
	}
	cy = 247
	cz = 0
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if !(cB <= 1073741823) {
		bb = cz
		bc = 0
		bd = cA
		be = cy
		goto s
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	bb = cz
	bc = 0
	bd = cC
	be = cy
	goto s
aW:
	gv = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[190])))
	gw = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if cF == 0 {
		goto a9
	}
	gx = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, bJ, cE)
	a = m.M
	r = gx
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	W = 0
	if r == W {
		ae = W
		goto d
	}
	gz = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[191])))
	gA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cH == 0 {
		goto bb
	}
	gB = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, r, cG)
	a = m.M
	s = gB
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	if s == 0 {
		ae = W
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto ad
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gD = m.G16
	gE = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[192])))
	if cK == gD {
		goto bd
	}
	gF = m.G35
	if cK != gF {
		goto be
	}
bd:
	gG = Fn11184(m, s, cL)
	a = m.M
	bL = gG
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	if bL == 0 {
		ae = W
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	J = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gI = m.G14
	if cO == gI {
		goto bg
	}
	gJ = m.G13
	if cO != gJ {
		goto bh
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		cQ = J
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cP + 1
	gK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cQ = gK
bi:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	aP = cQ
	bN = cR
bj:
	cT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
af:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	j = cV
bk:
	B = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bN != 0 {
		goto bl
	}
	gM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gN = m.G14
	cW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if gM != gN {
		goto bm
	}
	if cW <= X {
		goto o
	}
	gO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(gO+X<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if cX < 1073741824 {
		bQ = bO
		cZ = cX
		goto ag
	}
	aQ = bO
	bR = X
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bR + 1
	f = aQ
bn:
	if j == 0 {
		goto J
	}
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto J
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h1 = m.G27
	if b9 != h1 {
		goto bo
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eX + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
bq:
	id = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[193])))
	ie = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if e0 == 0 {
		goto br
	}
	ig = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, q, eZ)
	a = m.M
	h = ig
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	if h != 0 {
		goto bt
	}
	z = f
	A = 0
e:
	cg = 0
	fi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fi {
		bk = A
		bl = cg
		goto n
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fj
	if fj != 0 {
		bk = A
		bl = cg
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bk = A
	bl = cg
	goto n
a9:
	gy = m.Env.PyObject_GetAttr(m, bJ, cE)
	a = m.M
	r = gy
	goto ba
bb:
	gC = m.Env.PyObject_GetAttr(m, r, cG)
	a = m.M
	s = gC
	goto bc
be:
	gH = m.Env.PyObject_GetItem(m, s, cL)
	a = m.M
	bL = gH
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = -1
	bM = m.Env.PyObject_GetIter(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	if bM == 0 {
		ae = W
		goto d
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gL)+112))
	if cS == 0 {
		ae = W
		goto d
	}
	aP = J
	bN = cS
	goto bj
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	j = f
	goto bk
bu:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c5
	gT = m.G5
	if p != gT {
		goto bv
	}
	c6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c6 + 20102
	gU = m.G4
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, c6+125025, b)
	a = m.M
	bf = c5
	bg = c
	bh = d
	bi = g
	bj = 255
	goto t
bw:
	bU = 0
	if j == bU {
		ae = bU
		goto d
	}
	z = j
	A = bU
	goto e
o:
	c1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bT
	if j == bT {
		goto K
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto K
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bu
	}
	bb = bT
	bc = c
	bd = g
	be = 254
	goto s
bl:
	bS = m.T0[bN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bS
	if bS != 0 {
		f = bS
		goto bn
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto o
	}
	gQ = m.G25
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = Fn11075(m, c0, gR)
	a = m.M
	if gS == 0 {
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
ag:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cZ + 1
	gP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aQ = bQ
	bR = gP
	goto ah
bm:
	if cW <= X {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B+X<<2+16)))
	cY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cY {
		aQ = bP
		bR = X
		goto ah
	}
	bQ = bP
	cZ = cY
	goto ag
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gX = m.G16
	gY = m.G1
	if c7 == gX {
		goto bx
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[194])))
	gZ = m.G35
	if c7 != gZ {
		goto by
	}
bx:
	c9 = m.Env.PyDict_Size(m, p)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		ar = p
		bX = c9
		bY = 1
		goto ak
	}
	db = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = da + db
	ar = p
	bX = c9
	bY = db
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ar
	if ar != 0 {
		l = ar
		dh = bX
		di = bY
		goto al
	}
	bf = 0
	bg = c
	bh = d
	bi = g
	bj = 255
	goto t
al:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	L = C
	t = C
	dj = C
	u = C
	v = C
	w = C
	D = C
bz:
	N = dj
bA:
	g3 = Fn11183(m, l, dh, b+164, b+168, b+160, di)
	a = m.M
	switch g3 + 1 {
	case 0:
		af = N
		ag = 0
		ah = c
		ai = d
		aj = L
		ak = t
		I = l
		al = 255
		am = D
		an = w
		ao = v
		ap = u
		goto c
	case 1:
		goto bB
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g4
	if aT == 0 {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
L:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	O = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if N == dm {
		goto M
	}
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto M
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	dp = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[195])))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[196])))
	if dq < 1 {
		goto am
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if g5 != 20 {
		goto am
	}
	dr = m.G1
	ds = dq + -1
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[196]))) = ds
	Y = *(*int32)(unsafe.Add(a, uint32(dr+1059060+ds<<2)+1468))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = gd
	*(*int64)(unsafe.Add(a, uint32(Y))) = gd
	g6 = m.Env.PyObject_Init(m, Y, aU)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	E = Y
bC:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dA + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dB + 1
bE:
	g8 = m.G2
	as = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[197])))
	ha = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[198])))
	hb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[199])))
	hc = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[200])))
	hd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[201])))
	x = Fn11172(m, g9, g8+6078, ha, E, hb, hc, hd)
	a = m.M
	if x == 0 {
		at = E
		goto N
	}
	dC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dC {
		goto an
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	if dD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	he = int32(*(*uint8)(unsafe.Add(a, uint32(x)+60)))
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(hf)
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dE
	if he == dE {
		goto bF
	}
	hg = m.G1
	hh = m.G9
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetString(m, hi, hg+54900)
	a = m.M
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	ac = dF
	ad = 256
h:
	af = O
	ag = ac
	ah = c
	ai = d
	aj = L
	ak = t
	I = l
	al = ad
	am = D
	an = w
	ao = v
	ap = u
	goto c
ao:
	l = K
	dh = 0
	di = dc
	goto al
by:
	if c8 == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	dc = 0
	K = m.Env.PyObject_VectorcallMethod(m, c8, b+128, int32(-2147483647), dc)
	a = m.M
	if K != 0 {
		goto bH
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	bf = dd
	bg = c
	bh = d
	bi = g
	bj = 255
	goto t
p:
	ar = aR
	bX = aS
	bY = 0
	goto ak
bG:
	g2 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aR = g2
	aS = 0
	goto p
bH:
	de = *(*int32)(unsafe.Add(a, uint32(K)+4))
	g0 = m.G13
	if de == g0 {
		goto ao
	}
	g1 = m.G14
	if de == g1 {
		goto ao
	}
	bV = m.Env.PyObject_GetIter(m, K)
	a = m.M
	bW = 0
	df = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < df {
		aR = bV
		aS = bW
		goto p
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dg
	if dg != 0 {
		aR = bV
		aS = bW
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	aR = bV
	aS = bW
	goto p
i:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	ac = eU
	ad = ay
	goto h
b:
	af = O
	ag = R
	ah = c
	ai = d
	aj = L
	ak = t
	I = l
	al = 260
	am = i
	an = w
	ao = v
	ap = u
	goto c
ap:
	af = O
	ag = eK
	ah = c
	ai = d
	aj = Q
	ak = G
	I = l
	al = 263
	am = i
	an = ab
	ao = y
	ap = aY
	goto c
aq:
	hW = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hW
	hX = m.G1
	hY = m.G15
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, hX+65850, b+16)
	a = m.M
	ay = aW
	goto i
bI:
	af = O
	ag = b8
	ah = c
	ai = d
	aj = b7
	ak = a2
	I = l
	al = 264
	am = i
	an = ab
	ao = y
	ap = aY
	goto c
bJ:
	hp = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[202])))
	hq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dS == 0 {
		goto bK
	}
	hr = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, q, dR)
	a = m.M
	P = hr
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = P
	aW = 259
	if P == 0 {
		ac = F
		ad = aW
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dU)+56))
	if bZ == 0 {
		goto aq
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if ht == 0 {
		goto aq
	}
	dV = m.G5
	au = m.Env.PySlice_New(m, P, dV, dV)
	a = m.M
	if au == 0 {
		ay = aW
		goto i
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	i = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, dT, au)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	if i == 0 {
		ac = F
		ad = aW
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d0
	if D == d0 {
		goto O
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto O
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d2
	if d2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d3 + 1
bM:
	hv = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[193])))
	hw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d5 == 0 {
		goto bN
	}
	hx = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, q, d4)
	a = m.M
	Z = hx
bO:
	if Z == 0 {
		R = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	aa = m.Env.PyObject_VectorcallMethod(m, hA, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d8 {
		goto au
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d9
	if d9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	if aa == 0 {
		R = F
		goto b
	}
	k = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	if k == 0 {
		R = F
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ea {
		goto av
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eb
	if eb != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ec
	hB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+112))
	ab = m.T0[hC].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ab == ec {
		goto bP
	}
	ed = m.Env.PySequence_List(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ed
	if ed != 0 {
		goto bQ
	}
	R = ab
	goto b
bF:
	hj = m.G5
	hk = Fn11069(m, x, hj, b+128)
	a = m.M
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(F)
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	dJ = 256
	if n == F {
		ac = F
		ad = dJ
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto aw
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	hl = m.G18
	if n == hl {
		goto ax
	}
	hm = m.G17
	if n == hm {
		goto ax
	}
	hn = m.G5
	if n != hn {
		goto bR
	}
ax:
	ho = m.G18
	dN = base.B2i32(n == ho)
bS:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dO {
		goto ay
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	if dP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	if dN == dQ {
		N = O
		goto bA
	}
	goto bJ
N:
	aV = 256
	dG = m.G1
	Fn11051(m, dG+33127, aV, dG+2158)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		ay = aV
		goto i
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dI
	if dI != 0 {
		ay = aV
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ay = aV
	goto i
bB:
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto az
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dz + 1
bT:
	aA = N
	aB = d
	aC = c
	aD = d
	aE = L
	aF = t
	bp = g
	aG = D
	aH = w
	aI = v
	aJ = u
	goto aY
am:
	g7 = *(*int32)(unsafe.Add(a, uint32(aU)+152))
	dt = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, aU, 0)
	a = m.M
	if dt != 0 {
		E = dt
		goto bC
	}
	du = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < dv {
		at = du
		goto N
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = dv + 1
	at = dw
	goto N
bR:
	dM = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dM {
		dN = dM
		goto bS
	}
	ac = 0
	ad = dJ
	goto h
bK:
	hs = m.Env.PyObject_GetAttr(m, q, dR)
	a = m.M
	P = hs
	goto bL
bN:
	hy = m.Env.PyObject_GetAttr(m, q, d4)
	a = m.M
	Z = hy
	goto bO
bQ:
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eo
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	av = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if eo < av {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 1
	ep = m.G1
	if av != 0 {
		goto bV
	}
	eq = 125320
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ep + eq
	hJ = m.G9
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, ep+53039, b+48)
	a = m.M
	R = ab
	goto b
bP:
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b0
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(b1)+88))
	if eg == b0 {
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if eh == 0 {
		goto f
	}
	hD = m.G25
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = Fn11075(m, eh, hE)
	a = m.M
	if hF != 0 {
		goto bX
	}
	R = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + 27635
	hG = m.G9
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, el+53039, b+32)
	a = m.M
	R = b0
	goto b
bX:
	aX = *(*int32)(unsafe.Add(a, uint32(b1)+88))
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b1)+88)) = ei
	if aX == ei {
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ej {
		goto f
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ek
	if ek != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto f
bU:
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = av + -1
	hM = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(hM+av<<2+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hN
	if w == 0 {
		goto P
	}
	er = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < er {
		goto P
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = es
	if es != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto Q
	}
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		goto Q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	aY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if u == ev {
		goto R
	}
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		goto R
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ey + 1
bY:
	if t == 0 {
		goto S
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto S
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eA
	if eA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		eC = b3
		goto bZ
	}
	eB = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = eB
	eC = eB
bZ:
	hO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= hO {
		goto b0
	}
	b5 = eC
	b6 = y
	b7 = L
	a2 = d
b1:
	if 1073741823 < b5 {
		goto aC
	}
	eT = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aC:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	hV = m.Env.PyObject_SetItem(m, a2, aY, O)
	a = m.M
	if b8 <= hV {
		L = b7
		t = a2
		dj = O
		u = aY
		v = y
		w = ab
		D = i
		goto bz
	}
	goto bI
bV:
	eq = 27635
	goto bW
b0:
	eD = 0
	eE = y
	b4 = eD
	aw = L
	G = d
	eF = eD
b2:
	hP = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(hP+b4)))
	eG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eG + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	if aw == 0 {
		goto T
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eH {
		goto T
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eI
	if eI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	eJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eJ + 1
b4:
	eK = 0
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == eK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hQ
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[204])))
	eL = 0
	aZ = m.Env.PyObject_VectorcallMethod(m, hS, b+128, int32(-2147483645), eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a0 == eL {
		goto U
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eM {
		goto U
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eN
	if eN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eO {
		goto aD
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eP
	if eP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aD:
	if aZ == 0 {
		goto ap
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eS = eF + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hT = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if eS < hT {
		eE = a1
		b4 = b4 + 4
		aw = Q
		G = aZ
		eF = eS
		goto b2
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a1)))
	b5 = hU
	b6 = a1
	b7 = Q
	a2 = aZ
	goto b1
bo:
	h2 = m.G26
	if b9 != h2 {
		goto b5
	}
	h3 = m.G26
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
	h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	a3 = h5
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a3
	eY = 0
	if a3 == eY {
		z = f
		A = eY
		goto e
	}
	goto bq
b5:
	h6 = m.G10
	if b9 == h6 {
		h7 = m.G10
		h8 = *(*int32)(unsafe.Add(a, uint32(h7)+44))
		h9 = m.T0[h8].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		a3 = h9
		goto aF
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[205])))
	ic = m.Env.PyObject_Format(m, f, ib)
	a = m.M
	a3 = ic
	goto aF
br:
	ih = m.Env.PyObject_GetAttr(m, q, eZ)
	a = m.M
	h = ih
	goto bs
bt:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ii = m.G27
	if ca != ii {
		goto b6
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if e1 <= 1073741823 {
		goto b7
	}
	e = h
V:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if a6 != 0 {
		goto b8
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if e4 < 1073741824 {
		a8 = e
		e6 = e4
		goto aG
	}
	ba = e
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	S = ba
aI:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fc = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aK:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iJ <= cf {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cf + 1
	iK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iK+cf<<2))) = S
	goto ai
aL:
	if 1073741823 < cb {
		e = a5
		goto V
	}
	e3 = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e3
	if e3 != 0 {
		e = a5
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = a5
	goto V
b6:
	ij = m.G26
	if ca != ij {
		goto ca
	}
	ik = m.G26
	il = *(*int32)(unsafe.Add(a, uint32(ik)+44))
	im = m.T0[il].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	a4 = im
aM:
	if a4 != 0 {
		goto cb
	}
	z = f
	A = 0
	goto e
b7:
	e2 = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = e2
	a5 = h
	cb = e2
	goto aL
ca:
	in = m.G10
	if ca == in {
		io = m.G10
		ip = *(*int32)(unsafe.Add(a, uint32(io)+44))
		iq = m.T0[ip].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		a4 = iq
		goto aM
	}
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[205])))
	it = m.Env.PyObject_Format(m, h, is)
	a = m.M
	a4 = it
	goto aM
cb:
	iu = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = a4
	cb = iu
	goto aL
cc:
	if a6 <= a7^2147483647 {
		goto cd
	}
	iv = m.G1
	iw = m.G34
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.Env.PyErr_SetString(m, ix, iv+13899)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	z = f
	A = e
	goto e
aG:
	*(*int32)(unsafe.Add(a, uint32(a8))) = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a8
	S = a8
	goto aI
b8:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 != 0 {
		goto cc
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= e5 {
		ba = o
		goto aH
	}
	a8 = o
	e6 = e5
	goto aG
cd:
	if o == e {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(o)))
	if iy != 1 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if iz != -1 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iB = m.G27
	if iA != iB {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cc&3 != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iD = m.G27
	if iC != iD {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e8 = 2
	e9 = 7
	if uint32(int32(uint32(cc)>>(uint(e8)%32))&e9) < uint32(int32(uint32(e7)>>(uint(e8)%32))&e9) {
		goto a
	}
	if cc&64 == 0 {
		goto ce
	}
	if e7&64 == 0 {
		goto a
	}
ce:
	iE = m.Env.PyUnicode_Resize(m, b+172, a7+a6)
	a = m.M
	if iE != 0 {
		goto aN
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fa = 0
	iG = m.Env.PyUnicode_CopyCharacters(m, iF, a6, e, fa, a7)
	a = m.M
	if iG < fa {
		goto aN
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fb {
		ba = cd
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fb + 1
	iH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a9 = iH
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	if a9 == 0 {
		z = f
		A = e
		goto e
	}
	S = a9
	goto aI
a:
	iI = m.Env.PyUnicode_Concat(m, o, e)
	a = m.M
	a9 = iI
	goto cf
b9:
	iL = m.Env.PyList_Append(m, c, S)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fg {
		goto aO
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fh
	if fh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	if iL == 0 {
		goto ai
	}
	z = f
	A = 0
	goto e
}
