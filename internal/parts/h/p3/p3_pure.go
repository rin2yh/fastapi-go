//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p2"
	"unsafe"
)

func Fn4177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dr, b, ds, bb, dt, du, dv, ai, H, bc, dw, bd, g, be, aj, dx int32
	var dy, bf, dz, bg, bh, I, ak, al, am, bi, dA, r, dB, bj, dC, bk int32
	var dD, bl, bm, dE, bn, s, t, dF, J, dG, dH, dI, dJ, bo, dK, u int32
	var dL, dM, dN, bp, bq, an, dO, ao, br, dP, bs, h, bt, ap, aq, dQ int32
	var dR, bu, dS, bv, bw, K, ar, bx, by, dT, bz, dU, dV, v, as, at int32
	var bA, bB, dW, dX, bC, dY, dZ, q, au, L, bD, d0, av, N, bE, d1 int32
	var d2, aw, bF, bG, bH, d3, bI, d4, ax, d5, d6, d7, d8, d9, bJ, bK int32
	var ea, ay, bL, eb, bM, i, bN, az, aA, ec, ed, bO, ee, bP, bQ, O int32
	var aB, bR, bS, P, bT, ef, Q, eg, R, eh, ei, ej, bU, ek, el, em int32
	var S, en, c, bV, eo, ep, eq, er, w, es, bW, et, T, eu, ev, ew int32
	var ex, ey, bX, ez, x, U, eA, y, eB, z, eC, bY, A, eD, eE, B int32
	var eF, eG, eH, bZ, b0, aC, eI, aD, b1, eJ, b2, j, b3, aE, aF, eK int32
	var eL, b4, eM, b5, b6, V, aG, b7, eN, eO, eP, eQ, eR, b8, eS, C int32
	var b9, D, ca, cb, cc, eT, eU, cd, aH, eV, eW, eX, eY, eZ, ce, e0 int32
	var E, cf, F, cg, ch, ci, e1, e2, cj, aI, e3, aJ, e4, e5, e6, e7 int32
	var ck, e8, cl, k, cm, aK, aL, e9, fa, cn, fb, co, cp, W, aM, fc int32
	var aN, fd, fe, ff, fg, cq, fh, cr, l, cs, aO, aP, fi, fj, ct, fk int32
	var cu, cv, X, aQ, fl, fm, fn, aR, cw, fo, cx, fp, cy, fq, cz, fr int32
	var cA, fs, cB, n, cC, aS, aT, ft, fu, cD, fv, cE, cF, Y, aU, fw int32
	var fx, fy, fz, fA, G, fB, fC, fD, cG, cH, aV, fE, aW, cI, fF, cJ int32
	var o, cK, aX, aY, fG, fH, cL, fI, cM, cN, Z, aZ, cO, cP, cQ, fJ int32
	var a0, cR, fK, cS, p, cT, a1, a2, fL, fM, cU, fN, cV, cW, aa, a3 int32
	var fO, ab, fP, e, cX, ac, cY, fQ, cZ, fR, a4, c0, c1, a5, c2, fS int32
	var fT, c3, c4, fU, fV, fW, ad, c5, f, a6, fX, c6, c7, fY, a7, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, c8, c9, da, ae, db, dc, af, dd, de int32
	var a8, df, dg, a9, dh, di, f7, f8, dj, f9, dk, dl, dm, dn, do, ag int32
	var ga, dp, ba, dq, ah, d int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int64
	var he int64
	_ = dT
	dr = m.G0
	b = dr - 336
	m.G0 = b
	ds = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bb = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dt&16777216 == 0 {
		goto h
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bb+52))))
	if du&4 == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ai = *(*int32)(unsafe.Add(a, uint32(dv+28)))
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gc
	H = -1
	bc = b + 232
	dw = m.G0
	bd = 16
	g = dw - bd
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	be = ai + 8
	gd = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(g))) = gd
	aj = ai + bd
	dx = *(*int32)(unsafe.Add(a, uint32(aj)))
	dy = Fn4148(m, g, dx+1)
	a = m.M
	if dy == H {
		ak = H
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = dz
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh
	if bh == 0 {
		ak = H
		goto i
	}
	I = bf + bg*44
	*(*int32)(unsafe.Add(a, uint32(I))) = 34
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 0
	ge = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(I+8))) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(I+16))) = gf
	ak = 0
i:
	m.G0 = g + 16
	if ak == -1 {
		d = H
		goto b
	}
h:
	al = 0
	if l2 == al {
		d = al
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am == 0 {
		d = al
		goto b
	}
	bi = 0
	if l3 != 0 {
		v = bi
		as = am
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bb+61))))
	if dA&1 == 0 {
		v = bi
		as = am
		goto j
	}
	r = 0
	if l2 == r {
		s = r
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dB == 0 {
		s = r
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	dC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if dC != 25 {
		s = r
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	dD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dD != 22 {
		s = r
		goto d
	}
	bl = 4
	bm = *(*int32)(unsafe.Add(a, uint32(bk+bl)))
	dE = *(*int32)(unsafe.Add(a, uint32(bm+bl)))
	if dE == 19646544 {
		goto N
	}
	bn = 0
O:
	s = bn
d:
	t = Fn4281(m, s)
	a = m.M
	if t == 0 {
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	J = *(*int32)(unsafe.Add(a, uint32(dF+4)))
	dG = *(*int32)(unsafe.Add(a, uint32(J+20)))
	dH = *(*int32)(unsafe.Add(a, uint32(J+28)))
	dI = *(*int32)(unsafe.Add(a, uint32(J+24)))
	dJ = *(*int32)(unsafe.Add(a, uint32(J+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dG
	bo = -1
	dK = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	u = Fn4236(m, dK, t, 1)
	a = m.M
	if u != 0 {
		goto P
	}
	an = -1
Q:
	if an <= -1 {
		d = bo
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ao = *(*int32)(unsafe.Add(a, uint32(dO+28)))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gh
	br = b + 216
	dP = m.G0
	bs = 16
	h = dP - bs
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	bt = ao + 8
	gi = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(h))) = gi
	ap = -1
	aq = ao + bs
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	dR = Fn4148(m, h, dQ+1)
	a = m.M
	if dR == ap {
		ar = ap
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	dS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = dS
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bw
	if bw == 0 {
		ar = ap
		goto k
	}
	K = bu + bv*44
	*(*int32)(unsafe.Add(a, uint32(K))) = 81
	*(*int32)(unsafe.Add(a, uint32(K+4))) = an
	gj = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(K+8))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(K+16))) = gk
	ar = 0
k:
	m.G0 = h + 16
	if ar == -1 {
		d = bo
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto l
	}
	Fn2323(m, t)
	a = m.M
l:
	dT = 0
	gl = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gl
	gm = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gm
	bz = -1
	dU = Fn4173(m, l0, b+200, 19700160, 2)
	a = m.M
	if dU == bz {
		d = bz
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = 1
	as = dV
j:
	if as <= v {
		goto R
	}
	at = v<<2 + l2 + 8
	bA = v
S:
	bB = -1
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	dX = Fn4179(m, l0, dW)
	a = m.M
	if dX == bB {
		d = bB
		goto b
	}
	bC = bA + 1
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bC < dY {
		at = at + 4
		bA = bC
		goto S
	}
R:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dZ&16777216 == 0 {
		goto T
	}
	d = 0
b:
	m.G0 = b + 336
	return d
c:
	d = -1
	goto b
N:
	bn = bm
	goto O
P:
	dL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+728)))
	dN = Fn4234(m, dM, u)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto m
	}
	Fn2323(m, u)
	a = m.M
m:
	an = dN
	goto Q
T:
	gn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gp
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	au = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	L = *(*int32)(unsafe.Add(a, uint32(au+16)))
	if L == q {
		av = au
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		av = au
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bD + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	av = d0
n:
	*(*int32)(unsafe.Add(a, uint32(b+268))) = L
	N = *(*int32)(unsafe.Add(a, uint32(av+20)))
	if N == 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bE + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b+264))) = N
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if d1 == 0 {
		d = q
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aw = *(*int32)(unsafe.Add(a, uint32(d2+4)))
	if aw != 0 {
		goto U
	}
	bF = Fn5010(m)
	a = m.M
	if bF != 0 {
		goto V
	}
	bI = -1
W:
	if bI == -1 {
		goto p
	}
U:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ax = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+16)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	gq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gr
	d8 = Fn4180(m, l0, b+184, d7+1, d6)
	a = m.M
	if d8 < 0 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	gs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gt
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	ea = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ay = *(*int32)(unsafe.Add(a, uint32(ea+28)))
	gu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gv
	bL = b + 168
	eb = m.G0
	bM = 16
	i = eb - bM
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	bN = ay + 8
	gw = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(i))) = gw
	az = -1
	aA = ay + bM
	ec = *(*int32)(unsafe.Add(a, uint32(aA)))
	ed = Fn4148(m, i, ec+1)
	a = m.M
	if ed == az {
		aB = az
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	ee = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = ee
	bP = *(*int32)(unsafe.Add(a, uint32(aA)))
	bQ = bP + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bQ
	if bQ == 0 {
		aB = az
		goto q
	}
	O = bO + bP*44
	*(*int32)(unsafe.Add(a, uint32(O))) = 45
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 0
	gx = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(O+8))) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	*(*int64)(unsafe.Add(a, uint32(O+16))) = gy
	aB = 0
q:
	m.G0 = i + 16
	if aB == -1 {
		goto a
	}
	if bK < 1 {
		goto r
	}
	bR = 12
	bS = 19699776
	P = 0
	bT = bK
X:
	ef = *(*int32)(unsafe.Add(a, uint32(bJ+bR)))
	Q = *(*int32)(unsafe.Add(a, uint32(ef+P)))
	eg = m.G0
	R = eg - 16
	m.G0 = R
	eh = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+87))))
	if ei&1 == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if ej&3 != 2 {
		goto s
	}
	bU = Fn1789(m, Q, R+12)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if ek == 0 {
		S = bU
		goto t
	}
	el = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, el, 16876685)
	a = m.M
	S = bU
t:
	if S != -1 {
		goto Y
	}
	en = Fn4469(m)
	a = m.M
	if en != 0 {
		c = 0
		goto Z
	}
Y:
	c = S
Z:
	m.G0 = R + 16
	if c == 0 {
		goto a
	}
	bV = 4
	eo = *(*int32)(unsafe.Add(a, uint32(c+bV)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+bV)))
	eq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+8)))
	w = Fn5561(m, er, ep)
	a = m.M
	if w == 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(d9+bR)))
	bW = *(*int32)(unsafe.Add(a, uint32(es+P)))
	et = m.G0
	T = et - 16
	m.G0 = T
	eu = Fn1789(m, bW, T+12)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if ev == 0 {
		goto aa
	}
	ew = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ew, 16876685)
	a = m.M
aa:
	m.G0 = T + 16
	ex = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+28)))
	bX = ey + 20
	ez = *(*int32)(unsafe.Add(a, uint32(bX)))
	x = ez + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = x
	if x == -1 {
		goto a
	}
	if eu == -1 {
		goto u
	}
	U = c + 32
	eA = *(*int32)(unsafe.Add(a, uint32(U)))
	y = c + 40
	eB = *(*int32)(unsafe.Add(a, uint32(y)))
	z = c + 36
	eC = *(*int32)(unsafe.Add(a, uint32(z)))
	bY = 44
	A = c + bY
	eD = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eA
	eE = *(*int32)(unsafe.Add(a, uint32(l0+bY)))
	B = Fn4236(m, eE, bW, 1)
	a = m.M
	if B != 0 {
		goto ab
	}
	aC = -1
ac:
	if aC <= -1 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aD = *(*int32)(unsafe.Add(a, uint32(eI+28)))
	gz = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gA
	b1 = b + 152
	eJ = m.G0
	b2 = 16
	j = eJ - b2
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	b3 = aD + 8
	gB = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(j))) = gB
	aE = -1
	aF = aD + b2
	eK = *(*int32)(unsafe.Add(a, uint32(aF)))
	eL = Fn4148(m, j, eK+1)
	a = m.M
	if eL == aE {
		aG = aE
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	eM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = eM
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = b6
	if b6 == 0 {
		aG = aE
		goto v
	}
	V = b4 + b5*44
	*(*int32)(unsafe.Add(a, uint32(V))) = 81
	*(*int32)(unsafe.Add(a, uint32(V+4))) = aC
	gC = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(V+8))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	*(*int64)(unsafe.Add(a, uint32(V+16))) = gD
	aG = 0
v:
	m.G0 = j + 16
	if aG == -1 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if aw != 1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b7
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+744)))
	gE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gF
	b8 = b + 120
	eS = m.G0
	C = eS - 16
	m.G0 = C
	b9 = -1
	D = Fn4260(m, l0, bS)
	a = m.M
	if D == 0 {
		aH = b9
		goto w
	}
	ca = Fn4234(m, eR, D)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cb {
		goto x
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cc
	if cc != 0 {
		goto x
	}
	Fn2323(m, D)
	a = m.M
x:
	if ca < 0 {
		aH = b9
		goto w
	}
	eT = Fn4261(m, l0)
	a = m.M
	gG = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(C))) = gH
	eU = Fn5004(m, eT, 82, ca<<0|0, C)
	a = m.M
	if eU == -1 {
		goto ae
	}
	cd = 0
af:
	aH = cd
w:
	m.G0 = C + 16
	if aH != -1 {
		goto y
	}
a:
	fU = Fn4477(m)
	a = m.M
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if fV != 1 {
		f = 0
		goto z
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ad = *(*int32)(unsafe.Add(a, uint32(fW+28)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c5 {
		f = ad
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c5 + 1
	f = ad
z:
	a6 = l0 + 48
	fX = *(*int32)(unsafe.Add(a, uint32(a6)))
	Fn4239(m, fX)
	a = m.M
	c6 = l0 + 52
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	fY = *(*int32)(unsafe.Add(a, uint32(c7+8)))
	a7 = fY + -1
	if a7 < 0 {
		goto ag
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c7+12)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ+a7<<2)))
	f1 = Fn928(m, f0, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c6)))
	f3 = Fn515(m, f2, a7)
	a = m.M
	if -1 < f3 {
		goto ah
	}
	Fn4471(m, 16867495, 0)
	a = m.M
ah:
	if f == 0 {
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+28)))
	f6 = Fn5008(m, f5, f)
	a = m.M
	if -1 < f6 {
		goto A
	}
	Fn4471(m, 16912141, 0)
	a = m.M
A:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto e
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	Fn4456(m, fU)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ae == 0 {
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < db {
		goto f
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dc
	if dc != 0 {
		goto f
	}
	Fn2323(m, ae)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if af == 0 {
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dd {
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = de
	if de != 0 {
		goto c
	}
	Fn2323(m, af)
	a = m.M
	goto c
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < df {
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dg
	if dg != 0 {
		goto B
	}
	Fn2323(m, a8)
	a = m.M
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = di
	if di != 0 {
		goto C
	}
	Fn2323(m, a9)
	a = m.M
C:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hc
	f7 = Fn4181(m, l0, b+24)
	a = m.M
	if f7 == -1 {
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ax+40)))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = he
	if f8 == 1 {
		goto ai
	}
	dj = 33872
aj:
	f9 = Fn4173(m, l0, b+8, 19665168+dj, 2)
	a = m.M
	if f9 == -1 {
		goto c
	}
	if aw != 0 {
		d = q
		goto b
	}
	dk = 0
	dl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dm = dl + 32
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dk
	do = dl + 28
	ag = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dn
	ga = Fn5007(m, dn, ag)
	a = m.M
	if ga != -1 {
		ah = dk
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dp {
		ah = -1
		goto g
	}
	ba = -1
	dq = dp + ba
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq
	if dq != 0 {
		ah = ba
		goto g
	}
	Fn2323(m, ag)
	a = m.M
	ah = ba
g:
	if ah != -1 {
		d = q
		goto b
	}
	goto c
V:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bH = bG + 28
	d3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG+32))) = d3
	*(*int32)(unsafe.Add(a, uint32(bH))) = bF
	bI = 0
	goto W
s:
	em = Fn1793(m, Q)
	a = m.M
	S = em
	goto t
u:
	fl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fm = Fn4150(m, l0, fl)
	a = m.M
	if fm == -1 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aR = *(*int32)(unsafe.Add(a, uint32(fn+28)))
	cw = c + 36
	fo = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = c + 44
	fp = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = c + 32
	fq = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = c + 40
	fr = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fo
	gW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gX
	cA = b + 72
	fs = m.G0
	cB = 16
	n = fs - cB
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	cC = aR + 8
	gY = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(n))) = gY
	aS = -1
	aT = aR + cB
	ft = *(*int32)(unsafe.Add(a, uint32(aT)))
	fu = Fn4148(m, n, ft+1)
	a = m.M
	if fu == aS {
		aU = aS
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	fv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(aR+12))) = fv
	cE = *(*int32)(unsafe.Add(a, uint32(aT)))
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cF
	if cF == 0 {
		aU = aS
		goto D
	}
	Y = cD + cE*44
	*(*int32)(unsafe.Add(a, uint32(Y))) = 57
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = 2
	gZ = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	*(*int64)(unsafe.Add(a, uint32(Y+16))) = g0
	aU = 0
D:
	m.G0 = n + 16
	if aU == -1 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cy)))
	fx = *(*int32)(unsafe.Add(a, uint32(cz)))
	fy = *(*int32)(unsafe.Add(a, uint32(cw)))
	fz = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fw
	fA = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	G = Fn4236(m, fA, w, 1)
	a = m.M
	if G != 0 {
		goto ak
	}
	aV = -1
al:
	if 0 <= aV {
		goto am
	}
	cO = 1
an:
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto E
	}
	Fn2323(m, w)
	a = m.M
E:
	if cO != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a0 = *(*int32)(unsafe.Add(a, uint32(fJ+28)))
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g7
	cR = b + 40
	fK = m.G0
	cS = 16
	p = fK - cS
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	cT = a0 + 8
	g8 = *(*int64)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(p))) = g8
	a1 = -1
	a2 = a0 + cS
	fL = *(*int32)(unsafe.Add(a, uint32(a2)))
	fM = Fn4148(m, p, fL+1)
	a = m.M
	if fM == a1 {
		a3 = a1
		goto F
	}
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	fN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(a0+12))) = fN
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	cW = cV + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cW
	if cW == 0 {
		a3 = a1
		goto F
	}
	aa = cU + cV*44
	*(*int32)(unsafe.Add(a, uint32(aa))) = 36
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 0
	g9 = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(aa+8))) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(cR)+8))
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = ha
	a3 = 0
F:
	m.G0 = p + 16
	if a3 == -1 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ab = *(*int32)(unsafe.Add(a, uint32(fO+28)))
	fP = m.G0
	e = fP - 16
	m.G0 = e
	cX = ab + 28
	ac = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	cY = ab + 24
	fQ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fQ
	cZ = -1
	fR = Fn4148(m, e, x)
	a = m.M
	if fR == cZ {
		c3 = cZ
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a4
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cX))) = c0
	if c0 <= ac {
		goto ap
	}
	c1 = ac
	a5 = a4 + ac<<2
aq:
	*(*int32)(unsafe.Add(a, uint32(a5))) = -111
	c2 = c1 + 1
	fS = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if c2 < fS {
		c1 = c2
		a5 = a5 + 4
		goto aq
	}
ap:
	fT = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	*(*int32)(unsafe.Add(a, uint32(a4+x<<2))) = fT
	c3 = 0
ao:
	m.G0 = e + 16
	if c3 == -1 {
		goto a
	}
	c4 = bT + -1
	if c4 == 0 {
		goto r
	}
	P = P + 4
	bT = c4
	goto X
ab:
	eF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+728)))
	eH = Fn4234(m, eG, B)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		goto G
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b0
	if b0 != 0 {
		goto G
	}
	Fn2323(m, B)
	a = m.M
G:
	aC = eH
	goto ac
y:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e3+28)))
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	e5 = *(*int32)(unsafe.Add(a, uint32(A)))
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	e7 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e4
	gM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gN
	ck = b + 104
	e8 = m.G0
	cl = 16
	k = e8 - cl
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	cm = aJ + 8
	gO = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(k))) = gO
	aK = -1
	aL = aJ + cl
	e9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	fa = Fn4148(m, k, e9+1)
	a = m.M
	if fa == aK {
		aM = aK
		goto H
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	fb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ+12))) = fb
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	cp = co + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cp
	if cp == 0 {
		aM = aK
		goto H
	}
	W = cn + co*44
	*(*int32)(unsafe.Add(a, uint32(W))) = 55
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 0
	gP = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	*(*int64)(unsafe.Add(a, uint32(W+16))) = gQ
	aM = 0
H:
	m.G0 = k + 16
	if aM == -1 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aN = *(*int32)(unsafe.Add(a, uint32(fc+28)))
	fd = *(*int32)(unsafe.Add(a, uint32(z)))
	fe = *(*int32)(unsafe.Add(a, uint32(A)))
	ff = *(*int32)(unsafe.Add(a, uint32(U)))
	fg = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fd
	gR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gS
	cq = b + 88
	fh = m.G0
	cr = 16
	l = fh - cr
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	cs = aN + 8
	gT = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(l))) = gT
	aO = -1
	aP = aN + cr
	fi = *(*int32)(unsafe.Add(a, uint32(aP)))
	fj = Fn4148(m, l, fi+1)
	a = m.M
	if fj == aO {
		aQ = aO
		goto I
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	fk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(aN+12))) = fk
	cu = *(*int32)(unsafe.Add(a, uint32(aP)))
	cv = cu + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cv
	if cv == 0 {
		aQ = aO
		goto I
	}
	X = ct + cu*44
	*(*int32)(unsafe.Add(a, uint32(X))) = 99
	*(*int32)(unsafe.Add(a, uint32(X+4))) = x
	gU = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(X+8))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	*(*int64)(unsafe.Add(a, uint32(X+16))) = gV
	aQ = 0
I:
	m.G0 = l + 16
	if aQ == -1 {
		goto a
	}
	goto u
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b7
	eV = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+732)))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gJ
	ce = b + 136
	e0 = m.G0
	E = e0 - 16
	m.G0 = E
	cf = -1
	F = Fn4260(m, l0, bS)
	a = m.M
	if F == 0 {
		aI = cf
		goto J
	}
	cg = Fn4234(m, eZ, F)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto K
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto K
	}
	Fn2323(m, F)
	a = m.M
K:
	if cg < 0 {
		aI = cf
		goto J
	}
	e1 = Fn4261(m, l0)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(E))) = gL
	e2 = Fn5004(m, e1, 91, cg<<0|0, E)
	a = m.M
	if e2 == -1 {
		goto ar
	}
	cj = 0
as:
	aI = cj
J:
	m.G0 = E + 16
	if aI == -1 {
		goto a
	}
	goto y
ae:
	cd = -1
	goto af
ar:
	cj = -1
	goto as
am:
	fE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aW = *(*int32)(unsafe.Add(a, uint32(fE+28)))
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g2
	cI = b + 56
	fF = m.G0
	cJ = 16
	o = fF - cJ
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	cK = aW + 8
	g3 = *(*int64)(unsafe.Add(a, uint32(cK)))
	*(*int64)(unsafe.Add(a, uint32(o))) = g3
	aX = -1
	aY = aW + cJ
	fG = *(*int32)(unsafe.Add(a, uint32(aY)))
	fH = Fn4148(m, o, fG+1)
	a = m.M
	if fH == aX {
		aZ = aX
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(aW+12))) = fI
	cM = *(*int32)(unsafe.Add(a, uint32(aY)))
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cN
	if cN == 0 {
		aZ = aX
		goto L
	}
	Z = cL + cM*44
	*(*int32)(unsafe.Add(a, uint32(Z))) = 81
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = aV
	g4 = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(Z+8))) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(cI)+8))
	*(*int64)(unsafe.Add(a, uint32(Z+16))) = g5
	aZ = 0
L:
	m.G0 = o + 16
	cO = base.B2i32(aZ == -1)
	goto an
ak:
	fB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+728)))
	fD = Fn4234(m, fC, G)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cG {
		goto M
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cH
	if cH != 0 {
		goto M
	}
	Fn2323(m, G)
	a = m.M
M:
	aV = fD
	goto al
ag:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = c8
	if f == c8 {
		goto e
	}
	goto A
ai:
	dj = 33908
	goto aj
}
func Fn4179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Nc, b, qE, Nd, Ne, ap, qF, qG, qH, iE, qI, Nf, Ng, qJ, qK, qL int32
	var qM, iF, Nh, Ni, s, iG, Nj, Nk, Nl, d2, Nm, qN, Nn, qO, No, b8 int32
	var qP, Np, Nq, b9, Nr, Ns, d, qQ, Nt, Nu, Nv, Nw, Nx, qR, Ny, Nz int32
	var qS, NA, NB, iH, NC, iI, qT, qU, qV, qW, ND, NE, NF, NG, d3, qX int32
	var C, iJ, NH, qY, qZ, NI, iK, NJ, NK, NL, NM, NN, NO, NP, NQ, q0 int32
	var q1, q2, NR, q3, NS, NT, NU, NV, d4, q4, D, iL, NW, q5, q6, NX int32
	var iM, NY, NZ, N0, N1, N2, N3, N4, N5, q7, q8, q9, N6, N7, iN, d5 int32
	var ra, N8, rb, aq, rc, iO, N9, Oa, rd, Ob, re, rf, d6, iP, Oc, Od int32
	var Oe, d7, rg, E, iQ, Of, rh, ri, Og, iR, Oh, Oi, Oj, Ok, Ol, Om int32
	var On, Oo, rj, rk, rl, rm, Op, Oq, Or, iS, Os, Ot, Ou, Ov, d8, rn int32
	var F, iT, Ow, ro, rp, Ox, iU, Oy, Oz, OA, OB, OC, OD, OE, OF, rq int32
	var rr, rs, rt, cD, OG, OH, OI, d9, ru, G, iV, OJ, rv, rw, OK, iW int32
	var OL, OM, ON, OO, OP, OQ, OR, OS, rx, ry, rz, OT, rA, rB, rC, OU int32
	var iX, ea, rD, OV, rE, ar, rF, iY, OW, OX, rG, OY, rH, rI, eb, iZ int32
	var OZ, i0, ec, rJ, O0, rK, as, rL, i1, O1, O2, rM, O3, rN, rO, ed int32
	var i2, rP, O4, O5, O6, rQ, O7, O8, t, rR, i3, i4, rS, ee, O9, Pa int32
	var Pb, Pc, Pd, rT, Pe, rU, i5, Pf, rV, Pg, rW, H, Ph, Pi, Pj, ef int32
	var rX, Pk, Pl, rY, Pm, eg, Pn, rZ, Po, ca, r0, Pp, Pq, cb, r1, Pr int32
	var e, r2, Ps, Pt, Pu, Pv, Pw, r3, Px, Py, r4, Pz, PA, i6, PB, i7 int32
	var r5, r6, i8, PC, cE, PD, PE, PF, r7, r8, i9, PG, ja, r9, PH, sa int32
	var at, sb, jb, jc, PI, PJ, sc, PK, sd, se, eh, jd, PL, PM, PN, ei int32
	var sf, I, je, PO, sg, sh, PP, jf, PQ, PR, PS, PT, PU, PV, PW, PX int32
	var si, sj, sk, PY, PZ, P0, P1, P2, sl, P3, cc, P4, sm, jg, ej, jh int32
	var P5, ji, cF, P6, P7, P8, sn, P9, Qa, so, sp, cd, Qb, sq, ek, jj int32
	var Qc, jk, cG, Qd, Qe, Qf, sr, Qg, Qh, ss, st, Qi, su, Qj, Qk, Ql int32
	var sv, Qm, Qn, Qo, jl, el, sw, Qp, sx, au, sy, jm, Qq, Qr, sz, Qs int32
	var sA, sB, em, jn, jo, sC, Qt, jp, Qu, Qv, Qw, Qx, jq, en, sD, Qy int32
	var sE, av, sF, jr, Qz, QA, sG, QB, sH, sI, eo, js, ep, jt, QC, j int32
	var aw, sJ, QD, QE, sK, QF, sL, QG, sM, QH, QI, QJ, QK, QL, sN, cH int32
	var sO, sP, QM, cI, sQ, QN, sR, QO, sS, sT, QP, sU, QQ, cJ, sV, QR int32
	var sW, QS, sX, sY, QT, ju, eq, sZ, s0, QU, s1, ax, s2, jv, QV, QW int32
	var s3, QX, s4, s5, er, jw, s6, es, QY, jx, s7, s8, QZ, Q0, s9, Q1 int32
	var ta, Q2, et, tb, Q3, Q4, jy, jz, Q5, jA, Q6, Q7, Q8, Q9, eu, tc int32
	var td, Ra, te, ay, tf, jB, Rb, Rc, tg, Rd, th, ti, ev, jC, tj, Re int32
	var Rf, Rg, tk, g, jD, cK, tl, jE, tm, tn, Rh, Ri, Rj, jF, ew, to int32
	var tp, Rk, tq, az, tr, jG, Rl, Rm, ts, Rn, tt, tu, ex, jH, cL, ey int32
	var tv, Ro, ez, Rp, eA, eB, tw, tx, ty, tz, tA, tB, tC, Rq, Rr, Rs int32
	var jI, tD, Rt, cM, cN, tE, tF, tG, Ru, Rv, tH, jJ, tI, Rw, Rx, o int32
	var Ry, tJ, Rz, tK, RA, tL, RB, RC, RD, i, tM, tN, RE, RF, RG, RH int32
	var RI, jK, tO, RJ, RK, tP, tQ, RL, RM, RN, RO, RP, jL, tR, RQ, RR int32
	var aA, RS, jM, eC, tS, RT, tT, aB, tU, jN, RU, RV, tV, RW, tW, tX int32
	var eD, jO, RX, jP, eE, tY, RY, tZ, aC, t0, jQ, RZ, R0, t1, R1, t2 int32
	var t3, eF, jR, R2, jS, eG, t4, R3, t5, aD, t6, jT, R4, R5, t7, R6 int32
	var t8, t9, eH, jU, R7, jV, eI, ua, ub, R8, uc, aE, ud, jW, R9, Sa int32
	var ue, Sb, uf, ug, eJ, jX, uh, Sc, Sd, jY, eK, ui, Se, uj, aF, uk int32
	var jZ, Sf, Sg, ul, Sh, um, un, eL, j0, Si, j1, eM, uo, Sj, up, aG int32
	var uq, j2, Sk, Sl, ur, Sm, us, ut, eN, j3, Sn, j4, eO, uu, So, uv int32
	var aH, uw, j5, Sp, Sq, ux, Sr, uy, uz, eP, j6, Ss, St, Su, uA, Sv int32
	var Sw, Sx, Sy, Sz, uB, SA, SB, uC, uD, uE, SC, SD, SE, j7, eQ, SF int32
	var uF, SG, uG, aI, uH, j8, SH, SI, uI, SJ, uJ, uK, eR, j9, aJ, uL int32
	var eS, ka, SK, uM, SL, eT, SM, eU, kb, uN, uO, uP, uQ, SN, kc, eV int32
	var uR, SO, uS, aK, uT, kd, SP, SQ, uU, SR, uV, uW, eW, ke, SS, ST int32
	var SU, kf, uX, SV, cO, cP, uY, uZ, u0, SW, SX, u1, kg, cQ, SY, u2 int32
	var SZ, u3, S0, u4, S1, S2, S3, kh, eX, u5, S4, u6, aL, u7, ki, S5 int32
	var S6, u8, S7, u9, va, eY, kj, S8, kk, eZ, vb, S9, vc, aM, vd, kl int32
	var Ta, Tb, ve, Tc, vf, vg, e0, km, Td, kn, e1, vh, Te, vi, aN, vj int32
	var ko, Tf, Tg, vk, Th, vl, vm, e2, kp, Ti, kq, e3, vn, Tj, vo, aO int32
	var vp, kr, Tk, Tl, vq, Tm, vr, vs, e4, ks, Tn, kt, e5, vt, To, vu int32
	var aP, vv, ku, Tp, Tq, vw, Tr, vx, vy, e6, kv, Ts, kw, e7, vz, Tt int32
	var vA, aQ, vB, kx, Tu, Tv, vC, Tw, vD, vE, e8, ky, Tx, kz, e9, vF int32
	var Ty, vG, aR, vH, kA, Tz, TA, vI, TB, vJ, vK, fa, kB, TC, TD, TE int32
	var TF, TG, TH, ce, TI, vL, vM, TJ, vN, TK, vO, TL, TM, TN, TO, TP int32
	var cR, TQ, vP, u, TR, TS, TT, TU, cS, vQ, TV, TW, vR, vS, vT, vU int32
	var vV, TX, TY, kC, vW, TZ, cT, cU, vX, vY, vZ, T0, T1, v0, kD, T2 int32
	var v1, T3, T4, cV, v2, T5, cW, v3, T6, v4, T7, v5, fb, v6, v7, fc int32
	var T8, kE, fd, v8, T9, v9, aS, wa, kF, Ua, Ub, wb, Uc, wc, wd, fe int32
	var kG, cf, we, wf, Ud, wg, wh, wi, Ue, wj, Uf, aT, wk, Ug, Uh, Ui int32
	var ff, wl, wm, wn, kH, Uj, Uk, Ul, cX, wo, wp, wq, Um, wr, ws, Un int32
	var wt, cY, Uo, Up, wu, wv, ww, wx, fg, cg, Uq, Ur, Us, wy, Ut, wz int32
	var Uu, cZ, wA, c0, wB, wC, wD, Uv, Uw, wE, kI, Ux, wF, Uy, c1, wG int32
	var c2, wH, wI, wJ, Uz, UA, wK, kJ, wL, c3, UB, c4, wM, UC, wN, UD int32
	var wO, fh, wP, wQ, fi, UE, kK, wR, wS, UF, wT, aU, wU, kL, kM, UG int32
	var UH, wV, UI, wW, wX, fj, kN, UJ, kO, wY, UK, wZ, aV, w0, kP, kQ int32
	var UL, UM, w1, UN, w2, w3, fk, kR, UO, w4, c5, UP, UQ, kS, UR, US int32
	var UT, UU, fl, w5, UV, w6, aW, w7, kT, UW, UX, w8, UY, w9, xa, fm int32
	var kU, UZ, xb, c6, U0, U1, kV, U2, U3, U4, U5, c7, xc, U6, xd, aX int32
	var xe, kW, U7, U8, xf, U9, xg, xh, fn, kX, Va, Vb, Vc, xi, Vd, Ve int32
	var Vf, Vg, Vh, Vi, Vj, xj, Vk, ch, Vl, Vm, xk, Vn, fo, Vo, Vp, xl int32
	var Vq, c8, Vr, Vs, xm, Vt, c9, fp, Vu, da, xn, xo, kY, Vv, ci, xp int32
	var xq, xr, Vw, Vx, fq, Vy, Vz, xs, VA, VB, VC, kZ, fr, xt, VD, xu int32
	var aY, xv, k0, VE, VF, xw, VG, xx, xy, fs, k1, VH, ft, VI, J, xz int32
	var fu, xA, VJ, xB, VK, k2, xC, xD, k3, xE, VL, VM, xF, VN, k4, fv int32
	var xG, VO, xH, aZ, xI, k5, VP, VQ, xJ, VR, xK, xL, fw, k6, VS, k7 int32
	var fx, VT, VU, VV, VW, fy, xM, VX, xN, a0, xO, k8, VY, VZ, xP, V0 int32
	var xQ, xR, fz, k9, V1, fA, V2, K, xS, fB, xT, V3, xU, V4, la, xV int32
	var xW, lb, xX, V5, V6, xY, xZ, V7, V8, fC, V9, lc, x0, x1, Wa, Wb int32
	var x2, Wc, Wd, ld, We, fD, x3, Wf, x4, a1, x5, le, Wg, Wh, x6, Wi int32
	var x7, x8, fE, lf, Wj, fF, Wk, L, x9, fG, ya, Wl, yb, Wm, lg, yc int32
	var yd, lh, ye, Wn, Wo, yf, Wp, li, Wq, fH, yg, Wr, yh, a2, yi, lj int32
	var Ws, Wt, yj, Wu, yk, yl, fI, lk, Wv, ll, Ww, fJ, ym, Wx, yn, a3 int32
	var yo, lm, Wy, Wz, yp, WA, yq, yr, fK, ln, WB, ys, WC, fL, WD, lo int32
	var yt, yu, WE, WF, yv, WG, WH, fM, WI, N, yw, fN, yx, WJ, yy, WK int32
	var lp, yz, yA, lq, yB, WL, WM, yC, yD, k, WN, yE, WO, WP, yF, WQ int32
	var WR, WS, yG, WT, cj, WU, WV, yH, WW, db, WX, WY, yI, WZ, dc, W0 int32
	var fO, W1, O, yJ, fP, yK, W2, yL, W3, lr, yM, yN, ls, yO, W4, W5 int32
	var yP, yQ, W6, W7, W8, W9, fQ, yR, Xa, dd, yS, yT, lt, Xb, ck, yU int32
	var yV, Xc, Xd, fR, Xe, yW, lu, yX, Xf, Xg, yY, Xh, Xi, lv, Xj, fS int32
	var yZ, Xk, y0, a4, y1, lw, Xl, Xm, y2, Xn, y3, y4, fT, lx, Xo, y5 int32
	var Xp, Xq, fU, Xr, P, y6, fV, y7, Xs, y8, Xt, ly, y9, za, lz, zb int32
	var Xu, Xv, zc, fW, Xw, lA, zd, ze, Xx, Xy, zf, Xz, XA, fX, XB, Q int32
	var zg, fY, zh, XC, zi, XD, lB, zj, zk, lC, zl, XE, XF, zm, zn, v int32
	var XG, zo, XH, XI, zp, XJ, XK, XL, zq, XM, a5, zr, XN, XO, XP, zs int32
	var XQ, lD, de, zt, XR, XS, fZ, XT, zu, lE, zv, XU, XV, zw, XW, zx int32
	var XX, XY, lF, XZ, f0, zy, X0, zz, a6, zA, lG, X1, X2, zB, X3, zC int32
	var zD, f1, lH, X4, f2, X5, R, zE, f3, zF, X6, zG, X7, lI, zH, zI int32
	var lJ, zJ, X8, X9, zK, f4, Ya, lK, zL, zM, Yb, Yc, zN, Yd, Ye, f5 int32
	var Yf, S, zO, f6, zP, Yg, zQ, Yh, lL, zR, zS, lM, zT, Yi, Yj, zU int32
	var zV, T, Yk, zW, Yl, Ym, zX, Yn, zY, Yo, Yp, Yq, Yr, zZ, Ys, cl int32
	var lN, lO, Yt, df, lP, Yu, z0, Yv, Yw, lQ, dg, a7, z1, Yx, cm, Yy int32
	var Yz, lR, f7, YA, YB, YC, YD, f8, z2, z3, YE, z4, a8, z5, lS, YF int32
	var YG, z6, YH, z7, z8, f9, lT, z9, Aa, ga, gb, YI, YJ, Ab, a9, Ac int32
	var Ad, Ae, Af, lU, Ag, YK, Ah, YL, lV, gc, lW, YM, Ai, YN, YO, w int32
	var Aj, lX, Ak, Al, Am, lY, gd, YP, YQ, YR, YS, YT, YU, YV, An, Ao int32
	var lZ, Ap, Aq, Ar, As, At, l2, ge, YW, YX, l3, l4, YY, YZ, Au, Y0 int32
	var l5, Av, Y1, Aw, Ax, Ay, Y2, Y3, Y4, l6, Y5, gf, Az, Y6, AA, ba int32
	var AB, l7, Y7, Y8, AC, Y9, AD, AE, gg, l8, gh, Za, AF, l9, AG, Zb int32
	var Zc, AH, Zd, Ze, ma, Zf, gi, AI, Zg, AJ, bb, AK, mb, Zh, Zi, AL int32
	var Zj, AM, AN, gj, mc, gk, Zk, Zl, Zm, Zn, AO, Zo, dh, gl, Zp, Zq int32
	var AP, AQ, AR, AS, Zr, Zs, Zt, Zu, Zv, AT, Zw, Zx, AU, AV, Zy, gm int32
	var AW, AX, Zz, md, ZA, cn, gn, AY, AZ, A0, A1, gp, A2, ZB, A3, bc int32
	var A4, me, ZC, ZD, A5, ZE, A6, A7, gq, mf, gr, A8, ZF, A9, bd, Ba int32
	var mg, ZG, ZH, Bb, ZI, Bc, Bd, gs, mh, Be, Bf, ZJ, gt, ZK, mi, Bg int32
	var Bh, ZL, ZM, Bi, ZN, ZO, gu, ZP, U, Bj, gv, Bk, ZQ, Bl, ZR, mj int32
	var Bm, Bn, mk, Bo, ZS, ZT, Bp, Bq, h, ZU, ZV, Br, ZW, Bs, Bt, ZX int32
	var Bu, Bv, ZY, ml, ZZ, mm, Z0, Z1, Z2, Z3, gw, Bw, Z4, Bx, be, By int32
	var mn, Z5, Z6, Bz, Z7, BA, BB, gx, mo, Z8, BC, Z9, BD, aaa, aab, aac int32
	var BE, aad, aae, aaf, BF, aag, aah, BG, aai, BH, aaj, aak, aal, BI, aam, aan int32
	var aao, BJ, aap, mp, aaq, BK, aar, mq, mr, aas, aat, BL, aau, aav, aaw, BM int32
	var aax, aay, aaz, aaA, gy, ms, aaB, mt, aaC, di, aaD, aaE, aaF, BN, aaG, aaH int32
	var aaI, mu, BO, BP, dj, aaJ, aaK, aaL, BQ, aaM, dk, BR, aaN, aaO, aaP, mv int32
	var aaQ, aaR, aaS, aaT, gz, BS, aaU, BT, bf, BU, mw, aaV, aaW, BV, aaX, BW int32
	var BX, gA, mx, BY, BZ, aaY, aaZ, my, aa0, aa1, aa2, aa3, gB, B0, aa4, B1 int32
	var bg, B2, mz, aa5, aa6, B3, aa7, B4, B5, gC, mA, aa8, mB, gD, aa9, aba int32
	var abb, abc, gE, B6, B7, abd, B8, bh, B9, mC, abe, abf, Ca, abg, Cb, Cc int32
	var gF, mD, abh, gG, abi, V, Cd, gH, Ce, abj, Cf, abk, mE, Cg, Ch, mF int32
	var Ci, abl, abm, Cj, Ck, abn, abo, abp, abq, mG, Cl, Cm, mH, abr, co, abs int32
	var dl, abt, abu, abv, Cn, Co, mI, abw, mJ, dm, Cp, abx, Cq, bi, Cr, mK int32
	var aby, abz, Cs, abA, Ct, Cu, gI, mL, abB, dn, abC, abD, abE, Cv, Cw, mM int32
	var abF, mN, Cx, abG, Cy, bj, Cz, mO, mP, abH, abI, CA, abJ, CB, CC, gJ int32
	var mQ, abK, abL, abM, gK, mR, abN, mS, do, abO, abP, abQ, CD, abR, abS, CE int32
	var CF, abT, mT, abU, CG, abV, abW, cp, abX, bk, CH, abY, CI, CJ, mU, CK int32
	var abZ, mV, CL, mW, CM, ab0, gL, mX, CN, CO, CP, CQ, W, CR, CS, ab1 int32
	var mY, gM, CT, CU, ab2, CV, bl, CW, mZ, ab3, ab4, CX, ab5, CY, CZ, gN int32
	var m0, C0, C1, m1, m2, ab6, C2, C3, C4, ab7, ab8, ab9, m3, aca, C5, acb int32
	var acc, cq, acd, bm, C6, ace, C7, C8, m4, C9, acf, m5, Da, m6, Db, acg int32
	var gO, m7, Dc, Dd, De, Df, X, Dg, Dh, ach, m8, gP, Di, Dj, aci, Dk int32
	var bn, Dl, m9, acj, ack, Dm, acl, Dn, Do, gQ, na, acm, nb, acn, Dp, aco int32
	var acp, cr, acq, bo, Dq, acr, Dr, Ds, nc, Dt, acs, nd, Du, ne, Dv, act int32
	var gR, nf, Dw, Dx, Dy, Dz, Y, DA, DB, acu, ng, gS, DC, acv, DD, bp int32
	var DE, nh, acw, acx, DF, acy, DG, DH, gT, ni, nj, p, nk, r, DI, DJ int32
	var DK, nl, DL, nm, DM, DN, acz, DO, DP, DQ, DR, Z, DS, DT, y, gU int32
	var DU, DV, DW, nn, DX, DY, DZ, gV, D0, no, D1, D2, acA, D3, D4, D5 int32
	var D6, cs, np, dp, gW, acB, nq, acC, acD, D7, dq, gX, acE, D8, D9, Ea int32
	var Eb, Ec, ct, Ed, Ee, acF, Ef, Eg, Eh, acG, Ei, acH, gY, x, acI, nr int32
	var acJ, bq, Ej, acK, Ek, El, ns, Em, acL, nt, En, nu, Eo, acM, gZ, nv int32
	var Ep, Eq, Er, Es, aa, acN, nw, Et, acO, Eu, br, Ev, nx, ny, acP, acQ int32
	var Ew, acR, Ex, Ey, g0, nz, Ez, EA, EB, acS, nA, g1, EC, acT, ED, bs int32
	var EE, nB, acU, acV, EF, acW, EG, EH, g2, nC, acX, nD, g3, EI, acY, EJ int32
	var bt, EK, nE, acZ, ac0, EL, ac1, EM, EN, g4, nF, EO, ac2, ac3, nG, EP int32
	var ac4, EQ, bu, ER, nH, nI, ac5, ac6, ES, ac7, ET, EU, g5, nJ, ac8, EV int32
	var EW, ac9, cu, dr, g6, ada, nK, adb, adc, EX, ds, g7, add, EY, EZ, E0 int32
	var E1, E2, cv, E3, E4, ade, E5, E6, E7, adf, E8, adg, g8, z, nL, E9 int32
	var Fa, g9, Fb, Fc, Fd, adh, q, adi, adj, adk, adl, adm, dt, adn, du, ado int32
	var adp, adq, Fe, Ff, nM, adr, nN, Fg, ads, Fh, bv, Fi, nO, nP, adt, adu int32
	var Fj, adv, Fk, Fl, ha, nQ, Fm, Fn, Fo, dv, adw, adx, hb, hc, ady, adz int32
	var Fp, Fq, nR, dw, Fr, Fs, Ft, Fu, Fv, nS, Fw, adA, Fx, adB, A, Fy int32
	var Fz, FA, dx, adC, adD, nT, FB, FC, adE, adF, nU, FD, FE, nV, FF, FG int32
	var adG, FH, adH, nW, FI, adI, adJ, adK, FJ, adL, adM, dy, adN, adO, adP, FK int32
	var FL, nX, adQ, nY, FM, adR, FN, bw, FO, nZ, n0, adS, adT, FP, adU, FQ int32
	var FR, hd, n1, FS, FT, FU, FV, he, FW, adV, FX, adW, bx, dz, n2, FY int32
	var adX, adY, adZ, FZ, ad0, ad1, ad2, F0, ad3, F1, ad4, dA, F2, ad5, ad6, ad7 int32
	var hf, n3, ad8, n4, dB, ad9, aea, aeb, F3, aec, aed, F4, F5, aee, aef, aeg int32
	var aeh, aei, hg, n5, aej, n6, dC, aek, ael, aem, F6, aen, aeo, F7, F8, aep int32
	var aeq, aer, aes, aet, n7, F9, aeu, aev, cw, aew, by, Ga, aex, Gb, Gc, n8 int32
	var Gd, aey, n9, Ge, oa, Gf, aez, hh, ob, Gg, Gh, Gi, Gj, ab, Gk, Gl int32
	var Gm, aeA, oc, Gn, Go, aeB, Gp, bz, Gq, od, oe, aeC, aeD, Gr, aeE, Gs int32
	var Gt, hi, of, Gu, Gv, og, oh, aeF, Gw, Gx, Gy, aeG, aeH, bA, dD, oi int32
	var Gz, aeI, aeJ, aeK, GA, aeL, aeM, aeN, GB, aeO, aeP, aeQ, cx, aeR, aeS, aeT int32
	var aeU, aeV, oj, GC, aeW, aeX, cy, aeY, bB, GD, aeZ, GE, GF, ok, GG, ae0 int32
	var ol, GH, om, GI, ae1, hj, on, GJ, GK, GL, GM, ac, GN, GO, ae2, oo int32
	var hk, GP, GQ, ae3, GR, bC, GS, op, ae4, ae5, GT, ae6, GU, GV, hl, oq int32
	var ae7, ae8, ae9, afa, afb, afc, or, GW, GX, afd, dE, dF, GY, GZ, G1, afe int32
	var G2, aff, G3, os, G4, afg, hm, bD, dG, ot, G5, afh, afi, afj, G6, afk int32
	var afl, afm, G7, afn, G8, afo, dH, G9, afp, Ha, afq, Hb, afr, Hc, afs, aft int32
	var afu, afv, ou, Hd, afw, dI, dJ, He, Hf, Hg, afx, afy, Hh, ov, afz, afA int32
	var afB, afC, Hi, afD, Hj, afE, Hk, Hl, Hm, Hn, ow, Ho, afF, afG, afH, afI int32
	var afJ, ox, afK, afL, afM, Hp, afN, dK, Hq, dL, Hr, Hs, Ht, afO, afP, Hu int32
	var oy, afQ, afR, afS, afT, Hv, afU, Hw, afV, Hx, afW, oz, afX, afY, afZ, af0 int32
	var hn, Hy, Hz, af1, HA, bE, HB, oA, af2, af3, HC, af4, HD, HE, ho, oB int32
	var HF, oC, af5, HG, af6, af7, af8, af9, aga, agb, HH, agc, agd, oD, hp, HI int32
	var HJ, age, HK, bF, HL, oE, agf, agg, HM, agh, HN, HO, hq, oF, agi, oG int32
	var HP, hr, HQ, agj, HR, bG, HS, oH, agk, agl, HT, agm, HU, HV, hs, oI int32
	var HW, agn, ago, oJ, ht, HX, HY, agp, HZ, bH, H0, oK, agq, agr, H1, ags int32
	var H2, H3, hu, oL, H4, H5, agt, agu, oM, H6, hv, H7, agv, H8, bI, H9 int32
	var oN, agw, agx, Ia, agy, Ib, Ic, hw, oO, Id, agz, agA, agB, agC, agD, oP int32
	var hx, Ie, agE, If, bJ, Ig, oQ, agF, agG, Ih, agH, Ii, Ij, hy, oR, hz int32
	var dM, oS, agI, l, ad, oT, agJ, agK, Ik, agL, Il, agM, Im, agN, agO, agP int32
	var agQ, agR, In, cz, oU, hA, oV, agS, oW, dN, agT, agU, agV, Io, agW, agX int32
	var Ip, Iq, Ir, agY, agZ, oX, ag0, hB, Is, ag1, It, bK, Iu, oY, ag2, ag3 int32
	var Iv, ag4, Iw, Ix, hC, oZ, Iy, ag5, ag6, ag7, ag8, ag9, o0, Iz, aha, IA int32
	var bL, IB, o1, o2, ahb, ahc, IC, ahd, ID, IE, hD, o3, hE, dO, o4, ahe int32
	var n, ae, o5, ahf, ahg, IF, ahh, IG, ahi, IH, ahj, ahk, ahl, ahm, ahn, II int32
	var cA, IJ, hF, o6, aho, o7, dP, ahp, ahq, ahr, IK, ahs, aht, IL, IM, ahu int32
	var o8, ahv, hG, IN, ahw, IO, bM, IP, o9, ahx, ahy, IQ, ahz, IR, IS, hH int32
	var pa, IT, ahA, IU, ahB, ahC, ahD, IV, ahE, ahF, ahG, IW, ahH, ahI, ahJ, IX int32
	var ahK, ahL, IY, ahM, ahN, ahO, ahP, ahQ, ahR, ahS, IZ, ahT, cB, ahU, ahV, I0 int32
	var ahW, dQ, ahX, ahY, I1, ahZ, dR, ah0, ah1, I2, ah2, dS, I3, I4, ah3, ah4 int32
	var ah5, pb, hI, ah6, ah7, ah8, ah9, hJ, I5, aia, I6, bN, I7, pc, aib, aic int32
	var I8, aid, I9, Ja, hK, pd, aie, hL, aif, af, Jb, hM, Jc, aig, Jd, aih int32
	var pe, Je, Jf, pf, Jg, aii, aij, Jh, hN, aik, dT, Ji, Jj, pg, ail, cC int32
	var Jk, aim, ph, hO, Jl, ain, Jm, bO, Jn, pi, aio, aip, Jo, aiq, Jp, Jq int32
	var hP, pj, air, pk, hQ, Jr, ais, Js, bP, Jt, pl, ait, aiu, Ju, aiv, Jv int32
	var Jw, hR, pm, aiw, pn, hS, Jx, aix, Jy, bQ, Jz, po, aiy, aiz, JA, aiA int32
	var JB, JC, hT, pp, JD, aiB, dU, JE, aiC, JF, aiD, JG, JH, aiE, hU, aiF int32
	var ag, JI, hV, JJ, aiG, JK, aiH, pq, JL, JM, pr, JN, aiI, aiJ, JO, JP int32
	var aiK, aiL, ps, hW, JQ, aiM, JR, bR, JS, pt, aiN, aiO, JT, aiP, JU, JV int32
	var hX, pu, aiQ, pv, hY, JW, aiR, JX, bS, JY, pw, aiS, aiT, JZ, aiU, J0 int32
	var J1, hZ, px, J2, aiV, aiW, h0, aiX, py, J3, J4, aiY, aiZ, J5, ai0, ai1 int32
	var pz, ai2, h1, J6, ai3, J7, bT, J8, pA, ai4, ai5, J9, ai6, Ka, Kb, h2 int32
	var pB, ai7, Kc, ai8, ai9, h3, aja, ah, Kd, h4, Ke, ajb, Kf, ajc, pC, Kg int32
	var Kh, pD, Ki, ajd, aje, Kj, h5, ajf, ajg, Kk, ajh, aji, ajj, pE, h6, Kl int32
	var ajk, Km, bU, Kn, pF, ajl, ajm, Ko, ajn, Kp, Kq, h7, pG, h8, ajo, pH int32
	var Kr, Ks, ajp, ajq, Kt, ajr, ajs, h9, ajt, ai, Ku, ia, Kv, aju, Kw, ajv int32
	var pI, Kx, Ky, pJ, Kz, ajw, ajx, KA, KB, f, ajy, KC, ajz, ajA, pK, ajB int32
	var ajC, ajD, ajE, ib, KD, ajF, KE, bV, KF, pL, ajG, ajH, KG, ajI, KH, KI int32
	var ic, pM, ajJ, ajK, ajL, pN, ajM, ajN, ajO, ajP, id, KJ, ajQ, KK, bW, KL int32
	var pO, ajR, ajS, KM, ajT, KN, KO, ie, pP, ajU, pQ, KP, ig, KQ, ajV, KR int32
	var bX, KS, pR, ajW, ajX, KT, ajY, KU, KV, ih, pS, KW, pT, ajZ, dV, aj0 int32
	var aj1, aj2, KX, KY, pU, aj3, pV, dW, KZ, aj4, K0, bY, K1, pW, aj5, aj6 int32
	var K2, aj7, K3, K4, ii, pX, aj8, dX, aj9, aka, akb, K5, K6, pY, akc, pZ int32
	var ij, K7, akd, K8, bZ, K9, p0, ake, akf, La, akg, Lb, Lc, ik, p1, Ld int32
	var Le, akh, aki, akj, akk, Lf, akl, akm, Lg, p2, akn, dY, ako, il, im, akp int32
	var akq, Lh, b0, Li, p3, Lj, Lk, Ll, in, akr, aks, p4, Lm, Ln, Lo, Lp int32
	var Lq, Lr, p5, Ls, akt, Lt, aku, b1, akv, dZ, akw, akx, aky, Lu, Lv, p6 int32
	var akz, p7, Lw, akA, Lx, b2, Ly, p8, p9, akB, akC, Lz, akD, LA, LB, io int32
	var qa, LC, LD, LE, akE, akF, akG, akH, LF, akI, LG, akJ, akK, akL, akM, akN int32
	var ip, LH, aj, qb, akO, LI, LJ, akP, qc, akQ, akR, akS, akT, akU, akV, akW int32
	var akX, LK, LL, LM, akY, qd, LN, akZ, LO, b3, LP, qe, qf, ak0, ak1, LQ int32
	var ak2, LR, LS, iq, qg, ak3, ak4, ak5, ir, LT, ak, qh, ak6, LU, LV, ak7 int32
	var qi, ak8, ak9, ala, alb, alc, ald, ale, alf, LW, LX, LY, LZ, d0, alg, alh int32
	var ali, is, L0, al, qj, alj, Ma, Mb, alk, qk, all, alm, aln, alo, alp, alq int32
	var alr, als, Mc, Md, Me, alt, Mf, Mg, Mh, alu, ql, it, Mi, alv, Mj, b4 int32
	var Mk, qm, alw, alx, Ml, aly, Mm, Mn, iu, qn, alz, qo, iv, Mo, alA, Mp int32
	var b5, Mq, qp, alB, alC, Mr, alD, Ms, Mt, iw, qq, Mu, B, qr, alE, alF int32
	var alG, ix, Mv, am, qs, alH, Mw, Mx, alI, qt, alJ, alK, alL, alM, alN, alO int32
	var alP, alQ, My, Mz, MA, MB, MC, d1, alR, alS, alT, iy, MD, an, qu, alU int32
	var ME, MF, alV, qv, alW, alX, alY, alZ, al0, al1, al2, al3, MG, MH, MI, al4 int32
	var MJ, MK, ML, al5, qw, iz, MM, al6, MN, b6, MO, qx, al7, al8, MP, al9 int32
	var MQ, MR, iA, qy, ama, qz, iB, MS, amb, MT, b7, MU, qA, amc, amd, MV int32
	var ame, MW, MX, iC, qB, MY, amf, MZ, amg, amh, ami, iD, M0, ao, qC, amj int32
	var M1, M2, amk, qD, aml, amm, amn, amo, amp, amq, amr, ams, M3, M4, M5, c int32
	var M6, amt, M7, amu, M8, amv, amw, amx, amy, amz, amA, amB, amC, amD, amE, amF int64
	var amG, amH, amI, amJ, amK, amL, amM, amN, amO, amP, amQ, amR, amS, amT, amU, amV int64
	var amW, amX, amY, amZ, am0, M9, am1, Na, am2, Nb, am3, am4, am5, am6, am7, am8 int64
	var am9, ana, anb, anc, and, ane, anf, ang, anh, ani, anj, ank, anl, anm, ann, ano int64
	var anp, anq, anr, ans, ant, anu, anv, anw, anx, anz, anA, anB, anC, anD, anE, anF int64
	var anG, anH, anI, anJ, anK, anL, anM, anN, anO, anP, anQ, anR, anS, anT, anU, anV int64
	var anW, anX, anY, anZ, an0, an1, an2, an3, an4, an5, an6, an7, an8, an9, aoa, aob int64
	var aoc, aod, aoe, aof, aog, aoh, aoi, aoj, aok, aol, aom, aon, aoo, aop, aoq, aor int64
	var aos, aot, aou, aov, aow, aox, aoy, aoz, aoA, aoB, aoC, aoD, aoE, aoF, aoG, aoH int64
	var aoI, aoJ, aoK, aoL, aoM, aoN, aoO, aoP, aoQ, aoR, aoS, aoT, aoU, aoV, aoW, aoX int64
	var aoY, aoZ, ao0, ao1, ao2, ao3, ao4, ao5, ao6, ao7, ao8, ao9, apa, apb, apc, apd int64
	var ape, apf, apg, aph, api, apj, apk, apl, apm, apn, apo, app, apq, apr, aps, apt int64
	var apu, apv, apw, apx, apy, apz, apA, apB, apC, apD, apE, apF, apG, apH, apI, apJ int64
	var apK, apL, apM, apN, apO, apP, apQ, apR, apS, apT, apU, apV, apW, apX, apY, apZ int64
	var ap0, ap1, ap2, ap3, ap4, ap5, ap6, ap7, ap8, ap9, aqa, aqb, aqc, aqd, aqe, aqf int64
	var aqg, aqh, aqi, aqj, aqk, aql, aqm, aqn, aqo, aqp, aqq, aqr, aqs, aqt, aqu, aqv int64
	var aqw, aqx, aqy, aqz, aqA, aqB, aqC, aqD, aqE, aqF, aqG, aqH, aqI, aqJ, aqK, aqL int64
	var aqM, aqN, aqO, aqP, aqQ, aqR, aqS, aqT, aqU, aqV, aqW, aqX, aqY, aqZ, aq0, aq1 int64
	var aq2, aq3, aq4, aq5, aq6, aq7, aq8, aq9, ara, arb, arc, ard, are, arf, arg, arh int64
	var ari, arj, ark, arl, arm, arn, aro, arp, arq, arr, ars, art, aru, arv, arw, arx int64
	var ary, arz, arA, arB, arC, arD, arE, arF, arG, arH, arI, arJ, arK, arL, arM, arN int64
	var arO, arP, arQ, arR, arS, arT, arU, arV, arW, arX, arY, arZ, ar0, ar1, ar2, ar3 int64
	var ar4, ar5, ar6, ar7, ar8, ar9, asa, asb, asc, asd, ase, asf, asg, ash, asi, asj int64
	var ask, asl, asm, asn, aso, asp, asq, asr, ass, ast, asu, asv, asw, asx, asy, asz int64
	var asA, asB, asC, asD, asE, asF, asG, asH, asI, asJ, asK, asL, asM, asN, asO, asP int64
	var asQ, asR, asS, asT, asU, asV, asW, asX, asY, asZ, as0, as1, as2, as3, as4, as5 int64
	var as6, as7, as8, as9, ata, atb, atc, atd, ate, atf, atg, ath, ati, atj, atk, atl int64
	var atm, atn, ato, atp, atq, atr, ats, att, atu, atv, atw, atx, aty, atz, atA, atB int64
	var atC, atD, atE, atF, atG, atH, atI, atJ, atK, atL, atM, atN, atO, atP, atQ, atR int64
	var atS, atT, atU, atV, atW, atX, atY, atZ, at0, at1, at2, at3, at4, at5, at6, at7 int64
	var at8, at9, aua, aub, auc, aud, aue, auf, aug, auh, aui, auj, auk, aul, aum, aun int64
	var auo, aup, auq, aur, aus, aut, auu, auv, auw, aux, auy, auz, auA, auB, auC, auD int64
	var auE, auF, auG, auH, auI, auJ, auK, auL, auM, auN, auO, auP, auQ, auR, auS, auT int64
	var auU, auV, auW, auX, auY, auZ, au0, au1, au2, au3, au4, au5, au6, au7, au8, au9 int64
	var ava, avb, avc, avd, ave, avf, avg, avh, avi, avj, avk, avl, avm, avn, avo, avp int64
	var avq, avr, avs, avt, avu, avv, avw, avx, avy, avz, avA, avB, avC, avD, avE, avF int64
	var avG, avH, avI, avJ, avK, avL, avM, avN, avO, avP, avQ, avR, avS, avT, avU, avV int64
	var avW, avX, avY, avZ, av0, av1, av2, av3, av4, av5, av6, av7, av8, av9, awa, awb int64
	var awc, awd, awe, awf, awg, awh, awi, awj, awk, awl, awm, awn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Rp, St, SD, SM, Vv, We, Xb, Xj, XZ, Yy, YX, Zf, ail, ai2, ajK
	Nc = m.G0
	b = Nc - 2352
	m.G0 = b
	qE = -1
	Nd = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch Nd + qE {
	case 0:
		goto dQ
	case 1:
		goto dR
	case 2:
		goto dS
	case 3:
		goto dT
	case 4:
		goto dU
	case 5:
		goto dV
	case 6:
		goto dW
	case 7:
		goto dX
	case 8:
		goto dY
	case 9:
		goto dZ
	case 10:
		goto d0
	case 11:
		goto d1
	case 12:
		goto d2
	case 13:
		goto d3
	case 14:
		goto d4
	case 15:
		goto d5
	case 16:
		goto d6
	case 17:
		goto d7
	case 18:
		goto d8
	case 19:
		goto d9
	case 20:
		goto ea
	case 21:
		goto eb
	default:
	case 24:
		goto ec
	case 25:
		goto ed
	case 26:
		goto ee
	case 27:
		goto ef
	}
d:
	c = 0
a:
	m.G0 = b + 2352
	return c
w:
	amg = Fn4477(m)
	a = m.M
	amh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if amh != 1 {
		ao = 0
		goto aq
	}
	ami = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	iD = *(*int32)(unsafe.Add(a, uint32(ami+28)))
	M0 = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < M0 {
		ao = iD
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(iD))) = M0 + 1
	ao = iD
aq:
	qC = l0 + 48
	amj = *(*int32)(unsafe.Add(a, uint32(qC)))
	Fn4239(m, amj)
	a = m.M
	M1 = l0 + 52
	M2 = *(*int32)(unsafe.Add(a, uint32(M1)))
	amk = *(*int32)(unsafe.Add(a, uint32(M2+8)))
	qD = amk + -1
	if qD < 0 {
		goto eg
	}
	aml = *(*int32)(unsafe.Add(a, uint32(M2+12)))
	amm = *(*int32)(unsafe.Add(a, uint32(aml+qD<<2)))
	amn = Fn928(m, amm, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qC))) = amn
	amo = *(*int32)(unsafe.Add(a, uint32(M1)))
	amp = Fn515(m, amo, qD)
	a = m.M
	if -1 < amp {
		goto eh
	}
	Fn4471(m, 16867495, 0)
	a = m.M
eh:
	if ao == 0 {
		goto x
	}
	amq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	amr = *(*int32)(unsafe.Add(a, uint32(amq+28)))
	ams = Fn5008(m, amr, ao)
	a = m.M
	if -1 < ams {
		goto X
	}
	Fn4471(m, 16912141, 0)
	a = m.M
X:
	M4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < M4 {
		goto x
	}
	M5 = M4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = M5
	if M5 != 0 {
		goto x
	}
	Fn2323(m, ao)
	a = m.M
x:
	Fn4456(m, amg)
	a = m.M
	c = -1
	goto a
ar:
	akh = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = akh
	aki = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = aki
	akj = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = akj
	akk = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = akk
	Lf = 4
	akl = *(*int32)(unsafe.Add(a, uint32(l1+Lf)))
	akm = *(*int32)(unsafe.Add(a, uint32(akl+Lf)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 19674576
	Lg = -1
	p2 = 1
	akn = m.G0
	dY = akn - 16
	m.G0 = dY
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = b + 336
	ako = 0
	il = *(*int32)(unsafe.Add(a, _consts[3]))
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[4])))
	if im == ako {
		goto ei
	}
	akp = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[4]))) = akp
	akq = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[5]))) = akq + -1
	Fn2386(m, im)
	a = m.M
	b0 = im
ej:
	*(*int32)(unsafe.Add(a, uint32(b0+12))) = -1
	Li = p2
	p3 = b0 + 16
	Lj = 0
ek:
	Lk = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = Lk + 4
	Ll = 1
	in = *(*int32)(unsafe.Add(a, uint32(Lk)))
	if Lj&Ll != 0 {
		p4 = Ll
		goto el
	}
	akr = *(*int32)(unsafe.Add(a, uint32(in+4)))
	aks = int32(*(*uint8)(unsafe.Add(a, uint32(akr+85))))
	p4 = int32(uint32(aks&64) >> 6)
el:
	Lm = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < Lm {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = Lm + 1
em:
	*(*int32)(unsafe.Add(a, uint32(p3))) = in
	Ln = Li + -1
	if Ln != 0 {
		Li = Ln
		p3 = p3 + 4
		Lj = p4
		goto ek
	}
	if p4 == 0 {
		b1 = b0
		goto as
	}
	Lo = *(*int32)(unsafe.Add(a, _consts[3]))
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo+3836)))
	Lq = Lp + 4
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	p5 = b0 + -8
	*(*int32)(unsafe.Add(a, uint32(Lr))) = p5
	Ls = b0 + -4
	akt = *(*int32)(unsafe.Add(a, uint32(Ls)))
	*(*int32)(unsafe.Add(a, uint32(Ls))) = Lr | akt&3
	Lt = Lo + 3824
	aku = *(*int32)(unsafe.Add(a, uint32(Lt)))
	*(*int32)(unsafe.Add(a, uint32(Lt))) = aku + 1
	*(*int32)(unsafe.Add(a, uint32(p5))) = Lp
	*(*int32)(unsafe.Add(a, uint32(Lq))) = p5
	b1 = b0
as:
	m.G0 = dY + 16
	if b1 == 0 {
		B = Lg
		goto g
	}
	akv = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	dZ = Fn4236(m, akv, b1, 1)
	a = m.M
	if dZ != 0 {
		goto en
	}
	p6 = -1
eo:
	if p6 < 0 {
		LC = p2
		goto ep
	}
	akz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p7 = *(*int32)(unsafe.Add(a, uint32(akz+28)))
	avM = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = avM
	avN = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = avN
	Lw = b + 320
	akA = m.G0
	Lx = 16
	b2 = akA - Lx
	m.G0 = b2
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 429496729644
	Ly = p7 + 8
	avO = *(*int64)(unsafe.Add(a, uint32(Ly)))
	*(*int64)(unsafe.Add(a, uint32(b2))) = avO
	p8 = -1
	p9 = p7 + Lx
	akB = *(*int32)(unsafe.Add(a, uint32(p9)))
	akC = Fn4148(m, b2, akB+1)
	a = m.M
	if akC == p8 {
		qa = p8
		goto at
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(Ly))) = Lz
	akD = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	*(*int32)(unsafe.Add(a, uint32(p7+12))) = akD
	LA = *(*int32)(unsafe.Add(a, uint32(p9)))
	LB = LA + 1
	*(*int32)(unsafe.Add(a, uint32(p9))) = LB
	if LB == 0 {
		qa = p8
		goto at
	}
	io = Lz + LA*44
	*(*int32)(unsafe.Add(a, uint32(io))) = 81
	*(*int32)(unsafe.Add(a, uint32(io+4))) = p6
	avP = *(*int64)(unsafe.Add(a, uint32(Lw)))
	*(*int64)(unsafe.Add(a, uint32(io+8))) = avP
	avQ = *(*int64)(unsafe.Add(a, uint32(Lw)+8))
	*(*int64)(unsafe.Add(a, uint32(io+16))) = avQ
	qa = 0
at:
	m.G0 = b2 + 16
	LC = base.B2i32(qa == -1)
ep:
	LD = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < LD {
		goto au
	}
	LE = LD + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = LE
	if LE != 0 {
		goto au
	}
	Fn2323(m, b1)
	a = m.M
au:
	if LC != 0 {
		B = Lg
		goto g
	}
	akE = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2312)) = akE
	akF = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2316)) = akF
	akG = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = akG
	akH = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2308)) = akH
	avR = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = avR
	avS = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = avS
	LF = -1
	akI = Fn4180(m, l0, b+304, l1, akm)
	a = m.M
	if akI == LF {
		B = LF
		goto g
	}
	LG = -1
	akJ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	akK = Fn4150(m, l0, akJ)
	a = m.M
	if LG < akK {
		goto eq
	}
	akL = Fn4477(m)
	a = m.M
	akM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if akM != 1 {
		aj = 0
		goto av
	}
	akN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ip = *(*int32)(unsafe.Add(a, uint32(akN+28)))
	LH = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < LH {
		aj = ip
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = LH + 1
	aj = ip
av:
	qb = l0 + 48
	akO = *(*int32)(unsafe.Add(a, uint32(qb)))
	Fn4239(m, akO)
	a = m.M
	LI = l0 + 52
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)))
	akP = *(*int32)(unsafe.Add(a, uint32(LJ+8)))
	qc = akP + -1
	if qc < 0 {
		goto er
	}
	akQ = *(*int32)(unsafe.Add(a, uint32(LJ+12)))
	akR = *(*int32)(unsafe.Add(a, uint32(akQ+qc<<2)))
	akS = Fn928(m, akR, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qb))) = akS
	akT = *(*int32)(unsafe.Add(a, uint32(LI)))
	akU = Fn515(m, akT, qc)
	a = m.M
	if -1 < akU {
		goto es
	}
	Fn4471(m, 16867495, 0)
	a = m.M
es:
	if aj == 0 {
		goto y
	}
	akV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	akW = *(*int32)(unsafe.Add(a, uint32(akV+28)))
	akX = Fn5008(m, akW, aj)
	a = m.M
	if -1 < akX {
		goto aw
	}
	Fn4471(m, 16912141, 0)
	a = m.M
aw:
	LL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < LL {
		goto y
	}
	LM = LL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = LM
	if LM != 0 {
		goto y
	}
	Fn2323(m, aj)
	a = m.M
y:
	Fn4456(m, akL)
	a = m.M
	B = LG
g:
	if Ld == 0 {
		goto et
	}
	qr = -1
	if qr < B {
		goto eu
	}
	alE = Fn4477(m)
	a = m.M
	alF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if alF != 1 {
		am = 0
		goto ax
	}
	alG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ix = *(*int32)(unsafe.Add(a, uint32(alG+28)))
	Mv = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < Mv {
		am = ix
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = Mv + 1
	am = ix
ax:
	qs = l0 + 48
	alH = *(*int32)(unsafe.Add(a, uint32(qs)))
	Fn4239(m, alH)
	a = m.M
	Mw = l0 + 52
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)))
	alI = *(*int32)(unsafe.Add(a, uint32(Mx+8)))
	qt = alI + -1
	if qt < 0 {
		goto ev
	}
	alJ = *(*int32)(unsafe.Add(a, uint32(Mx+12)))
	alK = *(*int32)(unsafe.Add(a, uint32(alJ+qt<<2)))
	alL = Fn928(m, alK, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qs))) = alL
	alM = *(*int32)(unsafe.Add(a, uint32(Mw)))
	alN = Fn515(m, alM, qt)
	a = m.M
	if -1 < alN {
		goto ew
	}
	Fn4471(m, 16867495, 0)
	a = m.M
ew:
	if am == 0 {
		goto z
	}
	alO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	alP = *(*int32)(unsafe.Add(a, uint32(alO+28)))
	alQ = Fn5008(m, alP, am)
	a = m.M
	if -1 < alQ {
		goto ay
	}
	Fn4471(m, 16912141, 0)
	a = m.M
ay:
	Mz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Mz {
		goto z
	}
	MA = Mz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = MA
	if MA != 0 {
		goto z
	}
	Fn2323(m, am)
	a = m.M
z:
	Fn4456(m, alE)
	a = m.M
	c = qr
	goto a
az:
	ajZ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	dV = Fn4236(m, ajZ, pT, 1)
	a = m.M
	if dV != 0 {
		goto ex
	}
	pU = -1
ey:
	if 0 <= pU {
		goto ez
	}
	c = -1
	goto a
eA:
	ajL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	pN = *(*int32)(unsafe.Add(a, uint32(ajL+28)))
	ajM = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ajN = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	ajO = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ajP = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = ajP
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = ajO
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = ajN
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = ajM
	avs = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = avs
	avt = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = avt
	id = -1
	KJ = b + 1672
	ajQ = m.G0
	KK = 16
	bW = ajQ - KK
	m.G0 = bW
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = 429496729644
	KL = pN + 8
	avu = *(*int64)(unsafe.Add(a, uint32(KL)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = avu
	pO = pN + KK
	ajR = *(*int32)(unsafe.Add(a, uint32(pO)))
	ajS = Fn4148(m, bW, ajR+1)
	a = m.M
	if ajS == id {
		pP = id
		goto aA
	}
	KM = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(KL))) = KM
	ajT = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(pN+12))) = ajT
	KN = *(*int32)(unsafe.Add(a, uint32(pO)))
	KO = KN + 1
	*(*int32)(unsafe.Add(a, uint32(pO))) = KO
	if KO == 0 {
		pP = id
		goto aA
	}
	ie = KM + KN*44
	*(*int32)(unsafe.Add(a, uint32(ie))) = 51
	*(*int32)(unsafe.Add(a, uint32(ie+4))) = 2
	avv = *(*int64)(unsafe.Add(a, uint32(KJ)))
	*(*int64)(unsafe.Add(a, uint32(ie+8))) = avv
	avw = *(*int64)(unsafe.Add(a, uint32(KJ)+8))
	*(*int64)(unsafe.Add(a, uint32(ie+16))) = avw
	pP = 0
aA:
	m.G0 = bW + 16
	if pP == -1 {
		c = id
		goto a
	}
	ajU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	pQ = *(*int32)(unsafe.Add(a, uint32(ajU+28)))
	KP = 0
	avx = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = avx
	avy = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = avy
	ig = -1
	KQ = b + 1656
	ajV = m.G0
	KR = 16
	bX = ajV - KR
	m.G0 = bX
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 429496729644
	KS = pQ + 8
	avz = *(*int64)(unsafe.Add(a, uint32(KS)))
	*(*int64)(unsafe.Add(a, uint32(bX))) = avz
	pR = pQ + KR
	ajW = *(*int32)(unsafe.Add(a, uint32(pR)))
	ajX = Fn4148(m, bX, ajW+1)
	a = m.M
	if ajX == ig {
		pS = ig
		goto aB
	}
	KT = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(KS))) = KT
	ajY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	*(*int32)(unsafe.Add(a, uint32(pQ+12))) = ajY
	KU = *(*int32)(unsafe.Add(a, uint32(pR)))
	KV = KU + 1
	*(*int32)(unsafe.Add(a, uint32(pR))) = KV
	if KV == 0 {
		pS = ig
		goto aB
	}
	ih = KT + KU*44
	*(*int32)(unsafe.Add(a, uint32(ih))) = 29
	*(*int32)(unsafe.Add(a, uint32(ih+4))) = KP
	avA = *(*int64)(unsafe.Add(a, uint32(KQ)))
	*(*int64)(unsafe.Add(a, uint32(ih+8))) = avA
	avB = *(*int64)(unsafe.Add(a, uint32(KQ)+8))
	*(*int64)(unsafe.Add(a, uint32(ih+16))) = avB
	pS = 0
aB:
	m.G0 = bX + 16
	if pS == -1 {
		goto eB
	}
	KW = KP
eC:
	c = KW
	goto a
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = vO
	ajJ = *(*int32)(unsafe.Add(a, _consts[6]))
	ajK = Fn4454(m, ajJ, 16790127, b+912)
	a = m.M
	c = -1
	goto a
ed:
	ajA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	pK = *(*int32)(unsafe.Add(a, uint32(ajA+28)))
	ajB = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ajC = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	ajD = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ajE = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = ajE
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = ajD
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = ajC
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = ajB
	avn = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = avn
	avo = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = avo
	ib = -1
	KD = b + 2120
	ajF = m.G0
	KE = 16
	bV = ajF - KE
	m.G0 = bV
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = 429496729644
	KF = pK + 8
	avp = *(*int64)(unsafe.Add(a, uint32(KF)))
	*(*int64)(unsafe.Add(a, uint32(bV))) = avp
	pL = pK + KE
	ajG = *(*int32)(unsafe.Add(a, uint32(pL)))
	ajH = Fn4148(m, bV, ajG+1)
	a = m.M
	if ajH == ib {
		pM = ib
		goto aC
	}
	KG = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(KF))) = KG
	ajI = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	*(*int32)(unsafe.Add(a, uint32(pK+12))) = ajI
	KH = *(*int32)(unsafe.Add(a, uint32(pL)))
	KI = KH + 1
	*(*int32)(unsafe.Add(a, uint32(pL))) = KI
	if KI == 0 {
		pM = ib
		goto aC
	}
	ic = KG + KH*44
	*(*int32)(unsafe.Add(a, uint32(ic))) = 25
	*(*int32)(unsafe.Add(a, uint32(ic+4))) = 0
	avq = *(*int64)(unsafe.Add(a, uint32(KD)))
	*(*int64)(unsafe.Add(a, uint32(ic+8))) = avq
	avr = *(*int64)(unsafe.Add(a, uint32(KD)+8))
	*(*int64)(unsafe.Add(a, uint32(ic+16))) = avr
	pM = 0
aC:
	m.G0 = bV + 16
	if pM == -1 {
		c = ib
		goto a
	}
	goto d
d0:
	ahL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	IY = ahL + 44
	ahM = *(*int32)(unsafe.Add(a, uint32(IY)))
	*(*int32)(unsafe.Add(a, uint32(IY))) = ahM + 1
	ahN = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2336)) = ahN
	ahO = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = ahO
	ahP = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = ahP
	ahQ = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = ahQ
	ahR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ahS = *(*int32)(unsafe.Add(a, uint32(ahR+28)))
	IZ = ahS + 20
	ahT = *(*int32)(unsafe.Add(a, uint32(IZ)))
	cB = ahT + 1
	*(*int32)(unsafe.Add(a, uint32(IZ))) = cB
	if cB == -1 {
		f = -1
		goto b
	}
	ahU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ahV = *(*int32)(unsafe.Add(a, uint32(ahU+28)))
	I0 = ahV + 20
	ahW = *(*int32)(unsafe.Add(a, uint32(I0)))
	dQ = ahW + 1
	*(*int32)(unsafe.Add(a, uint32(I0))) = dQ
	if dQ == -1 {
		f = -1
		goto b
	}
	ahX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ahY = *(*int32)(unsafe.Add(a, uint32(ahX+28)))
	I1 = ahY + 20
	ahZ = *(*int32)(unsafe.Add(a, uint32(I1)))
	dR = ahZ + 1
	*(*int32)(unsafe.Add(a, uint32(I1))) = dR
	if dR == -1 {
		f = -1
		goto b
	}
	ah0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ah1 = *(*int32)(unsafe.Add(a, uint32(ah0+28)))
	I2 = ah1 + 20
	ah2 = *(*int32)(unsafe.Add(a, uint32(I2)))
	dS = ah2 + 1
	*(*int32)(unsafe.Add(a, uint32(I2))) = dS
	if dS == -1 {
		f = -1
		goto b
	}
	I3 = -1
	I4 = l1 + 8
	ah3 = *(*int32)(unsafe.Add(a, uint32(I4)))
	ah4 = Fn4150(m, l0, ah3)
	a = m.M
	if ah4 == I3 {
		f = I3
		goto b
	}
	ah5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	pb = *(*int32)(unsafe.Add(a, uint32(ah5+28)))
	hI = *(*int32)(unsafe.Add(a, uint32(I4)))
	ah6 = *(*int32)(unsafe.Add(a, uint32(hI+24)))
	ah7 = *(*int32)(unsafe.Add(a, uint32(hI+32)))
	ah8 = *(*int32)(unsafe.Add(a, uint32(hI+20)))
	ah9 = *(*int32)(unsafe.Add(a, uint32(hI+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = ah9
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = ah8
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = ah7
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = ah6
	aux = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aux
	auy = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = auy
	hJ = -1
	I5 = b + 2040
	aia = m.G0
	I6 = 16
	bN = aia - I6
	m.G0 = bN
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 429496729644
	I7 = pb + 8
	auz = *(*int64)(unsafe.Add(a, uint32(I7)))
	*(*int64)(unsafe.Add(a, uint32(bN))) = auz
	pc = pb + I6
	aib = *(*int32)(unsafe.Add(a, uint32(pc)))
	aic = Fn4148(m, bN, aib+1)
	a = m.M
	if aic == hJ {
		pd = hJ
		goto aD
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(I7))) = I8
	aid = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	*(*int32)(unsafe.Add(a, uint32(pb+12))) = aid
	I9 = *(*int32)(unsafe.Add(a, uint32(pc)))
	Ja = I9 + 1
	*(*int32)(unsafe.Add(a, uint32(pc))) = Ja
	if Ja == 0 {
		pd = hJ
		goto aD
	}
	hK = I8 + I9*44
	*(*int32)(unsafe.Add(a, uint32(hK))) = 14
	*(*int32)(unsafe.Add(a, uint32(hK+4))) = 0
	auA = *(*int64)(unsafe.Add(a, uint32(I5)))
	*(*int64)(unsafe.Add(a, uint32(hK+8))) = auA
	auB = *(*int64)(unsafe.Add(a, uint32(I5)+8))
	*(*int64)(unsafe.Add(a, uint32(hK+16))) = auB
	pd = 0
aD:
	m.G0 = bN + 16
	if pd == -1 {
		f = hJ
		goto b
	}
	aie = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hL = *(*int32)(unsafe.Add(a, uint32(aie+28)))
	aif = m.G0
	af = aif - 16
	m.G0 = af
	Jb = hL + 28
	hM = *(*int32)(unsafe.Add(a, uint32(Jb)))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = hM
	Jc = hL + 24
	aig = *(*int32)(unsafe.Add(a, uint32(Jc)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aig
	Jd = -1
	aih = Fn4148(m, af, cB)
	a = m.M
	if aih == Jd {
		Jh = Jd
		goto eE
	}
	pe = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(Jc))) = pe
	Je = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(Jb))) = Je
	if Je <= hM {
		goto eF
	}
	Jf = hM
	pf = pe + hM<<2
eG:
	*(*int32)(unsafe.Add(a, uint32(pf))) = -111
	Jg = Jf + 1
	aii = *(*int32)(unsafe.Add(a, uint32(hL+28)))
	if Jg < aii {
		Jf = Jg
		pf = pf + 4
		goto eG
	}
eF:
	aij = *(*int32)(unsafe.Add(a, uint32(hL+16)))
	*(*int32)(unsafe.Add(a, uint32(pe+cB<<2))) = aij
	Jh = 0
eE:
	m.G0 = af + 16
	if Jh == -1 {
		f = -1
		goto b
	}
	auC = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = auC
	auD = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = auD
	hN = b + 2024
	aik = m.G0
	dT = aik - 16
	m.G0 = dT
	Ji = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Jj = Ji + 36
	pg = *(*int32)(unsafe.Add(a, uint32(Jj)))
	if pg < 21 {
		goto eH
	}
	auE = *(*int64)(unsafe.Add(a, uint32(hN)+8))
	*(*int64)(unsafe.Add(a, uint32(dT)+8)) = auE
	auF = *(*int64)(unsafe.Add(a, uint32(hN)))
	*(*int64)(unsafe.Add(a, uint32(dT))) = auF
	ail = Fn4243(m, l0, dT, 16813400, 0)
	a = m.M
	Jk = -1
eI:
	m.G0 = dT + 16
	if Jk == -1 {
		f = -1
		goto b
	}
	aim = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ph = *(*int32)(unsafe.Add(a, uint32(aim+28)))
	auI = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = auI
	auJ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = auJ
	hO = -1
	Jl = b + 2008
	ain = m.G0
	Jm = 16
	bO = ain - Jm
	m.G0 = bO
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 429496729644
	Jn = ph + 8
	auK = *(*int64)(unsafe.Add(a, uint32(Jn)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = auK
	pi = ph + Jm
	aio = *(*int32)(unsafe.Add(a, uint32(pi)))
	aip = Fn4148(m, bO, aio+1)
	a = m.M
	if aip == hO {
		pj = hO
		goto aE
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(Jn))) = Jo
	aiq = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	*(*int32)(unsafe.Add(a, uint32(ph+12))) = aiq
	Jp = *(*int32)(unsafe.Add(a, uint32(pi)))
	Jq = Jp + 1
	*(*int32)(unsafe.Add(a, uint32(pi))) = Jq
	if Jq == 0 {
		pj = hO
		goto aE
	}
	hP = Jo + Jp*44
	*(*int32)(unsafe.Add(a, uint32(hP))) = 264
	*(*int32)(unsafe.Add(a, uint32(hP+4))) = dR
	auL = *(*int64)(unsafe.Add(a, uint32(Jl)))
	*(*int64)(unsafe.Add(a, uint32(hP+8))) = auL
	auM = *(*int64)(unsafe.Add(a, uint32(Jl)+8))
	*(*int64)(unsafe.Add(a, uint32(hP+16))) = auM
	pj = 0
aE:
	m.G0 = bO + 16
	if pj == -1 {
		f = hO
		goto b
	}
	air = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	pk = *(*int32)(unsafe.Add(a, uint32(air+28)))
	auN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = auN
	auO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = auO
	hQ = -1
	Jr = b + 1992
	ais = m.G0
	Js = 16
	bP = ais - Js
	m.G0 = bP
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 429496729644
	Jt = pk + 8
	auP = *(*int64)(unsafe.Add(a, uint32(Jt)))
	*(*int64)(unsafe.Add(a, uint32(bP))) = auP
	pl = pk + Js
	ait = *(*int32)(unsafe.Add(a, uint32(pl)))
	aiu = Fn4148(m, bP, ait+1)
	a = m.M
	if aiu == hQ {
		pm = hQ
		goto aF
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(Jt))) = Ju
	aiv = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	*(*int32)(unsafe.Add(a, uint32(pk+12))) = aiv
	Jv = *(*int32)(unsafe.Add(a, uint32(pl)))
	Jw = Jv + 1
	*(*int32)(unsafe.Add(a, uint32(pl))) = Jw
	if Jw == 0 {
		pm = hQ
		goto aF
	}
	hR = Ju + Jv*44
	*(*int32)(unsafe.Add(a, uint32(hR))) = 15
	*(*int32)(unsafe.Add(a, uint32(hR+4))) = 0
	auQ = *(*int64)(unsafe.Add(a, uint32(Jr)))
	*(*int64)(unsafe.Add(a, uint32(hR+8))) = auQ
	auR = *(*int64)(unsafe.Add(a, uint32(Jr)+8))
	*(*int64)(unsafe.Add(a, uint32(hR+16))) = auR
	pm = 0
aF:
	m.G0 = bP + 16
	if pm == -1 {
		f = hQ
		goto b
	}
	aiw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	pn = *(*int32)(unsafe.Add(a, uint32(aiw+28)))
	auS = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = auS
	auT = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = auT
	hS = -1
	Jx = b + 1976
	aix = m.G0
	Jy = 16
	bQ = aix - Jy
	m.G0 = bQ
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = 429496729644
	Jz = pn + 8
	auU = *(*int64)(unsafe.Add(a, uint32(Jz)))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = auU
	po = pn + Jy
	aiy = *(*int32)(unsafe.Add(a, uint32(po)))
	aiz = Fn4148(m, bQ, aiy+1)
	a = m.M
	if aiz == hS {
		pp = hS
		goto aG
	}
	JA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(Jz))) = JA
	aiA = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	*(*int32)(unsafe.Add(a, uint32(pn+12))) = aiA
	JB = *(*int32)(unsafe.Add(a, uint32(po)))
	JC = JB + 1
	*(*int32)(unsafe.Add(a, uint32(po))) = JC
	if JC == 0 {
		pp = hS
		goto aG
	}
	hT = JA + JB*44
	*(*int32)(unsafe.Add(a, uint32(hT))) = 31
	*(*int32)(unsafe.Add(a, uint32(hT+4))) = 0
	auV = *(*int64)(unsafe.Add(a, uint32(Jx)))
	*(*int64)(unsafe.Add(a, uint32(hT+8))) = auV
	auW = *(*int64)(unsafe.Add(a, uint32(Jx)+8))
	*(*int64)(unsafe.Add(a, uint32(hT+16))) = auW
	pp = 0
aG:
	m.G0 = bQ + 16
	if pp == -1 {
		f = hS
		goto b
	}
	auX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = auX
	auY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = auY
	JD = b + 1960
	aiB = m.G0
	dU = aiB - 16
	m.G0 = dU
	JE = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= JE {
		goto eJ
	}
	JH = -1
eK:
	m.G0 = dU + 16
	if JH == -1 {
		f = -1
		goto b
	}
	aiE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hU = *(*int32)(unsafe.Add(a, uint32(aiE+28)))
	aiF = m.G0
	ag = aiF - 16
	m.G0 = ag
	JI = hU + 28
	hV = *(*int32)(unsafe.Add(a, uint32(JI)))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = hV
	JJ = hU + 24
	aiG = *(*int32)(unsafe.Add(a, uint32(JJ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aiG
	JK = -1
	aiH = Fn4148(m, ag, dQ)
	a = m.M
	if aiH == JK {
		JO = JK
		goto eL
	}
	pq = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(JJ))) = pq
	JL = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(JI))) = JL
	if JL <= hV {
		goto eM
	}
	JM = hV
	pr = pq + hV<<2
eN:
	*(*int32)(unsafe.Add(a, uint32(pr))) = -111
	JN = JM + 1
	aiI = *(*int32)(unsafe.Add(a, uint32(hU+28)))
	if JN < aiI {
		JM = JN
		pr = pr + 4
		goto eN
	}
eM:
	aiJ = *(*int32)(unsafe.Add(a, uint32(hU+16)))
	*(*int32)(unsafe.Add(a, uint32(pq+dQ<<2))) = aiJ
	JO = 0
eL:
	m.G0 = ag + 16
	if JO == -1 {
		f = -1
		goto b
	}
	au1 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = au1
	au2 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = au2
	JP = -1
	aiK = Fn4161(m, l0, b+1944, 1)
	a = m.M
	if aiK == JP {
		f = JP
		goto b
	}
	aiL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ps = *(*int32)(unsafe.Add(a, uint32(aiL+28)))
	au3 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = au3
	au4 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = au4
	hW = -1
	JQ = b + 1928
	aiM = m.G0
	JR = 16
	bR = aiM - JR
	m.G0 = bR
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 429496729644
	JS = ps + 8
	au5 = *(*int64)(unsafe.Add(a, uint32(JS)))
	*(*int64)(unsafe.Add(a, uint32(bR))) = au5
	pt = ps + JR
	aiN = *(*int32)(unsafe.Add(a, uint32(pt)))
	aiO = Fn4148(m, bR, aiN+1)
	a = m.M
	if aiO == hW {
		pu = hW
		goto aH
	}
	JT = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(JS))) = JT
	aiP = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	*(*int32)(unsafe.Add(a, uint32(ps+12))) = aiP
	JU = *(*int32)(unsafe.Add(a, uint32(pt)))
	JV = JU + 1
	*(*int32)(unsafe.Add(a, uint32(pt))) = JV
	if JV == 0 {
		pu = hW
		goto aH
	}
	hX = JT + JU*44
	*(*int32)(unsafe.Add(a, uint32(hX))) = 262
	*(*int32)(unsafe.Add(a, uint32(hX+4))) = 0
	au6 = *(*int64)(unsafe.Add(a, uint32(JQ)))
	*(*int64)(unsafe.Add(a, uint32(hX+8))) = au6
	au7 = *(*int64)(unsafe.Add(a, uint32(JQ)+8))
	*(*int64)(unsafe.Add(a, uint32(hX+16))) = au7
	pu = 0
aH:
	m.G0 = bR + 16
	if pu == -1 {
		f = hW
		goto b
	}
	aiQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	pv = *(*int32)(unsafe.Add(a, uint32(aiQ+28)))
	au8 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = au8
	au9 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = au9
	hY = -1
	JW = b + 1912
	aiR = m.G0
	JX = 16
	bS = aiR - JX
	m.G0 = bS
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 429496729644
	JY = pv + 8
	ava = *(*int64)(unsafe.Add(a, uint32(JY)))
	*(*int64)(unsafe.Add(a, uint32(bS))) = ava
	pw = pv + JX
	aiS = *(*int32)(unsafe.Add(a, uint32(pw)))
	aiT = Fn4148(m, bS, aiS+1)
	a = m.M
	if aiT == hY {
		px = hY
		goto aI
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(JY))) = JZ
	aiU = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	*(*int32)(unsafe.Add(a, uint32(pv+12))) = aiU
	J0 = *(*int32)(unsafe.Add(a, uint32(pw)))
	J1 = J0 + 1
	*(*int32)(unsafe.Add(a, uint32(pw))) = J1
	if J1 == 0 {
		px = hY
		goto aI
	}
	hZ = JZ + J0*44
	*(*int32)(unsafe.Add(a, uint32(hZ))) = 26
	*(*int32)(unsafe.Add(a, uint32(hZ+4))) = 0
	avb = *(*int64)(unsafe.Add(a, uint32(JW)))
	*(*int64)(unsafe.Add(a, uint32(hZ+8))) = avb
	avc = *(*int64)(unsafe.Add(a, uint32(JW)+8))
	*(*int64)(unsafe.Add(a, uint32(hZ+16))) = avc
	px = 0
aI:
	m.G0 = bS + 16
	if px == -1 {
		f = hY
		goto b
	}
	J2 = -1
	aiV = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aiW = Fn4150(m, l0, aiV)
	a = m.M
	if aiW == J2 {
		f = J2
		goto b
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if h0 == 0 {
		goto aJ
	}
	aiX = *(*int32)(unsafe.Add(a, uint32(h0)))
	if aiX < 1 {
		goto aJ
	}
	py = h0 + 8
	J3 = 0
eO:
	J4 = -1
	aiY = *(*int32)(unsafe.Add(a, uint32(py)))
	aiZ = Fn4179(m, l0, aiY)
	a = m.M
	if aiZ == J4 {
		f = J4
		goto b
	}
	J5 = J3 + 1
	ai0 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if J5 < ai0 {
		py = py + 4
		J3 = J5
		goto eO
	}
aJ:
	ai1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	pz = *(*int32)(unsafe.Add(a, uint32(ai1+28)))
	ai2 = 0
	avd = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = avd
	ave = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ave
	h1 = -1
	J6 = b + 1896
	ai3 = m.G0
	J7 = 16
	bT = ai3 - J7
	m.G0 = bT
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 429496729644
	J8 = pz + 8
	avf = *(*int64)(unsafe.Add(a, uint32(J8)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = avf
	pA = pz + J7
	ai4 = *(*int32)(unsafe.Add(a, uint32(pA)))
	ai5 = Fn4148(m, bT, ai4+1)
	a = m.M
	if ai5 == h1 {
		pB = h1
		goto aK
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(J8))) = J9
	ai6 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	*(*int32)(unsafe.Add(a, uint32(pz+12))) = ai6
	Ka = *(*int32)(unsafe.Add(a, uint32(pA)))
	Kb = Ka + 1
	*(*int32)(unsafe.Add(a, uint32(pA))) = Kb
	if Kb == 0 {
		pB = h1
		goto aK
	}
	h2 = J9 + Ka*44
	*(*int32)(unsafe.Add(a, uint32(h2))) = 257
	*(*int32)(unsafe.Add(a, uint32(h2+4))) = cB
	avg = *(*int64)(unsafe.Add(a, uint32(J6)))
	*(*int64)(unsafe.Add(a, uint32(h2+8))) = avg
	avh = *(*int64)(unsafe.Add(a, uint32(J6)+8))
	*(*int64)(unsafe.Add(a, uint32(h2+16))) = avh
	pB = 0
aK:
	m.G0 = bT + 16
	if pB == -1 {
		f = h1
		goto b
	}
	ai7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Kc = ai7 + 36
	ai8 = *(*int32)(unsafe.Add(a, uint32(Kc)))
	*(*int32)(unsafe.Add(a, uint32(Kc))) = ai8 + -1
	ai9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h3 = *(*int32)(unsafe.Add(a, uint32(ai9+28)))
	aja = m.G0
	ah = aja - 16
	m.G0 = ah
	Kd = h3 + 28
	h4 = *(*int32)(unsafe.Add(a, uint32(Kd)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = h4
	Ke = h3 + 24
	ajb = *(*int32)(unsafe.Add(a, uint32(Ke)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ajb
	Kf = -1
	ajc = Fn4148(m, ah, dR)
	a = m.M
	if ajc == Kf {
		Kj = Kf
		goto eP
	}
	pC = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(Ke))) = pC
	Kg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(Kd))) = Kg
	if Kg <= h4 {
		goto eQ
	}
	Kh = h4
	pD = pC + h4<<2
eR:
	*(*int32)(unsafe.Add(a, uint32(pD))) = -111
	Ki = Kh + 1
	ajd = *(*int32)(unsafe.Add(a, uint32(h3+28)))
	if Ki < ajd {
		Kh = Ki
		pD = pD + 4
		goto eR
	}
eQ:
	aje = *(*int32)(unsafe.Add(a, uint32(h3+16)))
	*(*int32)(unsafe.Add(a, uint32(pC+dR<<2))) = aje
	Kj = 0
eP:
	m.G0 = ah + 16
	if Kj == -1 {
		f = -1
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ajf = *(*int32)(unsafe.Add(a, uint32(h5+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = ajf
	ajg = *(*int32)(unsafe.Add(a, uint32(h5+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = ajg
	Kk = 28
	ajh = *(*int32)(unsafe.Add(a, uint32(h5+Kk)))
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = ajh
	aji = *(*int32)(unsafe.Add(a, uint32(h5+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+2336)) = aji
	ajj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	pE = *(*int32)(unsafe.Add(a, uint32(ajj+Kk)))
	avi = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = avi
	avj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = avj
	h6 = -1
	Kl = b + 1880
	ajk = m.G0
	Km = 16
	bU = ajk - Km
	m.G0 = bU
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 429496729644
	Kn = pE + 8
	avk = *(*int64)(unsafe.Add(a, uint32(Kn)))
	*(*int64)(unsafe.Add(a, uint32(bU))) = avk
	pF = pE + Km
	ajl = *(*int32)(unsafe.Add(a, uint32(pF)))
	ajm = Fn4148(m, bU, ajl+1)
	a = m.M
	if ajm == h6 {
		pG = h6
		goto aL
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(Kn))) = Ko
	ajn = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	*(*int32)(unsafe.Add(a, uint32(pE+12))) = ajn
	Kp = *(*int32)(unsafe.Add(a, uint32(pF)))
	Kq = Kp + 1
	*(*int32)(unsafe.Add(a, uint32(pF))) = Kq
	if Kq == 0 {
		pG = h6
		goto aL
	}
	h7 = Ko + Kp*44
	*(*int32)(unsafe.Add(a, uint32(h7))) = 66
	*(*int32)(unsafe.Add(a, uint32(h7+4))) = dQ
	avl = *(*int64)(unsafe.Add(a, uint32(Kl)))
	*(*int64)(unsafe.Add(a, uint32(h7+8))) = avl
	avm = *(*int64)(unsafe.Add(a, uint32(Kl)+8))
	*(*int64)(unsafe.Add(a, uint32(h7+16))) = avm
	pG = 0
aL:
	m.G0 = bU + 16
	if pG == -1 {
		f = h6
		goto b
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if h8 == 0 {
		goto aM
	}
	ajo = *(*int32)(unsafe.Add(a, uint32(h8)))
	if ajo < 1 {
		goto aM
	}
	pH = h8 + 8
	Kr = 0
eS:
	Ks = -1
	ajp = *(*int32)(unsafe.Add(a, uint32(pH)))
	ajq = Fn4179(m, l0, ajp)
	a = m.M
	if ajq == Ks {
		f = Ks
		goto b
	}
	Kt = Kr + 1
	ajr = *(*int32)(unsafe.Add(a, uint32(h8)))
	if Kt < ajr {
		pH = pH + 4
		Kr = Kt
		goto eS
	}
aM:
	ajs = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h9 = *(*int32)(unsafe.Add(a, uint32(ajs+28)))
	ajt = m.G0
	ai = ajt - 16
	m.G0 = ai
	Ku = h9 + 28
	ia = *(*int32)(unsafe.Add(a, uint32(Ku)))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ia
	Kv = h9 + 24
	aju = *(*int32)(unsafe.Add(a, uint32(Kv)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aju
	Kw = -1
	ajv = Fn4148(m, ai, dS)
	a = m.M
	if ajv == Kw {
		KA = Kw
		goto eT
	}
	pI = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(Kv))) = pI
	Kx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(Ku))) = Kx
	if Kx <= ia {
		goto eU
	}
	Ky = ia
	pJ = pI + ia<<2
eV:
	*(*int32)(unsafe.Add(a, uint32(pJ))) = -111
	Kz = Ky + 1
	ajw = *(*int32)(unsafe.Add(a, uint32(h9+28)))
	if Kz < ajw {
		Ky = Kz
		pJ = pJ + 4
		goto eV
	}
eU:
	ajx = *(*int32)(unsafe.Add(a, uint32(h9+16)))
	*(*int32)(unsafe.Add(a, uint32(pI+dS<<2))) = ajx
	KA = 0
eT:
	m.G0 = ai + 16
	if KA == -1 {
		goto eW
	}
	KB = 0
eX:
	f = KB
b:
	ajy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	KC = ajy + 44
	ajz = *(*int32)(unsafe.Add(a, uint32(KC)))
	*(*int32)(unsafe.Add(a, uint32(KC))) = ajz + -1
	c = f
	goto a
d4:
	ahG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	IW = ahG + 44
	ahH = *(*int32)(unsafe.Add(a, uint32(IW)))
	*(*int32)(unsafe.Add(a, uint32(IW))) = ahH + 1
	ahI = Fn4208(m, l0, l1, 0)
	a = m.M
	ahJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	IX = ahJ + 44
	ahK = *(*int32)(unsafe.Add(a, uint32(IX)))
	*(*int32)(unsafe.Add(a, uint32(IX))) = ahK + -1
	c = ahI
	goto a
dR:
	ahF = Fn4186(m, l0, l1, 1)
	a = m.M
	c = ahF
	goto a
d3:
	ahA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	IU = ahA + 44
	ahB = *(*int32)(unsafe.Add(a, uint32(IU)))
	*(*int32)(unsafe.Add(a, uint32(IU))) = ahB + 1
	ahC = Fn4207(m, l0, l1, 0)
	a = m.M
	ahD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	IV = ahD + 44
	ahE = *(*int32)(unsafe.Add(a, uint32(IV)))
	*(*int32)(unsafe.Add(a, uint32(IV))) = ahE + -1
	c = ahC
	goto a
ef:
	ag5 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ag6 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	ag7 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ag8 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = ag8
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = ag7
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = ag6
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = ag5
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = 0
	aub = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aub
	auc = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = auc
	ag9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	o0 = *(*int32)(unsafe.Add(a, uint32(ag9+28)))
	aud = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aud
	aue = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aue
	Iz = b + 2216
	aha = m.G0
	IA = 16
	bL = aha - IA
	m.G0 = bL
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = 429496729644
	IB = o0 + 8
	auf = *(*int64)(unsafe.Add(a, uint32(IB)))
	*(*int64)(unsafe.Add(a, uint32(bL))) = auf
	o1 = -1
	o2 = o0 + IA
	ahb = *(*int32)(unsafe.Add(a, uint32(o2)))
	ahc = Fn4148(m, bL, ahb+1)
	a = m.M
	if ahc == o1 {
		o3 = o1
		goto aN
	}
	IC = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(IB))) = IC
	ahd = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	*(*int32)(unsafe.Add(a, uint32(o0+12))) = ahd
	ID = *(*int32)(unsafe.Add(a, uint32(o2)))
	IE = ID + 1
	*(*int32)(unsafe.Add(a, uint32(o2))) = IE
	if IE == 0 {
		o3 = o1
		goto aN
	}
	hD = IC + ID*44
	*(*int32)(unsafe.Add(a, uint32(hD))) = 25
	*(*int32)(unsafe.Add(a, uint32(hD+4))) = 0
	aug = *(*int64)(unsafe.Add(a, uint32(Iz)))
	*(*int64)(unsafe.Add(a, uint32(hD+8))) = aug
	auh = *(*int64)(unsafe.Add(a, uint32(Iz)+8))
	*(*int64)(unsafe.Add(a, uint32(hD+16))) = auh
	o3 = 0
aN:
	m.G0 = bL + 16
	if o3 == -1 {
		c = qE
		goto a
	}
	hE = b + 2320
	dO = 0
	o4 = b + 2304
	ahe = m.G0
	n = ahe - 64
	m.G0 = n
	ae = Fn4245(m, l0)
	a = m.M
	if ae == dO {
		cA = dO
		goto p
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if o5 != 11 {
		goto eY
	}
	aui = *(*int64)(unsafe.Add(a, uint32(hE)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aui
	auj = *(*int64)(unsafe.Add(a, uint32(hE)))
	*(*int64)(unsafe.Add(a, uint32(n))) = auj
	ahf = Fn4243(m, l0, n, 16871752, 0)
	a = m.M
	cA = ahf
p:
	m.G0 = n + 64
	if cA == -1 {
		c = -1
		goto a
	}
	IJ = *(*int32)(unsafe.Add(a, uint32(b)+2304))
	if IJ != 0 {
		goto eZ
	}
	auq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = auq
	aur = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aur
	hF = b + 2184
	o6 = 0
	aho = m.G0
	o7 = aho - 16
	m.G0 = o7
	*(*int32)(unsafe.Add(a, uint32(o7)+12)) = o6
	dP = Fn3324(m, 16849518, o6)
	a = m.M
	if dP == o6 {
		goto Y
	}
	ahp = *(*int32)(unsafe.Add(a, uint32(l0)))
	ahq = *(*int32)(unsafe.Add(a, uint32(hF)))
	ahr = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	IK = 1
	ahs = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	aht = *(*int32)(unsafe.Add(a, uint32(hF)+12))
	Fn4522(m, dP, ahp, ahq, ahr+IK, ahs, aht+IK)
	a = m.M
	IL = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < IL {
		goto Y
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = IM
	if IM != 0 {
		goto Y
	}
	Fn2323(m, dP)
	a = m.M
Y:
	m.G0 = o7 + 16
	c = -1
	goto a
ee:
	agz = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	agA = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	agB = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	agC = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = agC
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = agB
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = agA
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = agz
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = 0
	atP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = atP
	atQ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = atQ
	agD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	oP = *(*int32)(unsafe.Add(a, uint32(agD+28)))
	atR = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = atR
	atS = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = atS
	hx = -1
	Ie = b + 2168
	agE = m.G0
	If = 16
	bJ = agE - If
	m.G0 = bJ
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 429496729644
	Ig = oP + 8
	atT = *(*int64)(unsafe.Add(a, uint32(Ig)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = atT
	oQ = oP + If
	agF = *(*int32)(unsafe.Add(a, uint32(oQ)))
	agG = Fn4148(m, bJ, agF+1)
	a = m.M
	if agG == hx {
		oR = hx
		goto aO
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(Ig))) = Ih
	agH = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(oP+12))) = agH
	Ii = *(*int32)(unsafe.Add(a, uint32(oQ)))
	Ij = Ii + 1
	*(*int32)(unsafe.Add(a, uint32(oQ))) = Ij
	if Ij == 0 {
		oR = hx
		goto aO
	}
	hy = Ih + Ii*44
	*(*int32)(unsafe.Add(a, uint32(hy))) = 25
	*(*int32)(unsafe.Add(a, uint32(hy+4))) = 0
	atU = *(*int64)(unsafe.Add(a, uint32(Ie)))
	*(*int64)(unsafe.Add(a, uint32(hy+8))) = atU
	atV = *(*int64)(unsafe.Add(a, uint32(Ie)+8))
	*(*int64)(unsafe.Add(a, uint32(hy+16))) = atV
	oR = 0
aO:
	m.G0 = bJ + 16
	if oR == -1 {
		c = hx
		goto a
	}
	hz = b + 2320
	dM = 0
	oS = b + 2304
	agI = m.G0
	l = agI - 64
	m.G0 = l
	ad = Fn4245(m, l0)
	a = m.M
	if ad == dM {
		cz = dM
		goto q
	}
	oT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if oT != 11 {
		goto e0
	}
	atW = *(*int64)(unsafe.Add(a, uint32(hz)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = atW
	atX = *(*int64)(unsafe.Add(a, uint32(hz)))
	*(*int64)(unsafe.Add(a, uint32(l))) = atX
	agJ = Fn4243(m, l0, l, 16871752, 0)
	a = m.M
	cz = agJ
q:
	m.G0 = l + 64
	if cz == -1 {
		c = -1
		goto a
	}
	oU = *(*int32)(unsafe.Add(a, uint32(b)+2304))
	if oU != 0 {
		goto e1
	}
	at4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = at4
	at5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = at5
	hA = b + 2136
	oV = 0
	agS = m.G0
	oW = agS - 16
	m.G0 = oW
	*(*int32)(unsafe.Add(a, uint32(oW)+12)) = oV
	dN = Fn3324(m, 16849582, oV)
	a = m.M
	if dN == oV {
		goto Z
	}
	agT = *(*int32)(unsafe.Add(a, uint32(l0)))
	agU = *(*int32)(unsafe.Add(a, uint32(hA)))
	agV = *(*int32)(unsafe.Add(a, uint32(hA)+8))
	Io = 1
	agW = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	agX = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	Fn4522(m, dN, agT, agU, agV+Io, agW, agX+Io)
	a = m.M
	Ip = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < Ip {
		goto Z
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = Iq
	if Iq != 0 {
		goto Z
	}
	Fn2323(m, dN)
	a = m.M
Z:
	m.G0 = oW + 16
	c = -1
	goto a
ec:
	oC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af5 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	HG = 40
	af6 = *(*int32)(unsafe.Add(a, uint32(l1+HG)))
	af7 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	af8 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = af8
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = af7
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = af6
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = af5
	af9 = *(*int32)(unsafe.Add(a, uint32(l0+HG)))
	aga = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	agb = *(*int32)(unsafe.Add(a, uint32(aga+8)))
	if base.B2i32(af9 != 0)&base.B2i32(agb < 1) == 0 {
		goto e2
	}
	HH = -1
	agc = Fn4150(m, l0, oC)
	a = m.M
	if agc == HH {
		c = HH
		goto a
	}
	agd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	oD = *(*int32)(unsafe.Add(a, uint32(agd+28)))
	atv = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = atv
	atw = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = atw
	hp = -1
	HI = 1
	HJ = b + 2104
	age = m.G0
	HK = 16
	bF = age - HK
	m.G0 = bF
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 429496729644
	HL = oD + 8
	atx = *(*int64)(unsafe.Add(a, uint32(HL)))
	*(*int64)(unsafe.Add(a, uint32(bF))) = atx
	oE = oD + HK
	agf = *(*int32)(unsafe.Add(a, uint32(oE)))
	agg = Fn4148(m, bF, agf+HI)
	a = m.M
	if agg == hp {
		oF = hp
		goto aP
	}
	HM = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(HL))) = HM
	agh = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	*(*int32)(unsafe.Add(a, uint32(oD+12))) = agh
	HN = *(*int32)(unsafe.Add(a, uint32(oE)))
	HO = HN + 1
	*(*int32)(unsafe.Add(a, uint32(oE))) = HO
	if HO == 0 {
		oF = hp
		goto aP
	}
	hq = HM + HN*44
	*(*int32)(unsafe.Add(a, uint32(hq))) = 51
	*(*int32)(unsafe.Add(a, uint32(hq+4))) = HI
	aty = *(*int64)(unsafe.Add(a, uint32(HJ)))
	*(*int64)(unsafe.Add(a, uint32(hq+8))) = aty
	atz = *(*int64)(unsafe.Add(a, uint32(HJ)+8))
	*(*int64)(unsafe.Add(a, uint32(hq+16))) = atz
	oF = 0
aP:
	m.G0 = bF + 16
	if oF == -1 {
		c = hp
		goto a
	}
	agi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	oG = *(*int32)(unsafe.Add(a, uint32(agi+28)))
	HP = 0
	atA = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = atA
	atB = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = atB
	hr = -1
	HQ = b + 2088
	agj = m.G0
	HR = 16
	bG = agj - HR
	m.G0 = bG
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 429496729644
	HS = oG + 8
	atC = *(*int64)(unsafe.Add(a, uint32(HS)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = atC
	oH = oG + HR
	agk = *(*int32)(unsafe.Add(a, uint32(oH)))
	agl = Fn4148(m, bG, agk+1)
	a = m.M
	if agl == hr {
		oI = hr
		goto aQ
	}
	HT = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(HS))) = HT
	agm = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	*(*int32)(unsafe.Add(a, uint32(oG+12))) = agm
	HU = *(*int32)(unsafe.Add(a, uint32(oH)))
	HV = HU + 1
	*(*int32)(unsafe.Add(a, uint32(oH))) = HV
	if HV == 0 {
		oI = hr
		goto aQ
	}
	hs = HT + HU*44
	*(*int32)(unsafe.Add(a, uint32(hs))) = 29
	*(*int32)(unsafe.Add(a, uint32(hs+4))) = HP
	atD = *(*int64)(unsafe.Add(a, uint32(HQ)))
	*(*int64)(unsafe.Add(a, uint32(hs+8))) = atD
	atE = *(*int64)(unsafe.Add(a, uint32(HQ)+8))
	*(*int64)(unsafe.Add(a, uint32(hs+16))) = atE
	oI = 0
aQ:
	m.G0 = bG + 16
	if oI == -1 {
		goto e3
	}
	HW = HP
e4:
	c = HW
	goto a
eb:
	Fd = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Fd != 0 {
		goto e5
	}
	q = 0
e6:
	adi = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	adj = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	adk = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	adl = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	adm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	dt = Fn1784(m, adm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = adl
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = adk
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = adj
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = adi
	if dt != 0 {
		goto e7
	}
	c = -1
	goto a
ea:
	abn = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = abn
	abo = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = abo
	abp = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = abp
	abq = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = abq
	mG = 0
	Cl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Cl == mG {
		c = mG
		goto a
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	if Cm < 1 {
		c = mG
		goto a
	}
	mH = 0
e8:
	abr = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	co = *(*int32)(unsafe.Add(a, uint32(abr+mH<<2+8)))
	abs = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	dl = Fn4236(m, abs, 19674560, 1)
	a = m.M
	if dl != 0 {
		goto e9
	}
	mI = -1
fa:
	if 0 <= mI {
		goto fb
	}
	c = -1
	goto a
d9:
	mp = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aaq = *(*int32)(unsafe.Add(a, uint32(mp)))
	switch aaq + -22 {
	case 0:
		goto fc
	default:
	case 6:
		goto fd
	}
r:
	aaJ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aaJ != 0 {
		c = 0
		goto a
	}
	aaK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aaL = *(*int32)(unsafe.Add(a, uint32(aaK+28)))
	BQ = aaL + 20
	aaM = *(*int32)(unsafe.Add(a, uint32(BQ)))
	dk = aaM + 1
	*(*int32)(unsafe.Add(a, uint32(BQ))) = dk
	if dk == -1 {
		c = -1
		goto a
	}
	BR = -1
	aaN = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aaO = Fn4197(m, l0, aaN, dk, 1)
	a = m.M
	if aaO == BR {
		c = BR
		goto a
	}
	aaP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mv = *(*int32)(unsafe.Add(a, uint32(aaP+28)))
	aaQ = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aaR = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	aaS = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aaT = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = aaT
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = aaS
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = aaR
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = aaQ
	arE = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = arE
	arF = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = arF
	gz = -1
	BS = b + 1400
	aaU = m.G0
	BT = 16
	bf = aaU - BT
	m.G0 = bf
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 429496729644
	BU = mv + 8
	arG = *(*int64)(unsafe.Add(a, uint32(BU)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = arG
	mw = mv + BT
	aaV = *(*int32)(unsafe.Add(a, uint32(mw)))
	aaW = Fn4148(m, bf, aaV+1)
	a = m.M
	if aaW == gz {
		mx = gz
		goto aR
	}
	BV = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(BU))) = BV
	aaX = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	*(*int32)(unsafe.Add(a, uint32(mv+12))) = aaX
	BW = *(*int32)(unsafe.Add(a, uint32(mw)))
	BX = BW + 1
	*(*int32)(unsafe.Add(a, uint32(mw))) = BX
	if BX == 0 {
		mx = gz
		goto aR
	}
	gA = BV + BW*44
	*(*int32)(unsafe.Add(a, uint32(gA))) = 80
	*(*int32)(unsafe.Add(a, uint32(gA+4))) = 0
	arH = *(*int64)(unsafe.Add(a, uint32(BS)))
	*(*int64)(unsafe.Add(a, uint32(gA+8))) = arH
	arI = *(*int64)(unsafe.Add(a, uint32(BS)+8))
	*(*int64)(unsafe.Add(a, uint32(gA+16))) = arI
	mx = 0
aR:
	m.G0 = bf + 16
	if mx == -1 {
		c = gz
		goto a
	}
	BY = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if BY == 0 {
		goto fe
	}
	BZ = -1
	aaY = Fn4150(m, l0, BY)
	a = m.M
	if aaY == BZ {
		c = BZ
		goto a
	}
	aaZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	my = *(*int32)(unsafe.Add(a, uint32(aaZ+28)))
	aa0 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aa1 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	aa2 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aa3 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = aa3
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = aa2
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = aa1
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = aa0
	arJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = arJ
	arK = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = arK
	gB = -1
	B0 = b + 1384
	aa4 = m.G0
	B1 = 16
	bg = aa4 - B1
	m.G0 = bg
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 429496729644
	B2 = my + 8
	arL = *(*int64)(unsafe.Add(a, uint32(B2)))
	*(*int64)(unsafe.Add(a, uint32(bg))) = arL
	mz = my + B1
	aa5 = *(*int32)(unsafe.Add(a, uint32(mz)))
	aa6 = Fn4148(m, bg, aa5+1)
	a = m.M
	if aa6 == gB {
		mA = gB
		goto aS
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(B2))) = B3
	aa7 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(my+12))) = aa7
	B4 = *(*int32)(unsafe.Add(a, uint32(mz)))
	B5 = B4 + 1
	*(*int32)(unsafe.Add(a, uint32(mz))) = B5
	if B5 == 0 {
		mA = gB
		goto aS
	}
	gC = B3 + B4*44
	*(*int32)(unsafe.Add(a, uint32(gC))) = 50
	*(*int32)(unsafe.Add(a, uint32(gC+4))) = 0
	arM = *(*int64)(unsafe.Add(a, uint32(B0)))
	*(*int64)(unsafe.Add(a, uint32(gC+8))) = arM
	arN = *(*int64)(unsafe.Add(a, uint32(B0)+8))
	*(*int64)(unsafe.Add(a, uint32(gC+16))) = arN
	mA = 0
aS:
	m.G0 = bg + 16
	if mA == -1 {
		c = gB
		goto a
	}
fe:
	aa8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mB = *(*int32)(unsafe.Add(a, uint32(aa8+28)))
	gD = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aa9 = *(*int32)(unsafe.Add(a, uint32(gD+24)))
	aba = *(*int32)(unsafe.Add(a, uint32(gD+32)))
	abb = *(*int32)(unsafe.Add(a, uint32(gD+20)))
	abc = *(*int32)(unsafe.Add(a, uint32(gD+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = abc
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = abb
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = aba
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = aa9
	arO = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = arO
	arP = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = arP
	gE = -1
	B6 = 1
	B7 = b + 1368
	abd = m.G0
	B8 = 16
	bh = abd - B8
	m.G0 = bh
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 429496729644
	B9 = mB + 8
	arQ = *(*int64)(unsafe.Add(a, uint32(B9)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = arQ
	mC = mB + B8
	abe = *(*int32)(unsafe.Add(a, uint32(mC)))
	abf = Fn4148(m, bh, abe+B6)
	a = m.M
	if abf == gE {
		mD = gE
		goto aT
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(B9))) = Ca
	abg = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	*(*int32)(unsafe.Add(a, uint32(mB+12))) = abg
	Cb = *(*int32)(unsafe.Add(a, uint32(mC)))
	Cc = Cb + 1
	*(*int32)(unsafe.Add(a, uint32(mC))) = Cc
	if Cc == 0 {
		mD = gE
		goto aT
	}
	gF = Ca + Cb*44
	*(*int32)(unsafe.Add(a, uint32(gF))) = 103
	*(*int32)(unsafe.Add(a, uint32(gF+4))) = B6
	arR = *(*int64)(unsafe.Add(a, uint32(B7)))
	*(*int64)(unsafe.Add(a, uint32(gF+8))) = arR
	arS = *(*int64)(unsafe.Add(a, uint32(B7)+8))
	*(*int64)(unsafe.Add(a, uint32(gF+16))) = arS
	mD = 0
aT:
	m.G0 = bh + 16
	if mD == -1 {
		c = gE
		goto a
	}
	abh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gG = *(*int32)(unsafe.Add(a, uint32(abh+28)))
	abi = m.G0
	V = abi - 16
	m.G0 = V
	Cd = gG + 28
	gH = *(*int32)(unsafe.Add(a, uint32(Cd)))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = gH
	Ce = gG + 24
	abj = *(*int32)(unsafe.Add(a, uint32(Ce)))
	*(*int32)(unsafe.Add(a, uint32(V))) = abj
	Cf = -1
	abk = Fn4148(m, V, dk)
	a = m.M
	if abk == Cf {
		Cj = Cf
		goto ff
	}
	mE = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(Ce))) = mE
	Cg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(Cd))) = Cg
	if Cg <= gH {
		goto fg
	}
	Ch = gH
	mF = mE + gH<<2
fh:
	*(*int32)(unsafe.Add(a, uint32(mF))) = -111
	Ci = Ch + 1
	abl = *(*int32)(unsafe.Add(a, uint32(gG+28)))
	if Ci < abl {
		Ch = Ci
		mF = mF + 4
		goto fh
	}
fg:
	abm = *(*int32)(unsafe.Add(a, uint32(gG+16)))
	*(*int32)(unsafe.Add(a, uint32(mE+dk<<2))) = abm
	Cj = 0
ff:
	m.G0 = V + 16
	if Cj == -1 {
		goto fi
	}
	Ck = 0
fj:
	c = Ck
	goto a
d8:
	aah = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	BG = aah + 44
	aai = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = aai + 1
	BH = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if BH == 0 {
		goto aU
	}
	aaj = *(*int32)(unsafe.Add(a, uint32(BH)))
	if aaj == 0 {
		goto aU
	}
	aak = Fn4202(m, l0, l1)
	a = m.M
	aal = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	BI = aal + 44
	aam = *(*int32)(unsafe.Add(a, uint32(BI)))
	*(*int32)(unsafe.Add(a, uint32(BI))) = aam + -1
	c = aak
	goto a
d7:
	Z8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	BC = Z8 + 44
	Z9 = *(*int32)(unsafe.Add(a, uint32(BC)))
	*(*int32)(unsafe.Add(a, uint32(BC))) = Z9 + 1
	BD = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if BD == 0 {
		goto aV
	}
	aaa = *(*int32)(unsafe.Add(a, uint32(BD)))
	if aaa == 0 {
		goto aV
	}
	aab = Fn4200(m, l0, l1)
	a = m.M
	aac = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	BE = aac + 44
	aad = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(BE))) = aad + -1
	c = aab
	goto a
d6:
	Bs = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Bs != 0 {
		goto fk
	}
	ml = 0
aW:
	ZZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mm = *(*int32)(unsafe.Add(a, uint32(ZZ+28)))
	Z0 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	Z1 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Z2 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Z3 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = Z3
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = Z2
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = Z1
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = Z0
	arx = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = arx
	ary = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ary
	gw = -1
	Bw = b + 1352
	Z4 = m.G0
	Bx = 16
	be = Z4 - Bx
	m.G0 = be
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = 429496729644
	By = mm + 8
	arz = *(*int64)(unsafe.Add(a, uint32(By)))
	*(*int64)(unsafe.Add(a, uint32(be))) = arz
	mn = mm + Bx
	Z5 = *(*int32)(unsafe.Add(a, uint32(mn)))
	Z6 = Fn4148(m, be, Z5+1)
	a = m.M
	if Z6 == gw {
		mo = gw
		goto aX
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(By))) = Bz
	Z7 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*int32)(unsafe.Add(a, uint32(mm+12))) = Z7
	BA = *(*int32)(unsafe.Add(a, uint32(mn)))
	BB = BA + 1
	*(*int32)(unsafe.Add(a, uint32(mn))) = BB
	if BB == 0 {
		mo = gw
		goto aX
	}
	gx = Bz + BA*44
	*(*int32)(unsafe.Add(a, uint32(gx))) = 103
	*(*int32)(unsafe.Add(a, uint32(gx+4))) = ml
	arA = *(*int64)(unsafe.Add(a, uint32(Bw)))
	*(*int64)(unsafe.Add(a, uint32(gx+8))) = arA
	arB = *(*int64)(unsafe.Add(a, uint32(Bw)+8))
	*(*int64)(unsafe.Add(a, uint32(gx+16))) = arB
	mo = 0
aX:
	m.G0 = be + 16
	if mo != -1 {
		goto d
	}
	c = gw
	goto a
d5:
	Ym = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	zX = Ym + 44
	Yn = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = Yn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = 0
	zY = -1
	Yo = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Yp = Fn4150(m, l0, Yo)
	a = m.M
	if Yp == zY {
		h = zY
		goto c
	}
	Yq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq+28)))
	zZ = Yr + 20
	Ys = *(*int32)(unsafe.Add(a, uint32(zZ)))
	cl = Ys + 1
	*(*int32)(unsafe.Add(a, uint32(zZ))) = cl
	if cl == -1 {
		h = -1
		goto c
	}
	lN = 0
	lO = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if lO == lN {
		df = lN
		goto fl
	}
	Yt = *(*int32)(unsafe.Add(a, uint32(lO)))
	df = Yt
fl:
	lP = df + -1
	Yu = *(*int32)(unsafe.Add(a, uint32(lO+lP<<2+8)))
	z0 = *(*int32)(unsafe.Add(a, uint32(Yu)))
	Yv = *(*int32)(unsafe.Add(a, uint32(z0)))
	if Yv != 7 {
		lQ = lN
		goto fm
	}
	Yw = *(*int32)(unsafe.Add(a, uint32(z0+8)))
	lQ = base.B2i32(1 < df) & base.B2i32(Yw == 0)
fm:
	dg = df - lQ
	if dg < 1 {
		goto aY
	}
	a7 = 0
fn:
	z1 = 8
	Yx = *(*int32)(unsafe.Add(a, uint32(l1+z1)))
	cm = *(*int32)(unsafe.Add(a, uint32(Yx+a7<<2+z1)))
	Yy = base.B2i32(a7 == dg+-1)
	if a7 == dg+-1 {
		goto fo
	}
	Yz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	lR = *(*int32)(unsafe.Add(a, uint32(Yz+28)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	YA = *(*int32)(unsafe.Add(a, uint32(f7+24)))
	YB = *(*int32)(unsafe.Add(a, uint32(f7+32)))
	YC = *(*int32)(unsafe.Add(a, uint32(f7+20)))
	YD = *(*int32)(unsafe.Add(a, uint32(f7+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = YD
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = YC
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = YB
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = YA
	aq2 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aq2
	aq3 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aq3
	f8 = -1
	z2 = 1
	z3 = b + 1336
	YE = m.G0
	z4 = 16
	a8 = YE - z4
	m.G0 = a8
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 429496729644
	z5 = lR + 8
	aq4 = *(*int64)(unsafe.Add(a, uint32(z5)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = aq4
	lS = lR + z4
	YF = *(*int32)(unsafe.Add(a, uint32(lS)))
	YG = Fn4148(m, a8, YF+z2)
	a = m.M
	if YG == f8 {
		lT = f8
		goto aZ
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(z5))) = z6
	YH = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, uint32(lR+12))) = YH
	z7 = *(*int32)(unsafe.Add(a, uint32(lS)))
	z8 = z7 + 1
	*(*int32)(unsafe.Add(a, uint32(lS))) = z8
	if z8 == 0 {
		lT = f8
		goto aZ
	}
	f9 = z6 + z7*44
	*(*int32)(unsafe.Add(a, uint32(f9))) = 57
	*(*int32)(unsafe.Add(a, uint32(f9+4))) = z2
	aq5 = *(*int64)(unsafe.Add(a, uint32(z3)))
	*(*int64)(unsafe.Add(a, uint32(f9+8))) = aq5
	aq6 = *(*int64)(unsafe.Add(a, uint32(z3)+8))
	*(*int64)(unsafe.Add(a, uint32(f9+16))) = aq6
	lT = 0
aZ:
	m.G0 = a8 + 16
	if lT == -1 {
		h = f8
		goto c
	}
fo:
	z9 = 0
	Aa = 0
	ga = *(*int32)(unsafe.Add(a, _consts[3]))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[7])))
	if gb == Aa {
		goto fp
	}
	YI = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[7]))) = YI
	YJ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[8]))) = YJ + -1
	Fn2386(m, gb)
	a = m.M
	a9 = gb
fq:
	*(*int32)(unsafe.Add(a, uint32(a9+12))) = 0
	Ac = *(*int32)(unsafe.Add(a, _consts[3]))
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac+3836)))
	Ae = Ad + 4
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	lU = a9 + -8
	*(*int32)(unsafe.Add(a, uint32(Af))) = lU
	Ag = a9 + -4
	YK = *(*int32)(unsafe.Add(a, uint32(Ag)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = Af | YK&3
	*(*int32)(unsafe.Add(a, uint32(a9+16))) = z9
	*(*int32)(unsafe.Add(a, uint32(a9+8))) = z9
	Ah = Ac + 3824
	YL = *(*int32)(unsafe.Add(a, uint32(Ah)))
	*(*int32)(unsafe.Add(a, uint32(Ah))) = YL + 1
	*(*int32)(unsafe.Add(a, uint32(lU))) = Ad
	*(*int32)(unsafe.Add(a, uint32(Ae))) = lU
	lV = a9
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = lV
	gc = -1
	if lV == 0 {
		h = gc
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	lW = cm + 4
	YM = *(*int32)(unsafe.Add(a, uint32(lW)))
	Ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = Ai
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = base.B2i32(a7 == lP) | base.B2i32(YM != Ai)
	YN = *(*int32)(unsafe.Add(a, uint32(cm)))
	YO = Fn4198(m, l0, YN, b+2232)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if -1 < YO {
		goto fs
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Aj {
		h = gc
		goto c
	}
	lX = -1
	Ak = Aj + lX
	*(*int32)(unsafe.Add(a, uint32(w))) = Ak
	if Ak != 0 {
		h = lX
		goto c
	}
	Fn2323(m, w)
	a = m.M
	h = lX
c:
	ZU = *(*int32)(unsafe.Add(a, uint32(b)+2240))
	Fn2582(m, ZU)
	a = m.M
	ZV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Br = ZV + 44
	ZW = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Br))) = ZW + -1
	c = h
	goto a
d2:
	XI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	zp = XI + 44
	XJ = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = XJ + 1
	XK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	XL = *(*int32)(unsafe.Add(a, uint32(XK+28)))
	zq = XL + 20
	XM = *(*int32)(unsafe.Add(a, uint32(zq)))
	a5 = XM + 1
	*(*int32)(unsafe.Add(a, uint32(zq))) = a5
	if a5 == -1 {
		T = -1
		goto h
	}
	zr = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if zr == 0 {
		de = a5
		goto a0
	}
	XN = *(*int32)(unsafe.Add(a, uint32(zr)))
	if XN == 0 {
		de = a5
		goto a0
	}
	XO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	XP = *(*int32)(unsafe.Add(a, uint32(XO+28)))
	zs = XP + 20
	XQ = *(*int32)(unsafe.Add(a, uint32(zs)))
	lD = XQ + 1
	*(*int32)(unsafe.Add(a, uint32(zs))) = lD
	if lD == -1 {
		T = -1
		goto h
	}
	de = lD
a0:
	zt = -1
	XR = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	XS = Fn4197(m, l0, XR, de, 0)
	a = m.M
	if XS == zt {
		T = zt
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if fZ == 0 {
		goto a1
	}
	XT = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if XT < 1 {
		goto a1
	}
	zu = 0
	lE = fZ + 8
ft:
	zv = -1
	XU = *(*int32)(unsafe.Add(a, uint32(lE)))
	XV = Fn4179(m, l0, XU)
	a = m.M
	if XV == zv {
		T = zv
		goto h
	}
	zw = zu + 1
	XW = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if zw < XW {
		zu = zw
		lE = lE + 4
		goto ft
	}
a1:
	zx = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if zx == 0 {
		goto A
	}
	XX = *(*int32)(unsafe.Add(a, uint32(zx)))
	if XX == 0 {
		goto A
	}
	XY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	lF = *(*int32)(unsafe.Add(a, uint32(XY+28)))
	XZ = 0
	aqX = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aqX
	aqY = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aqY
	f0 = -1
	zy = b + 1224
	X0 = m.G0
	zz = 16
	a6 = X0 - zz
	m.G0 = a6
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 429496729644
	zA = lF + 8
	aqZ = *(*int64)(unsafe.Add(a, uint32(zA)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = aqZ
	lG = lF + zz
	X1 = *(*int32)(unsafe.Add(a, uint32(lG)))
	X2 = Fn4148(m, a6, X1+1)
	a = m.M
	if X2 == f0 {
		lH = f0
		goto a2
	}
	zB = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(zA))) = zB
	X3 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(lF+12))) = X3
	zC = *(*int32)(unsafe.Add(a, uint32(lG)))
	zD = zC + 1
	*(*int32)(unsafe.Add(a, uint32(lG))) = zD
	if zD == 0 {
		lH = f0
		goto a2
	}
	f1 = zB + zC*44
	*(*int32)(unsafe.Add(a, uint32(f1))) = 260
	*(*int32)(unsafe.Add(a, uint32(f1+4))) = a5
	aq0 = *(*int64)(unsafe.Add(a, uint32(zy)))
	*(*int64)(unsafe.Add(a, uint32(f1+8))) = aq0
	aq1 = *(*int64)(unsafe.Add(a, uint32(zy)+8))
	*(*int64)(unsafe.Add(a, uint32(f1+16))) = aq1
	lH = 0
a2:
	m.G0 = a6 + 16
	if lH == -1 {
		T = f0
		goto h
	}
	X4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f2 = *(*int32)(unsafe.Add(a, uint32(X4+28)))
	X5 = m.G0
	R = X5 - 16
	m.G0 = R
	zE = f2 + 28
	f3 = *(*int32)(unsafe.Add(a, uint32(zE)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = f3
	zF = f2 + 24
	X6 = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(R))) = X6
	zG = -1
	X7 = Fn4148(m, R, de)
	a = m.M
	if X7 == zG {
		zK = zG
		goto fu
	}
	lI = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(zF))) = lI
	zH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zH
	if zH <= f3 {
		goto fv
	}
	zI = f3
	lJ = lI + f3<<2
fw:
	*(*int32)(unsafe.Add(a, uint32(lJ))) = -111
	zJ = zI + 1
	X8 = *(*int32)(unsafe.Add(a, uint32(f2+28)))
	if zJ < X8 {
		zI = zJ
		lJ = lJ + 4
		goto fw
	}
fv:
	X9 = *(*int32)(unsafe.Add(a, uint32(f2+16)))
	*(*int32)(unsafe.Add(a, uint32(lI+de<<2))) = X9
	zK = 0
fu:
	m.G0 = R + 16
	if zK == -1 {
		T = -1
		goto h
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if f4 == 0 {
		goto A
	}
	Ya = *(*int32)(unsafe.Add(a, uint32(f4)))
	if Ya < 1 {
		goto A
	}
	lK = f4 + 8
	zL = 0
fx:
	zM = -1
	Yb = *(*int32)(unsafe.Add(a, uint32(lK)))
	Yc = Fn4179(m, l0, Yb)
	a = m.M
	if Yc == zM {
		T = zM
		goto h
	}
	zN = zL + 1
	Yd = *(*int32)(unsafe.Add(a, uint32(f4)))
	if zN < Yd {
		lK = lK + 4
		zL = zN
		goto fx
	}
A:
	Ye = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f5 = *(*int32)(unsafe.Add(a, uint32(Ye+28)))
	Yf = m.G0
	S = Yf - 16
	m.G0 = S
	zO = f5 + 28
	f6 = *(*int32)(unsafe.Add(a, uint32(zO)))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f6
	zP = f5 + 24
	Yg = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(S))) = Yg
	zQ = -1
	Yh = Fn4148(m, S, a5)
	a = m.M
	if Yh == zQ {
		zU = zQ
		goto fy
	}
	lL = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(zP))) = lL
	zR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(zO))) = zR
	if zR <= f6 {
		goto fz
	}
	zS = f6
	lM = lL + f6<<2
fA:
	*(*int32)(unsafe.Add(a, uint32(lM))) = -111
	zT = zS + 1
	Yi = *(*int32)(unsafe.Add(a, uint32(f5+28)))
	if zT < Yi {
		zS = zT
		lM = lM + 4
		goto fA
	}
fz:
	Yj = *(*int32)(unsafe.Add(a, uint32(f5+16)))
	*(*int32)(unsafe.Add(a, uint32(lL+a5<<2))) = Yj
	zU = 0
fy:
	m.G0 = S + 16
	if zU == -1 {
		goto fB
	}
	zV = 0
fC:
	T = zV
h:
	Yk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	zW = Yk + 44
	Yl = *(*int32)(unsafe.Add(a, uint32(zW)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = Yl + -1
	c = T
	goto a
d1:
	WP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	yF = WP + 44
	WQ = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yF))) = WQ + 1
	WR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	WS = *(*int32)(unsafe.Add(a, uint32(WR+28)))
	yG = WS + 20
	WT = *(*int32)(unsafe.Add(a, uint32(yG)))
	cj = WT + 1
	*(*int32)(unsafe.Add(a, uint32(yG))) = cj
	if cj == -1 {
		v = -1
		goto f
	}
	WU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	WV = *(*int32)(unsafe.Add(a, uint32(WU+28)))
	yH = WV + 20
	WW = *(*int32)(unsafe.Add(a, uint32(yH)))
	db = WW + 1
	*(*int32)(unsafe.Add(a, uint32(yH))) = db
	if db == -1 {
		v = -1
		goto f
	}
	WX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	WY = *(*int32)(unsafe.Add(a, uint32(WX+28)))
	yI = WY + 20
	WZ = *(*int32)(unsafe.Add(a, uint32(yI)))
	dc = WZ + 1
	*(*int32)(unsafe.Add(a, uint32(yI))) = dc
	if dc == -1 {
		v = -1
		goto f
	}
	W0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fO = *(*int32)(unsafe.Add(a, uint32(W0+28)))
	W1 = m.G0
	O = W1 - 16
	m.G0 = O
	yJ = fO + 28
	fP = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = fP
	yK = fO + 24
	W2 = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(O))) = W2
	yL = -1
	W3 = Fn4148(m, O, cj)
	a = m.M
	if W3 == yL {
		yP = yL
		goto fD
	}
	lr = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = lr
	yM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yM
	if yM <= fP {
		goto fE
	}
	yN = fP
	ls = lr + fP<<2
fF:
	*(*int32)(unsafe.Add(a, uint32(ls))) = -111
	yO = yN + 1
	W4 = *(*int32)(unsafe.Add(a, uint32(fO+28)))
	if yO < W4 {
		yN = yO
		ls = ls + 4
		goto fF
	}
fE:
	W5 = *(*int32)(unsafe.Add(a, uint32(fO+16)))
	*(*int32)(unsafe.Add(a, uint32(lr+cj<<2))) = W5
	yP = 0
fD:
	m.G0 = O + 16
	if yP == -1 {
		v = -1
		goto f
	}
	yQ = 36
	W6 = *(*int32)(unsafe.Add(a, uint32(l1+yQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = W6
	W7 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = W7
	W8 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = W8
	W9 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = W9
	aqM = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aqM
	aqN = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aqN
	fQ = b + 1208
	yR = 0
	Xa = m.G0
	dd = Xa - 16
	m.G0 = dd
	yS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	yT = yS + yQ
	lt = *(*int32)(unsafe.Add(a, uint32(yT)))
	if lt < 21 {
		goto fG
	}
	aqO = *(*int64)(unsafe.Add(a, uint32(fQ)+8))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = aqO
	aqP = *(*int64)(unsafe.Add(a, uint32(fQ)))
	*(*int64)(unsafe.Add(a, uint32(dd))) = aqP
	Xb = Fn4243(m, l0, dd, 16813400, 0)
	a = m.M
	yU = -1
fH:
	m.G0 = dd + 16
	if yU == -1 {
		v = -1
		goto f
	}
	yV = -1
	Xc = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Xd = Fn4197(m, l0, Xc, dc, 0)
	a = m.M
	if Xd == yV {
		v = yV
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if fR == 0 {
		goto a3
	}
	Xe = *(*int32)(unsafe.Add(a, uint32(fR)))
	if Xe < 1 {
		goto a3
	}
	yW = 0
	lu = fR + 8
fI:
	yX = -1
	Xf = *(*int32)(unsafe.Add(a, uint32(lu)))
	Xg = Fn4179(m, l0, Xf)
	a = m.M
	if Xg == yX {
		v = yX
		goto f
	}
	yY = yW + 1
	Xh = *(*int32)(unsafe.Add(a, uint32(fR)))
	if yY < Xh {
		yW = yY
		lu = lu + 4
		goto fI
	}
a3:
	Xi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	lv = *(*int32)(unsafe.Add(a, uint32(Xi+28)))
	Xj = 0
	aqS = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aqS
	aqT = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aqT
	fS = -1
	yZ = b + 1192
	Xk = m.G0
	y0 = 16
	a4 = Xk - y0
	m.G0 = a4
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 429496729644
	y1 = lv + 8
	aqU = *(*int64)(unsafe.Add(a, uint32(y1)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = aqU
	lw = lv + y0
	Xl = *(*int32)(unsafe.Add(a, uint32(lw)))
	Xm = Fn4148(m, a4, Xl+1)
	a = m.M
	if Xm == fS {
		lx = fS
		goto a4
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = y2
	Xn = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*int32)(unsafe.Add(a, uint32(lv+12))) = Xn
	y3 = *(*int32)(unsafe.Add(a, uint32(lw)))
	y4 = y3 + 1
	*(*int32)(unsafe.Add(a, uint32(lw))) = y4
	if y4 == 0 {
		lx = fS
		goto a4
	}
	fT = y2 + y3*44
	*(*int32)(unsafe.Add(a, uint32(fT))) = 257
	*(*int32)(unsafe.Add(a, uint32(fT+4))) = cj
	aqV = *(*int64)(unsafe.Add(a, uint32(yZ)))
	*(*int64)(unsafe.Add(a, uint32(fT+8))) = aqV
	aqW = *(*int64)(unsafe.Add(a, uint32(yZ)+8))
	*(*int64)(unsafe.Add(a, uint32(fT+16))) = aqW
	lx = 0
a4:
	m.G0 = a4 + 16
	if lx == -1 {
		v = fS
		goto f
	}
	Xo = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	y5 = Xo + 36
	Xp = *(*int32)(unsafe.Add(a, uint32(y5)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = Xp + -1
	Xq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fU = *(*int32)(unsafe.Add(a, uint32(Xq+28)))
	Xr = m.G0
	P = Xr - 16
	m.G0 = P
	y6 = fU + 28
	fV = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = fV
	y7 = fU + 24
	Xs = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Xs
	y8 = -1
	Xt = Fn4148(m, P, dc)
	a = m.M
	if Xt == y8 {
		zc = y8
		goto fJ
	}
	ly = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = ly
	y9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(y6))) = y9
	if y9 <= fV {
		goto fK
	}
	za = fV
	lz = ly + fV<<2
fL:
	*(*int32)(unsafe.Add(a, uint32(lz))) = -111
	zb = za + 1
	Xu = *(*int32)(unsafe.Add(a, uint32(fU+28)))
	if zb < Xu {
		za = zb
		lz = lz + 4
		goto fL
	}
fK:
	Xv = *(*int32)(unsafe.Add(a, uint32(fU+16)))
	*(*int32)(unsafe.Add(a, uint32(ly+dc<<2))) = Xv
	zc = 0
fJ:
	m.G0 = P + 16
	if zc == -1 {
		v = -1
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if fW == 0 {
		goto a5
	}
	Xw = *(*int32)(unsafe.Add(a, uint32(fW)))
	if Xw < 1 {
		goto a5
	}
	lA = fW + 8
	zd = 0
fM:
	ze = -1
	Xx = *(*int32)(unsafe.Add(a, uint32(lA)))
	Xy = Fn4179(m, l0, Xx)
	a = m.M
	if Xy == ze {
		v = ze
		goto f
	}
	zf = zd + 1
	Xz = *(*int32)(unsafe.Add(a, uint32(fW)))
	if zf < Xz {
		lA = lA + 4
		zd = zf
		goto fM
	}
a5:
	XA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fX = *(*int32)(unsafe.Add(a, uint32(XA+28)))
	XB = m.G0
	Q = XB - 16
	m.G0 = Q
	zg = fX + 28
	fY = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = fY
	zh = fX + 24
	XC = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = XC
	zi = -1
	XD = Fn4148(m, Q, db)
	a = m.M
	if XD == zi {
		zm = zi
		goto fN
	}
	lB = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = lB
	zj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zj
	if zj <= fY {
		goto fO
	}
	zk = fY
	lC = lB + fY<<2
fP:
	*(*int32)(unsafe.Add(a, uint32(lC))) = -111
	zl = zk + 1
	XE = *(*int32)(unsafe.Add(a, uint32(fX+28)))
	if zl < XE {
		zk = zl
		lC = lC + 4
		goto fP
	}
fO:
	XF = *(*int32)(unsafe.Add(a, uint32(fX+16)))
	*(*int32)(unsafe.Add(a, uint32(lB+db<<2))) = XF
	zm = 0
fN:
	m.G0 = Q + 16
	if zm == -1 {
		goto fQ
	}
	zn = 0
fR:
	v = zn
f:
	XG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	zo = XG + 44
	XH = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = XH + -1
	c = v
	goto a
dZ:
	Vc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	xi = Vc + 44
	Vd = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = Vd + 1
	Ve = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = Ve
	Vf = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = Vf
	Vg = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = Vg
	Vh = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = Vh
	Vi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Vj = *(*int32)(unsafe.Add(a, uint32(Vi+28)))
	xj = Vj + 20
	Vk = *(*int32)(unsafe.Add(a, uint32(xj)))
	ch = Vk + 1
	*(*int32)(unsafe.Add(a, uint32(xj))) = ch
	if ch == -1 {
		k = -1
		goto e
	}
	Vl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Vm = *(*int32)(unsafe.Add(a, uint32(Vl+28)))
	xk = Vm + 20
	Vn = *(*int32)(unsafe.Add(a, uint32(xk)))
	fo = Vn + 1
	*(*int32)(unsafe.Add(a, uint32(xk))) = fo
	if fo == -1 {
		k = -1
		goto e
	}
	Vo = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo+28)))
	xl = Vp + 20
	Vq = *(*int32)(unsafe.Add(a, uint32(xl)))
	c8 = Vq + 1
	*(*int32)(unsafe.Add(a, uint32(xl))) = c8
	if c8 == -1 {
		k = -1
		goto e
	}
	Vr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Vs = *(*int32)(unsafe.Add(a, uint32(Vr+28)))
	xm = Vs + 20
	Vt = *(*int32)(unsafe.Add(a, uint32(xm)))
	c9 = Vt + 1
	*(*int32)(unsafe.Add(a, uint32(xm))) = c9
	if c9 == -1 {
		k = -1
		goto e
	}
	aqc = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aqc
	aqd = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aqd
	fp = b + 1176
	Vu = m.G0
	da = Vu - 16
	m.G0 = da
	xn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	xo = xn + 36
	kY = *(*int32)(unsafe.Add(a, uint32(xo)))
	if kY < 21 {
		goto fS
	}
	aqe = *(*int64)(unsafe.Add(a, uint32(fp)+8))
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = aqe
	aqf = *(*int64)(unsafe.Add(a, uint32(fp)))
	*(*int64)(unsafe.Add(a, uint32(da))) = aqf
	Vv = Fn4243(m, l0, da, 16813400, 0)
	a = m.M
	xp = -1
fT:
	m.G0 = da + 16
	if xp == -1 {
		k = -1
		goto e
	}
	xq = -1
	xr = l1 + 8
	Vw = *(*int32)(unsafe.Add(a, uint32(xr)))
	Vx = Fn4150(m, l0, Vw)
	a = m.M
	if Vx == xq {
		k = xq
		goto e
	}
	fq = *(*int32)(unsafe.Add(a, uint32(xr)))
	Vy = *(*int32)(unsafe.Add(a, uint32(fq+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = Vy
	Vz = *(*int32)(unsafe.Add(a, uint32(fq+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = Vz
	xs = 28
	VA = *(*int32)(unsafe.Add(a, uint32(fq+xs)))
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = VA
	VB = *(*int32)(unsafe.Add(a, uint32(fq+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = VB
	VC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kZ = *(*int32)(unsafe.Add(a, uint32(VC+xs)))
	aqi = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aqi
	aqj = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aqj
	fr = -1
	xt = b + 1160
	VD = m.G0
	xu = 16
	aY = VD - xu
	m.G0 = aY
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 429496729644
	xv = kZ + 8
	aqk = *(*int64)(unsafe.Add(a, uint32(xv)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = aqk
	k0 = kZ + xu
	VE = *(*int32)(unsafe.Add(a, uint32(k0)))
	VF = Fn4148(m, aY, VE+1)
	a = m.M
	if VF == fr {
		k1 = fr
		goto a6
	}
	xw = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xw
	VG = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	*(*int32)(unsafe.Add(a, uint32(kZ+12))) = VG
	xx = *(*int32)(unsafe.Add(a, uint32(k0)))
	xy = xx + 1
	*(*int32)(unsafe.Add(a, uint32(k0))) = xy
	if xy == 0 {
		k1 = fr
		goto a6
	}
	fs = xw + xx*44
	*(*int32)(unsafe.Add(a, uint32(fs))) = 70
	*(*int32)(unsafe.Add(a, uint32(fs+4))) = 0
	aql = *(*int64)(unsafe.Add(a, uint32(xt)))
	*(*int64)(unsafe.Add(a, uint32(fs+8))) = aql
	aqm = *(*int64)(unsafe.Add(a, uint32(xt)+8))
	*(*int64)(unsafe.Add(a, uint32(fs+16))) = aqm
	k1 = 0
a6:
	m.G0 = aY + 16
	if k1 == -1 {
		k = fr
		goto e
	}
	VH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ft = *(*int32)(unsafe.Add(a, uint32(VH+28)))
	VI = m.G0
	J = VI - 16
	m.G0 = J
	xz = ft + 28
	fu = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = fu
	xA = ft + 24
	VJ = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(J))) = VJ
	xB = -1
	VK = Fn4148(m, J, ch)
	a = m.M
	if VK == xB {
		xF = xB
		goto fU
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = k2
	xC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(xz))) = xC
	if xC <= fu {
		goto fV
	}
	xD = fu
	k3 = k2 + fu<<2
fW:
	*(*int32)(unsafe.Add(a, uint32(k3))) = -111
	xE = xD + 1
	VL = *(*int32)(unsafe.Add(a, uint32(ft+28)))
	if xE < VL {
		xD = xE
		k3 = k3 + 4
		goto fW
	}
fV:
	VM = *(*int32)(unsafe.Add(a, uint32(ft+16)))
	*(*int32)(unsafe.Add(a, uint32(k2+ch<<2))) = VM
	xF = 0
fU:
	m.G0 = J + 16
	if xF == -1 {
		k = -1
		goto e
	}
	VN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	k4 = *(*int32)(unsafe.Add(a, uint32(VN+28)))
	aqn = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aqn
	aqo = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aqo
	fv = -1
	xG = b + 1144
	VO = m.G0
	xH = 16
	aZ = VO - xH
	m.G0 = aZ
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 429496729644
	xI = k4 + 8
	aqp = *(*int64)(unsafe.Add(a, uint32(xI)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = aqp
	k5 = k4 + xH
	VP = *(*int32)(unsafe.Add(a, uint32(k5)))
	VQ = Fn4148(m, aZ, VP+1)
	a = m.M
	if VQ == fv {
		k6 = fv
		goto a7
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(xI))) = xJ
	VR = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	*(*int32)(unsafe.Add(a, uint32(k4+12))) = VR
	xK = *(*int32)(unsafe.Add(a, uint32(k5)))
	xL = xK + 1
	*(*int32)(unsafe.Add(a, uint32(k5))) = xL
	if xL == 0 {
		k6 = fv
		goto a7
	}
	fw = xJ + xK*44
	*(*int32)(unsafe.Add(a, uint32(fw))) = 68
	*(*int32)(unsafe.Add(a, uint32(fw+4))) = c8
	aqq = *(*int64)(unsafe.Add(a, uint32(xG)))
	*(*int64)(unsafe.Add(a, uint32(fw+8))) = aqq
	aqr = *(*int64)(unsafe.Add(a, uint32(xG)+8))
	*(*int64)(unsafe.Add(a, uint32(fw+16))) = aqr
	k6 = 0
a7:
	m.G0 = aZ + 16
	if k6 == -1 {
		k = fv
		goto e
	}
	VS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	k7 = *(*int32)(unsafe.Add(a, uint32(VS+28)))
	fx = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	VT = *(*int32)(unsafe.Add(a, uint32(fx+24)))
	VU = *(*int32)(unsafe.Add(a, uint32(fx+32)))
	VV = *(*int32)(unsafe.Add(a, uint32(fx+20)))
	VW = *(*int32)(unsafe.Add(a, uint32(fx+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = VW
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = VV
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = VU
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = VT
	aqs = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aqs
	aqt = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aqt
	fy = -1
	xM = b + 1128
	VX = m.G0
	xN = 16
	a0 = VX - xN
	m.G0 = a0
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 429496729644
	xO = k7 + 8
	aqu = *(*int64)(unsafe.Add(a, uint32(xO)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = aqu
	k8 = k7 + xN
	VY = *(*int32)(unsafe.Add(a, uint32(k8)))
	VZ = Fn4148(m, a0, VY+1)
	a = m.M
	if VZ == fy {
		k9 = fy
		goto a8
	}
	xP = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = xP
	V0 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(k7+12))) = V0
	xQ = *(*int32)(unsafe.Add(a, uint32(k8)))
	xR = xQ + 1
	*(*int32)(unsafe.Add(a, uint32(k8))) = xR
	if xR == 0 {
		k9 = fy
		goto a8
	}
	fz = xP + xQ*44
	*(*int32)(unsafe.Add(a, uint32(fz))) = 25
	*(*int32)(unsafe.Add(a, uint32(fz+4))) = 0
	aqv = *(*int64)(unsafe.Add(a, uint32(xM)))
	*(*int64)(unsafe.Add(a, uint32(fz+8))) = aqv
	aqw = *(*int64)(unsafe.Add(a, uint32(xM)+8))
	*(*int64)(unsafe.Add(a, uint32(fz+16))) = aqw
	k9 = 0
a8:
	m.G0 = a0 + 16
	if k9 == -1 {
		k = fy
		goto e
	}
	V1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fA = *(*int32)(unsafe.Add(a, uint32(V1+28)))
	V2 = m.G0
	K = V2 - 16
	m.G0 = K
	xS = fA + 28
	fB = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = fB
	xT = fA + 24
	V3 = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(K))) = V3
	xU = -1
	V4 = Fn4148(m, K, fo)
	a = m.M
	if V4 == xU {
		xY = xU
		goto fX
	}
	la = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = la
	xV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xV
	if xV <= fB {
		goto fY
	}
	xW = fB
	lb = la + fB<<2
fZ:
	*(*int32)(unsafe.Add(a, uint32(lb))) = -111
	xX = xW + 1
	V5 = *(*int32)(unsafe.Add(a, uint32(fA+28)))
	if xX < V5 {
		xW = xX
		lb = lb + 4
		goto fZ
	}
fY:
	V6 = *(*int32)(unsafe.Add(a, uint32(fA+16)))
	*(*int32)(unsafe.Add(a, uint32(la+fo<<2))) = V6
	xY = 0
fX:
	m.G0 = K + 16
	if xY == -1 {
		k = -1
		goto e
	}
	xZ = -1
	V7 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	V8 = Fn4150(m, l0, V7)
	a = m.M
	if V8 == xZ {
		k = xZ
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if fC == 0 {
		goto a9
	}
	V9 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if V9 < 1 {
		goto a9
	}
	lc = fC + 8
	x0 = 0
f0:
	x1 = -1
	Wa = *(*int32)(unsafe.Add(a, uint32(lc)))
	Wb = Fn4179(m, l0, Wa)
	a = m.M
	if Wb == x1 {
		k = x1
		goto e
	}
	x2 = x0 + 1
	Wc = *(*int32)(unsafe.Add(a, uint32(fC)))
	if x2 < Wc {
		lc = lc + 4
		x0 = x2
		goto f0
	}
a9:
	Wd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ld = *(*int32)(unsafe.Add(a, uint32(Wd+28)))
	We = 0
	aqx = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aqx
	aqy = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aqy
	fD = -1
	x3 = b + 1112
	Wf = m.G0
	x4 = 16
	a1 = Wf - x4
	m.G0 = a1
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 429496729644
	x5 = ld + 8
	aqz = *(*int64)(unsafe.Add(a, uint32(x5)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = aqz
	le = ld + x4
	Wg = *(*int32)(unsafe.Add(a, uint32(le)))
	Wh = Fn4148(m, a1, Wg+1)
	a = m.M
	if Wh == fD {
		lf = fD
		goto ba
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x6
	Wi = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(ld+12))) = Wi
	x7 = *(*int32)(unsafe.Add(a, uint32(le)))
	x8 = x7 + 1
	*(*int32)(unsafe.Add(a, uint32(le))) = x8
	if x8 == 0 {
		lf = fD
		goto ba
	}
	fE = x6 + x7*44
	*(*int32)(unsafe.Add(a, uint32(fE))) = 257
	*(*int32)(unsafe.Add(a, uint32(fE+4))) = ch
	aqA = *(*int64)(unsafe.Add(a, uint32(x3)))
	*(*int64)(unsafe.Add(a, uint32(fE+8))) = aqA
	aqB = *(*int64)(unsafe.Add(a, uint32(x3)+8))
	*(*int64)(unsafe.Add(a, uint32(fE+16))) = aqB
	lf = 0
ba:
	m.G0 = a1 + 16
	if lf == -1 {
		k = fD
		goto e
	}
	Wj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fF = *(*int32)(unsafe.Add(a, uint32(Wj+28)))
	Wk = m.G0
	L = Wk - 16
	m.G0 = L
	x9 = fF + 28
	fG = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = fG
	ya = fF + 24
	Wl = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(L))) = Wl
	yb = -1
	Wm = Fn4148(m, L, c8)
	a = m.M
	if Wm == yb {
		yf = yb
		goto f1
	}
	lg = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = lg
	yc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(x9))) = yc
	if yc <= fG {
		goto f2
	}
	yd = fG
	lh = lg + fG<<2
f3:
	*(*int32)(unsafe.Add(a, uint32(lh))) = -111
	ye = yd + 1
	Wn = *(*int32)(unsafe.Add(a, uint32(fF+28)))
	if ye < Wn {
		yd = ye
		lh = lh + 4
		goto f3
	}
f2:
	Wo = *(*int32)(unsafe.Add(a, uint32(fF+16)))
	*(*int32)(unsafe.Add(a, uint32(lg+c8<<2))) = Wo
	yf = 0
f1:
	m.G0 = L + 16
	if yf == -1 {
		k = -1
		goto e
	}
	Wp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	li = *(*int32)(unsafe.Add(a, uint32(Wp+28)))
	Wq = 0
	aqC = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aqC
	aqD = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aqD
	fH = -1
	yg = b + 1096
	Wr = m.G0
	yh = 16
	a2 = Wr - yh
	m.G0 = a2
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 429496729644
	yi = li + 8
	aqE = *(*int64)(unsafe.Add(a, uint32(yi)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = aqE
	lj = li + yh
	Ws = *(*int32)(unsafe.Add(a, uint32(lj)))
	Wt = Fn4148(m, a2, Ws+1)
	a = m.M
	if Wt == fH {
		lk = fH
		goto bb
	}
	yj = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yj
	Wu = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(li+12))) = Wu
	yk = *(*int32)(unsafe.Add(a, uint32(lj)))
	yl = yk + 1
	*(*int32)(unsafe.Add(a, uint32(lj))) = yl
	if yl == 0 {
		lk = fH
		goto bb
	}
	fI = yj + yk*44
	*(*int32)(unsafe.Add(a, uint32(fI))) = 9
	*(*int32)(unsafe.Add(a, uint32(fI+4))) = Wq
	aqF = *(*int64)(unsafe.Add(a, uint32(yg)))
	*(*int64)(unsafe.Add(a, uint32(fI+8))) = aqF
	aqG = *(*int64)(unsafe.Add(a, uint32(yg)+8))
	*(*int64)(unsafe.Add(a, uint32(fI+16))) = aqG
	lk = 0
bb:
	m.G0 = a2 + 16
	if lk == -1 {
		k = fH
		goto e
	}
	Wv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ll = *(*int32)(unsafe.Add(a, uint32(Wv+28)))
	Ww = 0
	aqH = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aqH
	aqI = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aqI
	fJ = -1
	ym = b + 1080
	Wx = m.G0
	yn = 16
	a3 = Wx - yn
	m.G0 = a3
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 429496729644
	yo = ll + 8
	aqJ = *(*int64)(unsafe.Add(a, uint32(yo)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = aqJ
	lm = ll + yn
	Wy = *(*int32)(unsafe.Add(a, uint32(lm)))
	Wz = Fn4148(m, a3, Wy+1)
	a = m.M
	if Wz == fJ {
		ln = fJ
		goto bc
	}
	yp = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yp
	WA = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(ll+12))) = WA
	yq = *(*int32)(unsafe.Add(a, uint32(lm)))
	yr = yq + 1
	*(*int32)(unsafe.Add(a, uint32(lm))) = yr
	if yr == 0 {
		ln = fJ
		goto bc
	}
	fK = yp + yq*44
	*(*int32)(unsafe.Add(a, uint32(fK))) = 28
	*(*int32)(unsafe.Add(a, uint32(fK+4))) = Ww
	aqK = *(*int64)(unsafe.Add(a, uint32(ym)))
	*(*int64)(unsafe.Add(a, uint32(fK+8))) = aqK
	aqL = *(*int64)(unsafe.Add(a, uint32(ym)+8))
	*(*int64)(unsafe.Add(a, uint32(fK+16))) = aqL
	ln = 0
bc:
	m.G0 = a3 + 16
	if ln == -1 {
		k = fJ
		goto e
	}
	WB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ys = WB + 36
	WC = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(ys))) = WC + -1
	fL = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if fL == 0 {
		goto bd
	}
	WD = *(*int32)(unsafe.Add(a, uint32(fL)))
	if WD < 1 {
		goto bd
	}
	lo = fL + 8
	yt = 0
f4:
	yu = -1
	WE = *(*int32)(unsafe.Add(a, uint32(lo)))
	WF = Fn4179(m, l0, WE)
	a = m.M
	if WF == yu {
		k = yu
		goto e
	}
	yv = yt + 1
	WG = *(*int32)(unsafe.Add(a, uint32(fL)))
	if yv < WG {
		lo = lo + 4
		yt = yv
		goto f4
	}
bd:
	WH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fM = *(*int32)(unsafe.Add(a, uint32(WH+28)))
	WI = m.G0
	N = WI - 16
	m.G0 = N
	yw = fM + 28
	fN = *(*int32)(unsafe.Add(a, uint32(yw)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = fN
	yx = fM + 24
	WJ = *(*int32)(unsafe.Add(a, uint32(yx)))
	*(*int32)(unsafe.Add(a, uint32(N))) = WJ
	yy = -1
	WK = Fn4148(m, N, c9)
	a = m.M
	if WK == yy {
		yC = yy
		goto f5
	}
	lp = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(yx))) = lp
	yz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(yw))) = yz
	if yz <= fN {
		goto f6
	}
	yA = fN
	lq = lp + fN<<2
f7:
	*(*int32)(unsafe.Add(a, uint32(lq))) = -111
	yB = yA + 1
	WL = *(*int32)(unsafe.Add(a, uint32(fM+28)))
	if yB < WL {
		yA = yB
		lq = lq + 4
		goto f7
	}
f6:
	WM = *(*int32)(unsafe.Add(a, uint32(fM+16)))
	*(*int32)(unsafe.Add(a, uint32(lp+c9<<2))) = WM
	yC = 0
f5:
	m.G0 = N + 16
	if yC == -1 {
		goto f8
	}
	yD = 0
f9:
	k = yD
e:
	WN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	yE = WN + 44
	WO = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = WO + -1
	c = k
	goto a
dY:
	TE = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = TE
	TF = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = TF
	TG = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = TG
	TH = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = TH
	ce = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	TI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	vL = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if vL == 0 {
		goto ga
	}
	vM = -1
	TJ = Fn4150(m, l0, vL)
	a = m.M
	if TJ == vM {
		c = vM
		goto a
	}
	vN = -1
	TK = Fn4150(m, l0, ce)
	a = m.M
	if TK == vN {
		c = vN
		goto a
	}
ga:
	vO = *(*int32)(unsafe.Add(a, uint32(ce)))
	switch vO + -23 {
	case 0:
		goto gb
	case 1:
		goto gc
	default:
		goto eD
	case 3:
		goto gd
	}
dX:
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	jD = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = jD
	cK = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = cK
	tl = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = tl
	jE = *(*int32)(unsafe.Add(a, uint32(g+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = jE
	tm = *(*int32)(unsafe.Add(a, uint32(g)))
	switch tm + -23 {
	case 0:
		goto ge
	case 1:
		goto gf
	default:
	case 3:
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = tm
	Ss = *(*int32)(unsafe.Add(a, _consts[6]))
	St = Fn4454(m, Ss, 16790079, b+544)
	a = m.M
	c = -1
	goto a
dV:
	ta = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ta != 0 {
		goto gh
	}
	et = 0
gi:
	tb = -1
	Q3 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Q4 = Fn4150(m, l0, Q3)
	a = m.M
	if Q4 == tb {
		c = tb
		goto a
	}
	if et < 1 {
		goto d
	}
	jy = 8
	jz = 0
gj:
	if et+-1 <= jz {
		goto gk
	}
	Q5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jA = *(*int32)(unsafe.Add(a, uint32(Q5+28)))
	Q6 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	Q7 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Q8 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Q9 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = Q9
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = Q8
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = Q7
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = Q6
	anJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = anJ
	anK = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = anK
	eu = -1
	tc = 1
	td = b + 528
	Ra = m.G0
	te = 16
	ay = Ra - te
	m.G0 = ay
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 429496729644
	tf = jA + 8
	anL = *(*int64)(unsafe.Add(a, uint32(tf)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = anL
	jB = jA + te
	Rb = *(*int32)(unsafe.Add(a, uint32(jB)))
	Rc = Fn4148(m, ay, Rb+tc)
	a = m.M
	if Rc == eu {
		jC = eu
		goto be
	}
	tg = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = tg
	Rd = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(jA+12))) = Rd
	th = *(*int32)(unsafe.Add(a, uint32(jB)))
	ti = th + 1
	*(*int32)(unsafe.Add(a, uint32(jB))) = ti
	if ti == 0 {
		jC = eu
		goto be
	}
	ev = tg + th*44
	*(*int32)(unsafe.Add(a, uint32(ev))) = 57
	*(*int32)(unsafe.Add(a, uint32(ev+4))) = tc
	anM = *(*int64)(unsafe.Add(a, uint32(td)))
	*(*int64)(unsafe.Add(a, uint32(ev+8))) = anM
	anN = *(*int64)(unsafe.Add(a, uint32(td)+8))
	*(*int64)(unsafe.Add(a, uint32(ev+16))) = anN
	jC = 0
be:
	m.G0 = ay + 16
	if jC == -1 {
		c = eu
		goto a
	}
gk:
	tj = -1
	Re = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Rf = *(*int32)(unsafe.Add(a, uint32(Re+jy)))
	Rg = Fn4150(m, l0, Rf)
	a = m.M
	if Rg == tj {
		c = tj
		goto a
	}
	tk = jz + 1
	if et == tk {
		goto d
	}
	jy = jy + 4
	jz = tk
	goto gj
dU:
	es = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if es == 0 {
		goto d
	}
	QY = *(*int32)(unsafe.Add(a, uint32(es)))
	if QY < 1 {
		goto d
	}
	jx = es + 8
	s7 = 0
gl:
	s8 = -1
	QZ = *(*int32)(unsafe.Add(a, uint32(jx)))
	Q0 = Fn4150(m, l0, QZ)
	a = m.M
	if Q0 == s8 {
		c = s8
		goto a
	}
	s9 = s7 + 1
	Q1 = *(*int32)(unsafe.Add(a, uint32(es)))
	if Q1 <= s9 {
		goto d
	}
	jx = jx + 4
	s7 = s9
	goto gl
dT:
	PZ = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = PZ
	P0 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = P0
	P1 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = P1
	P2 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = P2
	sl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if sl != 0 {
		goto gm
	}
	cc = 0
gn:
	P4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	sm = *(*int32)(unsafe.Add(a, uint32(P4)))
	jg = *(*int32)(unsafe.Add(a, uint32(sm+40)))
	if base.B2i32(uint32(jg) < 7)&int32(base.Ui32(int32(89))>>(uint(jg&255)%32))|base.B2i32(jg == 5) != 0 {
		goto gp
	}
	am9 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am9
	ana = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ana
	ej = b + 416
	jh = 0
	P5 = m.G0
	ji = P5 - 16
	m.G0 = ji
	*(*int32)(unsafe.Add(a, uint32(ji)+12)) = jh
	cF = Fn3324(m, 16855650, jh)
	a = m.M
	if cF == jh {
		goto aa
	}
	P6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	P7 = *(*int32)(unsafe.Add(a, uint32(ej)))
	P8 = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	sn = 1
	P9 = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	Qa = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	Fn4522(m, cF, P6, P7, P8+sn, P9, Qa+sn)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < so {
		goto aa
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = sp
	if sp != 0 {
		goto aa
	}
	Fn2323(m, cF)
	a = m.M
aa:
	m.G0 = ji + 16
	c = -1
	goto a
dW:
	H = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = H
	Ph = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = Ph
	Pi = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = Pi
	Pj = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = Pj
	ef = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ef != 0 {
		goto gq
	}
	rX = 4
	Pk = *(*int32)(unsafe.Add(a, uint32(l1+rX)))
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk+rX)))
	pT = Pl
	goto az
dS:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if ap == 0 {
		goto gr
	}
	qF = ap + 8
	qG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if qG < 1 {
		qM = qG
		goto bf
	}
	qH = 0
	iE = qF
gs:
	qI = -1
	Nf = *(*int32)(unsafe.Add(a, uint32(iE)))
	Ng = Fn4150(m, l0, Nf)
	a = m.M
	if Ng == qI {
		c = qI
		goto a
	}
	qJ = qH + 1
	qK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if qK <= qJ {
		qM = qK
		goto bf
	}
	qH = qJ
	iE = iE + 4
	goto gs
dQ:
	Ne = Fn4186(m, l0, l1, 0)
	a = m.M
	c = Ne
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = iG
	Nj = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = Nj
	Nk = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = Nk
	Nl = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = Nl
	d2 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if d2 == 0 {
		goto bg
	}
	Nm = *(*int32)(unsafe.Add(a, uint32(d2)))
	if Nm < 1 {
		goto bg
	}
	qN = l1 + 4
	Nn = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Nn
	qO = b + 160
	No = m.G0
	b8 = No - 48
	m.G0 = b8
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = qO
	qP = b8 + 12
	Fn3245(m, qP)
	a = m.M
	Np = Fn3325(m, qP, 16979632, qO)
	a = m.M
	if -1 < Np {
		goto gt
	}
	Fn3249(m, b8+12)
	a = m.M
	b9 = 0
gu:
	m.G0 = b8 + 48
	if b9 != 0 {
		goto gv
	}
	c = -1
	goto a
bf:
	iF = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if qM != 0 {
		goto gw
	}
	s = iF
	iG = iF
	goto ab
gr:
	qL = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	s = qL
	iG = qL
	goto ab
gw:
	Nh = *(*int32)(unsafe.Add(a, uint32(qF)))
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh+20)))
	s = Ni
	iG = iF
	goto ab
bh:
	O8 = m.G0
	t = O8 - 32
	m.G0 = t
	if ap == 0 {
		goto gx
	}
	rR = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if i3+-1 < rR {
		i5 = rR
		goto bi
	}
	i4 = i3<<2 + ap + 4
	rS = i3
gy:
	ee = *(*int32)(unsafe.Add(a, uint32(i4)))
	O9 = *(*int32)(unsafe.Add(a, uint32(ee+24)))
	Pa = *(*int32)(unsafe.Add(a, uint32(ee+32)))
	Pb = *(*int32)(unsafe.Add(a, uint32(ee+20)))
	Pc = *(*int32)(unsafe.Add(a, uint32(ee+28)))
	Pd = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = Pc
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Pb
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = Pa
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = O9
	amX = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = amX
	amY = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = amY
	rT = -1
	Pe = Fn5004(m, Pd, 50, 0, t)
	a = m.M
	if Pe == rT {
		i5 = rT
		goto bi
	}
	rU = rS + -1
	if 1 <= rU {
		i4 = i4 + -4
		rS = rU
		goto gy
	}
gx:
	i5 = 0
bi:
	m.G0 = t + 32
	if i5 == -1 {
		c = -1
		goto a
	}
	Pf = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	amZ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = amZ
	am0 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b))) = am0
	rV = -1
	Pg = Fn4173(m, l0, b, Pf, 2)
	a = m.M
	if Pg == rV {
		goto gz
	}
	rW = 0
gA:
	c = rW
	goto a
bg:
	rP = -1
	O4 = Fn4188(m, l0, l1, s)
	a = m.M
	if O4 == rP {
		c = rP
		goto a
	}
	O5 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	O6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	amV = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = amV
	amW = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = amW
	rQ = -1
	O7 = Fn4189(m, l0, b+16, 2, O6, 0, O5)
	a = m.M
	if O7 == rQ {
		c = rQ
		goto a
	}
	goto bh
gv:
	Nr = *(*int32)(unsafe.Add(a, uint32(qN)))
	Ns = m.G0
	d = Ns - 80
	m.G0 = d
	qQ = -1
	Nt = Fn4237(m, l0, b9, 6, d2, s, Nr, 0)
	a = m.M
	if Nt == qQ {
		iI = qQ
		goto bj
	}
	Nu = Fn4233(m, l0)
	a = m.M
	if Nu < 0 {
		goto B
	}
	Nv = Fn4266(m, l0)
	a = m.M
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(Nv+52))))
	if Nw&3 == 0 {
		goto gB
	}
	Nx = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = s
	M6 = -1
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = M6
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = M6
	amt = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = amt
	qR = 0
	Ny = Fn5004(m, Nx, 32, qR, d+48)
	a = m.M
	if Ny < qR {
		goto B
	}
	Nz = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = s
	M7 = -1
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = M7
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = M7
	amu = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = amu
	qS = 0
	NA = Fn5004(m, Nz, 29, qS, d+32)
	a = m.M
	if NA < qS {
		goto B
	}
gB:
	NB = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = s
	M8 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = M8
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = M8
	amv = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = amv
	iH = 0
	NC = Fn5004(m, NB, 128, iH, d+16)
	a = m.M
	if NC < iH {
		goto B
	}
	iI = iH
bj:
	m.G0 = d + 80
	qT = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < qT {
		goto bk
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = qU
	if qU != 0 {
		goto bk
	}
	Fn2323(m, b9)
	a = m.M
bk:
	qV = -1
	if iI == qV {
		c = qV
		goto a
	}
	qW = -1
	ND = Fn4187(m, l0, d2)
	a = m.M
	if qW < ND {
		goto gC
	}
	NE = Fn4477(m)
	a = m.M
	NF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if NF != 1 {
		C = 0
		goto bl
	}
	NG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d3 = *(*int32)(unsafe.Add(a, uint32(NG+28)))
	qX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < qX {
		C = d3
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = qX + 1
	C = d3
bl:
	iJ = l0 + 48
	NH = *(*int32)(unsafe.Add(a, uint32(iJ)))
	Fn4239(m, NH)
	a = m.M
	qY = l0 + 52
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	NI = *(*int32)(unsafe.Add(a, uint32(qZ+8)))
	iK = NI + -1
	if iK < 0 {
		goto gD
	}
	NJ = *(*int32)(unsafe.Add(a, uint32(qZ+12)))
	NK = *(*int32)(unsafe.Add(a, uint32(NJ+iK<<2)))
	NL = Fn928(m, NK, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iJ))) = NL
	NM = *(*int32)(unsafe.Add(a, uint32(qY)))
	NN = Fn515(m, NM, iK)
	a = m.M
	if -1 < NN {
		goto gE
	}
	Fn4471(m, 16867495, 0)
	a = m.M
gE:
	if C == 0 {
		goto C
	}
	NO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	NP = *(*int32)(unsafe.Add(a, uint32(NO+28)))
	NQ = Fn5008(m, NP, C)
	a = m.M
	if -1 < NQ {
		goto bm
	}
	Fn4471(m, 16912141, 0)
	a = m.M
bm:
	q1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < q1 {
		goto C
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = q2
	if q2 != 0 {
		goto C
	}
	Fn2323(m, C)
	a = m.M
C:
	Fn4456(m, NE)
	a = m.M
	c = qW
	goto a
gt:
	Nq = Fn3264(m, b8+12)
	a = m.M
	b9 = Nq
	goto gu
B:
	Fn4241(m, l0)
	a = m.M
	iI = -1
	goto bj
gC:
	amw = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = amw
	amx = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = amx
	NR = Fn4173(m, l0, b+144, 19697832, 2)
	a = m.M
	if NR <= -1 {
		goto w
	}
	q3 = -1
	NS = Fn4188(m, l0, l1, s)
	a = m.M
	if q3 < NS {
		goto gF
	}
	NT = Fn4477(m)
	a = m.M
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if NU != 1 {
		D = 0
		goto bn
	}
	NV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d4 = *(*int32)(unsafe.Add(a, uint32(NV+28)))
	q4 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < q4 {
		D = d4
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = q4 + 1
	D = d4
bn:
	iL = l0 + 48
	NW = *(*int32)(unsafe.Add(a, uint32(iL)))
	Fn4239(m, NW)
	a = m.M
	q5 = l0 + 52
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	NX = *(*int32)(unsafe.Add(a, uint32(q6+8)))
	iM = NX + -1
	if iM < 0 {
		goto gG
	}
	NY = *(*int32)(unsafe.Add(a, uint32(q6+12)))
	NZ = *(*int32)(unsafe.Add(a, uint32(NY+iM<<2)))
	N0 = Fn928(m, NZ, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iL))) = N0
	N1 = *(*int32)(unsafe.Add(a, uint32(q5)))
	N2 = Fn515(m, N1, iM)
	a = m.M
	if -1 < N2 {
		goto gH
	}
	Fn4471(m, 16867495, 0)
	a = m.M
gH:
	if D == 0 {
		goto D
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	N4 = *(*int32)(unsafe.Add(a, uint32(N3+28)))
	N5 = Fn5008(m, N4, D)
	a = m.M
	if -1 < N5 {
		goto bo
	}
	Fn4471(m, 16912141, 0)
	a = m.M
bo:
	q8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < q8 {
		goto D
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = q9
	if q9 != 0 {
		goto D
	}
	Fn2323(m, D)
	a = m.M
D:
	Fn4456(m, NT)
	a = m.M
	c = q3
	goto a
gD:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(iJ))) = q0
	if C == q0 {
		goto C
	}
	goto bm
gF:
	amy = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = amy
	amz = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = amz
	N6 = Fn4173(m, l0, b+128, 19697832, 1)
	a = m.M
	if N6 <= -1 {
		goto w
	}
	N7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	iN = *(*int32)(unsafe.Add(a, uint32(N7+28)))
	amA = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = amA
	amB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = amB
	d5 = -1
	ra = b + 112
	N8 = m.G0
	rb = 16
	aq = N8 - rb
	m.G0 = aq
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 429496729644
	rc = iN + 8
	amC = *(*int64)(unsafe.Add(a, uint32(rc)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = amC
	iO = iN + rb
	N9 = *(*int32)(unsafe.Add(a, uint32(iO)))
	Oa = Fn4148(m, aq, N9+1)
	a = m.M
	if Oa == d5 {
		iP = d5
		goto bp
	}
	rd = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = rd
	Ob = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(iN+12))) = Ob
	re = *(*int32)(unsafe.Add(a, uint32(iO)))
	rf = re + 1
	*(*int32)(unsafe.Add(a, uint32(iO))) = rf
	if rf == 0 {
		iP = d5
		goto bp
	}
	d6 = rd + re*44
	*(*int32)(unsafe.Add(a, uint32(d6))) = 51
	*(*int32)(unsafe.Add(a, uint32(d6+4))) = 10
	amD = *(*int64)(unsafe.Add(a, uint32(ra)))
	*(*int64)(unsafe.Add(a, uint32(d6+8))) = amD
	amE = *(*int64)(unsafe.Add(a, uint32(ra)+8))
	*(*int64)(unsafe.Add(a, uint32(d6+16))) = amE
	iP = 0
bp:
	m.G0 = aq + 16
	if -1 < iP {
		goto gI
	}
	Oc = Fn4477(m)
	a = m.M
	Od = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if Od != 1 {
		E = 0
		goto bq
	}
	Oe = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d7 = *(*int32)(unsafe.Add(a, uint32(Oe+28)))
	rg = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < rg {
		E = d7
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = rg + 1
	E = d7
bq:
	iQ = l0 + 48
	Of = *(*int32)(unsafe.Add(a, uint32(iQ)))
	Fn4239(m, Of)
	a = m.M
	rh = l0 + 52
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	Og = *(*int32)(unsafe.Add(a, uint32(ri+8)))
	iR = Og + -1
	if iR < 0 {
		goto gJ
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(ri+12)))
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh+iR<<2)))
	Oj = Fn928(m, Oi, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iQ))) = Oj
	Ok = *(*int32)(unsafe.Add(a, uint32(rh)))
	Ol = Fn515(m, Ok, iR)
	a = m.M
	if -1 < Ol {
		goto gK
	}
	Fn4471(m, 16867495, 0)
	a = m.M
gK:
	if E == 0 {
		goto E
	}
	Om = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	On = *(*int32)(unsafe.Add(a, uint32(Om+28)))
	Oo = Fn5008(m, On, E)
	a = m.M
	if -1 < Oo {
		goto br
	}
	Fn4471(m, 16912141, 0)
	a = m.M
br:
	rk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < rk {
		goto E
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = rl
	if rl != 0 {
		goto E
	}
	Fn2323(m, E)
	a = m.M
E:
	Fn4456(m, Oc)
	a = m.M
	c = d5
	goto a
gG:
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(iL))) = q7
	if D == q7 {
		goto D
	}
	goto bo
gI:
	amF = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = amF
	amG = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = amG
	rm = 19697624
	Op = Fn4173(m, l0, b+96, rm, 2)
	a = m.M
	if Op <= -1 {
		goto w
	}
	Oq = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	Or = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	amH = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = amH
	amI = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = amI
	iS = -1
	Os = Fn4189(m, l0, b+80, 2, Or, rm, Oq)
	a = m.M
	if iS < Os {
		goto gL
	}
	Ot = Fn4477(m)
	a = m.M
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if Ou != 1 {
		F = 0
		goto bs
	}
	Ov = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d8 = *(*int32)(unsafe.Add(a, uint32(Ov+28)))
	rn = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < rn {
		F = d8
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = rn + 1
	F = d8
bs:
	iT = l0 + 48
	Ow = *(*int32)(unsafe.Add(a, uint32(iT)))
	Fn4239(m, Ow)
	a = m.M
	ro = l0 + 52
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	Ox = *(*int32)(unsafe.Add(a, uint32(rp+8)))
	iU = Ox + -1
	if iU < 0 {
		goto gM
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(rp+12)))
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy+iU<<2)))
	OA = Fn928(m, Oz, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iT))) = OA
	OB = *(*int32)(unsafe.Add(a, uint32(ro)))
	OC = Fn515(m, OB, iU)
	a = m.M
	if -1 < OC {
		goto gN
	}
	Fn4471(m, 16867495, 0)
	a = m.M
gN:
	if F == 0 {
		goto F
	}
	OD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	OE = *(*int32)(unsafe.Add(a, uint32(OD+28)))
	OF = Fn5008(m, OE, F)
	a = m.M
	if -1 < OF {
		goto bt
	}
	Fn4471(m, 16912141, 0)
	a = m.M
bt:
	rr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < rr {
		goto F
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = rs
	if rs != 0 {
		goto F
	}
	Fn2323(m, F)
	a = m.M
F:
	Fn4456(m, Ot)
	a = m.M
	c = iS
	goto a
gJ:
	rj = 0
	*(*int32)(unsafe.Add(a, uint32(iQ))) = rj
	if E == rj {
		goto E
	}
	goto br
gL:
	rt = 0
	cD = Fn4274(m, l0, rt)
	a = m.M
	OG = Fn4477(m)
	a = m.M
	OH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if OH != 1 {
		G = rt
		goto bu
	}
	OI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d9 = *(*int32)(unsafe.Add(a, uint32(OI+28)))
	ru = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ru {
		G = d9
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = ru + 1
	G = d9
bu:
	iV = l0 + 48
	OJ = *(*int32)(unsafe.Add(a, uint32(iV)))
	Fn4239(m, OJ)
	a = m.M
	rv = l0 + 52
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	OK = *(*int32)(unsafe.Add(a, uint32(rw+8)))
	iW = OK + -1
	if iW < 0 {
		goto gO
	}
	OL = *(*int32)(unsafe.Add(a, uint32(rw+12)))
	OM = *(*int32)(unsafe.Add(a, uint32(OL+iW<<2)))
	ON = Fn928(m, OM, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iV))) = ON
	OO = *(*int32)(unsafe.Add(a, uint32(rv)))
	OP = Fn515(m, OO, iW)
	a = m.M
	if -1 < OP {
		goto gP
	}
	Fn4471(m, 16867495, 0)
	a = m.M
gP:
	if G == 0 {
		goto G
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	OR = *(*int32)(unsafe.Add(a, uint32(OQ+28)))
	OS = Fn5008(m, OR, G)
	a = m.M
	if -1 < OS {
		goto bv
	}
	Fn4471(m, 16912141, 0)
	a = m.M
bv:
	ry = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ry {
		goto G
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = rz
	if rz != 0 {
		goto G
	}
	Fn2323(m, G)
	a = m.M
G:
	Fn4456(m, OG)
	a = m.M
	if cD == 0 {
		c = iS
		goto a
	}
	amJ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = amJ
	amK = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = amK
	OT = Fn4190(m, l0, b+64, cD, 0)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rA {
		goto bw
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rB
	if rB != 0 {
		goto bw
	}
	Fn2323(m, cD)
	a = m.M
bw:
	rC = -1
	if OT == rC {
		c = rC
		goto a
	}
	OU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	iX = *(*int32)(unsafe.Add(a, uint32(OU+28)))
	amL = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = amL
	amM = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = amM
	ea = -1
	rD = b + 48
	OV = m.G0
	rE = 16
	ar = OV - rE
	m.G0 = ar
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 429496729644
	rF = iX + 8
	amN = *(*int64)(unsafe.Add(a, uint32(rF)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = amN
	iY = iX + rE
	OW = *(*int32)(unsafe.Add(a, uint32(iY)))
	OX = Fn4148(m, ar, OW+1)
	a = m.M
	if OX == ea {
		iZ = ea
		goto bx
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rG
	OY = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(iX+12))) = OY
	rH = *(*int32)(unsafe.Add(a, uint32(iY)))
	rI = rH + 1
	*(*int32)(unsafe.Add(a, uint32(iY))) = rI
	if rI == 0 {
		iZ = ea
		goto bx
	}
	eb = rG + rH*44
	*(*int32)(unsafe.Add(a, uint32(eb))) = 31
	*(*int32)(unsafe.Add(a, uint32(eb+4))) = 0
	amO = *(*int64)(unsafe.Add(a, uint32(rD)))
	*(*int64)(unsafe.Add(a, uint32(eb+8))) = amO
	amP = *(*int64)(unsafe.Add(a, uint32(rD)+8))
	*(*int64)(unsafe.Add(a, uint32(eb+16))) = amP
	iZ = 0
bx:
	m.G0 = ar + 16
	if iZ == -1 {
		c = ea
		goto a
	}
	OZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	i0 = *(*int32)(unsafe.Add(a, uint32(OZ+28)))
	amQ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = amQ
	amR = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = amR
	ec = -1
	rJ = b + 32
	O0 = m.G0
	rK = 16
	as = O0 - rK
	m.G0 = as
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 429496729644
	rL = i0 + 8
	amS = *(*int64)(unsafe.Add(a, uint32(rL)))
	*(*int64)(unsafe.Add(a, uint32(as))) = amS
	i1 = i0 + rK
	O1 = *(*int32)(unsafe.Add(a, uint32(i1)))
	O2 = Fn4148(m, as, O1+1)
	a = m.M
	if O2 == ec {
		i2 = ec
		goto by
	}
	rM = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rM
	O3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(i0+12))) = O3
	rN = *(*int32)(unsafe.Add(a, uint32(i1)))
	rO = rN + 1
	*(*int32)(unsafe.Add(a, uint32(i1))) = rO
	if rO == 0 {
		i2 = ec
		goto by
	}
	ed = rM + rN*44
	*(*int32)(unsafe.Add(a, uint32(ed))) = 50
	*(*int32)(unsafe.Add(a, uint32(ed+4))) = 0
	amT = *(*int64)(unsafe.Add(a, uint32(rJ)))
	*(*int64)(unsafe.Add(a, uint32(ed+8))) = amT
	amU = *(*int64)(unsafe.Add(a, uint32(rJ)+8))
	*(*int64)(unsafe.Add(a, uint32(ed+16))) = amU
	i2 = 0
by:
	m.G0 = as + 16
	if i2 != -1 {
		goto bh
	}
	c = ec
	goto a
gM:
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(iT))) = rq
	if F == rq {
		goto F
	}
	goto bt
gO:
	rx = 0
	*(*int32)(unsafe.Add(a, uint32(iV))) = rx
	if G == rx {
		goto G
	}
	goto bv
gz:
	rW = rV
	goto gA
gq:
	rY = 4
	Pm = *(*int32)(unsafe.Add(a, uint32(l1+rY)))
	eg = *(*int32)(unsafe.Add(a, uint32(Pm+rY)))
	Pn = *(*int32)(unsafe.Add(a, uint32(ef)))
	if Pn < 1 {
		pT = eg
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eg
	rZ = b + 400
	Po = m.G0
	ca = Po - 48
	m.G0 = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = rZ
	r0 = ca + 12
	Fn3245(m, r0)
	a = m.M
	Pp = Fn3325(m, r0, 16979632, rZ)
	a = m.M
	if -1 < Pp {
		goto gQ
	}
	Fn3249(m, ca+12)
	a = m.M
	cb = 0
gR:
	m.G0 = ca + 48
	if cb == 0 {
		c = -1
		goto a
	}
	r1 = 0
	Pr = m.G0
	e = Pr - 80
	m.G0 = e
	r2 = -1
	Ps = Fn4237(m, l0, cb, 6, ef, H, r1, r1)
	a = m.M
	if Ps == r2 {
		i7 = r2
		goto bz
	}
	Pt = Fn4233(m, l0)
	a = m.M
	if Pt < 0 {
		goto H
	}
	Pu = Fn4266(m, l0)
	a = m.M
	Pv = int32(*(*uint8)(unsafe.Add(a, uint32(Pu+52))))
	if Pv&3 == 0 {
		goto gS
	}
	Pw = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = H
	M9 = -1
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = M9
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = M9
	am1 = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = am1
	r3 = 0
	Px = Fn5004(m, Pw, 32, r3, e+48)
	a = m.M
	if Px < r3 {
		goto H
	}
	Py = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = H
	Na = -1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = Na
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = Na
	am2 = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = am2
	r4 = 0
	Pz = Fn5004(m, Py, 29, r4, e+32)
	a = m.M
	if Pz < r4 {
		goto H
	}
gS:
	PA = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = H
	Nb = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Nb
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = Nb
	am3 = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = am3
	i6 = 0
	PB = Fn5004(m, PA, 128, i6, e+16)
	a = m.M
	if PB < i6 {
		goto H
	}
	i7 = i6
bz:
	m.G0 = e + 80
	r5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < r5 {
		goto bA
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = r6
	if r6 != 0 {
		goto bA
	}
	Fn2323(m, cb)
	a = m.M
bA:
	i8 = -1
	if i7 == i8 {
		c = i8
		goto a
	}
	PC = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	cE = Fn4236(m, PC, eg, 1)
	a = m.M
	if cE != 0 {
		goto gT
	}
	i9 = -1
gU:
	if i9 < 0 {
		goto gV
	}
	PG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ja = *(*int32)(unsafe.Add(a, uint32(PG+28)))
	am4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am4
	am5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am5
	r9 = b + 384
	PH = m.G0
	sa = 16
	at = PH - sa
	m.G0 = at
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 429496729644
	sb = ja + 8
	am6 = *(*int64)(unsafe.Add(a, uint32(sb)))
	*(*int64)(unsafe.Add(a, uint32(at))) = am6
	jb = -1
	jc = ja + sa
	PI = *(*int32)(unsafe.Add(a, uint32(jc)))
	PJ = Fn4148(m, at, PI+1)
	a = m.M
	if PJ == jb {
		jd = jb
		goto bB
	}
	sc = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sc
	PK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(ja+12))) = PK
	sd = *(*int32)(unsafe.Add(a, uint32(jc)))
	se = sd + 1
	*(*int32)(unsafe.Add(a, uint32(jc))) = se
	if se == 0 {
		jd = jb
		goto bB
	}
	eh = sc + sd*44
	*(*int32)(unsafe.Add(a, uint32(eh))) = 81
	*(*int32)(unsafe.Add(a, uint32(eh+4))) = i9
	am7 = *(*int64)(unsafe.Add(a, uint32(r9)))
	*(*int64)(unsafe.Add(a, uint32(eh+8))) = am7
	am8 = *(*int64)(unsafe.Add(a, uint32(r9)+8))
	*(*int64)(unsafe.Add(a, uint32(eh+16))) = am8
	jd = 0
bB:
	m.G0 = at + 16
	if jd != -1 {
		goto gW
	}
gV:
	PL = Fn4477(m)
	a = m.M
	PM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if PM != 1 {
		I = 0
		goto bC
	}
	PN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ei = *(*int32)(unsafe.Add(a, uint32(PN+28)))
	sf = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < sf {
		I = ei
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = sf + 1
	I = ei
bC:
	je = l0 + 48
	PO = *(*int32)(unsafe.Add(a, uint32(je)))
	Fn4239(m, PO)
	a = m.M
	sg = l0 + 52
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	PP = *(*int32)(unsafe.Add(a, uint32(sh+8)))
	jf = PP + -1
	if jf < 0 {
		goto gX
	}
	PQ = *(*int32)(unsafe.Add(a, uint32(sh+12)))
	PR = *(*int32)(unsafe.Add(a, uint32(PQ+jf<<2)))
	PS = Fn928(m, PR, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(je))) = PS
	PT = *(*int32)(unsafe.Add(a, uint32(sg)))
	PU = Fn515(m, PT, jf)
	a = m.M
	if -1 < PU {
		goto gY
	}
	Fn4471(m, 16867495, 0)
	a = m.M
gY:
	if I == 0 {
		goto I
	}
	PV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	PW = *(*int32)(unsafe.Add(a, uint32(PV+28)))
	PX = Fn5008(m, PW, I)
	a = m.M
	if -1 < PX {
		goto bD
	}
	Fn4471(m, 16912141, 0)
	a = m.M
bD:
	sj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < sj {
		goto I
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = sk
	if sk != 0 {
		goto I
	}
	Fn2323(m, I)
	a = m.M
I:
	Fn4456(m, PL)
	a = m.M
	c = i8
	goto a
gQ:
	Pq = Fn3264(m, ca+12)
	a = m.M
	cb = Pq
	goto gR
H:
	Fn4241(m, l0)
	a = m.M
	i7 = -1
	goto bz
gW:
	PY = Fn4187(m, l0, ef)
	a = m.M
	if PY <= -1 {
		goto w
	}
	Ld = 1
	Le = eg
	goto ar
gT:
	PD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	PE = *(*int32)(unsafe.Add(a, uint32(PD+728)))
	PF = Fn4234(m, PE, cE)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < r7 {
		goto bE
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = r8
	if r8 != 0 {
		goto bE
	}
	Fn2323(m, cE)
	a = m.M
bE:
	i9 = PF
	goto gU
gX:
	si = 0
	*(*int32)(unsafe.Add(a, uint32(je))) = si
	if I == si {
		goto I
	}
	goto bD
gm:
	P3 = *(*int32)(unsafe.Add(a, uint32(sl)))
	cc = base.B2i32(P3 != 22)
	goto gn
gp:
	cd = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cd == 0 {
		goto gZ
	}
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(sm+52))))
	sq = 3
	if Qb&sq != sq {
		goto g0
	}
	anb = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = anb
	anc = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = anc
	ek = b + 496
	jj = 0
	Qc = m.G0
	jk = Qc - 16
	m.G0 = jk
	*(*int32)(unsafe.Add(a, uint32(jk)+12)) = jj
	cG = Fn3324(m, 16837528, jj)
	a = m.M
	if cG == jj {
		goto ac
	}
	Qd = *(*int32)(unsafe.Add(a, uint32(l0)))
	Qe = *(*int32)(unsafe.Add(a, uint32(ek)))
	Qf = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	sr = 1
	Qg = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	Qh = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	Fn4522(m, cG, Qd, Qe, Qf+sr, Qg, Qh+sr)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ss {
		goto ac
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = st
	if st != 0 {
		goto ac
	}
	Fn2323(m, cG)
	a = m.M
ac:
	m.G0 = jk + 16
	c = -1
	goto a
bF:
	ep = b + 2232
	jt = 0
	QC = m.G0
	j = QC - 64
	m.G0 = j
	aw = Fn4245(m, l0)
	a = m.M
	if aw == jt {
		cH = jt
		goto J
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if sJ != 11 {
		goto g1
	}
	ann = *(*int64)(unsafe.Add(a, uint32(ep)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ann
	ano = *(*int64)(unsafe.Add(a, uint32(ep)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ano
	QD = Fn4243(m, l0, j, 16871752, 0)
	a = m.M
	cH = QD
J:
	m.G0 = j + 64
	if cH == -1 {
		c = -1
		goto a
	}
	sO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if sO != 0 {
		goto g2
	}
	anv = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = anv
	anw = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = anw
	sP = b + 448
	QM = m.G0
	cI = QM - 16
	m.G0 = cI
	sQ = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= sQ {
		goto g3
	}
	sT = -1
g4:
	m.G0 = cI + 16
	if sT != -1 {
		goto ad
	}
	c = -1
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = jp
	Qu = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = Qu
	Qv = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = Qv
	Qw = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = Qw
	Qx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jq = *(*int32)(unsafe.Add(a, uint32(Qx+28)))
	ani = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ani
	anj = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = anj
	en = -1
	sD = b + 480
	Qy = m.G0
	sE = 16
	av = Qy - sE
	m.G0 = av
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 429496729644
	sF = jq + 8
	ank = *(*int64)(unsafe.Add(a, uint32(sF)))
	*(*int64)(unsafe.Add(a, uint32(av))) = ank
	jr = jq + sE
	Qz = *(*int32)(unsafe.Add(a, uint32(jr)))
	QA = Fn4148(m, av, Qz+1)
	a = m.M
	if QA == en {
		js = en
		goto bG
	}
	sG = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sG
	QB = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(jq+12))) = QB
	sH = *(*int32)(unsafe.Add(a, uint32(jr)))
	sI = sH + 1
	*(*int32)(unsafe.Add(a, uint32(jr))) = sI
	if sI == 0 {
		js = en
		goto bG
	}
	eo = sG + sH*44
	*(*int32)(unsafe.Add(a, uint32(eo))) = 25
	*(*int32)(unsafe.Add(a, uint32(eo+4))) = 0
	anl = *(*int64)(unsafe.Add(a, uint32(sD)))
	*(*int64)(unsafe.Add(a, uint32(eo+8))) = anl
	anm = *(*int64)(unsafe.Add(a, uint32(sD)+8))
	*(*int64)(unsafe.Add(a, uint32(eo+16))) = anm
	js = 0
bG:
	m.G0 = av + 16
	if js == -1 {
		c = en
		goto a
	}
	goto bF
bH:
	jo = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	sC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if sC == 0 {
		jp = jo
		goto ae
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(sC+20)))
	if Qt == jo {
		goto bF
	}
	jp = jo
	goto ae
g5:
	Qk = *(*int32)(unsafe.Add(a, uint32(cd+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = Qk
	Ql = *(*int32)(unsafe.Add(a, uint32(cd+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = Ql
	sv = 28
	Qm = *(*int32)(unsafe.Add(a, uint32(cd+sv)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = Qm
	Qn = *(*int32)(unsafe.Add(a, uint32(cd+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = Qn
	Qo = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jl = *(*int32)(unsafe.Add(a, uint32(Qo+sv)))
	and = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = and
	ane = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ane
	el = -1
	sw = b + 512
	Qp = m.G0
	sx = 16
	au = Qp - sx
	m.G0 = au
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 429496729644
	sy = jl + 8
	anf = *(*int64)(unsafe.Add(a, uint32(sy)))
	*(*int64)(unsafe.Add(a, uint32(au))) = anf
	jm = jl + sx
	Qq = *(*int32)(unsafe.Add(a, uint32(jm)))
	Qr = Fn4148(m, au, Qq+1)
	a = m.M
	if Qr == el {
		jn = el
		goto bI
	}
	sz = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sz
	Qs = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(jl+12))) = Qs
	sA = *(*int32)(unsafe.Add(a, uint32(jm)))
	sB = sA + 1
	*(*int32)(unsafe.Add(a, uint32(jm))) = sB
	if sB == 0 {
		jn = el
		goto bI
	}
	em = sz + sA*44
	*(*int32)(unsafe.Add(a, uint32(em))) = 25
	*(*int32)(unsafe.Add(a, uint32(em+4))) = 0
	ang = *(*int64)(unsafe.Add(a, uint32(sw)))
	*(*int64)(unsafe.Add(a, uint32(em+8))) = ang
	anh = *(*int64)(unsafe.Add(a, uint32(sw)+8))
	*(*int64)(unsafe.Add(a, uint32(em+16))) = anh
	jn = 0
bI:
	m.G0 = au + 16
	if jn == -1 {
		c = el
		goto a
	}
	goto bH
bJ:
	su = -1
	Qj = Fn4150(m, l0, cd)
	a = m.M
	if Qj != su {
		goto bH
	}
	c = su
	goto a
g0:
	if cc == 0 {
		goto g5
	}
	goto bJ
gZ:
	if cc != 0 {
		goto bJ
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	jp = Qi
	goto ae
g1:
	anp = *(*int64)(unsafe.Add(a, uint32(aw)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = anp
	anq = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = anq
	anr = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = anr
	ans = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ans
	QE = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	Fn4244(m, l0, sJ, QE)
	a = m.M
	sK = -1
	QF = Fn4206(m, l0, ep, j+32, cc)
	a = m.M
	if QF == sK {
		cH = sK
		goto J
	}
	sL = -1
	QG = Fn4192(m, l0, ep, cc, jt)
	a = m.M
	if QG == sL {
		cH = sL
		goto J
	}
	ant = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ant
	anu = *(*int64)(unsafe.Add(a, uint32(j)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = anu
	sM = -1
	QH = *(*int32)(unsafe.Add(a, uint32(j)+32))
	QI = *(*int32)(unsafe.Add(a, uint32(j)+36))
	QJ = *(*int32)(unsafe.Add(a, uint32(j)+56))
	QK = *(*int32)(unsafe.Add(a, uint32(j)+60))
	QL = Fn4242(m, l0, j+16, QH, QI, QJ, QK)
	a = m.M
	if QL == sM {
		goto g6
	}
	sN = 0
g7:
	cH = sN
	goto J
g6:
	sN = sM
	goto g7
ad:
	QT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ju = *(*int32)(unsafe.Add(a, uint32(QT+28)))
	anE = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = anE
	anF = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = anF
	eq = -1
	sZ = 0
	s0 = b + 432
	QU = m.G0
	s1 = 16
	ax = QU - s1
	m.G0 = ax
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 429496729644
	s2 = ju + 8
	anG = *(*int64)(unsafe.Add(a, uint32(s2)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = anG
	jv = ju + s1
	QV = *(*int32)(unsafe.Add(a, uint32(jv)))
	QW = Fn4148(m, ax, QV+1)
	a = m.M
	if QW == eq {
		jw = eq
		goto bK
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s3
	QX = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(ju+12))) = QX
	s4 = *(*int32)(unsafe.Add(a, uint32(jv)))
	s5 = s4 + 1
	*(*int32)(unsafe.Add(a, uint32(jv))) = s5
	if s5 == 0 {
		jw = eq
		goto bK
	}
	er = s3 + s4*44
	*(*int32)(unsafe.Add(a, uint32(er))) = 33
	*(*int32)(unsafe.Add(a, uint32(er+4))) = sZ
	anH = *(*int64)(unsafe.Add(a, uint32(s0)))
	*(*int64)(unsafe.Add(a, uint32(er+8))) = anH
	anI = *(*int64)(unsafe.Add(a, uint32(s0)+8))
	*(*int64)(unsafe.Add(a, uint32(er+16))) = anI
	jw = 0
bK:
	m.G0 = ax + 16
	if jw == -1 {
		goto g8
	}
	s6 = sZ
g9:
	c = s6
	goto a
g2:
	if cc != 0 {
		goto ad
	}
	QP = *(*int32)(unsafe.Add(a, uint32(sO+4)))
	anA = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = anA
	anB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = anB
	sU = b + 464
	QQ = m.G0
	cJ = QQ - 16
	m.G0 = cJ
	sV = Fn4235(m, l0, QP)
	a = m.M
	if 0 <= sV {
		goto ha
	}
	sY = -1
hb:
	m.G0 = cJ + 16
	if sY == -1 {
		c = -1
		goto a
	}
	goto ad
g3:
	QN = Fn4261(m, l0)
	a = m.M
	anx = *(*int64)(unsafe.Add(a, uint32(sP)+8))
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = anx
	anz = *(*int64)(unsafe.Add(a, uint32(sP)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = anz
	sR = -1
	QO = Fn5004(m, QN, 81, sQ, cI)
	a = m.M
	if QO == sR {
		goto hc
	}
	sS = 0
hd:
	sT = sS
	goto g4
hc:
	sS = sR
	goto hd
ha:
	QR = Fn4261(m, l0)
	a = m.M
	anC = *(*int64)(unsafe.Add(a, uint32(sU)+8))
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = anC
	anD = *(*int64)(unsafe.Add(a, uint32(sU)))
	*(*int64)(unsafe.Add(a, uint32(cJ))) = anD
	sW = -1
	QS = Fn5004(m, QR, 81, sV, cJ)
	a = m.M
	if QS == sW {
		goto he
	}
	sX = 0
hf:
	sY = sX
	goto hb
he:
	sX = sW
	goto hf
g8:
	s6 = eq
	goto g9
gh:
	Q2 = *(*int32)(unsafe.Add(a, uint32(ta)))
	et = Q2
	goto gi
K:
	Sw = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = Sw
	Sx = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = Sx
	Sy = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = Sy
	Sz = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = Sz
	uB = -1
	SA = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	SB = Fn4150(m, l0, SA)
	a = m.M
	if SB == uB {
		c = uB
		goto a
	}
	uC = -1
	uD = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	uE = uD + uC
	if uint32(uE) < 13 {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 16913516
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = uD
	SC = *(*int32)(unsafe.Add(a, _consts[6]))
	SD = Fn4454(m, SC, 16903029, b+736)
	a = m.M
	c = uC
	goto a
gg:
	Su = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aoA = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aoA
	aoB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aoB
	uA = -1
	Sv = Fn4173(m, l0, b+896, Su, 1)
	a = m.M
	if Sv == uA {
		c = uA
		goto a
	}
	goto K
gf:
	tI = -1
	Rw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Rx = Fn4150(m, l0, Rw)
	a = m.M
	if Rx == tI {
		c = tI
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g+8)))
	Ry = *(*int32)(unsafe.Add(a, uint32(o)))
	if Ry != 29 {
		goto L
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if tJ == 0 {
		goto hh
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if Rz != 22 {
		goto bL
	}
hh:
	tK = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if tK == 0 {
		goto hi
	}
	RA = *(*int32)(unsafe.Add(a, uint32(tK)))
	if RA != 22 {
		goto bL
	}
hi:
	tL = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if tL == 0 {
		goto L
	}
	RB = *(*int32)(unsafe.Add(a, uint32(tL)))
	if RB == 22 {
		goto L
	}
bL:
	RC = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if RC != 0 {
		goto L
	}
	RD = m.G0
	i = RD - 48
	m.G0 = i
	tM = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if tM == 0 {
		goto hj
	}
	tN = -1
	RE = Fn4150(m, l0, tM)
	a = m.M
	if RE != tN {
		goto bM
	}
	aA = tN
i:
	m.G0 = i + 48
	if aA == -1 {
		c = -1
		goto a
	}
	RS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jM = *(*int32)(unsafe.Add(a, uint32(RS+28)))
	an1 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = an1
	an2 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = an2
	eC = -1
	tS = b + 880
	RT = m.G0
	tT = 16
	aB = RT - tT
	m.G0 = aB
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 429496729644
	tU = jM + 8
	an3 = *(*int64)(unsafe.Add(a, uint32(tU)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = an3
	jN = jM + tT
	RU = *(*int32)(unsafe.Add(a, uint32(jN)))
	RV = Fn4148(m, aB, RU+1)
	a = m.M
	if RV == eC {
		jO = eC
		goto bN
	}
	tV = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tV
	RW = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(jM+12))) = RW
	tW = *(*int32)(unsafe.Add(a, uint32(jN)))
	tX = tW + 1
	*(*int32)(unsafe.Add(a, uint32(jN))) = tX
	if tX == 0 {
		jO = eC
		goto bN
	}
	eD = tV + tW*44
	*(*int32)(unsafe.Add(a, uint32(eD))) = 57
	*(*int32)(unsafe.Add(a, uint32(eD+4))) = 3
	an4 = *(*int64)(unsafe.Add(a, uint32(tS)))
	*(*int64)(unsafe.Add(a, uint32(eD+8))) = an4
	an5 = *(*int64)(unsafe.Add(a, uint32(tS)+8))
	*(*int64)(unsafe.Add(a, uint32(eD+16))) = an5
	jO = 0
bN:
	m.G0 = aB + 16
	if jO == -1 {
		c = eC
		goto a
	}
	RX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jP = *(*int32)(unsafe.Add(a, uint32(RX+28)))
	an6 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = an6
	an7 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = an7
	eE = -1
	tY = b + 864
	RY = m.G0
	tZ = 16
	aC = RY - tZ
	m.G0 = aC
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 429496729644
	t0 = jP + 8
	an8 = *(*int64)(unsafe.Add(a, uint32(t0)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = an8
	jQ = jP + tZ
	RZ = *(*int32)(unsafe.Add(a, uint32(jQ)))
	R0 = Fn4148(m, aC, RZ+1)
	a = m.M
	if R0 == eE {
		jR = eE
		goto bO
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t1
	R1 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(jP+12))) = R1
	t2 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	t3 = t2 + 1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = t3
	if t3 == 0 {
		jR = eE
		goto bO
	}
	eF = t1 + t2*44
	*(*int32)(unsafe.Add(a, uint32(eF))) = 57
	*(*int32)(unsafe.Add(a, uint32(eF+4))) = 3
	an9 = *(*int64)(unsafe.Add(a, uint32(tY)))
	*(*int64)(unsafe.Add(a, uint32(eF+8))) = an9
	aoa = *(*int64)(unsafe.Add(a, uint32(tY)+8))
	*(*int64)(unsafe.Add(a, uint32(eF+16))) = aoa
	jR = 0
bO:
	m.G0 = aC + 16
	if jR == -1 {
		c = eE
		goto a
	}
	R2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jS = *(*int32)(unsafe.Add(a, uint32(R2+28)))
	aob = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aob
	aoc = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aoc
	eG = -1
	t4 = b + 848
	R3 = m.G0
	t5 = 16
	aD = R3 - t5
	m.G0 = aD
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 429496729644
	t6 = jS + 8
	aod = *(*int64)(unsafe.Add(a, uint32(t6)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = aod
	jT = jS + t5
	R4 = *(*int32)(unsafe.Add(a, uint32(jT)))
	R5 = Fn4148(m, aD, R4+1)
	a = m.M
	if R5 == eG {
		jU = eG
		goto bP
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t7
	R6 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(jS+12))) = R6
	t8 = *(*int32)(unsafe.Add(a, uint32(jT)))
	t9 = t8 + 1
	*(*int32)(unsafe.Add(a, uint32(jT))) = t9
	if t9 == 0 {
		jU = eG
		goto bP
	}
	eH = t7 + t8*44
	*(*int32)(unsafe.Add(a, uint32(eH))) = 57
	*(*int32)(unsafe.Add(a, uint32(eH+4))) = 3
	aoe = *(*int64)(unsafe.Add(a, uint32(t4)))
	*(*int64)(unsafe.Add(a, uint32(eH+8))) = aoe
	aof = *(*int64)(unsafe.Add(a, uint32(t4)+8))
	*(*int64)(unsafe.Add(a, uint32(eH+16))) = aof
	jU = 0
bP:
	m.G0 = aD + 16
	if jU == -1 {
		c = eG
		goto a
	}
	R7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jV = *(*int32)(unsafe.Add(a, uint32(R7+28)))
	aog = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aog
	aoh = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aoh
	eI = -1
	ua = 1
	ub = b + 832
	R8 = m.G0
	uc = 16
	aE = R8 - uc
	m.G0 = aE
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 429496729644
	ud = jV + 8
	aoi = *(*int64)(unsafe.Add(a, uint32(ud)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = aoi
	jW = jV + uc
	R9 = *(*int32)(unsafe.Add(a, uint32(jW)))
	Sa = Fn4148(m, aE, R9+ua)
	a = m.M
	if Sa == eI {
		jX = eI
		goto bQ
	}
	ue = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = ue
	Sb = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(jV+12))) = Sb
	uf = *(*int32)(unsafe.Add(a, uint32(jW)))
	ug = uf + 1
	*(*int32)(unsafe.Add(a, uint32(jW))) = ug
	if ug == 0 {
		jX = eI
		goto bQ
	}
	eJ = ue + uf*44
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ua
	*(*int32)(unsafe.Add(a, uint32(eJ+4))) = 0
	aoj = *(*int64)(unsafe.Add(a, uint32(ub)))
	*(*int64)(unsafe.Add(a, uint32(eJ+8))) = aoj
	aok = *(*int64)(unsafe.Add(a, uint32(ub)+8))
	*(*int64)(unsafe.Add(a, uint32(eJ+16))) = aok
	jX = 0
bQ:
	m.G0 = aE + 16
	if jX != -1 {
		goto K
	}
	c = eI
	goto a
ge:
	tn = -1
	Rh = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Ri = Fn4150(m, l0, Rh)
	a = m.M
	if Ri == tn {
		c = tn
		goto a
	}
	Rj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jF = *(*int32)(unsafe.Add(a, uint32(Rj+28)))
	anO = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = anO
	anP = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = anP
	ew = -1
	to = 1
	tp = b + 768
	Rk = m.G0
	tq = 16
	az = Rk - tq
	m.G0 = az
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 429496729644
	tr = jF + 8
	anQ = *(*int64)(unsafe.Add(a, uint32(tr)))
	*(*int64)(unsafe.Add(a, uint32(az))) = anQ
	jG = jF + tq
	Rl = *(*int32)(unsafe.Add(a, uint32(jG)))
	Rm = Fn4148(m, az, Rl+to)
	a = m.M
	if Rm == ew {
		jH = ew
		goto bR
	}
	ts = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = ts
	Rn = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(jF+12))) = Rn
	tt = *(*int32)(unsafe.Add(a, uint32(jG)))
	tu = tt + 1
	*(*int32)(unsafe.Add(a, uint32(jG))) = tu
	if tu == 0 {
		jH = ew
		goto bR
	}
	ex = ts + tt*44
	*(*int32)(unsafe.Add(a, uint32(ex))) = 57
	*(*int32)(unsafe.Add(a, uint32(ex+4))) = to
	anR = *(*int64)(unsafe.Add(a, uint32(tp)))
	*(*int64)(unsafe.Add(a, uint32(ex+8))) = anR
	anS = *(*int64)(unsafe.Add(a, uint32(tp)+8))
	*(*int64)(unsafe.Add(a, uint32(ex+16))) = anS
	jH = 0
bR:
	m.G0 = az + 16
	if jH == -1 {
		c = ew
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if jD != cL {
		goto hk
	}
	tz = jD
	tA = tl
	tB = jE
	tC = cK
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = tB
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = tA
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = tC
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = tz
	Rq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Rr = *(*int32)(unsafe.Add(a, uint32(g+8)))
	Rs = *(*int32)(unsafe.Add(a, uint32(Rq+732)))
	anT = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = anT
	anU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = anU
	jI = -1
	tD = b + 752
	Rt = m.G0
	cM = Rt - 16
	m.G0 = cM
	cN = Fn4260(m, l0, Rr)
	a = m.M
	if cN == 0 {
		jJ = jI
		goto bS
	}
	tE = Fn4234(m, Rs, cN)
	a = m.M
	tF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < tF {
		goto bT
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = tG
	if tG != 0 {
		goto bT
	}
	Fn2323(m, cN)
	a = m.M
bT:
	if tE < 0 {
		jJ = jI
		goto bS
	}
	Ru = Fn4261(m, l0)
	a = m.M
	anV = *(*int64)(unsafe.Add(a, uint32(tD)+8))
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = anV
	anW = *(*int64)(unsafe.Add(a, uint32(tD)))
	*(*int64)(unsafe.Add(a, uint32(cM))) = anW
	Rv = Fn5004(m, Ru, 79, tE<<1|0, cM)
	a = m.M
	if Rv == -1 {
		goto hm
	}
	tH = 0
hn:
	jJ = tH
bS:
	m.G0 = cM + 16
	if jJ != -1 {
		goto K
	}
	c = jI
	goto a
hk:
	ey = *(*int32)(unsafe.Add(a, uint32(g+32)))
	tv = 8
	Ro = *(*int32)(unsafe.Add(a, uint32(g+tv)))
	ez = *(*int32)(unsafe.Add(a, uint32(Ro+tv)))
	Rp = base.B2i32(ey < ez)
	if ey < ez {
		goto ho
	}
	eA = jE
hp:
	if ey < ez {
		goto hq
	}
	eB = ey - ez
hr:
	if eA < eB {
		goto hs
	}
	tw = eA
ht:
	if cL < cK {
		goto hu
	}
	tx = tw
hv:
	if cK < cL {
		goto hw
	}
	ty = cK
hx:
	tz = cL
	tA = eB
	tB = tx
	tC = ty
	goto hl
ho:
	eA = -1
	goto hp
hq:
	eB = -1
	goto hr
hs:
	tw = eB
	goto ht
hu:
	tx = eA
	goto hv
hw:
	ty = cL
	goto hx
hm:
	tH = -1
	goto hn
L:
	uh = -1
	Sc = Fn4150(m, l0, o)
	a = m.M
	if Sc == uh {
		c = uh
		goto a
	}
	Sd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jY = *(*int32)(unsafe.Add(a, uint32(Sd+28)))
	aol = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aol
	aom = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aom
	eK = -1
	ui = b + 816
	Se = m.G0
	uj = 16
	aF = Se - uj
	m.G0 = aF
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 429496729644
	uk = jY + 8
	aon = *(*int64)(unsafe.Add(a, uint32(uk)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = aon
	jZ = jY + uj
	Sf = *(*int32)(unsafe.Add(a, uint32(jZ)))
	Sg = Fn4148(m, aF, Sf+1)
	a = m.M
	if Sg == eK {
		j0 = eK
		goto bU
	}
	ul = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = ul
	Sh = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(jY+12))) = Sh
	um = *(*int32)(unsafe.Add(a, uint32(jZ)))
	un = um + 1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = un
	if un == 0 {
		j0 = eK
		goto bU
	}
	eL = ul + um*44
	*(*int32)(unsafe.Add(a, uint32(eL))) = 57
	*(*int32)(unsafe.Add(a, uint32(eL+4))) = 2
	aoo = *(*int64)(unsafe.Add(a, uint32(ui)))
	*(*int64)(unsafe.Add(a, uint32(eL+8))) = aoo
	aop = *(*int64)(unsafe.Add(a, uint32(ui)+8))
	*(*int64)(unsafe.Add(a, uint32(eL+16))) = aop
	j0 = 0
bU:
	m.G0 = aF + 16
	if j0 == -1 {
		c = eK
		goto a
	}
	Si = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	j1 = *(*int32)(unsafe.Add(a, uint32(Si+28)))
	aoq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aoq
	aor = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aor
	eM = -1
	uo = b + 800
	Sj = m.G0
	up = 16
	aG = Sj - up
	m.G0 = aG
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 429496729644
	uq = j1 + 8
	aos = *(*int64)(unsafe.Add(a, uint32(uq)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = aos
	j2 = j1 + up
	Sk = *(*int32)(unsafe.Add(a, uint32(j2)))
	Sl = Fn4148(m, aG, Sk+1)
	a = m.M
	if Sl == eM {
		j3 = eM
		goto bV
	}
	ur = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = ur
	Sm = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(j1+12))) = Sm
	us = *(*int32)(unsafe.Add(a, uint32(j2)))
	ut = us + 1
	*(*int32)(unsafe.Add(a, uint32(j2))) = ut
	if ut == 0 {
		j3 = eM
		goto bV
	}
	eN = ur + us*44
	*(*int32)(unsafe.Add(a, uint32(eN))) = 57
	*(*int32)(unsafe.Add(a, uint32(eN+4))) = 2
	aot = *(*int64)(unsafe.Add(a, uint32(uo)))
	*(*int64)(unsafe.Add(a, uint32(eN+8))) = aot
	aou = *(*int64)(unsafe.Add(a, uint32(uo)+8))
	*(*int64)(unsafe.Add(a, uint32(eN+16))) = aou
	j3 = 0
bV:
	m.G0 = aG + 16
	if j3 == -1 {
		c = eM
		goto a
	}
	Sn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	j4 = *(*int32)(unsafe.Add(a, uint32(Sn+28)))
	aov = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aov
	aow = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aow
	eO = -1
	uu = b + 784
	So = m.G0
	uv = 16
	aH = So - uv
	m.G0 = aH
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 429496729644
	uw = j4 + 8
	aox = *(*int64)(unsafe.Add(a, uint32(uw)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = aox
	j5 = j4 + uv
	Sp = *(*int32)(unsafe.Add(a, uint32(j5)))
	Sq = Fn4148(m, aH, Sp+1)
	a = m.M
	if Sq == eO {
		j6 = eO
		goto bW
	}
	ux = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = ux
	Sr = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(j4+12))) = Sr
	uy = *(*int32)(unsafe.Add(a, uint32(j5)))
	uz = uy + 1
	*(*int32)(unsafe.Add(a, uint32(j5))) = uz
	if uz == 0 {
		j6 = eO
		goto bW
	}
	eP = ux + uy*44
	*(*int32)(unsafe.Add(a, uint32(eP))) = 42
	*(*int32)(unsafe.Add(a, uint32(eP+4))) = 26
	aoy = *(*int64)(unsafe.Add(a, uint32(uu)))
	*(*int64)(unsafe.Add(a, uint32(eP+8))) = aoy
	aoz = *(*int64)(unsafe.Add(a, uint32(uu)+8))
	*(*int64)(unsafe.Add(a, uint32(eP+16))) = aoz
	j6 = 0
bW:
	m.G0 = aH + 16
	if j6 != -1 {
		goto K
	}
	c = eO
	goto a
bM:
	tP = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if tP == 0 {
		goto hy
	}
	tQ = -1
	RL = Fn4150(m, l0, tP)
	a = m.M
	if RL != tQ {
		goto bX
	}
	aA = tQ
	goto i
hj:
	RF = *(*int32)(unsafe.Add(a, uint32(o+20)))
	RG = *(*int32)(unsafe.Add(a, uint32(o+28)))
	RH = *(*int32)(unsafe.Add(a, uint32(o+24)))
	RI = *(*int32)(unsafe.Add(a, uint32(o+32)))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = RI
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = RH
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = RG
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = RF
	jK = -1
	tO = Fn4235(m, l0, 19619644)
	a = m.M
	if tO <= jK {
		aA = jK
		goto i
	}
	RJ = Fn4261(m, l0)
	a = m.M
	anX = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = anX
	anY = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = anY
	RK = Fn5004(m, RJ, 81, tO, i+16)
	a = m.M
	if RK == -1 {
		aA = jK
		goto i
	}
	goto bM
bX:
	aA = 0
	goto i
hy:
	RM = *(*int32)(unsafe.Add(a, uint32(o+20)))
	RN = *(*int32)(unsafe.Add(a, uint32(o+28)))
	RO = *(*int32)(unsafe.Add(a, uint32(o+24)))
	RP = *(*int32)(unsafe.Add(a, uint32(o+32)))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = RP
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = RO
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = RN
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = RM
	jL = -1
	tR = Fn4235(m, l0, 19619644)
	a = m.M
	if tR <= jL {
		aA = jL
		goto i
	}
	RQ = Fn4261(m, l0)
	a = m.M
	anZ = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = anZ
	an0 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = an0
	RR = Fn5004(m, RQ, 81, tR, i)
	a = m.M
	if RR == -1 {
		aA = jL
		goto i
	}
	goto bX
hg:
	SE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	j7 = *(*int32)(unsafe.Add(a, uint32(SE+28)))
	aoC = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aoC
	aoD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aoD
	eQ = -1
	SF = int32(*(*uint8)(unsafe.Add(a, uint32(uE)+uint32(_consts[9]))))
	uF = b + 720
	SG = m.G0
	uG = 16
	aI = SG - uG
	m.G0 = aI
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 429496729644
	uH = j7 + 8
	aoE = *(*int64)(unsafe.Add(a, uint32(uH)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = aoE
	j8 = j7 + uG
	SH = *(*int32)(unsafe.Add(a, uint32(j8)))
	SI = Fn4148(m, aI, SH+1)
	a = m.M
	if SI == eQ {
		j9 = eQ
		goto bY
	}
	uI = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uI
	SJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(j7+12))) = SJ
	uJ = *(*int32)(unsafe.Add(a, uint32(j8)))
	uK = uJ + 1
	*(*int32)(unsafe.Add(a, uint32(j8))) = uK
	if uK == 0 {
		j9 = eQ
		goto bY
	}
	eR = uI + uJ*44
	*(*int32)(unsafe.Add(a, uint32(eR))) = 42
	*(*int32)(unsafe.Add(a, uint32(eR+4))) = SF
	aoF = *(*int64)(unsafe.Add(a, uint32(uF)))
	*(*int64)(unsafe.Add(a, uint32(eR+8))) = aoF
	aoG = *(*int64)(unsafe.Add(a, uint32(uF)+8))
	*(*int64)(unsafe.Add(a, uint32(eR+16))) = aoG
	j9 = 0
bY:
	m.G0 = aI + 16
	if j9 == -1 {
		c = eQ
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = aJ
	uL = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = uL
	eS = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = eS
	ka = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = ka
	SK = *(*int32)(unsafe.Add(a, uint32(g)))
	switch SK + -23 {
	default:
	case 1:
		goto hz
	case 2:
		goto hA
	case 3:
		goto hB
	}
	if ka == eS {
		uO = aJ
		uP = uL
		uQ = ka
		goto hC
	}
	uM = 8
	SL = *(*int32)(unsafe.Add(a, uint32(g+uM)))
	eT = *(*int32)(unsafe.Add(a, uint32(SL+uM)))
	SM = base.B2i32(aJ < eT)
	if aJ < eT {
		goto hD
	}
	eU = aJ - eT
hE:
	if aJ < eT {
		goto hF
	}
	kb = aJ
hG:
	if kb < eU {
		goto hH
	}
	uN = kb
hI:
	uO = uN
	uP = eU
	uQ = eS
hC:
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = uO
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = uP
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = uQ
	SN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kc = *(*int32)(unsafe.Add(a, uint32(SN+28)))
	aoH = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aoH
	aoI = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aoI
	eV = -1
	uR = b + 576
	SO = m.G0
	uS = 16
	aK = SO - uS
	m.G0 = aK
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 429496729644
	uT = kc + 8
	aoJ = *(*int64)(unsafe.Add(a, uint32(uT)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = aoJ
	kd = kc + uS
	SP = *(*int32)(unsafe.Add(a, uint32(kd)))
	SQ = Fn4148(m, aK, SP+1)
	a = m.M
	if SQ == eV {
		ke = eV
		goto bZ
	}
	uU = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uU
	SR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(kc+12))) = SR
	uV = *(*int32)(unsafe.Add(a, uint32(kd)))
	uW = uV + 1
	*(*int32)(unsafe.Add(a, uint32(kd))) = uW
	if uW == 0 {
		ke = eV
		goto bZ
	}
	eW = uU + uV*44
	*(*int32)(unsafe.Add(a, uint32(eW))) = 116
	*(*int32)(unsafe.Add(a, uint32(eW+4))) = 2
	aoK = *(*int64)(unsafe.Add(a, uint32(uR)))
	*(*int64)(unsafe.Add(a, uint32(eW+8))) = aoK
	aoL = *(*int64)(unsafe.Add(a, uint32(uR)+8))
	*(*int64)(unsafe.Add(a, uint32(eW+16))) = aoL
	ke = 0
bZ:
	m.G0 = aK + 16
	if ke == -1 {
		c = eV
		goto a
	}
	SS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ST = *(*int32)(unsafe.Add(a, uint32(g+8)))
	SU = *(*int32)(unsafe.Add(a, uint32(SS+732)))
	aoM = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aoM
	aoN = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aoN
	kf = -1
	uX = b + 560
	SV = m.G0
	cO = SV - 16
	m.G0 = cO
	cP = Fn4260(m, l0, ST)
	a = m.M
	if cP == 0 {
		kg = kf
		goto b0
	}
	uY = Fn4234(m, SU, cP)
	a = m.M
	uZ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < uZ {
		goto b1
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = u0
	if u0 != 0 {
		goto b1
	}
	Fn2323(m, cP)
	a = m.M
b1:
	if uY < 0 {
		kg = kf
		goto b0
	}
	SW = Fn4261(m, l0)
	a = m.M
	aoO = *(*int64)(unsafe.Add(a, uint32(uX)+8))
	*(*int64)(unsafe.Add(a, uint32(cO)+8)) = aoO
	aoP = *(*int64)(unsafe.Add(a, uint32(uX)))
	*(*int64)(unsafe.Add(a, uint32(cO))) = aoP
	SX = Fn5004(m, SW, 109, uY<<0|0, cO)
	a = m.M
	if SX == -1 {
		goto hJ
	}
	u1 = 0
hK:
	kg = u1
b0:
	m.G0 = cO + 16
	if kg != -1 {
		goto d
	}
	c = kf
	goto a
hA:
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	TC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	app = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = app
	apq = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = apq
	TD = Fn4173(m, l0, b+704, TC, 2)
	a = m.M
	c = TD
	goto a
hz:
	cQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	SY = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if SY != 29 {
		goto M
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	if u2 == 0 {
		goto hL
	}
	SZ = *(*int32)(unsafe.Add(a, uint32(u2)))
	if SZ != 22 {
		goto b2
	}
hL:
	u3 = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	if u3 == 0 {
		goto hM
	}
	S0 = *(*int32)(unsafe.Add(a, uint32(u3)))
	if S0 != 22 {
		goto b2
	}
hM:
	u4 = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	if u4 == 0 {
		goto M
	}
	S1 = *(*int32)(unsafe.Add(a, uint32(u4)))
	if S1 == 22 {
		goto M
	}
b2:
	S2 = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	if S2 != 0 {
		goto M
	}
	S3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kh = *(*int32)(unsafe.Add(a, uint32(S3+28)))
	aoQ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aoQ
	aoR = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aoR
	eX = -1
	u5 = b + 688
	S4 = m.G0
	u6 = 16
	aL = S4 - u6
	m.G0 = aL
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 429496729644
	u7 = kh + 8
	aoS = *(*int64)(unsafe.Add(a, uint32(u7)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = aoS
	ki = kh + u6
	S5 = *(*int32)(unsafe.Add(a, uint32(ki)))
	S6 = Fn4148(m, aL, S5+1)
	a = m.M
	if S6 == eX {
		kj = eX
		goto b3
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u8
	S7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(kh+12))) = S7
	u9 = *(*int32)(unsafe.Add(a, uint32(ki)))
	va = u9 + 1
	*(*int32)(unsafe.Add(a, uint32(ki))) = va
	if va == 0 {
		kj = eX
		goto b3
	}
	eY = u8 + u9*44
	*(*int32)(unsafe.Add(a, uint32(eY))) = 116
	*(*int32)(unsafe.Add(a, uint32(eY+4))) = 4
	aoT = *(*int64)(unsafe.Add(a, uint32(u5)))
	*(*int64)(unsafe.Add(a, uint32(eY+8))) = aoT
	aoU = *(*int64)(unsafe.Add(a, uint32(u5)+8))
	*(*int64)(unsafe.Add(a, uint32(eY+16))) = aoU
	kj = 0
b3:
	m.G0 = aL + 16
	if kj == -1 {
		c = eX
		goto a
	}
	S8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kk = *(*int32)(unsafe.Add(a, uint32(S8+28)))
	aoV = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aoV
	aoW = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aoW
	eZ = -1
	vb = b + 672
	S9 = m.G0
	vc = 16
	aM = S9 - vc
	m.G0 = aM
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 429496729644
	vd = kk + 8
	aoX = *(*int64)(unsafe.Add(a, uint32(vd)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = aoX
	kl = kk + vc
	Ta = *(*int32)(unsafe.Add(a, uint32(kl)))
	Tb = Fn4148(m, aM, Ta+1)
	a = m.M
	if Tb == eZ {
		km = eZ
		goto b4
	}
	ve = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = ve
	Tc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int32)(unsafe.Add(a, uint32(kk+12))) = Tc
	vf = *(*int32)(unsafe.Add(a, uint32(kl)))
	vg = vf + 1
	*(*int32)(unsafe.Add(a, uint32(kl))) = vg
	if vg == 0 {
		km = eZ
		goto b4
	}
	e0 = ve + vf*44
	*(*int32)(unsafe.Add(a, uint32(e0))) = 116
	*(*int32)(unsafe.Add(a, uint32(e0+4))) = 3
	aoY = *(*int64)(unsafe.Add(a, uint32(vb)))
	*(*int64)(unsafe.Add(a, uint32(e0+8))) = aoY
	aoZ = *(*int64)(unsafe.Add(a, uint32(vb)+8))
	*(*int64)(unsafe.Add(a, uint32(e0+16))) = aoZ
	km = 0
b4:
	m.G0 = aM + 16
	if km == -1 {
		c = eZ
		goto a
	}
	Td = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kn = *(*int32)(unsafe.Add(a, uint32(Td+28)))
	ao0 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao0
	ao1 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao1
	e1 = -1
	vh = b + 656
	Te = m.G0
	vi = 16
	aN = Te - vi
	m.G0 = aN
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 429496729644
	vj = kn + 8
	ao2 = *(*int64)(unsafe.Add(a, uint32(vj)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = ao2
	ko = kn + vi
	Tf = *(*int32)(unsafe.Add(a, uint32(ko)))
	Tg = Fn4148(m, aN, Tf+1)
	a = m.M
	if Tg == e1 {
		kp = e1
		goto b5
	}
	vk = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vk
	Th = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(kn+12))) = Th
	vl = *(*int32)(unsafe.Add(a, uint32(ko)))
	vm = vl + 1
	*(*int32)(unsafe.Add(a, uint32(ko))) = vm
	if vm == 0 {
		kp = e1
		goto b5
	}
	e2 = vk + vl*44
	*(*int32)(unsafe.Add(a, uint32(e2))) = 116
	*(*int32)(unsafe.Add(a, uint32(e2+4))) = 2
	ao3 = *(*int64)(unsafe.Add(a, uint32(vh)))
	*(*int64)(unsafe.Add(a, uint32(e2+8))) = ao3
	ao4 = *(*int64)(unsafe.Add(a, uint32(vh)+8))
	*(*int64)(unsafe.Add(a, uint32(e2+16))) = ao4
	kp = 0
b5:
	m.G0 = aN + 16
	if kp == -1 {
		c = e1
		goto a
	}
	Ti = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kq = *(*int32)(unsafe.Add(a, uint32(Ti+28)))
	ao5 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao5
	ao6 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ao6
	e3 = -1
	vn = b + 640
	Tj = m.G0
	vo = 16
	aO = Tj - vo
	m.G0 = aO
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 429496729644
	vp = kq + 8
	ao7 = *(*int64)(unsafe.Add(a, uint32(vp)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = ao7
	kr = kq + vo
	Tk = *(*int32)(unsafe.Add(a, uint32(kr)))
	Tl = Fn4148(m, aO, Tk+1)
	a = m.M
	if Tl == e3 {
		ks = e3
		goto b6
	}
	vq = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(vp))) = vq
	Tm = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(kq+12))) = Tm
	vr = *(*int32)(unsafe.Add(a, uint32(kr)))
	vs = vr + 1
	*(*int32)(unsafe.Add(a, uint32(kr))) = vs
	if vs == 0 {
		ks = e3
		goto b6
	}
	e4 = vq + vr*44
	*(*int32)(unsafe.Add(a, uint32(e4))) = 35
	*(*int32)(unsafe.Add(a, uint32(e4+4))) = 0
	ao8 = *(*int64)(unsafe.Add(a, uint32(vn)))
	*(*int64)(unsafe.Add(a, uint32(e4+8))) = ao8
	ao9 = *(*int64)(unsafe.Add(a, uint32(vn)+8))
	*(*int64)(unsafe.Add(a, uint32(e4+16))) = ao9
	ks = 0
b6:
	m.G0 = aO + 16
	if ks == -1 {
		c = e3
		goto a
	}
	goto d
hD:
	eU = -1
	goto hE
hF:
	kb = -1
	goto hG
hH:
	uN = eU
	goto hI
hJ:
	u1 = -1
	goto hK
M:
	Tn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kt = *(*int32)(unsafe.Add(a, uint32(Tn+28)))
	apa = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = apa
	apb = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = apb
	e5 = -1
	vt = b + 624
	To = m.G0
	vu = 16
	aP = To - vu
	m.G0 = aP
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 429496729644
	vv = kt + 8
	apc = *(*int64)(unsafe.Add(a, uint32(vv)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = apc
	ku = kt + vu
	Tp = *(*int32)(unsafe.Add(a, uint32(ku)))
	Tq = Fn4148(m, aP, Tp+1)
	a = m.M
	if Tq == e5 {
		kv = e5
		goto b7
	}
	vw = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vw
	Tr = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(kt+12))) = Tr
	vx = *(*int32)(unsafe.Add(a, uint32(ku)))
	vy = vx + 1
	*(*int32)(unsafe.Add(a, uint32(ku))) = vy
	if vy == 0 {
		kv = e5
		goto b7
	}
	e6 = vw + vx*44
	*(*int32)(unsafe.Add(a, uint32(e6))) = 116
	*(*int32)(unsafe.Add(a, uint32(e6+4))) = 3
	apd = *(*int64)(unsafe.Add(a, uint32(vt)))
	*(*int64)(unsafe.Add(a, uint32(e6+8))) = apd
	ape = *(*int64)(unsafe.Add(a, uint32(vt)+8))
	*(*int64)(unsafe.Add(a, uint32(e6+16))) = ape
	kv = 0
b7:
	m.G0 = aP + 16
	if kv == -1 {
		c = e5
		goto a
	}
	Ts = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kw = *(*int32)(unsafe.Add(a, uint32(Ts+28)))
	apf = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = apf
	apg = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = apg
	e7 = -1
	vz = b + 608
	Tt = m.G0
	vA = 16
	aQ = Tt - vA
	m.G0 = aQ
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 429496729644
	vB = kw + 8
	aph = *(*int64)(unsafe.Add(a, uint32(vB)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = aph
	kx = kw + vA
	Tu = *(*int32)(unsafe.Add(a, uint32(kx)))
	Tv = Fn4148(m, aQ, Tu+1)
	a = m.M
	if Tv == e7 {
		ky = e7
		goto b8
	}
	vC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vC
	Tw = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(kw+12))) = Tw
	vD = *(*int32)(unsafe.Add(a, uint32(kx)))
	vE = vD + 1
	*(*int32)(unsafe.Add(a, uint32(kx))) = vE
	if vE == 0 {
		ky = e7
		goto b8
	}
	e8 = vC + vD*44
	*(*int32)(unsafe.Add(a, uint32(e8))) = 116
	*(*int32)(unsafe.Add(a, uint32(e8+4))) = 2
	api = *(*int64)(unsafe.Add(a, uint32(vz)))
	*(*int64)(unsafe.Add(a, uint32(e8+8))) = api
	apj = *(*int64)(unsafe.Add(a, uint32(vz)+8))
	*(*int64)(unsafe.Add(a, uint32(e8+16))) = apj
	ky = 0
b8:
	m.G0 = aQ + 16
	if ky == -1 {
		c = e7
		goto a
	}
	Tx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kz = *(*int32)(unsafe.Add(a, uint32(Tx+28)))
	apk = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = apk
	apl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = apl
	e9 = -1
	vF = b + 592
	Ty = m.G0
	vG = 16
	aR = Ty - vG
	m.G0 = aR
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 429496729644
	vH = kz + 8
	apm = *(*int64)(unsafe.Add(a, uint32(vH)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = apm
	kA = kz + vG
	Tz = *(*int32)(unsafe.Add(a, uint32(kA)))
	TA = Fn4148(m, aR, Tz+1)
	a = m.M
	if TA == e9 {
		kB = e9
		goto b9
	}
	vI = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vI
	TB = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(kz+12))) = TB
	vJ = *(*int32)(unsafe.Add(a, uint32(kA)))
	vK = vJ + 1
	*(*int32)(unsafe.Add(a, uint32(kA))) = vK
	if vK == 0 {
		kB = e9
		goto b9
	}
	fa = vI + vJ*44
	*(*int32)(unsafe.Add(a, uint32(fa))) = 36
	*(*int32)(unsafe.Add(a, uint32(fa+4))) = 0
	apn = *(*int64)(unsafe.Add(a, uint32(vF)))
	*(*int64)(unsafe.Add(a, uint32(fa+8))) = apn
	apo = *(*int64)(unsafe.Add(a, uint32(vF)+8))
	*(*int64)(unsafe.Add(a, uint32(fa+16))) = apo
	kB = 0
b9:
	m.G0 = aR + 16
	if kB != -1 {
		goto d
	}
	c = e9
	goto a
gc:
	UZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if UZ != 0 {
		goto d
	}
	xb = -1
	c6 = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	U0 = Fn4150(m, l0, c6)
	a = m.M
	if U0 == xb {
		c = xb
		goto a
	}
	U1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kV = *(*int32)(unsafe.Add(a, uint32(U1+28)))
	U2 = *(*int32)(unsafe.Add(a, uint32(c6+24)))
	U3 = *(*int32)(unsafe.Add(a, uint32(c6+32)))
	U4 = *(*int32)(unsafe.Add(a, uint32(c6+20)))
	U5 = *(*int32)(unsafe.Add(a, uint32(c6+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = U5
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = U4
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = U3
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = U2
	ap7 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ap7
	ap8 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ap8
	c7 = -1
	xc = b + 1064
	U6 = m.G0
	xd = 16
	aX = U6 - xd
	m.G0 = aX
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 429496729644
	xe = kV + 8
	ap9 = *(*int64)(unsafe.Add(a, uint32(xe)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = ap9
	kW = kV + xd
	U7 = *(*int32)(unsafe.Add(a, uint32(kW)))
	U8 = Fn4148(m, aX, U7+1)
	a = m.M
	if U8 == c7 {
		kX = c7
		goto ca
	}
	xf = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = xf
	U9 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(kV+12))) = U9
	xg = *(*int32)(unsafe.Add(a, uint32(kW)))
	xh = xg + 1
	*(*int32)(unsafe.Add(a, uint32(kW))) = xh
	if xh == 0 {
		kX = c7
		goto ca
	}
	fn = xf + xg*44
	*(*int32)(unsafe.Add(a, uint32(fn))) = 29
	*(*int32)(unsafe.Add(a, uint32(fn+4))) = 0
	aqa = *(*int64)(unsafe.Add(a, uint32(xc)))
	*(*int64)(unsafe.Add(a, uint32(fn+8))) = aqa
	aqb = *(*int64)(unsafe.Add(a, uint32(xc)+8))
	*(*int64)(unsafe.Add(a, uint32(fn+16))) = aqb
	kX = 0
ca:
	m.G0 = aX + 16
	if kX == -1 {
		c = c7
		goto a
	}
	Va = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	Vb = Fn4196(m, l0, Va)
	a = m.M
	if Vb < 0 {
		c = c7
		goto a
	}
	goto d
gb:
	UO = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if UO != 0 {
		goto d
	}
	w4 = -1
	c5 = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	UP = Fn4150(m, l0, c5)
	a = m.M
	if UP == w4 {
		c = w4
		goto a
	}
	UQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kS = *(*int32)(unsafe.Add(a, uint32(UQ+28)))
	UR = *(*int32)(unsafe.Add(a, uint32(c5+24)))
	US = *(*int32)(unsafe.Add(a, uint32(c5+32)))
	UT = *(*int32)(unsafe.Add(a, uint32(c5+20)))
	UU = *(*int32)(unsafe.Add(a, uint32(c5+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = UU
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = UT
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = US
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = UR
	ap2 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ap2
	ap3 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ap3
	fl = -1
	w5 = b + 1048
	UV = m.G0
	w6 = 16
	aW = UV - w6
	m.G0 = aW
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 429496729644
	w7 = kS + 8
	ap4 = *(*int64)(unsafe.Add(a, uint32(w7)))
	*(*int64)(unsafe.Add(a, uint32(aW))) = ap4
	kT = kS + w6
	UW = *(*int32)(unsafe.Add(a, uint32(kT)))
	UX = Fn4148(m, aW, UW+1)
	a = m.M
	if UX == fl {
		kU = fl
		goto cb
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(w7))) = w8
	UY = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, uint32(kS+12))) = UY
	w9 = *(*int32)(unsafe.Add(a, uint32(kT)))
	xa = w9 + 1
	*(*int32)(unsafe.Add(a, uint32(kT))) = xa
	if xa == 0 {
		kU = fl
		goto cb
	}
	fm = w8 + w9*44
	*(*int32)(unsafe.Add(a, uint32(fm))) = 29
	*(*int32)(unsafe.Add(a, uint32(fm+4))) = 0
	ap5 = *(*int64)(unsafe.Add(a, uint32(w5)))
	*(*int64)(unsafe.Add(a, uint32(fm+8))) = ap5
	ap6 = *(*int64)(unsafe.Add(a, uint32(w5)+8))
	*(*int64)(unsafe.Add(a, uint32(fm+16))) = ap6
	kU = 0
cb:
	m.G0 = aW + 16
	if kU != -1 {
		goto d
	}
	c = fl
	goto a
gd:
	TL = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if TL == 0 {
		goto d
	}
	TM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	TN = *(*int32)(unsafe.Add(a, uint32(TM+4)))
	if TN == 0 {
		goto hN
	}
	TO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	TP = *(*int32)(unsafe.Add(a, uint32(TO+4)))
	if TP != 1 {
		goto d
	}
hN:
	if TI&16777216 == 0 {
		goto hO
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	TQ = m.G0
	vP = 32
	u = TQ - vP
	m.G0 = u
	TR = *(*int32)(unsafe.Add(a, uint32(cR+20)))
	TS = *(*int32)(unsafe.Add(a, uint32(cR+28)))
	TT = *(*int32)(unsafe.Add(a, uint32(cR+24)))
	TU = *(*int32)(unsafe.Add(a, uint32(cR+vP)))
	cS = Fn3926(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = TU
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = TT
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = TS
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = TR
	if cS == 0 {
		goto hP
	}
	vQ = Fn4235(m, l0, cS)
	a = m.M
	if 0 <= vQ {
		goto hQ
	}
	vR = 1
hR:
	vS = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < vS {
		goto cc
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = vT
	if vT != 0 {
		goto cc
	}
	Fn2323(m, cS)
	a = m.M
cc:
	vU = 0
	if vR == vU {
		vV = vU
		goto hS
	}
hP:
	vV = -1
hS:
	m.G0 = u + 32
	if vV == -1 {
		c = -1
		goto a
	}
	TX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	TY = *(*int32)(unsafe.Add(a, uint32(TX+732)))
	apt = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = apt
	apu = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = apu
	kC = -1
	vW = b + 1032
	TZ = m.G0
	cT = TZ - 16
	m.G0 = cT
	cU = Fn4260(m, l0, 19699116)
	a = m.M
	if cU == 0 {
		kD = kC
		goto cd
	}
	vX = Fn4234(m, TY, cU)
	a = m.M
	vY = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < vY {
		goto ce
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = vZ
	if vZ != 0 {
		goto ce
	}
	Fn2323(m, cU)
	a = m.M
ce:
	if vX < 0 {
		kD = kC
		goto cd
	}
	T0 = Fn4261(m, l0)
	a = m.M
	apv = *(*int64)(unsafe.Add(a, uint32(vW)+8))
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = apv
	apw = *(*int64)(unsafe.Add(a, uint32(vW)))
	*(*int64)(unsafe.Add(a, uint32(cT))) = apw
	T1 = Fn5004(m, T0, 92, vX<<0|0, cT)
	a = m.M
	if T1 == -1 {
		goto hT
	}
	v0 = 0
hU:
	kD = v0
cd:
	m.G0 = cT + 16
	if kD == -1 {
		c = kC
		goto a
	}
	T2 = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	v1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	T3 = *(*int32)(unsafe.Add(a, uint32(v1+8)))
	T4 = *(*int32)(unsafe.Add(a, uint32(v1)))
	cV = Fn5560(m, T3, T4, T2)
	a = m.M
	apx = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = apx
	apy = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = apy
	v2 = b + 1016
	T5 = m.G0
	cW = T5 - 16
	m.G0 = cW
	if cV != 0 {
		goto hV
	}
	fc = -1
af:
	m.G0 = cW + 16
	if fc == -1 {
		c = -1
		goto a
	}
	T8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kE = *(*int32)(unsafe.Add(a, uint32(T8+28)))
	apB = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = apB
	apC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = apC
	fd = -1
	v8 = b + 1000
	T9 = m.G0
	v9 = 16
	aS = T9 - v9
	m.G0 = aS
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 429496729644
	wa = kE + 8
	apD = *(*int64)(unsafe.Add(a, uint32(wa)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = apD
	kF = kE + v9
	Ua = *(*int32)(unsafe.Add(a, uint32(kF)))
	Ub = Fn4148(m, aS, Ua+1)
	a = m.M
	if Ub == fd {
		kG = fd
		goto cf
	}
	wb = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = wb
	Uc = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	*(*int32)(unsafe.Add(a, uint32(kE+12))) = Uc
	wc = *(*int32)(unsafe.Add(a, uint32(kF)))
	wd = wc + 1
	*(*int32)(unsafe.Add(a, uint32(kF))) = wd
	if wd == 0 {
		kG = fd
		goto cf
	}
	fe = wb + wc*44
	*(*int32)(unsafe.Add(a, uint32(fe))) = 36
	*(*int32)(unsafe.Add(a, uint32(fe+4))) = 0
	apE = *(*int64)(unsafe.Add(a, uint32(v8)))
	*(*int64)(unsafe.Add(a, uint32(fe+8))) = apE
	apF = *(*int64)(unsafe.Add(a, uint32(v8)+8))
	*(*int64)(unsafe.Add(a, uint32(fe+16))) = apF
	kG = 0
cf:
	m.G0 = aS + 16
	if kG != -1 {
		goto d
	}
	c = fd
	goto a
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = 0
	cf = -1
	we = l0 + 48
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	Ud = *(*int32)(unsafe.Add(a, uint32(wf+16)))
	if Ud != 0 {
		wi = wf
		goto cg
	}
	wg = Fn1692(m, 0)
	a = m.M
	wh = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wh+16))) = wg
	if wg != 0 {
		wi = wh
		goto cg
	}
	cg = -1
s:
	if cg == -1 {
		c = cf
		goto a
	}
	Uq = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if Uq == 0 {
		goto d
	}
	Ur = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Us = *(*int32)(unsafe.Add(a, uint32(Ur+4)))
	wy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if Us != 1 {
		goto hW
	}
	Ut = *(*int32)(unsafe.Add(a, uint32(wy+740)))
	apG = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = apG
	apH = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = apH
	wz = b + 968
	Uu = m.G0
	cZ = Uu - 16
	m.G0 = cZ
	wA = -1
	c0 = Fn4260(m, l0, 19699776)
	a = m.M
	if c0 == 0 {
		kI = wA
		goto ch
	}
	wB = Fn4234(m, Ut, c0)
	a = m.M
	wC = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < wC {
		goto ci
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = wD
	if wD != 0 {
		goto ci
	}
	Fn2323(m, c0)
	a = m.M
ci:
	if wB < 0 {
		kI = wA
		goto ch
	}
	Uv = Fn4261(m, l0)
	a = m.M
	apI = *(*int64)(unsafe.Add(a, uint32(wz)+8))
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = apI
	apJ = *(*int64)(unsafe.Add(a, uint32(wz)))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = apJ
	Uw = Fn5004(m, Uv, 82, wB<<0|0, cZ)
	a = m.M
	if Uw == -1 {
		goto hX
	}
	wE = 0
hY:
	kI = wE
ch:
	m.G0 = cZ + 16
	if kI != -1 {
		goto cj
	}
	c = cf
	goto a
hQ:
	TV = Fn4261(m, l0)
	a = m.M
	apr = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = apr
	aps = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = aps
	TW = Fn5004(m, TV, 81, vQ, u)
	a = m.M
	vR = base.B2i32(TW == -1)
	goto hR
hT:
	v0 = -1
	goto hU
hV:
	v3 = Fn4235(m, l0, cV)
	a = m.M
	if 0 <= v3 {
		goto hZ
	}
	fb = -1
h0:
	v6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < v6 {
		fc = fb
		goto af
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = v7
	if v7 != 0 {
		fc = fb
		goto af
	}
	Fn2323(m, cV)
	a = m.M
	fc = fb
	goto af
hZ:
	T6 = Fn4261(m, l0)
	a = m.M
	apz = *(*int64)(unsafe.Add(a, uint32(v2)+8))
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = apz
	apA = *(*int64)(unsafe.Add(a, uint32(v2)))
	*(*int64)(unsafe.Add(a, uint32(cW))) = apA
	v4 = -1
	T7 = Fn5004(m, T6, 81, v3, cW)
	a = m.M
	if T7 == v4 {
		goto h1
	}
	v5 = 0
h2:
	fb = v5
	goto h0
h1:
	v5 = v4
	goto h2
cg:
	Ue = *(*int32)(unsafe.Add(a, uint32(wi+20)))
	if Ue != 0 {
		goto h3
	}
	wj = Fn1692(m, 0)
	a = m.M
	Uf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(Uf+20))) = wj
	if wj == 0 {
		cg = -1
		goto s
	}
h3:
	aT = Fn1809(m, l1)
	a = m.M
	if aT == 0 {
		cg = -1
		goto s
	}
	wk = -1
	Ug = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Uh = *(*int32)(unsafe.Add(a, uint32(Ug+16)))
	Ui = Fn1701(m, Uh, aT)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(aT)))
	if wk < Ui {
		goto h4
	}
	if 1073741823 < ff {
		fg = wk
		goto N
	}
	wl = -1
	wm = ff + wl
	*(*int32)(unsafe.Add(a, uint32(aT))) = wm
	if wm != 0 {
		fg = wl
		goto N
	}
	Fn2323(m, aT)
	a = m.M
	cg = -1
	goto s
N:
	cg = fg
	goto s
h4:
	if 1073741823 < ff {
		goto ck
	}
	wn = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = wn
	if wn != 0 {
		goto ck
	}
	Fn2323(m, aT)
	a = m.M
ck:
	kH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Uj = *(*int32)(unsafe.Add(a, uint32(kH+4)))
	if Uj == 0 {
		goto h5
	}
	Uk = *(*int32)(unsafe.Add(a, uint32(kH+44)))
	if Uk == 0 {
		goto h6
	}
h5:
	Ul = *(*int32)(unsafe.Add(a, uint32(kH+24)))
	cX = Fn1784(m, Ul)
	a = m.M
	if cX != 0 {
		goto h7
	}
	cg = -1
	goto s
cl:
	Uo = *(*int32)(unsafe.Add(a, uint32(wt+20)))
	Up = Fn1701(m, Uo, cY)
	a = m.M
	wu = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < wu {
		goto cm
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = wv
	if wv != 0 {
		goto cm
	}
	Fn2323(m, cY)
	a = m.M
cm:
	ww = -1
	if Up == ww {
		goto h8
	}
	wx = 0
h9:
	fg = wx
	goto N
h6:
	wr = -1
	ws = Fn1784(m, wr)
	a = m.M
	if ws == 0 {
		fg = wr
		goto N
	}
	Un = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	wt = Un
	cY = ws
	goto cl
h7:
	wo = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < wo {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = wo + 1
ia:
	*(*int32)(unsafe.Add(a, uint32(b+2232))) = cX
	wp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	wq = wp + 24
	Um = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = Um + 1
	wt = wp
	cY = cX
	goto cl
h8:
	wx = ww
	goto h9
cj:
	apO = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = apO
	apP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = apP
	wL = b + 952
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	UB = m.G0
	c4 = UB - 16
	m.G0 = c4
	if c3 != 0 {
		goto ib
	}
	fi = -1
ag:
	m.G0 = c4 + 16
	if fi == -1 {
		c = cf
		goto a
	}
	UE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kK = *(*int32)(unsafe.Add(a, uint32(UE+28)))
	apS = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = apS
	apT = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = apT
	wR = 1
	wS = b + 936
	UF = m.G0
	wT = 16
	aU = UF - wT
	m.G0 = aU
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 429496729644
	wU = kK + 8
	apU = *(*int64)(unsafe.Add(a, uint32(wU)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = apU
	kL = -1
	kM = kK + wT
	UG = *(*int32)(unsafe.Add(a, uint32(kM)))
	UH = Fn4148(m, aU, UG+wR)
	a = m.M
	if UH == kL {
		kN = kL
		goto cn
	}
	wV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = wV
	UI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	*(*int32)(unsafe.Add(a, uint32(kK+12))) = UI
	wW = *(*int32)(unsafe.Add(a, uint32(kM)))
	wX = wW + 1
	*(*int32)(unsafe.Add(a, uint32(kM))) = wX
	if wX == 0 {
		kN = kL
		goto cn
	}
	fj = wV + wW*44
	*(*int32)(unsafe.Add(a, uint32(fj))) = 106
	*(*int32)(unsafe.Add(a, uint32(fj+4))) = wR
	apV = *(*int64)(unsafe.Add(a, uint32(wS)))
	*(*int64)(unsafe.Add(a, uint32(fj+8))) = apV
	apW = *(*int64)(unsafe.Add(a, uint32(wS)+8))
	*(*int64)(unsafe.Add(a, uint32(fj+16))) = apW
	kN = 0
cn:
	m.G0 = aU + 16
	if kN == -1 {
		c = cf
		goto a
	}
	UJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kO = *(*int32)(unsafe.Add(a, uint32(UJ+28)))
	apX = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = apX
	apY = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = apY
	wY = b + 920
	UK = m.G0
	wZ = 16
	aV = UK - wZ
	m.G0 = aV
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 429496729644
	w0 = kO + 8
	apZ = *(*int64)(unsafe.Add(a, uint32(w0)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = apZ
	kP = -1
	kQ = kO + wZ
	UL = *(*int32)(unsafe.Add(a, uint32(kQ)))
	UM = Fn4148(m, aV, UL+1)
	a = m.M
	if UM == kP {
		kR = kP
		goto co
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w1
	UN = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(kO+12))) = UN
	w2 = *(*int32)(unsafe.Add(a, uint32(kQ)))
	w3 = w2 + 1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = w3
	if w3 == 0 {
		kR = kP
		goto co
	}
	fk = w1 + w2*44
	*(*int32)(unsafe.Add(a, uint32(fk))) = 29
	*(*int32)(unsafe.Add(a, uint32(fk+4))) = 0
	ap0 = *(*int64)(unsafe.Add(a, uint32(wY)))
	*(*int64)(unsafe.Add(a, uint32(fk+8))) = ap0
	ap1 = *(*int64)(unsafe.Add(a, uint32(wY)+8))
	*(*int64)(unsafe.Add(a, uint32(fk+16))) = ap1
	kR = 0
co:
	m.G0 = aV + 16
	if kR != -1 {
		goto d
	}
	c = cf
	goto a
hW:
	Ux = *(*int32)(unsafe.Add(a, uint32(wy+732)))
	apK = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = apK
	apL = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = apL
	wF = b + 984
	Uy = m.G0
	c1 = Uy - 16
	m.G0 = c1
	wG = -1
	c2 = Fn4260(m, l0, 19699776)
	a = m.M
	if c2 == 0 {
		kJ = wG
		goto cp
	}
	wH = Fn4234(m, Ux, c2)
	a = m.M
	wI = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < wI {
		goto cq
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = wJ
	if wJ != 0 {
		goto cq
	}
	Fn2323(m, c2)
	a = m.M
cq:
	if wH < 0 {
		kJ = wG
		goto cp
	}
	Uz = Fn4261(m, l0)
	a = m.M
	apM = *(*int64)(unsafe.Add(a, uint32(wF)+8))
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = apM
	apN = *(*int64)(unsafe.Add(a, uint32(wF)))
	*(*int64)(unsafe.Add(a, uint32(c1))) = apN
	UA = Fn5004(m, Uz, 92, wH<<0|0, c1)
	a = m.M
	if UA == -1 {
		goto ic
	}
	wK = 0
id:
	kJ = wK
cp:
	m.G0 = c1 + 16
	if kJ == -1 {
		c = cf
		goto a
	}
	goto cj
hX:
	wE = -1
	goto hY
ic:
	wK = -1
	goto id
ib:
	wM = Fn4235(m, l0, c3)
	a = m.M
	if 0 <= wM {
		goto ie
	}
	fh = -1
ig:
	wP = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < wP {
		fi = fh
		goto ag
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = wQ
	if wQ != 0 {
		fi = fh
		goto ag
	}
	Fn2323(m, c3)
	a = m.M
	fi = fh
	goto ag
ie:
	UC = Fn4261(m, l0)
	a = m.M
	apQ = *(*int64)(unsafe.Add(a, uint32(wL)+8))
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = apQ
	apR = *(*int64)(unsafe.Add(a, uint32(wL)))
	*(*int64)(unsafe.Add(a, uint32(c4))) = apR
	wN = -1
	UD = Fn5004(m, UC, 81, wM, c4)
	a = m.M
	if UD == wN {
		goto ih
	}
	wO = 0
ii:
	fh = wO
	goto ig
ih:
	wO = wN
	goto ii
fS:
	*(*int32)(unsafe.Add(a, uint32(xo))) = kY + 1
	ci = xn + kY<<5
	*(*int32)(unsafe.Add(a, uint32(ci+52))) = ch
	*(*int32)(unsafe.Add(a, uint32(ci+48))) = 1
	aqg = *(*int64)(unsafe.Add(a, uint32(fp)))
	*(*int64)(unsafe.Add(a, uint32(ci+56))) = aqg
	aqh = *(*int64)(unsafe.Add(a, uint32(fp)+8))
	*(*int64)(unsafe.Add(a, uint32(ci+64))) = aqh
	*(*int32)(unsafe.Add(a, uint32(ci+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(ci+72))) = c9
	xp = 0
	goto fT
f8:
	yD = -1
	goto f9
fG:
	*(*int32)(unsafe.Add(a, uint32(yT))) = lt + 1
	ck = yS + lt<<5
	*(*int32)(unsafe.Add(a, uint32(ck+52))) = cj
	*(*int32)(unsafe.Add(a, uint32(ck+48))) = yR
	aqQ = *(*int64)(unsafe.Add(a, uint32(fQ)))
	*(*int64)(unsafe.Add(a, uint32(ck+56))) = aqQ
	aqR = *(*int64)(unsafe.Add(a, uint32(fQ)+8))
	*(*int64)(unsafe.Add(a, uint32(ck+64))) = aqR
	*(*int32)(unsafe.Add(a, uint32(ck+76))) = yR
	*(*int32)(unsafe.Add(a, uint32(ck+72))) = db
	yU = 0
	goto fH
fQ:
	zn = -1
	goto fR
fB:
	zV = -1
	goto fC
aY:
	if lQ == 0 {
		goto O
	}
	AX = 8
	Zz = *(*int32)(unsafe.Add(a, uint32(l1+AX)))
	md = *(*int32)(unsafe.Add(a, uint32(Zz+lP<<2+AX)))
	ZA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cn = *(*int32)(unsafe.Add(a, uint32(ZA+28)))
	gn = *(*int32)(unsafe.Add(a, uint32(md)))
	AY = *(*int32)(unsafe.Add(a, uint32(gn+32)))
	AZ = *(*int32)(unsafe.Add(a, uint32(gn+24)))
	A0 = *(*int32)(unsafe.Add(a, uint32(gn+28)))
	A1 = *(*int32)(unsafe.Add(a, uint32(gn+20)))
	if df != 1 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = A0
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = A1
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = AY
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = AZ
	arn = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = arn
	aro = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aro
	gp = -1
	A2 = b + 1240
	ZB = m.G0
	A3 = 16
	bc = ZB - A3
	m.G0 = bc
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 429496729644
	A4 = cn + 8
	arp = *(*int64)(unsafe.Add(a, uint32(A4)))
	*(*int64)(unsafe.Add(a, uint32(bc))) = arp
	me = cn + A3
	ZC = *(*int32)(unsafe.Add(a, uint32(me)))
	ZD = Fn4148(m, bc, ZC+1)
	a = m.M
	if ZD == gp {
		mf = gp
		goto cr
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(A4))) = A5
	ZE = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(cn+12))) = ZE
	A6 = *(*int32)(unsafe.Add(a, uint32(me)))
	A7 = A6 + 1
	*(*int32)(unsafe.Add(a, uint32(me))) = A7
	if A7 == 0 {
		mf = gp
		goto cr
	}
	gq = A5 + A6*44
	*(*int32)(unsafe.Add(a, uint32(gq))) = 29
	*(*int32)(unsafe.Add(a, uint32(gq+4))) = 0
	arq = *(*int64)(unsafe.Add(a, uint32(A2)))
	*(*int64)(unsafe.Add(a, uint32(gq+8))) = arq
	arr = *(*int64)(unsafe.Add(a, uint32(A2)+8))
	*(*int64)(unsafe.Add(a, uint32(gq+16))) = arr
	mf = 0
cr:
	m.G0 = bc + 16
	if mf != -1 {
		goto cs
	}
	h = gp
	goto c
ik:
	lV = Aa
	goto fr
fp:
	Ab = Fn4588(m, 19608672)
	a = m.M
	if Ab == 0 {
		goto ik
	}
	a9 = Ab
	goto fq
fs:
	Al = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if Al < 1 {
		goto il
	}
	Am = Al
	lY = 0
im:
	gd = *(*int32)(unsafe.Add(a, uint32(cm)))
	YP = *(*int32)(unsafe.Add(a, uint32(gd+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+2312)) = YP
	YQ = *(*int32)(unsafe.Add(a, uint32(gd+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2316)) = YQ
	YR = *(*int32)(unsafe.Add(a, uint32(gd+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = YR
	YS = *(*int32)(unsafe.Add(a, uint32(gd+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+2308)) = YS
	YT = *(*int32)(unsafe.Add(a, uint32(w+12)))
	YU = *(*int32)(unsafe.Add(a, uint32(YT+lY)))
	aq7 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aq7
	aq8 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aq8
	YV = Fn4173(m, l0, b+1320, YU, 2)
	a = m.M
	if YV <= -1 {
		goto in
	}
	An = Am + -1
	if An != 0 {
		Am = An
		lY = lY + 4
		goto im
	}
il:
	Aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Aq {
		goto ct
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Ar
	if Ar != 0 {
		goto ct
	}
	Fn2323(m, w)
	a = m.M
ct:
	As = *(*int32)(unsafe.Add(a, uint32(lW)))
	if As == 0 {
		goto cu
	}
	At = *(*int32)(unsafe.Add(a, uint32(b)+2240))
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+2244))
	if 0 < l2 {
		Aw = As
		Ax = At
		goto cv
	}
	ge = Fn2581(m, At, 4)
	a = m.M
	if ge != 0 {
		goto io
	}
	YW = *(*int32)(unsafe.Add(a, _consts[10]))
	YX = Fn1228(m, YW)
	a = m.M
	h = gc
	goto c
in:
	Ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Ao {
		h = gc
		goto c
	}
	lZ = -1
	Ap = Ao + lZ
	*(*int32)(unsafe.Add(a, uint32(w))) = Ap
	if Ap != 0 {
		h = lZ
		goto c
	}
	Fn2323(m, w)
	a = m.M
	h = lZ
	goto c
cu:
	if a7 == dg+-1 {
		goto ip
	}
	Y4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	l6 = *(*int32)(unsafe.Add(a, uint32(Y4+28)))
	Y5 = 0
	aq9 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aq9
	ara = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ara
	gf = -1
	Az = b + 1304
	Y6 = m.G0
	AA = 16
	ba = Y6 - AA
	m.G0 = ba
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 429496729644
	AB = l6 + 8
	arb = *(*int64)(unsafe.Add(a, uint32(AB)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = arb
	l7 = l6 + AA
	Y7 = *(*int32)(unsafe.Add(a, uint32(l7)))
	Y8 = Fn4148(m, ba, Y7+1)
	a = m.M
	if Y8 == gf {
		l8 = gf
		goto cw
	}
	AC = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(AB))) = AC
	Y9 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	*(*int32)(unsafe.Add(a, uint32(l6+12))) = Y9
	AD = *(*int32)(unsafe.Add(a, uint32(l7)))
	AE = AD + 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = AE
	if AE == 0 {
		l8 = gf
		goto cw
	}
	gg = AC + AD*44
	*(*int32)(unsafe.Add(a, uint32(gg))) = 29
	*(*int32)(unsafe.Add(a, uint32(gg+4))) = Y5
	arc = *(*int64)(unsafe.Add(a, uint32(Az)))
	*(*int64)(unsafe.Add(a, uint32(gg+8))) = arc
	ard = *(*int64)(unsafe.Add(a, uint32(Az)+8))
	*(*int64)(unsafe.Add(a, uint32(gg+16))) = ard
	l8 = 0
cw:
	m.G0 = ba + 16
	if l8 == -1 {
		h = gf
		goto c
	}
ip:
	gh = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	if gh == 0 {
		goto cx
	}
	Za = *(*int32)(unsafe.Add(a, uint32(gh)))
	if Za < 1 {
		goto cx
	}
	AF = 0
	l9 = gh + 8
iq:
	AG = -1
	Zb = *(*int32)(unsafe.Add(a, uint32(l9)))
	Zc = Fn4179(m, l0, Zb)
	a = m.M
	if Zc == AG {
		h = AG
		goto c
	}
	AH = AF + 1
	Zd = *(*int32)(unsafe.Add(a, uint32(gh)))
	if AH < Zd {
		AF = AH
		l9 = l9 + 4
		goto iq
	}
cx:
	Ze = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ma = *(*int32)(unsafe.Add(a, uint32(Ze+28)))
	Zf = 0
	are = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = are
	arf = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = arf
	gi = -1
	AI = b + 1288
	Zg = m.G0
	AJ = 16
	bb = Zg - AJ
	m.G0 = bb
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 429496729644
	AK = ma + 8
	arg = *(*int64)(unsafe.Add(a, uint32(AK)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = arg
	mb = ma + AJ
	Zh = *(*int32)(unsafe.Add(a, uint32(mb)))
	Zi = Fn4148(m, bb, Zh+1)
	a = m.M
	if Zi == gi {
		mc = gi
		goto cy
	}
	AL = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(AK))) = AL
	Zj = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	*(*int32)(unsafe.Add(a, uint32(ma+12))) = Zj
	AM = *(*int32)(unsafe.Add(a, uint32(mb)))
	AN = AM + 1
	*(*int32)(unsafe.Add(a, uint32(mb))) = AN
	if AN == 0 {
		mc = gi
		goto cy
	}
	gj = AL + AM*44
	*(*int32)(unsafe.Add(a, uint32(gj))) = 257
	*(*int32)(unsafe.Add(a, uint32(gj+4))) = cl
	arh = *(*int64)(unsafe.Add(a, uint32(AI)))
	*(*int64)(unsafe.Add(a, uint32(gj+8))) = arh
	ari = *(*int64)(unsafe.Add(a, uint32(AI)+8))
	*(*int64)(unsafe.Add(a, uint32(gj+16))) = ari
	mc = 0
cy:
	m.G0 = bb + 16
	if mc == -1 {
		h = gi
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cm)))
	Zk = *(*int32)(unsafe.Add(a, uint32(gk+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+2296)) = Zk
	Zl = *(*int32)(unsafe.Add(a, uint32(gk+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2300)) = Zl
	Zm = *(*int32)(unsafe.Add(a, uint32(gk+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+2288)) = Zm
	Zn = *(*int32)(unsafe.Add(a, uint32(gk+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+2292)) = Zn
	arj = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = arj
	ark = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ark
	AO = b + 1272
	Zo = m.G0
	dh = Zo - 16
	m.G0 = dh
	gl = b + 2244
	Zp = *(*int32)(unsafe.Add(a, uint32(gl)))
	if Zp != 0 {
		goto cz
	}
	gm = 0
ah:
	m.G0 = dh + 16
	if gm == -1 {
		h = -1
		goto c
	}
	AW = a7 + 1
	if AW != dg {
		a7 = AW
		goto fn
	}
	goto aY
cv:
	Ay = -1
	Y2 = *(*int32)(unsafe.Add(a, uint32(Ax)))
	Y3 = Fn4197(m, l0, Aw, Y2, 0)
	a = m.M
	if Y3 == Ay {
		h = Ay
		goto c
	}
	goto cu
io:
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = ge
	l3 = ge + l2<<2
	l4 = l2
ir:
	YY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	YZ = *(*int32)(unsafe.Add(a, uint32(YY+28)))
	Au = YZ + 20
	Y0 = *(*int32)(unsafe.Add(a, uint32(Au)))
	l5 = Y0 + 1
	*(*int32)(unsafe.Add(a, uint32(Au))) = l5
	if l5 == -1 {
		h = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5
	Av = l4 + 1
	if 2147483646 < uint32(l4) {
		l3 = l3 + 4
		l4 = Av
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = Av
	Y1 = *(*int32)(unsafe.Add(a, uint32(lW)))
	Aw = Y1
	Ax = ge
	goto cv
cz:
	Zq = *(*int32)(unsafe.Add(a, uint32(gl)))
	AP = Zq + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = AP
	AQ = Fn4261(m, l0)
	a = m.M
	AR = *(*int32)(unsafe.Add(a, uint32(b+2240)))
	if AP == 0 {
		goto is
	}
	AS = -1
	Zr = *(*int32)(unsafe.Add(a, uint32(gl)))
	Zs = *(*int32)(unsafe.Add(a, uint32(AR+Zr<<2)))
	Zt = Fn5002(m, AQ, Zs)
	a = m.M
	if Zt == AS {
		gm = AS
		goto ah
	}
	Zu = Fn4261(m, l0)
	a = m.M
	arl = *(*int64)(unsafe.Add(a, uint32(AO)+8))
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = arl
	arm = *(*int64)(unsafe.Add(a, uint32(AO)))
	*(*int64)(unsafe.Add(a, uint32(dh))) = arm
	Zv = Fn5004(m, Zu, 29, 0, dh)
	a = m.M
	if -1 < Zv {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b+2244))) = 0
	AU = -1
it:
	AV = b + 2240
	Zy = *(*int32)(unsafe.Add(a, uint32(AV)))
	Fn2582(m, Zy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AV))) = 0
	gm = AU
	goto ah
is:
	AT = -1
	Zw = *(*int32)(unsafe.Add(a, uint32(AR)))
	Zx = Fn5002(m, AQ, Zw)
	a = m.M
	if Zx == AT {
		gm = AT
		goto ah
	}
	AU = 0
	goto it
O:
	ZO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gu = *(*int32)(unsafe.Add(a, uint32(ZO+28)))
	ZP = m.G0
	U = ZP - 16
	m.G0 = U
	Bj = gu + 28
	gv = *(*int32)(unsafe.Add(a, uint32(Bj)))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = gv
	Bk = gu + 24
	ZQ = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ZQ
	Bl = -1
	ZR = Fn4148(m, U, cl)
	a = m.M
	if ZR == Bl {
		Bp = Bl
		goto iu
	}
	mj = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(Bk))) = mj
	Bm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(Bj))) = Bm
	if Bm <= gv {
		goto iv
	}
	Bn = gv
	mk = mj + gv<<2
iw:
	*(*int32)(unsafe.Add(a, uint32(mk))) = -111
	Bo = Bn + 1
	ZS = *(*int32)(unsafe.Add(a, uint32(gu+28)))
	if Bo < ZS {
		Bn = Bo
		mk = mk + 4
		goto iw
	}
iv:
	ZT = *(*int32)(unsafe.Add(a, uint32(gu+16)))
	*(*int32)(unsafe.Add(a, uint32(mj+cl<<2))) = ZT
	Bp = 0
iu:
	m.G0 = U + 16
	if Bp == -1 {
		goto ix
	}
	Bq = 0
iy:
	h = Bq
	goto c
cs:
	Be = *(*int32)(unsafe.Add(a, uint32(md+4)))
	if Be == 0 {
		goto iz
	}
	Bf = -1
	ZJ = Fn4197(m, l0, Be, cl, 0)
	a = m.M
	if ZJ == Bf {
		h = Bf
		goto c
	}
iz:
	gt = *(*int32)(unsafe.Add(a, uint32(md+8)))
	if gt == 0 {
		goto O
	}
	ZK = *(*int32)(unsafe.Add(a, uint32(gt)))
	if ZK < 1 {
		goto O
	}
	mi = gt + 8
	Bg = 0
iA:
	Bh = -1
	ZL = *(*int32)(unsafe.Add(a, uint32(mi)))
	ZM = Fn4179(m, l0, ZL)
	a = m.M
	if ZM == Bh {
		h = Bh
		goto c
	}
	Bi = Bg + 1
	ZN = *(*int32)(unsafe.Add(a, uint32(gt)))
	if Bi < ZN {
		mi = mi + 4
		Bg = Bi
		goto iA
	}
	goto O
ij:
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = A0
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = A1
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = AY
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = AZ
	ars = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ars
	art = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = art
	gr = -1
	A8 = b + 1256
	ZF = m.G0
	A9 = 16
	bd = ZF - A9
	m.G0 = bd
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 429496729644
	Ba = cn + 8
	aru = *(*int64)(unsafe.Add(a, uint32(Ba)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = aru
	mg = cn + A9
	ZG = *(*int32)(unsafe.Add(a, uint32(mg)))
	ZH = Fn4148(m, bd, ZG+1)
	a = m.M
	if ZH == gr {
		mh = gr
		goto cA
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(Ba))) = Bb
	ZI = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(cn+12))) = ZI
	Bc = *(*int32)(unsafe.Add(a, uint32(mg)))
	Bd = Bc + 1
	*(*int32)(unsafe.Add(a, uint32(mg))) = Bd
	if Bd == 0 {
		mh = gr
		goto cA
	}
	gs = Bb + Bc*44
	*(*int32)(unsafe.Add(a, uint32(gs))) = 25
	*(*int32)(unsafe.Add(a, uint32(gs+4))) = 0
	arv = *(*int64)(unsafe.Add(a, uint32(A8)))
	*(*int64)(unsafe.Add(a, uint32(gs+8))) = arv
	arw = *(*int64)(unsafe.Add(a, uint32(A8)+8))
	*(*int64)(unsafe.Add(a, uint32(gs+16))) = arw
	mh = 0
cA:
	m.G0 = bd + 16
	if mh == -1 {
		h = gr
		goto c
	}
	goto cs
ix:
	Bq = -1
	goto iy
fk:
	Bt = -1
	ZX = Fn4150(m, l0, Bs)
	a = m.M
	if ZX == Bt {
		c = Bt
		goto a
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Bu == 0 {
		ml = 1
		goto aW
	}
	Bv = -1
	ZY = Fn4150(m, l0, Bu)
	a = m.M
	if ZY == Bv {
		c = Bv
		goto a
	}
	ml = 2
	goto aW
aV:
	aae = Fn4201(m, l0, l1)
	a = m.M
	aaf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	BF = aaf + 44
	aag = *(*int32)(unsafe.Add(a, uint32(BF)))
	*(*int32)(unsafe.Add(a, uint32(BF))) = aag + -1
	c = aae
	goto a
aU:
	aan = Fn4203(m, l0, l1)
	a = m.M
	aao = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	BJ = aao + 44
	aap = *(*int32)(unsafe.Add(a, uint32(BJ)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = aap + -1
	c = aan
	goto a
cB:
	aax = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = aax
	aay = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = aay
	aaz = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = aaz
	aaA = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = aaA
	arC = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = arC
	arD = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = arD
	gy = b + 1416
	ms = 0
	aaB = m.G0
	mt = aaB - 16
	m.G0 = mt
	aaC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aaC != 0 {
		dj = ms
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(mt)+12)) = ms
	di = Fn3324(m, 16975615, ms)
	a = m.M
	if di != 0 {
		goto iB
	}
	dj = -1
P:
	m.G0 = mt + 16
	if dj == -1 {
		c = -1
		goto a
	}
	goto r
fc:
	mq = 4
	mr = *(*int32)(unsafe.Add(a, uint32(mp+mq)))
	aas = *(*int32)(unsafe.Add(a, uint32(mr+mq)))
	aat = int32(*(*uint8)(unsafe.Add(a, uint32(aas+87))))
	if aat&mq == 0 {
		goto r
	}
	BL = 4
	aau = *(*int32)(unsafe.Add(a, uint32(mr+BL)))
	aav = int32(*(*uint8)(unsafe.Add(a, uint32(aau+87))))
	if aav&BL != 0 {
		goto iC
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	BM = -1
iD:
	if BM < 1 {
		goto r
	}
	goto cB
fd:
	BK = *(*int32)(unsafe.Add(a, uint32(mp+4)))
	if BK == 0 {
		goto r
	}
	aar = *(*int32)(unsafe.Add(a, uint32(BK)))
	if 0 < aar {
		goto cB
	}
	goto r
iC:
	aaw = *(*int32)(unsafe.Add(a, uint32(mr+8)))
	BM = aaw
	goto iD
iB:
	aaD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aaE = *(*int32)(unsafe.Add(a, uint32(gy)))
	aaF = *(*int32)(unsafe.Add(a, uint32(gy)+8))
	BN = 1
	aaG = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	aaH = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	aaI = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	mu = Fn4524(m, di, aaD, aaE, aaF+BN, aaG, aaH+BN, aaI)
	a = m.M
	BO = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < BO {
		dj = mu
		goto P
	}
	BP = BO + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = BP
	if BP != 0 {
		dj = mu
		goto P
	}
	Fn2323(m, di)
	a = m.M
	dj = mu
	goto P
fi:
	Ck = -1
	goto fj
fb:
	abw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mJ = *(*int32)(unsafe.Add(a, uint32(abw+28)))
	arT = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = arT
	arU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = arU
	dm = -1
	Cp = b + 1640
	abx = m.G0
	Cq = 16
	bi = abx - Cq
	m.G0 = bi
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 429496729644
	Cr = mJ + 8
	arV = *(*int64)(unsafe.Add(a, uint32(Cr)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = arV
	mK = mJ + Cq
	aby = *(*int32)(unsafe.Add(a, uint32(mK)))
	abz = Fn4148(m, bi, aby+1)
	a = m.M
	if abz == dm {
		mL = dm
		goto cC
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(Cr))) = Cs
	abA = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(mJ+12))) = abA
	Ct = *(*int32)(unsafe.Add(a, uint32(mK)))
	Cu = Ct + 1
	*(*int32)(unsafe.Add(a, uint32(mK))) = Cu
	if Cu == 0 {
		mL = dm
		goto cC
	}
	gI = Cs + Ct*44
	*(*int32)(unsafe.Add(a, uint32(gI))) = 81
	*(*int32)(unsafe.Add(a, uint32(gI+4))) = mI
	arW = *(*int64)(unsafe.Add(a, uint32(Cp)))
	*(*int64)(unsafe.Add(a, uint32(gI+8))) = arW
	arX = *(*int64)(unsafe.Add(a, uint32(Cp)+8))
	*(*int64)(unsafe.Add(a, uint32(gI+16))) = arX
	mL = 0
cC:
	m.G0 = bi + 16
	if mL == -1 {
		c = dm
		goto a
	}
	abB = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	dn = Fn4236(m, abB, 19619644, 1)
	a = m.M
	if dn != 0 {
		goto iE
	}
	mM = -1
iF:
	if mM < 0 {
		c = dm
		goto a
	}
	abF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mN = *(*int32)(unsafe.Add(a, uint32(abF+28)))
	arY = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = arY
	arZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = arZ
	Cx = b + 1624
	abG = m.G0
	Cy = 16
	bj = abG - Cy
	m.G0 = bj
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 429496729644
	Cz = mN + 8
	ar0 = *(*int64)(unsafe.Add(a, uint32(Cz)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = ar0
	mO = -1
	mP = mN + Cy
	abH = *(*int32)(unsafe.Add(a, uint32(mP)))
	abI = Fn4148(m, bj, abH+1)
	a = m.M
	if abI == mO {
		mQ = mO
		goto cD
	}
	CA = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(Cz))) = CA
	abJ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(mN+12))) = abJ
	CB = *(*int32)(unsafe.Add(a, uint32(mP)))
	CC = CB + 1
	*(*int32)(unsafe.Add(a, uint32(mP))) = CC
	if CC == 0 {
		mQ = mO
		goto cD
	}
	gJ = CA + CB*44
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 81
	*(*int32)(unsafe.Add(a, uint32(gJ+4))) = mM
	ar1 = *(*int64)(unsafe.Add(a, uint32(Cx)))
	*(*int64)(unsafe.Add(a, uint32(gJ+8))) = ar1
	ar2 = *(*int64)(unsafe.Add(a, uint32(Cx)+8))
	*(*int64)(unsafe.Add(a, uint32(gJ+16))) = ar2
	mQ = 0
cD:
	m.G0 = bj + 16
	if mQ != -1 {
		goto iG
	}
	c = -1
	goto a
e9:
	abt = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	abu = *(*int32)(unsafe.Add(a, uint32(abt+728)))
	abv = Fn4234(m, abu, dl)
	a = m.M
	Cn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Cn {
		goto cE
	}
	Co = Cn + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Co
	if Co != 0 {
		goto cE
	}
	Fn2323(m, dl)
	a = m.M
cE:
	mI = abv
	goto fa
iE:
	abC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	abD = *(*int32)(unsafe.Add(a, uint32(abC+728)))
	abE = Fn4234(m, abD, dn)
	a = m.M
	Cv = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < Cv {
		goto cF
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = Cw
	if Cw != 0 {
		goto cF
	}
	Fn2323(m, dn)
	a = m.M
cF:
	mM = abE
	goto iF
iG:
	abK = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if abK == 0 {
		goto iH
	}
	abL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	abM = *(*int32)(unsafe.Add(a, uint32(abL+4)))
	if abM == 0 {
		goto iI
	}
	ar3 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ar3
	ar4 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ar4
	gK = b + 1608
	mR = 0
	abN = m.G0
	mS = abN - 16
	m.G0 = mS
	*(*int32)(unsafe.Add(a, uint32(mS)+12)) = mR
	do = Fn3324(m, 16894952, mR)
	a = m.M
	if do == mR {
		goto ai
	}
	abO = *(*int32)(unsafe.Add(a, uint32(l0)))
	abP = *(*int32)(unsafe.Add(a, uint32(gK)))
	abQ = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	CD = 1
	abR = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	abS = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	Fn4522(m, do, abO, abP, abQ+CD, abR, abS+CD)
	a = m.M
	CE = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < CE {
		goto ai
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = CF
	if CF != 0 {
		goto ai
	}
	Fn2323(m, do)
	a = m.M
ai:
	m.G0 = mS + 16
	c = -1
	goto a
aj:
	nj = *(*int32)(unsafe.Add(a, uint32(co+4)))
	p = *(*int32)(unsafe.Add(a, uint32(co)))
	nk = 0
	r = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if r < r {
		nl = r
		goto cG
	}
	if r <= -1 {
		goto iJ
	}
	nl = r
cG:
	DL = nl - nk
	if 1 <= DL {
		goto iK
	}
	Z = -1
iL:
	if nj == 0 {
		goto iM
	}
	switch Z + 2 {
	case 0:
		c = -1
		goto a
	case 1:
		goto iN
	default:
	}
	DS = Z
iO:
	DT = 1
	y = DS + DT
	gU = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if gU < r {
		nn = gU
		goto cH
	}
	if r <= -1 {
		goto iP
	}
	nn = r
cH:
	DX = gU + y
	DY = 0
	if DY < DX {
		goto iQ
	}
	DZ = DY
iR:
	if y < 0 {
		goto iS
	}
	gV = y
iT:
	D0 = nn - gV
	if 1 <= D0 {
		goto iU
	}
	cs = -1
iV:
	if cs != -2 {
		goto iW
	}
	c = -1
	goto a
iH:
	C0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	C1 = *(*int32)(unsafe.Add(a, uint32(C0+36)))
	if 1 <= C1 {
		goto iX
	}
	C4 = 0
iY:
	if C4 != 0 {
		goto iZ
	}
	ab7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ab8 = *(*int32)(unsafe.Add(a, uint32(ab7+4)))
	if ab8 == 0 {
		goto i0
	}
iZ:
	ab9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	m3 = *(*int32)(unsafe.Add(a, uint32(ab9+732)))
	aca = *(*int32)(unsafe.Add(a, uint32(co)))
	C5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	acb = *(*int32)(unsafe.Add(a, uint32(C5+8)))
	acc = *(*int32)(unsafe.Add(a, uint32(C5)))
	cq = Fn5560(m, acb, acc, aca)
	a = m.M
	if cq != 0 {
		goto i1
	}
	c = -1
	goto a
iI:
	abT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mT = *(*int32)(unsafe.Add(a, uint32(abT+732)))
	abU = *(*int32)(unsafe.Add(a, uint32(co)))
	CG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	abV = *(*int32)(unsafe.Add(a, uint32(CG+8)))
	abW = *(*int32)(unsafe.Add(a, uint32(CG)))
	cp = Fn5560(m, abV, abW, abU)
	a = m.M
	if cp == 0 {
		c = -1
		goto a
	}
	abX = m.G0
	bk = abX - 16
	m.G0 = bk
	CH = -1
	abY = Fn1954(m, mT, cp, bk+12)
	a = m.M
	if abY < 0 {
		W = CH
		goto j
	}
	CI = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if CI != 0 {
		goto i2
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(mT+8)))
	mU = Fn1812(m, CJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = mU
	if mU == 0 {
		W = CH
		goto j
	}
	CK = -1
	abZ = Fn1964(m, mT, cp, mU)
	a = m.M
	if CK < abZ {
		gL = CJ
		goto cI
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	CL = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < CL {
		W = CK
		goto j
	}
	mW = -1
	CM = CL + mW
	*(*int32)(unsafe.Add(a, uint32(mV))) = CM
	if CM == 0 {
		CP = mV
		CQ = mW
		goto cJ
	}
	W = mW
j:
	m.G0 = bk + 16
	CR = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < CR {
		goto cK
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = CS
	if CS != 0 {
		goto cK
	}
	Fn2323(m, cp)
	a = m.M
cK:
	if 0 <= W {
		goto i3
	}
	c = -1
	goto a
cJ:
	Fn2323(m, CP)
	a = m.M
	W = CQ
	goto j
cI:
	mX = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	CN = *(*int32)(unsafe.Add(a, uint32(mX)))
	if CN <= 1073741823 {
		goto i4
	}
	W = gL
	goto j
i2:
	ab0 = Fn1790(m, CI)
	a = m.M
	gL = ab0
	goto cI
i4:
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = CO
	if CO != 0 {
		W = gL
		goto j
	}
	CP = mX
	CQ = gL
	goto cJ
i3:
	ab1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mY = *(*int32)(unsafe.Add(a, uint32(ab1+28)))
	ar5 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ar5
	ar6 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ar6
	gM = -1
	CT = 1
	CU = b + 1592
	ab2 = m.G0
	CV = 16
	bl = ab2 - CV
	m.G0 = bl
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 429496729644
	CW = mY + 8
	ar7 = *(*int64)(unsafe.Add(a, uint32(CW)))
	*(*int64)(unsafe.Add(a, uint32(bl))) = ar7
	mZ = mY + CV
	ab3 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	ab4 = Fn4148(m, bl, ab3+CT)
	a = m.M
	if ab4 == gM {
		m0 = gM
		goto cL
	}
	CX = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(CW))) = CX
	ab5 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	*(*int32)(unsafe.Add(a, uint32(mY+12))) = ab5
	CY = *(*int32)(unsafe.Add(a, uint32(mZ)))
	CZ = CY + 1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = CZ
	if CZ == 0 {
		m0 = gM
		goto cL
	}
	gN = CX + CY*44
	*(*int32)(unsafe.Add(a, uint32(gN))) = 72
	*(*int32)(unsafe.Add(a, uint32(gN+4))) = W<<2 | CT
	ar8 = *(*int64)(unsafe.Add(a, uint32(CU)))
	*(*int64)(unsafe.Add(a, uint32(gN+8))) = ar8
	ar9 = *(*int64)(unsafe.Add(a, uint32(CU)+8))
	*(*int64)(unsafe.Add(a, uint32(gN+16))) = ar9
	m0 = 0
cL:
	m.G0 = bl + 16
	if m0 != -1 {
		goto aj
	}
	c = gM
	goto a
i0:
	acm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	nb = *(*int32)(unsafe.Add(a, uint32(acm+732)))
	acn = *(*int32)(unsafe.Add(a, uint32(co)))
	Dp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aco = *(*int32)(unsafe.Add(a, uint32(Dp+8)))
	acp = *(*int32)(unsafe.Add(a, uint32(Dp)))
	cr = Fn5560(m, aco, acp, acn)
	a = m.M
	if cr != 0 {
		goto i5
	}
	c = -1
	goto a
iX:
	m1 = C0 + 48
	m2 = C1 + -1
i6:
	ab6 = *(*int32)(unsafe.Add(a, uint32(m1)))
	C2 = ab6 + -3
	C3 = base.B2i32(uint32(C2) < 9) & int32(base.Ui32(int32(423))>>(uint(C2&65535)%32))
	if C3 != 0 {
		goto i7
	}
	if m2 != 0 {
		m1 = m1 + 32
		m2 = m2 + -1
		goto i6
	}
i7:
	C4 = C3
	goto iY
i1:
	acd = m.G0
	bm = acd - 16
	m.G0 = bm
	C6 = -1
	ace = Fn1954(m, m3, cq, bm+12)
	a = m.M
	if ace < 0 {
		X = C6
		goto k
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if C7 != 0 {
		goto i8
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(m3+8)))
	m4 = Fn1812(m, C8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = m4
	if m4 == 0 {
		X = C6
		goto k
	}
	C9 = -1
	acf = Fn1964(m, m3, cq, m4)
	a = m.M
	if C9 < acf {
		gO = C8
		goto cM
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Da = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < Da {
		X = C9
		goto k
	}
	m6 = -1
	Db = Da + m6
	*(*int32)(unsafe.Add(a, uint32(m5))) = Db
	if Db == 0 {
		De = m5
		Df = m6
		goto cN
	}
	X = m6
k:
	m.G0 = bm + 16
	Dg = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < Dg {
		goto cO
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = Dh
	if Dh != 0 {
		goto cO
	}
	Fn2323(m, cq)
	a = m.M
cO:
	if 0 <= X {
		goto i9
	}
	c = -1
	goto a
cN:
	Fn2323(m, De)
	a = m.M
	X = Df
	goto k
cM:
	m7 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Dc = *(*int32)(unsafe.Add(a, uint32(m7)))
	if Dc <= 1073741823 {
		goto ja
	}
	X = gO
	goto k
i8:
	acg = Fn1790(m, C7)
	a = m.M
	gO = acg
	goto cM
ja:
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = Dd
	if Dd != 0 {
		X = gO
		goto k
	}
	De = m7
	Df = gO
	goto cN
i9:
	ach = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	m8 = *(*int32)(unsafe.Add(a, uint32(ach+28)))
	asa = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = asa
	asb = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = asb
	gP = -1
	Di = 2
	Dj = b + 1560
	aci = m.G0
	Dk = 16
	bn = aci - Dk
	m.G0 = bn
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 429496729644
	Dl = m8 + 8
	asc = *(*int64)(unsafe.Add(a, uint32(Dl)))
	*(*int64)(unsafe.Add(a, uint32(bn))) = asc
	m9 = m8 + Dk
	acj = *(*int32)(unsafe.Add(a, uint32(m9)))
	ack = Fn4148(m, bn, acj+1)
	a = m.M
	if ack == gP {
		na = gP
		goto cP
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(Dl))) = Dm
	acl = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int32)(unsafe.Add(a, uint32(m8+12))) = acl
	Dn = *(*int32)(unsafe.Add(a, uint32(m9)))
	Do = Dn + 1
	*(*int32)(unsafe.Add(a, uint32(m9))) = Do
	if Do == 0 {
		na = gP
		goto cP
	}
	gQ = Dm + Dn*44
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 72
	*(*int32)(unsafe.Add(a, uint32(gQ+4))) = X<<(uint(Di)%32) | Di
	asd = *(*int64)(unsafe.Add(a, uint32(Dj)))
	*(*int64)(unsafe.Add(a, uint32(gQ+8))) = asd
	ase = *(*int64)(unsafe.Add(a, uint32(Dj)+8))
	*(*int64)(unsafe.Add(a, uint32(gQ+16))) = ase
	na = 0
cP:
	m.G0 = bn + 16
	if na != -1 {
		goto aj
	}
	c = gP
	goto a
i5:
	acq = m.G0
	bo = acq - 16
	m.G0 = bo
	Dq = -1
	acr = Fn1954(m, nb, cr, bo+12)
	a = m.M
	if acr < 0 {
		Y = Dq
		goto l
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if Dr != 0 {
		goto jb
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(nb+8)))
	nc = Fn1812(m, Ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = nc
	if nc == 0 {
		Y = Dq
		goto l
	}
	Dt = -1
	acs = Fn1964(m, nb, cr, nc)
	a = m.M
	if Dt < acs {
		gR = Ds
		goto cQ
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Du = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < Du {
		Y = Dt
		goto l
	}
	ne = -1
	Dv = Du + ne
	*(*int32)(unsafe.Add(a, uint32(nd))) = Dv
	if Dv == 0 {
		Dy = nd
		Dz = ne
		goto cR
	}
	Y = ne
l:
	m.G0 = bo + 16
	DA = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < DA {
		goto cS
	}
	DB = DA + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = DB
	if DB != 0 {
		goto cS
	}
	Fn2323(m, cr)
	a = m.M
cS:
	if 0 <= Y {
		goto jc
	}
	c = -1
	goto a
cR:
	Fn2323(m, Dy)
	a = m.M
	Y = Dz
	goto l
cQ:
	nf = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Dw = *(*int32)(unsafe.Add(a, uint32(nf)))
	if Dw <= 1073741823 {
		goto jd
	}
	Y = gR
	goto l
jb:
	act = Fn1790(m, Dr)
	a = m.M
	gR = act
	goto cQ
jd:
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = Dx
	if Dx != 0 {
		Y = gR
		goto l
	}
	Dy = nf
	Dz = gR
	goto cR
jc:
	acu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ng = *(*int32)(unsafe.Add(a, uint32(acu+28)))
	asf = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = asf
	asg = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = asg
	gS = -1
	DC = b + 1576
	acv = m.G0
	DD = 16
	bp = acv - DD
	m.G0 = bp
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 429496729644
	DE = ng + 8
	ash = *(*int64)(unsafe.Add(a, uint32(DE)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = ash
	nh = ng + DD
	acw = *(*int32)(unsafe.Add(a, uint32(nh)))
	acx = Fn4148(m, bp, acw+1)
	a = m.M
	if acx == gS {
		ni = gS
		goto cT
	}
	DF = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(DE))) = DF
	acy = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	*(*int32)(unsafe.Add(a, uint32(ng+12))) = acy
	DG = *(*int32)(unsafe.Add(a, uint32(nh)))
	DH = DG + 1
	*(*int32)(unsafe.Add(a, uint32(nh))) = DH
	if DH == 0 {
		ni = gS
		goto cT
	}
	gT = DF + DG*44
	*(*int32)(unsafe.Add(a, uint32(gT))) = 72
	*(*int32)(unsafe.Add(a, uint32(gT+4))) = Y << 2
	asi = *(*int64)(unsafe.Add(a, uint32(DC)))
	*(*int64)(unsafe.Add(a, uint32(gT+8))) = asi
	asj = *(*int64)(unsafe.Add(a, uint32(DC)+8))
	*(*int64)(unsafe.Add(a, uint32(gT+16))) = asj
	ni = 0
cT:
	m.G0 = bp + 16
	if ni == -1 {
		c = gS
		goto a
	}
	goto aj
iJ:
	DI = r + r
	DJ = 0
	if DJ < DI {
		goto je
	}
	DK = DJ
jf:
	nl = DK
	goto cG
je:
	DK = DI
	goto jf
iK:
	nm = *(*int32)(unsafe.Add(a, uint32(p+16)))
	DM = int32(uint32(nm)>>2) & 7
	if nm&32 == 0 {
		goto jg
	}
	if nm&64 != 0 {
		goto jh
	}
	DN = 28
ji:
	DO = p + DN
jj:
	DP = -1
	DQ = Fn3378(m, DO+DM*nk, DM, DL, 46, 1)
	a = m.M
	if DQ == DP {
		goto jk
	}
	DR = DQ + nk
jl:
	Z = DR
	goto iL
jg:
	acz = *(*int32)(unsafe.Add(a, uint32(p+28)))
	DO = acz
	goto jj
jh:
	DN = 20
	goto ji
jk:
	DR = DP
	goto jl
cU:
	Fc = mH + 1
	if Fc != Cm {
		mH = Fc
		goto e8
	}
	c = 0
	goto a
iM:
	if Z != -1 {
		goto jm
	}
	asI = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = asI
	asJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = asJ
	ac9 = Fn4173(m, l0, b+1432, p, 2)
	a = m.M
	g9 = ac9
ak:
	Fb = -1
	if g9 == Fb {
		c = Fb
		goto a
	}
	goto cU
cV:
	EW = -1
	if EV != EW {
		goto cU
	}
	c = EW
	goto a
iN:
	asG = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = asG
	asH = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = asH
	ac8 = Fn4173(m, l0, b+1544, nj, 2)
	a = m.M
	EV = ac8
	goto cV
jn:
	asz = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = asz
	asA = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = asA
	EO = -1
	ac2 = Fn4173(m, l0, b+1480, nj, 2)
	a = m.M
	if ac2 == EO {
		c = EO
		goto a
	}
	ac3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	nG = *(*int32)(unsafe.Add(a, uint32(ac3+28)))
	asB = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = asB
	asC = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = asC
	EP = b + 1464
	ac4 = m.G0
	EQ = 16
	bu = ac4 - EQ
	m.G0 = bu
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 429496729644
	ER = nG + 8
	asD = *(*int64)(unsafe.Add(a, uint32(ER)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = asD
	nH = -1
	nI = nG + EQ
	ac5 = *(*int32)(unsafe.Add(a, uint32(nI)))
	ac6 = Fn4148(m, bu, ac5+1)
	a = m.M
	if ac6 == nH {
		nJ = nH
		goto cW
	}
	ES = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(ER))) = ES
	ac7 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(nG+12))) = ac7
	ET = *(*int32)(unsafe.Add(a, uint32(nI)))
	EU = ET + 1
	*(*int32)(unsafe.Add(a, uint32(nI))) = EU
	if EU == 0 {
		nJ = nH
		goto cW
	}
	g5 = ES + ET*44
	*(*int32)(unsafe.Add(a, uint32(g5))) = 29
	*(*int32)(unsafe.Add(a, uint32(g5+4))) = 0
	asE = *(*int64)(unsafe.Add(a, uint32(EP)))
	*(*int64)(unsafe.Add(a, uint32(g5+8))) = asE
	asF = *(*int64)(unsafe.Add(a, uint32(EP)+8))
	*(*int64)(unsafe.Add(a, uint32(g5+16))) = asF
	nJ = 0
cW:
	m.G0 = bu + 16
	EV = nJ
	goto cV
iW:
	np = -1
	if cs == np {
		goto jo
	}
	dp = cs
jp:
	gW = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if y != 0 {
		goto cX
	}
	if dp < gW {
		goto cX
	}
	acB = Fn3457(m, p)
	a = m.M
	x = acB
t:
	if x == 0 {
		c = np
		goto a
	}
	acI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	nr = *(*int32)(unsafe.Add(a, uint32(acI+732)))
	acJ = m.G0
	bq = acJ - 16
	m.G0 = bq
	Ej = -1
	acK = Fn1954(m, nr, x, bq+12)
	a = m.M
	if acK < 0 {
		aa = Ej
		goto m
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if Ek != 0 {
		goto jq
	}
	El = *(*int32)(unsafe.Add(a, uint32(nr+8)))
	ns = Fn1812(m, El)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = ns
	if ns == 0 {
		aa = Ej
		goto m
	}
	Em = -1
	acL = Fn1964(m, nr, x, ns)
	a = m.M
	if Em < acL {
		gZ = El
		goto cY
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	En = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < En {
		aa = Em
		goto m
	}
	nu = -1
	Eo = En + nu
	*(*int32)(unsafe.Add(a, uint32(nt))) = Eo
	if Eo == 0 {
		Er = nt
		Es = nu
		goto cZ
	}
	aa = nu
m:
	m.G0 = bq + 16
	if aa != -1 {
		goto jr
	}
	Ez = 1
js:
	EA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < EA {
		goto c0
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = EB
	if EB != 0 {
		goto c0
	}
	Fn2323(m, x)
	a = m.M
c0:
	if Ez != 0 {
		c = np
		goto a
	}
	if cs == -1 {
		goto jn
	}
	acS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	nA = *(*int32)(unsafe.Add(a, uint32(acS+28)))
	asp = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = asp
	asq = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = asq
	g1 = -1
	EC = b + 1512
	acT = m.G0
	ED = 16
	bs = acT - ED
	m.G0 = bs
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 429496729644
	EE = nA + 8
	asr = *(*int64)(unsafe.Add(a, uint32(EE)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = asr
	nB = nA + ED
	acU = *(*int32)(unsafe.Add(a, uint32(nB)))
	acV = Fn4148(m, bs, acU+1)
	a = m.M
	if acV == g1 {
		nC = g1
		goto c1
	}
	EF = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(EE))) = EF
	acW = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(nA+12))) = acW
	EG = *(*int32)(unsafe.Add(a, uint32(nB)))
	EH = EG + 1
	*(*int32)(unsafe.Add(a, uint32(nB))) = EH
	if EH == 0 {
		nC = g1
		goto c1
	}
	g2 = EF + EG*44
	*(*int32)(unsafe.Add(a, uint32(g2))) = 116
	*(*int32)(unsafe.Add(a, uint32(g2+4))) = 2
	ass = *(*int64)(unsafe.Add(a, uint32(EC)))
	*(*int64)(unsafe.Add(a, uint32(g2+8))) = ass
	ast = *(*int64)(unsafe.Add(a, uint32(EC)+8))
	*(*int64)(unsafe.Add(a, uint32(g2+16))) = ast
	nC = 0
c1:
	m.G0 = bs + 16
	if nC == -1 {
		c = g1
		goto a
	}
	acX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	nD = *(*int32)(unsafe.Add(a, uint32(acX+28)))
	asu = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = asu
	asv = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = asv
	g3 = -1
	EI = b + 1496
	acY = m.G0
	EJ = 16
	bt = acY - EJ
	m.G0 = bt
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = 429496729644
	EK = nD + 8
	asw = *(*int64)(unsafe.Add(a, uint32(EK)))
	*(*int64)(unsafe.Add(a, uint32(bt))) = asw
	nE = nD + EJ
	acZ = *(*int32)(unsafe.Add(a, uint32(nE)))
	ac0 = Fn4148(m, bt, acZ+1)
	a = m.M
	if ac0 == g3 {
		nF = g3
		goto c2
	}
	EL = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(EK))) = EL
	ac1 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	*(*int32)(unsafe.Add(a, uint32(nD+12))) = ac1
	EM = *(*int32)(unsafe.Add(a, uint32(nE)))
	EN = EM + 1
	*(*int32)(unsafe.Add(a, uint32(nE))) = EN
	if EN == 0 {
		nF = g3
		goto c2
	}
	g4 = EL + EM*44
	*(*int32)(unsafe.Add(a, uint32(g4))) = 29
	*(*int32)(unsafe.Add(a, uint32(g4+4))) = 0
	asx = *(*int64)(unsafe.Add(a, uint32(EI)))
	*(*int64)(unsafe.Add(a, uint32(g4+8))) = asx
	asy = *(*int64)(unsafe.Add(a, uint32(EI)+8))
	*(*int64)(unsafe.Add(a, uint32(g4+16))) = asy
	nF = 0
c2:
	m.G0 = bt + 16
	if nF != -1 {
		DS = cs
		goto iO
	}
	c = g3
	goto a
iP:
	DU = gU + r
	DV = 0
	if DV < DU {
		goto jt
	}
	DW = DV
ju:
	nn = DW
	goto cH
jt:
	DW = DU
	goto ju
iU:
	no = *(*int32)(unsafe.Add(a, uint32(p+16)))
	D1 = int32(uint32(no)>>2) & 7
	if no&32 == 0 {
		goto jv
	}
	if no&64 != 0 {
		goto jw
	}
	D2 = 28
jx:
	D3 = p + D2
jy:
	D4 = -1
	D5 = Fn3378(m, D3+D1*gV, D1, D0, 46, DT)
	a = m.M
	if D5 == D4 {
		goto jz
	}
	D6 = D5 + gV
jA:
	cs = D6
	goto iV
iQ:
	DZ = DX
	goto iR
iS:
	gV = DZ
	goto iT
jv:
	acA = *(*int32)(unsafe.Add(a, uint32(p+28)))
	D3 = acA
	goto jy
jw:
	D2 = 20
	goto jx
jz:
	D6 = D4
	goto jA
jo:
	dp = r
	goto jp
cX:
	if y < 0 {
		goto jB
	}
	if dp < gW {
		goto jC
	}
	nq = gW
jD:
	if -1 < nq {
		goto jE
	}
jB:
	acC = 0
	acD = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, acD, 16906276)
	a = m.M
	x = acC
	goto t
jE:
	D7 = 19697544
	if dp < y {
		gY = D7
		goto Q
	}
	if gW <= y {
		gY = D7
		goto Q
	}
	dq = nq - y
	gX = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if gX&64 == 0 {
		goto jF
	}
	if gX&32 == 0 {
		goto jG
	}
	D8 = p + 20
jH:
	D9 = D8 + y
	if dq != 1 {
		goto jI
	}
	Ea = int32(*(*int8)(unsafe.Add(a, uint32(D9))))
	Eb = Ea & 255
	if Ea < 0 {
		goto jJ
	}
	Ec = Eb*24 + 19724404
jK:
	x = Ec
	goto t
jC:
	nq = dp
	goto jD
Q:
	x = gY
	goto t
jF:
	Eg = p + 28
	Eh = int32(uint32(gX)>>2) & 7
	if gX&32 != 0 {
		Ei = Eg
		goto jL
	}
	acG = *(*int32)(unsafe.Add(a, uint32(Eg)))
	Ei = acG
jL:
	acH = Fn3316(m, Eh, Ei+Eh*y, dq)
	a = m.M
	gY = acH
	goto Q
jG:
	acE = *(*int32)(unsafe.Add(a, uint32(p+28)))
	D8 = acE
	goto jH
jI:
	ct = Fn3297(m, dq, 127)
	a = m.M
	if ct != 0 {
		goto jM
	}
	x = 0
	goto t
jJ:
	Ec = Eb<<5 + 19723380
	goto jK
jM:
	Ed = *(*int32)(unsafe.Add(a, uint32(ct+16)))
	if Ed&32 == 0 {
		goto jN
	}
	if Ed&64 != 0 {
		goto jO
	}
	Ee = 28
jP:
	Ef = ct + Ee
jQ:
	if dq == 0 {
		gY = ct
		goto Q
	}
	base.MemoryCopy(m, Ef, D9, dq)
	x = ct
	goto t
jN:
	acF = *(*int32)(unsafe.Add(a, uint32(ct+28)))
	Ef = acF
	goto jQ
jO:
	Ee = 20
	goto jP
jr:
	acN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	nw = *(*int32)(unsafe.Add(a, uint32(acN+28)))
	ask = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ask
	asl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = asl
	Et = b + 1528
	acO = m.G0
	Eu = 16
	br = acO - Eu
	m.G0 = br
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 429496729644
	Ev = nw + 8
	asm = *(*int64)(unsafe.Add(a, uint32(Ev)))
	*(*int64)(unsafe.Add(a, uint32(br))) = asm
	nx = -1
	ny = nw + Eu
	acP = *(*int32)(unsafe.Add(a, uint32(ny)))
	acQ = Fn4148(m, br, acP+1)
	a = m.M
	if acQ == nx {
		nz = nx
		goto c3
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(Ev))) = Ew
	acR = *(*int32)(unsafe.Add(a, uint32(br)+4))
	*(*int32)(unsafe.Add(a, uint32(nw+12))) = acR
	Ex = *(*int32)(unsafe.Add(a, uint32(ny)))
	Ey = Ex + 1
	*(*int32)(unsafe.Add(a, uint32(ny))) = Ey
	if Ey == 0 {
		nz = nx
		goto c3
	}
	g0 = Ew + Ex*44
	*(*int32)(unsafe.Add(a, uint32(g0))) = 71
	*(*int32)(unsafe.Add(a, uint32(g0+4))) = aa
	asn = *(*int64)(unsafe.Add(a, uint32(Et)))
	*(*int64)(unsafe.Add(a, uint32(g0+8))) = asn
	aso = *(*int64)(unsafe.Add(a, uint32(Et)+8))
	*(*int64)(unsafe.Add(a, uint32(g0+16))) = aso
	nz = 0
c3:
	m.G0 = br + 16
	Ez = base.B2i32(nz == -1)
	goto js
cZ:
	Fn2323(m, Er)
	a = m.M
	aa = Es
	goto m
cY:
	nv = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Ep = *(*int32)(unsafe.Add(a, uint32(nv)))
	if Ep <= 1073741823 {
		goto jR
	}
	aa = gZ
	goto m
jq:
	acM = Fn1790(m, Ek)
	a = m.M
	gZ = acM
	goto cY
jR:
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = Eq
	if Eq != 0 {
		aa = gZ
		goto m
	}
	Er = nv
	Es = gZ
	goto cZ
jm:
	cu = *(*int32)(unsafe.Add(a, uint32(co)))
	dr = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(cu+8)))
	if Z < g6 {
		goto jS
	}
	ada = Fn3457(m, cu)
	a = m.M
	z = ada
u:
	if z == 0 {
		c = -1
		goto a
	}
	asK = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = asK
	asL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = asL
	nL = Fn4173(m, l0, b+1448, z, 2)
	a = m.M
	E9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < E9 {
		g9 = nL
		goto ak
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Fa
	if Fa != 0 {
		g9 = nL
		goto ak
	}
	Fn2323(m, z)
	a = m.M
	g9 = nL
	goto ak
jS:
	if Z < g6 {
		goto jT
	}
	nK = g6
jU:
	if !(-1 < nK) {
		adb = 0
		adc = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, adc, 16906276)
		a = m.M
		z = adb
		goto u
	}
	EX = 19697544
	if Z < dr {
		g8 = EX
		goto R
	}
	if g6 <= dr {
		g8 = EX
		goto R
	}
	ds = nK - dr
	g7 = *(*int32)(unsafe.Add(a, uint32(cu+16)))
	if g7&64 == 0 {
		goto jV
	}
	if g7&32 == 0 {
		goto jW
	}
	EY = cu + 20
jX:
	EZ = EY + dr
	if ds != 1 {
		goto jY
	}
	E0 = int32(*(*int8)(unsafe.Add(a, uint32(EZ))))
	E1 = E0 & 255
	if E0 < 0 {
		goto jZ
	}
	E2 = E1*24 + 19724404
j0:
	z = E2
	goto u
jT:
	nK = Z
	goto jU
R:
	z = g8
	goto u
jV:
	E6 = cu + 28
	E7 = int32(uint32(g7)>>2) & 7
	if g7&32 != 0 {
		E8 = E6
		goto j1
	}
	adf = *(*int32)(unsafe.Add(a, uint32(E6)))
	E8 = adf
j1:
	adg = Fn3316(m, E7, E8+E7*dr, ds)
	a = m.M
	g8 = adg
	goto R
jW:
	add = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	EY = add
	goto jX
jY:
	cv = Fn3297(m, ds, 127)
	a = m.M
	if cv != 0 {
		goto j2
	}
	z = 0
	goto u
jZ:
	E2 = E1<<5 + 19723380
	goto j0
j2:
	E3 = *(*int32)(unsafe.Add(a, uint32(cv+16)))
	if E3&32 == 0 {
		goto j3
	}
	if E3&64 != 0 {
		goto j4
	}
	E4 = 28
j5:
	E5 = cv + E4
j6:
	if ds == 0 {
		g8 = cv
		goto R
	}
	base.MemoryCopy(m, E5, EZ, ds)
	z = cv
	goto u
j3:
	ade = *(*int32)(unsafe.Add(a, uint32(cv+28)))
	E5 = ade
	goto j6
j4:
	E4 = 20
	goto j5
e5:
	adh = *(*int32)(unsafe.Add(a, uint32(Fd)))
	q = adh
	goto e6
e7:
	adn = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	du = Fn4236(m, adn, dt, 1)
	a = m.M
	if du != 0 {
		goto j7
	}
	nM = -1
j8:
	if 0 <= nM {
		goto j9
	}
	Fm = 1
ka:
	Fn = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Fn {
		goto c4
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = Fo
	if Fo != 0 {
		goto c4
	}
	Fn2323(m, dt)
	a = m.M
c4:
	dv = -1
	if Fm != 0 {
		c = dv
		goto a
	}
	if q != 0 {
		goto kb
	}
	A = 19731580
al:
	if A == 0 {
		c = dv
		goto a
	}
	Fy = 1
	if q < Fy {
		goto c5
	}
	if q == 1 {
		FF = 0
		goto kc
	}
	Fz = l1 + 8
	FA = 0
	dx = 12
kd:
	adC = *(*int32)(unsafe.Add(a, uint32(Fz)))
	adD = *(*int32)(unsafe.Add(a, uint32(adC+dx+-4)))
	nT = *(*int32)(unsafe.Add(a, uint32(adD)))
	FB = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < FB {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(nT))) = FB + 1
ke:
	FC = A + dx
	*(*int32)(unsafe.Add(a, uint32(FC+4))) = nT
	adE = *(*int32)(unsafe.Add(a, uint32(Fz)))
	adF = *(*int32)(unsafe.Add(a, uint32(adE+dx)))
	nU = *(*int32)(unsafe.Add(a, uint32(adF)))
	FD = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < FD {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(nU))) = FD + 1
kf:
	FE = 8
	*(*int32)(unsafe.Add(a, uint32(FC+FE))) = nU
	nV = FA + 2
	if q&2147483646 != nV {
		FA = nV
		dx = dx + FE
		goto kd
	}
	if q&1 == 0 {
		goto c5
	}
	FF = nV
kc:
	FG = 8
	adG = *(*int32)(unsafe.Add(a, uint32(l1+FG)))
	FH = FF << 2
	adH = *(*int32)(unsafe.Add(a, uint32(adG+FH+FG)))
	nW = *(*int32)(unsafe.Add(a, uint32(adH)))
	FI = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < FI {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(nW))) = FI + 1
kg:
	*(*int32)(unsafe.Add(a, uint32(A+16+FH))) = nW
c5:
	adI = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	adJ = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	adK = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	FJ = 44
	adL = *(*int32)(unsafe.Add(a, uint32(l1+FJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = adL
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = adK
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = adJ
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = adI
	adM = *(*int32)(unsafe.Add(a, uint32(l0+FJ)))
	dy = Fn4236(m, adM, A, 1)
	a = m.M
	if dy != 0 {
		goto kh
	}
	nX = -1
ki:
	if nX < 0 {
		FS = Fy
		goto kj
	}
	adQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	nY = *(*int32)(unsafe.Add(a, uint32(adQ+28)))
	asR = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = asR
	asS = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = asS
	FM = b + 1848
	adR = m.G0
	FN = 16
	bw = adR - FN
	m.G0 = bw
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 429496729644
	FO = nY + 8
	asT = *(*int64)(unsafe.Add(a, uint32(FO)))
	*(*int64)(unsafe.Add(a, uint32(bw))) = asT
	nZ = -1
	n0 = nY + FN
	adS = *(*int32)(unsafe.Add(a, uint32(n0)))
	adT = Fn4148(m, bw, adS+1)
	a = m.M
	if adT == nZ {
		n1 = nZ
		goto c6
	}
	FP = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(FO))) = FP
	adU = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	*(*int32)(unsafe.Add(a, uint32(nY+12))) = adU
	FQ = *(*int32)(unsafe.Add(a, uint32(n0)))
	FR = FQ + 1
	*(*int32)(unsafe.Add(a, uint32(n0))) = FR
	if FR == 0 {
		n1 = nZ
		goto c6
	}
	hd = FP + FQ*44
	*(*int32)(unsafe.Add(a, uint32(hd))) = 81
	*(*int32)(unsafe.Add(a, uint32(hd+4))) = nX
	asU = *(*int64)(unsafe.Add(a, uint32(FM)))
	*(*int64)(unsafe.Add(a, uint32(hd+8))) = asU
	asV = *(*int64)(unsafe.Add(a, uint32(FM)+8))
	*(*int64)(unsafe.Add(a, uint32(hd+16))) = asV
	n1 = 0
c6:
	m.G0 = bw + 16
	FS = base.B2i32(n1 == -1)
kj:
	FT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < FT {
		goto c7
	}
	FU = FT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = FU
	if FU != 0 {
		goto c7
	}
	Fn2323(m, A)
	a = m.M
c7:
	if FS != 0 {
		c = dv
		goto a
	}
	FV = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if FV != 0 {
		goto kk
	}
	he = 19697544
kl:
	FW = 8
	adV = *(*int32)(unsafe.Add(a, uint32(l1+FW)))
	FX = *(*int32)(unsafe.Add(a, uint32(adV+FW)))
	adW = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if adW == 0 {
		goto km
	}
	bx = *(*int32)(unsafe.Add(a, uint32(FX)))
	dz = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	n2 = dz & 32
	switch int32(uint32(dz)>>2)&7 + -1 {
	case 0:
		goto kn
	case 1:
		goto ko
	default:
	}
	if n2 == 0 {
		goto kp
	}
	if dz&64 != 0 {
		goto kq
	}
	F0 = 28
kr:
	F1 = bx + F0
ks:
	ad4 = *(*int32)(unsafe.Add(a, uint32(F1)))
	dA = ad4
S:
	F2 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if dA != 42 {
		goto kt
	}
	ad5 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = ad5
	ad6 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = ad6
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = F2
	ad7 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = ad7
	asW = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = asW
	asX = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = asX
	hf = b + 1800
	n3 = 0
	ad8 = m.G0
	n4 = ad8 - 16
	m.G0 = n4
	*(*int32)(unsafe.Add(a, uint32(n4)+12)) = n3
	dB = Fn3324(m, 17003108, n3)
	a = m.M
	if dB == n3 {
		goto am
	}
	ad9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aea = *(*int32)(unsafe.Add(a, uint32(hf)))
	aeb = *(*int32)(unsafe.Add(a, uint32(hf)+8))
	F3 = 1
	aec = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	aed = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	Fn4522(m, dB, ad9, aea, aeb+F3, aec, aed+F3)
	a = m.M
	F4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < F4 {
		goto am
	}
	F5 = F4 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = F5
	if F5 != 0 {
		goto am
	}
	Fn2323(m, dB)
	a = m.M
am:
	m.G0 = n4 + 16
	c = -1
	goto a
j9:
	adr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	nN = *(*int32)(unsafe.Add(a, uint32(adr+28)))
	asM = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = asM
	asN = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = asN
	Fg = b + 1864
	ads = m.G0
	Fh = 16
	bv = ads - Fh
	m.G0 = bv
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 429496729644
	Fi = nN + 8
	asO = *(*int64)(unsafe.Add(a, uint32(Fi)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = asO
	nO = -1
	nP = nN + Fh
	adt = *(*int32)(unsafe.Add(a, uint32(nP)))
	adu = Fn4148(m, bv, adt+1)
	a = m.M
	if adu == nO {
		nQ = nO
		goto c8
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(Fi))) = Fj
	adv = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	*(*int32)(unsafe.Add(a, uint32(nN+12))) = adv
	Fk = *(*int32)(unsafe.Add(a, uint32(nP)))
	Fl = Fk + 1
	*(*int32)(unsafe.Add(a, uint32(nP))) = Fl
	if Fl == 0 {
		nQ = nO
		goto c8
	}
	ha = Fj + Fk*44
	*(*int32)(unsafe.Add(a, uint32(ha))) = 81
	*(*int32)(unsafe.Add(a, uint32(ha+4))) = nM
	asP = *(*int64)(unsafe.Add(a, uint32(Fg)))
	*(*int64)(unsafe.Add(a, uint32(ha+8))) = asP
	asQ = *(*int64)(unsafe.Add(a, uint32(Fg)+8))
	*(*int64)(unsafe.Add(a, uint32(ha+16))) = asQ
	nQ = 0
c8:
	m.G0 = bv + 16
	Fm = base.B2i32(nQ == -1)
	goto ka
j7:
	ado = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	adp = *(*int32)(unsafe.Add(a, uint32(ado+728)))
	adq = Fn4234(m, adp, du)
	a = m.M
	Fe = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Fe {
		goto c9
	}
	Ff = Fe + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Ff
	if Ff != 0 {
		goto c9
	}
	Fn2323(m, du)
	a = m.M
c9:
	nM = adq
	goto j8
kb:
	if !(-1 < q) {
		Fn4503(m, 16937735, 40)
		a = m.M
		A = 0
		goto al
	}
	if 20 < uint32(q) {
		goto ku
	}
	adw = 0
	adx = *(*int32)(unsafe.Add(a, _consts[3]))
	hb = adx + q<<3
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[14])))
	if hc == adw {
		goto da
	}
	ady = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[14]))) = ady
	adz = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[15]))) = adz + -1
	Fn2386(m, hc)
	a = m.M
	nR = hc
kv:
	*(*int32)(unsafe.Add(a, uint32(nR+12))) = -1
	dw = nR
kw:
	Fr = q << 2
	if Fr == 0 {
		goto kx
	}
	base.MemoryFill(m, dw+16, int32(0), Fr)
kx:
	Fs = *(*int32)(unsafe.Add(a, _consts[3]))
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs+3836)))
	Fu = Ft + 4
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)))
	nS = dw + -8
	*(*int32)(unsafe.Add(a, uint32(Fv))) = nS
	Fw = dw + -4
	adA = *(*int32)(unsafe.Add(a, uint32(Fw)))
	*(*int32)(unsafe.Add(a, uint32(Fw))) = Fv | adA&3
	Fx = Fs + 3824
	adB = *(*int32)(unsafe.Add(a, uint32(Fx)))
	*(*int32)(unsafe.Add(a, uint32(Fx))) = adB + 1
	*(*int32)(unsafe.Add(a, uint32(nS))) = Ft
	*(*int32)(unsafe.Add(a, uint32(Fu))) = nS
	A = dw
	goto al
db:
	A = 0
	goto al
ky:
	Fq = Fn4493(m)
	a = m.M
	if Fq != 0 {
		dw = Fq
		goto kw
	}
	goto db
da:
	Fp = Fn4590(m, 19637168, q)
	a = m.M
	if Fp != 0 {
		nR = Fp
		goto kv
	}
	goto db
ku:
	if 536870907 < uint32(q) {
		goto ky
	}
	goto da
kh:
	adN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	adO = *(*int32)(unsafe.Add(a, uint32(adN+728)))
	adP = Fn4234(m, adO, dy)
	a = m.M
	FK = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < FK {
		goto dc
	}
	FL = FK + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = FL
	if FL != 0 {
		goto dc
	}
	Fn2323(m, dy)
	a = m.M
dc:
	nX = adP
	goto ki
kk:
	he = FV
	goto kl
an:
	if q < 1 {
		goto ao
	}
	G4 = 8
	afg = *(*int32)(unsafe.Add(a, uint32(l1+G4)))
	hm = *(*int32)(unsafe.Add(a, uint32(afg+G4)))
	bD = *(*int32)(unsafe.Add(a, uint32(hm)))
	dG = *(*int32)(unsafe.Add(a, uint32(bD+16)))
	ot = dG & 32
	switch int32(uint32(dG)>>2)&7 + -1 {
	case 0:
		goto kz
	case 1:
		goto kA
	default:
	}
	if ot == 0 {
		goto kB
	}
	if dG&64 != 0 {
		goto kC
	}
	G7 = 28
kD:
	G8 = bD + G7
kE:
	afo = *(*int32)(unsafe.Add(a, uint32(G8)))
	dH = afo
T:
	if dH == 42 {
		goto eA
	}
	G9 = l1 + 32
	afp = *(*int32)(unsafe.Add(a, uint32(G9)))
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = afp
	Ha = l1 + 40
	afq = *(*int32)(unsafe.Add(a, uint32(Ha)))
	*(*int32)(unsafe.Add(a, uint32(b)+2308)) = afq
	Hb = l1 + 36
	afr = *(*int32)(unsafe.Add(a, uint32(Hb)))
	*(*int32)(unsafe.Add(a, uint32(b)+2312)) = afr
	Hc = l1 + 44
	afs = *(*int32)(unsafe.Add(a, uint32(Hc)))
	*(*int32)(unsafe.Add(a, uint32(b)+2316)) = afs
	aft = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	afu = *(*int32)(unsafe.Add(a, uint32(aft+732)))
	afv = *(*int32)(unsafe.Add(a, uint32(hm)))
	ate = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ate
	atf = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = atf
	ou = -1
	Hd = b + 1752
	afw = m.G0
	dI = afw - 16
	m.G0 = dI
	dJ = Fn4260(m, l0, afv)
	a = m.M
	if dJ == 0 {
		ov = ou
		goto dd
	}
	He = Fn4234(m, afu, dJ)
	a = m.M
	Hf = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < Hf {
		goto de
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Hg
	if Hg != 0 {
		goto de
	}
	Fn2323(m, dJ)
	a = m.M
de:
	if He < 0 {
		ov = ou
		goto dd
	}
	afx = Fn4261(m, l0)
	a = m.M
	atg = *(*int64)(unsafe.Add(a, uint32(Hd)+8))
	*(*int64)(unsafe.Add(a, uint32(dI)+8)) = atg
	ath = *(*int64)(unsafe.Add(a, uint32(Hd)))
	*(*int64)(unsafe.Add(a, uint32(dI))) = ath
	afy = Fn5004(m, afx, 71, He<<0|0, dI)
	a = m.M
	if afy == -1 {
		goto kF
	}
	Hh = 0
kG:
	ov = Hh
dd:
	m.G0 = dI + 16
	if ov == -1 {
		c = ou
		goto a
	}
	afz = *(*int32)(unsafe.Add(a, uint32(Hb)))
	*(*int32)(unsafe.Add(a, uint32(b)+2296)) = afz
	afA = *(*int32)(unsafe.Add(a, uint32(Hc)))
	*(*int32)(unsafe.Add(a, uint32(b)+2300)) = afA
	afB = *(*int32)(unsafe.Add(a, uint32(G9)))
	*(*int32)(unsafe.Add(a, uint32(b)+2288)) = afB
	afC = *(*int32)(unsafe.Add(a, uint32(Ha)))
	*(*int32)(unsafe.Add(a, uint32(b)+2292)) = afC
	Hi = *(*int32)(unsafe.Add(a, uint32(hm+4)))
	afD = *(*int32)(unsafe.Add(a, uint32(hm)))
	ati = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ati
	atj = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = atj
	if Hi != 0 {
		goto kH
	}
	Hj = afD
kI:
	afE = Fn4173(m, l0, b+1736, Hj, 2)
	a = m.M
	if afE == -1 {
		c = -1
		goto a
	}
	if q == 1 {
		goto ao
	}
	Hk = l1 + 32
	Hl = l1 + 40
	Hm = l1 + 36
	Hn = l1 + 44
	ow = 12
	Ho = q + -1
kJ:
	afF = *(*int32)(unsafe.Add(a, uint32(Hk)))
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = afF
	afG = *(*int32)(unsafe.Add(a, uint32(Hl)))
	*(*int32)(unsafe.Add(a, uint32(b)+2308)) = afG
	afH = *(*int32)(unsafe.Add(a, uint32(Hm)))
	*(*int32)(unsafe.Add(a, uint32(b)+2312)) = afH
	afI = *(*int32)(unsafe.Add(a, uint32(Hn)))
	*(*int32)(unsafe.Add(a, uint32(b)+2316)) = afI
	afJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ox = *(*int32)(unsafe.Add(a, uint32(afJ+ow)))
	afK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	afL = *(*int32)(unsafe.Add(a, uint32(ox)))
	afM = *(*int32)(unsafe.Add(a, uint32(afK+732)))
	atk = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = atk
	atl = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = atl
	Hp = b + 1720
	afN = m.G0
	dK = afN - 16
	m.G0 = dK
	Hq = -1
	dL = Fn4260(m, l0, afL)
	a = m.M
	if dL == 0 {
		oy = Hq
		goto df
	}
	Hr = Fn4234(m, afM, dL)
	a = m.M
	Hs = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < Hs {
		goto dg
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = Ht
	if Ht != 0 {
		goto dg
	}
	Fn2323(m, dL)
	a = m.M
dg:
	if Hr < 0 {
		oy = Hq
		goto df
	}
	afO = Fn4261(m, l0)
	a = m.M
	atm = *(*int64)(unsafe.Add(a, uint32(Hp)+8))
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = atm
	atn = *(*int64)(unsafe.Add(a, uint32(Hp)))
	*(*int64)(unsafe.Add(a, uint32(dK))) = atn
	afP = Fn5004(m, afO, 71, Hr<<0|0, dK)
	a = m.M
	if afP == -1 {
		goto kK
	}
	Hu = 0
kL:
	oy = Hu
df:
	m.G0 = dK + 16
	if oy != -1 {
		goto kM
	}
	c = -1
	goto a
km:
	Gu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu+36)))
	if 1 <= Gv {
		goto kN
	}
	Gy = 0
kO:
	if Gy != 0 {
		goto dh
	}
	aeG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aeH = *(*int32)(unsafe.Add(a, uint32(aeG+4)))
	if aeH != 0 {
		goto dh
	}
	bA = *(*int32)(unsafe.Add(a, uint32(FX)))
	dD = *(*int32)(unsafe.Add(a, uint32(bA+16)))
	oi = dD & 32
	switch int32(uint32(dD)>>2)&7 + -1 {
	case 0:
		goto kP
	case 1:
		goto kQ
	default:
	}
	if oi == 0 {
		goto kR
	}
	if dD&64 != 0 {
		goto kS
	}
	GB = 28
kT:
	aeO = *(*int32)(unsafe.Add(a, uint32(bA+GB)))
	cx = aeO
v:
	if cx != 42 {
		goto kU
	}
dh:
	aeR = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aeS = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	aeT = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aeU = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	aeV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	oj = *(*int32)(unsafe.Add(a, uint32(aeV+732)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = aeU
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = aeT
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = aeS
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = aeR
	GC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aeW = *(*int32)(unsafe.Add(a, uint32(GC+8)))
	aeX = *(*int32)(unsafe.Add(a, uint32(GC)))
	cy = Fn5560(m, aeW, aeX, he)
	a = m.M
	if cy == 0 {
		c = dv
		goto a
	}
	aeY = m.G0
	bB = aeY - 16
	m.G0 = bB
	GD = -1
	aeZ = Fn1954(m, oj, cy, bB+12)
	a = m.M
	if aeZ < 0 {
		ac = GD
		goto n
	}
	GE = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if GE != 0 {
		goto kV
	}
	GF = *(*int32)(unsafe.Add(a, uint32(oj+8)))
	ok = Fn1812(m, GF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = ok
	if ok == 0 {
		ac = GD
		goto n
	}
	GG = -1
	ae0 = Fn1964(m, oj, cy, ok)
	a = m.M
	if GG < ae0 {
		hj = GF
		goto di
	}
	ol = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	GH = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < GH {
		ac = GG
		goto n
	}
	om = -1
	GI = GH + om
	*(*int32)(unsafe.Add(a, uint32(ol))) = GI
	if GI == 0 {
		GL = ol
		GM = om
		goto dj
	}
	ac = om
n:
	m.G0 = bB + 16
	GN = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < GN {
		goto dk
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = GO
	if GO != 0 {
		goto dk
	}
	Fn2323(m, cy)
	a = m.M
dk:
	if ac <= -1 {
		c = dv
		goto a
	}
	ae2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	oo = *(*int32)(unsafe.Add(a, uint32(ae2+28)))
	as5 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = as5
	as6 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = as6
	hk = -1
	GP = 2
	GQ = b + 1768
	ae3 = m.G0
	GR = 16
	bC = ae3 - GR
	m.G0 = bC
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 429496729644
	GS = oo + 8
	as7 = *(*int64)(unsafe.Add(a, uint32(GS)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = as7
	op = oo + GR
	ae4 = *(*int32)(unsafe.Add(a, uint32(op)))
	ae5 = Fn4148(m, bC, ae4+1)
	a = m.M
	if ae5 == hk {
		oq = hk
		goto dl
	}
	GT = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(GS))) = GT
	ae6 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, uint32(oo+12))) = ae6
	GU = *(*int32)(unsafe.Add(a, uint32(op)))
	GV = GU + 1
	*(*int32)(unsafe.Add(a, uint32(op))) = GV
	if GV == 0 {
		oq = hk
		goto dl
	}
	hl = GT + GU*44
	*(*int32)(unsafe.Add(a, uint32(hl))) = 72
	*(*int32)(unsafe.Add(a, uint32(hl+4))) = ac<<(uint(GP)%32) | GP
	as8 = *(*int64)(unsafe.Add(a, uint32(GQ)))
	*(*int64)(unsafe.Add(a, uint32(hl+8))) = as8
	as9 = *(*int64)(unsafe.Add(a, uint32(GQ)+8))
	*(*int64)(unsafe.Add(a, uint32(hl+16))) = as9
	oq = 0
dl:
	m.G0 = bC + 16
	if oq != -1 {
		goto an
	}
	c = hk
	goto a
ko:
	if n2 == 0 {
		goto kW
	}
	if dz&64 != 0 {
		goto kX
	}
	FZ = 28
kY:
	ad0 = int32(*(*uint16)(unsafe.Add(a, uint32(bx+FZ))))
	dA = ad0
	goto S
kn:
	if n2 == 0 {
		goto kZ
	}
	if dz&64 != 0 {
		goto k0
	}
	FY = 28
k1:
	adX = int32(*(*uint8)(unsafe.Add(a, uint32(bx+FY))))
	dA = adX
	goto S
kZ:
	adY = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	adZ = int32(*(*uint8)(unsafe.Add(a, uint32(adY))))
	dA = adZ
	goto S
k0:
	FY = 20
	goto k1
kW:
	ad1 = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	ad2 = int32(*(*uint16)(unsafe.Add(a, uint32(ad1))))
	dA = ad2
	goto S
kX:
	FZ = 20
	goto kY
kp:
	ad3 = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	F1 = ad3
	goto ks
kq:
	F0 = 20
	goto kr
kt:
	aee = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	aef = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aeg = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = aeg
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = aef
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = aee
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = F2
	aeh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aei = *(*int32)(unsafe.Add(a, uint32(aeh+4)))
	if aei == 0 {
		goto k2
	}
	asY = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = asY
	asZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = asZ
	hg = b + 1832
	n5 = 0
	aej = m.G0
	n6 = aej - 16
	m.G0 = n6
	*(*int32)(unsafe.Add(a, uint32(n6)+12)) = n5
	dC = Fn3324(m, 16894952, n5)
	a = m.M
	if dC == n5 {
		goto ap
	}
	aek = *(*int32)(unsafe.Add(a, uint32(l0)))
	ael = *(*int32)(unsafe.Add(a, uint32(hg)))
	aem = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	F6 = 1
	aen = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	aeo = *(*int32)(unsafe.Add(a, uint32(hg)+12))
	Fn4522(m, dC, aek, ael, aem+F6, aen, aeo+F6)
	a = m.M
	F7 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < F7 {
		goto ap
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = F8
	if F8 != 0 {
		goto ap
	}
	Fn2323(m, dC)
	a = m.M
ap:
	m.G0 = n6 + 16
	c = -1
	goto a
k2:
	aep = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aeq = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	aer = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aes = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	aet = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	n7 = *(*int32)(unsafe.Add(a, uint32(aet+732)))
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = aes
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = aer
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = aeq
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = aep
	F9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aeu = *(*int32)(unsafe.Add(a, uint32(F9+8)))
	aev = *(*int32)(unsafe.Add(a, uint32(F9)))
	cw = Fn5560(m, aeu, aev, he)
	a = m.M
	if cw == 0 {
		goto k3
	}
	aew = m.G0
	by = aew - 16
	m.G0 = by
	Ga = -1
	aex = Fn1954(m, n7, cw, by+12)
	a = m.M
	if aex < 0 {
		ab = Ga
		goto o
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if Gb != 0 {
		goto k4
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(n7+8)))
	n8 = Fn1812(m, Gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = n8
	if n8 == 0 {
		ab = Ga
		goto o
	}
	Gd = -1
	aey = Fn1964(m, n7, cw, n8)
	a = m.M
	if Gd < aey {
		hh = Gc
		goto dm
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Ge = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < Ge {
		ab = Gd
		goto o
	}
	oa = -1
	Gf = Ge + oa
	*(*int32)(unsafe.Add(a, uint32(n9))) = Gf
	if Gf == 0 {
		Gi = n9
		Gj = oa
		goto dn
	}
	ab = oa
o:
	m.G0 = by + 16
	Gk = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < Gk {
		goto do
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = Gl
	if Gl != 0 {
		goto do
	}
	Fn2323(m, cw)
	a = m.M
do:
	Gm = -1
	if Gm < ab {
		goto k5
	}
k3:
	c = -1
	goto a
k5:
	aeA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	oc = *(*int32)(unsafe.Add(a, uint32(aeA+28)))
	as0 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = as0
	as1 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = as1
	Gn = 1
	Go = b + 1816
	aeB = m.G0
	Gp = 16
	bz = aeB - Gp
	m.G0 = bz
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = 429496729644
	Gq = oc + 8
	as2 = *(*int64)(unsafe.Add(a, uint32(Gq)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = as2
	od = -1
	oe = oc + Gp
	aeC = *(*int32)(unsafe.Add(a, uint32(oe)))
	aeD = Fn4148(m, bz, aeC+Gn)
	a = m.M
	if aeD == od {
		of = od
		goto dp
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(Gq))) = Gr
	aeE = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	*(*int32)(unsafe.Add(a, uint32(oc+12))) = aeE
	Gs = *(*int32)(unsafe.Add(a, uint32(oe)))
	Gt = Gs + 1
	*(*int32)(unsafe.Add(a, uint32(oe))) = Gt
	if Gt == 0 {
		of = od
		goto dp
	}
	hi = Gr + Gs*44
	*(*int32)(unsafe.Add(a, uint32(hi))) = 72
	*(*int32)(unsafe.Add(a, uint32(hi+4))) = ab<<2 | Gn
	as3 = *(*int64)(unsafe.Add(a, uint32(Go)))
	*(*int64)(unsafe.Add(a, uint32(hi+8))) = as3
	as4 = *(*int64)(unsafe.Add(a, uint32(Go)+8))
	*(*int64)(unsafe.Add(a, uint32(hi+16))) = as4
	of = 0
dp:
	m.G0 = bz + 16
	if of != -1 {
		goto an
	}
	c = Gm
	goto a
dn:
	Fn2323(m, Gi)
	a = m.M
	ab = Gj
	goto o
dm:
	ob = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Gg = *(*int32)(unsafe.Add(a, uint32(ob)))
	if Gg <= 1073741823 {
		goto k6
	}
	ab = hh
	goto o
k4:
	aez = Fn1790(m, Gb)
	a = m.M
	hh = aez
	goto dm
k6:
	Gh = Gg + -1
	*(*int32)(unsafe.Add(a, uint32(ob))) = Gh
	if Gh != 0 {
		ab = hh
		goto o
	}
	Gi = ob
	Gj = hh
	goto dn
kU:
	ae7 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = ae7
	ae8 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2324)) = ae8
	ae9 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = ae9
	afa = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = afa
	afb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	afc = *(*int32)(unsafe.Add(a, uint32(afb+732)))
	ata = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ata
	atb = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = atb
	or = -1
	GW = b + 1784
	GX = 0
	afd = m.G0
	dE = afd - 16
	m.G0 = dE
	dF = Fn4260(m, l0, he)
	a = m.M
	if dF == GX {
		os = or
		goto dq
	}
	GY = Fn4234(m, afc, dF)
	a = m.M
	GZ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < GZ {
		goto dr
	}
	G1 = GZ + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = G1
	if G1 != 0 {
		goto dr
	}
	Fn2323(m, dF)
	a = m.M
dr:
	if GY < 0 {
		os = or
		goto dq
	}
	afe = Fn4261(m, l0)
	a = m.M
	atc = *(*int64)(unsafe.Add(a, uint32(GW)+8))
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = atc
	atd = *(*int64)(unsafe.Add(a, uint32(GW)))
	*(*int64)(unsafe.Add(a, uint32(dE))) = atd
	G2 = -1
	aff = Fn5004(m, afe, 72, GY<<2|GX, dE)
	a = m.M
	if aff == G2 {
		goto k7
	}
	G3 = 0
k8:
	os = G3
dq:
	m.G0 = dE + 16
	if os == -1 {
		c = or
		goto a
	}
	goto an
kN:
	og = Gu + 48
	oh = Gv + -1
k9:
	aeF = *(*int32)(unsafe.Add(a, uint32(og)))
	Gw = aeF + -3
	Gx = base.B2i32(uint32(Gw) < 9) & int32(base.Ui32(int32(423))>>(uint(Gw&65535)%32))
	if Gx != 0 {
		goto la
	}
	if oh != 0 {
		og = og + 32
		oh = oh + -1
		goto k9
	}
la:
	Gy = Gx
	goto kO
kQ:
	if oi == 0 {
		goto lb
	}
	if dD&64 != 0 {
		goto lc
	}
	GA = 28
ld:
	aeL = int32(*(*uint16)(unsafe.Add(a, uint32(bA+GA))))
	cx = aeL
	goto v
kP:
	if oi == 0 {
		goto le
	}
	if dD&64 != 0 {
		goto lf
	}
	Gz = 28
lg:
	aeI = int32(*(*uint8)(unsafe.Add(a, uint32(bA+Gz))))
	cx = aeI
	goto v
le:
	aeJ = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	aeK = int32(*(*uint8)(unsafe.Add(a, uint32(aeJ))))
	cx = aeK
	goto v
lf:
	Gz = 20
	goto lg
lb:
	aeM = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	aeN = int32(*(*uint16)(unsafe.Add(a, uint32(aeM))))
	cx = aeN
	goto v
lc:
	GA = 20
	goto ld
kR:
	aeP = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	aeQ = *(*int32)(unsafe.Add(a, uint32(aeP)))
	cx = aeQ
	goto v
kS:
	GB = 20
	goto kT
dj:
	Fn2323(m, GL)
	a = m.M
	ac = GM
	goto n
di:
	on = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	GJ = *(*int32)(unsafe.Add(a, uint32(on)))
	if GJ <= 1073741823 {
		goto lh
	}
	ac = hj
	goto n
kV:
	ae1 = Fn1790(m, GE)
	a = m.M
	hj = ae1
	goto di
lh:
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(on))) = GK
	if GK != 0 {
		ac = hj
		goto n
	}
	GL = on
	GM = hj
	goto dj
k7:
	G3 = G2
	goto k8
ao:
	afW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	oz = *(*int32)(unsafe.Add(a, uint32(afW+28)))
	afX = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	afY = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	afZ = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	af0 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = af0
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = afZ
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = afY
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = afX
	atq = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = atq
	atr = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = atr
	hn = -1
	Hy = 0
	Hz = b + 1688
	af1 = m.G0
	HA = 16
	bE = af1 - HA
	m.G0 = bE
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 429496729644
	HB = oz + 8
	ats = *(*int64)(unsafe.Add(a, uint32(HB)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = ats
	oA = oz + HA
	af2 = *(*int32)(unsafe.Add(a, uint32(oA)))
	af3 = Fn4148(m, bE, af2+1)
	a = m.M
	if af3 == hn {
		oB = hn
		goto ds
	}
	HC = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(HB))) = HC
	af4 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int32)(unsafe.Add(a, uint32(oz+12))) = af4
	HD = *(*int32)(unsafe.Add(a, uint32(oA)))
	HE = HD + 1
	*(*int32)(unsafe.Add(a, uint32(oA))) = HE
	if HE == 0 {
		oB = hn
		goto ds
	}
	ho = HC + HD*44
	*(*int32)(unsafe.Add(a, uint32(ho))) = 29
	*(*int32)(unsafe.Add(a, uint32(ho+4))) = Hy
	att = *(*int64)(unsafe.Add(a, uint32(Hz)))
	*(*int64)(unsafe.Add(a, uint32(ho+8))) = att
	atu = *(*int64)(unsafe.Add(a, uint32(Hz)+8))
	*(*int64)(unsafe.Add(a, uint32(ho+16))) = atu
	oB = 0
ds:
	m.G0 = bE + 16
	if oB == -1 {
		goto li
	}
	HF = Hy
lj:
	c = HF
	goto a
kz:
	if ot == 0 {
		goto lk
	}
	if dG&64 != 0 {
		goto ll
	}
	G6 = 28
lm:
	afk = int32(*(*uint8)(unsafe.Add(a, uint32(bD+G6))))
	dH = afk
	goto T
kA:
	if ot == 0 {
		goto ln
	}
	if dG&64 != 0 {
		goto lo
	}
	G5 = 28
lp:
	afh = int32(*(*uint16)(unsafe.Add(a, uint32(bD+G5))))
	dH = afh
	goto T
ln:
	afi = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	afj = int32(*(*uint16)(unsafe.Add(a, uint32(afi))))
	dH = afj
	goto T
lo:
	G5 = 20
	goto lp
lk:
	afl = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	afm = int32(*(*uint8)(unsafe.Add(a, uint32(afl))))
	dH = afm
	goto T
ll:
	G6 = 20
	goto lm
kB:
	afn = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	G8 = afn
	goto kE
kC:
	G7 = 20
	goto kD
kF:
	Hh = -1
	goto kG
kH:
	Hj = Hi
	goto kI
kM:
	afQ = *(*int32)(unsafe.Add(a, uint32(Hm)))
	*(*int32)(unsafe.Add(a, uint32(b)+2296)) = afQ
	afR = *(*int32)(unsafe.Add(a, uint32(Hn)))
	*(*int32)(unsafe.Add(a, uint32(b)+2300)) = afR
	afS = *(*int32)(unsafe.Add(a, uint32(Hk)))
	*(*int32)(unsafe.Add(a, uint32(b)+2288)) = afS
	afT = *(*int32)(unsafe.Add(a, uint32(Hl)))
	*(*int32)(unsafe.Add(a, uint32(b)+2292)) = afT
	Hv = *(*int32)(unsafe.Add(a, uint32(ox+4)))
	afU = *(*int32)(unsafe.Add(a, uint32(ox)))
	ato = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ato
	atp = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = atp
	if Hv != 0 {
		goto lq
	}
	Hw = afU
lr:
	afV = Fn4173(m, l0, b+1704, Hw, 2)
	a = m.M
	if afV == -1 {
		c = -1
		goto a
	}
	Hx = Ho + -1
	if Hx != 0 {
		ow = ow + 4
		Ho = Hx
		goto kJ
	}
	goto ao
kK:
	Hu = -1
	goto kL
lq:
	Hw = Hv
	goto lr
li:
	HF = hn
	goto lj
e2:
	agn = *(*int32)(unsafe.Add(a, uint32(oC)))
	if agn != 22 {
		goto ls
	}
	ago = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	oJ = *(*int32)(unsafe.Add(a, uint32(ago+28)))
	atF = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = atF
	atG = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = atG
	ht = -1
	HX = 0
	HY = b + 2056
	agp = m.G0
	HZ = 16
	bH = agp - HZ
	m.G0 = bH
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = 429496729644
	H0 = oJ + 8
	atH = *(*int64)(unsafe.Add(a, uint32(H0)))
	*(*int64)(unsafe.Add(a, uint32(bH))) = atH
	oK = oJ + HZ
	agq = *(*int32)(unsafe.Add(a, uint32(oK)))
	agr = Fn4148(m, bH, agq+1)
	a = m.M
	if agr == ht {
		oL = ht
		goto dt
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(H0))) = H1
	ags = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	*(*int32)(unsafe.Add(a, uint32(oJ+12))) = ags
	H2 = *(*int32)(unsafe.Add(a, uint32(oK)))
	H3 = H2 + 1
	*(*int32)(unsafe.Add(a, uint32(oK))) = H3
	if H3 == 0 {
		oL = ht
		goto dt
	}
	hu = H1 + H2*44
	*(*int32)(unsafe.Add(a, uint32(hu))) = 25
	*(*int32)(unsafe.Add(a, uint32(hu+4))) = HX
	atI = *(*int64)(unsafe.Add(a, uint32(HY)))
	*(*int64)(unsafe.Add(a, uint32(hu+8))) = atI
	atJ = *(*int64)(unsafe.Add(a, uint32(HY)+8))
	*(*int64)(unsafe.Add(a, uint32(hu+16))) = atJ
	oL = 0
dt:
	m.G0 = bH + 16
	if oL == -1 {
		goto lt
	}
	H4 = HX
lu:
	c = H4
	goto a
e3:
	HW = hr
	goto e4
ls:
	H5 = -1
	agt = Fn4150(m, l0, oC)
	a = m.M
	if agt == H5 {
		c = H5
		goto a
	}
	agu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	oM = *(*int32)(unsafe.Add(a, uint32(agu+28)))
	H6 = 0
	atK = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = atK
	atL = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = atL
	hv = -1
	H7 = b + 2072
	agv = m.G0
	H8 = 16
	bI = agv - H8
	m.G0 = bI
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 429496729644
	H9 = oM + 8
	atM = *(*int64)(unsafe.Add(a, uint32(H9)))
	*(*int64)(unsafe.Add(a, uint32(bI))) = atM
	oN = oM + H8
	agw = *(*int32)(unsafe.Add(a, uint32(oN)))
	agx = Fn4148(m, bI, agw+1)
	a = m.M
	if agx == hv {
		oO = hv
		goto du
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(H9))) = Ia
	agy = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(oM+12))) = agy
	Ib = *(*int32)(unsafe.Add(a, uint32(oN)))
	Ic = Ib + 1
	*(*int32)(unsafe.Add(a, uint32(oN))) = Ic
	if Ic == 0 {
		oO = hv
		goto du
	}
	hw = Ia + Ib*44
	*(*int32)(unsafe.Add(a, uint32(hw))) = 29
	*(*int32)(unsafe.Add(a, uint32(hw+4))) = H6
	atN = *(*int64)(unsafe.Add(a, uint32(H7)))
	*(*int64)(unsafe.Add(a, uint32(hw+8))) = atN
	atO = *(*int64)(unsafe.Add(a, uint32(H7)+8))
	*(*int64)(unsafe.Add(a, uint32(hw+16))) = atO
	oO = 0
du:
	m.G0 = bI + 16
	if oO == -1 {
		goto lv
	}
	Id = H6
lw:
	c = Id
	goto a
lt:
	H4 = ht
	goto lu
lv:
	Id = hv
	goto lw
e0:
	if oS == 0 {
		goto lx
	}
	if !(2 < uint32(oT)) {
		*(*int32)(unsafe.Add(a, uint32(oS))) = ad
		cz = dM
		goto q
	}
lx:
	atY = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = atY
	atZ = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = atZ
	at0 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = at0
	at1 = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = at1
	agK = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	Fn4244(m, l0, oT, agK)
	a = m.M
	Ik = -1
	agL = Fn4206(m, l0, hz, l+32, dM)
	a = m.M
	if agL == Ik {
		cz = Ik
		goto q
	}
	Il = -1
	agM = Fn4192(m, l0, hz, dM, oS)
	a = m.M
	if agM == Il {
		cz = Il
		goto q
	}
	at2 = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = at2
	at3 = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = at3
	Im = -1
	agN = *(*int32)(unsafe.Add(a, uint32(l)+32))
	agO = *(*int32)(unsafe.Add(a, uint32(l)+36))
	agP = *(*int32)(unsafe.Add(a, uint32(l)+56))
	agQ = *(*int32)(unsafe.Add(a, uint32(l)+60))
	agR = Fn4242(m, l0, l+16, agN, agO, agP, agQ)
	a = m.M
	if agR == Im {
		goto ly
	}
	In = 0
lz:
	cz = In
	goto q
ly:
	In = Im
	goto lz
e1:
	Ir = -1
	agY = Fn4206(m, l0, b+2320, oU, 0)
	a = m.M
	if agY == Ir {
		c = Ir
		goto a
	}
	agZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	oX = *(*int32)(unsafe.Add(a, uint32(agZ+28)))
	ag0 = *(*int32)(unsafe.Add(a, uint32(oU+24)))
	at6 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = at6
	at7 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = at7
	hB = -1
	Is = b + 2152
	ag1 = m.G0
	It = 16
	bK = ag1 - It
	m.G0 = bK
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 429496729644
	Iu = oX + 8
	at8 = *(*int64)(unsafe.Add(a, uint32(Iu)))
	*(*int64)(unsafe.Add(a, uint32(bK))) = at8
	oY = oX + It
	ag2 = *(*int32)(unsafe.Add(a, uint32(oY)))
	ag3 = Fn4148(m, bK, ag2+1)
	a = m.M
	if ag3 == hB {
		oZ = hB
		goto dv
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(Iu))) = Iv
	ag4 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(oX+12))) = ag4
	Iw = *(*int32)(unsafe.Add(a, uint32(oY)))
	Ix = Iw + 1
	*(*int32)(unsafe.Add(a, uint32(oY))) = Ix
	if Ix == 0 {
		oZ = hB
		goto dv
	}
	hC = Iv + Iw*44
	*(*int32)(unsafe.Add(a, uint32(hC))) = 257
	*(*int32)(unsafe.Add(a, uint32(hC+4))) = ag0
	at9 = *(*int64)(unsafe.Add(a, uint32(Is)))
	*(*int64)(unsafe.Add(a, uint32(hC+8))) = at9
	aua = *(*int64)(unsafe.Add(a, uint32(Is)+8))
	*(*int64)(unsafe.Add(a, uint32(hC+16))) = aua
	oZ = 0
dv:
	m.G0 = bK + 16
	if oZ == -1 {
		goto lA
	}
	Iy = 0
lB:
	c = Iy
	goto a
lA:
	Iy = hB
	goto lB
eY:
	if o4 == 0 {
		goto lC
	}
	if !(2 < uint32(o5)) {
		*(*int32)(unsafe.Add(a, uint32(o4))) = ae
		cA = dO
		goto p
	}
lC:
	auk = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = auk
	aul = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = aul
	aum = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = aum
	aun = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = aun
	ahg = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	Fn4244(m, l0, o5, ahg)
	a = m.M
	IF = -1
	ahh = Fn4206(m, l0, hE, n+32, dO)
	a = m.M
	if ahh == IF {
		cA = IF
		goto p
	}
	IG = -1
	ahi = Fn4192(m, l0, hE, dO, o4)
	a = m.M
	if ahi == IG {
		cA = IG
		goto p
	}
	auo = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = auo
	aup = *(*int64)(unsafe.Add(a, uint32(n)+48))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aup
	IH = -1
	ahj = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ahk = *(*int32)(unsafe.Add(a, uint32(n)+36))
	ahl = *(*int32)(unsafe.Add(a, uint32(n)+56))
	ahm = *(*int32)(unsafe.Add(a, uint32(n)+60))
	ahn = Fn4242(m, l0, n+16, ahj, ahk, ahl, ahm)
	a = m.M
	if ahn == IH {
		goto lD
	}
	II = 0
lE:
	cA = II
	goto p
lD:
	II = IH
	goto lE
eZ:
	ahu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	o8 = *(*int32)(unsafe.Add(a, uint32(ahu+28)))
	ahv = *(*int32)(unsafe.Add(a, uint32(IJ+4)))
	aus = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aus
	aut = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aut
	hG = -1
	IN = b + 2200
	ahw = m.G0
	IO = 16
	bM = ahw - IO
	m.G0 = bM
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 429496729644
	IP = o8 + 8
	auu = *(*int64)(unsafe.Add(a, uint32(IP)))
	*(*int64)(unsafe.Add(a, uint32(bM))) = auu
	o9 = o8 + IO
	ahx = *(*int32)(unsafe.Add(a, uint32(o9)))
	ahy = Fn4148(m, bM, ahx+1)
	a = m.M
	if ahy == hG {
		pa = hG
		goto dw
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(IP))) = IQ
	ahz = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	*(*int32)(unsafe.Add(a, uint32(o8+12))) = ahz
	IR = *(*int32)(unsafe.Add(a, uint32(o9)))
	IS = IR + 1
	*(*int32)(unsafe.Add(a, uint32(o9))) = IS
	if IS == 0 {
		pa = hG
		goto dw
	}
	hH = IQ + IR*44
	*(*int32)(unsafe.Add(a, uint32(hH))) = 257
	*(*int32)(unsafe.Add(a, uint32(hH+4))) = ahv
	auv = *(*int64)(unsafe.Add(a, uint32(IN)))
	*(*int64)(unsafe.Add(a, uint32(hH+8))) = auv
	auw = *(*int64)(unsafe.Add(a, uint32(IN)+8))
	*(*int64)(unsafe.Add(a, uint32(hH+16))) = auw
	pa = 0
dw:
	m.G0 = bM + 16
	if pa == -1 {
		goto lF
	}
	IT = 0
lG:
	c = IT
	goto a
lF:
	IT = hG
	goto lG
eH:
	*(*int32)(unsafe.Add(a, uint32(Jj))) = pg + 1
	cC = Ji + pg<<5
	*(*int32)(unsafe.Add(a, uint32(cC+52))) = cB
	*(*int32)(unsafe.Add(a, uint32(cC+48))) = 2
	auG = *(*int64)(unsafe.Add(a, uint32(hN)))
	*(*int64)(unsafe.Add(a, uint32(cC+56))) = auG
	auH = *(*int64)(unsafe.Add(a, uint32(hN)+8))
	*(*int64)(unsafe.Add(a, uint32(cC+64))) = auH
	*(*int32)(unsafe.Add(a, uint32(cC+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(cC+72))) = dS
	Jk = 0
	goto eI
eJ:
	aiC = Fn4261(m, l0)
	a = m.M
	auZ = *(*int64)(unsafe.Add(a, uint32(JD)+8))
	*(*int64)(unsafe.Add(a, uint32(dU)+8)) = auZ
	au0 = *(*int64)(unsafe.Add(a, uint32(JD)))
	*(*int64)(unsafe.Add(a, uint32(dU))) = au0
	JF = -1
	aiD = Fn5004(m, aiC, 81, JE, dU)
	a = m.M
	if aiD == JF {
		goto lH
	}
	JG = 0
lI:
	JH = JG
	goto eK
lH:
	JG = JF
	goto lI
eW:
	KB = -1
	goto eX
eB:
	KW = ig
	goto eC
ez:
	aj3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	pV = *(*int32)(unsafe.Add(a, uint32(aj3+28)))
	avC = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = avC
	avD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = avD
	dW = -1
	KZ = b + 368
	aj4 = m.G0
	K0 = 16
	bY = aj4 - K0
	m.G0 = bY
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = 429496729644
	K1 = pV + 8
	avE = *(*int64)(unsafe.Add(a, uint32(K1)))
	*(*int64)(unsafe.Add(a, uint32(bY))) = avE
	pW = pV + K0
	aj5 = *(*int32)(unsafe.Add(a, uint32(pW)))
	aj6 = Fn4148(m, bY, aj5+1)
	a = m.M
	if aj6 == dW {
		pX = dW
		goto dx
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(K1))) = K2
	aj7 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	*(*int32)(unsafe.Add(a, uint32(pV+12))) = aj7
	K3 = *(*int32)(unsafe.Add(a, uint32(pW)))
	K4 = K3 + 1
	*(*int32)(unsafe.Add(a, uint32(pW))) = K4
	if K4 == 0 {
		pX = dW
		goto dx
	}
	ii = K2 + K3*44
	*(*int32)(unsafe.Add(a, uint32(ii))) = 81
	*(*int32)(unsafe.Add(a, uint32(ii+4))) = pU
	avF = *(*int64)(unsafe.Add(a, uint32(KZ)))
	*(*int64)(unsafe.Add(a, uint32(ii+8))) = avF
	avG = *(*int64)(unsafe.Add(a, uint32(KZ)+8))
	*(*int64)(unsafe.Add(a, uint32(ii+16))) = avG
	pX = 0
dx:
	m.G0 = bY + 16
	if pX == -1 {
		c = dW
		goto a
	}
	aj8 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	dX = Fn4236(m, aj8, 19619644, 1)
	a = m.M
	if dX != 0 {
		goto lJ
	}
	pY = -1
lK:
	if pY < 0 {
		c = dW
		goto a
	}
	akc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	pZ = *(*int32)(unsafe.Add(a, uint32(akc+28)))
	avH = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = avH
	avI = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = avI
	ij = -1
	K7 = b + 352
	akd = m.G0
	K8 = 16
	bZ = akd - K8
	m.G0 = bZ
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = 429496729644
	K9 = pZ + 8
	avJ = *(*int64)(unsafe.Add(a, uint32(K9)))
	*(*int64)(unsafe.Add(a, uint32(bZ))) = avJ
	p0 = pZ + K8
	ake = *(*int32)(unsafe.Add(a, uint32(p0)))
	akf = Fn4148(m, bZ, ake+1)
	a = m.M
	if akf == ij {
		p1 = ij
		goto dy
	}
	La = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(K9))) = La
	akg = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	*(*int32)(unsafe.Add(a, uint32(pZ+12))) = akg
	Lb = *(*int32)(unsafe.Add(a, uint32(p0)))
	Lc = Lb + 1
	*(*int32)(unsafe.Add(a, uint32(p0))) = Lc
	if Lc == 0 {
		p1 = ij
		goto dy
	}
	ik = La + Lb*44
	*(*int32)(unsafe.Add(a, uint32(ik))) = 81
	*(*int32)(unsafe.Add(a, uint32(ik+4))) = pY
	avK = *(*int64)(unsafe.Add(a, uint32(K7)))
	*(*int64)(unsafe.Add(a, uint32(ik+8))) = avK
	avL = *(*int64)(unsafe.Add(a, uint32(K7)+8))
	*(*int64)(unsafe.Add(a, uint32(ik+16))) = avL
	p1 = 0
dy:
	m.G0 = bZ + 16
	if p1 == -1 {
		c = ij
		goto a
	}
	Ld = 0
	Le = pT
	goto ar
ex:
	aj0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aj1 = *(*int32)(unsafe.Add(a, uint32(aj0+728)))
	aj2 = Fn4234(m, aj1, dV)
	a = m.M
	KX = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < KX {
		goto dz
	}
	KY = KX + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = KY
	if KY != 0 {
		goto dz
	}
	Fn2323(m, dV)
	a = m.M
dz:
	pU = aj2
	goto ey
lJ:
	aj9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aka = *(*int32)(unsafe.Add(a, uint32(aj9+728)))
	akb = Fn4234(m, aka, dX)
	a = m.M
	K5 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < K5 {
		goto dA
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = K6
	if K6 != 0 {
		goto dA
	}
	Fn2323(m, dX)
	a = m.M
dA:
	pY = akb
	goto lK
lL:
	b1 = 0
	goto as
ei:
	Lh = Fn4590(m, 19637168, p2)
	a = m.M
	if Lh != 0 {
		b0 = Lh
		goto ej
	}
	goto lL
en:
	akw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	akx = *(*int32)(unsafe.Add(a, uint32(akw+728)))
	aky = Fn4234(m, akx, dZ)
	a = m.M
	Lu = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < Lu {
		goto dB
	}
	Lv = Lu + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = Lv
	if Lv != 0 {
		goto dB
	}
	Fn2323(m, dZ)
	a = m.M
dB:
	p6 = aky
	goto eo
eq:
	akY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	qd = *(*int32)(unsafe.Add(a, uint32(akY+28)))
	avT = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = avT
	avU = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = avU
	LN = b + 288
	akZ = m.G0
	LO = 16
	b3 = akZ - LO
	m.G0 = b3
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 429496729644
	LP = qd + 8
	avV = *(*int64)(unsafe.Add(a, uint32(LP)))
	*(*int64)(unsafe.Add(a, uint32(b3))) = avV
	qe = -1
	qf = qd + LO
	ak0 = *(*int32)(unsafe.Add(a, uint32(qf)))
	ak1 = Fn4148(m, b3, ak0+1)
	a = m.M
	if ak1 == qe {
		qg = qe
		goto dC
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(LP))) = LQ
	ak2 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	*(*int32)(unsafe.Add(a, uint32(qd+12))) = ak2
	LR = *(*int32)(unsafe.Add(a, uint32(qf)))
	LS = LR + 1
	*(*int32)(unsafe.Add(a, uint32(qf))) = LS
	if LS == 0 {
		qg = qe
		goto dC
	}
	iq = LQ + LR*44
	*(*int32)(unsafe.Add(a, uint32(iq))) = 33
	*(*int32)(unsafe.Add(a, uint32(iq+4))) = 0
	avW = *(*int64)(unsafe.Add(a, uint32(LN)))
	*(*int64)(unsafe.Add(a, uint32(iq+8))) = avW
	avX = *(*int64)(unsafe.Add(a, uint32(LN)+8))
	*(*int64)(unsafe.Add(a, uint32(iq+16))) = avX
	qg = 0
dC:
	m.G0 = b3 + 16
	if -1 < qg {
		goto lM
	}
	ak3 = Fn4477(m)
	a = m.M
	ak4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if ak4 != 1 {
		ak = 0
		goto dD
	}
	ak5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ir = *(*int32)(unsafe.Add(a, uint32(ak5+28)))
	LT = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < LT {
		ak = ir
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ir))) = LT + 1
	ak = ir
dD:
	qh = l0 + 48
	ak6 = *(*int32)(unsafe.Add(a, uint32(qh)))
	Fn4239(m, ak6)
	a = m.M
	LU = l0 + 52
	LV = *(*int32)(unsafe.Add(a, uint32(LU)))
	ak7 = *(*int32)(unsafe.Add(a, uint32(LV+8)))
	qi = ak7 + -1
	if qi < 0 {
		goto lN
	}
	ak8 = *(*int32)(unsafe.Add(a, uint32(LV+12)))
	ak9 = *(*int32)(unsafe.Add(a, uint32(ak8+qi<<2)))
	ala = Fn928(m, ak9, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qh))) = ala
	alb = *(*int32)(unsafe.Add(a, uint32(LU)))
	alc = Fn515(m, alb, qi)
	a = m.M
	if -1 < alc {
		goto lO
	}
	Fn4471(m, 16867495, 0)
	a = m.M
lO:
	if ak == 0 {
		goto U
	}
	ald = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ale = *(*int32)(unsafe.Add(a, uint32(ald+28)))
	alf = Fn5008(m, ale, ak)
	a = m.M
	if -1 < alf {
		goto dE
	}
	Fn4471(m, 16912141, 0)
	a = m.M
dE:
	LX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < LX {
		goto U
	}
	LY = LX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = LY
	if LY != 0 {
		goto U
	}
	Fn2323(m, ak)
	a = m.M
U:
	Fn4456(m, ak3)
	a = m.M
	B = -1
	goto g
er:
	LK = 0
	*(*int32)(unsafe.Add(a, uint32(qb))) = LK
	if aj == LK {
		goto y
	}
	goto aw
lM:
	LZ = 0
	d0 = Fn4274(m, l0, LZ)
	a = m.M
	alg = Fn4477(m)
	a = m.M
	alh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if alh != 1 {
		al = LZ
		goto dF
	}
	ali = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	is = *(*int32)(unsafe.Add(a, uint32(ali+28)))
	L0 = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < L0 {
		al = is
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = L0 + 1
	al = is
dF:
	qj = l0 + 48
	alj = *(*int32)(unsafe.Add(a, uint32(qj)))
	Fn4239(m, alj)
	a = m.M
	Ma = l0 + 52
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)))
	alk = *(*int32)(unsafe.Add(a, uint32(Mb+8)))
	qk = alk + -1
	if qk < 0 {
		goto lP
	}
	all = *(*int32)(unsafe.Add(a, uint32(Mb+12)))
	alm = *(*int32)(unsafe.Add(a, uint32(all+qk<<2)))
	aln = Fn928(m, alm, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qj))) = aln
	alo = *(*int32)(unsafe.Add(a, uint32(Ma)))
	alp = Fn515(m, alo, qk)
	a = m.M
	if -1 < alp {
		goto lQ
	}
	Fn4471(m, 16867495, 0)
	a = m.M
lQ:
	if al == 0 {
		goto V
	}
	alq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	alr = *(*int32)(unsafe.Add(a, uint32(alq+28)))
	als = Fn5008(m, alr, al)
	a = m.M
	if -1 < als {
		goto dG
	}
	Fn4471(m, 16912141, 0)
	a = m.M
dG:
	Md = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Md {
		goto V
	}
	Me = Md + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Me
	if Me != 0 {
		goto V
	}
	Fn2323(m, al)
	a = m.M
V:
	Fn4456(m, alg)
	a = m.M
	if d0 != 0 {
		goto lR
	}
	B = -1
	goto g
lN:
	LW = 0
	*(*int32)(unsafe.Add(a, uint32(qh))) = LW
	if ak == LW {
		goto U
	}
	goto dE
lP:
	Mc = 0
	*(*int32)(unsafe.Add(a, uint32(qj))) = Mc
	if al == Mc {
		goto V
	}
	goto dG
lR:
	avY = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = avY
	avZ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = avZ
	alt = Fn4190(m, l0, b+272, d0, 1)
	a = m.M
	Mf = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Mf {
		goto dH
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = Mg
	if Mg != 0 {
		goto dH
	}
	Fn2323(m, d0)
	a = m.M
dH:
	Mh = -1
	if alt == Mh {
		B = Mh
		goto g
	}
	alu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ql = *(*int32)(unsafe.Add(a, uint32(alu+28)))
	av0 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av0
	av1 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av1
	it = -1
	Mi = b + 256
	alv = m.G0
	Mj = 16
	b4 = alv - Mj
	m.G0 = b4
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = 429496729644
	Mk = ql + 8
	av2 = *(*int64)(unsafe.Add(a, uint32(Mk)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = av2
	qm = ql + Mj
	alw = *(*int32)(unsafe.Add(a, uint32(qm)))
	alx = Fn4148(m, b4, alw+1)
	a = m.M
	if alx == it {
		qn = it
		goto dI
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(Mk))) = Ml
	aly = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	*(*int32)(unsafe.Add(a, uint32(ql+12))) = aly
	Mm = *(*int32)(unsafe.Add(a, uint32(qm)))
	Mn = Mm + 1
	*(*int32)(unsafe.Add(a, uint32(qm))) = Mn
	if Mn == 0 {
		qn = it
		goto dI
	}
	iu = Ml + Mm*44
	*(*int32)(unsafe.Add(a, uint32(iu))) = 49
	*(*int32)(unsafe.Add(a, uint32(iu+4))) = 3
	av3 = *(*int64)(unsafe.Add(a, uint32(Mi)))
	*(*int64)(unsafe.Add(a, uint32(iu+8))) = av3
	av4 = *(*int64)(unsafe.Add(a, uint32(Mi)+8))
	*(*int64)(unsafe.Add(a, uint32(iu+16))) = av4
	qn = 0
dI:
	m.G0 = b4 + 16
	if qn == -1 {
		B = it
		goto g
	}
	alz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	qo = *(*int32)(unsafe.Add(a, uint32(alz+28)))
	av5 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av5
	av6 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av6
	iv = -1
	Mo = b + 240
	alA = m.G0
	Mp = 16
	b5 = alA - Mp
	m.G0 = b5
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = 429496729644
	Mq = qo + 8
	av7 = *(*int64)(unsafe.Add(a, uint32(Mq)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = av7
	qp = qo + Mp
	alB = *(*int32)(unsafe.Add(a, uint32(qp)))
	alC = Fn4148(m, b5, alB+1)
	a = m.M
	if alC == iv {
		qq = iv
		goto dJ
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(Mq))) = Mr
	alD = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	*(*int32)(unsafe.Add(a, uint32(qo+12))) = alD
	Ms = *(*int32)(unsafe.Add(a, uint32(qp)))
	Mt = Ms + 1
	*(*int32)(unsafe.Add(a, uint32(qp))) = Mt
	if Mt == 0 {
		qq = iv
		goto dJ
	}
	iw = Mr + Ms*44
	*(*int32)(unsafe.Add(a, uint32(iw))) = 51
	*(*int32)(unsafe.Add(a, uint32(iw+4))) = 11
	av8 = *(*int64)(unsafe.Add(a, uint32(Mo)))
	*(*int64)(unsafe.Add(a, uint32(iw+8))) = av8
	av9 = *(*int64)(unsafe.Add(a, uint32(Mo)+8))
	*(*int64)(unsafe.Add(a, uint32(iw+16))) = av9
	qq = 0
dJ:
	m.G0 = b5 + 16
	if qq == -1 {
		goto lS
	}
	Mu = 0
lT:
	B = Mu
	goto g
lS:
	Mu = iv
	goto lT
dK:
	awm = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = awm
	awn = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = awn
	MY = -1
	amf = Fn4173(m, l0, b+176, Le, 2)
	a = m.M
	if amf == MY {
		goto lU
	}
	MZ = 0
lV:
	c = MZ
	goto a
eu:
	MC = 0
	d1 = Fn4274(m, l0, MC)
	a = m.M
	alR = Fn4477(m)
	a = m.M
	alS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if alS != 1 {
		an = MC
		goto dL
	}
	alT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	iy = *(*int32)(unsafe.Add(a, uint32(alT+28)))
	MD = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < MD {
		an = iy
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = MD + 1
	an = iy
dL:
	qu = l0 + 48
	alU = *(*int32)(unsafe.Add(a, uint32(qu)))
	Fn4239(m, alU)
	a = m.M
	ME = l0 + 52
	MF = *(*int32)(unsafe.Add(a, uint32(ME)))
	alV = *(*int32)(unsafe.Add(a, uint32(MF+8)))
	qv = alV + -1
	if qv < 0 {
		goto lW
	}
	alW = *(*int32)(unsafe.Add(a, uint32(MF+12)))
	alX = *(*int32)(unsafe.Add(a, uint32(alW+qv<<2)))
	alY = Fn928(m, alX, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qu))) = alY
	alZ = *(*int32)(unsafe.Add(a, uint32(ME)))
	al0 = Fn515(m, alZ, qv)
	a = m.M
	if -1 < al0 {
		goto lX
	}
	Fn4471(m, 16867495, 0)
	a = m.M
lX:
	if an == 0 {
		goto W
	}
	al1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	al2 = *(*int32)(unsafe.Add(a, uint32(al1+28)))
	al3 = Fn5008(m, al2, an)
	a = m.M
	if -1 < al3 {
		goto dM
	}
	Fn4471(m, 16912141, 0)
	a = m.M
dM:
	MH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < MH {
		goto W
	}
	MI = MH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = MI
	if MI != 0 {
		goto W
	}
	Fn2323(m, an)
	a = m.M
W:
	Fn4456(m, alR)
	a = m.M
	if d1 == 0 {
		c = qr
		goto a
	}
	awa = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = awa
	awb = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = awb
	al4 = Fn4190(m, l0, b+224, d1, 0)
	a = m.M
	MJ = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < MJ {
		goto dN
	}
	MK = MJ + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = MK
	if MK != 0 {
		goto dN
	}
	Fn2323(m, d1)
	a = m.M
dN:
	ML = -1
	if al4 == ML {
		c = ML
		goto a
	}
	al5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	qw = *(*int32)(unsafe.Add(a, uint32(al5+28)))
	awc = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = awc
	awd = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = awd
	iz = -1
	MM = b + 208
	al6 = m.G0
	MN = 16
	b6 = al6 - MN
	m.G0 = b6
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = 429496729644
	MO = qw + 8
	awe = *(*int64)(unsafe.Add(a, uint32(MO)))
	*(*int64)(unsafe.Add(a, uint32(b6))) = awe
	qx = qw + MN
	al7 = *(*int32)(unsafe.Add(a, uint32(qx)))
	al8 = Fn4148(m, b6, al7+1)
	a = m.M
	if al8 == iz {
		qy = iz
		goto dO
	}
	MP = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(MO))) = MP
	al9 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	*(*int32)(unsafe.Add(a, uint32(qw+12))) = al9
	MQ = *(*int32)(unsafe.Add(a, uint32(qx)))
	MR = MQ + 1
	*(*int32)(unsafe.Add(a, uint32(qx))) = MR
	if MR == 0 {
		qy = iz
		goto dO
	}
	iA = MP + MQ*44
	*(*int32)(unsafe.Add(a, uint32(iA))) = 31
	*(*int32)(unsafe.Add(a, uint32(iA+4))) = 0
	awf = *(*int64)(unsafe.Add(a, uint32(MM)))
	*(*int64)(unsafe.Add(a, uint32(iA+8))) = awf
	awg = *(*int64)(unsafe.Add(a, uint32(MM)+8))
	*(*int64)(unsafe.Add(a, uint32(iA+16))) = awg
	qy = 0
dO:
	m.G0 = b6 + 16
	if qy == -1 {
		c = iz
		goto a
	}
	ama = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	qz = *(*int32)(unsafe.Add(a, uint32(ama+28)))
	awh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = awh
	awi = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = awi
	iB = -1
	MS = b + 192
	amb = m.G0
	MT = 16
	b7 = amb - MT
	m.G0 = b7
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = 429496729644
	MU = qz + 8
	awj = *(*int64)(unsafe.Add(a, uint32(MU)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = awj
	qA = qz + MT
	amc = *(*int32)(unsafe.Add(a, uint32(qA)))
	amd = Fn4148(m, b7, amc+1)
	a = m.M
	if amd == iB {
		qB = iB
		goto dP
	}
	MV = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(MU))) = MV
	ame = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	*(*int32)(unsafe.Add(a, uint32(qz+12))) = ame
	MW = *(*int32)(unsafe.Add(a, uint32(qA)))
	MX = MW + 1
	*(*int32)(unsafe.Add(a, uint32(qA))) = MX
	if MX == 0 {
		qB = iB
		goto dP
	}
	iC = MV + MW*44
	*(*int32)(unsafe.Add(a, uint32(iC))) = 50
	*(*int32)(unsafe.Add(a, uint32(iC+4))) = 0
	awk = *(*int64)(unsafe.Add(a, uint32(MS)))
	*(*int64)(unsafe.Add(a, uint32(iC+8))) = awk
	awl = *(*int64)(unsafe.Add(a, uint32(MS)+8))
	*(*int64)(unsafe.Add(a, uint32(iC+16))) = awl
	qB = 0
dP:
	m.G0 = b7 + 16
	if qB == -1 {
		c = iB
		goto a
	}
	goto dK
et:
	MB = -1
	if B != MB {
		goto dK
	}
	c = MB
	goto a
ev:
	My = 0
	*(*int32)(unsafe.Add(a, uint32(qs))) = My
	if am == My {
		goto z
	}
	goto ay
lW:
	MG = 0
	*(*int32)(unsafe.Add(a, uint32(qu))) = MG
	if an == MG {
		goto W
	}
	goto dM
lU:
	MZ = MY
	goto lV
eg:
	M3 = 0
	*(*int32)(unsafe.Add(a, uint32(qC))) = M3
	if ao == M3 {
		goto x
	}
	goto X
	goto X
}
func Fn4186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var hk, b, aC, cH, ad, h, E, cI, cJ, cK, br, cL, hl, hm, cM, cN int32
	var cO, cP, bs, hn, ho, bt, g, hp, hq, hr, aD, hs, aE, aF, ht, cQ int32
	var bu, cR, hu, hv, cS, hw, hx, bv, cT, hy, cU, aG, cV, cW, hz, cX int32
	var F, cY, bw, hA, hB, cZ, hC, c0, c1, aH, bx, ae, aI, hD, aJ, hE int32
	var i, c2, c3, c4, aK, by, c5, c6, c7, hF, hG, af, c8, hH, hI, c9 int32
	var da, db, dc, hJ, hK, bz, aL, dd, hL, de, hM, df, G, dg, aM, dh int32
	var di, U, hN, bA, aN, dj, hO, dk, H, dl, bB, hP, hQ, dm, hR, dn int32
	var do, aO, bC, dp, hS, V, dq, hT, hU, W, hV, d, dr, hW, hX, hY int32
	var hZ, h0, ds, h1, h2, dt, h3, h4, bD, h5, bE, du, dv, bF, h6, bG int32
	var h7, bH, dw, h8, dx, I, dy, bI, bJ, h9, ia, dz, ib, dA, dB, aP int32
	var bK, dC, ag, dD, ic, dE, ah, id, ie, dF, dG, dH, ai, ig, ih, ii int32
	var bL, dI, dJ, aQ, ij, bM, dK, dL, aj, ik, dM, aR, il, j, dN, ak int32
	var dO, im, dP, in, dQ, dR, io, dS, ip, iq, dT, ir, is, it, dU, iu int32
	var dV, iv, iw, k, dW, ix, aS, iy, bN, dX, dY, al, iz, dZ, aT, iA int32
	var l, d0, am, d1, iB, d2, iC, d3, d4, iD, d5, iE, iF, d6, iG, iH int32
	var iI, d7, iJ, d8, iK, iL, n, d9, iM, bO, X, iN, ea, aU, iO, o int32
	var eb, an, ec, iP, ed, iQ, ee, ef, iR, eg, iS, iT, eh, iU, iV, iW int32
	var ei, iX, ej, iY, iZ, p, aV, i0, bP, ek, el, ao, i1, em, aW, i2 int32
	var q, en, ap, eo, i3, ep, i4, eq, er, i5, es, i6, i7, et, i8, i9 int32
	var ja, eu, jb, ev, jc, jd, r, ew, je, bQ, Y, jf, ex, aX, jg, s int32
	var ey, aq, ez, jh, eA, ji, eB, eC, jj, eD, jk, jl, eE, jm, jn, jo int32
	var eF, jp, eG, jq, jr, t, eH, aY, js, u, eI, ar, eJ, jt, eK, ju int32
	var eL, eM, jv, eN, jw, jx, eO, jy, jz, jA, eP, jB, eQ, jC, jD, v int32
	var jE, bR, jF, eR, jG, eS, J, eT, bS, bT, jH, jI, eU, jJ, eV, eW int32
	var aZ, bU, jK, bV, eX, eY, a0, eZ, jL, K, bW, bX, e0, jM, e1, e2 int32
	var jN, e3, a1, e4, e5, jO, e6, a2, jP, c, jQ, jR, jS, jT, jU, e7 int32
	var jV, jW, e8, jX, jY, e9, bY, jZ, j0, bZ, j1, a3, j2, fa, j3, as int32
	var j4, fb, j5, fc, j6, fd, fe, j7, ff, at, au, j8, av, j9, ka, kb int32
	var fg, fh, fi, fj, fk, a4, kc, kd, fl, ke, aw, kf, a5, kg, w, fm int32
	var a6, fn, kh, fo, ki, b0, fp, fq, b1, fr, kj, kk, fs, kl, ft, km int32
	var a7, kn, ax, fu, fv, b2, ko, Z, fw, kp, fx, b3, kq, kr, fy, ks int32
	var kt, e, fz, ku, b4, fA, b5, fB, kv, kw, b6, kx, fC, ky, kz, fD int32
	var kA, kB, kC, fE, kD, fF, kE, kF, kG, kH, fG, kI, kJ, kK, fH, kL int32
	var fI, x, kM, fJ, kN, fK, ay, kO, kP, kQ, a8, fL, y, b7, kR, fM int32
	var fN, kS, b8, kT, kU, kV, kW, kX, kY, kZ, k0, fO, fP, fQ, k1, k2 int32
	var k3, k4, b9, fR, fS, k5, k6, k7, a9, fT, z, ca, k8, fU, fV, k9 int32
	var cb, la, lb, lc, ld, le, lf, lg, lh, fW, fX, fY, L, fZ, li, cc int32
	var f0, lj, f1, N, f2, cd, ce, lk, ll, f3, lm, f4, f5, ba, cf, ln int32
	var cg, az, f6, lo, f7, O, f8, ch, lp, lq, f9, lr, ga, gb, bb, ci int32
	var gc, aA, ls, lt, lu, bc, gd, A, cj, lv, ge, gf, lw, ck, lx, ly int32
	var lz, lA, lB, lC, lD, lE, gg, gh, gi, lF, gj, gk, gl, lG, aa, bd int32
	var gm, gn, lH, gp, P, gq, cl, lI, lJ, gr, lK, gs, gt, be, cm, lL int32
	var cn, aB, gu, lM, gv, Q, gw, co, lN, lO, gx, lP, gy, gz, bf, cp int32
	var bg, gA, lQ, gB, R, gC, cq, lR, lS, gD, lT, gE, gF, bh, cr, lU int32
	var cs, bi, gG, lV, gH, S, gI, ct, lW, lX, gJ, lY, gK, gL, bj, cu int32
	var gM, cv, gN, cw, bk, lZ, l3, l4, gO, l5, l6, cx, bl, cy, gP, l7 int32
	var T, gQ, cz, l8, l9, gR, ma, gS, gT, bm, cA, gU, mb, mc, md, me int32
	var bn, gV, B, cB, mf, gW, gX, mg, cC, mh, mi, mj, mk, ml, mm, mn int32
	var mo, gY, gZ, g0, bo, mp, mq, mr, bp, g1, C, cD, ms, g2, g3, mt int32
	var cE, mu, mv, mw, mx, my, mz, mA, mB, g4, g5, g6, mC, mD, mE, bq int32
	var g7, D, cF, mF, g8, g9, mG, cG, mH, mI, mJ, mK, mL, mM, mN, mO int32
	var ha, hb, hc, f int32
	var mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4 int64
	var ab, hd, m5, he, m6, hf, m7, m8, m9, na, nb, nc, nd, ne, nf, ng int64
	var nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw int64
	var nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM int64
	var nN, nO, nP, nQ, nR, nS, nT, nU, nV, ac, hg, nW, hh, nX, hi, nY int64
	var hj, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od int64
	var oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot int64
	var ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ int64
	var oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU int64
	_, _, _, _ = ko, kw, kz, kH
	hk = m.G0
	b = hk - 480
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	cH = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	E = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if E == 0 {
		goto aJ
	}
	cI = E + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if cJ < 1 {
		cP = cJ
		goto J
	}
	cK = 0
	br = cI
aK:
	cL = -1
	hl = *(*int32)(unsafe.Add(a, uint32(br)))
	hm = Fn4150(m, l0, hl)
	a = m.M
	if hm == cL {
		f = cL
		goto a
	}
	cM = cK + 1
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if cN <= cM {
		cP = cN
		goto J
	}
	cK = cM
	br = br + 4
	goto aK
a:
	m.G0 = b + 480
	return f
x:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bt
	hp = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = hr
	aD = 0
	if aC == aD {
		aE = aD
		goto aL
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = base.B2i32(0 < hs)
aL:
	aF = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if aF == 0 {
		ae = aD
		goto K
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ht < 1 {
		ae = aD
		goto K
	}
	cQ = 0
	bu = aF + 8
aM:
	cR = -1
	hu = *(*int32)(unsafe.Add(a, uint32(bu)))
	hv = Fn4150(m, l0, hu)
	a = m.M
	if hv == cR {
		f = cR
		goto a
	}
	cS = cQ + 1
	hw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cS < hw {
		cQ = cS
		bu = bu + 4
		goto aM
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bv = *(*int32)(unsafe.Add(a, uint32(hx+28)))
	cT = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cT != 0 {
		goto aN
	}
	cU = 0
aO:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mQ
	aG = -1
	cV = 1
	cW = b + 384
	hz = m.G0
	cX = 16
	F = hz - cX
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 429496729644
	cY = bv + 8
	mR = *(*int64)(unsafe.Add(a, uint32(cY)))
	*(*int64)(unsafe.Add(a, uint32(F))) = mR
	bw = bv + cX
	hA = *(*int32)(unsafe.Add(a, uint32(bw)))
	hB = Fn4148(m, F, hA+cV)
	a = m.M
	if hB == aG {
		bx = aG
		goto L
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	hC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(bv+12))) = hC
	c0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = c1
	if c1 == 0 {
		bx = aG
		goto L
	}
	aH = cZ + c0*44
	*(*int32)(unsafe.Add(a, uint32(aH))) = 49
	*(*int32)(unsafe.Add(a, uint32(aH+4))) = cU
	mS = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(aH+8))) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(cW)+8))
	*(*int64)(unsafe.Add(a, uint32(aH+16))) = mT
	bx = 0
L:
	m.G0 = F + 16
	if bx == -1 {
		f = aG
		goto a
	}
	ae = cV
K:
	aI = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aI == 0 {
		aM = ae
		goto aP
	}
	hD = *(*int32)(unsafe.Add(a, uint32(h+16)))
	mU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mV
	aJ = b + 368
	hE = m.G0
	i = hE - 32
	m.G0 = i
	c2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1 <= c2 {
		goto aQ
	}
	G = 0
k:
	m.G0 = i + 32
	if G == -1 {
		f = -1
		goto a
	}
	if G < 1 {
		goto aR
	}
	dg = ae | 2
aS:
	aM = dg
aP:
	dh = 0
	if aE == dh {
		ag = dh
		goto y
	}
	di = 1
	U = int32(uint32(aM)>>(uint(di)%32)) + aM&di
	if U != 2 {
		goto aT
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bA = *(*int32)(unsafe.Add(a, uint32(hN+28)))
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = m1
	aN = -1
	dj = b + 352
	hO = m.G0
	dk = 16
	H = hO - dk
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 429496729644
	dl = bA + 8
	m2 = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(H))) = m2
	bB = bA + dk
	hP = *(*int32)(unsafe.Add(a, uint32(bB)))
	hQ = Fn4148(m, H, hP+1)
	a = m.M
	if hQ == aN {
		bC = aN
		goto M
	}
	dm = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	hR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(bA+12))) = hR
	dn = *(*int32)(unsafe.Add(a, uint32(bB)))
	do = dn + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = do
	if do == 0 {
		bC = aN
		goto M
	}
	aO = dm + dn*44
	*(*int32)(unsafe.Add(a, uint32(aO))) = 116
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = 2
	m3 = *(*int64)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(aO+8))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(dj)+8))
	*(*int64)(unsafe.Add(a, uint32(aO+16))) = m4
	bC = 0
M:
	m.G0 = H + 16
	if bC == -1 {
		f = aN
		goto a
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cH
	dp = b + 336
	hS = m.G0
	V = hS - 48
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = dp
	dq = V + 12
	Fn3245(m, dq)
	a = m.M
	hT = Fn3325(m, dq, 16979632, dp)
	a = m.M
	if -1 < hT {
		goto aU
	}
	Fn3249(m, V+12)
	a = m.M
	W = 0
aV:
	m.G0 = V + 48
	if W != 0 {
		goto aW
	}
	f = -1
	goto a
J:
	bs = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if cP != 0 {
		goto aX
	}
	bt = bs
	g = bs
	goto x
aJ:
	cO = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bt = cO
	g = cO
	goto x
aX:
	hn = *(*int32)(unsafe.Add(a, uint32(cI)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn+20)))
	bt = bs
	g = ho
	goto x
aN:
	hy = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = hy
	goto aO
aQ:
	c3 = 0
	c4 = c2
	aK = 8
	by = c3
	c5 = c3
aY:
	c6 = *(*int32)(unsafe.Add(a, uint32(hD+aK)))
	if c6 == 0 {
		bz = c4
		aL = by
		goto aZ
	}
	c7 = -1
	hF = *(*int32)(unsafe.Add(a, uint32(aI+aK)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	af = Fn4260(m, l0, hG)
	a = m.M
	if af == 0 {
		G = c7
		goto k
	}
	c8 = Fn4235(m, l0, af)
	a = m.M
	if 0 <= c8 {
		goto a0
	}
	c9 = 1
a1:
	da = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < da {
		goto N
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = db
	if db != 0 {
		goto N
	}
	Fn2323(m, af)
	a = m.M
N:
	if c9 != 0 {
		G = c7
		goto k
	}
	dc = -1
	hJ = Fn4150(m, l0, c6)
	a = m.M
	if hJ == dc {
		G = dc
		goto k
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aI)))
	bz = hK
	aL = by + 1
aZ:
	dd = c5 + 1
	if dd < bz {
		c4 = bz
		aK = aK + 4
		by = aL
		c5 = dd
		goto aY
	}
	if aL != 0 {
		goto a2
	}
	G = 0
	goto k
a0:
	hH = Fn4261(m, l0)
	a = m.M
	mW = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = mX
	hI = Fn5004(m, hH, 81, c8, i+16)
	a = m.M
	c9 = base.B2i32(hI == -1)
	goto a1
a2:
	hL = Fn4261(m, l0)
	a = m.M
	mY = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(i))) = mZ
	de = -1
	hM = Fn5004(m, hL, 45, aL, i)
	a = m.M
	if hM == de {
		goto a3
	}
	df = 1
a4:
	G = df
	goto k
a3:
	df = de
	goto a4
aR:
	dg = ae
	goto aS
O:
	mC = Fn4477(m)
	a = m.M
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if mD != 1 {
		D = 0
		goto P
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bq = *(*int32)(unsafe.Add(a, uint32(mE+28)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g7 {
		D = bq
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = g7 + 1
	D = bq
P:
	cF = l0 + 48
	mF = *(*int32)(unsafe.Add(a, uint32(cF)))
	Fn4239(m, mF)
	a = m.M
	g8 = l0 + 52
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	mG = *(*int32)(unsafe.Add(a, uint32(g9+8)))
	cG = mG + -1
	if cG < 0 {
		goto a5
	}
	mH = *(*int32)(unsafe.Add(a, uint32(g9+12)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH+cG<<2)))
	mJ = Fn928(m, mI, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF))) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(g8)))
	mL = Fn515(m, mK, cG)
	a = m.M
	if -1 < mL {
		goto a6
	}
	Fn4471(m, 16867495, 0)
	a = m.M
a6:
	if D == 0 {
		goto m
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM+28)))
	mO = Fn5008(m, mN, D)
	a = m.M
	if -1 < mO {
		goto z
	}
	Fn4471(m, 16912141, 0)
	a = m.M
z:
	hb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hb {
		goto m
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hc
	if hc != 0 {
		goto m
	}
	Fn2323(m, D)
	a = m.M
m:
	Fn4456(m, mC)
	a = m.M
	f = -1
	goto a
n:
	mp = Fn4477(m)
	a = m.M
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if mq != 1 {
		C = 0
		goto Q
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bp = *(*int32)(unsafe.Add(a, uint32(mr+28)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g1 {
		C = bp
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = g1 + 1
	C = bp
Q:
	cD = l0 + 48
	ms = *(*int32)(unsafe.Add(a, uint32(cD)))
	Fn4239(m, ms)
	a = m.M
	g2 = l0 + 52
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	mt = *(*int32)(unsafe.Add(a, uint32(g3+8)))
	cE = mt + -1
	if cE < 0 {
		goto a7
	}
	mu = *(*int32)(unsafe.Add(a, uint32(g3+12)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu+cE<<2)))
	mw = Fn928(m, mv, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD))) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(g2)))
	my = Fn515(m, mx, cE)
	a = m.M
	if -1 < my {
		goto a8
	}
	Fn4471(m, 16867495, 0)
	a = m.M
a8:
	if C == 0 {
		goto o
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz+28)))
	mB = Fn5008(m, mA, C)
	a = m.M
	if -1 < mB {
		goto R
	}
	Fn4471(m, 16912141, 0)
	a = m.M
R:
	g5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g5 {
		goto o
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g6
	if g6 != 0 {
		goto o
	}
	Fn2323(m, C)
	a = m.M
o:
	Fn4456(m, mp)
	a = m.M
	f = bo
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 0
	dD = -1
	ic = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dE = b + 400
	ah = Fn1809(m, h)
	a = m.M
	if ah != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dH = -1
ba:
	if dH == -1 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+400))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ai+52))))
	if ig&4 == 0 {
		goto bb
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	nd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ne
	ii = Fn4180(m, l0, b+304, h, ih)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+400))
	dI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dI {
		goto S
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = dJ
	if dJ != 0 {
		goto S
	}
	Fn2323(m, bL)
	a = m.M
S:
	if ii == -1 {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		goto T
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ij < 1 {
		goto T
	}
	bM = aQ + 8
	dK = 0
bc:
	dL = *(*int32)(unsafe.Add(a, uint32(bM)))
	aj = *(*int32)(unsafe.Add(a, uint32(dL+4)))
	ik = *(*int32)(unsafe.Add(a, uint32(dL)))
	nf = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ng
	dM = b + 416
	aR = b + 288
	il = m.G0
	j = il - 32
	m.G0 = j
	if aj == 0 {
		goto U
	}
	dN = -1
	ak = Fn4260(m, l0, ik)
	a = m.M
	if ak == 0 {
		k = dN
		goto b
	}
	dO = Fn4235(m, l0, ak)
	a = m.M
	if dO < 0 {
		k = dN
		goto b
	}
	im = Fn4261(m, l0)
	a = m.M
	nh = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ni
	dP = -1
	in = Fn5004(m, im, 81, dO, j+16)
	a = m.M
	if in == dP {
		k = dP
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dQ {
		goto V
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dR
	if dR != 0 {
		goto V
	}
	Fn2323(m, ak)
	a = m.M
V:
	io = Fn4264(m, l0)
	a = m.M
	if io&16777216 == 0 {
		goto bd
	}
	dS = -1
	ip = Fn4194(m, l0, aj)
	a = m.M
	if ip != dS {
		goto B
	}
	k = dS
b:
	m.G0 = j + 32
	if k == -1 {
		goto c
	}
	dW = dK + 1
	ix = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dW < ix {
		bM = bM + 4
		dK = dW
		goto bc
	}
T:
	aS = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aS == 0 {
		goto W
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aS)))
	if iy < 1 {
		goto W
	}
	bN = aS + 8
	dX = 0
be:
	dY = *(*int32)(unsafe.Add(a, uint32(bN)))
	al = *(*int32)(unsafe.Add(a, uint32(dY+4)))
	iz = *(*int32)(unsafe.Add(a, uint32(dY)))
	nl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nm
	dZ = b + 416
	aT = b + 272
	iA = m.G0
	l = iA - 32
	m.G0 = l
	if al == 0 {
		goto X
	}
	d0 = -1
	am = Fn4260(m, l0, iz)
	a = m.M
	if am == 0 {
		n = d0
		goto d
	}
	d1 = Fn4235(m, l0, am)
	a = m.M
	if d1 < 0 {
		n = d0
		goto d
	}
	iB = Fn4261(m, l0)
	a = m.M
	nn = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = no
	d2 = -1
	iC = Fn5004(m, iB, 81, d1, l+16)
	a = m.M
	if iC == d2 {
		n = d2
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d3 {
		goto Y
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d4
	if d4 != 0 {
		goto Y
	}
	Fn2323(m, am)
	a = m.M
Y:
	iD = Fn4264(m, l0)
	a = m.M
	if iD&16777216 == 0 {
		goto bf
	}
	d5 = -1
	iE = Fn4194(m, l0, al)
	a = m.M
	if iE != d5 {
		goto C
	}
	n = d5
d:
	m.G0 = l + 32
	if n == -1 {
		goto c
	}
	d9 = dX + 1
	iM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if d9 < iM {
		bN = bN + 4
		dX = d9
		goto be
	}
W:
	bO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bO == 0 {
		goto Z
	}
	X = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if X == 0 {
		goto Z
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bO)))
	nr = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ns
	ea = b + 416
	aU = b + 256
	iO = m.G0
	o = iO - 32
	m.G0 = o
	if X == 0 {
		goto aa
	}
	eb = -1
	an = Fn4260(m, l0, iN)
	a = m.M
	if an == 0 {
		p = eb
		goto e
	}
	ec = Fn4235(m, l0, an)
	a = m.M
	if ec < 0 {
		p = eb
		goto e
	}
	iP = Fn4261(m, l0)
	a = m.M
	nt = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = nu
	ed = -1
	iQ = Fn5004(m, iP, 81, ec, o+16)
	a = m.M
	if iQ == ed {
		p = ed
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ee {
		goto ab
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ef
	if ef != 0 {
		goto ab
	}
	Fn2323(m, an)
	a = m.M
ab:
	iR = Fn4264(m, l0)
	a = m.M
	if iR&16777216 == 0 {
		goto bg
	}
	eg = -1
	iS = Fn4194(m, l0, X)
	a = m.M
	if iS != eg {
		goto D
	}
	p = eg
e:
	m.G0 = o + 32
	if p == -1 {
		goto c
	}
Z:
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto ac
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if i0 < 1 {
		goto ac
	}
	bP = aV + 8
	ek = 0
bh:
	el = *(*int32)(unsafe.Add(a, uint32(bP)))
	ao = *(*int32)(unsafe.Add(a, uint32(el+4)))
	i1 = *(*int32)(unsafe.Add(a, uint32(el)))
	nx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ny
	em = b + 416
	aW = b + 240
	i2 = m.G0
	q = i2 - 32
	m.G0 = q
	if ao == 0 {
		goto ad
	}
	en = -1
	ap = Fn4260(m, l0, i1)
	a = m.M
	if ap == 0 {
		r = en
		goto f
	}
	eo = Fn4235(m, l0, ap)
	a = m.M
	if eo < 0 {
		r = en
		goto f
	}
	i3 = Fn4261(m, l0)
	a = m.M
	nz = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = nA
	ep = -1
	i4 = Fn5004(m, i3, 81, eo, q+16)
	a = m.M
	if i4 == ep {
		r = ep
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eq {
		goto ae
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = er
	if er != 0 {
		goto ae
	}
	Fn2323(m, ap)
	a = m.M
ae:
	i5 = Fn4264(m, l0)
	a = m.M
	if i5&16777216 == 0 {
		goto bi
	}
	es = -1
	i6 = Fn4194(m, l0, ao)
	a = m.M
	if i6 != es {
		goto E
	}
	r = es
f:
	m.G0 = q + 32
	if r == -1 {
		goto c
	}
	ew = ek + 1
	je = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ew < je {
		bP = bP + 4
		ek = ew
		goto bh
	}
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if bQ == 0 {
		goto af
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	if Y == 0 {
		goto af
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bQ)))
	nD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nE
	ex = b + 416
	aX = b + 224
	jg = m.G0
	s = jg - 32
	m.G0 = s
	if Y == 0 {
		goto ag
	}
	ey = -1
	aq = Fn4260(m, l0, jf)
	a = m.M
	if aq == 0 {
		t = ey
		goto g
	}
	ez = Fn4235(m, l0, aq)
	a = m.M
	if ez < 0 {
		t = ey
		goto g
	}
	jh = Fn4261(m, l0)
	a = m.M
	nF = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = nG
	eA = -1
	ji = Fn5004(m, jh, 81, ez, s+16)
	a = m.M
	if ji == eA {
		t = eA
		goto g
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eB {
		goto ah
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC
	if eC != 0 {
		goto ah
	}
	Fn2323(m, aq)
	a = m.M
ah:
	jj = Fn4264(m, l0)
	a = m.M
	if jj&16777216 == 0 {
		goto bj
	}
	eD = -1
	jk = Fn4194(m, l0, Y)
	a = m.M
	if jk != eD {
		goto F
	}
	t = eD
g:
	m.G0 = s + 32
	if t == -1 {
		goto c
	}
af:
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nK
	eH = b + 416
	aY = b + 208
	js = m.G0
	u = js - 32
	m.G0 = u
	if ad == 0 {
		goto ai
	}
	eI = -1
	ar = Fn4260(m, l0, 19720280)
	a = m.M
	if ar == 0 {
		v = eI
		goto h
	}
	eJ = Fn4235(m, l0, ar)
	a = m.M
	if eJ < 0 {
		v = eI
		goto h
	}
	jt = Fn4261(m, l0)
	a = m.M
	nL = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = nM
	eK = -1
	ju = Fn5004(m, jt, 81, eJ, u+16)
	a = m.M
	if ju == eK {
		v = eK
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eL {
		goto aj
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eM
	if eM != 0 {
		goto aj
	}
	Fn2323(m, ar)
	a = m.M
aj:
	jv = Fn4264(m, l0)
	a = m.M
	if jv&16777216 == 0 {
		goto bk
	}
	eN = -1
	jw = Fn4194(m, l0, ad)
	a = m.M
	if jw != eN {
		goto G
	}
	v = eN
h:
	m.G0 = u + 32
	if v == -1 {
		goto c
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bR = *(*int32)(unsafe.Add(a, uint32(jE+28)))
	nP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nQ
	jF = *(*int32)(unsafe.Add(a, uint32(b)+416))
	eR = b + 192
	jG = m.G0
	eS = 16
	J = jG - eS
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 429496729644
	eT = bR + 8
	nR = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(J))) = nR
	bS = -1
	bT = bR + eS
	jH = *(*int32)(unsafe.Add(a, uint32(bT)))
	jI = Fn4148(m, J, jH+1)
	a = m.M
	if jI == bS {
		bU = bS
		goto ak
	}
	eU = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	jJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(bR+12))) = jJ
	eV = *(*int32)(unsafe.Add(a, uint32(bT)))
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = eW
	if eW == 0 {
		bU = bS
		goto ak
	}
	aZ = eU + eV*44
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 45
	*(*int32)(unsafe.Add(a, uint32(aZ+4))) = jF
	nS = *(*int64)(unsafe.Add(a, uint32(eR)))
	*(*int64)(unsafe.Add(a, uint32(aZ+8))) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(eR)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ+16))) = nT
	bU = 0
ak:
	m.G0 = J + 16
	if bU < 0 {
		goto c
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nV
	jK = Fn4181(m, l0, b+176)
	a = m.M
	if jK != -1 {
		a0 = 16
		goto p
	}
A:
	if aE == 0 {
		f = dD
		goto a
	}
	bo = dD
	goto n
aW:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = U
	hV = m.G0
	d = hV - 80
	m.G0 = d
	dr = -1
	hW = Fn4237(m, l0, W, 6, aC, g, 0, b+416)
	a = m.M
	if hW == dr {
		bE = dr
		goto al
	}
	hX = Fn4233(m, l0)
	a = m.M
	if hX < 0 {
		goto q
	}
	hY = Fn4266(m, l0)
	a = m.M
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY+52))))
	if hZ&3 == 0 {
		goto bl
	}
	h0 = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = g
	hd = -1
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = hd
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hd
	m5 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = m5
	ds = 0
	h1 = Fn5004(m, h0, 32, ds, d+48)
	a = m.M
	if h1 < ds {
		goto q
	}
	h2 = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = g
	he = -1
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = he
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = he
	m6 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = m6
	dt = 0
	h3 = Fn5004(m, h2, 29, dt, d+32)
	a = m.M
	if h3 < dt {
		goto q
	}
bl:
	h4 = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = g
	hf = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hf
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hf
	m7 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = m7
	bD = 0
	h5 = Fn5004(m, h4, 128, bD, d+16)
	a = m.M
	if h5 < bD {
		goto q
	}
	bE = bD
al:
	m.G0 = d + 80
	du = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < du {
		goto am
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dv
	if dv != 0 {
		goto am
	}
	Fn2323(m, W)
	a = m.M
am:
	bF = -1
	if bE == bF {
		f = bF
		goto a
	}
	h6 = Fn4187(m, l0, aC)
	a = m.M
	if h6 < 0 {
		bo = bF
		goto n
	}
	if U == 0 {
		ag = U
		goto y
	}
	bG = 0
bm:
	h7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bH = *(*int32)(unsafe.Add(a, uint32(h7+28)))
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = m9
	dw = b + 320
	h8 = m.G0
	dx = 16
	I = h8 - dx
	m.G0 = I
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 429496729644
	dy = bH + 8
	na = *(*int64)(unsafe.Add(a, uint32(dy)))
	*(*int64)(unsafe.Add(a, uint32(I))) = na
	bI = -1
	bJ = bH + dx
	h9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ia = Fn4148(m, I, h9+1)
	a = m.M
	if ia == bI {
		bK = bI
		goto an
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	ib = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(bH+12))) = ib
	dA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dB = dA + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dB
	if dB == 0 {
		bK = bI
		goto an
	}
	aP = dz + dA*44
	*(*int32)(unsafe.Add(a, uint32(aP))) = 83
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = bG
	nb = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(aP+8))) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(dw)+8))
	*(*int64)(unsafe.Add(a, uint32(aP+16))) = nc
	bK = 0
an:
	m.G0 = I + 16
	if bK <= -1 {
		goto O
	}
	dC = bG + 1
	if U != dC {
		bG = dC
		goto bm
	}
	ag = U
	goto y
aU:
	hU = Fn3264(m, V+12)
	a = m.M
	W = hU
	goto aV
q:
	Fn4241(m, l0)
	a = m.M
	bE = -1
	goto al
a9:
	id = *(*int32)(unsafe.Add(a, uint32(ic+12)))
	ie = Fn1954(m, id, ah, dE)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		goto ao
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG
	if dG != 0 {
		goto ao
	}
	Fn2323(m, ah)
	a = m.M
ao:
	dH = ie
	goto ba
c:
	mc = Fn4477(m)
	a = m.M
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if md != 1 {
		B = 0
		goto ap
	}
	me = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bn = *(*int32)(unsafe.Add(a, uint32(me+28)))
	gV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gV {
		B = bn
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gV + 1
	B = bn
ap:
	cB = l0 + 48
	mf = *(*int32)(unsafe.Add(a, uint32(cB)))
	Fn4239(m, mf)
	a = m.M
	gW = l0 + 52
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	mg = *(*int32)(unsafe.Add(a, uint32(gX+8)))
	cC = mg + -1
	if cC < 0 {
		goto bn
	}
	mh = *(*int32)(unsafe.Add(a, uint32(gX+12)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh+cC<<2)))
	mj = Fn928(m, mi, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB))) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(gW)))
	ml = Fn515(m, mk, cC)
	a = m.M
	if -1 < ml {
		goto bo
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bo:
	if B == 0 {
		goto r
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm+28)))
	mo = Fn5008(m, mn, B)
	a = m.M
	if -1 < mo {
		goto aq
	}
	Fn4471(m, 16912141, 0)
	a = m.M
aq:
	gZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gZ {
		goto r
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g0
	if g0 != 0 {
		goto r
	}
	Fn2323(m, B)
	a = m.M
r:
	Fn4456(m, mc)
	a = m.M
	goto A
p:
	eZ = 4
	jL = *(*int32)(unsafe.Add(a, uint32(l1+eZ)))
	K = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	bW = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	bX = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(bW+eZ)))
	if e0 == bX {
		e1 = bX
		goto bp
	}
	jM = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = jM
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if e2 == 0 {
		e3 = bX
		goto bq
	}
	jN = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = jN
bq:
	if l2 != 0 {
		goto br
	}
	a1 = 2
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = e3
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	if e5 == e4 {
		e6 = e4
		goto bt
	}
	jO = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = jO
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = e6
	a2 = -1
	jP = m.G0
	c = jP - 80
	m.G0 = c
	jQ = Fn4237(m, l0, jL, a1, l1, g, 0, b+416)
	a = m.M
	if jQ == a2 {
		a3 = a2
		goto H
	}
	jR = Fn4233(m, l0)
	a = m.M
	if jR < 0 {
		goto s
	}
	jS = Fn4266(m, l0)
	a = m.M
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS+52))))
	if jT&3 == 0 {
		goto bu
	}
	jU = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	hg = -1
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hg
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hg
	nW = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = nW
	e7 = 0
	jV = Fn5004(m, jU, 32, e7, c+48)
	a = m.M
	if jV < e7 {
		goto s
	}
	jW = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	hh = -1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = hh
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hh
	nX = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = nX
	e8 = 0
	jX = Fn5004(m, jW, 29, e8, c+32)
	a = m.M
	if jX < e8 {
		goto s
	}
bu:
	jY = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	if a1 != 0 {
		goto bv
	}
	e9 = 0
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e9
	hi = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hi
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hi
	nY = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = nY
	bY = 0
	jZ = Fn5004(m, jY, 128, bY, c+16)
	a = m.M
	if jZ < bY {
		goto s
	}
	if a1 != 0 {
		a3 = bY
		goto H
	}
	j0 = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bZ
	hj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hj
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hj
	nZ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = nZ
	j1 = Fn5004(m, j0, 256, bZ, c)
	a = m.M
	if -1 < j1 {
		a3 = bZ
		goto H
	}
s:
	Fn4241(m, l0)
	a = m.M
	a3 = -1
H:
	m.G0 = c + 80
	if a3 == -1 {
		L = a2
		goto l
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fa = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(fa+61))))
	if j3&1 != 0 {
		goto bx
	}
	a4 = 0
by:
	kc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc+28)))
	fl = kd + 20
	ke = *(*int32)(unsafe.Add(a, uint32(fl)))
	aw = ke + 1
	*(*int32)(unsafe.Add(a, uint32(fl))) = aw
	if aw == -1 {
		goto i
	}
	kf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a5 = *(*int32)(unsafe.Add(a, uint32(kf+28)))
	kg = m.G0
	w = kg - 16
	m.G0 = w
	fm = a5 + 28
	a6 = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a6
	fn = a5 + 24
	kh = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(w))) = kh
	fo = -1
	ki = Fn4148(m, w, aw)
	a = m.M
	if ki == fo {
		fs = fo
		goto bz
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = b0
	fp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fp
	if fp <= a6 {
		goto bA
	}
	fq = a6
	b1 = b0 + a6<<2
bB:
	*(*int32)(unsafe.Add(a, uint32(b1))) = -111
	fr = fq + 1
	kj = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	if fr < kj {
		fq = fr
		b1 = b1 + 4
		goto bB
	}
bA:
	kk = *(*int32)(unsafe.Add(a, uint32(a5+16)))
	*(*int32)(unsafe.Add(a, uint32(b0+aw<<2))) = kk
	fs = 0
bz:
	m.G0 = w + 16
	if fs == -1 {
		goto i
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(fa+52))))
	ft = kl & 3
	if ft == 0 {
		goto bC
	}
	km = 0
	n0 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n0
	n1 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n1
	a7 = b + 160
	kn = m.G0
	ax = kn - 16
	m.G0 = ax
	fu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fv = fu + 36
	b2 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if b2 < 21 {
		goto bD
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = n3
	ko = Fn4243(m, l0, ax, 16813400, 0)
	a = m.M
	fw = -1
bE:
	m.G0 = ax + 16
	if fw == -1 {
		goto i
	}
bC:
	if K == 0 {
		goto ar
	}
	kp = *(*int32)(unsafe.Add(a, uint32(K)))
	if kp <= a4 {
		goto ar
	}
	fx = a4
	b3 = a4<<2 + K + 8
bF:
	kq = *(*int32)(unsafe.Add(a, uint32(b3)))
	kr = Fn4179(m, l0, kq)
	a = m.M
	if kr == -1 {
		goto i
	}
	fy = fx + 1
	ks = *(*int32)(unsafe.Add(a, uint32(K)))
	if fy < ks {
		fx = fy
		b3 = b3 + 4
		goto bF
	}
ar:
	if ft == 0 {
		goto bG
	}
	kt = m.G0
	e = kt - 128
	m.G0 = e
	fz = -1
	ku = Fn4261(m, l0)
	a = m.M
	b4 = Fn5001(m, ku)
	a = m.M
	if b4 == fz {
		x = fz
		goto j
	}
	fA = Fn4261(m, l0)
	a = m.M
	b5 = 1
bH:
	Fn5006(m, e+84, fA, b5+-1)
	a = m.M
	fB = b5 + 1
	kv = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if kv != 32 {
		b5 = fB
		goto bH
	}
	kw = 0
	n6 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = n6
	n7 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = n7
	b6 = -1
	kx = Fn5005(m, fA, fB, 263, b4, e+64)
	a = m.M
	if kx == b6 {
		x = b6
		goto j
	}
	fC = Fn4235(m, l0, 19619644)
	a = m.M
	if fC < 0 {
		x = b6
		goto j
	}
	ky = Fn4261(m, l0)
	a = m.M
	kz = 0
	n8 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = n8
	n9 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = n9
	fD = -1
	kA = Fn5004(m, ky, 81, fC, e+48)
	a = m.M
	if kA == fD {
		x = fD
		goto j
	}
	kB = Fn4261(m, l0)
	a = m.M
	kC = 0
	oa = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = oa
	ob = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ob
	fE = -1
	kD = Fn5004(m, kB, 33, kC, e+32)
	a = m.M
	if kD == fE {
		x = fE
		goto j
	}
	fF = -1
	kE = Fn4261(m, l0)
	a = m.M
	kF = Fn5002(m, kE, b4)
	a = m.M
	if kF == fF {
		x = fF
		goto j
	}
	kG = Fn4261(m, l0)
	a = m.M
	kH = 0
	oc = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = oc
	od = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = od
	fG = -1
	kI = Fn5004(m, kG, 51, 3, e+16)
	a = m.M
	if kI == fG {
		x = fG
		goto j
	}
	kJ = Fn4261(m, l0)
	a = m.M
	kK = 0
	oe = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = oe
	of = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(e))) = of
	fH = -1
	kL = Fn5004(m, kJ, 104, 1, e)
	a = m.M
	if kL == fH {
		goto bI
	}
	fI = kK
bJ:
	x = fI
j:
	m.G0 = e + 128
	if x == -1 {
		goto i
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fJ = kM + 36
	kN = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = kN + -1
bG:
	fK = 1
	ay = Fn4274(m, l0, fK)
	a = m.M
	kO = Fn4477(m)
	a = m.M
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if kP != fK {
		y = 0
		goto as
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a8 = *(*int32)(unsafe.Add(a, uint32(kQ+28)))
	fL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fL {
		y = a8
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fL + 1
	y = a8
as:
	b7 = l0 + 48
	kR = *(*int32)(unsafe.Add(a, uint32(b7)))
	Fn4239(m, kR)
	a = m.M
	fM = l0 + 52
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	kS = *(*int32)(unsafe.Add(a, uint32(fN+8)))
	b8 = kS + -1
	if b8 < 0 {
		goto bK
	}
	kT = *(*int32)(unsafe.Add(a, uint32(fN+12)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT+b8<<2)))
	kV = Fn928(m, kU, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7))) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(fM)))
	kX = Fn515(m, kW, b8)
	a = m.M
	if -1 < kX {
		goto bL
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bL:
	if y == 0 {
		goto t
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY+28)))
	k0 = Fn5008(m, kZ, y)
	a = m.M
	if -1 < k0 {
		goto at
	}
	Fn4471(m, 16912141, 0)
	a = m.M
at:
	fP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fP {
		goto t
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fQ
	if fQ != 0 {
		goto t
	}
	Fn2323(m, y)
	a = m.M
t:
	Fn4456(m, kO)
	a = m.M
	if ay != 0 {
		goto bM
	}
	L = -1
l:
	if aE == 0 {
		goto bN
	}
	fZ = -1
	if L <= fZ {
		bo = fZ
		goto n
	}
	li = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cc = *(*int32)(unsafe.Add(a, uint32(li+28)))
	oi = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oj
	f0 = b + 128
	lj = m.G0
	f1 = 16
	N = lj - f1
	m.G0 = N
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 429496729644
	f2 = cc + 8
	ok = *(*int64)(unsafe.Add(a, uint32(f2)))
	*(*int64)(unsafe.Add(a, uint32(N))) = ok
	cd = -1
	ce = cc + f1
	lk = *(*int32)(unsafe.Add(a, uint32(ce)))
	ll = Fn4148(m, N, lk+1)
	a = m.M
	if ll == cd {
		cf = cd
		goto au
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	lm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(cc+12))) = lm
	f4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	f5 = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = f5
	if f5 == 0 {
		cf = cd
		goto au
	}
	ba = f3 + f4*44
	*(*int32)(unsafe.Add(a, uint32(ba))) = 116
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = 2
	ol = *(*int64)(unsafe.Add(a, uint32(f0)))
	*(*int64)(unsafe.Add(a, uint32(ba+8))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(f0)+8))
	*(*int64)(unsafe.Add(a, uint32(ba+16))) = om
	cf = 0
au:
	m.G0 = N + 16
	if cf <= -1 {
		goto O
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cg = *(*int32)(unsafe.Add(a, uint32(ln+28)))
	on = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oo
	az = -1
	f6 = b + 112
	lo = m.G0
	f7 = 16
	O = lo - f7
	m.G0 = O
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 429496729644
	f8 = cg + 8
	op = *(*int64)(unsafe.Add(a, uint32(f8)))
	*(*int64)(unsafe.Add(a, uint32(O))) = op
	ch = cg + f7
	lp = *(*int32)(unsafe.Add(a, uint32(ch)))
	lq = Fn4148(m, O, lp+1)
	a = m.M
	if lq == az {
		ci = az
		goto av
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = f9
	lr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(cg+12))) = lr
	ga = *(*int32)(unsafe.Add(a, uint32(ch)))
	gb = ga + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gb
	if gb == 0 {
		ci = az
		goto av
	}
	bb = f9 + ga*44
	*(*int32)(unsafe.Add(a, uint32(bb))) = 52
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = 4
	oq = *(*int64)(unsafe.Add(a, uint32(f6)))
	*(*int64)(unsafe.Add(a, uint32(bb+8))) = oq
	or = *(*int64)(unsafe.Add(a, uint32(f6)+8))
	*(*int64)(unsafe.Add(a, uint32(bb+16))) = or
	ci = 0
av:
	m.G0 = O + 16
	if ci <= -1 {
		bo = az
		goto n
	}
	gc = 0
	aA = Fn4274(m, l0, gc)
	a = m.M
	ls = Fn4477(m)
	a = m.M
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if lt != 1 {
		A = gc
		goto aw
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bc = *(*int32)(unsafe.Add(a, uint32(lu+28)))
	gd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gd {
		A = bc
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gd + 1
	A = bc
aw:
	cj = l0 + 48
	lv = *(*int32)(unsafe.Add(a, uint32(cj)))
	Fn4239(m, lv)
	a = m.M
	ge = l0 + 52
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	lw = *(*int32)(unsafe.Add(a, uint32(gf+8)))
	ck = lw + -1
	if ck < 0 {
		goto bO
	}
	lx = *(*int32)(unsafe.Add(a, uint32(gf+12)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx+ck<<2)))
	lz = Fn928(m, ly, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj))) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(ge)))
	lB = Fn515(m, lA, ck)
	a = m.M
	if -1 < lB {
		goto bP
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bP:
	if A == 0 {
		goto u
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC+28)))
	lE = Fn5008(m, lD, A)
	a = m.M
	if -1 < lE {
		goto ax
	}
	Fn4471(m, 16912141, 0)
	a = m.M
ax:
	gh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gh {
		goto u
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gi
	if gi != 0 {
		goto u
	}
	Fn2323(m, A)
	a = m.M
u:
	Fn4456(m, ls)
	a = m.M
	if aA == 0 {
		f = az
		goto a
	}
	os = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ot
	lF = Fn4190(m, l0, b+96, aA, 0)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gj {
		goto ay
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gk
	if gk != 0 {
		goto ay
	}
	Fn2323(m, aA)
	a = m.M
ay:
	gl = -1
	if lF == gl {
		f = gl
		goto a
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aa = *(*int32)(unsafe.Add(a, uint32(lG+28)))
	if ag < 1 {
		goto bQ
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ov
	bd = -1
	gm = 1
	gn = b + 48
	lH = m.G0
	gp = 16
	P = lH - gp
	m.G0 = P
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 429496729644
	gq = aa + 8
	ow = *(*int64)(unsafe.Add(a, uint32(gq)))
	*(*int64)(unsafe.Add(a, uint32(P))) = ow
	cl = aa + gp
	lI = *(*int32)(unsafe.Add(a, uint32(cl)))
	lJ = Fn4148(m, P, lI+gm)
	a = m.M
	if lJ == bd {
		cm = bd
		goto az
	}
	gr = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	lK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = lK
	gs = *(*int32)(unsafe.Add(a, uint32(cl)))
	gt = gs + 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gt
	if gt == 0 {
		cm = bd
		goto az
	}
	be = gr + gs*44
	*(*int32)(unsafe.Add(a, uint32(be))) = 116
	*(*int32)(unsafe.Add(a, uint32(be+4))) = ag + gm
	ox = *(*int64)(unsafe.Add(a, uint32(gn)))
	*(*int64)(unsafe.Add(a, uint32(be+8))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(gn)+8))
	*(*int64)(unsafe.Add(a, uint32(be+16))) = oy
	cm = 0
az:
	m.G0 = P + 16
	if cm == -1 {
		f = bd
		goto a
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cn = *(*int32)(unsafe.Add(a, uint32(lL+28)))
	oz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oA
	aB = -1
	gu = b + 32
	lM = m.G0
	gv = 16
	Q = lM - gv
	m.G0 = Q
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 429496729644
	gw = cn + 8
	oB = *(*int64)(unsafe.Add(a, uint32(gw)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = oB
	co = cn + gv
	lN = *(*int32)(unsafe.Add(a, uint32(co)))
	lO = Fn4148(m, Q, lN+1)
	a = m.M
	if lO == aB {
		cp = aB
		goto aA
	}
	gx = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gx
	lP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(cn+12))) = lP
	gy = *(*int32)(unsafe.Add(a, uint32(co)))
	gz = gy + 1
	*(*int32)(unsafe.Add(a, uint32(co))) = gz
	if gz == 0 {
		cp = aB
		goto aA
	}
	bf = gx + gy*44
	*(*int32)(unsafe.Add(a, uint32(bf))) = 50
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = ag + aB
	oC = *(*int64)(unsafe.Add(a, uint32(gu)))
	*(*int64)(unsafe.Add(a, uint32(bf+8))) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(gu)+8))
	*(*int64)(unsafe.Add(a, uint32(bf+16))) = oD
	cp = 0
aA:
	m.G0 = Q + 16
	if cp != -1 {
		goto I
	}
	f = aB
	goto a
bb:
	bV = 0
	eX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eX {
		a0 = bV
		goto p
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eY
	if eY != 0 {
		a0 = bV
		goto p
	}
	Fn2323(m, ai)
	a = m.M
	a0 = bV
	goto p
U:
	k = 0
	goto b
B:
	iw = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = iw + 1
	goto U
bd:
	iq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if iq != 25 {
		goto bR
	}
	dT = -1
	ir = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	is = Fn4150(m, l0, ir)
	a = m.M
	if is == dT {
		k = dT
		goto b
	}
	it = Fn4261(m, l0)
	a = m.M
	nj = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(j))) = nk
	dU = -1
	iu = Fn5004(m, it, 118, 1, j)
	a = m.M
	if iu != dU {
		goto B
	}
	k = dU
	goto b
bR:
	dV = -1
	iv = Fn4150(m, l0, aj)
	a = m.M
	if iv == dV {
		k = dV
		goto b
	}
	goto B
X:
	n = 0
	goto d
C:
	iL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = iL + 1
	goto X
bf:
	iF = *(*int32)(unsafe.Add(a, uint32(al)))
	if iF != 25 {
		goto bS
	}
	d6 = -1
	iG = *(*int32)(unsafe.Add(a, uint32(al+4)))
	iH = Fn4150(m, l0, iG)
	a = m.M
	if iH == d6 {
		n = d6
		goto d
	}
	iI = Fn4261(m, l0)
	a = m.M
	np = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(l))) = nq
	d7 = -1
	iJ = Fn5004(m, iI, 118, 1, l)
	a = m.M
	if iJ != d7 {
		goto C
	}
	n = d7
	goto d
bS:
	d8 = -1
	iK = Fn4150(m, l0, al)
	a = m.M
	if iK == d8 {
		n = d8
		goto d
	}
	goto C
aa:
	p = 0
	goto e
D:
	iZ = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = iZ + 1
	goto aa
bg:
	iT = *(*int32)(unsafe.Add(a, uint32(X)))
	if iT != 25 {
		goto bT
	}
	eh = -1
	iU = *(*int32)(unsafe.Add(a, uint32(X+4)))
	iV = Fn4150(m, l0, iU)
	a = m.M
	if iV == eh {
		p = eh
		goto e
	}
	iW = Fn4261(m, l0)
	a = m.M
	nv = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(o))) = nw
	ei = -1
	iX = Fn5004(m, iW, 118, 1, o)
	a = m.M
	if iX != ei {
		goto D
	}
	p = ei
	goto e
bT:
	ej = -1
	iY = Fn4150(m, l0, X)
	a = m.M
	if iY == ej {
		p = ej
		goto e
	}
	goto D
ad:
	r = 0
	goto f
E:
	jd = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = jd + 1
	goto ad
bi:
	i7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if i7 != 25 {
		goto bU
	}
	et = -1
	i8 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	i9 = Fn4150(m, l0, i8)
	a = m.M
	if i9 == et {
		r = et
		goto f
	}
	ja = Fn4261(m, l0)
	a = m.M
	nB = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(q))) = nC
	eu = -1
	jb = Fn5004(m, ja, 118, 1, q)
	a = m.M
	if jb != eu {
		goto E
	}
	r = eu
	goto f
bU:
	ev = -1
	jc = Fn4150(m, l0, ao)
	a = m.M
	if jc == ev {
		r = ev
		goto f
	}
	goto E
ag:
	t = 0
	goto g
F:
	jr = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = jr + 1
	goto ag
bj:
	jl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if jl != 25 {
		goto bV
	}
	eE = -1
	jm = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	jn = Fn4150(m, l0, jm)
	a = m.M
	if jn == eE {
		t = eE
		goto g
	}
	jo = Fn4261(m, l0)
	a = m.M
	nH = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(s))) = nI
	eF = -1
	jp = Fn5004(m, jo, 118, 1, s)
	a = m.M
	if jp != eF {
		goto F
	}
	t = eF
	goto g
bV:
	eG = -1
	jq = Fn4150(m, l0, Y)
	a = m.M
	if jq == eG {
		t = eG
		goto g
	}
	goto F
ai:
	v = 0
	goto h
G:
	jD = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = jD + 1
	goto ai
bk:
	jx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if jx != 25 {
		goto bW
	}
	eO = -1
	jy = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	jz = Fn4150(m, l0, jy)
	a = m.M
	if jz == eO {
		v = eO
		goto h
	}
	jA = Fn4261(m, l0)
	a = m.M
	nN = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(u))) = nO
	eP = -1
	jB = Fn5004(m, jA, 118, 1, u)
	a = m.M
	if jB != eP {
		goto G
	}
	v = eP
	goto h
bW:
	eQ = -1
	jC = Fn4150(m, l0, ad)
	a = m.M
	if jC == eQ {
		v = eQ
		goto h
	}
	goto G
br:
	a1 = 3
	goto bs
bv:
	e9 = g
	goto bw
i:
	k5 = Fn4477(m)
	a = m.M
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if k6 != 1 {
		z = 0
		goto aB
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k7+28)))
	fT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fT {
		z = a9
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fT + 1
	z = a9
aB:
	ca = l0 + 48
	k8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	Fn4239(m, k8)
	a = m.M
	fU = l0 + 52
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	k9 = *(*int32)(unsafe.Add(a, uint32(fV+8)))
	cb = k9 + -1
	if cb < 0 {
		goto bX
	}
	la = *(*int32)(unsafe.Add(a, uint32(fV+12)))
	lb = *(*int32)(unsafe.Add(a, uint32(la+cb<<2)))
	lc = Fn928(m, lb, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca))) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(fU)))
	le = Fn515(m, ld, cb)
	a = m.M
	if -1 < le {
		goto bY
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bY:
	if z == 0 {
		goto v
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf+28)))
	lh = Fn5008(m, lg, z)
	a = m.M
	if -1 < lh {
		goto aC
	}
	Fn4471(m, 16912141, 0)
	a = m.M
aC:
	fX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fX {
		goto v
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fY
	if fY != 0 {
		goto v
	}
	Fn2323(m, z)
	a = m.M
v:
	Fn4456(m, k5)
	a = m.M
	L = a2
	goto l
bx:
	as = 0
	if K == as {
		at = as
		goto w
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if j4 == 0 {
		at = as
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K+8)))
	j5 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if j5 != 25 {
		at = as
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb+4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if j6 != 22 {
		at = as
		goto w
	}
	fd = 4
	fe = *(*int32)(unsafe.Add(a, uint32(fc+fd)))
	j7 = *(*int32)(unsafe.Add(a, uint32(fe+fd)))
	if j7 == 19646544 {
		goto bZ
	}
	ff = 0
b0:
	at = ff
w:
	au = Fn4281(m, at)
	a = m.M
	if au == 0 {
		goto i
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	av = Fn4236(m, j8, au, 1)
	a = m.M
	if av != 0 {
		goto b1
	}
	fi = -1
b2:
	fj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fj {
		goto aD
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fk
	if fk != 0 {
		goto aD
	}
	Fn2323(m, au)
	a = m.M
aD:
	if fi < 0 {
		goto i
	}
	a4 = 1
	goto by
bZ:
	ff = fe
	goto b0
b1:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9+728)))
	kb = Fn4234(m, ka, av)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fh
	if fh != 0 {
		goto aE
	}
	Fn2323(m, av)
	a = m.M
aE:
	fi = kb
	goto b2
bD:
	*(*int32)(unsafe.Add(a, uint32(fv))) = b2 + 1
	Z = fu + b2<<5
	*(*int32)(unsafe.Add(a, uint32(Z+52))) = aw
	*(*int32)(unsafe.Add(a, uint32(Z+48))) = 14
	n4 = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(Z+56))) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(Z+64))) = n5
	*(*int32)(unsafe.Add(a, uint32(Z+76))) = km
	*(*int32)(unsafe.Add(a, uint32(Z+72))) = -1
	fw = 0
	goto bE
bI:
	fI = fH
	goto bJ
bK:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b7))) = fO
	if y == fO {
		goto t
	}
	goto at
bM:
	k1 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = k4
	og = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oh
	b9 = Fn4190(m, l0, b+144, ay, a0|aM)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fR {
		L = b9
		goto l
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fS
	if fS != 0 {
		L = b9
		goto l
	}
	Fn2323(m, ay)
	a = m.M
	L = b9
	goto l
bX:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(ca))) = fW
	if z == fW {
		goto v
	}
	goto aC
I:
	if E == 0 {
		goto aF
	}
	cv = *(*int32)(unsafe.Add(a, uint32(E)))
	if cv+-1 < 0 {
		goto aF
	}
	gN = cv
	cw = cv<<2 + E + 4
b3:
	bk = *(*int32)(unsafe.Add(a, uint32(cw)))
	lZ = *(*int32)(unsafe.Add(a, uint32(bk+24)))
	l3 = *(*int32)(unsafe.Add(a, uint32(bk+32)))
	l4 = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	gO = 28
	l5 = *(*int32)(unsafe.Add(a, uint32(bk+gO)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cx = *(*int32)(unsafe.Add(a, uint32(l6+gO)))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lZ
	oO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = oP
	bl = -1
	cy = 16
	gP = b + cy
	l7 = m.G0
	T = l7 - cy
	m.G0 = T
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 429496729644
	gQ = cx + 8
	oQ = *(*int64)(unsafe.Add(a, uint32(gQ)))
	*(*int64)(unsafe.Add(a, uint32(T))) = oQ
	cz = cx + cy
	l8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	l9 = Fn4148(m, T, l8+1)
	a = m.M
	if l9 == bl {
		cA = bl
		goto aG
	}
	gR = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gR
	ma = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(cx+12))) = ma
	gS = *(*int32)(unsafe.Add(a, uint32(cz)))
	gT = gS + 1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gT
	if gT == 0 {
		cA = bl
		goto aG
	}
	bm = gR + gS*44
	*(*int32)(unsafe.Add(a, uint32(bm))) = 50
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = 0
	oR = *(*int64)(unsafe.Add(a, uint32(gP)))
	*(*int64)(unsafe.Add(a, uint32(bm+8))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(gP)+8))
	*(*int64)(unsafe.Add(a, uint32(bm+16))) = oS
	cA = 0
aG:
	m.G0 = T + 16
	if cA == -1 {
		f = bl
		goto a
	}
	gU = gN + -1
	if 1 <= gU {
		gN = gU
		cw = cw + -4
		goto b3
	}
aF:
	oT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = oU
	mb = Fn4173(m, l0, b, cH, 2)
	a = m.M
	f = mb
	goto a
bN:
	gM = -1
	if L == gM {
		f = gM
		goto a
	}
	goto I
bO:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(cj))) = gg
	if A == gg {
		goto u
	}
	goto ax
bQ:
	oE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oF
	bg = -1
	gA = b + 80
	lQ = m.G0
	gB = 16
	R = lQ - gB
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 429496729644
	gC = aa + 8
	oG = *(*int64)(unsafe.Add(a, uint32(gC)))
	*(*int64)(unsafe.Add(a, uint32(R))) = oG
	cq = aa + gB
	lR = *(*int32)(unsafe.Add(a, uint32(cq)))
	lS = Fn4148(m, R, lR+1)
	a = m.M
	if lS == bg {
		cr = bg
		goto aH
	}
	gD = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gD
	lT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = lT
	gE = *(*int32)(unsafe.Add(a, uint32(cq)))
	gF = gE + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gF
	if gF == 0 {
		cr = bg
		goto aH
	}
	bh = gD + gE*44
	*(*int32)(unsafe.Add(a, uint32(bh))) = 31
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = 0
	oH = *(*int64)(unsafe.Add(a, uint32(gA)))
	*(*int64)(unsafe.Add(a, uint32(bh+8))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(gA)+8))
	*(*int64)(unsafe.Add(a, uint32(bh+16))) = oI
	cr = 0
aH:
	m.G0 = R + 16
	if cr == -1 {
		f = bg
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cs = *(*int32)(unsafe.Add(a, uint32(lU+28)))
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oK
	bi = -1
	gG = b + 64
	lV = m.G0
	gH = 16
	S = lV - gH
	m.G0 = S
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 429496729644
	gI = cs + 8
	oL = *(*int64)(unsafe.Add(a, uint32(gI)))
	*(*int64)(unsafe.Add(a, uint32(S))) = oL
	ct = cs + gH
	lW = *(*int32)(unsafe.Add(a, uint32(ct)))
	lX = Fn4148(m, S, lW+1)
	a = m.M
	if lX == bi {
		cu = bi
		goto aI
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	lY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(cs+12))) = lY
	gK = *(*int32)(unsafe.Add(a, uint32(ct)))
	gL = gK + 1
	*(*int32)(unsafe.Add(a, uint32(ct))) = gL
	if gL == 0 {
		cu = bi
		goto aI
	}
	bj = gJ + gK*44
	*(*int32)(unsafe.Add(a, uint32(bj))) = 50
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = 0
	oM = *(*int64)(unsafe.Add(a, uint32(gG)))
	*(*int64)(unsafe.Add(a, uint32(bj+8))) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(gG)+8))
	*(*int64)(unsafe.Add(a, uint32(bj+16))) = oN
	cu = 0
aI:
	m.G0 = S + 16
	if cu == -1 {
		f = bi
		goto a
	}
	goto I
bn:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(cB))) = gY
	if B == gY {
		goto r
	}
	goto aq
a7:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(cD))) = g4
	if C == g4 {
		goto o
	}
	goto R
a5:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(cF))) = ha
	if D == ha {
		goto m
	}
	goto z
	goto z
}
func Fn4188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fE, b, aD, bU, fF, c, fG, fH, fI, fJ, fK, bV, fL, fM, bW, fN int32
	var fO, aE, fP, aF, bX, fQ, fR, fS, fT, U, bY, f, aG, fU, bZ, b0 int32
	var fV, aH, fW, fX, fY, fZ, f0, f1, f2, f3, b1, b2, b3, f4, f5, f6 int32
	var f7, J, f8, f9, ga, b4, b5, aI, gb, aJ, b6, gc, b7, z, b8, aK int32
	var aL, gd, ge, b9, gf, ca, cb, V, aM, gg, gh, gi, K, gj, L, gk int32
	var gl, gm, cc, cd, aN, gn, aO, ce, gp, cf, A, cg, aP, aQ, gq, gr int32
	var ch, gs, ci, cj, W, aR, ck, cl, cm, cn, gt, gu, gv, gw, X, co int32
	var g, aS, gx, cp, cq, gy, aT, gz, gA, gB, gC, gD, gE, gF, gG, cr int32
	var cs, ct, cu, gH, aU, Y, gI, h, gJ, cv, gK, cw, cx, gL, gM, gN int32
	var Z, cy, i, aV, gO, cz, cA, gP, aW, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, cB, cC, cD, gY, gZ, g0, g1, aX, aa, cE, g2, cF, B, cG, aY int32
	var g3, g4, cH, g5, cI, cJ, ab, aZ, g6, g7, g8, ac, cK, j, a0, g9 int32
	var cL, cM, ha, a1, hb, hc, hd, he, hf, hg, hh, hi, cN, cO, cP, hj int32
	var hk, cQ, hl, N, cR, cS, hm, cT, hn, cU, cV, cW, cX, cY, ho, hp int32
	var hq, ad, cZ, k, a2, hr, c0, c1, hs, a3, ht, hu, hv, hw, hx, hy int32
	var hz, hA, c2, c3, c4, hB, hC, hD, hE, a4, ae, c5, hF, c6, C, c7 int32
	var a5, hG, hH, c8, hI, c9, da, af, a6, hJ, hK, hL, ag, db, l, a7 int32
	var hM, dc, dd, hN, a8, hO, hP, hQ, hR, hS, hT, hU, hV, de, df, dg int32
	var hW, hX, dh, hY, O, di, dj, hZ, dk, h0, dl, dm, dn, do, dp, h1 int32
	var h2, h3, ah, dq, n, a9, h4, dr, ds, h5, ba, h6, h7, h8, h9, ia int32
	var ib, ic, id, dt, du, dv, ie, dw, ig, ih, ii, ij, ai, dx, o, bb int32
	var ik, dy, dz, il, bc, im, in, io, ip, iq, ir, is, it, dA, dB, dC int32
	var bd, iu, iv, p, iw, dD, dE, be, bf, dF, dG, dH, e, ix, dI, iy int32
	var P, dJ, iz, dK, iA, dL, aj, dM, dN, ak, iB, dO, iC, iD, iE, iF int32
	var al, dP, q, bg, iG, dQ, dR, iH, bh, iI, iJ, iK, iL, iM, iN, iO int32
	var iP, dS, dT, dU, iQ, iR, iS, iT, iU, dV, iV, bi, iW, iX, iY, am int32
	var dW, r, bj, iZ, dX, dY, i0, bk, i1, i2, i3, i4, i5, i6, i7, i8 int32
	var dZ, d0, d1, i9, bl, ja, d2, jb, d3, D, d4, bm, bn, jc, jd, d5 int32
	var je, d6, d7, an, bo, jf, d8, jg, jh, ji, jj, ao, d9, s, bp, jk int32
	var ea, eb, jl, bq, jm, jn, jo, jp, jq, jr, js, jt, ec, ed, ee, ju int32
	var jv, jw, jx, jy, ef, jz, br, jA, jB, jC, ap, eg, t, bs, jD, eh int32
	var ei, jE, bt, jF, jG, jH, jI, jJ, jK, jL, jM, ej, ek, el, jN, bu int32
	var jO, em, jP, en, E, eo, bv, bw, jQ, jR, ep, jS, eq, er, aq, bx int32
	var jT, by, jU, ar, es, et, jV, eu, F, ev, bz, jW, jX, ew, jY, ex int32
	var ey, as, bA, jZ, j0, j1, at, ez, u, bB, j2, eA, eB, j3, bC, j4 int32
	var j5, j6, j7, j8, j9, ka, kb, eC, eD, eE, kc, eF, kd, Q, eG, ke int32
	var eH, kf, eI, eJ, kg, kh, ki, au, eK, v, bD, kj, eL, eM, kk, bE int32
	var kl, km, kn, ko, kp, kq, kr, ks, eN, eO, eP, kt, ku, kv, bF, kw int32
	var R, eQ, kx, eR, G, eS, bG, ky, kz, eT, kA, eU, eV, av, bH, kB int32
	var kC, kD, aw, eW, w, bI, kE, eX, eY, kF, bJ, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, eZ, e0, e1, e2, S, kO, kP, kQ, ax, e3, x, bK, kR int32
	var e4, e5, kS, bL, kT, kU, kV, kW, kX, kY, kZ, k0, e6, e7, e8, k1 int32
	var k2, k3, k4, k5, bM, ay, e9, k6, fa, H, fb, bN, k7, k8, fc, k9 int32
	var fd, fe, az, bO, la, bP, aA, ff, lb, fg, I, fh, bQ, lc, ld, fi int32
	var le, fj, fk, aB, bR, lf, fl, fm, fn, lg, fo, lh, T, fp, li, fq int32
	var lj, fr, fs, ft, lk, ll, lm, aC, fu, y, bS, ln, fv, fw, lo, bT int32
	var lp, lq, lr, ls, lt, lu, lv, lw, fx, fy, fz, d int32
	var fA, lx, fB, ly, fC, lz, fD, lA, lB, lC, lD, lE, lF, lG, lH, lI int64
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int64
	var lZ, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh int64
	var mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx int64
	var my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN int64
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int64
	var m4, m5, m6, m7 int64
	_, _, _, _, _, _, _ = ix, iB, ja, jf, jO, jU, kt
	fE = m.G0
	b = fE - 416
	m.G0 = b
	aD = -1
	bU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fF = m.G0
	c = fF - 80
	m.G0 = c
	fG = Fn4237(m, l0, bU, 1, l1, l2, bU, 0)
	a = m.M
	if fG == aD {
		aF = aD
		goto y
	}
	fH = Fn4233(m, l0)
	a = m.M
	if fH < 0 {
		goto d
	}
	fI = Fn4266(m, l0)
	a = m.M
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI+52))))
	if fJ&3 == 0 {
		goto aB
	}
	fK = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	fA = -1
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fA
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fA
	lx = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = lx
	bV = 0
	fL = Fn5004(m, fK, 32, bV, c+48)
	a = m.M
	if fL < bV {
		goto d
	}
	fM = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	fB = -1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fB
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fB
	ly = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ly
	bW = 0
	fN = Fn5004(m, fM, 29, bW, c+32)
	a = m.M
	if fN < bW {
		goto d
	}
aB:
	fO = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fC
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fC
	lz = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = lz
	aE = 0
	fP = Fn5004(m, fO, 128, aE, c+16)
	a = m.M
	if fP < aE {
		goto d
	}
	aF = aE
y:
	m.G0 = c + 80
	if aF == -1 {
		d = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l2
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fD
	lA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lA
	bX = -1
	fQ = Fn4173(m, l0, b+384, 19702160, 1)
	a = m.M
	if bX < fQ {
		goto aC
	}
	fR = Fn4477(m)
	a = m.M
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if fS != 1 {
		f = 0
		goto z
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	U = *(*int32)(unsafe.Add(a, uint32(fT+28)))
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		f = U
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
	f = U
z:
	aG = l0 + 48
	fU = *(*int32)(unsafe.Add(a, uint32(aG)))
	Fn4239(m, fU)
	a = m.M
	bZ = l0 + 52
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fV = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	aH = fV + -1
	if aH < 0 {
		goto aD
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW+aH<<2)))
	fY = Fn928(m, fX, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	f0 = Fn515(m, fZ, aH)
	a = m.M
	if -1 < f0 {
		goto aE
	}
	Fn4471(m, 16867495, 0)
	a = m.M
aE:
	if f == 0 {
		goto e
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+28)))
	f3 = Fn5008(m, f2, f)
	a = m.M
	if -1 < f3 {
		goto A
	}
	Fn4471(m, 16912141, 0)
	a = m.M
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	Fn4456(m, fR)
	a = m.M
	d = bX
a:
	m.G0 = b + 416
	return d
d:
	Fn4241(m, l0)
	a = m.M
	aF = -1
	goto y
aC:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lC
	f4 = Fn4173(m, l0, b+368, 19702064, 2)
	a = m.M
	if f4 <= -1 {
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+724)))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	J = Fn4236(m, f7, f6, 1)
	a = m.M
	if J != 0 {
		goto aF
	}
	aI = -1
aG:
	if aI < 0 {
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aJ = *(*int32)(unsafe.Add(a, uint32(gb+28)))
	lD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lE
	b6 = b + 352
	gc = m.G0
	b7 = 16
	z = gc - b7
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 429496729644
	b8 = aJ + 8
	lF = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(z))) = lF
	aK = -1
	aL = aJ + b7
	gd = *(*int32)(unsafe.Add(a, uint32(aL)))
	ge = Fn4148(m, z, gd+1)
	a = m.M
	if ge == aK {
		aM = aK
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	gf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ+12))) = gf
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cb
	if cb == 0 {
		aM = aK
		goto B
	}
	V = b9 + ca*44
	*(*int32)(unsafe.Add(a, uint32(V))) = 81
	*(*int32)(unsafe.Add(a, uint32(V+4))) = aI
	lG = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(V+8))) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	*(*int64)(unsafe.Add(a, uint32(V+16))) = lH
	aM = 0
B:
	m.G0 = z + 16
	if aM == -1 {
		goto b
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lJ
	gg = Fn4173(m, l0, b+336, 19702692, 2)
	a = m.M
	if gg <= -1 {
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh+764)))
	K = Fn1784(m, gi)
	a = m.M
	if K == 0 {
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	L = Fn4236(m, gj, K, 1)
	a = m.M
	if L != 0 {
		goto aH
	}
	aN = -1
aI:
	if 0 <= aN {
		goto aJ
	}
	ck = 1
aK:
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		goto C
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cm
	if cm != 0 {
		goto C
	}
	Fn2323(m, K)
	a = m.M
C:
	if ck != 0 {
		goto b
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lQ
	cn = -1
	gt = Fn4173(m, l0, b+304, 19700312, 2)
	a = m.M
	if cn < gt {
		goto aL
	}
	gu = Fn4477(m)
	a = m.M
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if gv != 1 {
		g = 0
		goto D
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	X = *(*int32)(unsafe.Add(a, uint32(gw+28)))
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < co {
		g = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = co + 1
	g = X
D:
	aS = l0 + 48
	gx = *(*int32)(unsafe.Add(a, uint32(aS)))
	Fn4239(m, gx)
	a = m.M
	cp = l0 + 52
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	gy = *(*int32)(unsafe.Add(a, uint32(cq+8)))
	aT = gy + -1
	if aT < 0 {
		goto aM
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+aT<<2)))
	gB = Fn928(m, gA, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS))) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(cp)))
	gD = Fn515(m, gC, aT)
	a = m.M
	if -1 < gD {
		goto aN
	}
	Fn4471(m, 16867495, 0)
	a = m.M
aN:
	if g == 0 {
		goto f
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+28)))
	gG = Fn5008(m, gF, g)
	a = m.M
	if -1 < gG {
		goto E
	}
	Fn4471(m, 16912141, 0)
	a = m.M
E:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	Fn4456(m, gu)
	a = m.M
	d = cn
	goto a
aD:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = b1
	if f == b1 {
		goto e
	}
	goto A
b:
	lk = Fn4477(m)
	a = m.M
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if ll != 1 {
		y = 0
		goto F
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aC = *(*int32)(unsafe.Add(a, uint32(lm+28)))
	fu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fu {
		y = aC
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fu + 1
	y = aC
F:
	bS = l0 + 48
	ln = *(*int32)(unsafe.Add(a, uint32(bS)))
	Fn4239(m, ln)
	a = m.M
	fv = l0 + 52
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	lo = *(*int32)(unsafe.Add(a, uint32(fw+8)))
	bT = lo + -1
	if bT < 0 {
		goto aO
	}
	lp = *(*int32)(unsafe.Add(a, uint32(fw+12)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp+bT<<2)))
	lr = Fn928(m, lq, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS))) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(fv)))
	lt = Fn515(m, ls, bT)
	a = m.M
	if -1 < lt {
		goto aP
	}
	Fn4471(m, 16867495, 0)
	a = m.M
aP:
	if y == 0 {
		goto g
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu+28)))
	lw = Fn5008(m, lv, y)
	a = m.M
	if -1 < lw {
		goto v
	}
	Fn4471(m, 16912141, 0)
	a = m.M
v:
	fy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fy {
		goto g
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fz
	if fz != 0 {
		goto g
	}
	Fn2323(m, y)
	a = m.M
g:
	Fn4456(m, lk)
	a = m.M
	d = -1
	goto a
aF:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+728)))
	ga = Fn4234(m, f9, J)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b4 {
		goto G
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b5
	if b5 != 0 {
		goto G
	}
	Fn2323(m, J)
	a = m.M
G:
	aI = ga
	goto aG
aJ:
	gn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aO = *(*int32)(unsafe.Add(a, uint32(gn+28)))
	lK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lL
	ce = b + 320
	gp = m.G0
	cf = 16
	A = gp - cf
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 429496729644
	cg = aO + 8
	lM = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(A))) = lM
	aP = -1
	aQ = aO + cf
	gq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gr = Fn4148(m, A, gq+1)
	a = m.M
	if gr == aP {
		aR = aP
		goto H
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	gs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(aO+12))) = gs
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cj = ci + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cj
	if cj == 0 {
		aR = aP
		goto H
	}
	W = ch + ci*44
	*(*int32)(unsafe.Add(a, uint32(W))) = 81
	*(*int32)(unsafe.Add(a, uint32(W+4))) = aN
	lN = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(W+16))) = lO
	aR = 0
H:
	m.G0 = A + 16
	ck = base.B2i32(aR == -1)
	goto aK
aH:
	gk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk+728)))
	gm = Fn4234(m, gl, L)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto I
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto I
	}
	Fn2323(m, L)
	a = m.M
I:
	aN = gm
	goto aI
aL:
	cu = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if cu == 0 {
		goto w
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cu)))
	if gH < 1 {
		goto w
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lS
	aU = -1
	Y = b + 288
	gI = m.G0
	h = gI - 32
	m.G0 = h
	lT = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = lU
	gJ = Fn4173(m, l0, h+16, 19697832, 1)
	a = m.M
	if gJ == aU {
		cx = aU
		goto aQ
	}
	lV = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(h))) = lW
	cv = -1
	gK = Fn4173(m, l0, h, 19703960, 2)
	a = m.M
	if gK == cv {
		goto aR
	}
	cw = 0
aS:
	cx = cw
aQ:
	m.G0 = h + 32
	if -1 < cx {
		goto w
	}
	gL = Fn4477(m)
	a = m.M
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if gM != 1 {
		i = 0
		goto J
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Z = *(*int32)(unsafe.Add(a, uint32(gN+28)))
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		i = Z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy + 1
	i = Z
J:
	aV = l0 + 48
	gO = *(*int32)(unsafe.Add(a, uint32(aV)))
	Fn4239(m, gO)
	a = m.M
	cz = l0 + 52
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	gP = *(*int32)(unsafe.Add(a, uint32(cA+8)))
	aW = gP + -1
	if aW < 0 {
		goto aT
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cA+12)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ+aW<<2)))
	gS = Fn928(m, gR, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV))) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(cz)))
	gU = Fn515(m, gT, aW)
	a = m.M
	if -1 < gU {
		goto aU
	}
	Fn4471(m, 16867495, 0)
	a = m.M
aU:
	if i == 0 {
		goto h
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV+28)))
	gX = Fn5008(m, gW, i)
	a = m.M
	if -1 < gX {
		goto K
	}
	Fn4471(m, 16912141, 0)
	a = m.M
K:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto h
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	Fn4456(m, gL)
	a = m.M
	d = aU
	goto a
aM:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(aS))) = cr
	if g == cr {
		goto f
	}
	goto E
w:
	gY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+60))))
	if g0&16 == 0 {
		goto L
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aX = *(*int32)(unsafe.Add(a, uint32(g1+28)))
	lX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lY
	aa = -1
	cE = b + 272
	g2 = m.G0
	cF = 16
	B = g2 - cF
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 429496729644
	cG = aX + 8
	lZ = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(B))) = lZ
	aY = aX + cF
	g3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	g4 = Fn4148(m, B, g3+1)
	a = m.M
	if g4 == aa {
		aZ = aa
		goto M
	}
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	g5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = g5
	cI = *(*int32)(unsafe.Add(a, uint32(aY)))
	cJ = cI + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cJ
	if cJ == 0 {
		aZ = aa
		goto M
	}
	ab = cH + cI*44
	*(*int32)(unsafe.Add(a, uint32(ab))) = 20
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = 0
	l3 = *(*int64)(unsafe.Add(a, uint32(cE)))
	*(*int64)(unsafe.Add(a, uint32(ab+8))) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(cE)+8))
	*(*int64)(unsafe.Add(a, uint32(ab+16))) = l4
	aZ = 0
M:
	m.G0 = B + 16
	if -1 < aZ {
		goto aV
	}
	g6 = Fn4477(m)
	a = m.M
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if g7 != 1 {
		j = 0
		goto N
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ac = *(*int32)(unsafe.Add(a, uint32(g8+28)))
	cK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cK {
		j = ac
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK + 1
	j = ac
N:
	a0 = l0 + 48
	g9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	Fn4239(m, g9)
	a = m.M
	cL = l0 + 52
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ha = *(*int32)(unsafe.Add(a, uint32(cM+8)))
	a1 = ha + -1
	if a1 < 0 {
		goto aW
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cM+12)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb+a1<<2)))
	hd = Fn928(m, hc, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0))) = hd
	he = *(*int32)(unsafe.Add(a, uint32(cL)))
	hf = Fn515(m, he, a1)
	a = m.M
	if -1 < hf {
		goto aX
	}
	Fn4471(m, 16867495, 0)
	a = m.M
aX:
	if j == 0 {
		goto i
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg+28)))
	hi = Fn5008(m, hh, j)
	a = m.M
	if -1 < hi {
		goto O
	}
	Fn4471(m, 16912141, 0)
	a = m.M
O:
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
i:
	Fn4456(m, g6)
	a = m.M
	d = aa
	goto a
aR:
	cw = cv
	goto aS
aT:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = cB
	if i == cB {
		goto h
	}
	goto K
L:
	hB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC+61))))
	if hD&4 == 0 {
		goto P
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a4 = *(*int32)(unsafe.Add(a, uint32(hE+28)))
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ma
	ae = -1
	c5 = b + 240
	hF = m.G0
	c6 = 16
	C = hF - c6
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 429496729644
	c7 = a4 + 8
	mb = *(*int64)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(C))) = mb
	a5 = a4 + c6
	hG = *(*int32)(unsafe.Add(a, uint32(a5)))
	hH = Fn4148(m, C, hG+1)
	a = m.M
	if hH == ae {
		a6 = ae
		goto Q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	hI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = hI
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = da
	if da == 0 {
		a6 = ae
		goto Q
	}
	af = c8 + c9*44
	*(*int32)(unsafe.Add(a, uint32(af))) = 46
	*(*int32)(unsafe.Add(a, uint32(af+4))) = 0
	mc = *(*int64)(unsafe.Add(a, uint32(c5)))
	*(*int64)(unsafe.Add(a, uint32(af+8))) = mc
	md = *(*int64)(unsafe.Add(a, uint32(c5)+8))
	*(*int64)(unsafe.Add(a, uint32(af+16))) = md
	a6 = 0
Q:
	m.G0 = C + 16
	if -1 < a6 {
		goto aY
	}
	hJ = Fn4477(m)
	a = m.M
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if hK != 1 {
		l = 0
		goto R
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ag = *(*int32)(unsafe.Add(a, uint32(hL+28)))
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		l = ag
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = db + 1
	l = ag
R:
	a7 = l0 + 48
	hM = *(*int32)(unsafe.Add(a, uint32(a7)))
	Fn4239(m, hM)
	a = m.M
	dc = l0 + 52
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	hN = *(*int32)(unsafe.Add(a, uint32(dd+8)))
	a8 = hN + -1
	if a8 < 0 {
		goto aZ
	}
	hO = *(*int32)(unsafe.Add(a, uint32(dd+12)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO+a8<<2)))
	hQ = Fn928(m, hP, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7))) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(dc)))
	hS = Fn515(m, hR, a8)
	a = m.M
	if -1 < hS {
		goto a0
	}
	Fn4471(m, 16867495, 0)
	a = m.M
a0:
	if l == 0 {
		goto j
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+28)))
	hV = Fn5008(m, hU, l)
	a = m.M
	if -1 < hV {
		goto S
	}
	Fn4471(m, 16912141, 0)
	a = m.M
S:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto j
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
j:
	Fn4456(m, hJ)
	a = m.M
	d = ae
	goto a
aV:
	hj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj+740)))
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l6
	cQ = b + 256
	hl = m.G0
	N = hl - 16
	m.G0 = N
	cR = -1
	cS = Fn4234(m, hk, 19699668)
	a = m.M
	if cS == cR {
		cV = cR
		goto a1
	}
	hm = Fn4261(m, l0)
	a = m.M
	l7 = *(*int64)(unsafe.Add(a, uint32(cQ)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(N))) = l8
	cT = -1
	hn = Fn5004(m, hm, 110, cS, N)
	a = m.M
	if hn == cT {
		goto a2
	}
	cU = 0
a3:
	cV = cU
a1:
	m.G0 = N + 16
	cW = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < cW {
		goto T
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, _consts[16])) = cX
	if cX != 0 {
		goto T
	}
	Fn2323(m, 19699668)
	a = m.M
T:
	cY = -1
	if cY < cV {
		goto L
	}
	ho = Fn4477(m)
	a = m.M
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if hp != 1 {
		k = 0
		goto U
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ad = *(*int32)(unsafe.Add(a, uint32(hq+28)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		k = ad
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cZ + 1
	k = ad
U:
	a2 = l0 + 48
	hr = *(*int32)(unsafe.Add(a, uint32(a2)))
	Fn4239(m, hr)
	a = m.M
	c0 = l0 + 52
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	hs = *(*int32)(unsafe.Add(a, uint32(c1+8)))
	a3 = hs + -1
	if a3 < 0 {
		goto a4
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c1+12)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht+a3<<2)))
	hv = Fn928(m, hu, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2))) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(c0)))
	hx = Fn515(m, hw, a3)
	a = m.M
	if -1 < hx {
		goto a5
	}
	Fn4471(m, 16867495, 0)
	a = m.M
a5:
	if k == 0 {
		goto k
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy+28)))
	hA = Fn5008(m, hz, k)
	a = m.M
	if -1 < hA {
		goto V
	}
	Fn4471(m, 16912141, 0)
	a = m.M
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto k
	}
	Fn2323(m, k)
	a = m.M
k:
	Fn4456(m, ho)
	a = m.M
	d = cY
	goto a
aW:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(a0))) = cN
	if j == cN {
		goto i
	}
	goto O
a2:
	cU = cT
	goto a3
a4:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = c2
	if k == c2 {
		goto k
	}
	goto V
P:
	ie = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	mi = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mj
	dw = -1
	ig = Fn4177(m, l0, b+208, ie, 0)
	a = m.M
	if dw < ig {
		goto a6
	}
	ih = Fn4477(m)
	a = m.M
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if ii != 1 {
		o = 0
		goto W
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ai = *(*int32)(unsafe.Add(a, uint32(ij+28)))
	dx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dx {
		o = ai
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dx + 1
	o = ai
W:
	bb = l0 + 48
	ik = *(*int32)(unsafe.Add(a, uint32(bb)))
	Fn4239(m, ik)
	a = m.M
	dy = l0 + 52
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	il = *(*int32)(unsafe.Add(a, uint32(dz+8)))
	bc = il + -1
	if bc < 0 {
		goto a7
	}
	im = *(*int32)(unsafe.Add(a, uint32(dz+12)))
	in = *(*int32)(unsafe.Add(a, uint32(im+bc<<2)))
	io = Fn928(m, in, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb))) = io
	ip = *(*int32)(unsafe.Add(a, uint32(dy)))
	iq = Fn515(m, ip, bc)
	a = m.M
	if -1 < iq {
		goto a8
	}
	Fn4471(m, 16867495, 0)
	a = m.M
a8:
	if o == 0 {
		goto l
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	is = *(*int32)(unsafe.Add(a, uint32(ir+28)))
	it = Fn5008(m, is, o)
	a = m.M
	if -1 < it {
		goto X
	}
	Fn4471(m, 16912141, 0)
	a = m.M
X:
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	if dC != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	Fn4456(m, ih)
	a = m.M
	d = dw
	goto a
aY:
	hW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+740)))
	me = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mf
	dh = b + 224
	hY = m.G0
	O = hY - 16
	m.G0 = O
	di = -1
	dj = Fn4234(m, hX, 19699776)
	a = m.M
	if dj == di {
		dm = di
		goto a9
	}
	hZ = Fn4261(m, l0)
	a = m.M
	mg = *(*int64)(unsafe.Add(a, uint32(dh)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(O))) = mh
	dk = -1
	h0 = Fn5004(m, hZ, 110, dj, O)
	a = m.M
	if h0 == dk {
		goto ba
	}
	dl = 0
bb:
	dm = dl
a9:
	m.G0 = O + 16
	dn = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < dn {
		goto Y
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, _consts[17])) = do
	if do != 0 {
		goto Y
	}
	Fn2323(m, 19699776)
	a = m.M
Y:
	dp = -1
	if dp < dm {
		goto P
	}
	h1 = Fn4477(m)
	a = m.M
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if h2 != 1 {
		n = 0
		goto Z
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ah = *(*int32)(unsafe.Add(a, uint32(h3+28)))
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dq {
		n = ah
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dq + 1
	n = ah
Z:
	a9 = l0 + 48
	h4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	Fn4239(m, h4)
	a = m.M
	dr = l0 + 52
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	h5 = *(*int32)(unsafe.Add(a, uint32(ds+8)))
	ba = h5 + -1
	if ba < 0 {
		goto bc
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6+ba<<2)))
	h8 = Fn928(m, h7, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9))) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ia = Fn515(m, h9, ba)
	a = m.M
	if -1 < ia {
		goto bd
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bd:
	if n == 0 {
		goto m
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib+28)))
	id = Fn5008(m, ic, n)
	a = m.M
	if -1 < id {
		goto aa
	}
	Fn4471(m, 16912141, 0)
	a = m.M
aa:
	du = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < du {
		goto m
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dv
	if dv != 0 {
		goto m
	}
	Fn2323(m, n)
	a = m.M
m:
	Fn4456(m, h1)
	a = m.M
	d = dp
	goto a
aZ:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = de
	if l == de {
		goto j
	}
	goto S
ba:
	dl = dk
	goto bb
bc:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = dt
	if n == dt {
		goto m
	}
	goto aa
a6:
	bd = 0
	iu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu+12)))
	p = Fn593(m, iv)
	a = m.M
	if p == bd {
		e = bd
		goto c
	}
	iw = Fn1719(m, p)
	a = m.M
	if iw == 0 {
		goto be
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		e = bd
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	be = 0
	if dE == be {
		dH = be
		goto ab
	}
	e = be
c:
	ix = 0
	mk = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mk
	ml = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ml
	dI = b + 192
	iy = m.G0
	P = iy - 16
	m.G0 = P
	if e != 0 {
		goto bf
	}
	ak = -1
x:
	m.G0 = P + 16
	if ak <= -1 {
		goto b
	}
	iB = 0
	mo = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mo
	mp = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mp
	dO = -1
	iC = Fn4173(m, l0, b+176, 19703716, 2)
	a = m.M
	if dO < iC {
		goto bg
	}
	iD = Fn4477(m)
	a = m.M
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if iE != 1 {
		q = 0
		goto ac
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	al = *(*int32)(unsafe.Add(a, uint32(iF+28)))
	dP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dP {
		q = al
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dP + 1
	q = al
ac:
	bg = l0 + 48
	iG = *(*int32)(unsafe.Add(a, uint32(bg)))
	Fn4239(m, iG)
	a = m.M
	dQ = l0 + 52
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	iH = *(*int32)(unsafe.Add(a, uint32(dR+8)))
	bh = iH + -1
	if bh < 0 {
		goto bh
	}
	iI = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI+bh<<2)))
	iK = Fn928(m, iJ, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg))) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(dQ)))
	iM = Fn515(m, iL, bh)
	a = m.M
	if -1 < iM {
		goto bi
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bi:
	if q == 0 {
		goto n
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN+28)))
	iP = Fn5008(m, iO, q)
	a = m.M
	if -1 < iP {
		goto ad
	}
	Fn4471(m, 16912141, 0)
	a = m.M
ad:
	dT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dT {
		goto n
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dU
	if dU != 0 {
		goto n
	}
	Fn2323(m, q)
	a = m.M
n:
	Fn4456(m, iD)
	a = m.M
	d = dO
	goto a
a7:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = dA
	if o == dA {
		goto l
	}
	goto X
ab:
	Fn2323(m, p)
	a = m.M
	e = dH
	goto c
be:
	bf = Fn590(m, p)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		e = bf
		goto c
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		e = bf
		goto c
	}
	dH = bf
	goto ab
bf:
	dJ = Fn4235(m, l0, e)
	a = m.M
	if 0 <= dJ {
		goto bj
	}
	aj = -1
bk:
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dM {
		ak = aj
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dN
	if dN != 0 {
		ak = aj
		goto x
	}
	Fn2323(m, e)
	a = m.M
	ak = aj
	goto x
bj:
	iz = Fn4261(m, l0)
	a = m.M
	mm = *(*int64)(unsafe.Add(a, uint32(dI)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(P))) = mn
	dK = -1
	iA = Fn5004(m, iz, 81, dJ, P)
	a = m.M
	if iA == dK {
		goto bl
	}
	dL = 0
bm:
	aj = dL
	goto bk
bl:
	dL = dK
	goto bm
bg:
	iQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR+60))))
	if iS&16 == 0 {
		goto ae
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT+740)))
	dV = Fn1956(m, iU, 19699668)
	a = m.M
	if dV != 0 {
		goto bn
	}
	bi = -1
bo:
	if -1 < bi {
		goto bp
	}
	iW = Fn4477(m)
	a = m.M
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if iX != 1 {
		r = 0
		goto af
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	am = *(*int32)(unsafe.Add(a, uint32(iY+28)))
	dW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dW {
		r = am
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dW + 1
	r = am
af:
	bj = l0 + 48
	iZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	Fn4239(m, iZ)
	a = m.M
	dX = l0 + 52
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	i0 = *(*int32)(unsafe.Add(a, uint32(dY+8)))
	bk = i0 + -1
	if bk < 0 {
		goto bq
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(dY+12)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1+bk<<2)))
	i3 = Fn928(m, i2, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj))) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(dX)))
	i5 = Fn515(m, i4, bk)
	a = m.M
	if -1 < i5 {
		goto br
	}
	Fn4471(m, 16867495, 0)
	a = m.M
br:
	if r == 0 {
		goto o
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+28)))
	i8 = Fn5008(m, i7, r)
	a = m.M
	if -1 < i8 {
		goto ag
	}
	Fn4471(m, 16912141, 0)
	a = m.M
ag:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d1
	if d1 != 0 {
		goto o
	}
	Fn2323(m, r)
	a = m.M
o:
	Fn4456(m, iW)
	a = m.M
	d = -1
	goto a
bh:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = dS
	if q == dS {
		goto n
	}
	goto ad
ae:
	ju = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(jv+60))))
	if jw&8 == 0 {
		goto bs
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx+740)))
	ef = Fn1956(m, jy, 19699560)
	a = m.M
	if ef != 0 {
		goto bt
	}
	br = -1
bu:
	if -1 < br {
		goto bv
	}
	jA = Fn4477(m)
	a = m.M
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if jB != 1 {
		t = 0
		goto ah
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ap = *(*int32)(unsafe.Add(a, uint32(jC+28)))
	eg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eg {
		t = ap
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eg + 1
	t = ap
ah:
	bs = l0 + 48
	jD = *(*int32)(unsafe.Add(a, uint32(bs)))
	Fn4239(m, jD)
	a = m.M
	eh = l0 + 52
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	jE = *(*int32)(unsafe.Add(a, uint32(ei+8)))
	bt = jE + -1
	if bt < 0 {
		goto bw
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ei+12)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF+bt<<2)))
	jH = Fn928(m, jG, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs))) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(eh)))
	jJ = Fn515(m, jI, bt)
	a = m.M
	if -1 < jJ {
		goto bx
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bx:
	if t == 0 {
		goto p
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK+28)))
	jM = Fn5008(m, jL, t)
	a = m.M
	if -1 < jM {
		goto ai
	}
	Fn4471(m, 16912141, 0)
	a = m.M
ai:
	ek = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ek {
		goto p
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = el
	if el != 0 {
		goto p
	}
	Fn2323(m, t)
	a = m.M
p:
	Fn4456(m, jA)
	a = m.M
	d = -1
	goto a
bp:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bl = *(*int32)(unsafe.Add(a, uint32(i9+28)))
	ja = 0
	mq = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mq
	mr = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mr
	d2 = b + 160
	jb = m.G0
	d3 = 16
	D = jb - d3
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 429496729644
	d4 = bl + 8
	ms = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(D))) = ms
	bm = -1
	bn = bl + d3
	jc = *(*int32)(unsafe.Add(a, uint32(bn)))
	jd = Fn4148(m, D, jc+1)
	a = m.M
	if jd == bm {
		bo = bm
		goto aj
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	je = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(bl+12))) = je
	d6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	d7 = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = d7
	if d7 == 0 {
		bo = bm
		goto aj
	}
	an = d5 + d6*44
	*(*int32)(unsafe.Add(a, uint32(an))) = 261
	*(*int32)(unsafe.Add(a, uint32(an+4))) = bi
	mt = *(*int64)(unsafe.Add(a, uint32(d2)))
	*(*int64)(unsafe.Add(a, uint32(an+8))) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(d2)+8))
	*(*int64)(unsafe.Add(a, uint32(an+16))) = mu
	bo = 0
aj:
	m.G0 = D + 16
	if bo <= -1 {
		goto b
	}
	jf = 0
	mv = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mv
	mw = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mw
	d8 = -1
	jg = Fn4173(m, l0, b+144, 19699704, 2)
	a = m.M
	if d8 < jg {
		goto ae
	}
	jh = Fn4477(m)
	a = m.M
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if ji != 1 {
		s = 0
		goto ak
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ao = *(*int32)(unsafe.Add(a, uint32(jj+28)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d9 {
		s = ao
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d9 + 1
	s = ao
ak:
	bp = l0 + 48
	jk = *(*int32)(unsafe.Add(a, uint32(bp)))
	Fn4239(m, jk)
	a = m.M
	ea = l0 + 52
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	jl = *(*int32)(unsafe.Add(a, uint32(eb+8)))
	bq = jl + -1
	if bq < 0 {
		goto by
	}
	jm = *(*int32)(unsafe.Add(a, uint32(eb+12)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm+bq<<2)))
	jo = Fn928(m, jn, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp))) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(ea)))
	jq = Fn515(m, jp, bq)
	a = m.M
	if -1 < jq {
		goto bz
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bz:
	if s == 0 {
		goto q
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	js = *(*int32)(unsafe.Add(a, uint32(jr+28)))
	jt = Fn5008(m, js, s)
	a = m.M
	if -1 < jt {
		goto al
	}
	Fn4471(m, 16912141, 0)
	a = m.M
al:
	ed = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ed {
		goto q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ee
	if ee != 0 {
		goto q
	}
	Fn2323(m, s)
	a = m.M
q:
	Fn4456(m, jh)
	a = m.M
	d = d8
	goto a
bn:
	iV = Fn1790(m, dV)
	a = m.M
	bi = iV
	goto bo
bq:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = dZ
	if r == dZ {
		goto o
	}
	goto ag
by:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = ec
	if s == ec {
		goto q
	}
	goto al
am:
	kv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bF = *(*int32)(unsafe.Add(a, uint32(kv+28)))
	kw = 0
	mN = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mN
	mO = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mO
	R = -1
	eQ = b + 64
	kx = m.G0
	eR = 16
	G = kx - eR
	m.G0 = G
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 429496729644
	eS = bF + 8
	mP = *(*int64)(unsafe.Add(a, uint32(eS)))
	*(*int64)(unsafe.Add(a, uint32(G))) = mP
	bG = bF + eR
	ky = *(*int32)(unsafe.Add(a, uint32(bG)))
	kz = Fn4148(m, G, ky+1)
	a = m.M
	if kz == R {
		bH = R
		goto an
	}
	eT = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	kA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(bF+12))) = kA
	eU = *(*int32)(unsafe.Add(a, uint32(bG)))
	eV = eU + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = eV
	if eV == 0 {
		bH = R
		goto an
	}
	av = eT + eU*44
	*(*int32)(unsafe.Add(a, uint32(av))) = 33
	*(*int32)(unsafe.Add(a, uint32(av+4))) = kw
	mQ = *(*int64)(unsafe.Add(a, uint32(eQ)))
	*(*int64)(unsafe.Add(a, uint32(av+8))) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(eQ)+8))
	*(*int64)(unsafe.Add(a, uint32(av+16))) = mR
	bH = 0
an:
	m.G0 = G + 16
	if -1 < bH {
		goto bA
	}
	kB = Fn4477(m)
	a = m.M
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if kC != 1 {
		w = 0
		goto ao
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aw = *(*int32)(unsafe.Add(a, uint32(kD+28)))
	eW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eW {
		w = aw
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eW + 1
	w = aw
ao:
	bI = l0 + 48
	kE = *(*int32)(unsafe.Add(a, uint32(bI)))
	Fn4239(m, kE)
	a = m.M
	eX = l0 + 52
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	kF = *(*int32)(unsafe.Add(a, uint32(eY+8)))
	bJ = kF + -1
	if bJ < 0 {
		goto bB
	}
	kG = *(*int32)(unsafe.Add(a, uint32(eY+12)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG+bJ<<2)))
	kI = Fn928(m, kH, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI))) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	kK = Fn515(m, kJ, bJ)
	a = m.M
	if -1 < kK {
		goto bC
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bC:
	if w == 0 {
		goto r
	}
	kL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL+28)))
	kN = Fn5008(m, kM, w)
	a = m.M
	if -1 < kN {
		goto ap
	}
	Fn4471(m, 16912141, 0)
	a = m.M
ap:
	e0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e0 {
		goto r
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e1
	if e1 != 0 {
		goto r
	}
	Fn2323(m, w)
	a = m.M
r:
	Fn4456(m, kB)
	a = m.M
	d = R
	goto a
bD:
	kt = 0
	mL = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mL
	mM = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mM
	ku = Fn4173(m, l0, b+96, 19699632, 2)
	a = m.M
	if ku <= -1 {
		goto b
	}
	goto am
bs:
	kc = 0
	mH = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mH
	mI = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mI
	eF = b + 80
	kd = m.G0
	Q = kd - 16
	m.G0 = Q
	eG = Fn4235(m, l0, 19619644)
	a = m.M
	if kc <= eG {
		goto bE
	}
	eJ = -1
bF:
	m.G0 = Q + 16
	if -1 < eJ {
		goto am
	}
	kg = Fn4477(m)
	a = m.M
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if kh != 1 {
		v = 0
		goto aq
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	au = *(*int32)(unsafe.Add(a, uint32(ki+28)))
	eK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eK {
		v = au
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eK + 1
	v = au
aq:
	bD = l0 + 48
	kj = *(*int32)(unsafe.Add(a, uint32(bD)))
	Fn4239(m, kj)
	a = m.M
	eL = l0 + 52
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	kk = *(*int32)(unsafe.Add(a, uint32(eM+8)))
	bE = kk + -1
	if bE < 0 {
		goto bG
	}
	kl = *(*int32)(unsafe.Add(a, uint32(eM+12)))
	km = *(*int32)(unsafe.Add(a, uint32(kl+bE<<2)))
	kn = Fn928(m, km, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD))) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(eL)))
	kp = Fn515(m, ko, bE)
	a = m.M
	if -1 < kp {
		goto bH
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bH:
	if v == 0 {
		goto s
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq+28)))
	ks = Fn5008(m, kr, v)
	a = m.M
	if -1 < ks {
		goto ar
	}
	Fn4471(m, 16912141, 0)
	a = m.M
ar:
	eO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eO {
		goto s
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eP
	if eP != 0 {
		goto s
	}
	Fn2323(m, v)
	a = m.M
s:
	Fn4456(m, kg)
	a = m.M
	d = -1
	goto a
bv:
	jN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bu = *(*int32)(unsafe.Add(a, uint32(jN+28)))
	jO = 0
	mx = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mx
	my = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = my
	em = b + 128
	jP = m.G0
	en = 16
	E = jP - en
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 429496729644
	eo = bu + 8
	mz = *(*int64)(unsafe.Add(a, uint32(eo)))
	*(*int64)(unsafe.Add(a, uint32(E))) = mz
	bv = -1
	bw = bu + en
	jQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	jR = Fn4148(m, E, jQ+1)
	a = m.M
	if jR == bv {
		bx = bv
		goto as
	}
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	jS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(bu+12))) = jS
	eq = *(*int32)(unsafe.Add(a, uint32(bw)))
	er = eq + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = er
	if er == 0 {
		bx = bv
		goto as
	}
	aq = ep + eq*44
	*(*int32)(unsafe.Add(a, uint32(aq))) = 261
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = br
	mA = *(*int64)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(aq+8))) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(em)+8))
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = mB
	bx = 0
as:
	m.G0 = E + 16
	if bx <= -1 {
		goto b
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	by = *(*int32)(unsafe.Add(a, uint32(jT+28)))
	jU = 0
	mC = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mC
	mD = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mD
	ar = -1
	es = 1
	et = b + 112
	jV = m.G0
	eu = 16
	F = jV - eu
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 429496729644
	ev = by + 8
	mE = *(*int64)(unsafe.Add(a, uint32(ev)))
	*(*int64)(unsafe.Add(a, uint32(F))) = mE
	bz = by + eu
	jW = *(*int32)(unsafe.Add(a, uint32(bz)))
	jX = Fn4148(m, F, jW+es)
	a = m.M
	if jX == ar {
		bA = ar
		goto at
	}
	ew = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	jY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(by+12))) = jY
	ex = *(*int32)(unsafe.Add(a, uint32(bz)))
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ey
	if ey == 0 {
		bA = ar
		goto at
	}
	as = ew + ex*44
	*(*int32)(unsafe.Add(a, uint32(as))) = 57
	*(*int32)(unsafe.Add(a, uint32(as+4))) = es
	mF = *(*int64)(unsafe.Add(a, uint32(et)))
	*(*int64)(unsafe.Add(a, uint32(as+8))) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(et)+8))
	*(*int64)(unsafe.Add(a, uint32(as+16))) = mG
	bA = 0
at:
	m.G0 = F + 16
	if -1 < bA {
		goto bD
	}
	jZ = Fn4477(m)
	a = m.M
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if j0 != 1 {
		u = 0
		goto au
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	at = *(*int32)(unsafe.Add(a, uint32(j1+28)))
	ez = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ez {
		u = at
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ez + 1
	u = at
au:
	bB = l0 + 48
	j2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	Fn4239(m, j2)
	a = m.M
	eA = l0 + 52
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	j3 = *(*int32)(unsafe.Add(a, uint32(eB+8)))
	bC = j3 + -1
	if bC < 0 {
		goto bI
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(eB+12)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4+bC<<2)))
	j6 = Fn928(m, j5, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB))) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(eA)))
	j8 = Fn515(m, j7, bC)
	a = m.M
	if -1 < j8 {
		goto bJ
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bJ:
	if u == 0 {
		goto t
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9+28)))
	kb = Fn5008(m, ka, u)
	a = m.M
	if -1 < kb {
		goto av
	}
	Fn4471(m, 16912141, 0)
	a = m.M
av:
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		goto t
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		goto t
	}
	Fn2323(m, u)
	a = m.M
t:
	Fn4456(m, jZ)
	a = m.M
	d = ar
	goto a
bt:
	jz = Fn1790(m, ef)
	a = m.M
	br = jz
	goto bu
bw:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = ej
	if t == ej {
		goto p
	}
	goto ai
bI:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = eC
	if u == eC {
		goto t
	}
	goto av
bE:
	ke = Fn4261(m, l0)
	a = m.M
	mJ = *(*int64)(unsafe.Add(a, uint32(eF)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(eF)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = mK
	eH = -1
	kf = Fn5004(m, ke, 81, eG, Q)
	a = m.M
	if kf == eH {
		goto bK
	}
	eI = 0
bL:
	eJ = eI
	goto bF
bK:
	eI = eH
	goto bL
bG:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(bD))) = eN
	if v == eN {
		goto s
	}
	goto ar
bA:
	e2 = 1
	S = Fn4274(m, l0, e2)
	a = m.M
	kO = Fn4477(m)
	a = m.M
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if kP != e2 {
		x = 0
		goto aw
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ax = *(*int32)(unsafe.Add(a, uint32(kQ+28)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e3 {
		x = ax
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = e3 + 1
	x = ax
aw:
	bK = l0 + 48
	kR = *(*int32)(unsafe.Add(a, uint32(bK)))
	Fn4239(m, kR)
	a = m.M
	e4 = l0 + 52
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	kS = *(*int32)(unsafe.Add(a, uint32(e5+8)))
	bL = kS + -1
	if bL < 0 {
		goto bM
	}
	kT = *(*int32)(unsafe.Add(a, uint32(e5+12)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT+bL<<2)))
	kV = Fn928(m, kU, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK))) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(e4)))
	kX = Fn515(m, kW, bL)
	a = m.M
	if -1 < kX {
		goto bN
	}
	Fn4471(m, 16867495, 0)
	a = m.M
bN:
	if x == 0 {
		goto u
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY+28)))
	k0 = Fn5008(m, kZ, x)
	a = m.M
	if -1 < k0 {
		goto ax
	}
	Fn4471(m, 16912141, 0)
	a = m.M
ax:
	e7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e7 {
		goto u
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e8
	if e8 != 0 {
		goto u
	}
	Fn2323(m, x)
	a = m.M
u:
	Fn4456(m, kO)
	a = m.M
	if S == 0 {
		d = R
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bM = *(*int32)(unsafe.Add(a, uint32(k5+28)))
	mS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mT
	ay = -1
	e9 = b + 48
	k6 = m.G0
	fa = 16
	H = k6 - fa
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 429496729644
	fb = bM + 8
	mU = *(*int64)(unsafe.Add(a, uint32(fb)))
	*(*int64)(unsafe.Add(a, uint32(H))) = mU
	bN = bM + fa
	k7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	k8 = Fn4148(m, H, k7+1)
	a = m.M
	if k8 == ay {
		bO = ay
		goto ay
	}
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	k9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(bM+12))) = k9
	fd = *(*int32)(unsafe.Add(a, uint32(bN)))
	fe = fd + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fe
	if fe == 0 {
		bO = ay
		goto ay
	}
	az = fc + fd*44
	*(*int32)(unsafe.Add(a, uint32(az))) = 19
	*(*int32)(unsafe.Add(a, uint32(az+4))) = 0
	mV = *(*int64)(unsafe.Add(a, uint32(e9)))
	*(*int64)(unsafe.Add(a, uint32(az+8))) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(e9)+8))
	*(*int64)(unsafe.Add(a, uint32(az+16))) = mW
	bO = 0
ay:
	m.G0 = H + 16
	if bO == -1 {
		d = ay
		goto a
	}
	la = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bP = *(*int32)(unsafe.Add(a, uint32(la+28)))
	mX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mY
	aA = -1
	ff = b + 32
	lb = m.G0
	fg = 16
	I = lb - fg
	m.G0 = I
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 429496729644
	fh = bP + 8
	mZ = *(*int64)(unsafe.Add(a, uint32(fh)))
	*(*int64)(unsafe.Add(a, uint32(I))) = mZ
	bQ = bP + fg
	lc = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ld = Fn4148(m, I, lc+1)
	a = m.M
	if ld == aA {
		bR = aA
		goto az
	}
	fi = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	le = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(bP+12))) = le
	fj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	fk = fj + 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fk
	if fk == 0 {
		bR = aA
		goto az
	}
	aB = fi + fj*44
	*(*int32)(unsafe.Add(a, uint32(aB))) = 31
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = 0
	m0 = *(*int64)(unsafe.Add(a, uint32(ff)))
	*(*int64)(unsafe.Add(a, uint32(aB+8))) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(ff)+8))
	*(*int64)(unsafe.Add(a, uint32(aB+16))) = m1
	bR = 0
az:
	m.G0 = I + 16
	if bR == -1 {
		d = aA
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m3
	lf = Fn4190(m, l0, b+16, S, 0)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fm
	if fm != 0 {
		goto aA
	}
	Fn2323(m, S)
	a = m.M
aA:
	fn = -1
	if lf == fn {
		d = fn
		goto a
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = m5
	fo = 0
	lh = m.G0
	T = lh - 16
	m.G0 = T
	fp = Fn4235(m, l0, lg)
	a = m.M
	if fo <= fp {
		goto bO
	}
	fs = -1
bP:
	m.G0 = T + 16
	if fs == -1 {
		goto bQ
	}
	ft = fo
bR:
	d = ft
	goto a
bB:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(bI))) = eZ
	if w == eZ {
		goto r
	}
	goto ap
bM:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = e6
	if x == e6 {
		goto u
	}
	goto ax
bO:
	li = Fn4261(m, l0)
	a = m.M
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(T))) = m7
	fq = -1
	lj = Fn5004(m, li, 81, fp, T)
	a = m.M
	if lj == fq {
		goto bS
	}
	fr = 0
bT:
	fs = fr
	goto bP
bS:
	fr = fq
	goto bT
bQ:
	ft = -1
	goto bR
aO:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(bS))) = fx
	if y == fx {
		goto g
	}
	goto v
	goto v
}
func Fn4192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, P, b, u, v, d, n, o, Q, p, i, R, S, T, w, U int32
	var V, x, y, W, z, X, A, Y, B, Z, q, aa, c, e, r, ab int32
	var ac, C, ad, D, ae, E, af, ag, ah, ai, aj, F, f, G, k, H int32
	var ak, al, am, an, j, I, J, s, ao, K, g, L, N, ap, t, O int32
	var h int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ int64
	_ = ao
	l = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	v = *(*int32)(unsafe.Add(a, uint32(u+36)))
	if v != 0 {
		goto e
	}
	d = l
f:
	if d == 0 {
		h = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != 11 {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	o = 0
	Q = m.G0
	p = Q - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	i = Fn3324(m, 16871752, o)
	a = m.M
	if i == o {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4522(m, i, R, S, T+w, U, V+w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	m.G0 = p + 16
	h = -1
a:
	m.G0 = b + 64
	return h
e:
	d = u + v<<5 + 16
	goto f
g:
	if l3 == 0 {
		goto h
	}
	if !(2 < uint32(n)) {
		*(*int32)(unsafe.Add(a, uint32(l3))) = d
		h = l
		goto a
	}
h:
	as = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	W = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	z = W + 36
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = X + -1
	if n != 5 {
		goto i
	}
	A = l0 + 60
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + -1
i:
	B = -1
	Z = Fn4206(m, l0, l1, b+32, l2)
	a = m.M
	if Z == B {
		h = B
		goto a
	}
	q = 0
	aa = m.G0
	c = aa - 64
	m.G0 = c
	e = Fn4245(m, l0)
	a = m.M
	if e == q {
		f = q
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r != 11 {
		goto j
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	ab = Fn4243(m, l0, c, 16871752, 0)
	a = m.M
	f = ab
b:
	m.G0 = c + 64
	if f == -1 {
		h = -1
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	G = 16
	k = b + G
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	an = m.G0
	j = an - G
	m.G0 = j
	I = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	J = I + 36
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	if s < 21 {
		goto k
	}
	aG = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aH
	ao = Fn4243(m, l0, j, 16813400, 0)
	a = m.M
	t = -1
d:
	m.G0 = j + 16
	if t == -1 {
		goto l
	}
	O = 0
m:
	h = O
	goto a
j:
	if l3 == 0 {
		goto n
	}
	if !(2 < uint32(r)) {
		*(*int32)(unsafe.Add(a, uint32(l3))) = e
		f = q
		goto b
	}
n:
	ay = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aB
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn4244(m, l0, r, ac)
	a = m.M
	C = -1
	ad = Fn4206(m, l0, l1, c+32, l2)
	a = m.M
	if ad == C {
		f = C
		goto b
	}
	D = -1
	ae = Fn4192(m, l0, l1, l2, l3)
	a = m.M
	if ae == D {
		f = D
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aD
	E = -1
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aj = Fn4242(m, l0, c+16, af, ag, ah, ai)
	a = m.M
	if aj == E {
		goto o
	}
	F = 0
p:
	f = F
	goto b
o:
	F = E
	goto p
k:
	*(*int32)(unsafe.Add(a, uint32(J))) = s + 1
	K = 5
	g = I + s<<(uint(K)%32)
	*(*int32)(unsafe.Add(a, uint32(g+52))) = ak
	*(*int32)(unsafe.Add(a, uint32(g+48))) = H
	aI = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g+56))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(g+64))) = aJ
	*(*int32)(unsafe.Add(a, uint32(g+76))) = am
	*(*int32)(unsafe.Add(a, uint32(g+72))) = al
	L = 0
	if H != K {
		t = L
		goto d
	}
	N = l0 + 60
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
	t = L
	goto d
l:
	O = -1
	goto m
}
func Fn4200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cg, b, ch, ci, cj, ck, cl, cm, aI, cn, s, co, cp, aJ, cq, i int32
	var cr, cs, aK, ct, t, cu, cv, aL, cw, u, cx, aa, x, aM, cy, aN int32
	var j, aO, ab, cz, cA, aP, cB, aQ, aR, y, ac, cC, z, cD, e, aS int32
	var A, aT, cE, aU, cF, ad, aV, aW, ae, aX, cG, cH, aY, aZ, cI, B int32
	var cJ, v, a0, a1, af, cK, q, a2, a3, cL, a4, cM, C, cN, ag, a5 int32
	var a6, cO, cP, a7, cQ, cR, ah, cS, D, a8, cT, a9, k, ba, ai, cU int32
	var cV, bb, cW, bc, bd, E, aj, cX, be, cY, F, cZ, ak, bf, bg, c0 int32
	var c1, bh, c2, c3, al, c4, G, bi, c5, bj, l, bk, am, c6, c7, bl int32
	var c8, bm, bn, H, an, c9, I, da, f, bo, J, bp, db, bq, dc, ao int32
	var br, bs, ap, bt, dd, de, bu, df, aq, K, bv, dg, bw, n, bx, ar int32
	var dh, di, by, dj, bz, bA, L, as, dk, at, N, bB, dl, bC, o, bD int32
	var au, dm, dn, bE, do, bF, bG, O, av, bH, P, dp, w, bI, bJ, aw int32
	var dq, r, bK, dr, bL, Q, ds, ax, bM, bN, dt, du, bO, dv, dw, bP int32
	var dx, bQ, dy, dz, ay, R, az, bR, dA, p, bS, aA, dB, dC, bT, dD int32
	var bU, bV, S, aB, dE, T, dF, g, bW, U, bX, dG, bY, dH, aC, bZ int32
	var b0, aD, b1, dI, dJ, b2, aE, dK, d, dL, dM, dN, b3, dO, dP, b4 int32
	var dQ, b5, aF, dR, V, dS, h, b6, W, b7, dT, b8, dU, aG, b9, ca int32
	var aH, cb, dV, dW, cc, cd, c int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ce, X, ei, ej, ek, Y, el, em, en, eo, ep int64
	var eq, er, es, et, cf, Z, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE int64
	_, _, _ = cK, c4, dq
	cg = m.G0
	b = cg - 176
	m.G0 = b
	ch = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	aI = cm + 20
	cn = *(*int32)(unsafe.Add(a, uint32(aI)))
	s = cn + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = s
	if s == -1 {
		c = -1
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+28)))
	aJ = cp + 20
	cq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	i = cq + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
	if i == -1 {
		c = -1
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	aK = cs + 20
	ct = *(*int32)(unsafe.Add(a, uint32(aK)))
	t = ct + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = t
	if t == -1 {
		c = -1
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	aL = cv + 20
	cw = *(*int32)(unsafe.Add(a, uint32(aL)))
	u = cw + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = u
	if u == -1 {
		c = -1
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aa = *(*int32)(unsafe.Add(a, uint32(cx+28)))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dY
	x = -1
	aM = b + 128
	cy = m.G0
	aN = 16
	j = cy - aN
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	aO = aa + 8
	dZ = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(j))) = dZ
	ab = aa + aN
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	cA = Fn4148(m, j, cz+1)
	a = m.M
	if cA == x {
		ac = x
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = cB
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR
	if aR == 0 {
		ac = x
		goto c
	}
	y = aP + aQ*44
	*(*int32)(unsafe.Add(a, uint32(y))) = 264
	*(*int32)(unsafe.Add(a, uint32(y+4))) = i
	d0 = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(y+8))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = d1
	ac = 0
c:
	m.G0 = j + 16
	if ac == -1 {
		c = x
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	z = *(*int32)(unsafe.Add(a, uint32(cC+28)))
	cD = m.G0
	e = cD - 16
	m.G0 = e
	aS = z + 28
	A = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	aT = z + 24
	cE = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	aU = -1
	cF = Fn4148(m, e, s)
	a = m.M
	if cF == aU {
		aY = aU
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = ad
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aV
	if aV <= A {
		goto n
	}
	aW = A
	ae = ad + A<<2
o:
	*(*int32)(unsafe.Add(a, uint32(ae))) = -111
	aX = aW + 1
	cG = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if aX < cG {
		aW = aX
		ae = ae + 4
		goto o
	}
n:
	cH = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(ad+s<<2))) = cH
	aY = 0
m:
	m.G0 = e + 16
	if aY == -1 {
		c = -1
		goto a
	}
	aZ = 16
	cI = *(*int32)(unsafe.Add(a, uint32(l1+aZ)))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d3
	B = b + 112
	cJ = m.G0
	v = cJ - aZ
	m.G0 = v
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = a0 + 36
	af = *(*int32)(unsafe.Add(a, uint32(a1)))
	if af < 21 {
		goto p
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(v))) = d5
	cK = Fn4243(m, l0, v, 16813400, 0)
	a = m.M
	a2 = -1
q:
	m.G0 = v + 16
	if a2 == -1 {
		c = -1
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a3 == 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cL == 0 {
		goto d
	}
	a4 = -1
	cM = Fn4201(m, l0, l1)
	a = m.M
	if cM == a4 {
		c = a4
		goto a
	}
b:
	cR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ah = *(*int32)(unsafe.Add(a, uint32(cR+28)))
	cS = 0
	d8 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d8
	d9 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d9
	D = -1
	a8 = b + 96
	cT = m.G0
	a9 = 16
	k = cT - a9
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	ba = ah + 8
	ea = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ea
	ai = ah + a9
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	cV = Fn4148(m, k, cU+1)
	a = m.M
	if cV == D {
		aj = D
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	cW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = cW
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd
	if bd == 0 {
		aj = D
		goto e
	}
	E = bb + bc*44
	*(*int32)(unsafe.Add(a, uint32(E))) = 262
	*(*int32)(unsafe.Add(a, uint32(E+4))) = cS
	eb = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(E+8))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	*(*int64)(unsafe.Add(a, uint32(E+16))) = ec
	aj = 0
e:
	m.G0 = k + 16
	if aj == -1 {
		c = D
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	be = cX + 36
	cY = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cY + -1
	F = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if F == 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if cZ < 1 {
		goto f
	}
	ak = F + 8
	bf = 0
r:
	bg = -1
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	c1 = Fn4179(m, l0, c0)
	a = m.M
	if c1 == bg {
		c = bg
		goto a
	}
	bh = bf + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if bh < c2 {
		ak = ak + 4
		bf = bh
		goto r
	}
f:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	al = *(*int32)(unsafe.Add(a, uint32(c3+28)))
	c4 = 0
	ed = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ed
	ee = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ee
	G = -1
	bi = b + 80
	c5 = m.G0
	bj = 16
	l = c5 - bj
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	bk = al + 8
	ef = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ef
	am = al + bj
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	c7 = Fn4148(m, l, c6+1)
	a = m.M
	if c7 == G {
		an = G
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(al+12))) = c8
	bm = *(*int32)(unsafe.Add(a, uint32(am)))
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bn
	if bn == 0 {
		an = G
		goto g
	}
	H = bl + bm*44
	*(*int32)(unsafe.Add(a, uint32(H))) = 260
	*(*int32)(unsafe.Add(a, uint32(H+4))) = t
	eg = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(H+8))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(H+16))) = eh
	an = 0
g:
	m.G0 = l + 16
	if an == -1 {
		c = G
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	I = *(*int32)(unsafe.Add(a, uint32(c9+28)))
	da = m.G0
	f = da - 16
	m.G0 = f
	bo = I + 28
	J = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	bp = I + 24
	db = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	bq = -1
	dc = Fn4148(m, f, i)
	a = m.M
	if dc == bq {
		bu = bq
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ao
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(bo))) = br
	if br <= J {
		goto t
	}
	bs = J
	ap = ao + J<<2
u:
	*(*int32)(unsafe.Add(a, uint32(ap))) = -111
	bt = bs + 1
	dd = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if bt < dd {
		bs = bt
		ap = ap + 4
		goto u
	}
t:
	de = *(*int32)(unsafe.Add(a, uint32(I+16)))
	*(*int32)(unsafe.Add(a, uint32(ao+i<<2))) = de
	bu = 0
s:
	m.G0 = f + 16
	if bu == -1 {
		c = -1
		goto a
	}
	ce = -1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	df = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aq = *(*int32)(unsafe.Add(a, uint32(df+28)))
	X = -1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	K = -1
	bv = b + 64
	dg = m.G0
	bw = 16
	n = dg - bw
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	bx = aq + 8
	ei = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(n))) = ei
	ar = aq + bw
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	di = Fn4148(m, n, dh+1)
	a = m.M
	if di == K {
		as = K
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = dj
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA
	if bA == 0 {
		as = K
		goto h
	}
	L = by + bz*44
	*(*int32)(unsafe.Add(a, uint32(L))) = 263
	*(*int32)(unsafe.Add(a, uint32(L+4))) = u
	ej = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(L+8))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(L+16))) = ek
	as = 0
h:
	m.G0 = n + 16
	if as == -1 {
		c = K
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	at = *(*int32)(unsafe.Add(a, uint32(dk+28)))
	Y = -1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	N = -1
	bB = b + 48
	dl = m.G0
	bC = 16
	o = dl - bC
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	bD = at + 8
	el = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(o))) = el
	au = at + bC
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	dn = Fn4148(m, o, dm+1)
	a = m.M
	if dn == N {
		av = N
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	do = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(at+12))) = do
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bG
	if bG == 0 {
		av = N
		goto i
	}
	O = bE + bF*44
	*(*int32)(unsafe.Add(a, uint32(O))) = 30
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 0
	em = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(O+8))) = em
	en = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(O+16))) = en
	av = 0
i:
	m.G0 = o + 16
	if av == -1 {
		c = N
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ep
	bH = -1
	P = b + 32
	dp = m.G0
	w = dp - 16
	m.G0 = w
	bI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bJ = bI + 36
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if aw < 21 {
		goto v
	}
	eq = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(w))) = er
	dq = Fn4243(m, l0, w, 16813400, 0)
	a = m.M
	bL = -1
w:
	m.G0 = w + 16
	if bL == -1 {
		c = bH
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if Q == 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ds < 1 {
		goto j
	}
	ax = Q + 8
	bM = 0
x:
	bN = -1
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	du = Fn4179(m, l0, dt)
	a = m.M
	if du == bN {
		c = bN
		goto a
	}
	bO = bM + 1
	dv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bO < dv {
		ax = ax + 4
		bM = bO
		goto x
	}
j:
	dw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bP = dw + 36
	dx = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = dx + -1
	bQ = l0 + 60
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dy + -1
	cf = -1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	dz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ay = *(*int32)(unsafe.Add(a, uint32(dz+28)))
	Z = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	R = -1
	az = 16
	bR = b + az
	dA = m.G0
	p = dA - az
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	bS = ay + 8
	eu = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(p))) = eu
	aA = ay + az
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	dC = Fn4148(m, p, dB+1)
	a = m.M
	if dC == R {
		aB = R
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	dD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = dD
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	bV = bU + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bV
	if bV == 0 {
		aB = R
		goto k
	}
	S = bT + bU*44
	*(*int32)(unsafe.Add(a, uint32(S))) = 104
	*(*int32)(unsafe.Add(a, uint32(S+4))) = 0
	ev = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(S+8))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(S+16))) = ew
	aB = 0
k:
	m.G0 = p + 16
	if aB == -1 {
		c = R
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	T = *(*int32)(unsafe.Add(a, uint32(dE+28)))
	dF = m.G0
	g = dF - 16
	m.G0 = g
	bW = T + 28
	U = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	bX = T + 24
	dG = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	bY = -1
	dH = Fn4148(m, g, u)
	a = m.M
	if dH == bY {
		b2 = bY
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aC
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bZ
	if bZ <= U {
		goto z
	}
	b0 = U
	aD = aC + U<<2
A:
	*(*int32)(unsafe.Add(a, uint32(aD))) = -111
	b1 = b0 + 1
	dI = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if b1 < dI {
		b0 = b1
		aD = aD + 4
		goto A
	}
z:
	dJ = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(aC+u<<2))) = dJ
	b2 = 0
y:
	m.G0 = g + 16
	if b2 == -1 {
		c = -1
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ey
	aE = -1
	dK = m.G0
	d = dK - 48
	m.G0 = d
	dL = Fn4261(m, l0)
	a = m.M
	ez = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eA
	dM = Fn5004(m, dL, 57, 3, d+32)
	a = m.M
	if dM == aE {
		aF = aE
		goto l
	}
	dN = Fn4261(m, l0)
	a = m.M
	eB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eC
	b3 = -1
	dO = Fn5004(m, dN, 27, 0, d+16)
	a = m.M
	if dO == b3 {
		aF = b3
		goto l
	}
	dP = Fn4261(m, l0)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = eE
	b4 = -1
	dQ = Fn5004(m, dP, 104, 1, d)
	a = m.M
	if dQ == b4 {
		goto B
	}
	b5 = 0
C:
	aF = b5
l:
	m.G0 = d + 48
	if aF == -1 {
		c = aE
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	V = *(*int32)(unsafe.Add(a, uint32(dR+28)))
	dS = m.G0
	h = dS - 16
	m.G0 = h
	b6 = V + 28
	W = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	b7 = V + 24
	dT = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dT
	b8 = -1
	dU = Fn4148(m, h, t)
	a = m.M
	if dU == b8 {
		cc = b8
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aG
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b9
	if b9 <= W {
		goto E
	}
	ca = W
	aH = aG + W<<2
F:
	*(*int32)(unsafe.Add(a, uint32(aH))) = -111
	cb = ca + 1
	dV = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if cb < dV {
		ca = cb
		aH = aH + 4
		goto F
	}
E:
	dW = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(aG+t<<2))) = dW
	cc = 0
D:
	m.G0 = h + 16
	if cc == -1 {
		goto G
	}
	cd = 0
H:
	c = cd
a:
	m.G0 = b + 176
	return c
p:
	*(*int32)(unsafe.Add(a, uint32(a1))) = af + 1
	q = a0 + af<<5
	*(*int32)(unsafe.Add(a, uint32(q+52))) = s
	*(*int32)(unsafe.Add(a, uint32(q+48))) = 4
	d6 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(q+56))) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(q+64))) = d7
	*(*int32)(unsafe.Add(a, uint32(q+76))) = cI
	*(*int32)(unsafe.Add(a, uint32(q+72))) = i
	a2 = 0
	goto q
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C == 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if cN < 1 {
		goto b
	}
	ag = C + 8
	a5 = 0
I:
	a6 = -1
	cO = *(*int32)(unsafe.Add(a, uint32(ag)))
	cP = Fn4179(m, l0, cO)
	a = m.M
	if cP == a6 {
		c = a6
		goto a
	}
	a7 = a5 + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if a7 < cQ {
		ag = ag + 4
		a5 = a7
		goto I
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aw + 1
	r = bI + aw<<5
	*(*int32)(unsafe.Add(a, uint32(r+52))) = i
	*(*int32)(unsafe.Add(a, uint32(r+48))) = 5
	es = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(r+56))) = es
	et = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(r+64))) = et
	*(*int32)(unsafe.Add(a, uint32(r+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+72))) = bH
	bK = l0 + 60
	dr = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = dr + 1
	bL = 0
	goto w
B:
	b5 = b4
	goto C
G:
	cd = -1
	goto H
}
func Fn4201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gi, b, gj, gk, gl, gm, gn, gp, cw, gq, P, gr, gs, cx, gt, Q int32
	var gu, gv, cy, gw, p, gx, gy, cz, gz, R, gA, ba, ab, cA, gB, cB int32
	var q, cC, bb, gC, gD, cD, gE, cE, cF, ac, bc, gF, ad, gG, f, cG int32
	var ae, cH, gH, cI, gI, bd, cJ, cK, be, cL, gJ, gK, cM, cN, af, gL int32
	var S, cO, cP, bf, gM, J, cQ, ag, gN, bg, cR, cS, gO, gP, cT, gQ int32
	var gR, cU, gS, gT, bh, gU, ah, cV, gV, cW, r, cX, bi, gW, gX, cY int32
	var gY, cZ, c0, ai, bj, aj, gZ, bk, c1, c2, g0, g1, c3, g2, g3, bl int32
	var g4, ak, c4, g5, c5, s, c6, bm, g6, g7, c7, g8, c8, c9, al, bn int32
	var da, g9, am, ha, an, hb, g, db, ao, dc, hc, dd, hd, bo, de, df int32
	var bp, dg, he, hf, dh, hg, bq, hh, ap, di, hi, dj, t, dk, br, hj int32
	var hk, dl, hl, dm, dn, aq, bs, hm, bt, hn, ar, do, ho, dp, u, dq int32
	var bu, hp, hq, dr, hr, ds, dt, as, bv, bw, at, hs, T, du, dv, bx int32
	var ht, K, dw, au, dx, hu, h, hv, hw, hx, hy, dy, hz, by, hA, bz int32
	var U, hB, hC, hD, dz, hE, hF, dA, dB, hG, hH, dC, hI, V, dD, dE int32
	var hJ, hK, bA, av, dF, hL, dG, v, dH, bB, hM, hN, dI, hO, dJ, dK int32
	var aw, bC, hP, bD, ax, dL, hQ, dM, w, dN, bE, hR, hS, dO, hT, dP int32
	var dQ, ay, bF, x, hU, hV, hW, dR, hX, e, dS, hY, hZ, dT, h0, W int32
	var h1, dU, h2, h3, bG, az, dV, h4, dW, y, dX, bH, h5, h6, dY, h7 int32
	var dZ, d0, aA, bI, h8, aB, h9, i, d1, aC, d2, ia, d3, ib, bJ, d4 int32
	var d5, bK, d6, ic, id, d7, ie, d8, aD, ig, X, d9, ea, bL, ih, L int32
	var eb, aE, ii, bM, ec, ed, ij, ik, ee, il, im, ef, in, io, bN, ip int32
	var aF, eg, iq, eh, z, ei, bO, ir, is, ej, it, ek, el, aG, bP, iu int32
	var bQ, iv, aH, em, iw, en, A, eo, bR, ix, iy, ep, iz, eq, er, aI int32
	var bS, iA, bT, iB, aJ, es, iC, et, B, eu, bU, iD, iE, ev, iF, ew int32
	var ex, aK, bV, iG, ey, iH, Y, ez, iI, eA, iJ, eB, eC, iK, iL, eD int32
	var iM, iN, iO, eE, iP, iQ, bW, iR, aL, eF, iS, eG, C, eH, bX, iT int32
	var iU, eI, iV, eJ, eK, aM, bY, iW, aN, iX, j, eL, aO, eM, iY, eN int32
	var iZ, bZ, eO, eP, b0, eQ, i0, i1, eR, i2, eS, i3, Z, eT, i4, eU int32
	var i5, eV, eW, i6, i7, eX, i8, i9, ja, eY, jb, jc, b1, jd, aP, eZ int32
	var e0, je, e1, D, e2, b2, jf, jg, e3, jh, e4, e5, aQ, b3, e6, ji int32
	var b4, aR, e7, jj, e8, E, e9, b5, jk, jl, fa, jm, fb, fc, aS, b6 int32
	var jn, aT, jo, k, fd, aU, fe, jp, ff, jq, b7, fg, fh, b8, fi, jr int32
	var js, fj, fk, aV, jt, aa, fl, fm, b9, ju, N, fn, aW, jv, ca, fo int32
	var fp, jw, jx, fq, jy, jz, fr, jA, jB, cb, jC, aX, fs, jD, ft, F int32
	var fu, cc, jE, jF, fv, jG, fw, fx, aY, cd, jH, ce, jI, aZ, fy, jJ int32
	var fz, G, fA, cf, jK, jL, fB, jM, fC, fD, a0, cg, jN, ch, jO, a1 int32
	var fE, jP, fF, H, fG, ci, jQ, jR, fH, jS, fI, fJ, a2, cj, jT, a3 int32
	var jU, l, fK, a4, fL, jV, fM, jW, ck, fN, fO, cl, fP, jX, jY, fQ int32
	var fR, fS, jZ, fT, j0, j1, cm, j2, fU, j3, fV, I, fW, cn, co, j4 int32
	var j5, fX, j6, fY, fZ, a5, cp, j7, a6, j8, n, f0, a7, f1, j9, f2 int32
	var ka, cq, f3, f4, cr, f5, kb, kc, f6, kd, cs, O, ke, d, kf, kg int32
	var kh, f7, ki, kj, f8, kk, f9, ct, kl, a8, km, o, ga, a9, gb, kn int32
	var gc, ko, cu, gd, ge, cv, gf, kp, kq, gg, gh, c int32
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG int64
	var kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW int64
	var kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc int64
	var ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls int64
	var lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI int64
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int64
	var lZ, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg int64
	var mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw int64
	var mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = gM, g4, hh, ht, ih, iL, iO, iR, i7, ja, jd, ju, jO, kd
	gi = m.G0
	b = gi - 528
	m.G0 = b
	gj = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+28)))
	cw = gp + 20
	gq = *(*int32)(unsafe.Add(a, uint32(cw)))
	P = gq + 1
	*(*int32)(unsafe.Add(a, uint32(cw))) = P
	if P == -1 {
		c = -1
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+28)))
	cx = gs + 20
	gt = *(*int32)(unsafe.Add(a, uint32(cx)))
	Q = gt + 1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Q
	if Q == -1 {
		c = -1
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu+28)))
	cy = gv + 20
	gw = *(*int32)(unsafe.Add(a, uint32(cy)))
	p = gw + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = p
	if p == -1 {
		c = -1
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+28)))
	cz = gy + 20
	gz = *(*int32)(unsafe.Add(a, uint32(cz)))
	R = gz + 1
	*(*int32)(unsafe.Add(a, uint32(cz))) = R
	if R == -1 {
		c = -1
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ba = *(*int32)(unsafe.Add(a, uint32(gA+28)))
	kr = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ks
	ab = -1
	cA = b + 480
	gB = m.G0
	cB = 16
	q = gB - cB
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
	cC = ba + 8
	kt = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(q))) = kt
	bb = ba + cB
	gC = *(*int32)(unsafe.Add(a, uint32(bb)))
	gD = Fn4148(m, q, gC+1)
	a = m.M
	if gD == ab {
		bc = ab
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	gE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = gE
	cE = *(*int32)(unsafe.Add(a, uint32(bb)))
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cF
	if cF == 0 {
		bc = ab
		goto c
	}
	ac = cD + cE*44
	*(*int32)(unsafe.Add(a, uint32(ac))) = 264
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = Q
	ku = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(ac+8))) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	*(*int64)(unsafe.Add(a, uint32(ac+16))) = kv
	bc = 0
c:
	m.G0 = q + 16
	if bc == -1 {
		c = ab
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ad = *(*int32)(unsafe.Add(a, uint32(gF+28)))
	gG = m.G0
	f = gG - 16
	m.G0 = f
	cG = ad + 28
	ae = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ae
	cH = ad + 24
	gH = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(f))) = gH
	cI = -1
	gI = Fn4148(m, f, P)
	a = m.M
	if gI == cI {
		cM = cI
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bd
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cJ
	if cJ <= ae {
		goto C
	}
	cK = ae
	be = bd + ae<<2
D:
	*(*int32)(unsafe.Add(a, uint32(be))) = -111
	cL = cK + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if cL < gJ {
		cK = cL
		be = be + 4
		goto D
	}
C:
	gK = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	*(*int32)(unsafe.Add(a, uint32(bd+P<<2))) = gK
	cM = 0
B:
	m.G0 = f + 16
	if cM == -1 {
		c = -1
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kx
	cN = -1
	af = b + 464
	gL = m.G0
	S = gL - 16
	m.G0 = S
	cO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cP = cO + 36
	bf = *(*int32)(unsafe.Add(a, uint32(cP)))
	if bf < 21 {
		goto E
	}
	ky = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(S))) = kz
	gM = Fn4243(m, l0, S, 16813400, 0)
	a = m.M
	cQ = -1
F:
	m.G0 = S + 16
	if cQ == -1 {
		c = cN
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ag == 0 {
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if gN < 1 {
		goto d
	}
	bg = ag + 8
	cR = 0
G:
	cS = -1
	gO = *(*int32)(unsafe.Add(a, uint32(bg)))
	gP = Fn4179(m, l0, gO)
	a = m.M
	if gP == cS {
		c = cS
		goto a
	}
	cT = cR + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cT < gQ {
		bg = bg + 4
		cR = cT
		goto G
	}
d:
	gR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cU = gR + 36
	gS = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = gS + -1
	gT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bh = *(*int32)(unsafe.Add(a, uint32(gT+28)))
	gU = 0
	kC = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kC
	kD = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kD
	ah = -1
	cV = b + 448
	gV = m.G0
	cW = 16
	r = gV - cW
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
	cX = bh + 8
	kE = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(r))) = kE
	bi = bh + cW
	gW = *(*int32)(unsafe.Add(a, uint32(bi)))
	gX = Fn4148(m, r, gW+1)
	a = m.M
	if gX == ah {
		bj = ah
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	gY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(bh+12))) = gY
	cZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	c0 = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = c0
	if c0 == 0 {
		bj = ah
		goto e
	}
	ai = cY + cZ*44
	*(*int32)(unsafe.Add(a, uint32(ai))) = 262
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = gU
	kF = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(ai+8))) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(cV)+8))
	*(*int64)(unsafe.Add(a, uint32(ai+16))) = kG
	bj = 0
e:
	m.G0 = r + 16
	if bj == -1 {
		c = ah
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aj == 0 {
		goto f
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if gZ < 1 {
		goto f
	}
	bk = aj + 8
	c1 = 0
H:
	c2 = -1
	g0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	g1 = Fn4179(m, l0, g0)
	a = m.M
	if g1 == c2 {
		c = c2
		goto a
	}
	c3 = c1 + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if c3 < g2 {
		bk = bk + 4
		c1 = c3
		goto H
	}
f:
	g3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bl = *(*int32)(unsafe.Add(a, uint32(g3+28)))
	g4 = 0
	kH = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kH
	kI = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kI
	ak = -1
	c4 = b + 432
	g5 = m.G0
	c5 = 16
	s = g5 - c5
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 429496729644
	c6 = bl + 8
	kJ = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(s))) = kJ
	bm = bl + c5
	g6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	g7 = Fn4148(m, s, g6+1)
	a = m.M
	if g7 == ak {
		bn = ak
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	g8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(bl+12))) = g8
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = c9
	if c9 == 0 {
		bn = ak
		goto g
	}
	al = c7 + c8*44
	*(*int32)(unsafe.Add(a, uint32(al))) = 260
	*(*int32)(unsafe.Add(a, uint32(al+4))) = p
	kK = *(*int64)(unsafe.Add(a, uint32(c4)))
	*(*int64)(unsafe.Add(a, uint32(al+8))) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(c4)+8))
	*(*int64)(unsafe.Add(a, uint32(al+16))) = kL
	bn = 0
g:
	m.G0 = s + 16
	if bn == -1 {
		c = ak
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if da == 0 {
		am = 0
		goto I
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(da)))
	am = g9
I:
	ha = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	an = *(*int32)(unsafe.Add(a, uint32(ha+28)))
	hb = m.G0
	g = hb - 16
	m.G0 = g
	db = an + 28
	ao = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ao
	dc = an + 24
	hc = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = hc
	dd = -1
	hd = Fn4148(m, g, Q)
	a = m.M
	if hd == dd {
		dh = dd
		goto J
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bo
	de = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(db))) = de
	if de <= ao {
		goto K
	}
	df = ao
	bp = bo + ao<<2
L:
	*(*int32)(unsafe.Add(a, uint32(bp))) = -111
	dg = df + 1
	he = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if dg < he {
		df = dg
		bp = bp + 4
		goto L
	}
K:
	hf = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(bo+Q<<2))) = hf
	dh = 0
J:
	m.G0 = g + 16
	if dh == -1 {
		c = -1
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bq = *(*int32)(unsafe.Add(a, uint32(hg+28)))
	hh = 0
	kM = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kM
	kN = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kN
	ap = -1
	di = b + 416
	hi = m.G0
	dj = 16
	t = hi - dj
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 429496729644
	dk = bq + 8
	kO = *(*int64)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(t))) = kO
	br = bq + dj
	hj = *(*int32)(unsafe.Add(a, uint32(br)))
	hk = Fn4148(m, t, hj+1)
	a = m.M
	if hk == ap {
		bs = ap
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	hl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(bq+12))) = hl
	dm = *(*int32)(unsafe.Add(a, uint32(br)))
	dn = dm + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = dn
	if dn == 0 {
		bs = ap
		goto h
	}
	aq = dl + dm*44
	*(*int32)(unsafe.Add(a, uint32(aq))) = 263
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = R
	kP = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(aq+8))) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(di)+8))
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = kQ
	bs = 0
h:
	m.G0 = t + 16
	if bs == -1 {
		c = ap
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bt = *(*int32)(unsafe.Add(a, uint32(hm+28)))
	hn = 0
	kR = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kR
	kS = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kS
	ar = -1
	do = b + 400
	ho = m.G0
	dp = 16
	u = ho - dp
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 429496729644
	dq = bt + 8
	kT = *(*int64)(unsafe.Add(a, uint32(dq)))
	*(*int64)(unsafe.Add(a, uint32(u))) = kT
	bu = bt + dp
	hp = *(*int32)(unsafe.Add(a, uint32(bu)))
	hq = Fn4148(m, u, hp+1)
	a = m.M
	if hq == ar {
		bv = ar
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	hr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(bt+12))) = hr
	ds = *(*int32)(unsafe.Add(a, uint32(bu)))
	dt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dt
	if dt == 0 {
		bv = ar
		goto i
	}
	as = dr + ds*44
	*(*int32)(unsafe.Add(a, uint32(as))) = 30
	*(*int32)(unsafe.Add(a, uint32(as+4))) = hn
	kU = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(as+8))) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(do)+8))
	*(*int64)(unsafe.Add(a, uint32(as+16))) = kV
	bv = 0
i:
	m.G0 = u + 16
	if bv == -1 {
		c = ar
		goto a
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kX
	bw = -1
	at = b + 384
	hs = m.G0
	T = hs - 16
	m.G0 = T
	du = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dv = du + 36
	bx = *(*int32)(unsafe.Add(a, uint32(dv)))
	if bx < 21 {
		goto M
	}
	kY = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(T))) = kZ
	ht = Fn4243(m, l0, T, 16813400, 0)
	a = m.M
	dw = -1
N:
	m.G0 = T + 16
	if dw == -1 {
		c = bw
		goto a
	}
	if am < 1 {
		goto j
	}
	au = 0
O:
	dx = 8
	hu = *(*int32)(unsafe.Add(a, uint32(l1+dx)))
	h = *(*int32)(unsafe.Add(a, uint32(hu+au<<2+dx)))
	hv = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hy
	dy = h + 4
	hz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if hz != 0 {
		goto k
	}
	if am+-1 <= au {
		goto k
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = k3
	by = 0
	hA = m.G0
	bz = hA - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = by
	U = Fn3324(m, 16785766, by)
	a = m.M
	if U == by {
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l0)))
	hC = *(*int32)(unsafe.Add(a, uint32(b)))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dz = 1
	hE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4522(m, U, hB, hC, hD+dz, hE, hF+dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dA {
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dB
	if dB != 0 {
		goto b
	}
	Fn2323(m, U)
	a = m.M
b:
	m.G0 = bz + 16
	c = -1
a:
	m.G0 = b + 528
	return c
E:
	*(*int32)(unsafe.Add(a, uint32(cP))) = bf + 1
	J = cO + bf<<5
	*(*int32)(unsafe.Add(a, uint32(J+52))) = P
	*(*int32)(unsafe.Add(a, uint32(J+48))) = 3
	kA = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(J+56))) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(J+64))) = kB
	*(*int32)(unsafe.Add(a, uint32(J+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(J+72))) = cN
	cQ = 0
	goto F
M:
	*(*int32)(unsafe.Add(a, uint32(dv))) = bx + 1
	K = du + bx<<5
	*(*int32)(unsafe.Add(a, uint32(K+52))) = bw
	*(*int32)(unsafe.Add(a, uint32(K+48))) = 10
	k0 = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(K+56))) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(K+64))) = k1
	*(*int32)(unsafe.Add(a, uint32(K+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(K+72))) = bw
	dw = 0
	goto N
j:
	fS = -1
	jZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fT = jZ + 36
	j0 = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = j0 + fS
	j1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cm = *(*int32)(unsafe.Add(a, uint32(j1+28)))
	j2 = 0
	my = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = my
	mz = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mz
	fU = b + 32
	j3 = m.G0
	fV = 16
	I = j3 - fV
	m.G0 = I
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 429496729644
	fW = cm + 8
	mA = *(*int64)(unsafe.Add(a, uint32(fW)))
	*(*int64)(unsafe.Add(a, uint32(I))) = mA
	cn = -1
	co = cm + fV
	j4 = *(*int32)(unsafe.Add(a, uint32(co)))
	j5 = Fn4148(m, I, j4+1)
	a = m.M
	if j5 == cn {
		cp = cn
		goto l
	}
	fX = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX
	j6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(cm+12))) = j6
	fY = *(*int32)(unsafe.Add(a, uint32(co)))
	fZ = fY + 1
	*(*int32)(unsafe.Add(a, uint32(co))) = fZ
	if fZ == 0 {
		cp = cn
		goto l
	}
	a5 = fX + fY*44
	*(*int32)(unsafe.Add(a, uint32(a5))) = 104
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = j2
	mB = *(*int64)(unsafe.Add(a, uint32(fU)))
	*(*int64)(unsafe.Add(a, uint32(a5+8))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(fU)+8))
	*(*int64)(unsafe.Add(a, uint32(a5+16))) = mC
	cp = 0
l:
	m.G0 = I + 16
	if cp == -1 {
		c = fS
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j7+28)))
	j8 = m.G0
	n = j8 - 16
	m.G0 = n
	f0 = a6 + 28
	a7 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a7
	f1 = a6 + 24
	j9 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = j9
	f2 = -1
	ka = Fn4148(m, n, R)
	a = m.M
	if ka == f2 {
		f6 = f2
		goto P
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cq
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f3
	if f3 <= a7 {
		goto Q
	}
	f4 = a7
	cr = cq + a7<<2
R:
	*(*int32)(unsafe.Add(a, uint32(cr))) = -111
	f5 = f4 + 1
	kb = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	if f5 < kb {
		f4 = f5
		cr = cr + 4
		goto R
	}
Q:
	kc = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	*(*int32)(unsafe.Add(a, uint32(cq+R<<2))) = kc
	f6 = 0
P:
	m.G0 = n + 16
	if f6 == -1 {
		c = -1
		goto a
	}
	kd = 0
	mD = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mD
	mE = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mE
	cs = -1
	O = b + 16
	ke = m.G0
	d = ke - 48
	m.G0 = d
	kf = Fn4261(m, l0)
	a = m.M
	mF = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = mG
	kg = Fn5004(m, kf, 57, 3, d+32)
	a = m.M
	if kg == cs {
		ct = cs
		goto m
	}
	kh = Fn4261(m, l0)
	a = m.M
	mH = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = mI
	f7 = -1
	ki = Fn5004(m, kh, 27, 0, d+16)
	a = m.M
	if ki == f7 {
		ct = f7
		goto m
	}
	kj = Fn4261(m, l0)
	a = m.M
	mJ = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(d))) = mK
	f8 = -1
	kk = Fn5004(m, kj, 104, 1, d)
	a = m.M
	if kk == f8 {
		goto S
	}
	f9 = 0
T:
	ct = f9
m:
	m.G0 = d + 48
	if ct == -1 {
		c = cs
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a8 = *(*int32)(unsafe.Add(a, uint32(kl+28)))
	km = m.G0
	o = km - 16
	m.G0 = o
	ga = a8 + 28
	a9 = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a9
	gb = a8 + 24
	kn = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(o))) = kn
	gc = -1
	ko = Fn4148(m, o, p)
	a = m.M
	if ko == gc {
		gg = gc
		goto U
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = cu
	gd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gd
	if gd <= a9 {
		goto V
	}
	ge = a9
	cv = cu + a9<<2
W:
	*(*int32)(unsafe.Add(a, uint32(cv))) = -111
	gf = ge + 1
	kp = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	if gf < kp {
		ge = gf
		cv = cv + 4
		goto W
	}
V:
	kq = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	*(*int32)(unsafe.Add(a, uint32(cu+p<<2))) = kq
	gg = 0
U:
	m.G0 = o + 16
	if gg == -1 {
		goto X
	}
	gh = 0
Y:
	c = gh
	goto a
k:
	hG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG+28)))
	dC = hH + 20
	hI = *(*int32)(unsafe.Add(a, uint32(dC)))
	V = hI + 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = V
	if V == -1 {
		c = -1
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dy)))
	if dD == 0 {
		goto Z
	}
	dE = -1
	hJ = Fn4150(m, l0, dD)
	a = m.M
	if hJ == dE {
		c = dE
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bA = *(*int32)(unsafe.Add(a, uint32(hK+28)))
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k5
	av = -1
	dF = b + 368
	hL = m.G0
	dG = 16
	v = hL - dG
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 429496729644
	dH = bA + 8
	k6 = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(v))) = k6
	bB = bA + dG
	hM = *(*int32)(unsafe.Add(a, uint32(bB)))
	hN = Fn4148(m, v, hM+1)
	a = m.M
	if hN == av {
		bC = av
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	hO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(bA+12))) = hO
	dJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	dK = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dK
	if dK == 0 {
		bC = av
		goto n
	}
	aw = dI + dJ*44
	*(*int32)(unsafe.Add(a, uint32(aw))) = 6
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = 0
	k7 = *(*int64)(unsafe.Add(a, uint32(dF)))
	*(*int64)(unsafe.Add(a, uint32(aw+8))) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(dF)+8))
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = k8
	bC = 0
n:
	m.G0 = v + 16
	if bC == -1 {
		c = av
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bD = *(*int32)(unsafe.Add(a, uint32(hP+28)))
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = la
	ax = -1
	dL = b + 352
	hQ = m.G0
	dM = 16
	w = hQ - dM
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	dN = bD + 8
	lb = *(*int64)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(w))) = lb
	bE = bD + dM
	hR = *(*int32)(unsafe.Add(a, uint32(bE)))
	hS = Fn4148(m, w, hR+1)
	a = m.M
	if hS == ax {
		bF = ax
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	hT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(bD+12))) = hT
	dP = *(*int32)(unsafe.Add(a, uint32(bE)))
	dQ = dP + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dQ
	if dQ == 0 {
		bF = ax
		goto o
	}
	ay = dO + dP*44
	*(*int32)(unsafe.Add(a, uint32(ay))) = 99
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = V
	lc = *(*int64)(unsafe.Add(a, uint32(dL)))
	*(*int64)(unsafe.Add(a, uint32(ay+8))) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(dL)+8))
	*(*int64)(unsafe.Add(a, uint32(ay+16))) = ld
	bF = 0
o:
	m.G0 = w + 16
	if bF == -1 {
		c = ax
		goto a
	}
Z:
	x = h + 8
	hU = *(*int32)(unsafe.Add(a, uint32(x)))
	hV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV+28)))
	dR = hW + 20
	hX = *(*int32)(unsafe.Add(a, uint32(dR)))
	e = hX + 1
	*(*int32)(unsafe.Add(a, uint32(dR))) = e
	if hU == 0 {
		goto aa
	}
	dS = -1
	if e == dS {
		c = dS
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY+28)))
	dT = hZ + 20
	h0 = *(*int32)(unsafe.Add(a, uint32(dT)))
	W = h0 + 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = W
	if W == -1 {
		c = -1
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(x)))
	le = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lf
	dU = -1
	h2 = Fn4173(m, l0, b+336, h1, 2)
	a = m.M
	if h2 == dU {
		c = dU
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bG = *(*int32)(unsafe.Add(a, uint32(h3+28)))
	lg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lh
	az = -1
	dV = b + 320
	h4 = m.G0
	dW = 16
	y = h4 - dW
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 429496729644
	dX = bG + 8
	li = *(*int64)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(y))) = li
	bH = bG + dW
	h5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	h6 = Fn4148(m, y, h5+1)
	a = m.M
	if h6 == az {
		bI = az
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	h7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(bG+12))) = h7
	dZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	d0 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = d0
	if d0 == 0 {
		bI = az
		goto p
	}
	aA = dY + dZ*44
	*(*int32)(unsafe.Add(a, uint32(aA))) = 263
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = e
	lj = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(aA+8))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	*(*int64)(unsafe.Add(a, uint32(aA+16))) = lk
	bI = 0
p:
	m.G0 = y + 16
	if bI == -1 {
		c = az
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aB = *(*int32)(unsafe.Add(a, uint32(h8+28)))
	h9 = m.G0
	i = h9 - 16
	m.G0 = i
	d1 = aB + 28
	aC = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aC
	d2 = aB + 24
	ia = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ia
	d3 = -1
	ib = Fn4148(m, i, W)
	a = m.M
	if ib == d3 {
		d7 = d3
		goto ab
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bJ
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d4
	if d4 <= aC {
		goto ac
	}
	d5 = aC
	bK = bJ + aC<<2
ad:
	*(*int32)(unsafe.Add(a, uint32(bK))) = -111
	d6 = d5 + 1
	ic = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if d6 < ic {
		d5 = d6
		bK = bK + 4
		goto ad
	}
ac:
	id = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	*(*int32)(unsafe.Add(a, uint32(bJ+W<<2))) = id
	d7 = 0
ab:
	m.G0 = i + 16
	if d7 == -1 {
		c = -1
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(x)))
	ll = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lm
	d8 = -1
	aD = b + 304
	ig = m.G0
	X = ig - 16
	m.G0 = X
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ea = d9 + 36
	bL = *(*int32)(unsafe.Add(a, uint32(ea)))
	if bL < 21 {
		goto ae
	}
	ln = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(X))) = lo
	ih = Fn4243(m, l0, X, 16813400, 0)
	a = m.M
	eb = -1
af:
	m.G0 = X + 16
	if eb == -1 {
		c = d8
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aE == 0 {
		goto q
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ii < 1 {
		goto q
	}
	bM = aE + 8
	ec = 0
ag:
	ed = -1
	ij = *(*int32)(unsafe.Add(a, uint32(bM)))
	ik = Fn4179(m, l0, ij)
	a = m.M
	if ik == ed {
		c = ed
		goto a
	}
	ee = ec + 1
	il = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ee < il {
		bM = bM + 4
		ec = ee
		goto ag
	}
q:
	im = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ef = im + 36
	in = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = in + -1
	io = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bN = *(*int32)(unsafe.Add(a, uint32(io+28)))
	ip = 0
	lr = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lr
	ls = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ls
	aF = -1
	eg = b + 288
	iq = m.G0
	eh = 16
	z = iq - eh
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 429496729644
	ei = bN + 8
	lt = *(*int64)(unsafe.Add(a, uint32(ei)))
	*(*int64)(unsafe.Add(a, uint32(z))) = lt
	bO = bN + eh
	ir = *(*int32)(unsafe.Add(a, uint32(bO)))
	is = Fn4148(m, z, ir+1)
	a = m.M
	if is == aF {
		bP = aF
		goto r
	}
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ej
	it = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(bN+12))) = it
	ek = *(*int32)(unsafe.Add(a, uint32(bO)))
	el = ek + 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = el
	if el == 0 {
		bP = aF
		goto r
	}
	aG = ej + ek*44
	*(*int32)(unsafe.Add(a, uint32(aG))) = 262
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = ip
	lu = *(*int64)(unsafe.Add(a, uint32(eg)))
	*(*int64)(unsafe.Add(a, uint32(aG+8))) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(eg)+8))
	*(*int64)(unsafe.Add(a, uint32(aG+16))) = lv
	bP = 0
r:
	m.G0 = z + 16
	if bP == -1 {
		c = aF
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bQ = *(*int32)(unsafe.Add(a, uint32(iu+28)))
	iv = 0
	lw = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lw
	lx = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lx
	aH = -1
	em = b + 272
	iw = m.G0
	en = 16
	A = iw - en
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 429496729644
	eo = bQ + 8
	ly = *(*int64)(unsafe.Add(a, uint32(eo)))
	*(*int64)(unsafe.Add(a, uint32(A))) = ly
	bR = bQ + en
	ix = *(*int32)(unsafe.Add(a, uint32(bR)))
	iy = Fn4148(m, A, ix+1)
	a = m.M
	if iy == aH {
		bS = aH
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	iz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(bQ+12))) = iz
	eq = *(*int32)(unsafe.Add(a, uint32(bR)))
	er = eq + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = er
	if er == 0 {
		bS = aH
		goto s
	}
	aI = ep + eq*44
	*(*int32)(unsafe.Add(a, uint32(aI))) = 262
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = iv
	lz = *(*int64)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(aI+8))) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(em)+8))
	*(*int64)(unsafe.Add(a, uint32(aI+16))) = lA
	bS = 0
s:
	m.G0 = A + 16
	if bS == -1 {
		c = aH
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bT = *(*int32)(unsafe.Add(a, uint32(iA+28)))
	iB = 0
	lB = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lB
	lC = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lC
	aJ = -1
	es = b + 256
	iC = m.G0
	et = 16
	B = iC - et
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 429496729644
	eu = bT + 8
	lD = *(*int64)(unsafe.Add(a, uint32(eu)))
	*(*int64)(unsafe.Add(a, uint32(B))) = lD
	bU = bT + et
	iD = *(*int32)(unsafe.Add(a, uint32(bU)))
	iE = Fn4148(m, B, iD+1)
	a = m.M
	if iE == aJ {
		bV = aJ
		goto t
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	iF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(bT+12))) = iF
	ew = *(*int32)(unsafe.Add(a, uint32(bU)))
	ex = ew + 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ex
	if ex == 0 {
		bV = aJ
		goto t
	}
	aK = ev + ew*44
	*(*int32)(unsafe.Add(a, uint32(aK))) = 27
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = iB
	lE = *(*int64)(unsafe.Add(a, uint32(es)))
	*(*int64)(unsafe.Add(a, uint32(aK+8))) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(es)+8))
	*(*int64)(unsafe.Add(a, uint32(aK+16))) = lF
	bV = 0
t:
	m.G0 = B + 16
	if bV == -1 {
		c = aJ
		goto a
	}
	iG = 0
	lG = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lG
	lH = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lH
	ey = b + 240
	iH = m.G0
	Y = iH - 16
	m.G0 = Y
	ez = Fn4235(m, l0, 19619644)
	a = m.M
	if iG <= ez {
		goto ah
	}
	eC = -1
ai:
	m.G0 = Y + 16
	if eC == -1 {
		c = -1
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(x)))
	iL = 0
	lK = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lK
	lL = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lL
	eD = -1
	iM = Fn4173(m, l0, b+224, iK, 2)
	a = m.M
	if iM == eD {
		c = eD
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(x)))
	iO = 0
	lM = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lM
	lN = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lN
	eE = -1
	iP = Fn4173(m, l0, b+208, iN, 3)
	a = m.M
	if iP == eE {
		c = eE
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bW = *(*int32)(unsafe.Add(a, uint32(iQ+28)))
	iR = 0
	lO = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lO
	lP = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lP
	aL = -1
	eF = b + 192
	iS = m.G0
	eG = 16
	C = iS - eG
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 429496729644
	eH = bW + 8
	lQ = *(*int64)(unsafe.Add(a, uint32(eH)))
	*(*int64)(unsafe.Add(a, uint32(C))) = lQ
	bX = bW + eG
	iT = *(*int32)(unsafe.Add(a, uint32(bX)))
	iU = Fn4148(m, C, iT+1)
	a = m.M
	if iU == aL {
		bY = aL
		goto u
	}
	eI = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	iV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(bW+12))) = iV
	eJ = *(*int32)(unsafe.Add(a, uint32(bX)))
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eK
	if eK == 0 {
		bY = aL
		goto u
	}
	aM = eI + eJ*44
	*(*int32)(unsafe.Add(a, uint32(aM))) = 260
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = p
	lR = *(*int64)(unsafe.Add(a, uint32(eF)))
	*(*int64)(unsafe.Add(a, uint32(aM+8))) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(eF)+8))
	*(*int64)(unsafe.Add(a, uint32(aM+16))) = lS
	bY = 0
u:
	m.G0 = C + 16
	if bY == -1 {
		c = aL
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aN = *(*int32)(unsafe.Add(a, uint32(iW+28)))
	iX = m.G0
	j = iX - 16
	m.G0 = j
	eL = aN + 28
	aO = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aO
	eM = aN + 24
	iY = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = iY
	eN = -1
	iZ = Fn4148(m, j, e)
	a = m.M
	if iZ == eN {
		eR = eN
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bZ
	eO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eO
	if eO <= aO {
		goto ak
	}
	eP = aO
	b0 = bZ + aO<<2
al:
	*(*int32)(unsafe.Add(a, uint32(b0))) = -111
	eQ = eP + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if eQ < i0 {
		eP = eQ
		b0 = b0 + 4
		goto al
	}
ak:
	i1 = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	*(*int32)(unsafe.Add(a, uint32(bZ+e<<2))) = i1
	eR = 0
aj:
	m.G0 = j + 16
	if eR == -1 {
		c = -1
		goto a
	}
	i2 = 0
	lT = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lT
	lU = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lU
	eS = b + 176
	i3 = m.G0
	Z = i3 - 16
	m.G0 = Z
	eT = Fn4235(m, l0, 19619644)
	a = m.M
	if i2 <= eT {
		goto am
	}
	eW = -1
an:
	m.G0 = Z + 16
	if eW == -1 {
		c = -1
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(x)))
	i7 = 0
	lX = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lX
	lY = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lY
	eX = -1
	i8 = Fn4173(m, l0, b+160, i6, 2)
	a = m.M
	if i8 == eX {
		c = eX
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ja = 0
	lZ = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lZ
	l2 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l2
	eY = -1
	jb = Fn4173(m, l0, b+144, i9, 3)
	a = m.M
	if jb == eY {
		c = eY
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b1 = *(*int32)(unsafe.Add(a, uint32(jc+28)))
	jd = 0
	l3 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l3
	l4 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l4
	aP = -1
	eZ = 1
	e0 = b + 128
	je = m.G0
	e1 = 16
	D = je - e1
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 429496729644
	e2 = b1 + 8
	l5 = *(*int64)(unsafe.Add(a, uint32(e2)))
	*(*int64)(unsafe.Add(a, uint32(D))) = l5
	b2 = b1 + e1
	jf = *(*int32)(unsafe.Add(a, uint32(b2)))
	jg = Fn4148(m, D, jf+eZ)
	a = m.M
	if jg == aP {
		b3 = aP
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	jh = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b1+12))) = jh
	e4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	e5 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = e5
	if e5 == 0 {
		b3 = aP
		goto v
	}
	aQ = e3 + e4*44
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 104
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = eZ
	l6 = *(*int64)(unsafe.Add(a, uint32(e0)))
	*(*int64)(unsafe.Add(a, uint32(aQ+8))) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(e0)+8))
	*(*int64)(unsafe.Add(a, uint32(aQ+16))) = l7
	b3 = 0
v:
	m.G0 = D + 16
	if b3 == -1 {
		c = aP
		goto a
	}
ao:
	jT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a3 = *(*int32)(unsafe.Add(a, uint32(jT+28)))
	jU = m.G0
	l = jU - 16
	m.G0 = l
	fK = a3 + 28
	a4 = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a4
	fL = a3 + 24
	jV = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(l))) = jV
	fM = -1
	jW = Fn4148(m, l, V)
	a = m.M
	if jW == fM {
		fQ = fM
		goto ap
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = ck
	fN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fN
	if fN <= a4 {
		goto aq
	}
	fO = a4
	cl = ck + a4<<2
ar:
	*(*int32)(unsafe.Add(a, uint32(cl))) = -111
	fP = fO + 1
	jX = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	if fP < jX {
		fO = fP
		cl = cl + 4
		goto ar
	}
aq:
	jY = *(*int32)(unsafe.Add(a, uint32(a3+16)))
	*(*int32)(unsafe.Add(a, uint32(ck+V<<2))) = jY
	fQ = 0
ap:
	m.G0 = l + 16
	if fQ == -1 {
		c = -1
		goto a
	}
	fR = au + 1
	if fR != am {
		au = fR
		goto O
	}
	goto j
aa:
	e6 = -1
	if e == e6 {
		c = e6
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ji+28)))
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l9
	aR = -1
	e7 = b + 112
	jj = m.G0
	e8 = 16
	E = jj - e8
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 429496729644
	e9 = b4 + 8
	ma = *(*int64)(unsafe.Add(a, uint32(e9)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ma
	b5 = b4 + e8
	jk = *(*int32)(unsafe.Add(a, uint32(b5)))
	jl = Fn4148(m, E, jk+1)
	a = m.M
	if jl == aR {
		b6 = aR
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	jm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b4+12))) = jm
	fb = *(*int32)(unsafe.Add(a, uint32(b5)))
	fc = fb + 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fc
	if fc == 0 {
		b6 = aR
		goto w
	}
	aS = fa + fb*44
	*(*int32)(unsafe.Add(a, uint32(aS))) = 29
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = 0
	mb = *(*int64)(unsafe.Add(a, uint32(e7)))
	*(*int64)(unsafe.Add(a, uint32(aS+8))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(e7)+8))
	*(*int64)(unsafe.Add(a, uint32(aS+16))) = mc
	b6 = 0
w:
	m.G0 = E + 16
	if b6 == -1 {
		c = aR
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aT = *(*int32)(unsafe.Add(a, uint32(jn+28)))
	jo = m.G0
	k = jo - 16
	m.G0 = k
	fd = aT + 28
	aU = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aU
	fe = aT + 24
	jp = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(k))) = jp
	ff = -1
	jq = Fn4148(m, k, e)
	a = m.M
	if jq == ff {
		fj = ff
		goto as
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = b7
	fg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fg
	if fg <= aU {
		goto at
	}
	fh = aU
	b8 = b7 + aU<<2
au:
	*(*int32)(unsafe.Add(a, uint32(b8))) = -111
	fi = fh + 1
	jr = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	if fi < jr {
		fh = fi
		b8 = b8 + 4
		goto au
	}
at:
	js = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	*(*int32)(unsafe.Add(a, uint32(b7+e<<2))) = js
	fj = 0
as:
	m.G0 = k + 16
	if fj == -1 {
		c = -1
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = me
	fk = -1
	aV = b + 96
	jt = m.G0
	aa = jt - 16
	m.G0 = aa
	fl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fm = fl + 36
	b9 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if b9 < 21 {
		goto av
	}
	mf = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = mg
	ju = Fn4243(m, l0, aa, 16813400, 0)
	a = m.M
	fn = -1
aw:
	m.G0 = aa + 16
	if fn == -1 {
		c = fk
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aW == 0 {
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if jv < 1 {
		goto x
	}
	ca = aW + 8
	fo = 0
ax:
	fp = -1
	jw = *(*int32)(unsafe.Add(a, uint32(ca)))
	jx = Fn4179(m, l0, jw)
	a = m.M
	if jx == fp {
		c = fp
		goto a
	}
	fq = fo + 1
	jy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if fq < jy {
		ca = ca + 4
		fo = fq
		goto ax
	}
x:
	jz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fr = jz + 36
	jA = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = jA + -1
	jB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cb = *(*int32)(unsafe.Add(a, uint32(jB+28)))
	jC = 0
	mj = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mj
	mk = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mk
	aX = -1
	fs = b + 80
	jD = m.G0
	ft = 16
	F = jD - ft
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 429496729644
	fu = cb + 8
	ml = *(*int64)(unsafe.Add(a, uint32(fu)))
	*(*int64)(unsafe.Add(a, uint32(F))) = ml
	cc = cb + ft
	jE = *(*int32)(unsafe.Add(a, uint32(cc)))
	jF = Fn4148(m, F, jE+1)
	a = m.M
	if jF == aX {
		cd = aX
		goto y
	}
	fv = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	jG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(cb+12))) = jG
	fw = *(*int32)(unsafe.Add(a, uint32(cc)))
	fx = fw + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fx
	if fx == 0 {
		cd = aX
		goto y
	}
	aY = fv + fw*44
	*(*int32)(unsafe.Add(a, uint32(aY))) = 262
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = jC
	mm = *(*int64)(unsafe.Add(a, uint32(fs)))
	*(*int64)(unsafe.Add(a, uint32(aY+8))) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(fs)+8))
	*(*int64)(unsafe.Add(a, uint32(aY+16))) = mn
	cd = 0
y:
	m.G0 = F + 16
	if cd == -1 {
		c = aX
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ce = *(*int32)(unsafe.Add(a, uint32(jH+28)))
	jI = 0
	mo = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mo
	mp = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mp
	aZ = -1
	fy = b + 64
	jJ = m.G0
	fz = 16
	G = jJ - fz
	m.G0 = G
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 429496729644
	fA = ce + 8
	mq = *(*int64)(unsafe.Add(a, uint32(fA)))
	*(*int64)(unsafe.Add(a, uint32(G))) = mq
	cf = ce + fz
	jK = *(*int32)(unsafe.Add(a, uint32(cf)))
	jL = Fn4148(m, G, jK+1)
	a = m.M
	if jL == aZ {
		cg = aZ
		goto z
	}
	fB = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	jM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(ce+12))) = jM
	fC = *(*int32)(unsafe.Add(a, uint32(cf)))
	fD = fC + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fD
	if fD == 0 {
		cg = aZ
		goto z
	}
	a0 = fB + fC*44
	*(*int32)(unsafe.Add(a, uint32(a0))) = 27
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = jI
	mr = *(*int64)(unsafe.Add(a, uint32(fy)))
	*(*int64)(unsafe.Add(a, uint32(a0+8))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(fy)+8))
	*(*int64)(unsafe.Add(a, uint32(a0+16))) = ms
	cg = 0
z:
	m.G0 = G + 16
	if cg == -1 {
		c = aZ
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ch = *(*int32)(unsafe.Add(a, uint32(jN+28)))
	jO = 0
	mt = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mt
	mu = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mu
	a1 = -1
	fE = b + 48
	jP = m.G0
	fF = 16
	H = jP - fF
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 429496729644
	fG = ch + 8
	mv = *(*int64)(unsafe.Add(a, uint32(fG)))
	*(*int64)(unsafe.Add(a, uint32(H))) = mv
	ci = ch + fF
	jQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	jR = Fn4148(m, H, jQ+1)
	a = m.M
	if jR == a1 {
		cj = a1
		goto A
	}
	fH = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fH
	jS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(ch+12))) = jS
	fI = *(*int32)(unsafe.Add(a, uint32(ci)))
	fJ = fI + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = fJ
	if fJ == 0 {
		cj = a1
		goto A
	}
	a2 = fH + fI*44
	*(*int32)(unsafe.Add(a, uint32(a2))) = 260
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = p
	mw = *(*int64)(unsafe.Add(a, uint32(fE)))
	*(*int64)(unsafe.Add(a, uint32(a2+8))) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(fE)+8))
	*(*int64)(unsafe.Add(a, uint32(a2+16))) = mx
	cj = 0
A:
	m.G0 = H + 16
	if cj == -1 {
		c = a1
		goto a
	}
	goto ao
ae:
	*(*int32)(unsafe.Add(a, uint32(ea))) = bL + 1
	L = d9 + bL<<5
	*(*int32)(unsafe.Add(a, uint32(L+52))) = W
	*(*int32)(unsafe.Add(a, uint32(L+48))) = 8
	lp = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(L+56))) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(L+64))) = lq
	*(*int32)(unsafe.Add(a, uint32(L+76))) = ie
	*(*int32)(unsafe.Add(a, uint32(L+72))) = d8
	eb = 0
	goto af
ah:
	iI = Fn4261(m, l0)
	a = m.M
	lI = *(*int64)(unsafe.Add(a, uint32(ey)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(ey)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = lJ
	eA = -1
	iJ = Fn5004(m, iI, 81, ez, Y)
	a = m.M
	if iJ == eA {
		goto ay
	}
	eB = 0
az:
	eC = eB
	goto ai
ay:
	eB = eA
	goto az
am:
	i4 = Fn4261(m, l0)
	a = m.M
	lV = *(*int64)(unsafe.Add(a, uint32(eS)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(eS)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = lW
	eU = -1
	i5 = Fn5004(m, i4, 81, eT, Z)
	a = m.M
	if i5 == eU {
		goto aA
	}
	eV = 0
aB:
	eW = eV
	goto an
aA:
	eV = eU
	goto aB
av:
	*(*int32)(unsafe.Add(a, uint32(fm))) = b9 + 1
	N = fl + b9<<5
	*(*int32)(unsafe.Add(a, uint32(N+52))) = e
	*(*int32)(unsafe.Add(a, uint32(N+48))) = 8
	mh = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(N+56))) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(N+64))) = mi
	*(*int32)(unsafe.Add(a, uint32(N+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(N+72))) = fk
	fn = 0
	goto aw
S:
	f9 = f8
	goto T
X:
	gh = -1
	goto Y
}
func Fn4202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cg, b, ch, ci, cj, ck, cl, cm, aI, cn, s, co, cp, aJ, cq, i int32
	var cr, cs, aK, ct, t, cu, cv, aL, cw, u, cx, aa, x, aM, cy, aN int32
	var j, aO, ab, cz, cA, aP, cB, aQ, aR, y, ac, cC, z, cD, e, aS int32
	var A, aT, cE, aU, cF, ad, aV, aW, ae, aX, cG, cH, aY, aZ, cI, B int32
	var cJ, v, a0, a1, af, cK, q, a2, a3, cL, a4, cM, C, cN, ag, a5 int32
	var a6, cO, cP, a7, cQ, cR, ah, cS, D, a8, cT, a9, k, ba, ai, cU int32
	var cV, bb, cW, bc, bd, E, aj, cX, be, cY, F, cZ, ak, bf, bg, c0 int32
	var c1, bh, c2, c3, al, c4, G, bi, c5, bj, l, bk, am, c6, c7, bl int32
	var c8, bm, bn, H, an, c9, I, da, f, bo, J, bp, db, bq, dc, ao int32
	var br, bs, ap, bt, dd, de, bu, df, aq, K, bv, dg, bw, n, bx, ar int32
	var dh, di, by, dj, bz, bA, L, as, dk, at, N, bB, dl, bC, o, bD int32
	var au, dm, dn, bE, do, bF, bG, O, av, bH, P, dp, w, bI, bJ, aw int32
	var dq, r, bK, dr, bL, Q, ds, ax, bM, bN, dt, du, bO, dv, dw, bP int32
	var dx, bQ, dy, dz, ay, R, az, bR, dA, p, bS, aA, dB, dC, bT, dD int32
	var bU, bV, S, aB, dE, T, dF, g, bW, U, bX, dG, bY, dH, aC, bZ int32
	var b0, aD, b1, dI, dJ, b2, aE, dK, d, dL, dM, dN, b3, dO, dP, b4 int32
	var dQ, b5, aF, dR, V, dS, h, b6, W, b7, dT, b8, dU, aG, b9, ca int32
	var aH, cb, dV, dW, cc, cd, c int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ce, X, ei, ej, ek, Y, el, em, en, eo, ep int64
	var eq, er, es, et, cf, Z, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE int64
	_, _, _ = cK, c4, dq
	cg = m.G0
	b = cg - 176
	m.G0 = b
	ch = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	aI = cm + 20
	cn = *(*int32)(unsafe.Add(a, uint32(aI)))
	s = cn + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = s
	if s == -1 {
		c = -1
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+28)))
	aJ = cp + 20
	cq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	i = cq + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
	if i == -1 {
		c = -1
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	aK = cs + 20
	ct = *(*int32)(unsafe.Add(a, uint32(aK)))
	t = ct + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = t
	if t == -1 {
		c = -1
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	aL = cv + 20
	cw = *(*int32)(unsafe.Add(a, uint32(aL)))
	u = cw + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = u
	if u == -1 {
		c = -1
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aa = *(*int32)(unsafe.Add(a, uint32(cx+28)))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dY
	x = -1
	aM = b + 128
	cy = m.G0
	aN = 16
	j = cy - aN
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	aO = aa + 8
	dZ = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(j))) = dZ
	ab = aa + aN
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	cA = Fn4148(m, j, cz+1)
	a = m.M
	if cA == x {
		ac = x
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = cB
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR
	if aR == 0 {
		ac = x
		goto c
	}
	y = aP + aQ*44
	*(*int32)(unsafe.Add(a, uint32(y))) = 264
	*(*int32)(unsafe.Add(a, uint32(y+4))) = i
	d0 = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(y+8))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = d1
	ac = 0
c:
	m.G0 = j + 16
	if ac == -1 {
		c = x
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	z = *(*int32)(unsafe.Add(a, uint32(cC+28)))
	cD = m.G0
	e = cD - 16
	m.G0 = e
	aS = z + 28
	A = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	aT = z + 24
	cE = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	aU = -1
	cF = Fn4148(m, e, s)
	a = m.M
	if cF == aU {
		aY = aU
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = ad
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aV
	if aV <= A {
		goto n
	}
	aW = A
	ae = ad + A<<2
o:
	*(*int32)(unsafe.Add(a, uint32(ae))) = -111
	aX = aW + 1
	cG = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if aX < cG {
		aW = aX
		ae = ae + 4
		goto o
	}
n:
	cH = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(ad+s<<2))) = cH
	aY = 0
m:
	m.G0 = e + 16
	if aY == -1 {
		c = -1
		goto a
	}
	aZ = 16
	cI = *(*int32)(unsafe.Add(a, uint32(l1+aZ)))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d3
	B = b + 112
	cJ = m.G0
	v = cJ - aZ
	m.G0 = v
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = a0 + 36
	af = *(*int32)(unsafe.Add(a, uint32(a1)))
	if af < 21 {
		goto p
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(v))) = d5
	cK = Fn4243(m, l0, v, 16813400, 0)
	a = m.M
	a2 = -1
q:
	m.G0 = v + 16
	if a2 == -1 {
		c = -1
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a3 == 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cL == 0 {
		goto d
	}
	a4 = -1
	cM = Fn4203(m, l0, l1)
	a = m.M
	if cM == a4 {
		c = a4
		goto a
	}
b:
	cR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ah = *(*int32)(unsafe.Add(a, uint32(cR+28)))
	cS = 0
	d8 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d8
	d9 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d9
	D = -1
	a8 = b + 96
	cT = m.G0
	a9 = 16
	k = cT - a9
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	ba = ah + 8
	ea = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ea
	ai = ah + a9
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	cV = Fn4148(m, k, cU+1)
	a = m.M
	if cV == D {
		aj = D
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	cW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = cW
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd
	if bd == 0 {
		aj = D
		goto e
	}
	E = bb + bc*44
	*(*int32)(unsafe.Add(a, uint32(E))) = 262
	*(*int32)(unsafe.Add(a, uint32(E+4))) = cS
	eb = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(E+8))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	*(*int64)(unsafe.Add(a, uint32(E+16))) = ec
	aj = 0
e:
	m.G0 = k + 16
	if aj == -1 {
		c = D
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	be = cX + 36
	cY = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cY + -1
	F = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if F == 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if cZ < 1 {
		goto f
	}
	ak = F + 8
	bf = 0
r:
	bg = -1
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	c1 = Fn4179(m, l0, c0)
	a = m.M
	if c1 == bg {
		c = bg
		goto a
	}
	bh = bf + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if bh < c2 {
		ak = ak + 4
		bf = bh
		goto r
	}
f:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	al = *(*int32)(unsafe.Add(a, uint32(c3+28)))
	c4 = 0
	ed = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ed
	ee = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ee
	G = -1
	bi = b + 80
	c5 = m.G0
	bj = 16
	l = c5 - bj
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	bk = al + 8
	ef = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ef
	am = al + bj
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	c7 = Fn4148(m, l, c6+1)
	a = m.M
	if c7 == G {
		an = G
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(al+12))) = c8
	bm = *(*int32)(unsafe.Add(a, uint32(am)))
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bn
	if bn == 0 {
		an = G
		goto g
	}
	H = bl + bm*44
	*(*int32)(unsafe.Add(a, uint32(H))) = 260
	*(*int32)(unsafe.Add(a, uint32(H+4))) = t
	eg = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(H+8))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(H+16))) = eh
	an = 0
g:
	m.G0 = l + 16
	if an == -1 {
		c = G
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	I = *(*int32)(unsafe.Add(a, uint32(c9+28)))
	da = m.G0
	f = da - 16
	m.G0 = f
	bo = I + 28
	J = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	bp = I + 24
	db = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	bq = -1
	dc = Fn4148(m, f, i)
	a = m.M
	if dc == bq {
		bu = bq
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ao
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(bo))) = br
	if br <= J {
		goto t
	}
	bs = J
	ap = ao + J<<2
u:
	*(*int32)(unsafe.Add(a, uint32(ap))) = -111
	bt = bs + 1
	dd = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if bt < dd {
		bs = bt
		ap = ap + 4
		goto u
	}
t:
	de = *(*int32)(unsafe.Add(a, uint32(I+16)))
	*(*int32)(unsafe.Add(a, uint32(ao+i<<2))) = de
	bu = 0
s:
	m.G0 = f + 16
	if bu == -1 {
		c = -1
		goto a
	}
	ce = -1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	df = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aq = *(*int32)(unsafe.Add(a, uint32(df+28)))
	X = -1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	K = -1
	bv = b + 64
	dg = m.G0
	bw = 16
	n = dg - bw
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	bx = aq + 8
	ei = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(n))) = ei
	ar = aq + bw
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	di = Fn4148(m, n, dh+1)
	a = m.M
	if di == K {
		as = K
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = dj
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA
	if bA == 0 {
		as = K
		goto h
	}
	L = by + bz*44
	*(*int32)(unsafe.Add(a, uint32(L))) = 263
	*(*int32)(unsafe.Add(a, uint32(L+4))) = u
	ej = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(L+8))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(L+16))) = ek
	as = 0
h:
	m.G0 = n + 16
	if as == -1 {
		c = K
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	at = *(*int32)(unsafe.Add(a, uint32(dk+28)))
	Y = -1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	N = -1
	bB = b + 48
	dl = m.G0
	bC = 16
	o = dl - bC
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	bD = at + 8
	el = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(o))) = el
	au = at + bC
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	dn = Fn4148(m, o, dm+1)
	a = m.M
	if dn == N {
		av = N
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	do = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(at+12))) = do
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bG
	if bG == 0 {
		av = N
		goto i
	}
	O = bE + bF*44
	*(*int32)(unsafe.Add(a, uint32(O))) = 30
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 0
	em = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(O+8))) = em
	en = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(O+16))) = en
	av = 0
i:
	m.G0 = o + 16
	if av == -1 {
		c = N
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ep
	bH = -1
	P = b + 32
	dp = m.G0
	w = dp - 16
	m.G0 = w
	bI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bJ = bI + 36
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if aw < 21 {
		goto v
	}
	eq = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(w))) = er
	dq = Fn4243(m, l0, w, 16813400, 0)
	a = m.M
	bL = -1
w:
	m.G0 = w + 16
	if bL == -1 {
		c = bH
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if Q == 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ds < 1 {
		goto j
	}
	ax = Q + 8
	bM = 0
x:
	bN = -1
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	du = Fn4179(m, l0, dt)
	a = m.M
	if du == bN {
		c = bN
		goto a
	}
	bO = bM + 1
	dv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bO < dv {
		ax = ax + 4
		bM = bO
		goto x
	}
j:
	dw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bP = dw + 36
	dx = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = dx + -1
	bQ = l0 + 60
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dy + -1
	cf = -1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	dz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ay = *(*int32)(unsafe.Add(a, uint32(dz+28)))
	Z = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	R = -1
	az = 16
	bR = b + az
	dA = m.G0
	p = dA - az
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	bS = ay + 8
	eu = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(p))) = eu
	aA = ay + az
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	dC = Fn4148(m, p, dB+1)
	a = m.M
	if dC == R {
		aB = R
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	dD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = dD
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	bV = bU + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bV
	if bV == 0 {
		aB = R
		goto k
	}
	S = bT + bU*44
	*(*int32)(unsafe.Add(a, uint32(S))) = 104
	*(*int32)(unsafe.Add(a, uint32(S+4))) = 0
	ev = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(S+8))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(S+16))) = ew
	aB = 0
k:
	m.G0 = p + 16
	if aB == -1 {
		c = R
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	T = *(*int32)(unsafe.Add(a, uint32(dE+28)))
	dF = m.G0
	g = dF - 16
	m.G0 = g
	bW = T + 28
	U = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	bX = T + 24
	dG = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	bY = -1
	dH = Fn4148(m, g, u)
	a = m.M
	if dH == bY {
		b2 = bY
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aC
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bZ
	if bZ <= U {
		goto z
	}
	b0 = U
	aD = aC + U<<2
A:
	*(*int32)(unsafe.Add(a, uint32(aD))) = -111
	b1 = b0 + 1
	dI = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if b1 < dI {
		b0 = b1
		aD = aD + 4
		goto A
	}
z:
	dJ = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(aC+u<<2))) = dJ
	b2 = 0
y:
	m.G0 = g + 16
	if b2 == -1 {
		c = -1
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ey
	aE = -1
	dK = m.G0
	d = dK - 48
	m.G0 = d
	dL = Fn4261(m, l0)
	a = m.M
	ez = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eA
	dM = Fn5004(m, dL, 57, 3, d+32)
	a = m.M
	if dM == aE {
		aF = aE
		goto l
	}
	dN = Fn4261(m, l0)
	a = m.M
	eB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eC
	b3 = -1
	dO = Fn5004(m, dN, 27, 0, d+16)
	a = m.M
	if dO == b3 {
		aF = b3
		goto l
	}
	dP = Fn4261(m, l0)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = eE
	b4 = -1
	dQ = Fn5004(m, dP, 104, 1, d)
	a = m.M
	if dQ == b4 {
		goto B
	}
	b5 = 0
C:
	aF = b5
l:
	m.G0 = d + 48
	if aF == -1 {
		c = aE
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	V = *(*int32)(unsafe.Add(a, uint32(dR+28)))
	dS = m.G0
	h = dS - 16
	m.G0 = h
	b6 = V + 28
	W = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	b7 = V + 24
	dT = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dT
	b8 = -1
	dU = Fn4148(m, h, t)
	a = m.M
	if dU == b8 {
		cc = b8
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aG
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b9
	if b9 <= W {
		goto E
	}
	ca = W
	aH = aG + W<<2
F:
	*(*int32)(unsafe.Add(a, uint32(aH))) = -111
	cb = ca + 1
	dV = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if cb < dV {
		ca = cb
		aH = aH + 4
		goto F
	}
E:
	dW = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(aG+t<<2))) = dW
	cc = 0
D:
	m.G0 = h + 16
	if cc == -1 {
		goto G
	}
	cd = 0
H:
	c = cd
a:
	m.G0 = b + 176
	return c
p:
	*(*int32)(unsafe.Add(a, uint32(a1))) = af + 1
	q = a0 + af<<5
	*(*int32)(unsafe.Add(a, uint32(q+52))) = s
	*(*int32)(unsafe.Add(a, uint32(q+48))) = 4
	d6 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(q+56))) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(q+64))) = d7
	*(*int32)(unsafe.Add(a, uint32(q+76))) = cI
	*(*int32)(unsafe.Add(a, uint32(q+72))) = i
	a2 = 0
	goto q
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C == 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if cN < 1 {
		goto b
	}
	ag = C + 8
	a5 = 0
I:
	a6 = -1
	cO = *(*int32)(unsafe.Add(a, uint32(ag)))
	cP = Fn4179(m, l0, cO)
	a = m.M
	if cP == a6 {
		c = a6
		goto a
	}
	a7 = a5 + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if a7 < cQ {
		ag = ag + 4
		a5 = a7
		goto I
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aw + 1
	r = bI + aw<<5
	*(*int32)(unsafe.Add(a, uint32(r+52))) = i
	*(*int32)(unsafe.Add(a, uint32(r+48))) = 5
	es = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(r+56))) = es
	et = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(r+64))) = et
	*(*int32)(unsafe.Add(a, uint32(r+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+72))) = bH
	bK = l0 + 60
	dr = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = dr + 1
	bL = 0
	goto w
B:
	b5 = b4
	goto C
G:
	cd = -1
	goto H
}
func Fn4203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var jR, b, jS, jT, jU, jV, jW, jX, ee, jY, af, jZ, j0, ef, j1, ag int32
	var j2, j3, eg, j4, ah, j5, j6, eh, j7, ai, j8, j9, ei, ka, aj, kb int32
	var kc, ej, kd, ak, ke, b5, aw, ek, kf, el, s, em, b6, kg, kh, en int32
	var ki, eo, ep, ax, b7, kj, ay, kk, e, eq, az, er, kl, es, km, b8 int32
	var et, eu, b9, ev, kn, ko, ew, ex, aA, kp, al, ey, ez, ca, kq, ab int32
	var eA, aB, kr, cb, eB, eC, ks, kt, eD, ku, kv, eE, kw, kx, cc, ky int32
	var aC, eF, kz, eG, t, eH, cd, kA, kB, eI, kC, eJ, eK, aD, ce, kD int32
	var cf, kE, aE, eL, kF, eM, u, eN, cg, kG, kH, eO, kI, eP, eQ, aF int32
	var ch, eR, kJ, aG, kK, aH, kL, f, eS, aI, eT, kM, eU, kN, ci, eV int32
	var eW, cj, eX, kO, kP, eY, kQ, ck, kR, aJ, eZ, kS, e0, v, e1, cl int32
	var kT, kU, e2, kV, e3, e4, aK, cm, kW, cn, kX, aL, e5, kY, e6, w int32
	var e7, co, kZ, k0, e8, k1, e9, fa, aM, cp, cq, aN, k2, am, fb, fc int32
	var cr, k3, ac, fd, an, fe, k4, x, k5, k6, k7, ff, k8, k9, la, fg int32
	var lb, ao, lc, ld, fh, le, ad, lf, lg, fi, lh, ap, li, cs, aO, fj int32
	var lj, fk, y, fl, ct, lk, ll, fm, lm, fn, fo, aP, cu, ln, cv, aQ int32
	var fp, lo, fq, z, fr, cw, lp, lq, fs, lr, ft, fu, aR, cx, fv, fw int32
	var ls, lt, cy, aS, fx, lu, fy, A, fz, cz, lv, lw, fA, lx, fB, fC int32
	var aT, cA, ly, cB, aU, fD, fE, lz, fF, B, fG, cC, lA, lB, fH, lC int32
	var fI, fJ, aV, cD, lD, cE, aW, fK, lE, fL, C, fM, cF, lF, lG, fN int32
	var lH, fO, fP, aX, cG, lI, lJ, fQ, lK, aq, lL, lM, fR, lN, ar, g int32
	var fS, fT, lO, lP, cH, aY, fU, lQ, fV, D, fW, cI, lR, lS, fX, lT int32
	var fY, fZ, aZ, cJ, lU, cK, a0, f0, lV, f1, E, f2, cL, lW, lX, f3 int32
	var lY, f4, f5, a1, cM, lZ, a2, l2, h, f6, a3, f7, l3, f8, l4, cN int32
	var f9, ga, cO, gb, l5, l6, gc, l7, gd, a4, l8, as, ge, gf, cP, l9 int32
	var ae, gg, a5, ma, cQ, gh, gi, mb, mc, gj, md, me, gk, mf, mg, cR int32
	var mh, a6, gl, mi, gm, F, gn, cS, mj, mk, gp, ml, gq, gr, a7, cT int32
	var mm, mn, gs, mo, at, gt, mp, gu, mq, gv, gw, mr, ms, gx, mt, mu int32
	var mv, gy, mw, mx, cU, my, a8, gz, mz, gA, G, gB, cV, mA, mB, gC int32
	var mC, gD, gE, a9, cW, mD, ba, mE, i, gF, bb, gG, mF, gH, mG, cX int32
	var gI, gJ, cY, gK, mH, mI, gL, mJ, mK, gM, mL, au, gN, mM, gO, mN int32
	var gP, gQ, mO, mP, gR, mQ, mR, mS, gS, mT, mU, cZ, mV, bc, gT, mW int32
	var gU, H, gV, c0, mX, mY, gW, mZ, gX, gY, bd, c1, m0, c2, m1, be int32
	var gZ, m2, g0, I, g1, c3, m3, m4, g2, m5, g3, g4, bf, c4, m6, c5 int32
	var m7, bg, g5, m8, g6, J, g7, c6, m9, na, g8, nb, g9, ha, bh, c7 int32
	var nc, bi, nd, j, hb, bj, hc, ne, hd, nf, c8, he, hf, c9, hg, ng int32
	var nh, hh, ni, da, nj, bk, hi, nk, hj, K, hk, db, nl, nm, hl, nn int32
	var hm, hn, bl, dc, no, dd, np, bm, ho, nq, hp, L, hq, de, nr, ns int32
	var hr, nt, hs, ht, bn, df, nu, bo, nv, k, hu, bp, hv, nw, hw, nx int32
	var dg, hx, hy, dh, hz, ny, nz, hA, nA, di, bq, hB, nB, hC, N, hD int32
	var dj, nC, nD, hE, nE, hF, hG, br, dk, nF, bs, nG, l, hH, bt, hI int32
	var nH, hJ, nI, dl, hK, hL, dm, hM, nJ, nK, hN, nL, dn, nM, bu, hO int32
	var hP, nN, hQ, O, hR, do, nO, nP, hS, nQ, hT, hU, bv, dp, nR, dq int32
	var nS, bw, hV, nT, hW, P, hX, dr, nU, nV, hY, nW, hZ, h0, bx, ds int32
	var h1, h2, nX, h3, nY, nZ, n0, h4, n1, av, n2, by, n3, n, h5, bz int32
	var h6, n4, h7, n5, dt, h8, h9, du, ia, n6, n7, ib, n8, dv, n9, bA int32
	var ic, id, oa, ie, Q, ig, dw, ob, oc, ih, od, ii, ij, bB, dx, oe int32
	var dy, of, bC, ik, il, og, im, R, in, dz, oh, oi, io, oj, ip, iq int32
	var bD, dA, ok, dB, ol, bE, ir, om, is, S, it, dC, on, oo, iu, op int32
	var iv, iw, bF, dD, oq, dE, or, bG, ix, os, iy, T, iz, dF, ot, ou int32
	var iA, ov, iB, iC, bH, dG, ow, dH, ox, bI, iD, oy, iE, U, iF, dI int32
	var oz, oA, iG, oB, iH, iI, bJ, dJ, oC, dK, oD, bK, iJ, oE, iK, V int32
	var iL, dL, oF, oG, iM, oH, iN, iO, bL, dM, oI, dN, oJ, bM, iP, oK int32
	var iQ, W, iR, dO, oL, oM, iS, oN, iT, iU, bN, dP, oO, bO, oP, o int32
	var iV, bP, iW, oQ, iX, oR, dQ, iY, iZ, dR, i0, oS, oT, i1, oU, dS int32
	var oV, bQ, i2, oW, i3, X, i4, dT, oX, oY, i5, oZ, i6, i7, bR, dU int32
	var o0, dV, o1, bS, i8, o2, i9, Y, ja, dW, o3, o4, jb, o5, jc, jd int32
	var bT, dX, o6, dY, o7, bU, je, o8, jf, Z, jg, dZ, o9, pa, jh, pb int32
	var ji, jj, bV, d0, pc, d1, pd, bW, d2, jk, pe, aa, jl, d3, pf, pg int32
	var jm, ph, jn, jo, bX, d4, pi, bY, pj, p, jp, bZ, jq, pk, jr, pl int32
	var d5, js, jt, d6, ju, pm, pn, jv, po, d7, pp, d, pq, pr, ps, jw int32
	var pt, pu, jx, pv, jy, d8, pw, b0, px, q, jz, b1, jA, py, jB, pz int32
	var d9, jC, jD, ea, jE, pA, pB, jF, b2, pC, eb, jG, jH, pD, pE, jI int32
	var pF, pG, b3, pH, r, jJ, b4, jK, pI, jL, pJ, ec, jM, jN, ed, jO int32
	var pK, pL, jP, jQ, c int32
	var pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1 int64
	var p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh int64
	var qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx int64
	var qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN int64
	var qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3 int64
	var q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj int64
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz int64
	var rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP int64
	var rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5 int64
	var r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl int64
	var sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB int64
	var sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR int64
	var sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7 int64
	var s8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kq, kE, kR, k3, l9, ms, mv, my, mP, mS, mV, m7, np, nM, nS, n9
	_, _, _, _, _ = of, ol, oJ, o1, po
	jR = m.G0
	b = jR - 736
	m.G0 = b
	jS = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW+28)))
	ee = jX + 20
	jY = *(*int32)(unsafe.Add(a, uint32(ee)))
	af = jY + 1
	*(*int32)(unsafe.Add(a, uint32(ee))) = af
	if af == -1 {
		c = -1
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ+28)))
	ef = j0 + 20
	j1 = *(*int32)(unsafe.Add(a, uint32(ef)))
	ag = j1 + 1
	*(*int32)(unsafe.Add(a, uint32(ef))) = ag
	if ag == -1 {
		c = -1
		goto a
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2+28)))
	eg = j3 + 20
	j4 = *(*int32)(unsafe.Add(a, uint32(eg)))
	ah = j4 + 1
	*(*int32)(unsafe.Add(a, uint32(eg))) = ah
	if ah == -1 {
		c = -1
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5+28)))
	eh = j6 + 20
	j7 = *(*int32)(unsafe.Add(a, uint32(eh)))
	ai = j7 + 1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ai
	if ai == -1 {
		c = -1
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8+28)))
	ei = j9 + 20
	ka = *(*int32)(unsafe.Add(a, uint32(ei)))
	aj = ka + 1
	*(*int32)(unsafe.Add(a, uint32(ei))) = aj
	if aj == -1 {
		c = -1
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+28)))
	ej = kc + 20
	kd = *(*int32)(unsafe.Add(a, uint32(ej)))
	ak = kd + 1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ak
	if ak == -1 {
		c = -1
		goto a
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ke+28)))
	pM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = pN
	aw = -1
	ek = b + 688
	kf = m.G0
	el = 16
	s = kf - el
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 429496729644
	em = b5 + 8
	pO = *(*int64)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(s))) = pO
	b6 = b5 + el
	kg = *(*int32)(unsafe.Add(a, uint32(b6)))
	kh = Fn4148(m, s, kg+1)
	a = m.M
	if kh == aw {
		b7 = aw
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(em))) = en
	ki = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b5+12))) = ki
	eo = *(*int32)(unsafe.Add(a, uint32(b6)))
	ep = eo + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ep
	if ep == 0 {
		b7 = aw
		goto b
	}
	ax = en + eo*44
	*(*int32)(unsafe.Add(a, uint32(ax))) = 264
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = ag
	pP = *(*int64)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(ax+8))) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(ek)+8))
	*(*int64)(unsafe.Add(a, uint32(ax+16))) = pQ
	b7 = 0
b:
	m.G0 = s + 16
	if b7 == -1 {
		c = aw
		goto a
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ay = *(*int32)(unsafe.Add(a, uint32(kj+28)))
	kk = m.G0
	e = kk - 16
	m.G0 = e
	eq = ay + 28
	az = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	er = ay + 24
	kl = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(e))) = kl
	es = -1
	km = Fn4148(m, e, af)
	a = m.M
	if km == es {
		ew = es
		goto N
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(er))) = b8
	et = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(eq))) = et
	if et <= az {
		goto O
	}
	eu = az
	b9 = b8 + az<<2
P:
	*(*int32)(unsafe.Add(a, uint32(b9))) = -111
	ev = eu + 1
	kn = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if ev < kn {
		eu = ev
		b9 = b9 + 4
		goto P
	}
O:
	ko = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	*(*int32)(unsafe.Add(a, uint32(b8+af<<2))) = ko
	ew = 0
N:
	m.G0 = e + 16
	if ew == -1 {
		c = -1
		goto a
	}
	pR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = pS
	ex = -1
	aA = b + 672
	kp = m.G0
	al = kp - 16
	m.G0 = al
	ey = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ez = ey + 36
	ca = *(*int32)(unsafe.Add(a, uint32(ez)))
	if ca < 21 {
		goto Q
	}
	pT = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(al))) = pU
	kq = Fn4243(m, l0, al, 16813400, 0)
	a = m.M
	eA = -1
R:
	m.G0 = al + 16
	if eA == -1 {
		c = ex
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aB == 0 {
		goto c
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if kr < 1 {
		goto c
	}
	cb = aB + 8
	eB = 0
S:
	eC = -1
	ks = *(*int32)(unsafe.Add(a, uint32(cb)))
	kt = Fn4179(m, l0, ks)
	a = m.M
	if kt == eC {
		c = eC
		goto a
	}
	eD = eB + 1
	ku = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eD < ku {
		cb = cb + 4
		eB = eD
		goto S
	}
c:
	kv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	eE = kv + 36
	kw = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = kw + -1
	kx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cc = *(*int32)(unsafe.Add(a, uint32(kx+28)))
	ky = 0
	pX = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = pX
	pY = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = pY
	aC = -1
	eF = b + 656
	kz = m.G0
	eG = 16
	t = kz - eG
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 429496729644
	eH = cc + 8
	pZ = *(*int64)(unsafe.Add(a, uint32(eH)))
	*(*int64)(unsafe.Add(a, uint32(t))) = pZ
	cd = cc + eG
	kA = *(*int32)(unsafe.Add(a, uint32(cd)))
	kB = Fn4148(m, t, kA+1)
	a = m.M
	if kB == aC {
		ce = aC
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	kC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(cc+12))) = kC
	eJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eK
	if eK == 0 {
		ce = aC
		goto d
	}
	aD = eI + eJ*44
	*(*int32)(unsafe.Add(a, uint32(aD))) = 262
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = ky
	p0 = *(*int64)(unsafe.Add(a, uint32(eF)))
	*(*int64)(unsafe.Add(a, uint32(aD+8))) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(eF)+8))
	*(*int64)(unsafe.Add(a, uint32(aD+16))) = p1
	ce = 0
d:
	m.G0 = t + 16
	if ce == -1 {
		c = aC
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cf = *(*int32)(unsafe.Add(a, uint32(kD+28)))
	kE = 0
	p2 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p2
	p3 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p3
	aE = -1
	eL = b + 640
	kF = m.G0
	eM = 16
	u = kF - eM
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 429496729644
	eN = cf + 8
	p4 = *(*int64)(unsafe.Add(a, uint32(eN)))
	*(*int64)(unsafe.Add(a, uint32(u))) = p4
	cg = cf + eM
	kG = *(*int32)(unsafe.Add(a, uint32(cg)))
	kH = Fn4148(m, u, kG+1)
	a = m.M
	if kH == aE {
		ch = aE
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO
	kI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(cf+12))) = kI
	eP = *(*int32)(unsafe.Add(a, uint32(cg)))
	eQ = eP + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = eQ
	if eQ == 0 {
		ch = aE
		goto e
	}
	aF = eO + eP*44
	*(*int32)(unsafe.Add(a, uint32(aF))) = 260
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = ah
	p5 = *(*int64)(unsafe.Add(a, uint32(eL)))
	*(*int64)(unsafe.Add(a, uint32(aF+8))) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(eL)+8))
	*(*int64)(unsafe.Add(a, uint32(aF+16))) = p6
	ch = 0
e:
	m.G0 = u + 16
	if ch == -1 {
		c = aE
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if eR != 0 {
		goto T
	}
	aG = 0
U:
	kK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aH = *(*int32)(unsafe.Add(a, uint32(kK+28)))
	kL = m.G0
	f = kL - 16
	m.G0 = f
	eS = aH + 28
	aI = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI
	eT = aH + 24
	kM = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = kM
	eU = -1
	kN = Fn4148(m, f, ag)
	a = m.M
	if kN == eU {
		eY = eU
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ci
	eV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eV
	if eV <= aI {
		goto W
	}
	eW = aI
	cj = ci + aI<<2
X:
	*(*int32)(unsafe.Add(a, uint32(cj))) = -111
	eX = eW + 1
	kO = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	if eX < kO {
		eW = eX
		cj = cj + 4
		goto X
	}
W:
	kP = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	*(*int32)(unsafe.Add(a, uint32(ci+ag<<2))) = kP
	eY = 0
V:
	m.G0 = f + 16
	if eY == -1 {
		c = -1
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ck = *(*int32)(unsafe.Add(a, uint32(kQ+28)))
	kR = 0
	p7 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p7
	p8 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p8
	aJ = -1
	eZ = b + 624
	kS = m.G0
	e0 = 16
	v = kS - e0
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 429496729644
	e1 = ck + 8
	p9 = *(*int64)(unsafe.Add(a, uint32(e1)))
	*(*int64)(unsafe.Add(a, uint32(v))) = p9
	cl = ck + e0
	kT = *(*int32)(unsafe.Add(a, uint32(cl)))
	kU = Fn4148(m, v, kT+1)
	a = m.M
	if kU == aJ {
		cm = aJ
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e2
	kV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(ck+12))) = kV
	e3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	e4 = e3 + 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = e4
	if e4 == 0 {
		cm = aJ
		goto f
	}
	aK = e2 + e3*44
	*(*int32)(unsafe.Add(a, uint32(aK))) = 263
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = aj
	qa = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(aK+8))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(eZ)+8))
	*(*int64)(unsafe.Add(a, uint32(aK+16))) = qb
	cm = 0
f:
	m.G0 = v + 16
	if cm == -1 {
		c = aJ
		goto a
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cn = *(*int32)(unsafe.Add(a, uint32(kW+28)))
	kX = 0
	qc = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = qc
	qd = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = qd
	aL = -1
	e5 = b + 608
	kY = m.G0
	e6 = 16
	w = kY - e6
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	e7 = cn + 8
	qe = *(*int64)(unsafe.Add(a, uint32(e7)))
	*(*int64)(unsafe.Add(a, uint32(w))) = qe
	co = cn + e6
	kZ = *(*int32)(unsafe.Add(a, uint32(co)))
	k0 = Fn4148(m, w, kZ+1)
	a = m.M
	if k0 == aL {
		cp = aL
		goto g
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	k1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(cn+12))) = k1
	e9 = *(*int32)(unsafe.Add(a, uint32(co)))
	fa = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(co))) = fa
	if fa == 0 {
		cp = aL
		goto g
	}
	aM = e8 + e9*44
	*(*int32)(unsafe.Add(a, uint32(aM))) = 30
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = kX
	qf = *(*int64)(unsafe.Add(a, uint32(e5)))
	*(*int64)(unsafe.Add(a, uint32(aM+8))) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(e5)+8))
	*(*int64)(unsafe.Add(a, uint32(aM+16))) = qg
	cp = 0
g:
	m.G0 = w + 16
	if cp == -1 {
		c = aL
		goto a
	}
	qh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = qi
	cq = -1
	aN = b + 592
	k2 = m.G0
	am = k2 - 16
	m.G0 = am
	fb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	fc = fb + 36
	cr = *(*int32)(unsafe.Add(a, uint32(fc)))
	if cr < 21 {
		goto Y
	}
	qj = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(am))) = qk
	k3 = Fn4243(m, l0, am, 16813400, 0)
	a = m.M
	fd = -1
Z:
	m.G0 = am + 16
	if fd == -1 {
		c = cq
		goto a
	}
	if aG < 1 {
		goto h
	}
	an = 0
aa:
	fe = 8
	k4 = *(*int32)(unsafe.Add(a, uint32(l1+fe)))
	x = *(*int32)(unsafe.Add(a, uint32(k4+an<<2+fe)))
	k5 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(x+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(x+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = k7
	ff = 28
	k8 = *(*int32)(unsafe.Add(a, uint32(x+ff)))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	la = *(*int32)(unsafe.Add(a, uint32(k9+ff)))
	fg = la + 20
	lb = *(*int32)(unsafe.Add(a, uint32(fg)))
	ao = lb + 1
	*(*int32)(unsafe.Add(a, uint32(fg))) = ao
	if ao != -1 {
		goto ab
	}
	c = -1
a:
	m.G0 = b + 736
	return c
Q:
	*(*int32)(unsafe.Add(a, uint32(ez))) = ca + 1
	ab = ey + ca<<5
	*(*int32)(unsafe.Add(a, uint32(ab+52))) = af
	*(*int32)(unsafe.Add(a, uint32(ab+48))) = 3
	pV = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(ab+56))) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(ab+64))) = pW
	*(*int32)(unsafe.Add(a, uint32(ab+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(ab+72))) = ex
	eA = 0
	goto R
T:
	kJ = *(*int32)(unsafe.Add(a, uint32(eR)))
	aG = kJ
	goto U
Y:
	*(*int32)(unsafe.Add(a, uint32(fc))) = cr + 1
	ac = fb + cr<<5
	*(*int32)(unsafe.Add(a, uint32(ac+52))) = cq
	*(*int32)(unsafe.Add(a, uint32(ac+48))) = 11
	ql = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(ac+56))) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(ac+64))) = qm
	*(*int32)(unsafe.Add(a, uint32(ac+76))) = 16844052
	*(*int32)(unsafe.Add(a, uint32(ac+72))) = cq
	fd = 0
	goto Z
h:
	h2 = -1
	nX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h3 = nX + 36
	nY = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = nY + h2
	nZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ+28)))
	h4 = n0 + 20
	n1 = *(*int32)(unsafe.Add(a, uint32(h4)))
	av = n1 + 1
	*(*int32)(unsafe.Add(a, uint32(h4))) = av
	if av == -1 {
		c = h2
		goto a
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	by = *(*int32)(unsafe.Add(a, uint32(n2+28)))
	n3 = m.G0
	n = n3 - 16
	m.G0 = n
	h5 = by + 28
	bz = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bz
	h6 = by + 24
	n4 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(n))) = n4
	h7 = -1
	n5 = Fn4148(m, n, ak)
	a = m.M
	if n5 == h7 {
		ib = h7
		goto ac
	}
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = dt
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h8
	if h8 <= bz {
		goto ad
	}
	h9 = bz
	du = dt + bz<<2
ae:
	*(*int32)(unsafe.Add(a, uint32(du))) = -111
	ia = h9 + 1
	n6 = *(*int32)(unsafe.Add(a, uint32(by+28)))
	if ia < n6 {
		h9 = ia
		du = du + 4
		goto ae
	}
ad:
	n7 = *(*int32)(unsafe.Add(a, uint32(by+16)))
	*(*int32)(unsafe.Add(a, uint32(dt+ak<<2))) = n7
	ib = 0
ac:
	m.G0 = n + 16
	if ib == -1 {
		c = -1
		goto a
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dv = *(*int32)(unsafe.Add(a, uint32(n8+28)))
	n9 = 0
	r8 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r8
	r9 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r9
	bA = -1
	ic = 1
	id = b + 176
	oa = m.G0
	ie = 16
	Q = oa - ie
	m.G0 = Q
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 429496729644
	ig = dv + 8
	sa = *(*int64)(unsafe.Add(a, uint32(ig)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = sa
	dw = dv + ie
	ob = *(*int32)(unsafe.Add(a, uint32(dw)))
	oc = Fn4148(m, Q, ob+ic)
	a = m.M
	if oc == bA {
		dx = bA
		goto i
	}
	ih = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ih
	od = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(dv+12))) = od
	ii = *(*int32)(unsafe.Add(a, uint32(dw)))
	ij = ii + 1
	*(*int32)(unsafe.Add(a, uint32(dw))) = ij
	if ij == 0 {
		dx = bA
		goto i
	}
	bB = ih + ii*44
	*(*int32)(unsafe.Add(a, uint32(bB))) = 52
	*(*int32)(unsafe.Add(a, uint32(bB+4))) = ic
	sb = *(*int64)(unsafe.Add(a, uint32(id)))
	*(*int64)(unsafe.Add(a, uint32(bB+8))) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(id)+8))
	*(*int64)(unsafe.Add(a, uint32(bB+16))) = sc
	dx = 0
i:
	m.G0 = Q + 16
	if dx == -1 {
		c = bA
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dy = *(*int32)(unsafe.Add(a, uint32(oe+28)))
	of = 0
	sd = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sd
	se = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = se
	bC = -1
	ik = 1
	il = b + 160
	og = m.G0
	im = 16
	R = og - im
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 429496729644
	in = dy + 8
	sf = *(*int64)(unsafe.Add(a, uint32(in)))
	*(*int64)(unsafe.Add(a, uint32(R))) = sf
	dz = dy + im
	oh = *(*int32)(unsafe.Add(a, uint32(dz)))
	oi = Fn4148(m, R, oh+ik)
	a = m.M
	if oi == bC {
		dA = bC
		goto j
	}
	io = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	oj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(dy+12))) = oj
	ip = *(*int32)(unsafe.Add(a, uint32(dz)))
	iq = ip + 1
	*(*int32)(unsafe.Add(a, uint32(dz))) = iq
	if iq == 0 {
		dA = bC
		goto j
	}
	bD = io + ip*44
	*(*int32)(unsafe.Add(a, uint32(bD))) = 57
	*(*int32)(unsafe.Add(a, uint32(bD+4))) = ik
	sg = *(*int64)(unsafe.Add(a, uint32(il)))
	*(*int64)(unsafe.Add(a, uint32(bD+8))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(il)+8))
	*(*int64)(unsafe.Add(a, uint32(bD+16))) = sh
	dA = 0
j:
	m.G0 = R + 16
	if dA == -1 {
		c = bC
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dB = *(*int32)(unsafe.Add(a, uint32(ok+28)))
	ol = 0
	si = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = si
	sj = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sj
	bE = -1
	ir = b + 144
	om = m.G0
	is = 16
	S = om - is
	m.G0 = S
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 429496729644
	it = dB + 8
	sk = *(*int64)(unsafe.Add(a, uint32(it)))
	*(*int64)(unsafe.Add(a, uint32(S))) = sk
	dC = dB + is
	on = *(*int32)(unsafe.Add(a, uint32(dC)))
	oo = Fn4148(m, S, on+1)
	a = m.M
	if oo == bE {
		dD = bE
		goto k
	}
	iu = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iu
	op = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(dB+12))) = op
	iv = *(*int32)(unsafe.Add(a, uint32(dC)))
	iw = iv + 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = iw
	if iw == 0 {
		dD = bE
		goto k
	}
	bF = iu + iv*44
	*(*int32)(unsafe.Add(a, uint32(bF))) = 101
	*(*int32)(unsafe.Add(a, uint32(bF+4))) = av
	sl = *(*int64)(unsafe.Add(a, uint32(ir)))
	*(*int64)(unsafe.Add(a, uint32(bF+8))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(ir)+8))
	*(*int64)(unsafe.Add(a, uint32(bF+16))) = sm
	dD = 0
k:
	m.G0 = S + 16
	if dD == -1 {
		c = bE
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dE = *(*int32)(unsafe.Add(a, uint32(oq+28)))
	or = 0
	sn = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sn
	so = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = so
	bG = -1
	ix = b + 128
	os = m.G0
	iy = 16
	T = os - iy
	m.G0 = T
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 429496729644
	iz = dE + 8
	sp = *(*int64)(unsafe.Add(a, uint32(iz)))
	*(*int64)(unsafe.Add(a, uint32(T))) = sp
	dF = dE + iy
	ot = *(*int32)(unsafe.Add(a, uint32(dF)))
	ou = Fn4148(m, T, ot+1)
	a = m.M
	if ou == bG {
		dG = bG
		goto l
	}
	iA = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iA
	ov = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(dE+12))) = ov
	iB = *(*int32)(unsafe.Add(a, uint32(dF)))
	iC = iB + 1
	*(*int32)(unsafe.Add(a, uint32(dF))) = iC
	if iC == 0 {
		dG = bG
		goto l
	}
	bH = iA + iB*44
	*(*int32)(unsafe.Add(a, uint32(bH))) = 29
	*(*int32)(unsafe.Add(a, uint32(bH+4))) = or
	sq = *(*int64)(unsafe.Add(a, uint32(ix)))
	*(*int64)(unsafe.Add(a, uint32(bH+8))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(ix)+8))
	*(*int64)(unsafe.Add(a, uint32(bH+16))) = sr
	dG = 0
l:
	m.G0 = T + 16
	if dG == -1 {
		c = bG
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dH = *(*int32)(unsafe.Add(a, uint32(ow+28)))
	ox = 0
	ss = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ss
	st = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = st
	bI = -1
	iD = b + 112
	oy = m.G0
	iE = 16
	U = oy - iE
	m.G0 = U
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 429496729644
	iF = dH + 8
	su = *(*int64)(unsafe.Add(a, uint32(iF)))
	*(*int64)(unsafe.Add(a, uint32(U))) = su
	dI = dH + iE
	oz = *(*int32)(unsafe.Add(a, uint32(dI)))
	oA = Fn4148(m, U, oz+1)
	a = m.M
	if oA == bI {
		dJ = bI
		goto m
	}
	iG = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG
	oB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(dH+12))) = oB
	iH = *(*int32)(unsafe.Add(a, uint32(dI)))
	iI = iH + 1
	*(*int32)(unsafe.Add(a, uint32(dI))) = iI
	if iI == 0 {
		dJ = bI
		goto m
	}
	bJ = iG + iH*44
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 262
	*(*int32)(unsafe.Add(a, uint32(bJ+4))) = ox
	sv = *(*int64)(unsafe.Add(a, uint32(iD)))
	*(*int64)(unsafe.Add(a, uint32(bJ+8))) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(iD)+8))
	*(*int64)(unsafe.Add(a, uint32(bJ+16))) = sw
	dJ = 0
m:
	m.G0 = U + 16
	if dJ == -1 {
		c = bI
		goto a
	}
	oC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dK = *(*int32)(unsafe.Add(a, uint32(oC+28)))
	oD = 0
	sx = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sx
	sy = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sy
	bK = -1
	iJ = b + 96
	oE = m.G0
	iK = 16
	V = oE - iK
	m.G0 = V
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 429496729644
	iL = dK + 8
	sz = *(*int64)(unsafe.Add(a, uint32(iL)))
	*(*int64)(unsafe.Add(a, uint32(V))) = sz
	dL = dK + iK
	oF = *(*int32)(unsafe.Add(a, uint32(dL)))
	oG = Fn4148(m, V, oF+1)
	a = m.M
	if oG == bK {
		dM = bK
		goto n
	}
	iM = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iM
	oH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(dK+12))) = oH
	iN = *(*int32)(unsafe.Add(a, uint32(dL)))
	iO = iN + 1
	*(*int32)(unsafe.Add(a, uint32(dL))) = iO
	if iO == 0 {
		dM = bK
		goto n
	}
	bL = iM + iN*44
	*(*int32)(unsafe.Add(a, uint32(bL))) = 27
	*(*int32)(unsafe.Add(a, uint32(bL+4))) = oD
	sA = *(*int64)(unsafe.Add(a, uint32(iJ)))
	*(*int64)(unsafe.Add(a, uint32(bL+8))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(iJ)+8))
	*(*int64)(unsafe.Add(a, uint32(bL+16))) = sB
	dM = 0
n:
	m.G0 = V + 16
	if dM == -1 {
		c = bK
		goto a
	}
	oI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dN = *(*int32)(unsafe.Add(a, uint32(oI+28)))
	oJ = 0
	sC = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sC
	sD = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sD
	bM = -1
	iP = b + 80
	oK = m.G0
	iQ = 16
	W = oK - iQ
	m.G0 = W
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 429496729644
	iR = dN + 8
	sE = *(*int64)(unsafe.Add(a, uint32(iR)))
	*(*int64)(unsafe.Add(a, uint32(W))) = sE
	dO = dN + iQ
	oL = *(*int32)(unsafe.Add(a, uint32(dO)))
	oM = Fn4148(m, W, oL+1)
	a = m.M
	if oM == bM {
		dP = bM
		goto o
	}
	iS = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	oN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(dN+12))) = oN
	iT = *(*int32)(unsafe.Add(a, uint32(dO)))
	iU = iT + 1
	*(*int32)(unsafe.Add(a, uint32(dO))) = iU
	if iU == 0 {
		dP = bM
		goto o
	}
	bN = iS + iT*44
	*(*int32)(unsafe.Add(a, uint32(bN))) = 260
	*(*int32)(unsafe.Add(a, uint32(bN+4))) = ai
	sF = *(*int64)(unsafe.Add(a, uint32(iP)))
	*(*int64)(unsafe.Add(a, uint32(bN+8))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(iP)+8))
	*(*int64)(unsafe.Add(a, uint32(bN+16))) = sG
	dP = 0
o:
	m.G0 = W + 16
	if dP == -1 {
		c = bM
		goto a
	}
	oO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bO = *(*int32)(unsafe.Add(a, uint32(oO+28)))
	oP = m.G0
	o = oP - 16
	m.G0 = o
	iV = bO + 28
	bP = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bP
	iW = bO + 24
	oQ = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(o))) = oQ
	iX = -1
	oR = Fn4148(m, o, av)
	a = m.M
	if oR == iX {
		i1 = iX
		goto af
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = dQ
	iY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iY
	if iY <= bP {
		goto ag
	}
	iZ = bP
	dR = dQ + bP<<2
ah:
	*(*int32)(unsafe.Add(a, uint32(dR))) = -111
	i0 = iZ + 1
	oS = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	if i0 < oS {
		iZ = i0
		dR = dR + 4
		goto ah
	}
ag:
	oT = *(*int32)(unsafe.Add(a, uint32(bO+16)))
	*(*int32)(unsafe.Add(a, uint32(dQ+av<<2))) = oT
	i1 = 0
af:
	m.G0 = o + 16
	if i1 == -1 {
		c = -1
		goto a
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dS = *(*int32)(unsafe.Add(a, uint32(oU+28)))
	oV = 0
	sH = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sH
	sI = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sI
	bQ = -1
	i2 = b + 64
	oW = m.G0
	i3 = 16
	X = oW - i3
	m.G0 = X
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 429496729644
	i4 = dS + 8
	sJ = *(*int64)(unsafe.Add(a, uint32(i4)))
	*(*int64)(unsafe.Add(a, uint32(X))) = sJ
	dT = dS + i3
	oX = *(*int32)(unsafe.Add(a, uint32(dT)))
	oY = Fn4148(m, X, oX+1)
	a = m.M
	if oY == bQ {
		dU = bQ
		goto p
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i5
	oZ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(dS+12))) = oZ
	i6 = *(*int32)(unsafe.Add(a, uint32(dT)))
	i7 = i6 + 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = i7
	if i7 == 0 {
		dU = bQ
		goto p
	}
	bR = i5 + i6*44
	*(*int32)(unsafe.Add(a, uint32(bR))) = 262
	*(*int32)(unsafe.Add(a, uint32(bR+4))) = oV
	sK = *(*int64)(unsafe.Add(a, uint32(i2)))
	*(*int64)(unsafe.Add(a, uint32(bR+8))) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(i2)+8))
	*(*int64)(unsafe.Add(a, uint32(bR+16))) = sL
	dU = 0
p:
	m.G0 = X + 16
	if dU == -1 {
		c = bQ
		goto a
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dV = *(*int32)(unsafe.Add(a, uint32(o0+28)))
	o1 = 0
	sM = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sM
	sN = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sN
	bS = -1
	i8 = b + 48
	o2 = m.G0
	i9 = 16
	Y = o2 - i9
	m.G0 = Y
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 429496729644
	ja = dV + 8
	sO = *(*int64)(unsafe.Add(a, uint32(ja)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = sO
	dW = dV + i9
	o3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	o4 = Fn4148(m, Y, o3+1)
	a = m.M
	if o4 == bS {
		dX = bS
		goto q
	}
	jb = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jb
	o5 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(dV+12))) = o5
	jc = *(*int32)(unsafe.Add(a, uint32(dW)))
	jd = jc + 1
	*(*int32)(unsafe.Add(a, uint32(dW))) = jd
	if jd == 0 {
		dX = bS
		goto q
	}
	bT = jb + jc*44
	*(*int32)(unsafe.Add(a, uint32(bT))) = 116
	*(*int32)(unsafe.Add(a, uint32(bT+4))) = 2
	sP = *(*int64)(unsafe.Add(a, uint32(i8)))
	*(*int64)(unsafe.Add(a, uint32(bT+8))) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(i8)+8))
	*(*int64)(unsafe.Add(a, uint32(bT+16))) = sQ
	dX = 0
q:
	m.G0 = Y + 16
	if dX == -1 {
		c = bS
		goto a
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dY = *(*int32)(unsafe.Add(a, uint32(o6+28)))
	o7 = 0
	sR = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = sR
	sS = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = sS
	bU = -1
	je = b + 32
	o8 = m.G0
	jf = 16
	Z = o8 - jf
	m.G0 = Z
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 429496729644
	jg = dY + 8
	sT = *(*int64)(unsafe.Add(a, uint32(jg)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = sT
	dZ = dY + jf
	o9 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	pa = Fn4148(m, Z, o9+1)
	a = m.M
	if pa == bU {
		d0 = bU
		goto r
	}
	jh = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = jh
	pb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(dY+12))) = pb
	ji = *(*int32)(unsafe.Add(a, uint32(dZ)))
	jj = ji + 1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = jj
	if jj == 0 {
		d0 = bU
		goto r
	}
	bV = jh + ji*44
	*(*int32)(unsafe.Add(a, uint32(bV))) = 27
	*(*int32)(unsafe.Add(a, uint32(bV+4))) = o7
	sU = *(*int64)(unsafe.Add(a, uint32(je)))
	*(*int64)(unsafe.Add(a, uint32(bV+8))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(je)+8))
	*(*int64)(unsafe.Add(a, uint32(bV+16))) = sV
	d0 = 0
r:
	m.G0 = Z + 16
	if d0 == -1 {
		c = bU
		goto a
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d1 = *(*int32)(unsafe.Add(a, uint32(pc+28)))
	pd = 0
	sW = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = sW
	sX = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = sX
	bW = -1
	d2 = 16
	jk = b + d2
	pe = m.G0
	aa = pe - d2
	m.G0 = aa
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 429496729644
	jl = d1 + 8
	sY = *(*int64)(unsafe.Add(a, uint32(jl)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = sY
	d3 = d1 + d2
	pf = *(*int32)(unsafe.Add(a, uint32(d3)))
	pg = Fn4148(m, aa, pf+1)
	a = m.M
	if pg == bW {
		d4 = bW
		goto s
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jm
	ph = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(d1+12))) = ph
	jn = *(*int32)(unsafe.Add(a, uint32(d3)))
	jo = jn + 1
	*(*int32)(unsafe.Add(a, uint32(d3))) = jo
	if jo == 0 {
		d4 = bW
		goto s
	}
	bX = jm + jn*44
	*(*int32)(unsafe.Add(a, uint32(bX))) = 104
	*(*int32)(unsafe.Add(a, uint32(bX+4))) = pd
	sZ = *(*int64)(unsafe.Add(a, uint32(jk)))
	*(*int64)(unsafe.Add(a, uint32(bX+8))) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(jk)+8))
	*(*int64)(unsafe.Add(a, uint32(bX+16))) = s0
	d4 = 0
s:
	m.G0 = aa + 16
	if d4 == -1 {
		c = bW
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bY = *(*int32)(unsafe.Add(a, uint32(pi+28)))
	pj = m.G0
	p = pj - 16
	m.G0 = p
	jp = bY + 28
	bZ = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bZ
	jq = bY + 24
	pk = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(p))) = pk
	jr = -1
	pl = Fn4148(m, p, aj)
	a = m.M
	if pl == jr {
		jv = jr
		goto ai
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = d5
	js = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(jp))) = js
	if js <= bZ {
		goto aj
	}
	jt = bZ
	d6 = d5 + bZ<<2
ak:
	*(*int32)(unsafe.Add(a, uint32(d6))) = -111
	ju = jt + 1
	pm = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	if ju < pm {
		jt = ju
		d6 = d6 + 4
		goto ak
	}
aj:
	pn = *(*int32)(unsafe.Add(a, uint32(bY+16)))
	*(*int32)(unsafe.Add(a, uint32(d5+aj<<2))) = pn
	jv = 0
ai:
	m.G0 = p + 16
	if jv == -1 {
		c = -1
		goto a
	}
	po = 0
	s1 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s1
	s2 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b))) = s2
	d7 = -1
	pp = m.G0
	d = pp - 48
	m.G0 = d
	pq = Fn4261(m, l0)
	a = m.M
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s4
	pr = Fn5004(m, pq, 57, 3, d+32)
	a = m.M
	if pr == d7 {
		d8 = d7
		goto t
	}
	ps = Fn4261(m, l0)
	a = m.M
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s6
	jw = -1
	pt = Fn5004(m, ps, 27, 0, d+16)
	a = m.M
	if pt == jw {
		d8 = jw
		goto t
	}
	pu = Fn4261(m, l0)
	a = m.M
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = s8
	jx = -1
	pv = Fn5004(m, pu, 104, 1, d)
	a = m.M
	if pv == jx {
		goto al
	}
	jy = 0
am:
	d8 = jy
t:
	m.G0 = d + 48
	if d8 == -1 {
		c = d7
		goto a
	}
	pw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b0 = *(*int32)(unsafe.Add(a, uint32(pw+28)))
	px = m.G0
	q = px - 16
	m.G0 = q
	jz = b0 + 28
	b1 = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b1
	jA = b0 + 24
	py = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(q))) = py
	jB = -1
	pz = Fn4148(m, q, ah)
	a = m.M
	if pz == jB {
		jF = jB
		goto an
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = d9
	jC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jC
	if jC <= b1 {
		goto ao
	}
	jD = b1
	ea = d9 + b1<<2
ap:
	*(*int32)(unsafe.Add(a, uint32(ea))) = -111
	jE = jD + 1
	pA = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if jE < pA {
		jD = jE
		ea = ea + 4
		goto ap
	}
ao:
	pB = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	*(*int32)(unsafe.Add(a, uint32(d9+ah<<2))) = pB
	jF = 0
an:
	m.G0 = q + 16
	if jF == -1 {
		c = -1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if b2 == 0 {
		goto u
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if pC < 1 {
		goto u
	}
	eb = b2 + 8
	jG = 0
aq:
	jH = -1
	pD = *(*int32)(unsafe.Add(a, uint32(eb)))
	pE = Fn4179(m, l0, pD)
	a = m.M
	if pE == jH {
		c = jH
		goto a
	}
	jI = jG + 1
	pF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if jI < pF {
		eb = eb + 4
		jG = jI
		goto aq
	}
u:
	pG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b3 = *(*int32)(unsafe.Add(a, uint32(pG+28)))
	pH = m.G0
	r = pH - 16
	m.G0 = r
	jJ = b3 + 28
	b4 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b4
	jK = b3 + 24
	pI = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(r))) = pI
	jL = -1
	pJ = Fn4148(m, r, ai)
	a = m.M
	if pJ == jL {
		jP = jL
		goto ar
	}
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = ec
	jM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jM
	if jM <= b4 {
		goto as
	}
	jN = b4
	ed = ec + b4<<2
at:
	*(*int32)(unsafe.Add(a, uint32(ed))) = -111
	jO = jN + 1
	pK = *(*int32)(unsafe.Add(a, uint32(b3+28)))
	if jO < pK {
		jN = jO
		ed = ed + 4
		goto at
	}
as:
	pL = *(*int32)(unsafe.Add(a, uint32(b3+16)))
	*(*int32)(unsafe.Add(a, uint32(ec+ai<<2))) = pL
	jP = 0
ar:
	m.G0 = r + 16
	if jP == -1 {
		goto au
	}
	jQ = 0
av:
	c = jQ
	goto a
ab:
	lc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc+28)))
	fh = ld + 20
	le = *(*int32)(unsafe.Add(a, uint32(fh)))
	ad = le + 1
	*(*int32)(unsafe.Add(a, uint32(fh))) = ad
	if ad == -1 {
		c = -1
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf+28)))
	fi = lg + 20
	lh = *(*int32)(unsafe.Add(a, uint32(fi)))
	ap = lh + 1
	*(*int32)(unsafe.Add(a, uint32(fi))) = ap
	if ap == -1 {
		c = -1
		goto a
	}
	if an != 0 {
		goto aw
	}
	li = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cs = *(*int32)(unsafe.Add(a, uint32(li+28)))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = qo
	aO = -1
	fj = b + 576
	lj = m.G0
	fk = 16
	y = lj - fk
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 429496729644
	fl = cs + 8
	qp = *(*int64)(unsafe.Add(a, uint32(fl)))
	*(*int64)(unsafe.Add(a, uint32(y))) = qp
	ct = cs + fk
	lk = *(*int32)(unsafe.Add(a, uint32(ct)))
	ll = Fn4148(m, y, lk+1)
	a = m.M
	if ll == aO {
		cu = aO
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm
	lm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(cs+12))) = lm
	fn = *(*int32)(unsafe.Add(a, uint32(ct)))
	fo = fn + 1
	*(*int32)(unsafe.Add(a, uint32(ct))) = fo
	if fo == 0 {
		cu = aO
		goto v
	}
	aP = fm + fn*44
	*(*int32)(unsafe.Add(a, uint32(aP))) = 44
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = 0
	qq = *(*int64)(unsafe.Add(a, uint32(fj)))
	*(*int64)(unsafe.Add(a, uint32(aP+8))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(fj)+8))
	*(*int64)(unsafe.Add(a, uint32(aP+16))) = qr
	cu = 0
v:
	m.G0 = y + 16
	if cu == -1 {
		c = aO
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cv = *(*int32)(unsafe.Add(a, uint32(ln+28)))
	qs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = qt
	aQ = -1
	fp = b + 560
	lo = m.G0
	fq = 16
	z = lo - fq
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 429496729644
	fr = cv + 8
	qu = *(*int64)(unsafe.Add(a, uint32(fr)))
	*(*int64)(unsafe.Add(a, uint32(z))) = qu
	cw = cv + fq
	lp = *(*int32)(unsafe.Add(a, uint32(cw)))
	lq = Fn4148(m, z, lp+1)
	a = m.M
	if lq == aQ {
		cx = aQ
		goto w
	}
	fs = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	lr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(cv+12))) = lr
	ft = *(*int32)(unsafe.Add(a, uint32(cw)))
	fu = ft + 1
	*(*int32)(unsafe.Add(a, uint32(cw))) = fu
	if fu == 0 {
		cx = aQ
		goto w
	}
	aR = fs + ft*44
	*(*int32)(unsafe.Add(a, uint32(aR))) = 57
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = 2
	qv = *(*int64)(unsafe.Add(a, uint32(fp)))
	*(*int64)(unsafe.Add(a, uint32(aR+8))) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(fp)+8))
	*(*int64)(unsafe.Add(a, uint32(aR+16))) = qw
	cx = 0
w:
	m.G0 = z + 16
	if cx == -1 {
		c = aQ
		goto a
	}
aw:
	fv = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if fv == 0 {
		goto ax
	}
	fw = -1
	ls = Fn4150(m, l0, fv)
	a = m.M
	if ls == fw {
		c = fw
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cy = *(*int32)(unsafe.Add(a, uint32(lt+28)))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = qy
	aS = -1
	fx = b + 544
	lu = m.G0
	fy = 16
	A = lu - fy
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 429496729644
	fz = cy + 8
	qz = *(*int64)(unsafe.Add(a, uint32(fz)))
	*(*int64)(unsafe.Add(a, uint32(A))) = qz
	cz = cy + fy
	lv = *(*int32)(unsafe.Add(a, uint32(cz)))
	lw = Fn4148(m, A, lv+1)
	a = m.M
	if lw == aS {
		cA = aS
		goto x
	}
	fA = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	lx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(cy+12))) = lx
	fB = *(*int32)(unsafe.Add(a, uint32(cz)))
	fC = fB + 1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fC
	if fC == 0 {
		cA = aS
		goto x
	}
	aT = fA + fB*44
	*(*int32)(unsafe.Add(a, uint32(aT))) = 5
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = 0
	qA = *(*int64)(unsafe.Add(a, uint32(fx)))
	*(*int64)(unsafe.Add(a, uint32(aT+8))) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(fx)+8))
	*(*int64)(unsafe.Add(a, uint32(aT+16))) = qB
	cA = 0
x:
	m.G0 = A + 16
	if cA == -1 {
		c = aS
		goto a
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cB = *(*int32)(unsafe.Add(a, uint32(ly+28)))
	qC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = qD
	aU = -1
	fD = 1
	fE = b + 528
	lz = m.G0
	fF = 16
	B = lz - fF
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 429496729644
	fG = cB + 8
	qE = *(*int64)(unsafe.Add(a, uint32(fG)))
	*(*int64)(unsafe.Add(a, uint32(B))) = qE
	cC = cB + fF
	lA = *(*int32)(unsafe.Add(a, uint32(cC)))
	lB = Fn4148(m, B, lA+fD)
	a = m.M
	if lB == aU {
		cD = aU
		goto y
	}
	fH = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fH
	lC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(cB+12))) = lC
	fI = *(*int32)(unsafe.Add(a, uint32(cC)))
	fJ = fI + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fJ
	if fJ == 0 {
		cD = aU
		goto y
	}
	aV = fH + fI*44
	*(*int32)(unsafe.Add(a, uint32(aV))) = 57
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = fD
	qF = *(*int64)(unsafe.Add(a, uint32(fE)))
	*(*int64)(unsafe.Add(a, uint32(aV+8))) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(fE)+8))
	*(*int64)(unsafe.Add(a, uint32(aV+16))) = qG
	cD = 0
y:
	m.G0 = B + 16
	if cD == -1 {
		c = aU
		goto a
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cE = *(*int32)(unsafe.Add(a, uint32(lD+28)))
	qH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = qI
	aW = -1
	fK = b + 512
	lE = m.G0
	fL = 16
	C = lE - fL
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 429496729644
	fM = cE + 8
	qJ = *(*int64)(unsafe.Add(a, uint32(fM)))
	*(*int64)(unsafe.Add(a, uint32(C))) = qJ
	cF = cE + fL
	lF = *(*int32)(unsafe.Add(a, uint32(cF)))
	lG = Fn4148(m, C, lF+1)
	a = m.M
	if lG == aW {
		cG = aW
		goto z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	lH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(cE+12))) = lH
	fO = *(*int32)(unsafe.Add(a, uint32(cF)))
	fP = fO + 1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fP
	if fP == 0 {
		cG = aW
		goto z
	}
	aX = fN + fO*44
	*(*int32)(unsafe.Add(a, uint32(aX))) = 100
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = ap
	qK = *(*int64)(unsafe.Add(a, uint32(fK)))
	*(*int64)(unsafe.Add(a, uint32(aX+8))) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(fK)+8))
	*(*int64)(unsafe.Add(a, uint32(aX+16))) = qL
	cG = 0
z:
	m.G0 = C + 16
	if cG == -1 {
		c = aW
		goto a
	}
ax:
	lI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI+28)))
	fQ = lJ + 20
	lK = *(*int32)(unsafe.Add(a, uint32(fQ)))
	aq = lK + 1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = aq
	if aq == -1 {
		c = -1
		goto a
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL+28)))
	fR = lM + 20
	lN = *(*int32)(unsafe.Add(a, uint32(fR)))
	ar = lN + 1
	*(*int32)(unsafe.Add(a, uint32(fR))) = ar
	if ar == -1 {
		c = -1
		goto a
	}
	g = x + 8
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if fS == 0 {
		goto ay
	}
	qM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = qN
	fT = -1
	lO = Fn4173(m, l0, b+496, fS, 2)
	a = m.M
	if lO == fT {
		c = fT
		goto a
	}
az:
	lU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cK = *(*int32)(unsafe.Add(a, uint32(lU+28)))
	qT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qU
	a0 = -1
	f0 = b + 464
	lV = m.G0
	f1 = 16
	E = lV - f1
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 429496729644
	f2 = cK + 8
	qV = *(*int64)(unsafe.Add(a, uint32(f2)))
	*(*int64)(unsafe.Add(a, uint32(E))) = qV
	cL = cK + f1
	lW = *(*int32)(unsafe.Add(a, uint32(cL)))
	lX = Fn4148(m, E, lW+1)
	a = m.M
	if lX == a0 {
		cM = a0
		goto A
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	lY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(cK+12))) = lY
	f4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	f5 = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = f5
	if f5 == 0 {
		cM = a0
		goto A
	}
	a1 = f3 + f4*44
	*(*int32)(unsafe.Add(a, uint32(a1))) = 263
	*(*int32)(unsafe.Add(a, uint32(a1+4))) = aq
	qW = *(*int64)(unsafe.Add(a, uint32(f0)))
	*(*int64)(unsafe.Add(a, uint32(a1+8))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(f0)+8))
	*(*int64)(unsafe.Add(a, uint32(a1+16))) = qX
	cM = 0
A:
	m.G0 = E + 16
	if cM == -1 {
		c = a0
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a2 = *(*int32)(unsafe.Add(a, uint32(lZ+28)))
	l2 = m.G0
	h = l2 - 16
	m.G0 = h
	f6 = a2 + 28
	a3 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a3
	f7 = a2 + 24
	l3 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l3
	f8 = -1
	l4 = Fn4148(m, h, ar)
	a = m.M
	if l4 == f8 {
		gc = f8
		goto aA
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = cN
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f9
	if f9 <= a3 {
		goto aB
	}
	ga = a3
	cO = cN + a3<<2
aC:
	*(*int32)(unsafe.Add(a, uint32(cO))) = -111
	gb = ga + 1
	l5 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	if gb < l5 {
		ga = gb
		cO = cO + 4
		goto aC
	}
aB:
	l6 = *(*int32)(unsafe.Add(a, uint32(a2+16)))
	*(*int32)(unsafe.Add(a, uint32(cN+ar<<2))) = l6
	gc = 0
aA:
	m.G0 = h + 16
	if gc == -1 {
		c = -1
		goto a
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(g)))
	qY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = qZ
	gd = -1
	a4 = b + 448
	l8 = m.G0
	as = l8 - 16
	m.G0 = as
	ge = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gf = ge + 36
	cP = *(*int32)(unsafe.Add(a, uint32(gf)))
	if cP < 21 {
		goto aD
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(as))) = q1
	l9 = Fn4243(m, l0, as, 16813400, 0)
	a = m.M
	gg = -1
aE:
	m.G0 = as + 16
	if gg == -1 {
		c = gd
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if a5 == 0 {
		goto B
	}
	ma = *(*int32)(unsafe.Add(a, uint32(a5)))
	if ma < 1 {
		goto B
	}
	cQ = a5 + 8
	gh = 0
aF:
	gi = -1
	mb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	mc = Fn4179(m, l0, mb)
	a = m.M
	if mc == gi {
		c = gi
		goto a
	}
	gj = gh + 1
	md = *(*int32)(unsafe.Add(a, uint32(a5)))
	if gj < md {
		cQ = cQ + 4
		gh = gj
		goto aF
	}
B:
	me = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	gk = me + 36
	mf = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = mf + -1
	mg = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cR = *(*int32)(unsafe.Add(a, uint32(mg+28)))
	mh = 0
	q4 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q4
	q5 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q5
	a6 = -1
	gl = b + 432
	mi = m.G0
	gm = 16
	F = mi - gm
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 429496729644
	gn = cR + 8
	q6 = *(*int64)(unsafe.Add(a, uint32(gn)))
	*(*int64)(unsafe.Add(a, uint32(F))) = q6
	cS = cR + gm
	mj = *(*int32)(unsafe.Add(a, uint32(cS)))
	mk = Fn4148(m, F, mj+1)
	a = m.M
	if mk == a6 {
		cT = a6
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	ml = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(cR+12))) = ml
	gq = *(*int32)(unsafe.Add(a, uint32(cS)))
	gr = gq + 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = gr
	if gr == 0 {
		cT = a6
		goto C
	}
	a7 = gp + gq*44
	*(*int32)(unsafe.Add(a, uint32(a7))) = 262
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = mh
	q7 = *(*int64)(unsafe.Add(a, uint32(gl)))
	*(*int64)(unsafe.Add(a, uint32(a7+8))) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(gl)+8))
	*(*int64)(unsafe.Add(a, uint32(a7+16))) = q8
	cT = 0
C:
	m.G0 = F + 16
	if cT == -1 {
		c = a6
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(g)))
	if mm == 0 {
		goto aG
	}
	mn = 0
	q9 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q9
	ra = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ra
	gs = b + 416
	mo = m.G0
	at = mo - 16
	m.G0 = at
	gt = Fn4235(m, l0, 19619644)
	a = m.M
	if mn <= gt {
		goto aH
	}
	gw = -1
aI:
	m.G0 = at + 16
	if gw == -1 {
		c = -1
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(g)))
	ms = 0
	rd = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = rd
	re = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = re
	gx = -1
	mt = Fn4173(m, l0, b+400, mr, 2)
	a = m.M
	if mt == gx {
		c = gx
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(g)))
	mv = 0
	rf = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = rf
	rg = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = rg
	gy = -1
	mw = Fn4173(m, l0, b+384, mu, 3)
	a = m.M
	if mw == gy {
		c = gy
		goto a
	}
aG:
	mx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cU = *(*int32)(unsafe.Add(a, uint32(mx+28)))
	my = 0
	rh = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = rh
	ri = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ri
	a8 = -1
	gz = b + 368
	mz = m.G0
	gA = 16
	G = mz - gA
	m.G0 = G
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 429496729644
	gB = cU + 8
	rj = *(*int64)(unsafe.Add(a, uint32(gB)))
	*(*int64)(unsafe.Add(a, uint32(G))) = rj
	cV = cU + gA
	mA = *(*int32)(unsafe.Add(a, uint32(cV)))
	mB = Fn4148(m, G, mA+1)
	a = m.M
	if mB == a8 {
		cW = a8
		goto D
	}
	gC = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	mC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(cU+12))) = mC
	gD = *(*int32)(unsafe.Add(a, uint32(cV)))
	gE = gD + 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = gE
	if gE == 0 {
		cW = a8
		goto D
	}
	a9 = gC + gD*44
	*(*int32)(unsafe.Add(a, uint32(a9))) = 260
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = ao
	rk = *(*int64)(unsafe.Add(a, uint32(gz)))
	*(*int64)(unsafe.Add(a, uint32(a9+8))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(gz)+8))
	*(*int64)(unsafe.Add(a, uint32(a9+16))) = rl
	cW = 0
D:
	m.G0 = G + 16
	if cW == -1 {
		c = a8
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ba = *(*int32)(unsafe.Add(a, uint32(mD+28)))
	mE = m.G0
	i = mE - 16
	m.G0 = i
	gF = ba + 28
	bb = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bb
	gG = ba + 24
	mF = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = mF
	gH = -1
	mG = Fn4148(m, i, aq)
	a = m.M
	if mG == gH {
		gL = gH
		goto aJ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = cX
	gI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gI
	if gI <= bb {
		goto aK
	}
	gJ = bb
	cY = cX + bb<<2
aL:
	*(*int32)(unsafe.Add(a, uint32(cY))) = -111
	gK = gJ + 1
	mH = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	if gK < mH {
		gJ = gK
		cY = cY + 4
		goto aL
	}
aK:
	mI = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	*(*int32)(unsafe.Add(a, uint32(cX+aq<<2))) = mI
	gL = 0
aJ:
	m.G0 = i + 16
	if gL == -1 {
		c = -1
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if mJ == 0 {
		goto aM
	}
	mK = 0
	rm = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rm
	rn = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rn
	gM = b + 352
	mL = m.G0
	au = mL - 16
	m.G0 = au
	gN = Fn4235(m, l0, 19619644)
	a = m.M
	if mK <= gN {
		goto aN
	}
	gQ = -1
aO:
	m.G0 = au + 16
	if gQ == -1 {
		c = -1
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(g)))
	mP = 0
	rq = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rq
	rr = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rr
	gR = -1
	mQ = Fn4173(m, l0, b+336, mO, 2)
	a = m.M
	if mQ == gR {
		c = gR
		goto a
	}
	mR = *(*int32)(unsafe.Add(a, uint32(g)))
	mS = 0
	rs = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = rs
	rt = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = rt
	gS = -1
	mT = Fn4173(m, l0, b+320, mR, 3)
	a = m.M
	if mT == gS {
		c = gS
		goto a
	}
aM:
	mU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cZ = *(*int32)(unsafe.Add(a, uint32(mU+28)))
	mV = 0
	ru = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ru
	rv = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = rv
	bc = -1
	gT = b + 304
	mW = m.G0
	gU = 16
	H = mW - gU
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 429496729644
	gV = cZ + 8
	rw = *(*int64)(unsafe.Add(a, uint32(gV)))
	*(*int64)(unsafe.Add(a, uint32(H))) = rw
	c0 = cZ + gU
	mX = *(*int32)(unsafe.Add(a, uint32(c0)))
	mY = Fn4148(m, H, mX+1)
	a = m.M
	if mY == bc {
		c1 = bc
		goto E
	}
	gW = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gW
	mZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(cZ+12))) = mZ
	gX = *(*int32)(unsafe.Add(a, uint32(c0)))
	gY = gX + 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = gY
	if gY == 0 {
		c1 = bc
		goto E
	}
	bd = gW + gX*44
	*(*int32)(unsafe.Add(a, uint32(bd))) = 77
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = 3
	rx = *(*int64)(unsafe.Add(a, uint32(gT)))
	*(*int64)(unsafe.Add(a, uint32(bd+8))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(gT)+8))
	*(*int64)(unsafe.Add(a, uint32(bd+16))) = ry
	c1 = 0
E:
	m.G0 = H + 16
	if c1 == -1 {
		c = bc
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c2 = *(*int32)(unsafe.Add(a, uint32(m0+28)))
	m1 = 0
	rz = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = rz
	rA = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = rA
	be = -1
	gZ = b + 288
	m2 = m.G0
	g0 = 16
	I = m2 - g0
	m.G0 = I
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 429496729644
	g1 = c2 + 8
	rB = *(*int64)(unsafe.Add(a, uint32(g1)))
	*(*int64)(unsafe.Add(a, uint32(I))) = rB
	c3 = c2 + g0
	m3 = *(*int32)(unsafe.Add(a, uint32(c3)))
	m4 = Fn4148(m, I, m3+1)
	a = m.M
	if m4 == be {
		c4 = be
		goto F
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g2
	m5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c2+12))) = m5
	g3 = *(*int32)(unsafe.Add(a, uint32(c3)))
	g4 = g3 + 1
	*(*int32)(unsafe.Add(a, uint32(c3))) = g4
	if g4 == 0 {
		c4 = be
		goto F
	}
	bf = g2 + g3*44
	*(*int32)(unsafe.Add(a, uint32(bf))) = 29
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = m1
	rC = *(*int64)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(bf+8))) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(gZ)+8))
	*(*int64)(unsafe.Add(a, uint32(bf+16))) = rD
	c4 = 0
F:
	m.G0 = I + 16
	if c4 == -1 {
		c = be
		goto a
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c5 = *(*int32)(unsafe.Add(a, uint32(m6+28)))
	m7 = 0
	rE = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = rE
	rF = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = rF
	bg = -1
	g5 = b + 272
	m8 = m.G0
	g6 = 16
	J = m8 - g6
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 429496729644
	g7 = c5 + 8
	rG = *(*int64)(unsafe.Add(a, uint32(g7)))
	*(*int64)(unsafe.Add(a, uint32(J))) = rG
	c6 = c5 + g6
	m9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	na = Fn4148(m, J, m9+1)
	a = m.M
	if na == bg {
		c7 = bg
		goto G
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8
	nb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c5+12))) = nb
	g9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	ha = g9 + 1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ha
	if ha == 0 {
		c7 = bg
		goto G
	}
	bh = g8 + g9*44
	*(*int32)(unsafe.Add(a, uint32(bh))) = 260
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = ad
	rH = *(*int64)(unsafe.Add(a, uint32(g5)))
	*(*int64)(unsafe.Add(a, uint32(bh+8))) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(g5)+8))
	*(*int64)(unsafe.Add(a, uint32(bh+16))) = rI
	c7 = 0
G:
	m.G0 = J + 16
	if c7 == -1 {
		c = bg
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bi = *(*int32)(unsafe.Add(a, uint32(nc+28)))
	nd = m.G0
	j = nd - 16
	m.G0 = j
	hb = bi + 28
	bj = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bj
	hc = bi + 24
	ne = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ne
	hd = -1
	nf = Fn4148(m, j, ao)
	a = m.M
	if nf == hd {
		hh = hd
		goto aP
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = c8
	he = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(hb))) = he
	if he <= bj {
		goto aQ
	}
	hf = bj
	c9 = c8 + bj<<2
aR:
	*(*int32)(unsafe.Add(a, uint32(c9))) = -111
	hg = hf + 1
	ng = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if hg < ng {
		hf = hg
		c9 = c9 + 4
		goto aR
	}
aQ:
	nh = *(*int32)(unsafe.Add(a, uint32(bi+16)))
	*(*int32)(unsafe.Add(a, uint32(c8+ao<<2))) = nh
	hh = 0
aP:
	m.G0 = j + 16
	if hh == -1 {
		c = -1
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	da = *(*int32)(unsafe.Add(a, uint32(ni+28)))
	nj = 0
	rJ = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = rJ
	rK = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = rK
	bk = -1
	hi = b + 256
	nk = m.G0
	hj = 16
	K = nk - hj
	m.G0 = K
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 429496729644
	hk = da + 8
	rL = *(*int64)(unsafe.Add(a, uint32(hk)))
	*(*int64)(unsafe.Add(a, uint32(K))) = rL
	db = da + hj
	nl = *(*int32)(unsafe.Add(a, uint32(db)))
	nm = Fn4148(m, K, nl+1)
	a = m.M
	if nm == bk {
		dc = bk
		goto H
	}
	hl = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl
	nn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(da+12))) = nn
	hm = *(*int32)(unsafe.Add(a, uint32(db)))
	hn = hm + 1
	*(*int32)(unsafe.Add(a, uint32(db))) = hn
	if hn == 0 {
		dc = bk
		goto H
	}
	bl = hl + hm*44
	*(*int32)(unsafe.Add(a, uint32(bl))) = 25
	*(*int32)(unsafe.Add(a, uint32(bl+4))) = nj
	rM = *(*int64)(unsafe.Add(a, uint32(hi)))
	*(*int64)(unsafe.Add(a, uint32(bl+8))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(hi)+8))
	*(*int64)(unsafe.Add(a, uint32(bl+16))) = rN
	dc = 0
H:
	m.G0 = K + 16
	if dc == -1 {
		c = bk
		goto a
	}
	no = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dd = *(*int32)(unsafe.Add(a, uint32(no+28)))
	np = 0
	rO = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = rO
	rP = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = rP
	bm = -1
	ho = b + 240
	nq = m.G0
	hp = 16
	L = nq - hp
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 429496729644
	hq = dd + 8
	rQ = *(*int64)(unsafe.Add(a, uint32(hq)))
	*(*int64)(unsafe.Add(a, uint32(L))) = rQ
	de = dd + hp
	nr = *(*int32)(unsafe.Add(a, uint32(de)))
	ns = Fn4148(m, L, nr+1)
	a = m.M
	if ns == bm {
		df = bm
		goto I
	}
	hr = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr
	nt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(dd+12))) = nt
	hs = *(*int32)(unsafe.Add(a, uint32(de)))
	ht = hs + 1
	*(*int32)(unsafe.Add(a, uint32(de))) = ht
	if ht == 0 {
		df = bm
		goto I
	}
	bn = hr + hs*44
	*(*int32)(unsafe.Add(a, uint32(bn))) = 260
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = ad
	rR = *(*int64)(unsafe.Add(a, uint32(ho)))
	*(*int64)(unsafe.Add(a, uint32(bn+8))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(ho)+8))
	*(*int64)(unsafe.Add(a, uint32(bn+16))) = rS
	df = 0
I:
	m.G0 = L + 16
	if df == -1 {
		c = bm
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bo = *(*int32)(unsafe.Add(a, uint32(nu+28)))
	nv = m.G0
	k = nv - 16
	m.G0 = k
	hu = bo + 28
	bp = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bp
	hv = bo + 24
	nw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(k))) = nw
	hw = -1
	nx = Fn4148(m, k, ap)
	a = m.M
	if nx == hw {
		hA = hw
		goto aS
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = dg
	hx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hx
	if hx <= bp {
		goto aT
	}
	hy = bp
	dh = dg + bp<<2
aU:
	*(*int32)(unsafe.Add(a, uint32(dh))) = -111
	hz = hy + 1
	ny = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	if hz < ny {
		hy = hz
		dh = dh + 4
		goto aU
	}
aT:
	nz = *(*int32)(unsafe.Add(a, uint32(bo+16)))
	*(*int32)(unsafe.Add(a, uint32(dg+ap<<2))) = nz
	hA = 0
aS:
	m.G0 = k + 16
	if hA == -1 {
		c = -1
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	di = *(*int32)(unsafe.Add(a, uint32(nA+28)))
	rT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = rU
	bq = -1
	hB = b + 224
	nB = m.G0
	hC = 16
	N = nB - hC
	m.G0 = N
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 429496729644
	hD = di + 8
	rV = *(*int64)(unsafe.Add(a, uint32(hD)))
	*(*int64)(unsafe.Add(a, uint32(N))) = rV
	dj = di + hC
	nC = *(*int32)(unsafe.Add(a, uint32(dj)))
	nD = Fn4148(m, N, nC+1)
	a = m.M
	if nD == bq {
		dk = bq
		goto J
	}
	hE = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	nE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(di+12))) = nE
	hF = *(*int32)(unsafe.Add(a, uint32(dj)))
	hG = hF + 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = hG
	if hG == 0 {
		dk = bq
		goto J
	}
	br = hE + hF*44
	*(*int32)(unsafe.Add(a, uint32(br))) = 29
	*(*int32)(unsafe.Add(a, uint32(br+4))) = 0
	rW = *(*int64)(unsafe.Add(a, uint32(hB)))
	*(*int64)(unsafe.Add(a, uint32(br+8))) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(hB)+8))
	*(*int64)(unsafe.Add(a, uint32(br+16))) = rX
	dk = 0
J:
	m.G0 = N + 16
	if dk == -1 {
		c = bq
		goto a
	}
	nF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bs = *(*int32)(unsafe.Add(a, uint32(nF+28)))
	nG = m.G0
	l = nG - 16
	m.G0 = l
	hH = bs + 28
	bt = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bt
	hI = bs + 24
	nH = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = nH
	hJ = -1
	nI = Fn4148(m, l, ad)
	a = m.M
	if nI == hJ {
		hN = hJ
		goto aV
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = dl
	hK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hK
	if hK <= bt {
		goto aW
	}
	hL = bt
	dm = dl + bt<<2
aX:
	*(*int32)(unsafe.Add(a, uint32(dm))) = -111
	hM = hL + 1
	nJ = *(*int32)(unsafe.Add(a, uint32(bs+28)))
	if hM < nJ {
		hL = hM
		dm = dm + 4
		goto aX
	}
aW:
	nK = *(*int32)(unsafe.Add(a, uint32(bs+16)))
	*(*int32)(unsafe.Add(a, uint32(dl+ad<<2))) = nK
	hN = 0
aV:
	m.G0 = l + 16
	if hN == -1 {
		c = -1
		goto a
	}
	if an != aG+-1 {
		goto aY
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dn = *(*int32)(unsafe.Add(a, uint32(nL+28)))
	nM = 0
	rY = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = rY
	rZ = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = rZ
	bu = -1
	hO = 1
	hP = b + 208
	nN = m.G0
	hQ = 16
	O = nN - hQ
	m.G0 = O
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 429496729644
	hR = dn + 8
	r0 = *(*int64)(unsafe.Add(a, uint32(hR)))
	*(*int64)(unsafe.Add(a, uint32(O))) = r0
	do = dn + hQ
	nO = *(*int32)(unsafe.Add(a, uint32(do)))
	nP = Fn4148(m, O, nO+hO)
	a = m.M
	if nP == bu {
		dp = bu
		goto K
	}
	hS = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hS
	nQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(dn+12))) = nQ
	hT = *(*int32)(unsafe.Add(a, uint32(do)))
	hU = hT + 1
	*(*int32)(unsafe.Add(a, uint32(do))) = hU
	if hU == 0 {
		dp = bu
		goto K
	}
	bv = hS + hT*44
	*(*int32)(unsafe.Add(a, uint32(bv))) = 77
	*(*int32)(unsafe.Add(a, uint32(bv+4))) = hO
	r1 = *(*int64)(unsafe.Add(a, uint32(hP)))
	*(*int64)(unsafe.Add(a, uint32(bv+8))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(hP)+8))
	*(*int64)(unsafe.Add(a, uint32(bv+16))) = r2
	dp = 0
K:
	m.G0 = O + 16
	if dp == -1 {
		c = bu
		goto a
	}
	nR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dq = *(*int32)(unsafe.Add(a, uint32(nR+28)))
	nS = 0
	r3 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r3
	r4 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r4
	bw = -1
	hV = b + 192
	nT = m.G0
	hW = 16
	P = nT - hW
	m.G0 = P
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 429496729644
	hX = dq + 8
	r5 = *(*int64)(unsafe.Add(a, uint32(hX)))
	*(*int64)(unsafe.Add(a, uint32(P))) = r5
	dr = dq + hW
	nU = *(*int32)(unsafe.Add(a, uint32(dr)))
	nV = Fn4148(m, P, nU+1)
	a = m.M
	if nV == bw {
		ds = bw
		goto L
	}
	hY = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hY
	nW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(dq+12))) = nW
	hZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	h0 = hZ + 1
	*(*int32)(unsafe.Add(a, uint32(dr))) = h0
	if h0 == 0 {
		ds = bw
		goto L
	}
	bx = hY + hZ*44
	*(*int32)(unsafe.Add(a, uint32(bx))) = 260
	*(*int32)(unsafe.Add(a, uint32(bx+4))) = ak
	r6 = *(*int64)(unsafe.Add(a, uint32(hV)))
	*(*int64)(unsafe.Add(a, uint32(bx+8))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(hV)+8))
	*(*int64)(unsafe.Add(a, uint32(bx+16))) = r7
	ds = 0
L:
	m.G0 = P + 16
	if ds == -1 {
		c = bw
		goto a
	}
aY:
	h1 = an + 1
	if h1 != aG {
		an = h1
		goto aa
	}
	goto h
ay:
	lP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cH = *(*int32)(unsafe.Add(a, uint32(lP+28)))
	qO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = qP
	aY = -1
	fU = b + 480
	lQ = m.G0
	fV = 16
	D = lQ - fV
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 429496729644
	fW = cH + 8
	qQ = *(*int64)(unsafe.Add(a, uint32(fW)))
	*(*int64)(unsafe.Add(a, uint32(D))) = qQ
	cI = cH + fV
	lR = *(*int32)(unsafe.Add(a, uint32(cI)))
	lS = Fn4148(m, D, lR+1)
	a = m.M
	if lS == aY {
		cJ = aY
		goto M
	}
	fX = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX
	lT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(cH+12))) = lT
	fY = *(*int32)(unsafe.Add(a, uint32(cI)))
	fZ = fY + 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fZ
	if fZ == 0 {
		cJ = aY
		goto M
	}
	aZ = fX + fY*44
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 29
	*(*int32)(unsafe.Add(a, uint32(aZ+4))) = 0
	qR = *(*int64)(unsafe.Add(a, uint32(fU)))
	*(*int64)(unsafe.Add(a, uint32(aZ+8))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(fU)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ+16))) = qS
	cJ = 0
M:
	m.G0 = D + 16
	if cJ == -1 {
		c = aY
		goto a
	}
	goto az
aD:
	*(*int32)(unsafe.Add(a, uint32(gf))) = cP + 1
	ae = ge + cP<<5
	*(*int32)(unsafe.Add(a, uint32(ae+52))) = ar
	*(*int32)(unsafe.Add(a, uint32(ae+48))) = 8
	q2 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(ae+56))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(ae+64))) = q3
	*(*int32)(unsafe.Add(a, uint32(ae+76))) = l7
	*(*int32)(unsafe.Add(a, uint32(ae+72))) = gd
	gg = 0
	goto aE
aH:
	mp = Fn4261(m, l0)
	a = m.M
	rb = *(*int64)(unsafe.Add(a, uint32(gs)+8))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(gs)))
	*(*int64)(unsafe.Add(a, uint32(at))) = rc
	gu = -1
	mq = Fn5004(m, mp, 81, gt, at)
	a = m.M
	if mq == gu {
		goto aZ
	}
	gv = 0
a0:
	gw = gv
	goto aI
aZ:
	gv = gu
	goto a0
aN:
	mM = Fn4261(m, l0)
	a = m.M
	ro = *(*int64)(unsafe.Add(a, uint32(gM)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(gM)))
	*(*int64)(unsafe.Add(a, uint32(au))) = rp
	gO = -1
	mN = Fn5004(m, mM, 81, gN, au)
	a = m.M
	if mN == gO {
		goto a1
	}
	gP = 0
a2:
	gQ = gP
	goto aO
a1:
	gP = gO
	goto a2
al:
	jy = jx
	goto am
au:
	jQ = -1
	goto av
}
func Fn4206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eT, b, eU, eV, aI, J, bY, eW, bZ, f, b0, aJ, eX, eY, b1, eZ int32
	var b2, b3, K, aK, e0, aL, L, aM, b4, e1, g, b5, aN, e2, e3, b6 int32
	var e4, b7, b8, N, aO, e5, aP, O, b9, e6, ca, h, cb, aQ, e7, e8 int32
	var cc, e9, cd, ce, P, aR, cf, fa, aS, Q, cg, fb, ch, i, ci, aT int32
	var fc, fd, cj, fe, ck, cl, R, aU, ff, aV, S, cm, cn, fg, co, j int32
	var cp, aW, fh, fi, cq, fj, cr, cs, T, aX, ct, fk, aY, U, cu, cv int32
	var fl, cw, k, cx, aZ, fm, fn, cy, fo, cz, cA, V, a0, cB, fp, a1 int32
	var W, cC, fq, cD, l, cE, a2, fr, fs, cF, ft, cG, cH, X, a3, a4 int32
	var Y, fu, G, cI, cJ, a5, fv, F, cK, Z, fw, a6, cL, cM, fx, fy int32
	var cN, fz, fA, cO, fB, fC, a7, aa, cP, fD, cQ, n, cR, a8, fE, fF int32
	var cS, fG, cT, cU, ab, a9, fH, ba, ac, cV, fI, cW, o, cX, bb, fJ int32
	var fK, cY, fL, cZ, c0, ad, bc, fM, bd, ae, c1, fN, c2, p, c3, be int32
	var fO, fP, c4, fQ, c5, c6, af, bf, fR, bg, ag, c7, fS, c8, q, c9 int32
	var bh, fT, fU, da, fV, db, dc, ah, bi, fW, bj, ai, dd, de, fX, df int32
	var r, dg, bk, fY, fZ, dh, f0, di, dj, aj, bl, dk, f1, bm, ak, dl int32
	var f2, dm, s, dn, bn, f3, f4, do, f5, dp, dq, al, bo, f6, bp, am int32
	var dr, f7, ds, t, dt, bq, f8, f9, du, ga, dv, dw, an, br, gb, bs int32
	var ao, dx, gc, dy, u, dz, bt, gd, ge, dA, gf, dB, dC, ap, bu, e int32
	var gg, d, dD, gh, bv, gi, dE, gj, bw, gk, dF, gl, dG, gm, gn, dH int32
	var gp, dI, v, gq, gr, bx, aq, dJ, gs, dK, w, dL, by, gt, gu, dM int32
	var gv, dN, dO, ar, bz, gw, bA, as, dP, gx, dQ, x, dR, bB, gy, gz int32
	var dS, gA, dT, dU, at, bC, dV, gB, H, dW, gC, dX, gD, dY, dZ, d0 int32
	var gE, gF, bD, au, d1, gG, d2, y, d3, bE, gH, gI, d4, gJ, d5, d6 int32
	var av, bF, gK, gL, bG, aw, d7, gM, d8, z, d9, bH, gN, gO, ea, gP int32
	var eb, ec, ax, bI, gQ, bJ, ay, ed, gR, ee, A, ef, bK, gS, gT, eg int32
	var gU, eh, ei, az, bL, gV, bM, aA, ej, gW, ek, B, el, bN, gX, gY int32
	var em, gZ, en, eo, aB, bO, g0, bP, aC, ep, g1, eq, C, er, bQ, g2 int32
	var g3, es, g4, et, eu, aD, bR, g5, ev, g6, I, ew, g7, ex, g8, ey int32
	var ez, eA, g9, eB, ha, hb, eC, hc, hd, bS, aE, eD, he, eE, D, eF int32
	var bT, hf, hg, eG, hh, eH, eI, aF, bU, hi, bV, aG, eJ, eK, hj, eL int32
	var E, eM, bW, hk, hl, eN, hm, eO, eP, aH, bX, eQ, c int32
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC int64
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, eR, h2, h3, h4, h5, h6, h7 int64
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io int64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int64
	var jb, jc, jd, eS, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp int64
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int64
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP int64
	_ = fv
	eT = m.G0
	b = eT - 496
	m.G0 = b
	eU = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch eU {
	default:
		c = 0
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6, 7:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	}
a:
	m.G0 = b + 496
	return c
I:
	if l3 == 0 {
		goto J
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bS = *(*int32)(unsafe.Add(a, uint32(hd+28)))
	jG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jH
	aE = -1
	eD = b + 480
	he = m.G0
	eE = 16
	D = he - eE
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 429496729644
	eF = bS + 8
	jI = *(*int64)(unsafe.Add(a, uint32(eF)))
	*(*int64)(unsafe.Add(a, uint32(D))) = jI
	bT = bS + eE
	hf = *(*int32)(unsafe.Add(a, uint32(bT)))
	hg = Fn4148(m, D, hf+1)
	a = m.M
	if hg == aE {
		bU = aE
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	hh = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(bS+12))) = hh
	eH = *(*int32)(unsafe.Add(a, uint32(bT)))
	eI = eH + 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = eI
	if eI == 0 {
		bU = aE
		goto c
	}
	aF = eG + eH*44
	*(*int32)(unsafe.Add(a, uint32(aF))) = 116
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = 2
	jJ = *(*int64)(unsafe.Add(a, uint32(eD)))
	*(*int64)(unsafe.Add(a, uint32(aF+8))) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(eD)+8))
	*(*int64)(unsafe.Add(a, uint32(aF+16))) = jK
	bU = 0
c:
	m.G0 = D + 16
	if bU == -1 {
		c = aE
		goto a
	}
J:
	hi = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bV = *(*int32)(unsafe.Add(a, uint32(hi+28)))
	jL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jM
	aG = -1
	eJ = 0
	eK = b + 464
	hj = m.G0
	eL = 16
	E = hj - eL
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 429496729644
	eM = bV + 8
	jN = *(*int64)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(E))) = jN
	bW = bV + eL
	hk = *(*int32)(unsafe.Add(a, uint32(bW)))
	hl = Fn4148(m, E, hk+1)
	a = m.M
	if hl == aG {
		bX = aG
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	hm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(bV+12))) = hm
	eO = *(*int32)(unsafe.Add(a, uint32(bW)))
	eP = eO + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eP
	if eP == 0 {
		bX = aG
		goto d
	}
	aH = eN + eO*44
	*(*int32)(unsafe.Add(a, uint32(aH))) = 29
	*(*int32)(unsafe.Add(a, uint32(aH+4))) = eJ
	jO = *(*int64)(unsafe.Add(a, uint32(eK)))
	*(*int64)(unsafe.Add(a, uint32(aH+8))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(eK)+8))
	*(*int64)(unsafe.Add(a, uint32(aH+16))) = jP
	bX = 0
d:
	m.G0 = E + 16
	if bX == -1 {
		goto K
	}
	eQ = eJ
L:
	c = eQ
	goto a
H:
	gK = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	if gK == 0 {
		goto M
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bG = *(*int32)(unsafe.Add(a, uint32(gL+28)))
	je = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jf
	aw = -1
	d7 = b + 448
	gM = m.G0
	d8 = 16
	z = gM - d8
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 429496729644
	d9 = bG + 8
	jg = *(*int64)(unsafe.Add(a, uint32(d9)))
	*(*int64)(unsafe.Add(a, uint32(z))) = jg
	bH = bG + d8
	gN = *(*int32)(unsafe.Add(a, uint32(bH)))
	gO = Fn4148(m, z, gN+1)
	a = m.M
	if gO == aw {
		bI = aw
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	gP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(bG+12))) = gP
	eb = *(*int32)(unsafe.Add(a, uint32(bH)))
	ec = eb + 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ec
	if ec == 0 {
		bI = aw
		goto e
	}
	ax = ea + eb*44
	*(*int32)(unsafe.Add(a, uint32(ax))) = 262
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = 0
	jh = *(*int64)(unsafe.Add(a, uint32(d7)))
	*(*int64)(unsafe.Add(a, uint32(ax+8))) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(d7)+8))
	*(*int64)(unsafe.Add(a, uint32(ax+16))) = ji
	bI = 0
e:
	m.G0 = z + 16
	if bI == -1 {
		c = aw
		goto a
	}
M:
	if l3 == 0 {
		goto N
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bJ = *(*int32)(unsafe.Add(a, uint32(gQ+28)))
	jj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jk
	ay = -1
	ed = b + 432
	gR = m.G0
	ee = 16
	A = gR - ee
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 429496729644
	ef = bJ + 8
	jl = *(*int64)(unsafe.Add(a, uint32(ef)))
	*(*int64)(unsafe.Add(a, uint32(A))) = jl
	bK = bJ + ee
	gS = *(*int32)(unsafe.Add(a, uint32(bK)))
	gT = Fn4148(m, A, gS+1)
	a = m.M
	if gT == ay {
		bL = ay
		goto f
	}
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	gU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ+12))) = gU
	eh = *(*int32)(unsafe.Add(a, uint32(bK)))
	ei = eh + 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ei
	if ei == 0 {
		bL = ay
		goto f
	}
	az = eg + eh*44
	*(*int32)(unsafe.Add(a, uint32(az))) = 116
	*(*int32)(unsafe.Add(a, uint32(az+4))) = 2
	jm = *(*int64)(unsafe.Add(a, uint32(ed)))
	*(*int64)(unsafe.Add(a, uint32(az+8))) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(ed)+8))
	*(*int64)(unsafe.Add(a, uint32(az+16))) = jn
	bL = 0
f:
	m.G0 = A + 16
	if bL == -1 {
		c = ay
		goto a
	}
N:
	gV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bM = *(*int32)(unsafe.Add(a, uint32(gV+28)))
	jo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jp
	aA = -1
	ej = b + 416
	gW = m.G0
	ek = 16
	B = gW - ek
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 429496729644
	el = bM + 8
	jq = *(*int64)(unsafe.Add(a, uint32(el)))
	*(*int64)(unsafe.Add(a, uint32(B))) = jq
	bN = bM + ek
	gX = *(*int32)(unsafe.Add(a, uint32(bN)))
	gY = Fn4148(m, B, gX+1)
	a = m.M
	if gY == aA {
		bO = aA
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	gZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(bM+12))) = gZ
	en = *(*int32)(unsafe.Add(a, uint32(bN)))
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eo
	if eo == 0 {
		bO = aA
		goto g
	}
	aB = em + en*44
	*(*int32)(unsafe.Add(a, uint32(aB))) = 262
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = 0
	jr = *(*int64)(unsafe.Add(a, uint32(ej)))
	*(*int64)(unsafe.Add(a, uint32(aB+8))) = jr
	js = *(*int64)(unsafe.Add(a, uint32(ej)+8))
	*(*int64)(unsafe.Add(a, uint32(aB+16))) = js
	bO = 0
g:
	m.G0 = B + 16
	if bO == -1 {
		c = aA
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bP = *(*int32)(unsafe.Add(a, uint32(g0+28)))
	jt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ju
	aC = -1
	ep = b + 400
	g1 = m.G0
	eq = 16
	C = g1 - eq
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 429496729644
	er = bP + 8
	jv = *(*int64)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(C))) = jv
	bQ = bP + eq
	g2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	g3 = Fn4148(m, C, g2+1)
	a = m.M
	if g3 == aC {
		bR = aC
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	g4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(bP+12))) = g4
	et = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eu = et + 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eu
	if eu == 0 {
		bR = aC
		goto h
	}
	aD = es + et*44
	*(*int32)(unsafe.Add(a, uint32(aD))) = 27
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = 0
	jw = *(*int64)(unsafe.Add(a, uint32(ep)))
	*(*int64)(unsafe.Add(a, uint32(aD+8))) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(ep)+8))
	*(*int64)(unsafe.Add(a, uint32(aD+16))) = jx
	bR = 0
h:
	m.G0 = C + 16
	if bR == -1 {
		c = aC
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	if g5 == 0 {
		goto O
	}
	jy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jz
	ev = b + 384
	g6 = m.G0
	I = g6 - 16
	m.G0 = I
	ew = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= ew {
		goto P
	}
	ez = -1
Q:
	m.G0 = I + 16
	if ez == -1 {
		c = -1
		goto a
	}
	eA = l2 + 28
	g9 = *(*int32)(unsafe.Add(a, uint32(eA)))
	jC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jD
	eB = -1
	ha = Fn4173(m, l0, b+368, g9, 2)
	a = m.M
	if ha == eB {
		c = eB
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(eA)))
	jE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jF
	eC = -1
	hc = Fn4173(m, l0, b+352, hb, 3)
	a = m.M
	if hc == eC {
		c = eC
		goto a
	}
O:
	c = 0
	goto a
G:
	is = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = it
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bm = *(*int32)(unsafe.Add(a, uint32(f1+28)))
	iu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iv
	ak = -1
	dl = b + 336
	f2 = m.G0
	dm = 16
	s = f2 - dm
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 429496729644
	dn = bm + 8
	iw = *(*int64)(unsafe.Add(a, uint32(dn)))
	*(*int64)(unsafe.Add(a, uint32(s))) = iw
	bn = bm + dm
	f3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	f4 = Fn4148(m, s, f3+1)
	a = m.M
	if f4 == ak {
		bo = ak
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	f5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(bm+12))) = f5
	dp = *(*int32)(unsafe.Add(a, uint32(bn)))
	dq = dp + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = dq
	if dq == 0 {
		bo = ak
		goto i
	}
	al = do + dp*44
	*(*int32)(unsafe.Add(a, uint32(al))) = 262
	*(*int32)(unsafe.Add(a, uint32(al+4))) = 0
	ix = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(al+8))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(dl)+8))
	*(*int64)(unsafe.Add(a, uint32(al+16))) = iy
	bo = 0
i:
	m.G0 = s + 16
	if bo == -1 {
		c = ak
		goto a
	}
	if l3 == 0 {
		goto R
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bp = *(*int32)(unsafe.Add(a, uint32(f6+28)))
	iz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iA
	am = -1
	dr = b + 320
	f7 = m.G0
	ds = 16
	t = f7 - ds
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 429496729644
	dt = bp + 8
	iB = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(t))) = iB
	bq = bp + ds
	f8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	f9 = Fn4148(m, t, f8+1)
	a = m.M
	if f9 == am {
		br = am
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	ga = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(bp+12))) = ga
	dv = *(*int32)(unsafe.Add(a, uint32(bq)))
	dw = dv + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dw
	if dw == 0 {
		br = am
		goto j
	}
	an = du + dv*44
	*(*int32)(unsafe.Add(a, uint32(an))) = 116
	*(*int32)(unsafe.Add(a, uint32(an+4))) = 3
	iC = *(*int64)(unsafe.Add(a, uint32(dr)))
	*(*int64)(unsafe.Add(a, uint32(an+8))) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(dr)+8))
	*(*int64)(unsafe.Add(a, uint32(an+16))) = iD
	br = 0
j:
	m.G0 = t + 16
	if br == -1 {
		c = am
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bs = *(*int32)(unsafe.Add(a, uint32(gb+28)))
	iE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iF
	ao = -1
	dx = b + 304
	gc = m.G0
	dy = 16
	u = gc - dy
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 429496729644
	dz = bs + 8
	iG = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(u))) = iG
	bt = bs + dy
	gd = *(*int32)(unsafe.Add(a, uint32(bt)))
	ge = Fn4148(m, u, gd+1)
	a = m.M
	if ge == ao {
		bu = ao
		goto k
	}
	dA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	gf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(bs+12))) = gf
	dB = *(*int32)(unsafe.Add(a, uint32(bt)))
	dC = dB + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dC
	if dC == 0 {
		bu = ao
		goto k
	}
	ap = dA + dB*44
	*(*int32)(unsafe.Add(a, uint32(ap))) = 116
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = 2
	iH = *(*int64)(unsafe.Add(a, uint32(dx)))
	*(*int64)(unsafe.Add(a, uint32(ap+8))) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(dx)+8))
	*(*int64)(unsafe.Add(a, uint32(ap+16))) = iI
	bu = 0
k:
	m.G0 = u + 16
	if bu == -1 {
		c = ao
		goto a
	}
R:
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iK
	e = b + 288
	gg = m.G0
	d = gg - 64
	m.G0 = d
	dD = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= dD {
		goto S
	}
	v = -1
b:
	m.G0 = d + 64
	if v == -1 {
		c = -1
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gq != 7 {
		goto T
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bx = *(*int32)(unsafe.Add(a, uint32(gr+28)))
	iT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iU
	aq = -1
	dJ = b + 272
	gs = m.G0
	dK = 16
	w = gs - dK
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	dL = bx + 8
	iV = *(*int64)(unsafe.Add(a, uint32(dL)))
	*(*int64)(unsafe.Add(a, uint32(w))) = iV
	by = bx + dK
	gt = *(*int32)(unsafe.Add(a, uint32(by)))
	gu = Fn4148(m, w, gt+1)
	a = m.M
	if gu == aq {
		bz = aq
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	gv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(bx+12))) = gv
	dN = *(*int32)(unsafe.Add(a, uint32(by)))
	dO = dN + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = dO
	if dO == 0 {
		bz = aq
		goto l
	}
	ar = dM + dN*44
	*(*int32)(unsafe.Add(a, uint32(ar))) = 69
	*(*int32)(unsafe.Add(a, uint32(ar+4))) = 2
	iW = *(*int64)(unsafe.Add(a, uint32(dJ)))
	*(*int64)(unsafe.Add(a, uint32(ar+8))) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(dJ)+8))
	*(*int64)(unsafe.Add(a, uint32(ar+16))) = iX
	bz = 0
l:
	m.G0 = w + 16
	if bz == -1 {
		c = aq
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bA = *(*int32)(unsafe.Add(a, uint32(gw+28)))
	iY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iZ
	as = -1
	dP = b + 256
	gx = m.G0
	dQ = 16
	x = gx - dQ
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 429496729644
	dR = bA + 8
	i0 = *(*int64)(unsafe.Add(a, uint32(dR)))
	*(*int64)(unsafe.Add(a, uint32(x))) = i0
	bB = bA + dQ
	gy = *(*int32)(unsafe.Add(a, uint32(bB)))
	gz = Fn4148(m, x, gy+1)
	a = m.M
	if gz == as {
		bC = as
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	gA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(bA+12))) = gA
	dT = *(*int32)(unsafe.Add(a, uint32(bB)))
	dU = dT + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dU
	if dU == 0 {
		bC = as
		goto m
	}
	at = dS + dT*44
	*(*int32)(unsafe.Add(a, uint32(at))) = 31
	*(*int32)(unsafe.Add(a, uint32(at+4))) = 0
	i1 = *(*int64)(unsafe.Add(a, uint32(dP)))
	*(*int64)(unsafe.Add(a, uint32(at+8))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(dP)+8))
	*(*int64)(unsafe.Add(a, uint32(at+16))) = i2
	bC = 0
m:
	m.G0 = x + 16
	if bC == -1 {
		c = as
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i4
	dV = b + 240
	gB = m.G0
	H = gB - 16
	m.G0 = H
	dW = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= dW {
		goto U
	}
	dZ = -1
V:
	m.G0 = H + 16
	if dZ == -1 {
		c = -1
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i8
	d0 = -1
	gE = Fn4161(m, l0, b+224, 1)
	a = m.M
	if gE == d0 {
		c = d0
		goto a
	}
T:
	gF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bD = *(*int32)(unsafe.Add(a, uint32(gF+28)))
	i9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ja
	au = -1
	d1 = b + 208
	gG = m.G0
	d2 = 16
	y = gG - d2
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 429496729644
	d3 = bD + 8
	jb = *(*int64)(unsafe.Add(a, uint32(d3)))
	*(*int64)(unsafe.Add(a, uint32(y))) = jb
	bE = bD + d2
	gH = *(*int32)(unsafe.Add(a, uint32(bE)))
	gI = Fn4148(m, y, gH+1)
	a = m.M
	if gI == au {
		bF = au
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	gJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(bD+12))) = gJ
	d5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = d6
	if d6 == 0 {
		bF = au
		goto n
	}
	av = d4 + d5*44
	*(*int32)(unsafe.Add(a, uint32(av))) = 29
	*(*int32)(unsafe.Add(a, uint32(av+4))) = 0
	jc = *(*int64)(unsafe.Add(a, uint32(d1)))
	*(*int64)(unsafe.Add(a, uint32(av+8))) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(d1)+8))
	*(*int64)(unsafe.Add(a, uint32(av+16))) = jd
	bF = 0
n:
	m.G0 = y + 16
	if bF == -1 {
		c = au
		goto a
	}
	eS = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(l1))) = eS
	c = 0
	goto a
F:
	if l3 == 0 {
		goto W
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a7 = *(*int32)(unsafe.Add(a, uint32(fC+28)))
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h3
	aa = -1
	cP = b + 192
	fD = m.G0
	cQ = 16
	n = fD - cQ
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	cR = a7 + 8
	h4 = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(n))) = h4
	a8 = a7 + cQ
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	fF = Fn4148(m, n, fE+1)
	a = m.M
	if fF == aa {
		a9 = aa
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	fG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(a7+12))) = fG
	cT = *(*int32)(unsafe.Add(a, uint32(a8)))
	cU = cT + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cU
	if cU == 0 {
		a9 = aa
		goto o
	}
	ab = cS + cT*44
	*(*int32)(unsafe.Add(a, uint32(ab))) = 116
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = 2
	h5 = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(ab+8))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(cP)+8))
	*(*int64)(unsafe.Add(a, uint32(ab+16))) = h6
	a9 = 0
o:
	m.G0 = n + 16
	if a9 == -1 {
		c = aa
		goto a
	}
W:
	fH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ba = *(*int32)(unsafe.Add(a, uint32(fH+28)))
	h7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h8
	ac = -1
	cV = b + 176
	fI = m.G0
	cW = 16
	o = fI - cW
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	cX = ba + 8
	h9 = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(o))) = h9
	bb = ba + cW
	fJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	fK = Fn4148(m, o, fJ+1)
	a = m.M
	if fK == ac {
		bc = ac
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	fL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = fL
	cZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	c0 = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = c0
	if c0 == 0 {
		bc = ac
		goto p
	}
	ad = cY + cZ*44
	*(*int32)(unsafe.Add(a, uint32(ad))) = 29
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = 0
	ia = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(ad+8))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(cV)+8))
	*(*int64)(unsafe.Add(a, uint32(ad+16))) = ib
	bc = 0
p:
	m.G0 = o + 16
	if bc == -1 {
		c = ac
		goto a
	}
	if l3 == 0 {
		goto X
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bd = *(*int32)(unsafe.Add(a, uint32(fM+28)))
	ic = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = id
	ae = -1
	c1 = b + 160
	fN = m.G0
	c2 = 16
	p = fN - c2
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	c3 = bd + 8
	ie = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(p))) = ie
	be = bd + c2
	fO = *(*int32)(unsafe.Add(a, uint32(be)))
	fP = Fn4148(m, p, fO+1)
	a = m.M
	if fP == ae {
		bf = ae
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	fQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(bd+12))) = fQ
	c5 = *(*int32)(unsafe.Add(a, uint32(be)))
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = c6
	if c6 == 0 {
		bf = ae
		goto q
	}
	af = c4 + c5*44
	*(*int32)(unsafe.Add(a, uint32(af))) = 116
	*(*int32)(unsafe.Add(a, uint32(af+4))) = 2
	ig = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(af+8))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	*(*int64)(unsafe.Add(a, uint32(af+16))) = ih
	bf = 0
q:
	m.G0 = p + 16
	if bf == -1 {
		c = ae
		goto a
	}
X:
	fR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bg = *(*int32)(unsafe.Add(a, uint32(fR+28)))
	ii = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ij
	ag = -1
	c7 = b + 144
	fS = m.G0
	c8 = 16
	q = fS - c8
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
	c9 = bg + 8
	ik = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(q))) = ik
	bh = bg + c8
	fT = *(*int32)(unsafe.Add(a, uint32(bh)))
	fU = Fn4148(m, q, fT+1)
	a = m.M
	if fU == ag {
		bi = ag
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	fV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(bg+12))) = fV
	db = *(*int32)(unsafe.Add(a, uint32(bh)))
	dc = db + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dc
	if dc == 0 {
		bi = ag
		goto r
	}
	ah = da + db*44
	*(*int32)(unsafe.Add(a, uint32(ah))) = 262
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = 0
	il = *(*int64)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(ah+8))) = il
	im = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	*(*int64)(unsafe.Add(a, uint32(ah+16))) = im
	bi = 0
r:
	m.G0 = q + 16
	if bi == -1 {
		c = ag
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bj = *(*int32)(unsafe.Add(a, uint32(fW+28)))
	in = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = io
	ai = -1
	dd = 0
	de = b + 128
	fX = m.G0
	df = 16
	r = fX - df
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
	dg = bj + 8
	ip = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(r))) = ip
	bk = bj + df
	fY = *(*int32)(unsafe.Add(a, uint32(bk)))
	fZ = Fn4148(m, r, fY+1)
	a = m.M
	if fZ == ai {
		bl = ai
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	f0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(bj+12))) = f0
	di = *(*int32)(unsafe.Add(a, uint32(bk)))
	dj = di + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dj
	if dj == 0 {
		bl = ai
		goto s
	}
	aj = dh + di*44
	*(*int32)(unsafe.Add(a, uint32(aj))) = 27
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = dd
	iq = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(aj+8))) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(de)+8))
	*(*int64)(unsafe.Add(a, uint32(aj+16))) = ir
	bl = 0
s:
	m.G0 = r + 16
	if bl == -1 {
		goto Y
	}
	dk = dd
Z:
	c = dk
	goto a
E:
	fp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = *(*int32)(unsafe.Add(a, uint32(fp+28)))
	hR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hS
	W = -1
	cC = b + 112
	fq = m.G0
	cD = 16
	l = fq - cD
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	cE = a1 + 8
	hT = *(*int64)(unsafe.Add(a, uint32(cE)))
	*(*int64)(unsafe.Add(a, uint32(l))) = hT
	a2 = a1 + cD
	fr = *(*int32)(unsafe.Add(a, uint32(a2)))
	fs = Fn4148(m, l, fr+1)
	a = m.M
	if fs == W {
		a3 = W
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	ft = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(a1+12))) = ft
	cG = *(*int32)(unsafe.Add(a, uint32(a2)))
	cH = cG + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cH
	if cH == 0 {
		a3 = W
		goto t
	}
	X = cF + cG*44
	*(*int32)(unsafe.Add(a, uint32(X))) = 262
	*(*int32)(unsafe.Add(a, uint32(X+4))) = 0
	hU = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(X+8))) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	*(*int64)(unsafe.Add(a, uint32(X+16))) = hV
	a3 = 0
t:
	m.G0 = l + 16
	if a3 == -1 {
		c = W
		goto a
	}
	if l3 == 0 {
		goto aa
	}
	hW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hX
	a4 = -1
	Y = b + 96
	fu = m.G0
	G = fu - 16
	m.G0 = G
	cI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cJ = cI + 36
	a5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if a5 < 21 {
		goto ab
	}
	hY = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(G))) = hZ
	fv = Fn4243(m, l0, G, 16813400, 0)
	a = m.M
	cK = -1
ac:
	m.G0 = G + 16
	if cK == -1 {
		c = a4
		goto a
	}
aa:
	Z = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	if Z == 0 {
		goto u
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fw < 1 {
		goto u
	}
	a6 = Z + 8
	cL = 0
ad:
	cM = -1
	fx = *(*int32)(unsafe.Add(a, uint32(a6)))
	fy = Fn4179(m, l0, fx)
	a = m.M
	if fy == cM {
		c = cM
		goto a
	}
	cN = cL + 1
	fz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cN < fz {
		a6 = a6 + 4
		cL = cN
		goto ad
	}
u:
	if l3 != 0 {
		fA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		cO = fA + 36
		fB = *(*int32)(unsafe.Add(a, uint32(cO)))
		*(*int32)(unsafe.Add(a, uint32(cO))) = fB + -1
	}
	eR = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = eR
	*(*int64)(unsafe.Add(a, uint32(l1))) = eR
	c = 0
	goto a
D:
	fk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aY = *(*int32)(unsafe.Add(a, uint32(fk+28)))
	hM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hN
	U = -1
	cu = 0
	cv = b + 80
	fl = m.G0
	cw = 16
	k = fl - cw
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	cx = aY + 8
	hO = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(k))) = hO
	aZ = aY + cw
	fm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fn = Fn4148(m, k, fm+1)
	a = m.M
	if fn == U {
		a0 = U
		goto v
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	fo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = fo
	cz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cA
	if cA == 0 {
		a0 = U
		goto v
	}
	V = cy + cz*44
	*(*int32)(unsafe.Add(a, uint32(V))) = 262
	*(*int32)(unsafe.Add(a, uint32(V+4))) = cu
	hP = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(V+8))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	*(*int64)(unsafe.Add(a, uint32(V+16))) = hQ
	a0 = 0
v:
	m.G0 = k + 16
	if a0 == -1 {
		goto ae
	}
	cB = cu
af:
	c = cB
	goto a
C:
	if l3 == 0 {
		goto ag
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aS = *(*int32)(unsafe.Add(a, uint32(fa+28)))
	hC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hD
	Q = -1
	cg = b + 64
	fb = m.G0
	ch = 16
	i = fb - ch
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	ci = aS + 8
	hE = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(i))) = hE
	aT = aS + ch
	fc = *(*int32)(unsafe.Add(a, uint32(aT)))
	fd = Fn4148(m, i, fc+1)
	a = m.M
	if fd == Q {
		aU = Q
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	fe = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = fe
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cl
	if cl == 0 {
		aU = Q
		goto w
	}
	R = cj + ck*44
	*(*int32)(unsafe.Add(a, uint32(R))) = 116
	*(*int32)(unsafe.Add(a, uint32(R+4))) = 2
	hF = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(R+8))) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	*(*int64)(unsafe.Add(a, uint32(R+16))) = hG
	aU = 0
w:
	m.G0 = i + 16
	if aU == -1 {
		c = Q
		goto a
	}
ag:
	ff = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aV = *(*int32)(unsafe.Add(a, uint32(ff+28)))
	hH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hI
	S = -1
	cm = 0
	cn = b + 48
	fg = m.G0
	co = 16
	j = fg - co
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	cp = aV + 8
	hJ = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(j))) = hJ
	aW = aV + co
	fh = *(*int32)(unsafe.Add(a, uint32(aW)))
	fi = Fn4148(m, j, fh+1)
	a = m.M
	if fi == S {
		aX = S
		goto x
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	fj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(aV+12))) = fj
	cr = *(*int32)(unsafe.Add(a, uint32(aW)))
	cs = cr + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs
	if cs == 0 {
		aX = S
		goto x
	}
	T = cq + cr*44
	*(*int32)(unsafe.Add(a, uint32(T))) = 29
	*(*int32)(unsafe.Add(a, uint32(T+4))) = cm
	hK = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(T+8))) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(T+16))) = hL
	aX = 0
x:
	m.G0 = j + 16
	if aX == -1 {
		goto ah
	}
	ct = cm
ai:
	c = ct
	goto a
B:
	if l3 == 0 {
		goto aj
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aI = *(*int32)(unsafe.Add(a, uint32(eV+28)))
	hn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ho
	J = -1
	bY = b + 32
	eW = m.G0
	bZ = 16
	f = eW - bZ
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	b0 = aI + 8
	hp = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hp
	aJ = aI + bZ
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eY = Fn4148(m, f, eX+1)
	a = m.M
	if eY == J {
		aK = J
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aI+12))) = eZ
	b2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b3
	if b3 == 0 {
		aK = J
		goto y
	}
	K = b1 + b2*44
	*(*int32)(unsafe.Add(a, uint32(K))) = 116
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 3
	hq = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(K+8))) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	*(*int64)(unsafe.Add(a, uint32(K+16))) = hr
	aK = 0
y:
	m.G0 = f + 16
	if aK == -1 {
		c = J
		goto a
	}
aj:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aL = *(*int32)(unsafe.Add(a, uint32(e0+28)))
	hs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ht
	L = -1
	aM = 16
	b4 = b + aM
	e1 = m.G0
	g = e1 - aM
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	b5 = aL + 8
	hu = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(g))) = hu
	aN = aL + aM
	e2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	e3 = Fn4148(m, g, e2+1)
	a = m.M
	if e3 == L {
		aO = L
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(aL+12))) = e4
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b8 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = b8
	if b8 == 0 {
		aO = L
		goto z
	}
	N = b6 + b7*44
	*(*int32)(unsafe.Add(a, uint32(N))) = 29
	*(*int32)(unsafe.Add(a, uint32(N+4))) = 0
	hv = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(N+8))) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	*(*int64)(unsafe.Add(a, uint32(N+16))) = hw
	aO = 0
z:
	m.G0 = g + 16
	if aO == -1 {
		c = L
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aP = *(*int32)(unsafe.Add(a, uint32(e5+28)))
	hx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hy
	O = -1
	b9 = 0
	e6 = m.G0
	ca = 16
	h = e6 - ca
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	cb = aP + 8
	hz = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(h))) = hz
	aQ = aP + ca
	e7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e8 = Fn4148(m, h, e7+1)
	a = m.M
	if e8 == O {
		aR = O
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(aP+12))) = e9
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ce
	if ce == 0 {
		aR = O
		goto A
	}
	P = cc + cd*44
	*(*int32)(unsafe.Add(a, uint32(P))) = 29
	*(*int32)(unsafe.Add(a, uint32(P+4))) = b9
	hA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(P+8))) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(P+16))) = hB
	aR = 0
A:
	m.G0 = h + 16
	if aR == -1 {
		goto ak
	}
	cf = b9
al:
	c = cf
	goto a
ak:
	cf = O
	goto al
ah:
	ct = S
	goto ai
ae:
	cB = U
	goto af
ab:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a5 + 1
	F = cI + a5<<5
	*(*int32)(unsafe.Add(a, uint32(F+52))) = a4
	*(*int32)(unsafe.Add(a, uint32(F+48))) = 9
	h0 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(F+56))) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(F+64))) = h1
	*(*int32)(unsafe.Add(a, uint32(F+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(F+72))) = a4
	cK = 0
	goto ac
Y:
	dk = ai
	goto Z
S:
	gh = Fn4261(m, l0)
	a = m.M
	iL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = iM
	bv = -1
	gi = Fn5004(m, gh, 81, dD, d+48)
	a = m.M
	if gi == bv {
		v = bv
		goto b
	}
	dE = Fn4235(m, l0, 19619644)
	a = m.M
	if dE < 0 {
		v = bv
		goto b
	}
	gj = Fn4261(m, l0)
	a = m.M
	iN = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = iO
	bw = -1
	gk = Fn5004(m, gj, 81, dE, d+32)
	a = m.M
	if gk == bw {
		v = bw
		goto b
	}
	dF = Fn4235(m, l0, 19619644)
	a = m.M
	if dF < 0 {
		v = bw
		goto b
	}
	gl = Fn4261(m, l0)
	a = m.M
	iP = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = iQ
	dG = -1
	gm = Fn5004(m, gl, 81, dF, d+16)
	a = m.M
	if gm == dG {
		v = dG
		goto b
	}
	gn = Fn4261(m, l0)
	a = m.M
	iR = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = iS
	dH = -1
	gp = Fn5004(m, gn, 50, 3, d)
	a = m.M
	if gp == dH {
		goto am
	}
	dI = 0
an:
	v = dI
	goto b
am:
	dI = dH
	goto an
U:
	gC = Fn4261(m, l0)
	a = m.M
	i5 = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(H))) = i6
	dX = -1
	gD = Fn5004(m, gC, 81, dW, H)
	a = m.M
	if gD == dX {
		goto ao
	}
	dY = 0
ap:
	dZ = dY
	goto V
ao:
	dY = dX
	goto ap
P:
	g7 = Fn4261(m, l0)
	a = m.M
	jA = *(*int64)(unsafe.Add(a, uint32(ev)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(ev)))
	*(*int64)(unsafe.Add(a, uint32(I))) = jB
	ex = -1
	g8 = Fn5004(m, g7, 81, ew, I)
	a = m.M
	if g8 == ex {
		goto aq
	}
	ey = 0
ar:
	ez = ey
	goto Q
aq:
	ey = ex
	goto ar
K:
	eQ = aG
	goto L
}
func Fn4207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dq, b, dr, aq, ds, dt, bi, du, A, dv, dw, bj, dx, y, dy, dz int32
	var bk, dA, B, dB, dC, bl, dD, D, bm, dE, dF, E, dG, bn, dH, dI int32
	var dJ, dK, ar, F, bo, bp, dL, bq, i, br, as, dM, dN, bs, dO, bt int32
	var bu, G, at, dP, au, H, bv, bw, dQ, bx, j, by, av, dR, dS, bz int32
	var dT, bA, bB, I, aw, dU, ax, J, bC, dV, bD, k, bE, ay, dW, dX int32
	var bF, dY, bG, bH, K, az, dZ, aA, L, bI, d0, bJ, l, bK, aB, d1 int32
	var d2, bL, d3, bM, bN, N, aC, d4, aD, O, bO, d5, bP, n, bQ, aE int32
	var d6, d7, bR, d8, bS, bT, P, aF, d9, aG, Q, bU, ea, bV, o, bW int32
	var aH, eb, ec, bX, ed, bY, bZ, R, aI, ee, aJ, S, b0, ef, b1, p int32
	var b2, aK, eg, eh, b3, ei, b4, b5, T, aL, ej, U, ek, e, b6, V int32
	var b7, el, b8, em, aM, b9, ca, aN, cb, en, eo, cc, W, ep, C, cd int32
	var ce, aO, eq, z, cf, cg, ch, er, es, aP, X, ci, et, cj, q, ck int32
	var aQ, eu, ev, cl, ew, cm, cn, Y, aR, co, cp, ex, cq, Z, ey, aS int32
	var cr, cs, ez, eA, ct, eB, cu, eC, eD, aT, eE, aa, cv, eF, cw, r int32
	var cx, aU, eG, eH, cy, eI, cz, cA, ab, aV, eJ, cB, eK, f, eL, d int32
	var cC, eM, aW, eN, cD, eO, aX, eP, cE, eQ, cF, eR, eS, cG, eT, cH int32
	var s, eU, aY, ac, cI, eV, cJ, t, cK, aZ, eW, eX, cL, eY, cM, cN int32
	var ad, a0, eZ, a1, ae, cO, e0, cP, u, cQ, a2, e1, e2, cR, e3, cS int32
	var cT, af, a3, e4, ag, e5, g, cU, ah, cV, e6, cW, e7, a4, cX, cY int32
	var a5, cZ, e8, e9, c0, fa, a6, ai, c1, fb, c2, v, c3, a7, fc, fd int32
	var c4, fe, c5, c6, aj, a8, ff, a9, ak, ba, c7, fg, w, c8, bb, fh int32
	var fi, c9, fj, da, db, al, bc, fk, bd, am, fl, dc, x, dd, be, fm int32
	var fn, de, fo, df, dg, an, bf, dh, fp, fq, ao, fr, h, di, ap, dj int32
	var fs, dk, ft, bg, dl, dm, bh, dn, fu, fv, do, dp, c int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, gT, gU int64
	_ = eq
	dq = m.G0
	b = dq - 272
	m.G0 = b
	dr = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(dr+l2<<2+8)))
	ds = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+28)))
	bi = dt + 20
	du = *(*int32)(unsafe.Add(a, uint32(bi)))
	A = du + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = A
	if A == -1 {
		c = -1
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+28)))
	bj = dw + 20
	dx = *(*int32)(unsafe.Add(a, uint32(bj)))
	y = dx + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = y
	if y == -1 {
		c = -1
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+28)))
	bk = dz + 20
	dA = *(*int32)(unsafe.Add(a, uint32(bk)))
	B = dA + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = B
	if B == -1 {
		c = -1
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+28)))
	bl = dC + 20
	dD = *(*int32)(unsafe.Add(a, uint32(bl)))
	D = dD + 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = D
	if D == -1 {
		c = -1
		goto a
	}
	bm = -1
	dE = *(*int32)(unsafe.Add(a, uint32(aq)))
	dF = Fn4150(m, l0, dE)
	a = m.M
	if dF == bm {
		c = bm
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(aq)))
	dG = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dG
	bn = 28
	dH = *(*int32)(unsafe.Add(a, uint32(E+bn)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(E+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(E+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ar = *(*int32)(unsafe.Add(a, uint32(dK+bn)))
	fw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fx
	F = -1
	bo = 1
	bp = b + 240
	dL = m.G0
	bq = 16
	i = dL - bq
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	br = ar + 8
	fy = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(i))) = fy
	as = ar + bq
	dM = *(*int32)(unsafe.Add(a, uint32(as)))
	dN = Fn4148(m, i, dM+bo)
	a = m.M
	if dN == F {
		at = F
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = dO
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bu
	if bu == 0 {
		at = F
		goto d
	}
	G = bs + bt*44
	*(*int32)(unsafe.Add(a, uint32(G))) = 57
	*(*int32)(unsafe.Add(a, uint32(G+4))) = bo
	fz = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(G+8))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	*(*int64)(unsafe.Add(a, uint32(G+16))) = fA
	at = 0
d:
	m.G0 = i + 16
	if at == -1 {
		c = F
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	au = *(*int32)(unsafe.Add(a, uint32(dP+28)))
	fB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fC
	H = -1
	bv = 1
	bw = b + 224
	dQ = m.G0
	bx = 16
	j = dQ - bx
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	by = au + 8
	fD = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(j))) = fD
	av = au + bx
	dR = *(*int32)(unsafe.Add(a, uint32(av)))
	dS = Fn4148(m, j, dR+bv)
	a = m.M
	if dS == H {
		aw = H
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(au+12))) = dT
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = bB
	if bB == 0 {
		aw = H
		goto e
	}
	I = bz + bA*44
	*(*int32)(unsafe.Add(a, uint32(I))) = 94
	*(*int32)(unsafe.Add(a, uint32(I+4))) = bv
	fE = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(I+8))) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(I+16))) = fF
	aw = 0
e:
	m.G0 = j + 16
	if aw == -1 {
		c = H
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ax = *(*int32)(unsafe.Add(a, uint32(dU+28)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fH
	J = -1
	bC = b + 208
	dV = m.G0
	bD = 16
	k = dV - bD
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	bE = ax + 8
	fI = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(k))) = fI
	ay = ax + bD
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	dX = Fn4148(m, k, dW+1)
	a = m.M
	if dX == J {
		az = J
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = dY
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bH
	if bH == 0 {
		az = J
		goto f
	}
	K = bF + bG*44
	*(*int32)(unsafe.Add(a, uint32(K))) = 116
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 2
	fJ = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(K+8))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(K+16))) = fK
	az = 0
f:
	m.G0 = k + 16
	if az == -1 {
		c = J
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aA = *(*int32)(unsafe.Add(a, uint32(dZ+28)))
	fL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fM
	L = -1
	bI = b + 192
	d0 = m.G0
	bJ = 16
	l = d0 - bJ
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	bK = aA + 8
	fN = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(l))) = fN
	aB = aA + bJ
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d2 = Fn4148(m, l, d1+1)
	a = m.M
	if d2 == L {
		aC = L
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(aA+12))) = d3
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bN
	if bN == 0 {
		aC = L
		goto g
	}
	N = bL + bM*44
	*(*int32)(unsafe.Add(a, uint32(N))) = 116
	*(*int32)(unsafe.Add(a, uint32(N+4))) = 3
	fO = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(N+8))) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(N+16))) = fP
	aC = 0
g:
	m.G0 = l + 16
	if aC == -1 {
		c = L
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aD = *(*int32)(unsafe.Add(a, uint32(d4+28)))
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fR
	O = -1
	bO = b + 176
	d5 = m.G0
	bP = 16
	n = d5 - bP
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	bQ = aD + 8
	fS = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fS
	aE = aD + bP
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	d7 = Fn4148(m, n, d6+1)
	a = m.M
	if d7 == O {
		aF = O
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = d8
	bS = *(*int32)(unsafe.Add(a, uint32(aE)))
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bT
	if bT == 0 {
		aF = O
		goto h
	}
	P = bR + bS*44
	*(*int32)(unsafe.Add(a, uint32(P))) = 94
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 0
	fT = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(P+8))) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	*(*int64)(unsafe.Add(a, uint32(P+16))) = fU
	aF = 0
h:
	m.G0 = n + 16
	if aF == -1 {
		c = O
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aG = *(*int32)(unsafe.Add(a, uint32(d9+28)))
	fV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fW
	Q = -1
	bU = b + 160
	ea = m.G0
	bV = 16
	o = ea - bV
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	bW = aG + 8
	fX = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(o))) = fX
	aH = aG + bV
	eb = *(*int32)(unsafe.Add(a, uint32(aH)))
	ec = Fn4148(m, o, eb+1)
	a = m.M
	if ec == Q {
		aI = Q
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	ed = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(aG+12))) = ed
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bZ
	if bZ == 0 {
		aI = Q
		goto i
	}
	R = bX + bY*44
	*(*int32)(unsafe.Add(a, uint32(R))) = 50
	*(*int32)(unsafe.Add(a, uint32(R+4))) = 0
	fY = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(R+8))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	*(*int64)(unsafe.Add(a, uint32(R+16))) = fZ
	aI = 0
i:
	m.G0 = o + 16
	if aI == -1 {
		c = Q
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ee+28)))
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f1
	S = -1
	b0 = b + 144
	ef = m.G0
	b1 = 16
	p = ef - b1
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	b2 = aJ + 8
	f2 = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(p))) = f2
	aK = aJ + b1
	eg = *(*int32)(unsafe.Add(a, uint32(aK)))
	eh = Fn4148(m, p, eg+1)
	a = m.M
	if eh == S {
		aL = S
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	ei = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ+12))) = ei
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = b5
	if b5 == 0 {
		aL = S
		goto j
	}
	T = b3 + b4*44
	*(*int32)(unsafe.Add(a, uint32(T))) = 265
	*(*int32)(unsafe.Add(a, uint32(T+4))) = y
	f3 = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(T+8))) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	*(*int64)(unsafe.Add(a, uint32(T+16))) = f4
	aL = 0
j:
	m.G0 = p + 16
	if aL == -1 {
		c = S
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	U = *(*int32)(unsafe.Add(a, uint32(ej+28)))
	ek = m.G0
	e = ek - 16
	m.G0 = e
	b6 = U + 28
	V = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	b7 = U + 24
	el = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(e))) = el
	b8 = -1
	em = Fn4148(m, e, A)
	a = m.M
	if em == b8 {
		cc = b8
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aM
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b9
	if b9 <= V {
		goto t
	}
	ca = V
	aN = aM + V<<2
u:
	*(*int32)(unsafe.Add(a, uint32(aN))) = -111
	cb = ca + 1
	en = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if cb < en {
		ca = cb
		aN = aN + 4
		goto u
	}
t:
	eo = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int32)(unsafe.Add(a, uint32(aM+A<<2))) = eo
	cc = 0
s:
	m.G0 = e + 16
	if cc == -1 {
		c = -1
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f6
	W = b + 128
	ep = m.G0
	C = ep - 16
	m.G0 = C
	cd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ce = cd + 36
	aO = *(*int32)(unsafe.Add(a, uint32(ce)))
	if aO < 21 {
		goto v
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(C))) = f8
	eq = Fn4243(m, l0, C, 16813400, 0)
	a = m.M
	cf = -1
w:
	m.G0 = C + 16
	if cf == -1 {
		c = -1
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if cg == 0 {
		goto x
	}
	ch = -1
	er = Fn4150(m, l0, cg)
	a = m.M
	if er != ch {
		goto k
	}
	c = ch
a:
	m.G0 = b + 272
	return c
v:
	*(*int32)(unsafe.Add(a, uint32(ce))) = aO + 1
	z = cd + aO<<5
	*(*int32)(unsafe.Add(a, uint32(z+52))) = A
	*(*int32)(unsafe.Add(a, uint32(z+48))) = 6
	f9 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(z+56))) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(z+64))) = ga
	*(*int32)(unsafe.Add(a, uint32(z+76))) = l1
	*(*int32)(unsafe.Add(a, uint32(z+72))) = y
	cf = 0
	goto w
k:
	co = l2 + 1
	cp = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cp != 0 {
		goto y
	}
	cq = 0
z:
	if co != cq {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Z == 0 {
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ey < 1 {
		goto c
	}
	aS = Z + 8
	cr = 0
B:
	cs = -1
	ez = *(*int32)(unsafe.Add(a, uint32(aS)))
	eA = Fn4179(m, l0, ez)
	a = m.M
	if eA == cs {
		c = cs
		goto a
	}
	ct = cr + 1
	eB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if eB <= ct {
		goto c
	}
	aS = aS + 4
	cr = ct
	goto B
x:
	es = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aP = *(*int32)(unsafe.Add(a, uint32(es+28)))
	gb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gc
	X = -1
	ci = b + 112
	et = m.G0
	cj = 16
	q = et - cj
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
	ck = aP + 8
	gd = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(q))) = gd
	aQ = aP + cj
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ev = Fn4148(m, q, eu+1)
	a = m.M
	if ev == X {
		aR = X
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	ew = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(aP+12))) = ew
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cn
	if cn == 0 {
		aR = X
		goto l
	}
	Y = cl + cm*44
	*(*int32)(unsafe.Add(a, uint32(Y))) = 29
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = 0
	ge = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	*(*int64)(unsafe.Add(a, uint32(Y+16))) = gf
	aR = 0
l:
	m.G0 = q + 16
	if aR == -1 {
		c = X
		goto a
	}
	goto k
y:
	ex = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = ex
	goto z
c:
	eD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aT = *(*int32)(unsafe.Add(a, uint32(eD+28)))
	eE = 0
	gg = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gg
	gh = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gh
	aa = -1
	cv = b + 96
	eF = m.G0
	cw = 16
	r = eF - cw
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
	cx = aT + 8
	gi = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(r))) = gi
	aU = aT + cw
	eG = *(*int32)(unsafe.Add(a, uint32(aU)))
	eH = Fn4148(m, r, eG+1)
	a = m.M
	if eH == aa {
		aV = aa
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	eI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(aT+12))) = eI
	cz = *(*int32)(unsafe.Add(a, uint32(aU)))
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cA
	if cA == 0 {
		aV = aa
		goto m
	}
	ab = cy + cz*44
	*(*int32)(unsafe.Add(a, uint32(ab))) = 262
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = eE
	gj = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(ab+8))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	*(*int64)(unsafe.Add(a, uint32(ab+16))) = gk
	aV = 0
m:
	m.G0 = r + 16
	if aV == -1 {
		c = aa
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cB = eJ + 36
	eK = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = eK + -1
	gl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gm
	f = b + 80
	eL = m.G0
	d = eL - 64
	m.G0 = d
	cC = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= cC {
		goto C
	}
	s = -1
b:
	m.G0 = d + 64
	if s == -1 {
		c = -1
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aY = *(*int32)(unsafe.Add(a, uint32(eU+28)))
	gw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gx
	ac = -1
	cI = b + 64
	eV = m.G0
	cJ = 16
	t = eV - cJ
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 429496729644
	cK = aY + 8
	gy = *(*int64)(unsafe.Add(a, uint32(cK)))
	*(*int64)(unsafe.Add(a, uint32(t))) = gy
	aZ = aY + cJ
	eW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eX = Fn4148(m, t, eW+1)
	a = m.M
	if eX == ac {
		a0 = ac
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	eY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = eY
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cN
	if cN == 0 {
		a0 = ac
		goto n
	}
	ad = cL + cM*44
	*(*int32)(unsafe.Add(a, uint32(ad))) = 29
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = 0
	gz = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(ad+8))) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(cI)+8))
	*(*int64)(unsafe.Add(a, uint32(ad+16))) = gA
	a0 = 0
n:
	m.G0 = t + 16
	if a0 == -1 {
		c = ac
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = *(*int32)(unsafe.Add(a, uint32(eZ+28)))
	gB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gC
	ae = -1
	cO = b + 48
	e0 = m.G0
	cP = 16
	u = e0 - cP
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 429496729644
	cQ = a1 + 8
	gD = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(u))) = gD
	a2 = a1 + cP
	e1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	e2 = Fn4148(m, u, e1+1)
	a = m.M
	if e2 == ae {
		a3 = ae
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(a1+12))) = e3
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	cT = cS + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cT
	if cT == 0 {
		a3 = ae
		goto o
	}
	af = cR + cS*44
	*(*int32)(unsafe.Add(a, uint32(af))) = 257
	*(*int32)(unsafe.Add(a, uint32(af+4))) = B
	gE = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(af+8))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(cO)+8))
	*(*int64)(unsafe.Add(a, uint32(af+16))) = gF
	a3 = 0
o:
	m.G0 = u + 16
	if a3 == -1 {
		c = ae
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ag = *(*int32)(unsafe.Add(a, uint32(e4+28)))
	e5 = m.G0
	g = e5 - 16
	m.G0 = g
	cU = ag + 28
	ah = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah
	cV = ag + 24
	e6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e6
	cW = -1
	e7 = Fn4148(m, g, y)
	a = m.M
	if e7 == cW {
		c0 = cW
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = a4
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cX
	if cX <= ah {
		goto E
	}
	cY = ah
	a5 = a4 + ah<<2
F:
	*(*int32)(unsafe.Add(a, uint32(a5))) = -111
	cZ = cY + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	if cZ < e8 {
		cY = cZ
		a5 = a5 + 4
		goto F
	}
E:
	e9 = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	*(*int32)(unsafe.Add(a, uint32(a4+y<<2))) = e9
	c0 = 0
D:
	m.G0 = g + 16
	if c0 == -1 {
		c = -1
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a6 = *(*int32)(unsafe.Add(a, uint32(fa+28)))
	gG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gH
	ai = -1
	c1 = b + 32
	fb = m.G0
	c2 = 16
	v = fb - c2
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 429496729644
	c3 = a6 + 8
	gI = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(v))) = gI
	a7 = a6 + c2
	fc = *(*int32)(unsafe.Add(a, uint32(a7)))
	fd = Fn4148(m, v, fc+1)
	a = m.M
	if fd == ai {
		a8 = ai
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	fe = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(a6+12))) = fe
	c5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = c6
	if c6 == 0 {
		a8 = ai
		goto p
	}
	aj = c4 + c5*44
	*(*int32)(unsafe.Add(a, uint32(aj))) = 263
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = D
	gJ = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(aj+8))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	*(*int64)(unsafe.Add(a, uint32(aj+16))) = gK
	a8 = 0
p:
	m.G0 = v + 16
	if a8 == -1 {
		c = ai
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ff+28)))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gM
	ak = -1
	ba = 16
	c7 = b + ba
	fg = m.G0
	w = fg - ba
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	c8 = a9 + 8
	gN = *(*int64)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(w))) = gN
	bb = a9 + ba
	fh = *(*int32)(unsafe.Add(a, uint32(bb)))
	fi = Fn4148(m, w, fh+1)
	a = m.M
	if fi == ak {
		bc = ak
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	fj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(a9+12))) = fj
	da = *(*int32)(unsafe.Add(a, uint32(bb)))
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = db
	if db == 0 {
		bc = ak
		goto q
	}
	al = c9 + da*44
	*(*int32)(unsafe.Add(a, uint32(al))) = 30
	*(*int32)(unsafe.Add(a, uint32(al+4))) = 0
	gO = *(*int64)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(al+8))) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	*(*int64)(unsafe.Add(a, uint32(al+16))) = gP
	bc = 0
q:
	m.G0 = w + 16
	if bc == -1 {
		c = ak
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bd = *(*int32)(unsafe.Add(a, uint32(fk+28)))
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = gR
	am = -1
	fl = m.G0
	dc = 16
	x = fl - dc
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 429496729644
	dd = bd + 8
	gS = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(x))) = gS
	be = bd + dc
	fm = *(*int32)(unsafe.Add(a, uint32(be)))
	fn = Fn4148(m, x, fm+1)
	a = m.M
	if fn == am {
		bf = am
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	fo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(bd+12))) = fo
	df = *(*int32)(unsafe.Add(a, uint32(be)))
	dg = df + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = dg
	if dg == 0 {
		bf = am
		goto r
	}
	an = de + df*44
	*(*int32)(unsafe.Add(a, uint32(an))) = 41
	*(*int32)(unsafe.Add(a, uint32(an+4))) = 0
	gT = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(an+8))) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(an+16))) = gU
	bf = 0
r:
	m.G0 = x + 16
	if bf == -1 {
		c = am
		goto a
	}
	dh = -1
	fp = Fn4225(m, l0, D)
	a = m.M
	if fp == dh {
		c = dh
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ao = *(*int32)(unsafe.Add(a, uint32(fq+28)))
	fr = m.G0
	h = fr - 16
	m.G0 = h
	di = ao + 28
	ap = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	dj = ao + 24
	fs = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fs
	dk = -1
	ft = Fn4148(m, h, B)
	a = m.M
	if ft == dk {
		do = dk
		goto G
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bg
	dl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(di))) = dl
	if dl <= ap {
		goto H
	}
	dm = ap
	bh = bg + ap<<2
I:
	*(*int32)(unsafe.Add(a, uint32(bh))) = -111
	dn = dm + 1
	fu = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	if dn < fu {
		dm = dn
		bh = bh + 4
		goto I
	}
H:
	fv = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	*(*int32)(unsafe.Add(a, uint32(bg+B<<2))) = fv
	do = 0
G:
	m.G0 = h + 16
	if do == -1 {
		goto J
	}
	dp = 0
K:
	c = dp
	goto a
A:
	cu = -1
	eC = Fn4207(m, l0, l1, co)
	a = m.M
	if eC == cu {
		c = cu
		goto a
	}
	goto c
C:
	eM = Fn4261(m, l0)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = gp
	aW = -1
	eN = Fn5004(m, eM, 81, cC, d+48)
	a = m.M
	if eN == aW {
		s = aW
		goto b
	}
	cD = Fn4235(m, l0, 19619644)
	a = m.M
	if cD < 0 {
		s = aW
		goto b
	}
	eO = Fn4261(m, l0)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gr
	aX = -1
	eP = Fn5004(m, eO, 81, cD, d+32)
	a = m.M
	if eP == aX {
		s = aX
		goto b
	}
	cE = Fn4235(m, l0, 19619644)
	a = m.M
	if cE < 0 {
		s = aX
		goto b
	}
	eQ = Fn4261(m, l0)
	a = m.M
	gs = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gt
	cF = -1
	eR = Fn5004(m, eQ, 81, cE, d+16)
	a = m.M
	if eR == cF {
		s = cF
		goto b
	}
	eS = Fn4261(m, l0)
	a = m.M
	gu = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = gv
	cG = -1
	eT = Fn5004(m, eS, 50, 3, d)
	a = m.M
	if eT == cG {
		goto L
	}
	cH = 0
M:
	s = cH
	goto b
L:
	cH = cG
	goto M
J:
	dp = -1
	goto K
}
func Fn4208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eX, b, eY, aL, eZ, e0, bU, e1, G, e2, e3, bV, e4, E, e5, e6 int32
	var bW, e7, H, e8, e9, bX, fa, N, bY, fb, fc, O, fd, fe, bZ, ff int32
	var fg, fh, aM, P, b0, b1, fi, b2, i, b3, aN, fj, fk, b4, fl, b5 int32
	var b6, Q, aO, fm, aP, R, b7, fn, b8, j, b9, aQ, fo, fp, ca, fq int32
	var cb, cc, S, aR, fr, aS, T, cd, fs, ce, k, cf, aT, ft, fu, cg int32
	var fv, ch, ci, U, aU, fw, aV, V, cj, fx, ck, l, cl, aW, fy, fz int32
	var cm, fA, cn, co, W, aX, fB, aY, X, cp, fC, cq, n, cr, aZ, fD int32
	var fE, cs, fF, ct, cu, Y, a0, fG, a1, Z, cv, fH, cw, o, cx, a2 int32
	var fI, fJ, cy, fK, cz, cA, aa, a3, fL, a4, ab, cB, cC, fM, cD, p int32
	var cE, a5, fN, fO, cF, fP, cG, cH, ac, a6, fQ, a7, ad, cI, fR, cJ int32
	var q, cK, a8, fS, fT, cL, fU, cM, cN, ae, a9, cO, fV, I, cP, fW int32
	var cQ, fX, cR, cS, cT, fY, fZ, ba, af, cU, f0, cV, r, cW, bb, f1 int32
	var f2, cX, f3, cY, cZ, ag, bc, f4, ah, f5, e, c0, ai, c1, f6, c2 int32
	var f7, bd, c3, c4, be, c5, f8, f9, c6, aj, ga, J, c7, c8, bf, gb int32
	var F, c9, da, db, gc, gd, bg, ak, dc, ge, dd, s, de, bh, gf, gg int32
	var df, gh, dg, dh, al, bi, di, dj, gi, dk, am, gj, bj, dl, dm, gk int32
	var gl, dn, gm, do, gn, gp, dp, gq, gr, bk, an, dq, gs, dr, t, ds int32
	var bl, gt, gu, dt, gv, du, dv, ao, bm, f, gw, d, dw, gx, bn, gy int32
	var dx, gz, bo, gA, dy, gB, dz, gC, gD, dA, gE, dB, u, gF, bp, ap int32
	var dC, gG, dD, v, dE, bq, gH, gI, dF, gJ, dG, dH, aq, br, gK, bs int32
	var ar, dI, gL, dJ, w, dK, bt, gM, gN, dL, gO, dM, dN, as, bu, dO int32
	var gP, K, dP, gQ, dQ, gR, dR, dS, dT, gS, gT, bv, at, dU, gU, dV int32
	var x, dW, bw, gV, gW, dX, gX, dY, dZ, au, bx, gY, by, av, d0, gZ int32
	var d1, y, d2, bz, g0, g1, d3, g2, d4, d5, aw, bA, g3, ax, g4, g int32
	var d6, ay, d7, g5, d8, g6, bB, d9, ea, bC, eb, g7, g8, ec, g9, bD int32
	var az, ed, ha, ee, z, ef, bE, hb, hc, eg, hd, eh, ei, aA, bF, he int32
	var bG, aB, ej, hf, ek, A, el, bH, hg, hh, em, hi, en, eo, aC, bI int32
	var hj, bJ, aD, ep, hk, eq, B, er, bK, hl, hm, es, hn, et, eu, aE int32
	var bL, ho, bM, aF, ev, hp, ew, C, ex, bN, hq, hr, ey, hs, ez, eA int32
	var aG, bO, ht, bP, aH, eB, hu, eC, D, eD, bQ, hv, hw, eE, hx, eF int32
	var eG, aI, bR, eH, eI, hy, L, eJ, hz, eK, hA, eL, eM, eN, hB, eO int32
	var hC, hD, aJ, hE, h, eP, aK, eQ, hF, eR, hG, bS, eS, eT, bT, eU int32
	var hH, hI, eV, eW, c int32
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv int64
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int64
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int64
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh int64
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx int64
	var jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN int64
	var jO, jP, jQ, jR, jS, jT int64
	_ = gb
	eX = m.G0
	b = eX - 464
	m.G0 = b
	eY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(eY+l2<<2+8)))
	eZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+28)))
	bU = e0 + 20
	e1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	G = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = G
	if G == -1 {
		c = -1
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+28)))
	bV = e3 + 20
	e4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	E = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = E
	if E == -1 {
		c = -1
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+28)))
	bW = e6 + 20
	e7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	H = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = H
	if H == -1 {
		c = -1
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+28)))
	bX = e9 + 20
	fa = *(*int32)(unsafe.Add(a, uint32(bX)))
	N = fa + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = N
	if N == -1 {
		c = -1
		goto a
	}
	bY = -1
	fb = *(*int32)(unsafe.Add(a, uint32(aL)))
	fc = Fn4150(m, l0, fb)
	a = m.M
	if fc == bY {
		c = bY
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(aL)))
	fd = *(*int32)(unsafe.Add(a, uint32(O+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(O+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fe
	bZ = 28
	ff = *(*int32)(unsafe.Add(a, uint32(O+bZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(O+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aM = *(*int32)(unsafe.Add(a, uint32(fh+bZ)))
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hK
	P = -1
	b0 = 1
	b1 = b + 432
	fi = m.G0
	b2 = 16
	i = fi - b2
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	b3 = aM + 8
	hL = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(i))) = hL
	aN = aM + b2
	fj = *(*int32)(unsafe.Add(a, uint32(aN)))
	fk = Fn4148(m, i, fj+b0)
	a = m.M
	if fk == P {
		aO = P
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	fl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(aM+12))) = fl
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = b6
	if b6 == 0 {
		aO = P
		goto d
	}
	Q = b4 + b5*44
	*(*int32)(unsafe.Add(a, uint32(Q))) = 57
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = b0
	hM = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(Q+8))) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	*(*int64)(unsafe.Add(a, uint32(Q+16))) = hN
	aO = 0
d:
	m.G0 = i + 16
	if aO == -1 {
		c = P
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aP = *(*int32)(unsafe.Add(a, uint32(fm+28)))
	hO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hP
	R = -1
	b7 = b + 416
	fn = m.G0
	b8 = 16
	j = fn - b8
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	b9 = aP + 8
	hQ = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(j))) = hQ
	aQ = aP + b8
	fo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fp = Fn4148(m, j, fo+1)
	a = m.M
	if fp == R {
		aR = R
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	fq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(aP+12))) = fq
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cc
	if cc == 0 {
		aR = R
		goto e
	}
	S = ca + cb*44
	*(*int32)(unsafe.Add(a, uint32(S))) = 94
	*(*int32)(unsafe.Add(a, uint32(S+4))) = 3
	hR = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(S+8))) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	*(*int64)(unsafe.Add(a, uint32(S+16))) = hS
	aR = 0
e:
	m.G0 = j + 16
	if aR == -1 {
		c = R
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aS = *(*int32)(unsafe.Add(a, uint32(fr+28)))
	hT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hU
	T = -1
	cd = b + 400
	fs = m.G0
	ce = 16
	k = fs - ce
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	cf = aS + 8
	hV = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(k))) = hV
	aT = aS + ce
	ft = *(*int32)(unsafe.Add(a, uint32(aT)))
	fu = Fn4148(m, k, ft+1)
	a = m.M
	if fu == T {
		aU = T
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = fv
	ch = *(*int32)(unsafe.Add(a, uint32(aT)))
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ci
	if ci == 0 {
		aU = T
		goto f
	}
	U = cg + ch*44
	*(*int32)(unsafe.Add(a, uint32(U))) = 116
	*(*int32)(unsafe.Add(a, uint32(U+4))) = 2
	hW = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(U+8))) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(U+16))) = hX
	aU = 0
f:
	m.G0 = k + 16
	if aU == -1 {
		c = T
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aV = *(*int32)(unsafe.Add(a, uint32(fw+28)))
	hY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hZ
	V = -1
	cj = b + 384
	fx = m.G0
	ck = 16
	l = fx - ck
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	cl = aV + 8
	h0 = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(l))) = h0
	aW = aV + ck
	fy = *(*int32)(unsafe.Add(a, uint32(aW)))
	fz = Fn4148(m, l, fy+1)
	a = m.M
	if fz == V {
		aX = V
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	fA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(aV+12))) = fA
	cn = *(*int32)(unsafe.Add(a, uint32(aW)))
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = co
	if co == 0 {
		aX = V
		goto g
	}
	W = cm + cn*44
	*(*int32)(unsafe.Add(a, uint32(W))) = 116
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 3
	h1 = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	*(*int64)(unsafe.Add(a, uint32(W+16))) = h2
	aX = 0
g:
	m.G0 = l + 16
	if aX == -1 {
		c = V
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aY = *(*int32)(unsafe.Add(a, uint32(fB+28)))
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h4
	X = -1
	cp = b + 368
	fC = m.G0
	cq = 16
	n = fC - cq
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	cr = aY + 8
	h5 = *(*int64)(unsafe.Add(a, uint32(cr)))
	*(*int64)(unsafe.Add(a, uint32(n))) = h5
	aZ = aY + cq
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fE = Fn4148(m, n, fD+1)
	a = m.M
	if fE == X {
		a0 = X
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	fF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = fF
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cu = ct + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cu
	if cu == 0 {
		a0 = X
		goto h
	}
	Y = cs + ct*44
	*(*int32)(unsafe.Add(a, uint32(Y))) = 94
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = 2
	h6 = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	*(*int64)(unsafe.Add(a, uint32(Y+16))) = h7
	a0 = 0
h:
	m.G0 = n + 16
	if a0 == -1 {
		c = X
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = *(*int32)(unsafe.Add(a, uint32(fG+28)))
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h9
	Z = -1
	cv = b + 352
	fH = m.G0
	cw = 16
	o = fH - cw
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	cx = a1 + 8
	ia = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ia
	a2 = a1 + cw
	fI = *(*int32)(unsafe.Add(a, uint32(a2)))
	fJ = Fn4148(m, o, fI+1)
	a = m.M
	if fJ == Z {
		a3 = Z
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	fK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(a1+12))) = fK
	cz = *(*int32)(unsafe.Add(a, uint32(a2)))
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cA
	if cA == 0 {
		a3 = Z
		goto i
	}
	aa = cy + cz*44
	*(*int32)(unsafe.Add(a, uint32(aa))) = 50
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 0
	ib = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(aa+8))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = ic
	a3 = 0
i:
	m.G0 = o + 16
	if a3 == -1 {
		c = Z
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a4 = *(*int32)(unsafe.Add(a, uint32(fL+28)))
	id = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ie
	ab = -1
	cB = 1
	cC = b + 336
	fM = m.G0
	cD = 16
	p = fM - cD
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
	cE = a4 + 8
	ig = *(*int64)(unsafe.Add(a, uint32(cE)))
	*(*int64)(unsafe.Add(a, uint32(p))) = ig
	a5 = a4 + cD
	fN = *(*int32)(unsafe.Add(a, uint32(a5)))
	fO = Fn4148(m, p, fN+cB)
	a = m.M
	if fO == ab {
		a6 = ab
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	fP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = fP
	cG = *(*int32)(unsafe.Add(a, uint32(a5)))
	cH = cG + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cH
	if cH == 0 {
		a6 = ab
		goto j
	}
	ac = cF + cG*44
	*(*int32)(unsafe.Add(a, uint32(ac))) = 69
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = cB
	ih = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(ac+8))) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	*(*int64)(unsafe.Add(a, uint32(ac+16))) = ii
	a6 = 0
j:
	m.G0 = p + 16
	if a6 == -1 {
		c = ab
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a7 = *(*int32)(unsafe.Add(a, uint32(fQ+28)))
	ij = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ik
	ad = -1
	cI = b + 320
	fR = m.G0
	cJ = 16
	q = fR - cJ
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
	cK = a7 + 8
	il = *(*int64)(unsafe.Add(a, uint32(cK)))
	*(*int64)(unsafe.Add(a, uint32(q))) = il
	a8 = a7 + cJ
	fS = *(*int32)(unsafe.Add(a, uint32(a8)))
	fT = Fn4148(m, q, fS+1)
	a = m.M
	if fT == ad {
		a9 = ad
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	fU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(a7+12))) = fU
	cM = *(*int32)(unsafe.Add(a, uint32(a8)))
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cN
	if cN == 0 {
		a9 = ad
		goto k
	}
	ae = cL + cM*44
	*(*int32)(unsafe.Add(a, uint32(ae))) = 31
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = 0
	im = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(ae+8))) = im
	in = *(*int64)(unsafe.Add(a, uint32(cI)+8))
	*(*int64)(unsafe.Add(a, uint32(ae+16))) = in
	a9 = 0
k:
	m.G0 = q + 16
	if a9 == -1 {
		c = ad
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ip
	cO = b + 304
	fV = m.G0
	I = fV - 16
	m.G0 = I
	cP = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= cP {
		goto y
	}
	cS = -1
z:
	m.G0 = I + 16
	if cS == -1 {
		c = -1
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = it
	cT = -1
	fY = Fn4161(m, l0, b+288, 1)
	a = m.M
	if fY == cT {
		c = cT
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ba = *(*int32)(unsafe.Add(a, uint32(fZ+28)))
	iu = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iv
	af = -1
	cU = b + 272
	f0 = m.G0
	cV = 16
	r = f0 - cV
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
	cW = ba + 8
	iw = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(r))) = iw
	bb = ba + cV
	f1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	f2 = Fn4148(m, r, f1+1)
	a = m.M
	if f2 == af {
		bc = af
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	f3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = f3
	cY = *(*int32)(unsafe.Add(a, uint32(bb)))
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cZ
	if cZ == 0 {
		bc = af
		goto l
	}
	ag = cX + cY*44
	*(*int32)(unsafe.Add(a, uint32(ag))) = 265
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = E
	ix = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(ag+8))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	*(*int64)(unsafe.Add(a, uint32(ag+16))) = iy
	bc = 0
l:
	m.G0 = r + 16
	if bc == -1 {
		c = af
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ah = *(*int32)(unsafe.Add(a, uint32(f4+28)))
	f5 = m.G0
	e = f5 - 16
	m.G0 = e
	c0 = ah + 28
	ai = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	c1 = ah + 24
	f6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f6
	c2 = -1
	f7 = Fn4148(m, e, G)
	a = m.M
	if f7 == c2 {
		c6 = c2
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bd
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c3
	if c3 <= ai {
		goto B
	}
	c4 = ai
	be = bd + ai<<2
C:
	*(*int32)(unsafe.Add(a, uint32(be))) = -111
	c5 = c4 + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if c5 < f8 {
		c4 = c5
		be = be + 4
		goto C
	}
B:
	f9 = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	*(*int32)(unsafe.Add(a, uint32(bd+G<<2))) = f9
	c6 = 0
A:
	m.G0 = e + 16
	if c6 == -1 {
		c = -1
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iA
	aj = b + 256
	ga = m.G0
	J = ga - 16
	m.G0 = J
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c8 = c7 + 36
	bf = *(*int32)(unsafe.Add(a, uint32(c8)))
	if bf < 21 {
		goto D
	}
	iB = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(J))) = iC
	gb = Fn4243(m, l0, J, 16813400, 0)
	a = m.M
	c9 = -1
E:
	m.G0 = J + 16
	if c9 == -1 {
		c = -1
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if da == 0 {
		goto F
	}
	db = -1
	gc = Fn4150(m, l0, da)
	a = m.M
	if gc != db {
		goto m
	}
	c = db
a:
	m.G0 = b + 464
	return c
y:
	fW = Fn4261(m, l0)
	a = m.M
	iq = *(*int64)(unsafe.Add(a, uint32(cO)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(I))) = ir
	cQ = -1
	fX = Fn5004(m, fW, 81, cP, I)
	a = m.M
	if fX == cQ {
		goto G
	}
	cR = 0
H:
	cS = cR
	goto z
G:
	cR = cQ
	goto H
D:
	*(*int32)(unsafe.Add(a, uint32(c8))) = bf + 1
	F = c7 + bf<<5
	*(*int32)(unsafe.Add(a, uint32(F+52))) = G
	*(*int32)(unsafe.Add(a, uint32(F+48))) = 7
	iD = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(F+56))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(F+64))) = iE
	*(*int32)(unsafe.Add(a, uint32(F+76))) = l1
	*(*int32)(unsafe.Add(a, uint32(F+72))) = E
	c9 = 0
	goto E
m:
	di = l2 + 1
	dj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if dj != 0 {
		goto I
	}
	dk = 0
J:
	if di != dk {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if am == 0 {
		goto c
	}
	gj = *(*int32)(unsafe.Add(a, uint32(am)))
	if gj < 1 {
		goto c
	}
	bj = am + 8
	dl = 0
L:
	dm = -1
	gk = *(*int32)(unsafe.Add(a, uint32(bj)))
	gl = Fn4179(m, l0, gk)
	a = m.M
	if gl == dm {
		c = dm
		goto a
	}
	dn = dl + 1
	gm = *(*int32)(unsafe.Add(a, uint32(am)))
	if gm <= dn {
		goto c
	}
	bj = bj + 4
	dl = dn
	goto L
F:
	gd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bg = *(*int32)(unsafe.Add(a, uint32(gd+28)))
	iF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iG
	ak = -1
	dc = b + 240
	ge = m.G0
	dd = 16
	s = ge - dd
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 429496729644
	de = bg + 8
	iH = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(s))) = iH
	bh = bg + dd
	gf = *(*int32)(unsafe.Add(a, uint32(bh)))
	gg = Fn4148(m, s, gf+1)
	a = m.M
	if gg == ak {
		bi = ak
		goto n
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	gh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(bg+12))) = gh
	dg = *(*int32)(unsafe.Add(a, uint32(bh)))
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dh
	if dh == 0 {
		bi = ak
		goto n
	}
	al = df + dg*44
	*(*int32)(unsafe.Add(a, uint32(al))) = 29
	*(*int32)(unsafe.Add(a, uint32(al+4))) = 0
	iI = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(al+8))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(dc)+8))
	*(*int64)(unsafe.Add(a, uint32(al+16))) = iJ
	bi = 0
n:
	m.G0 = s + 16
	if bi == -1 {
		c = ak
		goto a
	}
	goto m
I:
	gi = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = gi
	goto J
c:
	gp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dp = gp + 36
	gq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = gq + -1
	gr = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bk = *(*int32)(unsafe.Add(a, uint32(gr+28)))
	iK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iL
	an = -1
	dq = b + 224
	gs = m.G0
	dr = 16
	t = gs - dr
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 429496729644
	ds = bk + 8
	iM = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(t))) = iM
	bl = bk + dr
	gt = *(*int32)(unsafe.Add(a, uint32(bl)))
	gu = Fn4148(m, t, gt+1)
	a = m.M
	if gu == an {
		bm = an
		goto o
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	gv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(bk+12))) = gv
	du = *(*int32)(unsafe.Add(a, uint32(bl)))
	dv = du + 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dv
	if dv == 0 {
		bm = an
		goto o
	}
	ao = dt + du*44
	*(*int32)(unsafe.Add(a, uint32(ao))) = 262
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = 0
	iN = *(*int64)(unsafe.Add(a, uint32(dq)))
	*(*int64)(unsafe.Add(a, uint32(ao+8))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(dq)+8))
	*(*int64)(unsafe.Add(a, uint32(ao+16))) = iO
	bm = 0
o:
	m.G0 = t + 16
	if bm == -1 {
		c = an
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iQ
	f = b + 208
	gw = m.G0
	d = gw - 64
	m.G0 = d
	dw = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= dw {
		goto M
	}
	u = -1
b:
	m.G0 = d + 64
	if u == -1 {
		c = -1
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bp = *(*int32)(unsafe.Add(a, uint32(gF+28)))
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i0
	ap = -1
	dC = b + 192
	gG = m.G0
	dD = 16
	v = gG - dD
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 429496729644
	dE = bp + 8
	i1 = *(*int64)(unsafe.Add(a, uint32(dE)))
	*(*int64)(unsafe.Add(a, uint32(v))) = i1
	bq = bp + dD
	gH = *(*int32)(unsafe.Add(a, uint32(bq)))
	gI = Fn4148(m, v, gH+1)
	a = m.M
	if gI == ap {
		br = ap
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(bp+12))) = gJ
	dG = *(*int32)(unsafe.Add(a, uint32(bq)))
	dH = dG + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dH
	if dH == 0 {
		br = ap
		goto p
	}
	aq = dF + dG*44
	*(*int32)(unsafe.Add(a, uint32(aq))) = 69
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = 2
	i2 = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(aq+8))) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(dC)+8))
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = i3
	br = 0
p:
	m.G0 = v + 16
	if br == -1 {
		c = ap
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bs = *(*int32)(unsafe.Add(a, uint32(gK+28)))
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i5
	ar = -1
	dI = b + 176
	gL = m.G0
	dJ = 16
	w = gL - dJ
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 429496729644
	dK = bs + 8
	i6 = *(*int64)(unsafe.Add(a, uint32(dK)))
	*(*int64)(unsafe.Add(a, uint32(w))) = i6
	bt = bs + dJ
	gM = *(*int32)(unsafe.Add(a, uint32(bt)))
	gN = Fn4148(m, w, gM+1)
	a = m.M
	if gN == ar {
		bu = ar
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	gO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(bs+12))) = gO
	dM = *(*int32)(unsafe.Add(a, uint32(bt)))
	dN = dM + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dN
	if dN == 0 {
		bu = ar
		goto q
	}
	as = dL + dM*44
	*(*int32)(unsafe.Add(a, uint32(as))) = 31
	*(*int32)(unsafe.Add(a, uint32(as+4))) = 0
	i7 = *(*int64)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(as+8))) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(dI)+8))
	*(*int64)(unsafe.Add(a, uint32(as+16))) = i8
	bu = 0
q:
	m.G0 = w + 16
	if bu == -1 {
		c = ar
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ja
	dO = b + 160
	gP = m.G0
	K = gP - 16
	m.G0 = K
	dP = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= dP {
		goto N
	}
	dS = -1
O:
	m.G0 = K + 16
	if dS == -1 {
		c = -1
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = je
	dT = -1
	gS = Fn4161(m, l0, b+144, 1)
	a = m.M
	if gS == dT {
		c = dT
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bv = *(*int32)(unsafe.Add(a, uint32(gT+28)))
	jf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jg
	at = -1
	dU = b + 128
	gU = m.G0
	dV = 16
	x = gU - dV
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 429496729644
	dW = bv + 8
	jh = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(x))) = jh
	bw = bv + dV
	gV = *(*int32)(unsafe.Add(a, uint32(bw)))
	gW = Fn4148(m, x, gV+1)
	a = m.M
	if gW == at {
		bx = at
		goto r
	}
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	gX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(bv+12))) = gX
	dY = *(*int32)(unsafe.Add(a, uint32(bw)))
	dZ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = dZ
	if dZ == 0 {
		bx = at
		goto r
	}
	au = dX + dY*44
	*(*int32)(unsafe.Add(a, uint32(au))) = 29
	*(*int32)(unsafe.Add(a, uint32(au+4))) = 0
	ji = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(au+8))) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(dU)+8))
	*(*int64)(unsafe.Add(a, uint32(au+16))) = jj
	bx = 0
r:
	m.G0 = x + 16
	if bx == -1 {
		c = at
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	by = *(*int32)(unsafe.Add(a, uint32(gY+28)))
	jk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jl
	av = -1
	d0 = b + 112
	gZ = m.G0
	d1 = 16
	y = gZ - d1
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 429496729644
	d2 = by + 8
	jm = *(*int64)(unsafe.Add(a, uint32(d2)))
	*(*int64)(unsafe.Add(a, uint32(y))) = jm
	bz = by + d1
	g0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	g1 = Fn4148(m, y, g0+1)
	a = m.M
	if g1 == av {
		bA = av
		goto s
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	g2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(by+12))) = g2
	d4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	d5 = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = d5
	if d5 == 0 {
		bA = av
		goto s
	}
	aw = d3 + d4*44
	*(*int32)(unsafe.Add(a, uint32(aw))) = 257
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = H
	jn = *(*int64)(unsafe.Add(a, uint32(d0)))
	*(*int64)(unsafe.Add(a, uint32(aw+8))) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(d0)+8))
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = jo
	bA = 0
s:
	m.G0 = y + 16
	if bA == -1 {
		c = av
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ax = *(*int32)(unsafe.Add(a, uint32(g3+28)))
	g4 = m.G0
	g = g4 - 16
	m.G0 = g
	d6 = ax + 28
	ay = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ay
	d7 = ax + 24
	g5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = g5
	d8 = -1
	g6 = Fn4148(m, g, E)
	a = m.M
	if g6 == d8 {
		ec = d8
		goto P
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bB
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d9
	if d9 <= ay {
		goto Q
	}
	ea = ay
	bC = bB + ay<<2
R:
	*(*int32)(unsafe.Add(a, uint32(bC))) = -111
	eb = ea + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if eb < g7 {
		ea = eb
		bC = bC + 4
		goto R
	}
Q:
	g8 = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	*(*int32)(unsafe.Add(a, uint32(bB+E<<2))) = g8
	ec = 0
P:
	m.G0 = g + 16
	if ec == -1 {
		c = -1
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bD = *(*int32)(unsafe.Add(a, uint32(g9+28)))
	jp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jq
	az = -1
	ed = b + 96
	ha = m.G0
	ee = 16
	z = ha - ee
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 429496729644
	ef = bD + 8
	jr = *(*int64)(unsafe.Add(a, uint32(ef)))
	*(*int64)(unsafe.Add(a, uint32(z))) = jr
	bE = bD + ee
	hb = *(*int32)(unsafe.Add(a, uint32(bE)))
	hc = Fn4148(m, z, hb+1)
	a = m.M
	if hc == az {
		bF = az
		goto t
	}
	eg = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	hd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(bD+12))) = hd
	eh = *(*int32)(unsafe.Add(a, uint32(bE)))
	ei = eh + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ei
	if ei == 0 {
		bF = az
		goto t
	}
	aA = eg + eh*44
	*(*int32)(unsafe.Add(a, uint32(aA))) = 263
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = N
	js = *(*int64)(unsafe.Add(a, uint32(ed)))
	*(*int64)(unsafe.Add(a, uint32(aA+8))) = js
	jt = *(*int64)(unsafe.Add(a, uint32(ed)+8))
	*(*int64)(unsafe.Add(a, uint32(aA+16))) = jt
	bF = 0
t:
	m.G0 = z + 16
	if bF == -1 {
		c = az
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bG = *(*int32)(unsafe.Add(a, uint32(he+28)))
	ju = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jv
	aB = -1
	ej = b + 80
	hf = m.G0
	ek = 16
	A = hf - ek
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 429496729644
	el = bG + 8
	jw = *(*int64)(unsafe.Add(a, uint32(el)))
	*(*int64)(unsafe.Add(a, uint32(A))) = jw
	bH = bG + ek
	hg = *(*int32)(unsafe.Add(a, uint32(bH)))
	hh = Fn4148(m, A, hg+1)
	a = m.M
	if hh == aB {
		bI = aB
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	hi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(bG+12))) = hi
	en = *(*int32)(unsafe.Add(a, uint32(bH)))
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = eo
	if eo == 0 {
		bI = aB
		goto u
	}
	aC = em + en*44
	*(*int32)(unsafe.Add(a, uint32(aC))) = 30
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = 0
	jx = *(*int64)(unsafe.Add(a, uint32(ej)))
	*(*int64)(unsafe.Add(a, uint32(aC+8))) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(ej)+8))
	*(*int64)(unsafe.Add(a, uint32(aC+16))) = jy
	bI = 0
u:
	m.G0 = A + 16
	if bI == -1 {
		c = aB
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bJ = *(*int32)(unsafe.Add(a, uint32(hj+28)))
	jz = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jA
	aD = -1
	ep = b + 64
	hk = m.G0
	eq = 16
	B = hk - eq
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 429496729644
	er = bJ + 8
	jB = *(*int64)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(B))) = jB
	bK = bJ + eq
	hl = *(*int32)(unsafe.Add(a, uint32(bK)))
	hm = Fn4148(m, B, hl+1)
	a = m.M
	if hm == aD {
		bL = aD
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	hn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ+12))) = hn
	et = *(*int32)(unsafe.Add(a, uint32(bK)))
	eu = et + 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eu
	if eu == 0 {
		bL = aD
		goto v
	}
	aE = es + et*44
	*(*int32)(unsafe.Add(a, uint32(aE))) = 41
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = 0
	jC = *(*int64)(unsafe.Add(a, uint32(ep)))
	*(*int64)(unsafe.Add(a, uint32(aE+8))) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(ep)+8))
	*(*int64)(unsafe.Add(a, uint32(aE+16))) = jD
	bL = 0
v:
	m.G0 = B + 16
	if bL == -1 {
		c = aD
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bM = *(*int32)(unsafe.Add(a, uint32(ho+28)))
	jE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jF
	aF = -1
	ev = b + 48
	hp = m.G0
	ew = 16
	C = hp - ew
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 429496729644
	ex = bM + 8
	jG = *(*int64)(unsafe.Add(a, uint32(ex)))
	*(*int64)(unsafe.Add(a, uint32(C))) = jG
	bN = bM + ew
	hq = *(*int32)(unsafe.Add(a, uint32(bN)))
	hr = Fn4148(m, C, hq+1)
	a = m.M
	if hr == aF {
		bO = aF
		goto w
	}
	ey = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	hs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(bM+12))) = hs
	ez = *(*int32)(unsafe.Add(a, uint32(bN)))
	eA = ez + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eA
	if eA == 0 {
		bO = aF
		goto w
	}
	aG = ey + ez*44
	*(*int32)(unsafe.Add(a, uint32(aG))) = 69
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = 2
	jH = *(*int64)(unsafe.Add(a, uint32(ev)))
	*(*int64)(unsafe.Add(a, uint32(aG+8))) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(ev)+8))
	*(*int64)(unsafe.Add(a, uint32(aG+16))) = jI
	bO = 0
w:
	m.G0 = C + 16
	if bO == -1 {
		c = aF
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bP = *(*int32)(unsafe.Add(a, uint32(ht+28)))
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jK
	aH = -1
	eB = b + 32
	hu = m.G0
	eC = 16
	D = hu - eC
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 429496729644
	eD = bP + 8
	jL = *(*int64)(unsafe.Add(a, uint32(eD)))
	*(*int64)(unsafe.Add(a, uint32(D))) = jL
	bQ = bP + eC
	hv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	hw = Fn4148(m, D, hv+1)
	a = m.M
	if hw == aH {
		bR = aH
		goto x
	}
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	hx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(bP+12))) = hx
	eF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eG = eF + 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eG
	if eG == 0 {
		bR = aH
		goto x
	}
	aI = eE + eF*44
	*(*int32)(unsafe.Add(a, uint32(aI))) = 31
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = 0
	jM = *(*int64)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(aI+8))) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(eB)+8))
	*(*int64)(unsafe.Add(a, uint32(aI+16))) = jN
	bR = 0
x:
	m.G0 = D + 16
	if bR == -1 {
		c = aH
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jP
	eH = 16
	eI = b + eH
	hy = m.G0
	L = hy - eH
	m.G0 = L
	eJ = Fn4235(m, l0, 19619644)
	a = m.M
	if 0 <= eJ {
		goto S
	}
	eM = -1
T:
	m.G0 = L + 16
	if eM == -1 {
		c = -1
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = jT
	eN = -1
	hB = Fn4161(m, l0, b, 1)
	a = m.M
	if hB == eN {
		c = eN
		goto a
	}
	eO = -1
	hC = Fn4225(m, l0, N)
	a = m.M
	if hC == eO {
		c = eO
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aJ = *(*int32)(unsafe.Add(a, uint32(hD+28)))
	hE = m.G0
	h = hE - 16
	m.G0 = h
	eP = aJ + 28
	aK = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aK
	eQ = aJ + 24
	hF = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = hF
	eR = -1
	hG = Fn4148(m, h, H)
	a = m.M
	if hG == eR {
		eV = eR
		goto U
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bS
	eS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eS
	if eS <= aK {
		goto V
	}
	eT = aK
	bT = bS + aK<<2
W:
	*(*int32)(unsafe.Add(a, uint32(bT))) = -111
	eU = eT + 1
	hH = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	if eU < hH {
		eT = eU
		bT = bT + 4
		goto W
	}
V:
	hI = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	*(*int32)(unsafe.Add(a, uint32(bS+H<<2))) = hI
	eV = 0
U:
	m.G0 = h + 16
	if eV == -1 {
		goto X
	}
	eW = 0
Y:
	c = eW
	goto a
K:
	do = -1
	gn = Fn4208(m, l0, l1, di)
	a = m.M
	if gn == do {
		c = do
		goto a
	}
	goto c
M:
	gx = Fn4261(m, l0)
	a = m.M
	iR = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = iS
	bn = -1
	gy = Fn5004(m, gx, 81, dw, d+48)
	a = m.M
	if gy == bn {
		u = bn
		goto b
	}
	dx = Fn4235(m, l0, 19619644)
	a = m.M
	if dx < 0 {
		u = bn
		goto b
	}
	gz = Fn4261(m, l0)
	a = m.M
	iT = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = iU
	bo = -1
	gA = Fn5004(m, gz, 81, dx, d+32)
	a = m.M
	if gA == bo {
		u = bo
		goto b
	}
	dy = Fn4235(m, l0, 19619644)
	a = m.M
	if dy < 0 {
		u = bo
		goto b
	}
	gB = Fn4261(m, l0)
	a = m.M
	iV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = iW
	dz = -1
	gC = Fn5004(m, gB, 81, dy, d+16)
	a = m.M
	if gC == dz {
		u = dz
		goto b
	}
	gD = Fn4261(m, l0)
	a = m.M
	iX = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = iY
	dA = -1
	gE = Fn5004(m, gD, 50, 3, d)
	a = m.M
	if gE == dA {
		goto Z
	}
	dB = 0
aa:
	u = dB
	goto b
Z:
	dB = dA
	goto aa
N:
	gQ = Fn4261(m, l0)
	a = m.M
	jb = *(*int64)(unsafe.Add(a, uint32(dO)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int64)(unsafe.Add(a, uint32(K))) = jc
	dQ = -1
	gR = Fn5004(m, gQ, 81, dP, K)
	a = m.M
	if gR == dQ {
		goto ab
	}
	dR = 0
ac:
	dS = dR
	goto O
ab:
	dR = dQ
	goto ac
S:
	hz = Fn4261(m, l0)
	a = m.M
	jQ = *(*int64)(unsafe.Add(a, uint32(eI)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(eI)))
	*(*int64)(unsafe.Add(a, uint32(L))) = jR
	eK = -1
	hA = Fn5004(m, hz, 81, eJ, L)
	a = m.M
	if hA == eK {
		goto ad
	}
	eL = 0
ae:
	eM = eL
	goto T
ad:
	eL = eK
	goto ae
X:
	eW = -1
	goto Y
}
func Fn4903(m *base.Module, l0 int32) {
	a := m.M
	var dQ, b, aJ, dR, aK, dS, aL, C, dT, c, aM, dU, aN, D, dV, aO int32
	var dW, i, d, o, aP, aQ, dX, aR, E, dY, aS, dZ, aT, F, d0, aU int32
	var d1, j, e, p, aV, aW, d2, aX, G, d3, aY, d4, aZ, H, d5, a0 int32
	var d6, k, f, q, a1, a2, d7, a3, I, d8, d9, a4, ea, a5, J, eb int32
	var ec, a6, ed, a7, K, ee, ef, a8, eg, a9, L, eh, ei, ba, ej, bb int32
	var N, ek, el, bc, em, bd, O, en, eo, be, ep, bf, P, eq, bg, er int32
	var bh, Q, es, bi, et, l, g, r, bj, bk, eu, bl, R, ev, bm, ew int32
	var bn, S, ex, bo, ey, n, h, s, bp, bq, ez, br, T, eA, bs, eB int32
	var bt, U, eC, bu, eD, eE, bv, bw, eF, bx, by, eG, bz, t, bA, bB int32
	var bC, bD, eH, bE, V, eI, W, bF, bG, bH, eJ, bI, X, eK, bJ, eL int32
	var bK, Y, eM, bL, eN, bM, Z, eO, bN, eP, eQ, bO, bP, eR, bQ, bR int32
	var eS, bS, u, bT, bU, bV, bW, eT, bX, aa, eU, ab, bY, bZ, b0, eV int32
	var b1, ac, eW, b2, eX, b3, ad, eY, b4, eZ, b5, ae, e0, b6, e1, e2 int32
	var b7, b8, e3, b9, ca, e4, cb, v, cc, cd, ce, cf, e5, cg, af, e6 int32
	var ag, ch, ci, cj, e7, ck, ah, e8, cl, e9, cm, ai, fa, cn, fb, co int32
	var aj, fc, cp, fd, fe, cq, cr, ff, cs, ct, fg, cu, w, cv, cw, cx int32
	var cy, fh, cz, ak, fi, al, cA, cB, cC, fj, cD, am, fk, cE, fl, cF int32
	var an, fm, cG, fn, cH, ao, fo, cI, fp, fq, cJ, cK, fr, cL, cM, fs int32
	var cN, x, cO, cP, cQ, cR, ft, cS, ap, fu, aq, cT, cU, cV, fv, cW int32
	var ar, fw, cX, fx, cY, as, fy, cZ, fz, c0, at, fA, c1, fB, fC, c2 int32
	var c3, fD, c4, c5, fE, c6, y, c7, c8, c9, da, fF, db, au, fG, av int32
	var dc, dd, de, fH, df, aw, fI, dg, fJ, dh, ax, fK, di, fL, dj, ay int32
	var fM, dk, fN, fO, dl, dm, fP, dn, do, fQ, dp, z, dq, dr, ds, az int32
	var dt, fR, aA, fS, aB, du, dv, dw, fT, dx, aC, fU, dy, fV, dz, aD int32
	var fW, dA, fX, fY, dB, fZ, aE, f0, f1, dC, f2, dD, aF, f3, f4, dE int32
	var aG, dF, f5, f6, f7, f8, dG, aH, f9, dH, dI, ga, dJ, aI, gb, dK int32
	var A, dL, dM, dN, B, dO, dP int32
	_ = fZ
	dQ = m.G0
	b = dQ - 336
	m.G0 = b
	aJ = l0 + 88
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = 0
	dS = m.G0
	aL = 16
	C = dS - aL
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aK
	dT = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, dT, 17035991, aK)
	a = m.M
	m.G0 = C + aL
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = 0
	dU = m.G0
	aN = 16
	D = dU - aN
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aM
	dV = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, dV, 17031858, aM)
	a = m.M
	m.G0 = D + aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	dW = m.G0
	i = dW - 64
	m.G0 = i
	if aO != 0 {
		goto v
	}
	aP = 17005220
w:
	Fn5579(m, aP, 0)
	a = m.M
	m.G0 = i + 64
	aQ = 0
	dX = m.G0
	aR = 16
	E = dX - aR
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aQ
	dY = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, dY, 17038673, aQ)
	a = m.M
	m.G0 = E + aR
	aS = 0
	dZ = m.G0
	aT = 16
	F = dZ - aT
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aS
	d0 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, d0, 17031842, aS)
	a = m.M
	m.G0 = F + aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	d1 = m.G0
	j = d1 - 64
	m.G0 = j
	if aU != 0 {
		goto x
	}
	aV = 17005220
y:
	Fn5579(m, aV, 0)
	a = m.M
	m.G0 = j + 64
	aW = 0
	d2 = m.G0
	aX = 16
	G = d2 - aX
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aW
	d3 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, d3, 17038673, aW)
	a = m.M
	m.G0 = G + aX
	aY = 0
	d4 = m.G0
	aZ = 16
	H = d4 - aZ
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aY
	d5 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, d5, 17031807, aY)
	a = m.M
	m.G0 = H + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	d6 = m.G0
	k = d6 - 64
	m.G0 = k
	if a0 != 0 {
		goto z
	}
	a1 = 17005220
A:
	Fn5579(m, a1, 0)
	a = m.M
	m.G0 = k + 64
	a2 = 0
	d7 = m.G0
	a3 = 16
	I = d7 - a3
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a2
	d8 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, d8, 17038673, a2)
	a = m.M
	m.G0 = I + a3
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d9
	a4 = b + 320
	ea = m.G0
	a5 = 16
	J = ea - a5
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a4
	eb = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, eb, 17034560, a4)
	a = m.M
	m.G0 = J + a5
	ec = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ec
	a6 = b + 304
	ed = m.G0
	a7 = 16
	K = ed - a7
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a6
	ee = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, ee, 17034459, a6)
	a = m.M
	m.G0 = K + a7
	ef = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ef
	a8 = b + 288
	eg = m.G0
	a9 = 16
	L = eg - a9
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a8
	eh = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, eh, 17034517, a8)
	a = m.M
	m.G0 = L + a9
	ei = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ei
	ba = b + 272
	ej = m.G0
	bb = 16
	N = ej - bb
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ba
	ek = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, ek, 17034479, ba)
	a = m.M
	m.G0 = N + bb
	el = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = el
	bc = b + 256
	em = m.G0
	bd = 16
	O = em - bd
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bc
	en = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, en, 17034497, bc)
	a = m.M
	m.G0 = O + bd
	eo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eo
	be = b + 240
	ep = m.G0
	bf = 16
	P = ep - bf
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = be
	eq = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, eq, 17034535, be)
	a = m.M
	m.G0 = P + bf
	bg = 0
	er = m.G0
	bh = 16
	Q = er - bh
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bg
	es = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, es, 17031791, bg)
	a = m.M
	m.G0 = Q + bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	et = m.G0
	l = et - 64
	m.G0 = l
	if bi != 0 {
		goto B
	}
	bj = 17005220
C:
	Fn5579(m, bj, 0)
	a = m.M
	m.G0 = l + 64
	bk = 0
	eu = m.G0
	bl = 16
	R = eu - bl
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bk
	ev = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, ev, 17038673, bk)
	a = m.M
	m.G0 = R + bl
	bm = 0
	ew = m.G0
	bn = 16
	S = ew - bn
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bm
	ex = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, ex, 17031825, bm)
	a = m.M
	m.G0 = S + bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	ey = m.G0
	n = ey - 64
	m.G0 = n
	if bo != 0 {
		goto D
	}
	bp = 17005220
E:
	Fn5579(m, bp, 0)
	a = m.M
	m.G0 = n + 64
	bq = 0
	ez = m.G0
	br = 16
	T = ez - br
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bq
	eA = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, eA, 17038673, bq)
	a = m.M
	m.G0 = T + br
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 16903149
	bs = b + 224
	eB = m.G0
	bt = 16
	U = eB - bt
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bs
	eC = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, eC, 17031779, bs)
	a = m.M
	m.G0 = U + bt
	bu = b + 332
	eD = *(*int32)(unsafe.Add(a, _consts[10]))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(eE+3840)))
	if bv != 0 {
		goto F
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw
	bx = bw
G:
	if -1 < bx {
		goto f
	}
	by = 0
	eG = *(*int32)(unsafe.Add(a, _consts[10]))
	bz = eG + 88
	t = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = by
	if t == by {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto f
	}
	Fn2323(m, t)
	a = m.M
f:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bC == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bC
	bD = b + 208
	eH = m.G0
	bE = 16
	V = eH - bE
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bD
	eI = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, eI, 16975311, bD)
	a = m.M
	m.G0 = V + bE
	W = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bG
	if bG != 0 {
		goto n
	}
	Fn2323(m, W)
	a = m.M
n:
	bJ = 0
	eL = m.G0
	bK = 16
	Y = eL - bK
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bJ
	eM = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, eM, 17038673, bJ)
	a = m.M
	m.G0 = Y + bK
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 16781578
	bL = b + 192
	eN = m.G0
	bM = 16
	Z = eN - bM
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bL
	eO = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, eO, 17031779, bL)
	a = m.M
	m.G0 = Z + bM
	bN = b + 332
	eP = *(*int32)(unsafe.Add(a, _consts[10]))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(eQ+3840)))
	if bO != 0 {
		goto I
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP
	bQ = bP
J:
	if -1 < bQ {
		goto g
	}
	bR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[10]))
	bS = eS + 88
	u = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR
	if u == bR {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto g
	}
	Fn2323(m, u)
	a = m.M
g:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bV == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = b + 176
	eT = m.G0
	bX = 16
	aa = eT - bX
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bW
	eU = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, eU, 16975311, bW)
	a = m.M
	m.G0 = aa + bX
	ab = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	if bZ != 0 {
		goto o
	}
	Fn2323(m, ab)
	a = m.M
o:
	b2 = 0
	eX = m.G0
	b3 = 16
	ad = eX - b3
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = b2
	eY = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, eY, 17038673, b2)
	a = m.M
	m.G0 = ad + b3
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 16781617
	b4 = b + 160
	eZ = m.G0
	b5 = 16
	ae = eZ - b5
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b4
	e0 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, e0, 17031779, b4)
	a = m.M
	m.G0 = ae + b5
	b6 = b + 332
	e1 = *(*int32)(unsafe.Add(a, _consts[10]))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(e2+3840)))
	if b7 != 0 {
		goto L
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8
	b9 = b8
M:
	if -1 < b9 {
		goto h
	}
	ca = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[10]))
	cb = e4 + 88
	v = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca
	if v == ca {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cc {
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cd
	if cd != 0 {
		goto h
	}
	Fn2323(m, v)
	a = m.M
h:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if ce == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = b + 144
	e5 = m.G0
	cg = 16
	af = e5 - cg
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cf
	e6 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, e6, 16975311, cf)
	a = m.M
	m.G0 = af + cg
	ag = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci
	if ci != 0 {
		goto p
	}
	Fn2323(m, ag)
	a = m.M
p:
	cl = 0
	e9 = m.G0
	cm = 16
	ai = e9 - cm
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cl
	fa = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fa, 17038673, cl)
	a = m.M
	m.G0 = ai + cm
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 16840327
	cn = b + 128
	fb = m.G0
	co = 16
	aj = fb - co
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cn
	fc = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fc, 17031779, cn)
	a = m.M
	m.G0 = aj + co
	cp = b + 332
	fd = *(*int32)(unsafe.Add(a, _consts[10]))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(fe+3840)))
	if cq != 0 {
		goto O
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr
	cs = cr
P:
	if -1 < cs {
		goto i
	}
	ct = 0
	fg = *(*int32)(unsafe.Add(a, _consts[10]))
	cu = fg + 88
	w = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct
	if w == ct {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto i
	}
	Fn2323(m, w)
	a = m.M
i:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if cx == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = b + 112
	fh = m.G0
	cz = 16
	ak = fh - cz
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cy
	fi = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fi, 16975311, cy)
	a = m.M
	m.G0 = ak + cz
	al = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	if cB != 0 {
		goto q
	}
	Fn2323(m, al)
	a = m.M
q:
	cE = 0
	fl = m.G0
	cF = 16
	an = fl - cF
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cE
	fm = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fm, 17038673, cE)
	a = m.M
	m.G0 = an + cF
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16903155
	cG = b + 96
	fn = m.G0
	cH = 16
	ao = fn - cH
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cG
	fo = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fo, 17031779, cG)
	a = m.M
	m.G0 = ao + cH
	cI = b + 332
	fp = *(*int32)(unsafe.Add(a, _consts[10]))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(fq+3840)))
	if cJ != 0 {
		goto R
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK
	cL = cK
S:
	if -1 < cL {
		goto j
	}
	cM = 0
	fs = *(*int32)(unsafe.Add(a, _consts[10]))
	cN = fs + 88
	x = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM
	if x == cM {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto j
	}
	Fn2323(m, x)
	a = m.M
j:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if cQ == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = b + 80
	ft = m.G0
	cS = 16
	ap = ft - cS
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cR
	fu = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fu, 16975311, cR)
	a = m.M
	m.G0 = ap + cS
	aq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU
	if cU != 0 {
		goto r
	}
	Fn2323(m, aq)
	a = m.M
r:
	cX = 0
	fx = m.G0
	cY = 16
	as = fx - cY
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cX
	fy = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fy, 17038673, cX)
	a = m.M
	m.G0 = as + cY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16781668
	cZ = b + 64
	fz = m.G0
	c0 = 16
	at = fz - c0
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cZ
	fA = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fA, 17031779, cZ)
	a = m.M
	m.G0 = at + c0
	c1 = b + 332
	fB = *(*int32)(unsafe.Add(a, _consts[10]))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(fC+3840)))
	if c2 != 0 {
		goto U
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3
	c4 = c3
V:
	if -1 < c4 {
		goto k
	}
	c5 = 0
	fE = *(*int32)(unsafe.Add(a, _consts[10]))
	c6 = fE + 88
	y = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5
	if y == c5 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c8
	if c8 != 0 {
		goto k
	}
	Fn2323(m, y)
	a = m.M
k:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if c9 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c9
	da = b + 48
	fF = m.G0
	db = 16
	au = fF - db
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = da
	fG = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fG, 16975311, da)
	a = m.M
	m.G0 = au + db
	av = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto s
	}
	Fn2323(m, av)
	a = m.M
s:
	dg = 0
	fJ = m.G0
	dh = 16
	ax = fJ - dh
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = dg
	fK = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fK, 17038673, dg)
	a = m.M
	m.G0 = ax + dh
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16781622
	di = b + 32
	fL = m.G0
	dj = 16
	ay = fL - dj
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = di
	fM = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fM, 17031779, di)
	a = m.M
	m.G0 = ay + dj
	dk = b + 332
	fN = *(*int32)(unsafe.Add(a, _consts[10]))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+8)))
	dl = *(*int32)(unsafe.Add(a, uint32(fO+3840)))
	if dl != 0 {
		goto X
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm
	dn = dm
Y:
	if -1 < dn {
		goto l
	}
	do = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[10]))
	dp = fQ + 88
	z = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = do
	if z == do {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dr
	if dr != 0 {
		goto l
	}
	Fn2323(m, z)
	a = m.M
l:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if ds == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ds
	az = 16
	dt = b + az
	fR = m.G0
	aA = fR - az
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dt
	fS = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fS, 16975311, dt)
	a = m.M
	m.G0 = aA + az
	aB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	du = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv
	if dv != 0 {
		goto t
	}
	Fn2323(m, aB)
	a = m.M
t:
	dy = 0
	fV = m.G0
	dz = 16
	aD = fV - dz
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = dy
	fW = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, fW, 17038673, dy)
	a = m.M
	m.G0 = aD + dz
	dA = b + 328
	fX = *(*int32)(unsafe.Add(a, _consts[10]))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+8)))
	dB = *(*int32)(unsafe.Add(a, uint32(fY+3840)))
	if dB != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aE == 0 {
		goto m
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+87))))
	if f1&2 == 0 {
		A = aE
		goto ac
	}
	dC = 0
	f2 = m.G0
	dD = 16
	aF = f2 - dD
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = dC
	f3 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, f3, 17035601, dC)
	a = m.M
	m.G0 = aF + dD
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	dE = *(*int32)(unsafe.Add(a, uint32(f4+8)))
	if dE < 1 {
		goto ad
	}
	aG = 0
	dF = dE
ae:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+12)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+aG)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f7
	f8 = m.G0
	dG = 16
	aH = f8 - dG
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = b
	f9 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5620(m, 19721924, f9, 17037097, b)
	a = m.M
	m.G0 = aH + dG
	dH = dF + -1
	if dH != 0 {
		aG = aG + 4
		dF = dH
		goto ae
	}
ad:
	dI = 0
	ga = m.G0
	dJ = 16
	aI = ga - dJ
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dI
	gb = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, gb, 17035596, dI)
	a = m.M
	m.G0 = aI + dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dK == 0 {
		goto m
	}
	A = dK
ac:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dL {
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dM
	if dM != 0 {
		goto m
	}
	Fn2323(m, A)
	a = m.M
m:
	dN = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dR
	if B == 0 {
		goto u
	}
	dO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dO {
		goto u
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dP
	if dP != 0 {
		goto u
	}
	Fn2323(m, B)
	a = m.M
u:
	m.G0 = b + 336
	return
v:
	Fn5579(m, 17031048, 0)
	a = m.M
	d = aO
a:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 39 {
		goto af
	}
	if o == 0 {
		goto ag
	}
	if 94 < uint32(o+-32) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	Fn5579(m, 16938423, i)
	a = m.M
	d = d + 4
	goto a
af:
	Fn5579(m, 17029374, 0)
	a = m.M
	d = d + 4
	goto a
ag:
	aP = 17031048
	goto w
ah:
	if !(255 < uint32(o)) {
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
		Fn5579(m, 16782063, i+16)
		a = m.M
		d = d + 4
		goto a
	}
	if !(uint32(o) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(i)+32)) = o
		Fn5579(m, 16782049, i+32)
		a = m.M
		d = d + 4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = o
	Fn5579(m, 16782056, i+48)
	a = m.M
	d = d + 4
	goto a
x:
	Fn5579(m, 17031048, 0)
	a = m.M
	e = aU
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 39 {
		goto ai
	}
	if p == 0 {
		goto aj
	}
	if 94 < uint32(p+-32) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	Fn5579(m, 16938423, j)
	a = m.M
	e = e + 4
	goto b
ai:
	Fn5579(m, 17029374, 0)
	a = m.M
	e = e + 4
	goto b
aj:
	aV = 17031048
	goto y
ak:
	if !(255 < uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
		Fn5579(m, 16782063, j+16)
		a = m.M
		e = e + 4
		goto b
	}
	if !(uint32(p) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(j)+32)) = p
		Fn5579(m, 16782049, j+32)
		a = m.M
		e = e + 4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = p
	Fn5579(m, 16782056, j+48)
	a = m.M
	e = e + 4
	goto b
z:
	Fn5579(m, 17031048, 0)
	a = m.M
	f = a0
c:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 39 {
		goto al
	}
	if q == 0 {
		goto am
	}
	if 94 < uint32(q+-32) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	Fn5579(m, 16938423, k)
	a = m.M
	f = f + 4
	goto c
al:
	Fn5579(m, 17029374, 0)
	a = m.M
	f = f + 4
	goto c
am:
	a1 = 17031048
	goto A
an:
	if !(255 < uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
		Fn5579(m, 16782063, k+16)
		a = m.M
		f = f + 4
		goto c
	}
	if !(uint32(q) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(k)+32)) = q
		Fn5579(m, 16782049, k+32)
		a = m.M
		f = f + 4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = q
	Fn5579(m, 16782056, k+48)
	a = m.M
	f = f + 4
	goto c
B:
	Fn5579(m, 17031048, 0)
	a = m.M
	g = bi
d:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 39 {
		goto ao
	}
	if r == 0 {
		goto ap
	}
	if 94 < uint32(r+-32) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	Fn5579(m, 16938423, l)
	a = m.M
	g = g + 4
	goto d
ao:
	Fn5579(m, 17029374, 0)
	a = m.M
	g = g + 4
	goto d
ap:
	bj = 17031048
	goto C
aq:
	if !(255 < uint32(r)) {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
		Fn5579(m, 16782063, l+16)
		a = m.M
		g = g + 4
		goto d
	}
	if !(uint32(r) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(l)+32)) = r
		Fn5579(m, 16782049, l+32)
		a = m.M
		g = g + 4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = r
	Fn5579(m, 16782056, l+48)
	a = m.M
	g = g + 4
	goto d
D:
	Fn5579(m, 17031048, 0)
	a = m.M
	h = bo
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == 39 {
		goto ar
	}
	if s == 0 {
		goto as
	}
	if 94 < uint32(s+-32) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	Fn5579(m, 16938423, n)
	a = m.M
	h = h + 4
	goto e
ar:
	Fn5579(m, 17029374, 0)
	a = m.M
	h = h + 4
	goto e
as:
	bp = 17031048
	goto E
at:
	if !(255 < uint32(s)) {
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
		Fn5579(m, 16782063, n+16)
		a = m.M
		h = h + 4
		goto e
	}
	if !(uint32(s) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(n)+32)) = s
		Fn5579(m, 16782049, n+32)
		a = m.M
		h = h + 4
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = s
	Fn5579(m, 16782056, n+48)
	a = m.M
	h = h + 4
	goto e
F:
	eF = Fn2030(m, bv, 16903149, bu)
	a = m.M
	bx = eF
	goto G
H:
	bH = 0
	eJ = m.G0
	bI = 16
	X = eJ - bI
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bH
	eK = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, eK, 17005220, bH)
	a = m.M
	m.G0 = X + bI
	goto n
I:
	eR = Fn2030(m, bO, 16781578, bN)
	a = m.M
	bQ = eR
	goto J
K:
	b0 = 0
	eV = m.G0
	b1 = 16
	ac = eV - b1
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b0
	eW = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, eW, 17005220, b0)
	a = m.M
	m.G0 = ac + b1
	goto o
L:
	e3 = Fn2030(m, b7, 16781617, b6)
	a = m.M
	b9 = e3
	goto M
N:
	cj = 0
	e7 = m.G0
	ck = 16
	ah = e7 - ck
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cj
	e8 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, e8, 17005220, cj)
	a = m.M
	m.G0 = ah + ck
	goto p
O:
	ff = Fn2030(m, cq, 16840327, cp)
	a = m.M
	cs = ff
	goto P
Q:
	cC = 0
	fj = m.G0
	cD = 16
	am = fj - cD
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cC
	fk = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, fk, 17005220, cC)
	a = m.M
	m.G0 = am + cD
	goto q
R:
	fr = Fn2030(m, cJ, 16903155, cI)
	a = m.M
	cL = fr
	goto S
T:
	cV = 0
	fv = m.G0
	cW = 16
	ar = fv - cW
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cV
	fw = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, fw, 17005220, cV)
	a = m.M
	m.G0 = ar + cW
	goto r
U:
	fD = Fn2030(m, c2, 16781668, c1)
	a = m.M
	c4 = fD
	goto V
W:
	de = 0
	fH = m.G0
	df = 16
	aw = fH - df
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = de
	fI = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, fI, 17005220, de)
	a = m.M
	m.G0 = aw + df
	goto s
X:
	fP = Fn2030(m, dl, 16781622, dk)
	a = m.M
	dn = fP
	goto Y
Z:
	dw = 0
	fT = m.G0
	dx = 16
	aC = fT - dx
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dw
	fU = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn5580(m, 19721924, fU, 17005220, dw)
	a = m.M
	m.G0 = aC + dx
	goto t
aa:
	fZ = Fn2030(m, dB, 16875198, dA)
	a = m.M
	goto ab
}
func Fn6261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gq, B1, b, kW, d8, gr, gs, kX, B2, kY, d9, kZ, k0, k1, k2, k3 int32
	var ea, k4, k5, k6, B3, gt, B4, k7, gu, ar, b1, B5, k8, B6, k9, B7 int32
	var B8, B9, la, Ca, Cb, as, Cc, lb, a4, Cd, lc, Ce, ld, Cf, le, Cg int32
	var Ch, Ci, Cj, lf, lg, a5, lh, li, b2, Ck, lj, gv, gw, Cl, lk, gx int32
	var Cm, ll, gy, Cn, gz, at, b3, Co, lm, Cp, ln, Cq, Cr, Cs, lo, Ct int32
	var Cu, au, Cv, lp, Cw, lq, lr, a6, ls, lt, b4, Cx, lu, gA, gB, Cy int32
	var lv, gC, Cz, CA, CB, lw, gD, CC, gE, av, b5, CD, lx, CE, ly, CF int32
	var CG, CH, lz, CI, CJ, aw, CK, lA, CL, lB, lC, a7, lD, lE, b6, CM int32
	var lF, gF, gG, CN, lG, gH, CO, CP, CQ, lH, gI, CR, gJ, ax, b7, CS int32
	var lI, CT, lJ, CU, CV, CW, lK, CX, CY, ay, CZ, lL, C0, lM, lN, a8 int32
	var lO, lP, b8, C1, lQ, gK, gL, C2, lR, gM, C3, C4, lS, lT, C5, b9 int32
	var lU, gN, lV, ca, C6, C7, lW, cb, C8, eb, C9, lX, lY, Da, lZ, Db int32
	var Dc, l2, cc, l3, Dd, De, Df, l4, W, Dg, l5, a9, l6, Dh, v, Di int32
	var Dj, Dk, l7, Dl, Dm, Dn, l8, l9, Do, Dp, Dq, gO, ma, gP, mb, ba int32
	var mc, md, cd, Dr, me, gQ, gR, Ds, mf, gS, Dt, Du, mg, mh, Dv, ce int32
	var mi, gT, mj, cf, Dw, Dx, mk, cg, Dy, ec, Dz, ml, mm, DA, mn, DB int32
	var DC, mo, ch, mp, DD, DE, DF, mq, X, DG, mr, ms, DH, DI, mt, mu int32
	var mv, bb, mw, mx, ci, DJ, my, gU, gV, DK, mz, gW, DL, DM, DN, DO int32
	var mA, mB, DP, cj, mC, gX, mD, ck, DQ, DR, mE, cl, DS, ed, DT, mF int32
	var mG, DU, mH, DV, DW, mI, cm, mJ, DX, DY, DZ, mK, az, D0, mL, J int32
	var gY, mM, D1, f, D2, mN, D3, gZ, D4, D5, D6, D7, D8, D9, Ea, mO int32
	var Eb, mP, Ec, mQ, Ed, Ee, Ef, Eg, ee, g0, Eh, Ei, ef, Ej, mR, cn int32
	var g1, mS, bc, mT, mU, co, Ek, mV, g2, g3, El, mW, g4, Em, En, Eo int32
	var mX, g5, Ep, g6, aA, cp, Eq, mY, Er, mZ, Es, Et, Eu, m0, Ev, Ew int32
	var aB, Ex, m1, m2, Ey, m3, Ez, m4, EA, eg, g7, EB, EC, eh, ED, m5 int32
	var cq, g8, m6, bd, m7, m8, cr, EE, m9, g9, ha, EF, na, hb, EG, EH int32
	var EI, EJ, EK, EL, nb, hc, EM, hd, aC, cs, EN, nc, EO, nd, EP, EQ int32
	var ER, ne, ES, ET, aD, EU, Y, EV, EW, EX, EY, EZ, he, E0, E1, E2 int32
	var E3, ei, nf, ct, E4, E5, p, ng, ej, nh, ni, nj, nk, nl, E6, j int32
	var Z, hf, hg, hh, E7, E8, nm, nn, no, np, nq, E9, nr, be, ns, nt int32
	var cu, Fa, nu, hi, hj, Fb, hk, nv, Fc, Fd, nw, Fe, nx, ny, Ff, nz int32
	var Fg, nA, Fh, nB, bf, nC, nD, cv, Fi, nE, hl, hm, Fj, nF, hn, nG int32
	var ek, nH, Fk, Fl, Fm, nI, Fn, nJ, el, bg, nK, Fo, Fp, Fq, nL, nM int32
	var nN, nO, Fr, Fs, nP, nQ, Ft, cw, nR, ho, nS, cx, Fu, Fv, nT, cy int32
	var Fw, em, Fx, nU, nV, Fy, nW, Fz, FA, nX, cz, nY, FB, FC, FD, nZ int32
	var K, hp, n0, FE, FF, n1, FG, L, N, en, n2, FH, n3, n4, n5, FI int32
	var n6, n7, n8, c, bh, hq, eo, hr, hs, ht, ep, n9, eq, er, es, FJ int32
	var O, FK, oa, ob, oc, FL, od, FM, FN, FO, oe, FP, FQ, FR, FS, FT int32
	var of, og, FU, oh, FV, FW, aa, oi, oj, ok, ol, bi, om, on, cA, FX int32
	var oo, hu, hv, FY, op, hw, FZ, F0, oq, or, F1, cB, os, hx, ot, cC int32
	var F2, F3, ou, cD, F4, et, F5, ov, ow, F6, ox, F7, F8, oy, cE, oz int32
	var F9, Ga, Gb, oA, ab, Gc, Gd, oB, oC, oD, bj, oE, oF, cF, Ge, oG int32
	var hy, hz, Gf, oH, hA, Gg, Gh, Gi, Gj, Gk, oI, Gl, Gm, Gn, Go, oJ int32
	var oK, oL, Gp, eu, hB, oM, Gq, oN, oO, Gr, oP, Gs, Gt, oQ, oR, ev int32
	var ew, Gu, Gv, oS, aE, oT, oU, oV, oW, hC, oX, Gw, oY, Gx, hD, oZ int32
	var bk, o0, o1, cG, Gy, o2, hE, hF, Gz, o3, hG, o4, o5, o6, GA, ex int32
	var cH, o7, GB, o8, aF, GC, o9, pa, ac, pb, ey, ez, GD, GE, pc, q int32
	var pd, pe, pf, GF, pg, ph, pi, pj, pk, hH, pl, GG, pm, GH, cI, pn int32
	var po, pp, pq, hI, eA, pr, eB, eC, GI, ps, GJ, pt, GK, pu, GL, eD int32
	var pv, pw, px, hJ, hK, py, GM, pz, pA, hL, bl, pB, pC, cJ, GN, pD int32
	var hM, hN, GO, pE, hO, GP, eE, eF, GQ, GR, pF, ad, pG, pH, pI, pJ int32
	var pK, hP, pL, GS, pM, GT, hQ, pN, bm, pO, pP, cK, GU, pQ, hR, hS int32
	var GV, pR, hT, pS, pT, pU, GW, eG, hU, pV, GX, pW, aG, GY, pX, hV int32
	var GZ, eH, eI, G1, G2, pY, ae, pZ, p0, p1, p2, p3, hW, p4, G3, p5 int32
	var G4, r, G5, p6, p7, p8, hX, p9, G6, G7, qa, hY, qb, hZ, h0, G8 int32
	var G9, Ha, qc, qd, Hb, h1, qe, qf, qg, qh, eJ, eK, qi, h2, qj, Hc int32
	var qk, eL, ql, qm, h3, qn, Hd, bn, aH, qo, He, qp, h4, h5, Hf, h6 int32
	var qq, h7, w, qr, qs, qt, qu, h8, qv, Hg, qw, Hh, h9, qx, bo, qy int32
	var qz, cL, Hi, qA, ia, ib, Hj, qB, ic, qC, qD, qE, Hk, cM, cN, qF int32
	var Hl, qG, e, Hm, id, eM, Hn, qH, Ho, eN, ie, qI, ig, ih, qJ, qK int32
	var qL, ii, qM, Hp, qN, ij, ik, eO, Hq, Hr, il, im, x, Hs, Ht, eP int32
	var eQ, Hu, Hv, qO, qP, in, cO, qQ, qR, qS, qT, qU, io, qV, Hw, qW int32
	var Hx, y, qX, qY, ip, eR, qZ, eS, q0, eT, Hy, Hz, HA, HB, eU, q1 int32
	var q2, q3, iq, ir, q4, HC, q5, q6, q7, HD, HE, q8, q9, ra, af, is int32
	var eV, HF, HG, eW, eX, rb, rc, rd, re, eY, it, iu, rf, HH, rg, eZ int32
	var rh, ri, rj, rk, HI, rl, rm, rn, ro, rp, rq, rr, HJ, rs, rt, ru int32
	var rv, rw, HK, cP, cQ, rx, HL, ry, ag, HM, iv, HN, rz, rA, z, HO int32
	var HP, e0, e1, HQ, HR, rB, rC, iw, cR, rD, rE, rF, rG, rH, ix, rI int32
	var HS, rJ, HT, A, rK, rL, iy, e2, rM, e3, rN, e4, HU, HV, HW, HX int32
	var e5, rO, rP, rQ, iz, iA, rR, HY, rS, rT, rU, rV, rW, rX, bp, rY int32
	var rZ, cS, HZ, r0, iB, iC, H0, r1, iD, r2, r3, r4, H1, bq, cT, r5 int32
	var H2, r6, e6, H3, iE, r7, r8, H4, r9, cU, H5, sa, B, H6, H7, e7 int32
	var e8, H8, H9, sb, sc, iF, cV, sd, se, sf, sg, sh, iG, si, Ia, sj int32
	var Ib, h, sk, sl, sm, iH, e9, sn, fa, iI, fb, Ic, Id, Ie, If, fc int32
	var so, sp, sq, iJ, iK, sr, Ig, ss, st, iL, fd, su, sv, Ih, Ii, Ij int32
	var sw, sx, Ik, C, Il, Im, In, sy, Io, fe, sz, ff, sA, sB, Ip, iM int32
	var Iq, sC, Ir, Is, It, Iu, Iv, iN, cW, sD, sE, br, sF, sG, sH, bs int32
	var sI, sJ, cX, Iw, sK, iO, iP, Ix, sL, iQ, sM, sN, sO, Iy, fg, sP int32
	var sQ, Iz, sR, ah, IA, sS, sT, sU, IB, cY, sV, iR, sW, cZ, IC, ID int32
	var sX, c0, IE, fh, IF, sY, sZ, IG, s0, IH, II, s1, c1, s2, IJ, IK int32
	var IL, s3, ai, IM, IN, aj, s4, s5, s6, IO, c2, s7, iS, s8, c3, IP int32
	var IQ, s9, c4, IR, fi, IS, ta, tb, IT, tc, IU, IV, td, c5, te, IW int32
	var IX, IY, tf, ak, tg, th, IZ, I0, c6, ti, tj, I1, k, fj, tk, I2 int32
	var I3, I4, tl, I5, c7, I6, tm, iT, fk, I7, tn, I8, to, iU, fl, I9 int32
	var tp, fm, Ja, tq, D, tr, ts, g, tt, tu, c8, Jb, Jc, Jd, tv, tw int32
	var E, Je, Jf, fn, fo, Jg, Jh, tx, ty, iV, c9, tz, tA, tB, tC, tD int32
	var iW, tE, Ji, tF, Jj, i, tG, tH, iX, fp, tI, fq, tJ, fr, Jk, Jl int32
	var Jm, Jn, fs, tK, tL, tM, iY, iZ, tN, Jo, tO, tP, tQ, Jp, Jq, Jr int32
	var tR, Js, ft, tS, fu, tT, tU, Jt, i0, Ju, tV, Jv, Jw, Jx, Jy, Jz int32
	var i1, da, tW, tX, bt, tY, tZ, t0, bu, t1, t2, db, JA, t3, i2, i3 int32
	var JB, t4, i4, JC, JD, t5, JE, JF, t6, t7, JG, dc, t8, i5, t9, dd int32
	var JH, JI, ua, de, JJ, fv, JK, ub, uc, JL, ud, JM, JN, ue, df, uf int32
	var JO, JP, JQ, ug, al, JR, JS, am, uh, ui, uj, JT, dg, uk, i6, ul int32
	var dh, JU, JV, um, di, JW, fw, JX, un, uo, JY, up, JZ, J0, uq, dj int32
	var ur, J1, J2, J3, us, an, ut, uu, J4, J5, dk, uv, uw, J6, l, fx int32
	var ux, J7, J8, J9, uy, Ka, dl, Kb, uz, i7, fy, Kc, uA, Kd, uB, i8 int32
	var fz, Ke, uC, fA, Kf, uD, F, uE, uF, bv, uG, uH, uI, bw, uJ, uK int32
	var dm, Kg, uL, i9, ja, Kh, jb, uM, Ki, Kj, uN, bx, uO, jc, uP, Kk int32
	var Kl, uQ, jd, uR, n, Km, Kn, uS, uT, P, uU, uV, Ko, Kp, Kq, uW int32
	var uX, uY, uZ, u0, u1, Kr, o, fB, u2, Ks, Kt, Ku, u3, Kv, dn, Kw int32
	var u4, je, fC, Kx, u5, Ky, u6, jf, fD, Kz, u7, fE, KA, u8, Q, u9 int32
	var va, vb, vc, vd, by, ve, vf, do, KB, vg, jg, jh, KC, vh, ji, vi int32
	var jj, KD, vj, KE, KF, KG, vk, KH, vl, vm, vn, KI, fF, vo, vp, KJ int32
	var vq, vr, KK, vs, KL, vt, bz, jk, vu, KM, KN, vv, KO, KP, vw, vx int32
	var KQ, vy, d, jl, KR, vz, vA, vB, fG, vC, vD, jm, vE, vF, vG, vH int32
	var vI, vJ, KS, KT, KU, dp, dq, vK, vL, vM, vN, s, t, KV, KW, KX int32
	var ao, vO, KY, jn, vP, KZ, jo, K0, K1, K2, vQ, K3, K4, K5, vR, K6 int32
	var K7, dr, fH, vS, vT, vU, vV, K8, vW, vX, K9, La, Lb, Lc, Ld, Le int32
	var Lf, vY, ds, jp, Lg, Lh, Li, vZ, v0, jq, v1, v2, jr, Lj, Lk, js int32
	var bA, bB, Ll, v3, jt, ju, Lm, v4, jv, Ln, v5, jw, Lo, jx, aI, dt int32
	var Lp, v6, Lq, v7, Lr, Ls, Lt, v8, Lu, Lv, aJ, Lw, v9, bC, Lx, wa int32
	var G, Ly, Lz, jy, LA, bD, wb, LB, wc, LC, LD, wd, we, jz, wf, wg int32
	var LE, fI, LF, LG, LH, LI, aK, wh, wi, bE, wj, wk, du, LJ, wl, jA int32
	var jB, LK, jC, wm, LL, LM, LN, wn, jD, LO, jE, aL, dv, LP, wo, LQ int32
	var wp, LR, LS, LT, wq, LU, LV, aM, LW, wr, ws, bF, LX, wt, H, LY int32
	var LZ, jF, L0, bG, wu, L2, wv, L4, L6, ww, wx, jG, wy, wz, L7, fJ int32
	var L8, L9, Ma, Mb, aN, wA, wB, bH, wC, wD, dw, Mc, wE, jH, jI, Md int32
	var jJ, wF, Me, Mf, wG, wH, Mg, dx, wI, jK, wJ, dy, Mh, Mi, wK, dz int32
	var Mj, fK, Mk, wL, wM, Ml, wN, Mm, Mn, wO, dA, wP, Mo, Mp, Mq, wQ int32
	var aO, Mr, Ms, wR, R, Mt, Mu, Mv, fL, Mw, wS, wT, wU, wV, Mx, jL int32
	var jM, wW, My, fM, wX, wY, Mz, wZ, S, w0, w1, w2, MA, w3, MB, w4 int32
	var MC, w5, I, MD, ME, jN, MF, bI, w6, MG, w7, MH, MI, w8, w9, jO int32
	var xa, xb, MJ, fN, MK, ML, MM, MN, aP, xc, xd, bJ, xe, xf, dB, MO int32
	var xg, jP, jQ, MP, jR, xh, MQ, MR, jS, MS, MT, jT, xi, MU, jU, MV int32
	var xj, jV, xk, xl, jW, xm, MW, xn, jX, MX, jY, aQ, dC, MY, xo, MZ int32
	var xp, M0, M1, M2, xq, M3, M4, aR, xr, fO, xs, M5, M6, M7, xt, M8 int32
	var bK, M9, fP, Na, Nb, Nc, xu, Nd, xv, dD, Ne, Nf, xw, xx, jZ, xy int32
	var Ng, xz, fQ, Nh, xA, xB, xC, xD, j0, xE, fR, xF, Ni, xG, xH, xI int32
	var xJ, xK, Nj, j1, bL, Nk, xL, j2, Nl, j3, aS, dE, Nm, xM, Nn, xN int32
	var No, Np, Nq, xO, Nr, Ns, aT, xP, fS, xQ, Nt, Nu, Nv, xR, fT, Nw int32
	var xS, Nx, xT, Ny, xU, Nz, NA, bM, NB, fU, NC, ND, NE, xV, NF, xW int32
	var dF, NG, NH, xX, xY, j4, xZ, NI, x0, fV, NJ, x1, x2, x3, x4, j5 int32
	var x5, fW, x6, NK, x7, x8, x9, ya, yb, NL, j6, bN, yc, yd, NM, dG int32
	var ye, j7, yf, dH, NN, NO, yg, dI, NP, fX, NQ, yh, yi, NR, yj, NS int32
	var NT, yk, dJ, yl, NU, NV, NW, ym, aU, NX, yn, fY, yo, NY, NZ, N0 int32
	var yp, N1, fZ, N2, yq, T, N3, N4, N5, f0, N6, yr, ys, yt, yu, N7 int32
	var j8, j9, yv, N8, f1, yw, yx, N9, yy, U, yz, yA, yB, Oa, yC, Ob int32
	var yD, Oc, Od, Oe, Of, yE, Og, yF, dK, Oh, Oi, yG, yH, ka, yI, Oj int32
	var yJ, f2, Ok, yK, yL, yM, yN, kb, yO, f3, yP, Ol, yQ, yR, yS, yT int32
	var yU, Om, kc, bO, yV, f4, yW, On, Oo, Op, yX, bP, Oq, f5, Or, Os int32
	var Ot, yY, Ou, yZ, dL, Ov, Ow, y0, y1, kd, y2, Ox, y3, f6, Oy, y4 int32
	var y5, y6, y7, ke, y8, f7, y9, Oz, za, zb, zc, zd, ze, OA, kf, bQ int32
	var zf, bR, kg, kh, OB, zg, OC, ki, kj, OD, zh, OE, OF, OG, zi, OH int32
	var zj, kk, zk, zl, zm, OI, zn, zo, zp, OJ, f8, dM, zq, OK, zr, f9 int32
	var OL, zs, kl, zt, km, zu, OM, zv, ga, zw, zx, zy, dN, aV, aW, ON int32
	var OO, OP, zz, OQ, zA, OR, zB, OS, kn, zC, zD, OT, OU, zE, OV, OW int32
	var OX, zF, zG, zH, zI, OY, ko, gb, zJ, kp, zK, OZ, zL, gc, zM, zN int32
	var zO, kq, zP, zQ, zR, O0, gd, zS, zT, O1, zU, V, O2, zV, zW, dO int32
	var dP, O3, O4, O5, zX, O6, zY, O7, zZ, O8, kr, z0, z1, O9, Pa, z2 int32
	var Pb, Pc, Pd, z3, z4, z5, z6, Pe, ks, ge, z7, kt, z8, Pf, z9, gf int32
	var Aa, Ab, Ac, ku, Ad, Ae, Pg, dQ, Af, kv, Ag, dR, Ph, Pi, Ah, dS int32
	var Pj, gg, Pk, Ai, Aj, Pl, Ak, Pm, Pn, Al, dT, Am, Po, Pp, Pq, An int32
	var ap, Pr, Ps, dU, Ao, Pt, Pu, Ap, Pv, Aq, Pw, Px, Py, Ar, As, At int32
	var Au, bS, Av, Aw, dV, Pz, Ax, kw, kx, PA, Ay, ky, PB, PC, Az, gh int32
	var AA, AB, PD, PE, PF, AC, AD, PG, dW, PH, AE, AF, AG, AH, bT, AI int32
	var AJ, dX, PI, AK, kz, kA, PJ, AL, kB, AM, bU, AN, kC, AO, PK, PL int32
	var AP, kD, AQ, aX, PM, PN, AR, AS, bV, kE, PO, AT, PP, PQ, PR, PS int32
	var PT, dY, AU, AV, bW, AW, AX, AY, bX, AZ, A0, dZ, PU, A1, kF, kG int32
	var PV, A2, kH, PW, A3, kI, PX, kJ, aY, d0, PY, A4, PZ, A5, P0, P1 int32
	var P2, A6, P3, P4, aZ, P5, A7, kK, P6, P7, P8, A8, kL, P9, kM, a0 int32
	var d1, Qa, A9, Qb, Ba, Qc, Qd, Qe, Bb, Qf, Qg, a1, Bc, Qh, Qi, Qj int32
	var a2, Qk, Ql, Qm, Qn, Qo, kN, Qp, Qq, Qr, Qs, u, Bd, Be, kO, d2 int32
	var Qt, Bf, Qu, Bg, Qv, Qw, Qx, Bh, Qy, Qz, a3, QA, QB, Bi, gi, QC int32
	var QD, QE, Bj, Bk, bY, Bl, Bm, d3, QF, Bn, kP, kQ, QG, Bo, kR, Bp int32
	var Bq, bZ, Br, Bs, d4, QH, Bt, kS, kT, QI, Bu, kU, QJ, QK, QL, QM int32
	var QN, QO, QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY, QZ, Q0, Q1, Q2 int32
	var Bv, Q3, Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh int32
	var Ri, Rj, Rk, d5, Bw, Bx, By, Bz, BA, Rl, BB, Rm, BC, Rn, Ro, BD int32
	var Rp, BE, Rq, BF, kV, Rr, gj, BG, BH, Rs, BI, gk, BJ, BK, BL, gl int32
	var BM, BN, Rt, Ru, Rv, BO, BP, Rw, Rx, BQ, gm, gn, BR, BS, b0 int32
	var Ry, aq, BT, BU, BV, BW, BX, BY, BZ int64
	var Rz, RA, d6, d7, gp, B0 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cj, CA, CP, C4, C8, Du, Dy, DM, DS, D3, D6, D8, D9, En, EH, E1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Fd, Fw, FT, F0, F4, Gh, IE, IR, JD, JJ, JW, Kj, LC, LI, LM, L4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Mb, Mf, Mj, MH, MN, MR, Nh, NJ, NP, Ok, Oy, Pj, PC, P7, Qq, QK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = QM, QO, QQ, QS, QU, QW, QY, Q0, Q4, Q6, Q8, Ra, Rc, Re, Rg, Ri
	_ = Rk
	gq = 0
	B1 = m.G0
	b = B1 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1+140))) = gq
	*(*int32)(unsafe.Add(a, uint32(l1+148))) = gq
	kW = 8
	d8 = *(*int32)(unsafe.Add(a, uint32(l1+kW)))
	*(*int64)(unsafe.Add(a, uint32(d8+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(d8+kW)))
	if gr < 1 {
		goto dj
	}
	gs = gr<<2 + -4
	kX = gr + 1
dk:
	B2 = *(*int32)(unsafe.Add(a, uint32(d8+12)))
	kY = B2 + gs
	d9 = *(*int32)(unsafe.Add(a, uint32(kY)))
	if d9 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(kY))) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < kZ {
		goto Y
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = k0
	if k0 != 0 {
		goto Y
	}
	Fn2323(m, d9)
	a = m.M
Y:
	k1 = kX + -1
	if 1 < uint32(k1) {
		gs = gs + -4
		kX = k1
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(d8+8))) = 0
dj:
	k2 = Fn2349(m, l1, 19718700)
	a = m.M
	if k2 == 0 {
		goto g
	}
	k3 = l1 + 28
	ea = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k2
	if ea == 0 {
		goto Z
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < k4 {
		goto Z
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = k5
	if k5 != 0 {
		goto Z
	}
	Fn2323(m, ea)
	a = m.M
Z:
	k6 = l1 + 92
b:
	B3 = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	gt = *(*int32)(unsafe.Add(a, uint32(k6)))
	if B3-gt < 1 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(k6))) = gt + 1
	B4 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	k7 = B4 + gt
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k7
	lb = k7
dm:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(lb))))
	switch a4 + -40 {
	case 0:
		goto dn
	case 1:
		goto do
	default:
	case 6:
		goto a
	case 8:
		goto dp
	case 9:
		goto dq
	case 10:
		goto dr
	case 26:
		goto ds
	case 27:
		goto dt
	case 30:
		goto du
	case 31:
		goto dv
	case 33:
		goto dw
	case 34:
		goto dx
	case 35:
		goto dy
	case 36:
		goto dz
	case 37:
		goto dA
	case 38:
		goto dB
	case 40:
		goto dC
	case 41:
		goto dD
	case 42:
		goto dE
	case 43:
		goto dF
	case 44:
		goto dG
	case 45:
		goto dH
	case 46:
		goto dI
	case 48:
		goto dJ
	case 53:
		goto dK
	case 57:
		goto dL
	case 58:
		goto dM
	case 59:
		goto dN
	case 60:
		goto dO
	case 61:
		goto dP
	case 63:
		goto dQ
	case 64:
		goto dR
	case 65:
		goto dS
	case 66:
		goto dT
	case 68:
		goto dU
	case 71:
		goto dV
	case 72:
		goto dW
	case 73:
		goto dX
	case 74:
		goto dY
	case 75:
		goto dZ
	case 76:
		goto d0
	case 77:
		goto d1
	case 85:
		goto d2
	case 88:
		goto d3
	case 89:
		goto d4
	case 90:
		goto d5
	case 91:
		goto d6
	case 92:
		goto d7
	case 93:
		goto d8
	case 94:
		goto d9
	case 95:
		goto ea
	case 96:
		goto eb
	case 97:
		goto ec
	case 98:
		goto ed
	case 99:
		goto ee
	case 100:
		goto ef
	case 101:
		goto eg
	case 102:
		goto eh
	case 103:
		goto ei
	case 104:
		goto ej
	case 105:
		goto ek
	case 106:
		goto el
	case 107:
		goto em
	case 108:
		goto en
	case 109:
		goto eo
	case 110:
		goto ep
	case 111:
		goto eq
	case 112:
		goto er
	}
	if 94 < uint32((a4+-32)&255) {
		goto aa
	}
	if a4 == 39 {
		goto aa
	}
	if a4 == 92 {
		goto aa
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	QK = Fn4454(m, QJ, 17002772, b)
	a = m.M
g:
	BQ = l1 + 28
	gm = *(*int32)(unsafe.Add(a, uint32(BQ)))
	if gm != 0 {
		goto es
	}
	b0 = 0
v:
	m.G0 = b + 160
	return b0
a:
	BA = 0
	Rl = *(*int32)(unsafe.Add(a, _consts[10]))
	BB = *(*int32)(unsafe.Add(a, uint32(Rl+88)))
	if BB == BA {
		BC = BA
		goto et
	}
	Rm = *(*int32)(unsafe.Add(a, uint32(BB+4)))
	BC = Rm
et:
	if BC != 0 {
		goto g
	}
	Rn = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	Ro = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	BD = Rn - Ro
	if BD < 1 {
		goto eu
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = BD
	BE = b + 32
	Rq = m.G0
	BF = 16
	kV = Rq - BF
	m.G0 = kV
	*(*int32)(unsafe.Add(a, uint32(kV)+12)) = BE
	Rr = *(*int32)(unsafe.Add(a, _consts[10]))
	gj = Fn910(m, Rr, Rp, 16866201, BE)
	a = m.M
	m.G0 = kV + BF
	if gj == 0 {
		goto g
	}
	BG = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < BG {
		goto a9
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = BH
	if BH != 0 {
		goto a9
	}
	Fn2323(m, gj)
	a = m.M
a9:
	Rs = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = Rs
eu:
	BI = l1 + 28
	gk = *(*int32)(unsafe.Add(a, uint32(BI)))
	if gk == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(BI))) = 0
	BJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < BJ {
		goto ab
	}
	BK = BJ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = BK
	if BK != 0 {
		goto ab
	}
	Fn2323(m, gk)
	a = m.M
ab:
	BL = 8
	gl = *(*int32)(unsafe.Add(a, uint32(l1+BL)))
	BM = gl + BL
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	Rt = *(*int32)(unsafe.Add(a, uint32(gl+20)))
	if Rt < BN {
		goto ev
	}
	Ru = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Rv = *(*int32)(unsafe.Add(a, uint32(gl+16)))
	if Rv != 0 {
		goto ew
	}
	BO = 16782541
ex:
	Fn4467(m, Ru, BO)
	a = m.M
	b0 = 0
	goto v
w:
	Bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Bw {
		goto ba
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Bx
	if Bx != 0 {
		goto ba
	}
	Fn2323(m, s)
	a = m.M
ba:
	if t == 0 {
		goto ac
	}
	By = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < By {
		goto ac
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Bz
	if Bz != 0 {
		goto ac
	}
	Fn2323(m, t)
	a = m.M
ac:
	if d5 == 0 {
		goto b
	}
	goto a
Q:
	d5 = 1
	goto w
ad:
	Rj = *(*int32)(unsafe.Add(a, _consts[10]))
	Rk = Fn1228(m, Rj)
	a = m.M
	goto a
ae:
	Rh = *(*int32)(unsafe.Add(a, _consts[10]))
	Ri = Fn1228(m, Rh)
	a = m.M
	goto a
af:
	Rf = *(*int32)(unsafe.Add(a, _consts[10]))
	Rg = Fn1228(m, Rf)
	a = m.M
	goto a
ag:
	Rd = *(*int32)(unsafe.Add(a, _consts[10]))
	Re = Fn1228(m, Rd)
	a = m.M
	goto a
bb:
	Rb = *(*int32)(unsafe.Add(a, _consts[10]))
	Rc = Fn1228(m, Rb)
	a = m.M
	goto a
ah:
	Q9 = *(*int32)(unsafe.Add(a, _consts[10]))
	Ra = Fn1228(m, Q9)
	a = m.M
	goto a
ai:
	Q7 = *(*int32)(unsafe.Add(a, _consts[10]))
	Q8 = Fn1228(m, Q7)
	a = m.M
	goto a
aj:
	Q5 = *(*int32)(unsafe.Add(a, _consts[10]))
	Q6 = Fn1228(m, Q5)
	a = m.M
	goto a
ak:
	Q3 = *(*int32)(unsafe.Add(a, _consts[10]))
	Q4 = Fn1228(m, Q3)
	a = m.M
	goto a
ey:
	Q1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q2 = *(*int32)(unsafe.Add(a, uint32(eO+16)))
	if Q2 != 0 {
		goto ez
	}
	Bv = 16782541
eA:
	Fn4467(m, Q1, Bv)
	a = m.M
	goto a
al:
	QZ = *(*int32)(unsafe.Add(a, _consts[10]))
	Q0 = Fn1228(m, QZ)
	a = m.M
	goto a
am:
	QX = *(*int32)(unsafe.Add(a, _consts[10]))
	QY = Fn1228(m, QX)
	a = m.M
	goto a
an:
	QV = *(*int32)(unsafe.Add(a, _consts[10]))
	QW = Fn1228(m, QV)
	a = m.M
	goto a
ao:
	QT = *(*int32)(unsafe.Add(a, _consts[10]))
	QU = Fn1228(m, QT)
	a = m.M
	goto a
ap:
	QR = *(*int32)(unsafe.Add(a, _consts[10]))
	QS = Fn1228(m, QR)
	a = m.M
	goto a
aq:
	QP = *(*int32)(unsafe.Add(a, _consts[10]))
	QQ = Fn1228(m, QP)
	a = m.M
	goto a
aa:
	QN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	QO = Fn4454(m, QN, 17002636, b+16)
	a = m.M
	goto g
ar:
	QL = *(*int32)(unsafe.Add(a, _consts[10]))
	QM = Fn1228(m, QL)
	a = m.M
	goto a
ec:
	Bp = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < Bp {
		goto eB
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = Bp + 1
eB:
	Bq = 8
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+Bq)))
	Br = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	Bs = bZ + Bq
	d4 = *(*int32)(unsafe.Add(a, uint32(Bs)))
	QH = *(*int32)(unsafe.Add(a, uint32(bZ+24)))
	if d4 != QH {
		Bu = Br
		kU = d4
		goto eC
	}
	Bt = int32(uint32(d4)>>3) + 6
	if uint32(d4^2147483647) < uint32(Bt) {
		goto ad
	}
	kS = Bt + d4
	if 536870911 < uint32(kS) {
		goto ad
	}
	kT = Fn2581(m, Br, kS<<2)
	a = m.M
	if kT == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bZ+24))) = kS
	*(*int32)(unsafe.Add(a, uint32(bZ+12))) = kT
	QI = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	Bu = kT
	kU = QI
eC:
	*(*int32)(unsafe.Add(a, uint32(Bs))) = kU + 1
	*(*int32)(unsafe.Add(a, uint32(Bu+kU<<2))) = 19571624
	goto b
eb:
	Bj = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < Bj {
		goto eD
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = Bj + 1
eD:
	Bk = 8
	bY = *(*int32)(unsafe.Add(a, uint32(l1+Bk)))
	Bl = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	Bm = bY + Bk
	d3 = *(*int32)(unsafe.Add(a, uint32(Bm)))
	QF = *(*int32)(unsafe.Add(a, uint32(bY+24)))
	if d3 != QF {
		Bo = Bl
		kR = d3
		goto eE
	}
	Bn = int32(uint32(d3)>>3) + 6
	if uint32(d3^2147483647) < uint32(Bn) {
		goto ae
	}
	kP = Bn + d3
	if 536870911 < uint32(kP) {
		goto ae
	}
	kQ = Fn2581(m, Bl, kP<<2)
	a = m.M
	if kQ == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bY+24))) = kP
	*(*int32)(unsafe.Add(a, uint32(bY+12))) = kQ
	QG = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	Bo = kQ
	kR = QG
eE:
	*(*int32)(unsafe.Add(a, uint32(Bm))) = kR + 1
	*(*int32)(unsafe.Add(a, uint32(Bo+kR<<2))) = 19571608
	goto b
d7:
	QE = Fn6309(m, l0, l1, 4)
	a = m.M
	if 0 <= QE {
		goto b
	}
	goto a
d6:
	QD = Fn6309(m, l0, l1, 2)
	a = m.M
	if 0 <= QD {
		goto b
	}
	goto a
d5:
	QC = Fn6309(m, l0, l1, 1)
	a = m.M
	if 0 <= QC {
		goto b
	}
	goto a
eo:
	P8 = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	A8 = l1 + 92
	kL = *(*int32)(unsafe.Add(a, uint32(A8)))
	if P8-kL < 8 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(A8))) = kL + 8
	P9 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P9 + kL
eG:
	Bc = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if Bc < 0 {
		goto bc
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if Bc <= Qh {
		goto eH
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Qi, 16897546)
	a = m.M
	goto a
d3:
	PW = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	A3 = l1 + 92
	kI = *(*int32)(unsafe.Add(a, uint32(A3)))
	if PW-kI < 1 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(A3))) = kI + 1
	PX = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	A7 = PX + kI
eJ:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(A7))))
	if uint32(kK) < 6 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kK
	P6 = *(*int32)(unsafe.Add(a, _consts[32]))
	P7 = Fn4454(m, P6, 16935452, b+112)
	a = m.M
	goto a
dE:
	AM = 8
	bU = *(*int32)(unsafe.Add(a, uint32(l1+AM)))
	AN = bU + AM
	kC = *(*int32)(unsafe.Add(a, uint32(AN)))
	AO = *(*int32)(unsafe.Add(a, uint32(bU+20)))
	if AO < kC {
		goto eL
	}
	PK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	PL = *(*int32)(unsafe.Add(a, uint32(bU+16)))
	if PL != 0 {
		goto eM
	}
	AP = 16782541
eN:
	Fn4467(m, PK, AP)
	a = m.M
	goto a
dD:
	Az = 8
	gh = *(*int32)(unsafe.Add(a, uint32(l1+Az)))
	AA = gh + Az
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	PD = *(*int32)(unsafe.Add(a, uint32(gh+20)))
	if PD < AB {
		goto eO
	}
	PE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	PF = *(*int32)(unsafe.Add(a, uint32(gh+16)))
	if PF != 0 {
		goto eP
	}
	AC = 16782541
eQ:
	Fn4467(m, PE, AC)
	a = m.M
	goto a
dC:
	Ad = b + 140
	Ae = l1 + 88
	Pg = *(*int32)(unsafe.Add(a, uint32(Ae)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	Af = l1 + 100
	kv = Pg
eR:
	if kv <= dQ {
		goto bd
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	dR = dQ
eS:
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(Ag+dR))))
	if Ph != 10 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dR + 1
	Pi = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	Ah = dR - dQ
	dS = Fn2581(m, Pi, Ah+2)
	a = m.M
	if dS != 0 {
		goto eU
	}
	Pj = Fn4493(m)
	a = m.M
	ap = -1
x:
	if ap < 0 {
		goto a
	}
	if ap != 0 {
		goto eV
	}
	Pr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Pr, 16927231)
	a = m.M
	goto a
d1:
	zP = 0
	zQ = l1 + 140
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	if zP < zR {
		goto eW
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, O0, 16966529)
	a = m.M
	goto a
dZ:
	zy = 8
	dN = *(*int32)(unsafe.Add(a, uint32(l1+zy)))
	aV = *(*int32)(unsafe.Add(a, uint32(dN+zy)))
	aW = aV + -2
	if aV < aW {
		goto eX
	}
	ON = *(*int32)(unsafe.Add(a, uint32(dN+20)))
	if ON < aW {
		goto eY
	}
eX:
	OO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	OP = *(*int32)(unsafe.Add(a, uint32(dN+16)))
	if OP != 0 {
		goto eZ
	}
	zz = 16782541
e0:
	Fn4467(m, OO, zz)
	a = m.M
	kq = -1
be:
	if 0 <= kq {
		goto b
	}
	goto a
dq:
	zn = 0
	zo = l1 + 140
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	if zn < zp {
		goto e1
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, OJ, 16966529)
	a = m.M
	goto a
dp:
	zf = 8
	bR = *(*int32)(unsafe.Add(a, uint32(l1+zf)))
	kg = *(*int32)(unsafe.Add(a, uint32(bR+zf)))
	kh = *(*int32)(unsafe.Add(a, uint32(l1+140)))
	if kh < 1 {
		goto bf
	}
	OB = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	zg = OB + kh<<2
	OC = *(*int32)(unsafe.Add(a, uint32(zg+-4)))
	if OC != kg {
		goto bf
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(l1+140))) = ki
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(bR+16))) = base.B2i32(ki != kj)
	if ki == kj {
		zh = kj
		goto e2
	}
	OD = *(*int32)(unsafe.Add(a, uint32(zg+-8)))
	zh = OD
e2:
	*(*int32)(unsafe.Add(a, uint32(bR+20))) = zh
	goto b
en:
	yV = 8
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+yV)))
	yW = *(*int32)(unsafe.Add(a, uint32(f4+yV)))
	On = *(*int32)(unsafe.Add(a, uint32(f4+20)))
	if On < yW {
		goto e3
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Op = *(*int32)(unsafe.Add(a, uint32(f4+16)))
	if Op != 0 {
		goto e4
	}
	yX = 16782541
e5:
	Fn4467(m, Oo, yX)
	a = m.M
	goto a
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	yc = b + 140
	yd = l1 + 88
	NM = *(*int32)(unsafe.Add(a, uint32(yd)))
	dG = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	ye = l1 + 100
	j7 = NM
e6:
	if j7 <= dG {
		goto bg
	}
	yf = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	dH = dG
e7:
	NN = int32(*(*uint8)(unsafe.Add(a, uint32(yf+dH))))
	if NN != 10 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dH + 1
	NO = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	yg = dH - dG
	dI = Fn2581(m, NO, yg+2)
	a = m.M
	if dI != 0 {
		goto e9
	}
	NP = Fn4493(m)
	a = m.M
	aU = -1
y:
	if aU < 0 {
		goto a
	}
	if 1 < uint32(aU) {
		goto fa
	}
	NX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, NX, 16927231)
	a = m.M
	goto a
dY:
	Nk = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	xL = l1 + 92
	j2 = *(*int32)(unsafe.Add(a, uint32(xL)))
	if Nk-j2 < 4 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(xL))) = j2 + 4
	Nl = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Nl + j2
fc:
	xP = 8
	fS = *(*int32)(unsafe.Add(a, uint32(l1+xP)))
	xQ = *(*int32)(unsafe.Add(a, uint32(fS+xP)))
	Nt = *(*int32)(unsafe.Add(a, uint32(fS+20)))
	if Nt < xQ {
		goto fd
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Nv = *(*int32)(unsafe.Add(a, uint32(fS+16)))
	if Nv != 0 {
		goto fe
	}
	xR = 16782541
ff:
	Fn4467(m, Nu, xR)
	a = m.M
	goto a
dX:
	MW = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	xn = l1 + 92
	jX = *(*int32)(unsafe.Add(a, uint32(xn)))
	if MW-jX < 1 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(xn))) = jX + 1
	MX = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = MX + jX
fh:
	xr = 8
	fO = *(*int32)(unsafe.Add(a, uint32(l1+xr)))
	xs = *(*int32)(unsafe.Add(a, uint32(fO+xr)))
	M5 = *(*int32)(unsafe.Add(a, uint32(fO+20)))
	if M5 < xs {
		goto fi
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	M7 = *(*int32)(unsafe.Add(a, uint32(fO+16)))
	if M7 != 0 {
		goto fj
	}
	xt = 16782541
fk:
	Fn4467(m, M6, xt)
	a = m.M
	goto a
dn:
	jS = *(*int32)(unsafe.Add(a, uint32(l1+140)))
	MS = *(*int32)(unsafe.Add(a, uint32(l1+144)))
	if MS <= jS {
		goto fl
	}
	MT = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	xj = MT
	jV = jS
fm:
	xk = 1
	*(*int32)(unsafe.Add(a, uint32(l1+140))) = jV + xk
	xl = 8
	jW = *(*int32)(unsafe.Add(a, uint32(l1+xl)))
	xm = *(*int32)(unsafe.Add(a, uint32(jW+xl)))
	*(*int32)(unsafe.Add(a, uint32(jW+20))) = xm
	*(*int32)(unsafe.Add(a, uint32(jW+16))) = xk
	*(*int32)(unsafe.Add(a, uint32(xj+jV<<2))) = xm
	goto b
dQ:
	wG = b + 140
	wH = l1 + 88
	Mg = *(*int32)(unsafe.Add(a, uint32(wH)))
	dx = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	wI = l1 + 100
	jK = Mg
fn:
	if jK <= dx {
		goto bh
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	dy = dx
fo:
	Mh = int32(*(*uint8)(unsafe.Add(a, uint32(wJ+dy))))
	if Mh != 10 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dy + 1
	Mi = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	wK = dy - dx
	dz = Fn2581(m, Mi, wK+2)
	a = m.M
	if dz != 0 {
		goto fq
	}
	Mj = Fn4493(m)
	a = m.M
	aO = -1
z:
	if aO < 0 {
		goto a
	}
	if 1 < uint32(aO) {
		goto fr
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Mr, 16927231)
	a = m.M
	goto a
dT:
	LN = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	wn = l1 + 92
	jD = *(*int32)(unsafe.Add(a, uint32(wn)))
	if LN-jD < 4 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(wn))) = jD + 4
	LO = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	wr = LO + jD
ft:
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	bF = ws | ws>>31
	LX = m.G0
	wt = 16
	H = LX - wt
	m.G0 = H
	LY = *(*int32)(unsafe.Add(a, uint32(l1+wt)))
	if uint32(LY) <= uint32(bF) {
		goto fu
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jF = *(*int32)(unsafe.Add(a, uint32(LZ+bF<<2)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = jF
	if jF != 0 {
		aN = jF
		goto as
	}
fu:
	L0 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if L0 == 0 {
		goto bi
	}
	bG = Fn1787(m, bF)
	a = m.M
	if bG == 0 {
		goto bj
	}
	wu = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	L2 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(L2) <= uint32(bF) {
		goto fv
	}
	wv = 12
	L4 = Fn1979(m, wu, bG, H+wv)
	a = m.M
	L6 = *(*int32)(unsafe.Add(a, uint32(l1+wv)))
	ww = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(L6+bF<<2))) = ww
	jG = ww
fw:
	wy = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < wy {
		fJ = jG
		goto bk
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = wz
	if wz != 0 {
		fJ = jG
		goto bk
	}
	Fn2323(m, bG)
	a = m.M
	L7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fJ = L7
bk:
	if fJ != 0 {
		aN = fJ
		goto as
	}
	L8 = Fn4469(m)
	a = m.M
	if L8 == 0 {
		goto bi
	}
	L9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aN = L9
as:
	m.G0 = H + 16
	if aN == 0 {
		goto a
	}
	wA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < wA {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = wA + 1
fx:
	wB = 8
	bH = *(*int32)(unsafe.Add(a, uint32(l1+wB)))
	wC = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	wD = bH + wB
	dw = *(*int32)(unsafe.Add(a, uint32(wD)))
	Mc = *(*int32)(unsafe.Add(a, uint32(bH+24)))
	if dw != Mc {
		jJ = dw
		wF = wC
		goto fy
	}
	wE = int32(uint32(dw)>>3) + 6
	if uint32(dw^2147483647) < uint32(wE) {
		goto at
	}
	jH = wE + dw
	if 536870911 < uint32(jH) {
		goto at
	}
	jI = Fn2581(m, wC, jH<<2)
	a = m.M
	if jI == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bH+24))) = jH
	*(*int32)(unsafe.Add(a, uint32(bH+12))) = jI
	Md = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	jJ = Md
	wF = jI
fy:
	*(*int32)(unsafe.Add(a, uint32(wD))) = jJ + 1
	*(*int32)(unsafe.Add(a, uint32(wF+jJ<<2))) = aN
	goto b
dR:
	Ln = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	v5 = l1 + 92
	jw = *(*int32)(unsafe.Add(a, uint32(v5)))
	if Ln-jw < 1 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(v5))) = jw + 1
	Lo = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	v9 = Lo + jw
fA:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(v9))))
	Lx = m.G0
	wa = 16
	G = Lx - wa
	m.G0 = G
	Ly = *(*int32)(unsafe.Add(a, uint32(l1+wa)))
	if uint32(Ly) <= uint32(bC) {
		goto fB
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jy = *(*int32)(unsafe.Add(a, uint32(Lz+bC<<2)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = jy
	if jy != 0 {
		aK = jy
		goto au
	}
fB:
	LA = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if LA == 0 {
		goto bl
	}
	bD = Fn1787(m, bC)
	a = m.M
	if bD == 0 {
		goto bm
	}
	wb = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	LB = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(LB) <= uint32(bC) {
		goto fC
	}
	wc = 12
	LC = Fn1979(m, wb, bD, G+wc)
	a = m.M
	LD = *(*int32)(unsafe.Add(a, uint32(l1+wc)))
	wd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(LD+bC<<2))) = wd
	jz = wd
fD:
	wf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < wf {
		fI = jz
		goto bn
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = wg
	if wg != 0 {
		fI = jz
		goto bn
	}
	Fn2323(m, bD)
	a = m.M
	LE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fI = LE
bn:
	if fI != 0 {
		aK = fI
		goto au
	}
	LF = Fn4469(m)
	a = m.M
	if LF == 0 {
		goto bl
	}
	LG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aK = LG
au:
	m.G0 = G + 16
	if aK == 0 {
		goto a
	}
	wh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < wh {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = wh + 1
fE:
	wi = 8
	bE = *(*int32)(unsafe.Add(a, uint32(l1+wi)))
	wj = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	wk = bE + wi
	du = *(*int32)(unsafe.Add(a, uint32(wk)))
	LJ = *(*int32)(unsafe.Add(a, uint32(bE+24)))
	if du != LJ {
		jC = du
		wm = wj
		goto fF
	}
	wl = int32(uint32(du)>>3) + 6
	if uint32(du^2147483647) < uint32(wl) {
		goto av
	}
	jA = wl + du
	if 536870911 < uint32(jA) {
		goto av
	}
	jB = Fn2581(m, wj, jA<<2)
	a = m.M
	if jB == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bE+24))) = jA
	*(*int32)(unsafe.Add(a, uint32(bE+12))) = jB
	LK = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	jC = LK
	wm = jB
fF:
	*(*int32)(unsafe.Add(a, uint32(wk))) = jC + 1
	*(*int32)(unsafe.Add(a, uint32(wm+jC<<2))) = aK
	goto b
dr:
	vY = 8
	ds = *(*int32)(unsafe.Add(a, uint32(l1+vY)))
	jp = *(*int32)(unsafe.Add(a, uint32(ds+vY)))
	Lg = *(*int32)(unsafe.Add(a, uint32(ds+20)))
	if Lg < jp {
		goto fG
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Li = *(*int32)(unsafe.Add(a, uint32(ds+16)))
	if Li != 0 {
		goto fH
	}
	vZ = 16782541
fI:
	Fn4467(m, Lh, vZ)
	a = m.M
	goto a
dM:
	vt = 8
	bz = *(*int32)(unsafe.Add(a, uint32(l1+vt)))
	jk = *(*int32)(unsafe.Add(a, uint32(bz+vt)))
	vu = *(*int32)(unsafe.Add(a, uint32(bz+20)))
	if vu <= jk+-2 {
		goto fJ
	}
	KM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	KN = *(*int32)(unsafe.Add(a, uint32(bz+16)))
	if KN != 0 {
		goto fK
	}
	vv = 16782541
fL:
	Fn4467(m, KM, vv)
	a = m.M
	goto a
dP:
	vl = 0
	vm = l1 + 140
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	if vl < vn {
		goto fM
	}
	KI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, KI, 16966529)
	a = m.M
	goto a
dL:
	vi = 8
	jj = *(*int32)(unsafe.Add(a, uint32(l1+vi)))
	KD = *(*int32)(unsafe.Add(a, uint32(jj+vi)))
	vj = KD + -1
	KE = *(*int32)(unsafe.Add(a, uint32(jj+20)))
	if KE < vj {
		goto fN
	}
	KF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	KG = *(*int32)(unsafe.Add(a, uint32(jj+16)))
	if KG != 0 {
		goto fO
	}
	vk = 16782541
fP:
	Fn4467(m, KF, vk)
	a = m.M
	goto a
em:
	uN = 8
	bx = *(*int32)(unsafe.Add(a, uint32(l1+uN)))
	uO = bx + uN
	jc = *(*int32)(unsafe.Add(a, uint32(uO)))
	uP = *(*int32)(unsafe.Add(a, uint32(bx+20)))
	if uP < jc {
		goto fQ
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Kl = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	if Kl != 0 {
		goto fR
	}
	uQ = 16782541
fS:
	Fn4467(m, Kk, uQ)
	a = m.M
	goto a
dN:
	t6 = b + 140
	t7 = l1 + 88
	JG = *(*int32)(unsafe.Add(a, uint32(t7)))
	dc = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	t8 = l1 + 100
	i5 = JG
fT:
	if i5 <= dc {
		goto bo
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	dd = dc
fU:
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(t9+dd))))
	if JH != 10 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dd + 1
	JI = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	ua = dd - dc
	de = Fn2581(m, JI, ua+2)
	a = m.M
	if de != 0 {
		goto fW
	}
	JJ = Fn4493(m)
	a = m.M
	al = -1
A:
	if al < 0 {
		goto a
	}
	if 1 < uint32(al) {
		goto fX
	}
	JR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, JR, 16927231)
	a = m.M
	goto a
el:
	JF = Fn6304(m, l0, l1, 1)
	a = m.M
	if 0 <= JF {
		goto b
	}
	goto a
d4:
	t5 = 0
	JE = Fn6304(m, l0, l1, t5)
	a = m.M
	if t5 <= JE {
		goto b
	}
	goto a
dS:
	sM = 0
	sN = l1 + 140
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	if sM < sO {
		goto fY
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Iy, 16966529)
	a = m.M
	goto a
dV:
	r2 = 0
	r3 = l1 + 140
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	if r2 < r4 {
		goto fZ
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, H1, 16966529)
	a = m.M
	goto a
ek:
	ru = 0
	rv = l1 + 140
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	if ru < rw {
		goto f0
	}
	HK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, HK, 16966529)
	a = m.M
	goto a
ej:
	qC = 0
	qD = l1 + 140
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	if qC < qE {
		goto f1
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Hk, 16966529)
	a = m.M
	goto a
ei:
	h7 = 0
	w = Fn2863(m, 19634640, h7)
	a = m.M
	if w == h7 {
		h9 = h7
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(w+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(w+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(w+20))) = w + 32
	*(*int32)(unsafe.Add(a, uint32(w+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(w+8))) = 0
	qr = *(*int32)(unsafe.Add(a, _consts[3]))
	qs = *(*int32)(unsafe.Add(a, uint32(qr+3836)))
	qt = qs + 4
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	h8 = w + -8
	*(*int32)(unsafe.Add(a, uint32(qu))) = h8
	qv = w + -4
	Hg = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qu | Hg&3
	qw = qr + 3824
	Hh = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = Hh + 1
	*(*int32)(unsafe.Add(a, uint32(h8))) = qs
	*(*int32)(unsafe.Add(a, uint32(qt))) = h8
	h9 = w
f2:
	if h9 == 0 {
		goto a
	}
	qx = 8
	bo = *(*int32)(unsafe.Add(a, uint32(l1+qx)))
	qy = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	qz = bo + qx
	cL = *(*int32)(unsafe.Add(a, uint32(qz)))
	Hi = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	if cL != Hi {
		qB = qy
		ic = cL
		goto f3
	}
	qA = int32(uint32(cL)>>3) + 6
	if uint32(cL^2147483647) < uint32(qA) {
		goto al
	}
	ia = qA + cL
	if 536870911 < uint32(ia) {
		goto al
	}
	ib = Fn2581(m, qy, ia<<2)
	a = m.M
	if ib == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bo+24))) = ia
	*(*int32)(unsafe.Add(a, uint32(bo+12))) = ib
	Hj = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	qB = ib
	ic = Hj
f3:
	*(*int32)(unsafe.Add(a, uint32(qz))) = ic + 1
	*(*int32)(unsafe.Add(a, uint32(qB+ic<<2))) = h9
	goto b
dO:
	pS = 0
	pT = l1 + 140
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	if pS < pU {
		goto f4
	}
	GW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, GW, 16966529)
	a = m.M
	goto a
d2:
	GP = 0
	eE = *(*int32)(unsafe.Add(a, _consts[3]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[33])))
	if eF == GP {
		goto f5
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[33]))) = GQ
	GR = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[34]))) = GR + -1
	Fn2386(m, eF)
	a = m.M
	ad = eF
f6:
	pG = 0
	pH = *(*int32)(unsafe.Add(a, _consts[3]))
	pI = *(*int32)(unsafe.Add(a, uint32(pH+3836)))
	pJ = pI + 4
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	hP = ad + -8
	*(*int32)(unsafe.Add(a, uint32(pK))) = hP
	pL = ad + -4
	GS = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pK | GS&3
	*(*int32)(unsafe.Add(a, uint32(ad+28))) = pG
	*(*int32)(unsafe.Add(a, uint32(ad+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(ad+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = pG
	pM = pH + 3824
	GT = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = GT + 1
	*(*int32)(unsafe.Add(a, uint32(hP))) = pI
	*(*int32)(unsafe.Add(a, uint32(pJ))) = hP
	hQ = ad
f7:
	if hQ == 0 {
		goto a
	}
	pN = 8
	bm = *(*int32)(unsafe.Add(a, uint32(l1+pN)))
	pO = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	pP = bm + pN
	cK = *(*int32)(unsafe.Add(a, uint32(pP)))
	GU = *(*int32)(unsafe.Add(a, uint32(bm+24)))
	if cK != GU {
		pR = pO
		hT = cK
		goto f8
	}
	pQ = int32(uint32(cK)>>3) + 6
	if uint32(cK^2147483647) < uint32(pQ) {
		goto an
	}
	hR = pQ + cK
	if 536870911 < uint32(hR) {
		goto an
	}
	hS = Fn2581(m, pO, hR<<2)
	a = m.M
	if hS == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bm+24))) = hR
	*(*int32)(unsafe.Add(a, uint32(bm+12))) = hS
	GV = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	pR = hS
	hT = GV
f8:
	*(*int32)(unsafe.Add(a, uint32(pP))) = hT + 1
	*(*int32)(unsafe.Add(a, uint32(pR+hT<<2))) = hQ
	goto b
dU:
	o4 = 0
	o5 = l1 + 140
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	if o4 < o6 {
		goto f9
	}
	GA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, GA, 16966529)
	a = m.M
	goto a
dK:
	oQ = 0
	oR = 0
	ev = *(*int32)(unsafe.Add(a, _consts[3]))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[7])))
	if ew == oR {
		goto ga
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[7]))) = Gu
	Gv = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[8]))) = Gv + -1
	Fn2386(m, ew)
	a = m.M
	aE = ew
gb:
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = 0
	oT = *(*int32)(unsafe.Add(a, _consts[3]))
	oU = *(*int32)(unsafe.Add(a, uint32(oT+3836)))
	oV = oU + 4
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	hC = aE + -8
	*(*int32)(unsafe.Add(a, uint32(oW))) = hC
	oX = aE + -4
	Gw = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oW | Gw&3
	*(*int32)(unsafe.Add(a, uint32(aE+16))) = oQ
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = oQ
	oY = oT + 3824
	Gx = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = Gx + 1
	*(*int32)(unsafe.Add(a, uint32(hC))) = oU
	*(*int32)(unsafe.Add(a, uint32(oV))) = hC
	hD = aE
gc:
	if hD == 0 {
		goto a
	}
	oZ = 8
	bk = *(*int32)(unsafe.Add(a, uint32(l1+oZ)))
	o0 = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	o1 = bk + oZ
	cG = *(*int32)(unsafe.Add(a, uint32(o1)))
	Gy = *(*int32)(unsafe.Add(a, uint32(bk+24)))
	if cG != Gy {
		o3 = o0
		hG = cG
		goto gd
	}
	o2 = int32(uint32(cG)>>3) + 6
	if uint32(cG^2147483647) < uint32(o2) {
		goto ap
	}
	hE = o2 + cG
	if 536870911 < uint32(hE) {
		goto ap
	}
	hF = Fn2581(m, o0, hE<<2)
	a = m.M
	if hF == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bk+24))) = hE
	*(*int32)(unsafe.Add(a, uint32(bk+12))) = hF
	Gz = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	o3 = hF
	hG = Gz
gd:
	*(*int32)(unsafe.Add(a, uint32(o1))) = hG + 1
	*(*int32)(unsafe.Add(a, uint32(o3+hG<<2))) = hD
	goto b
d0:
	oJ = 0
	oK = l1 + 140
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	if oJ < oL {
		goto ge
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Gp, 16966529)
	a = m.M
	goto a
ea:
	Go = Fn6303(m, l0, l1, 3)
	a = m.M
	if 0 <= Go {
		goto b
	}
	goto a
d9:
	Gn = Fn6303(m, l0, l1, 2)
	a = m.M
	if 0 <= Gn {
		goto b
	}
	goto a
d8:
	Gm = Fn6303(m, l0, l1, 1)
	a = m.M
	if 0 <= Gm {
		goto b
	}
	goto a
do:
	oI = 0
	Gl = Fn6303(m, l0, l1, oI)
	a = m.M
	if oI <= Gl {
		goto b
	}
	goto a
eg:
	Gk = Fn6302(m, l0, l1, 8)
	a = m.M
	if 0 <= Gk {
		goto b
	}
	goto a
dJ:
	Gj = Fn6302(m, l0, l1, 4)
	a = m.M
	if 0 <= Gj {
		goto b
	}
	goto a
ef:
	Gi = Fn6302(m, l0, l1, 1)
	a = m.M
	if 0 <= Gi {
		goto b
	}
	goto a
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	oq = b + 140
	or = l1 + 88
	F1 = *(*int32)(unsafe.Add(a, uint32(or)))
	cB = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	os = l1 + 100
	hx = F1
gf:
	if hx <= cB {
		goto bp
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	cC = cB
gg:
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(ot+cC))))
	if F2 != 10 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cC + 1
	F3 = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	ou = cC - cB
	cD = Fn2581(m, F3, ou+2)
	a = m.M
	if cD != 0 {
		goto gi
	}
	F4 = Fn4493(m)
	a = m.M
	ab = -1
B:
	if ab < 0 {
		goto a
	}
	if ab != 0 {
		goto gj
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Gc, 16927231)
	a = m.M
	goto a
dF:
	nP = b + 140
	nQ = l1 + 88
	Ft = *(*int32)(unsafe.Add(a, uint32(nQ)))
	cw = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	nR = l1 + 100
	ho = Ft
gk:
	if ho <= cw {
		goto bq
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	cx = cw
gl:
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(nS+cx))))
	if Fu != 10 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cx + 1
	Fv = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	nT = cx - cw
	cy = Fn2581(m, Fv, nT+2)
	a = m.M
	if cy != 0 {
		goto gn
	}
	Fw = Fn4493(m)
	a = m.M
	K = -1
C:
	if K < 0 {
		goto a
	}
	if uint32(K) < 3 {
		goto br
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	FE = int32(*(*uint8)(unsafe.Add(a, uint32(hp+K+-2))))
	if n0 != FE {
		goto br
	}
	switch n0 + -34 {
	case 0, 5:
		goto gp
	default:
	}
br:
	FF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, FF, 16925417)
	a = m.M
	goto a
dG:
	Fs = Fn6301(m, l0, l1, 4)
	a = m.M
	if 0 <= Fs {
		goto b
	}
	goto a
dH:
	Fr = Fn6301(m, l0, l1, 1)
	a = m.M
	if 0 <= Fr {
		goto b
	}
	goto a
er:
	nG = 8
	ek = *(*int32)(unsafe.Add(a, uint32(l1+nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(ek+nG)))
	Fk = *(*int32)(unsafe.Add(a, uint32(ek+20)))
	if Fk < nH {
		goto gq
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fm = *(*int32)(unsafe.Add(a, uint32(ek+16)))
	if Fm != 0 {
		goto gr
	}
	nI = 16782541
gs:
	Fn4467(m, Fl, nI)
	a = m.M
	goto a
eq:
	nw = *(*int32)(unsafe.Add(a, uint32(l1+124)))
	if nw != 0 {
		goto gt
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Fe, 16865141)
	a = m.M
	goto a
ep:
	EL = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	nb = l1 + 92
	hc = *(*int32)(unsafe.Add(a, uint32(nb)))
	if EL-hc < 8 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(nb))) = hc + 8
	EM = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	Y = EM + hc
gv:
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(Y+4))))
	if EV != 0 {
		goto R
	}
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(Y+5))))
	if EW != 0 {
		goto R
	}
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(Y+6))))
	if EX != 0 {
		goto R
	}
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(Y+7))))
	if EY != 0 {
		goto R
	}
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+3))))
	he = EZ << 24
	if -1 < he {
		goto gw
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2147483647
	E0 = *(*int32)(unsafe.Add(a, _consts[2]))
	E1 = Fn4454(m, E0, 16817113, b+48)
	a = m.M
	goto a
eh:
	EK = Fn6299(m, l0, l1, 8)
	a = m.M
	if 0 <= EK {
		goto b
	}
	goto a
ds:
	EJ = Fn6299(m, l0, l1, 4)
	a = m.M
	if 0 <= EJ {
		goto b
	}
	goto a
dt:
	EI = Fn6299(m, l0, l1, 1)
	a = m.M
	if 0 <= EI {
		goto b
	}
	goto a
dv:
	Eo = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	mX = l1 + 92
	g5 = *(*int32)(unsafe.Add(a, uint32(mX)))
	if Eo-g5 < 8 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(mX))) = g5 + 8
	Ep = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	m1 = Ep + g5
gy:
	aq = *(*int64)(unsafe.Add(a, uint32(m1)))
	BT = 56
	BU = 65280
	BV = 40
	BW = 16711680
	BX = 24
	BY = 4278190080
	BZ = 8
	B0 = base.F64_reinterpret_i64(aq<<(uint(BT)%64) | aq&BU<<(uint(BV)%64) | (aq&BW<<(uint(BX)%64) | aq&BY<<(uint(BZ)%64)) | (int64(uint64(aq)>>(uint(BZ)%64))&BY | int64(uint64(aq)>>(uint(BX)%64))&BW | (int64(uint64(aq)>>(uint(BV)%64))&BU | int64(uint64(aq)>>(uint(BT)%64)))))
	if base.F64_ne(B0, float64(-1)) != 0 {
		goto gz
	}
	m2 = 0
	Ey = *(*int32)(unsafe.Add(a, _consts[10]))
	m3 = *(*int32)(unsafe.Add(a, uint32(Ey+88)))
	if m3 == m2 {
		m4 = m2
		goto gA
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(m3+4)))
	m4 = Ez
gA:
	if m4 != 0 {
		goto a
	}
gz:
	EA = 0
	eg = *(*int32)(unsafe.Add(a, _consts[3]))
	g7 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[35])))
	if g7 == EA {
		goto gB
	}
	EB = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[35]))) = EB
	EC = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[36]))) = EC + -1
	cq = g7
bs:
	Fn2386(m, cq)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(cq+8))) = B0
	g8 = cq
gC:
	if g8 == 0 {
		goto a
	}
	m6 = 8
	bd = *(*int32)(unsafe.Add(a, uint32(l1+m6)))
	m7 = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	m8 = bd + m6
	cr = *(*int32)(unsafe.Add(a, uint32(m8)))
	EE = *(*int32)(unsafe.Add(a, uint32(bd+24)))
	if cr != EE {
		na = m7
		hb = cr
		goto gD
	}
	m9 = int32(uint32(cr)>>3) + 6
	if uint32(cr^2147483647) < uint32(m9) {
		goto aw
	}
	g9 = m9 + cr
	if 536870911 < uint32(g9) {
		goto aw
	}
	ha = Fn2581(m, m7, g9<<2)
	a = m.M
	if ha == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bd+24))) = g9
	*(*int32)(unsafe.Add(a, uint32(bd+12))) = ha
	EF = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	na = ha
	hb = EF
gD:
	*(*int32)(unsafe.Add(a, uint32(m8))) = hb + 1
	*(*int32)(unsafe.Add(a, uint32(na+hb<<2))) = g8
	goto b
du:
	mA = b + 156
	mB = l1 + 88
	DP = *(*int32)(unsafe.Add(a, uint32(mB)))
	cj = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	mC = l1 + 100
	gX = DP
gE:
	if gX <= cj {
		goto bt
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	ck = cj
gF:
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(mD+ck))))
	if DQ != 10 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = ck + 1
	DR = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	mE = ck - cj
	cl = Fn2581(m, DR, mE+2)
	a = m.M
	if cl != 0 {
		goto gH
	}
	DS = Fn4493(m)
	a = m.M
	az = -1
D:
	if az < 0 {
		goto a
	}
	if 1 < uint32(az) {
		goto gI
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, D0, 16927231)
	a = m.M
	goto a
ee:
	DO = Fn6298(m, l0, l1, 4)
	a = m.M
	if 0 <= DO {
		goto b
	}
	goto a
ed:
	DN = Fn6298(m, l0, l1, 1)
	a = m.M
	if 0 <= DN {
		goto b
	}
	goto a
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	mg = b + 140
	mh = l1 + 88
	Dv = *(*int32)(unsafe.Add(a, uint32(mh)))
	ce = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	mi = l1 + 100
	gT = Dv
gJ:
	if gT <= ce {
		goto bu
	}
	mj = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	cf = ce
gK:
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(mj+cf))))
	if Dw != 10 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cf + 1
	Dx = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	mk = cf - ce
	cg = Fn2581(m, Dx, mk+2)
	a = m.M
	if cg != 0 {
		goto gM
	}
	Dy = Fn4493(m)
	a = m.M
	X = -1
E:
	if X < 0 {
		goto a
	}
	if 1 < uint32(X) {
		goto gN
	}
	DG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, DG, 16927231)
	a = m.M
	goto a
dw:
	lS = b + 156
	lT = l1 + 88
	C5 = *(*int32)(unsafe.Add(a, uint32(lT)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	lU = l1 + 100
	gN = C5
gO:
	if gN <= b9 {
		goto bv
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	ca = b9
gP:
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(lV+ca))))
	if C6 != 10 {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = ca + 1
	C7 = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	lW = ca - b9
	cb = Fn2581(m, C7, lW+2)
	a = m.M
	if cb != 0 {
		goto gR
	}
	C8 = Fn4493(m)
	a = m.M
	W = -1
F:
	if W < 0 {
		goto a
	}
	if 1 < uint32(W) {
		goto gS
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Dg, 16927231)
	a = m.M
	goto a
dA:
	CQ = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	lH = l1 + 92
	gI = *(*int32)(unsafe.Add(a, uint32(lH)))
	if CQ-gI < 2 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(lH))) = gI + 2
	CR = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	lL = CR + gI
gU:
	C0 = int32(*(*uint16)(unsafe.Add(a, uint32(lL))))
	lM = Fn1784(m, C0)
	a = m.M
	if lM == 0 {
		goto a
	}
	lN = 8
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	lP = a8 + lN
	b8 = *(*int32)(unsafe.Add(a, uint32(lP)))
	C1 = *(*int32)(unsafe.Add(a, uint32(a8+24)))
	if b8 != C1 {
		lR = lO
		gM = b8
		goto gV
	}
	lQ = int32(uint32(b8)>>3) + 6
	if uint32(b8^2147483647) < uint32(lQ) {
		goto ax
	}
	gK = lQ + b8
	if 536870911 < uint32(gK) {
		goto ax
	}
	gL = Fn2581(m, lO, gK<<2)
	a = m.M
	if gL == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a8+24))) = gK
	*(*int32)(unsafe.Add(a, uint32(a8+12))) = gL
	C2 = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	lR = gL
	gM = C2
gV:
	*(*int32)(unsafe.Add(a, uint32(lP))) = gM + 1
	*(*int32)(unsafe.Add(a, uint32(lR+gM<<2))) = lM
	goto b
dy:
	CB = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	lw = l1 + 92
	gD = *(*int32)(unsafe.Add(a, uint32(lw)))
	if CB-gD < 1 {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(lw))) = gD + 1
	CC = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	lA = CC + gD
gX:
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	lB = Fn1784(m, CL)
	a = m.M
	if lB == 0 {
		goto a
	}
	lC = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+lC)))
	lD = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	lE = a7 + lC
	b6 = *(*int32)(unsafe.Add(a, uint32(lE)))
	CM = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	if b6 != CM {
		lG = lD
		gH = b6
		goto gY
	}
	lF = int32(uint32(b6)>>3) + 6
	if uint32(b6^2147483647) < uint32(lF) {
		goto ay
	}
	gF = lF + b6
	if 536870911 < uint32(gF) {
		goto ay
	}
	gG = Fn2581(m, lD, gF<<2)
	a = m.M
	if gG == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a7+24))) = gF
	*(*int32)(unsafe.Add(a, uint32(a7+12))) = gG
	CN = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	lG = gG
	gH = CN
gY:
	*(*int32)(unsafe.Add(a, uint32(lE))) = gH + 1
	*(*int32)(unsafe.Add(a, uint32(lG+gH<<2))) = lB
	goto b
dx:
	Cm = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	ll = l1 + 92
	gy = *(*int32)(unsafe.Add(a, uint32(ll)))
	if Cm-gy < 4 {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(ll))) = gy + 4
	Cn = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	lp = Cn + gy
g0:
	Cw = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = Fn1784(m, Cw)
	a = m.M
	if lq == 0 {
		goto a
	}
	lr = 8
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	lt = a6 + lr
	b4 = *(*int32)(unsafe.Add(a, uint32(lt)))
	Cx = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	if b4 != Cx {
		lv = ls
		gC = b4
		goto g1
	}
	lu = int32(uint32(b4)>>3) + 6
	if uint32(b4^2147483647) < uint32(lu) {
		goto az
	}
	gA = lu + b4
	if 536870911 < uint32(gA) {
		goto az
	}
	gB = Fn2581(m, ls, gA<<2)
	a = m.M
	if gB == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a6+24))) = gA
	*(*int32)(unsafe.Add(a, uint32(a6+12))) = gB
	Cy = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	lv = gB
	gC = Cy
g1:
	*(*int32)(unsafe.Add(a, uint32(lt))) = gC + 1
	*(*int32)(unsafe.Add(a, uint32(lv+gC<<2))) = lq
	goto b
dB:
	lf = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < lf {
		goto g2
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = lf + 1
g2:
	lg = 8
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+lg)))
	lh = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	li = a5 + lg
	b2 = *(*int32)(unsafe.Add(a, uint32(li)))
	Ck = *(*int32)(unsafe.Add(a, uint32(a5+24)))
	if b2 != Ck {
		lk = lh
		gx = b2
		goto g3
	}
	lj = int32(uint32(b2)>>3) + 6
	if uint32(b2^2147483647) < uint32(lj) {
		goto ar
	}
	gv = lj + b2
	if 536870911 < uint32(gv) {
		goto ar
	}
	gw = Fn2581(m, lh, gv<<2)
	a = m.M
	if gw == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a5+24))) = gv
	*(*int32)(unsafe.Add(a, uint32(a5+12))) = gw
	Cl = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	lk = gw
	gx = Cl
g3:
	*(*int32)(unsafe.Add(a, uint32(li))) = gx + 1
	*(*int32)(unsafe.Add(a, uint32(lk+gx<<2))) = 19619644
	goto b
g4:
	Cd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	lc = 0
	Ce = *(*int32)(unsafe.Add(a, _consts[10]))
	ld = *(*int32)(unsafe.Add(a, uint32(Ce+88)))
	if ld == lc {
		le = lc
		goto g5
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(ld+4)))
	le = Cf
g5:
	Cg = Fn4470(m, le, Cd)
	a = m.M
	if Cg == 0 {
		goto g
	}
	Ch = 0
	Ci = *(*int32)(unsafe.Add(a, _consts[38]))
	Cj = Fn4454(m, Ci, 16784261, Ch)
	a = m.M
	goto g
dl:
	gu = b + 136
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if b1 <= 2147483646 {
		goto g6
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, B5, 17013340)
	a = m.M
	as = -1
h:
	if as < 0 {
		goto g4
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	lb = Cc
	goto dm
g6:
	k8 = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if k8 < 0 {
		goto bw
	}
	if k8 <= b1 {
		goto g7
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, B6, 16897631)
	a = m.M
	as = -1
	goto h
bw:
	B8 = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if B8 != 0 {
		goto g8
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, B9, 16927231)
	a = m.M
	as = -1
	goto h
g7:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	k9 = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = k9
	if k9-b1 < ar {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b1 + ar
	B7 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = B7 + b1
	as = ar
	goto h
g8:
	la = Fn6311(m, l0, l1, ar)
	a = m.M
	if !(0 <= la) {
		as = -1
		goto h
	}
	if !(uint32(ar) <= uint32(la)) {
		Ca = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, Ca, 16927231)
		a = m.M
		as = -1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = ar
	Cb = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = Cb
	as = ar
	goto h
gZ:
	gz = b + 140
	at = 4
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if b3 <= 2147483643 {
		goto g9
	}
	Co = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Co, 17013340)
	a = m.M
	au = -1
i:
	if au < 0 {
		goto a
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	lp = Cv
	goto g0
g9:
	lm = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if lm < 0 {
		goto bx
	}
	if lm <= b3 {
		goto ha
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Cp, 16897631)
	a = m.M
	au = -1
	goto i
bx:
	Cr = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Cr != 0 {
		goto hb
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Cs, 16927231)
	a = m.M
	au = -1
	goto i
ha:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	ln = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = ln
	if ln-b3 < at {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b3 + at
	Cq = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = Cq + b3
	au = at
	goto i
hb:
	lo = Fn6311(m, l0, l1, at)
	a = m.M
	if !(0 <= lo) {
		au = -1
		goto i
	}
	if !(uint32(at) <= uint32(lo)) {
		Ct = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, Ct, 16927231)
		a = m.M
		au = -1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = at
	Cu = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = Cu
	au = at
	goto i
az:
	Cz = *(*int32)(unsafe.Add(a, _consts[10]))
	CA = Fn1228(m, Cz)
	a = m.M
	goto a
gW:
	gE = b + 140
	av = 1
	*(*int32)(unsafe.Add(a, uint32(gE))) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if b5 <= 2147483646 {
		goto hc
	}
	CD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, CD, 17013340)
	a = m.M
	aw = -1
j:
	if aw < 0 {
		goto a
	}
	CK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	lA = CK
	goto gX
hc:
	lx = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if lx < 0 {
		goto by
	}
	if lx <= b5 {
		goto hd
	}
	CE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, CE, 16897631)
	a = m.M
	aw = -1
	goto j
by:
	CG = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if CG != 0 {
		goto he
	}
	CH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, CH, 16927231)
	a = m.M
	aw = -1
	goto j
hd:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	ly = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = ly
	if ly-b5 < av {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b5 + av
	CF = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = CF + b5
	aw = av
	goto j
he:
	lz = Fn6311(m, l0, l1, av)
	a = m.M
	if !(0 <= lz) {
		aw = -1
		goto j
	}
	if !(uint32(av) <= uint32(lz)) {
		CI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, CI, 16927231)
		a = m.M
		aw = -1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = av
	CJ = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = CJ
	aw = av
	goto j
ay:
	CO = *(*int32)(unsafe.Add(a, _consts[10]))
	CP = Fn1228(m, CO)
	a = m.M
	goto a
gT:
	gJ = b + 140
	ax = 2
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if b7 <= 2147483645 {
		goto hf
	}
	CS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, CS, 17013340)
	a = m.M
	ay = -1
k:
	if ay < 0 {
		goto a
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	lL = CZ
	goto gU
hf:
	lI = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if lI < 0 {
		goto bz
	}
	if lI <= b7 {
		goto hg
	}
	CT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, CT, 16897631)
	a = m.M
	ay = -1
	goto k
bz:
	CV = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if CV != 0 {
		goto hh
	}
	CW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, CW, 16927231)
	a = m.M
	ay = -1
	goto k
hg:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	lJ = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = lJ
	if lJ-b7 < ax {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b7 + ax
	CU = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = CU + b7
	ay = ax
	goto k
hh:
	lK = Fn6311(m, l0, l1, ax)
	a = m.M
	if !(0 <= lK) {
		ay = -1
		goto k
	}
	if !(uint32(ax) <= uint32(lK)) {
		CX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, CX, 16927231)
		a = m.M
		ay = -1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = ax
	CY = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = CY
	ay = ax
	goto k
ax:
	C3 = *(*int32)(unsafe.Add(a, _consts[10]))
	C4 = Fn1228(m, C3)
	a = m.M
	goto a
hi:
	Db = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Db != 0 {
		goto hj
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Dc, 16927231)
	a = m.M
	W = -1
	goto F
bv:
	lY = *(*int32)(unsafe.Add(a, uint32(lU)))
	if lY < 0 {
		goto hi
	}
	if lY <= b9 {
		goto hk
	}
	Da = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Da, 16897631)
	a = m.M
	W = -1
	goto F
gQ:
	lX = ca + 1
	if lX != gN {
		ca = lX
		goto gP
	}
	goto bv
gR:
	eb = lW + 1
	if eb == 0 {
		goto hl
	}
	base.MemoryCopy(m, cb, lV+b9, eb)
hl:
	C9 = 0
	*(*uint8)(unsafe.Add(a, uint32(cb+eb))) = uint8(C9)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = cb
	*(*int32)(unsafe.Add(a, uint32(lS))) = cb
	W = eb
	goto F
hk:
	*(*int32)(unsafe.Add(a, uint32(lU))) = -1
	lZ = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lZ
	gN = lZ
	goto gO
hj:
	l2 = -1
	cc = Fn6311(m, l0, l1, l2)
	a = m.M
	if cc < 0 {
		l4 = l2
		goto bA
	}
	if cc == 0 {
		goto hm
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cc+-1))))
	if Dd == 10 {
		goto hn
	}
hm:
	De = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, De, 16927231)
	a = m.M
	W = -1
	goto F
bA:
	W = l4
	goto F
hn:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cc
	Df = Fn6314(m, l1, l3, cc, lS)
	a = m.M
	l4 = Df
	goto bA
gS:
	l5 = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = l5
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l6 = b + 140
	Dh = m.G0
	v = Dh - 128
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = -1
	Fn9520(m, v, 0)
	a = m.M
	Ry = Fn9522(m, v, 10, 1, 2147483648)
	a = m.M
	if l6 == l5 {
		goto ho
	}
	Di = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Dj = *(*int32)(unsafe.Add(a, uint32(v)+40))
	Dk = *(*int32)(unsafe.Add(a, uint32(v)+104))
	*(*int32)(unsafe.Add(a, uint32(l6))) = a9 + (Di - Dj) + Dk
ho:
	m.G0 = v + 128
	l7 = base.I32_wrap_i64(Ry)
	Dl = *(*int32)(unsafe.Add(a, _consts[39]))
	if Dl != 0 {
		goto hp
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(Dm))))
	switch Dn {
	case 0, 10:
		goto hq
	default:
	}
hp:
	l8 = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = l8
	l9 = Fn1831(m, a9, l8, 10)
	a = m.M
	if l9 != 0 {
		gP = l9
		goto aA
	}
	Do = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, Do, 16787920)
	a = m.M
	goto a
aA:
	mb = 8
	ba = *(*int32)(unsafe.Add(a, uint32(l1+mb)))
	mc = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	md = ba + mb
	cd = *(*int32)(unsafe.Add(a, uint32(md)))
	Dr = *(*int32)(unsafe.Add(a, uint32(ba+24)))
	if cd != Dr {
		mf = mc
		gS = cd
		goto hr
	}
	me = int32(uint32(cd)>>3) + 6
	if uint32(cd^2147483647) < uint32(me) {
		goto aB
	}
	gQ = me + cd
	if 536870911 < uint32(gQ) {
		goto aB
	}
	gR = Fn2581(m, mc, gQ<<2)
	a = m.M
	if gR == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ba+24))) = gQ
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = gR
	Ds = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	mf = gR
	gS = Ds
hr:
	*(*int32)(unsafe.Add(a, uint32(md))) = gS + 1
	*(*int32)(unsafe.Add(a, uint32(mf+gS<<2))) = gP
	goto b
hq:
	if W != 3 {
		goto aC
	}
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if Dp != 48 {
		goto aC
	}
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(a9+1))))
	if Dq&254 != 48 {
		goto aC
	}
	if l7 != 0 {
		goto hs
	}
	gO = 19571624
ht:
	if gO != 0 {
		gP = gO
		goto aA
	}
	goto a
aC:
	ma = Fn1784(m, l7)
	a = m.M
	if ma == 0 {
		goto a
	}
	gP = ma
	goto aA
hs:
	gO = 19571608
	goto ht
aB:
	Dt = *(*int32)(unsafe.Add(a, _consts[10]))
	Du = Fn1228(m, Dt)
	a = m.M
	goto a
hu:
	DB = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if DB != 0 {
		goto hv
	}
	DC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, DC, 16927231)
	a = m.M
	X = -1
	goto E
bu:
	mm = *(*int32)(unsafe.Add(a, uint32(mi)))
	if mm < 0 {
		goto hu
	}
	if mm <= ce {
		goto hw
	}
	DA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, DA, 16897631)
	a = m.M
	X = -1
	goto E
gL:
	ml = cf + 1
	if ml != gT {
		cf = ml
		goto gK
	}
	goto bu
gM:
	ec = mk + 1
	if ec == 0 {
		goto hx
	}
	base.MemoryCopy(m, cg, mj+ce, ec)
hx:
	Dz = 0
	*(*uint8)(unsafe.Add(a, uint32(cg+ec))) = uint8(Dz)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = cg
	*(*int32)(unsafe.Add(a, uint32(mg))) = cg
	X = ec
	goto E
hw:
	*(*int32)(unsafe.Add(a, uint32(mi))) = -1
	mn = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mn
	gT = mn
	goto gJ
hv:
	mo = -1
	ch = Fn6311(m, l0, l1, mo)
	a = m.M
	if ch < 0 {
		mq = mo
		goto bB
	}
	if ch == 0 {
		goto hy
	}
	mp = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	DD = int32(*(*uint8)(unsafe.Add(a, uint32(mp+ch+-1))))
	if DD == 10 {
		goto hz
	}
hy:
	DE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, DE, 16927231)
	a = m.M
	X = -1
	goto E
bB:
	X = mq
	goto E
hz:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = ch
	DF = Fn6314(m, l1, mp, ch, mg)
	a = m.M
	mq = DF
	goto bB
gN:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ms = mr + X + -2
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	if DH != 76 {
		goto hA
	}
	DI = 0
	*(*uint8)(unsafe.Add(a, uint32(ms))) = uint8(DI)
hA:
	mt = 0
	mu = Fn1831(m, mr, mt, 10)
	a = m.M
	if mu == mt {
		goto a
	}
	mv = 8
	bb = *(*int32)(unsafe.Add(a, uint32(l1+mv)))
	mw = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	mx = bb + mv
	ci = *(*int32)(unsafe.Add(a, uint32(mx)))
	DJ = *(*int32)(unsafe.Add(a, uint32(bb+24)))
	if ci != DJ {
		mz = mw
		gW = ci
		goto hB
	}
	my = int32(uint32(ci)>>3) + 6
	if uint32(ci^2147483647) < uint32(my) {
		goto aD
	}
	gU = my + ci
	if 536870911 < uint32(gU) {
		goto aD
	}
	gV = Fn2581(m, mw, gU<<2)
	a = m.M
	if gV == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bb+24))) = gU
	*(*int32)(unsafe.Add(a, uint32(bb+12))) = gV
	DK = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	mz = gV
	gW = DK
hB:
	*(*int32)(unsafe.Add(a, uint32(mx))) = gW + 1
	*(*int32)(unsafe.Add(a, uint32(mz+gW<<2))) = mu
	goto b
aD:
	DL = *(*int32)(unsafe.Add(a, _consts[10]))
	DM = Fn1228(m, DL)
	a = m.M
	goto a
hC:
	DV = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if DV != 0 {
		goto hD
	}
	DW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, DW, 16927231)
	a = m.M
	az = -1
	goto D
bt:
	mG = *(*int32)(unsafe.Add(a, uint32(mC)))
	if mG < 0 {
		goto hC
	}
	if mG <= cj {
		goto hE
	}
	DU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, DU, 16897631)
	a = m.M
	az = -1
	goto D
gG:
	mF = ck + 1
	if mF != gX {
		ck = mF
		goto gF
	}
	goto bt
gH:
	ed = mE + 1
	if ed == 0 {
		goto hF
	}
	base.MemoryCopy(m, cl, mD+cj, ed)
hF:
	DT = 0
	*(*uint8)(unsafe.Add(a, uint32(cl+ed))) = uint8(DT)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = cl
	*(*int32)(unsafe.Add(a, uint32(mA))) = cl
	az = ed
	goto D
hE:
	*(*int32)(unsafe.Add(a, uint32(mC))) = -1
	mH = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mH
	gX = mH
	goto gE
hD:
	mI = -1
	cm = Fn6311(m, l0, l1, mI)
	a = m.M
	if cm < 0 {
		mK = mI
		goto bC
	}
	if cm == 0 {
		goto hG
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(mJ+cm+-1))))
	if DX == 10 {
		goto hH
	}
hG:
	DY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, DY, 16927231)
	a = m.M
	az = -1
	goto D
bC:
	az = mK
	goto D
hH:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cm
	DZ = Fn6314(m, l1, mJ, cm, mA)
	a = m.M
	mK = DZ
	goto bC
gI:
	mL = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = mL
	J = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gY = b + 140
	mM = *(*int32)(unsafe.Add(a, _consts[2]))
	D1 = m.G0
	f = D1 - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, _consts[39])) = mL
	Rz = Fn5800(m, J, f+44)
	a = m.M
	D2 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if D2 != J {
		d6 = Rz
		goto hI
	}
	RA = Fn5792(m, J, f+44)
	a = m.M
	d6 = RA
hI:
	mN = *(*int32)(unsafe.Add(a, _consts[39]))
	if mN != 48 {
		goto hJ
	}
	D3 = Fn4493(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = J
bD:
	d7 = float64(-1)
aE:
	if gY == 0 {
		gp = d7
		goto bE
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(gY))) = Ea
	gp = d7
bE:
	m.G0 = f + 48
	if base.F64_ne(gp, float64(-1)) != 0 {
		goto hK
	}
	mO = 0
	Eb = *(*int32)(unsafe.Add(a, _consts[10]))
	mP = *(*int32)(unsafe.Add(a, uint32(Eb+88)))
	if mP == mO {
		mQ = mO
		goto hL
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(mP+4)))
	mQ = Ec
hL:
	if mQ != 0 {
		goto a
	}
hK:
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(Ed))))
	switch Ee {
	case 0, 10:
		goto hM
	default:
	}
	Ef = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, Ef, 16799576)
	a = m.M
	goto a
hJ:
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if gY != 0 {
		goto bF
	}
	if gZ == J {
		goto hN
	}
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	if D4 == 0 {
		goto bF
	}
hN:
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	D5 = *(*int32)(unsafe.Add(a, _consts[32]))
	D6 = Fn4454(m, D5, 17025171, f)
	a = m.M
	gp = float64(-1)
	goto bE
bF:
	if gZ == J {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
		D7 = *(*int32)(unsafe.Add(a, _consts[32]))
		D8 = Fn4454(m, D7, 17025171, f+16)
		a = m.M
		goto bD
	}
	if mN != 68 {
		d7 = d6
		goto aE
	}
	if mM == 0 {
		d7 = d6
		goto aE
	}
	if base.F64_ge(base.F64_abs(d6), float64(1)) == 0 {
		d7 = d6
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	D9 = Fn4454(m, mM, 17025125, f+32)
	a = m.M
	goto bD
hM:
	Eg = 0
	ee = *(*int32)(unsafe.Add(a, _consts[3]))
	g0 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[35])))
	if g0 == Eg {
		goto hO
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[35]))) = Eh
	Ei = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[36]))) = Ei + -1
	cn = g0
bG:
	Fn2386(m, cn)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(cn+8))) = gp
	g1 = cn
hP:
	if g1 == 0 {
		goto a
	}
	mS = 8
	bc = *(*int32)(unsafe.Add(a, uint32(l1+mS)))
	mT = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	mU = bc + mS
	co = *(*int32)(unsafe.Add(a, uint32(mU)))
	Ek = *(*int32)(unsafe.Add(a, uint32(bc+24)))
	if co != Ek {
		mW = mT
		g4 = co
		goto hQ
	}
	mV = int32(uint32(co)>>3) + 6
	if uint32(co^2147483647) < uint32(mV) {
		goto aF
	}
	g2 = mV + co
	if 536870911 < uint32(g2) {
		goto aF
	}
	g3 = Fn2581(m, mT, g2<<2)
	a = m.M
	if g3 == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bc+24))) = g2
	*(*int32)(unsafe.Add(a, uint32(bc+12))) = g3
	El = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	mW = g3
	g4 = El
hQ:
	*(*int32)(unsafe.Add(a, uint32(mU))) = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(mW+g4<<2))) = g1
	goto b
hO:
	ef = Fn2589(m, 16)
	a = m.M
	if ef == 0 {
		Ej = Fn4493(m)
		a = m.M
		g1 = Ej
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(ef+4))) = 19603868
	mR = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < mR {
		cn = ef
		goto bG
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = mR + 1
	cn = ef
	goto bG
aF:
	Em = *(*int32)(unsafe.Add(a, _consts[10]))
	En = Fn1228(m, Em)
	a = m.M
	goto a
gx:
	g6 = b + 140
	aA = 8
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if cp <= 2147483639 {
		goto hR
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Eq, 17013340)
	a = m.M
	aB = -1
l:
	if aB < 0 {
		goto a
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m1 = Ex
	goto gy
hR:
	mY = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if mY < 0 {
		goto bH
	}
	if mY <= cp {
		goto hS
	}
	Er = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Er, 16897631)
	a = m.M
	aB = -1
	goto l
bH:
	Et = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Et != 0 {
		goto hT
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Eu, 16927231)
	a = m.M
	aB = -1
	goto l
hS:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	mZ = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = mZ
	if mZ-cp < aA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cp + aA
	Es = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = Es + cp
	aB = aA
	goto l
hT:
	m0 = Fn6311(m, l0, l1, aA)
	a = m.M
	if !(0 <= m0) {
		aB = -1
		goto l
	}
	if !(uint32(aA) <= uint32(m0)) {
		Ev = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, Ev, 16927231)
		a = m.M
		aB = -1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aA
	Ew = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = Ew
	aB = aA
	goto l
gB:
	eh = Fn2589(m, 16)
	a = m.M
	if eh == 0 {
		ED = Fn4493(m)
		a = m.M
		g8 = ED
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(eh+4))) = 19603868
	m5 = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < m5 {
		cq = eh
		goto bs
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = m5 + 1
	cq = eh
	goto bs
aw:
	EG = *(*int32)(unsafe.Add(a, _consts[10]))
	EH = Fn1228(m, EG)
	a = m.M
	goto a
gu:
	hd = b + 140
	aC = 8
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if cs <= 2147483639 {
		goto hU
	}
	EN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, EN, 17013340)
	a = m.M
	aD = -1
m:
	if aD < 0 {
		goto a
	}
	EU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Y = EU
	goto gv
hU:
	nc = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if nc < 0 {
		goto bI
	}
	if nc <= cs {
		goto hV
	}
	EO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, EO, 16897631)
	a = m.M
	aD = -1
	goto m
bI:
	EQ = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if EQ != 0 {
		goto hW
	}
	ER = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, ER, 16927231)
	a = m.M
	aD = -1
	goto m
hV:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	nd = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = nd
	if nd-cs < aC {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cs + aC
	EP = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = EP + cs
	aD = aC
	goto m
hW:
	ne = Fn6311(m, l0, l1, aC)
	a = m.M
	if !(0 <= ne) {
		aD = -1
		goto m
	}
	if !(uint32(aC) <= uint32(ne)) {
		ES = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, ES, 16927231)
		a = m.M
		aD = -1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aC
	ET = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = ET
	aD = aC
	goto m
gw:
	E2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+2))))
	ei = E2 | E3<<16 | he | he>>31
	nf = 1048576
	if uint32(ei) < uint32(nf) {
		goto hX
	}
	ct = nf
hY:
	if -1 < ct {
		goto hZ
	}
	E4 = 0
	E5 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, E5, 16883941)
	a = m.M
	j = E4
G:
	if j == 0 {
		goto a
	}
	hf = ct
	hh = 0
	Z = hf
	hg = hh
h0:
	E7 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	E8 = Fn6300(m, l0, l1, E7+hg, Z-hg)
	a = m.M
	if -1 < E8 {
		goto h1
	}
	nm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < nm {
		goto a
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = nn
	if nn != 0 {
		goto a
	}
	Fn2323(m, j)
	a = m.M
	goto a
hX:
	ct = ei
	goto hY
hZ:
	p = Fn2328(m, 19573120)
	a = m.M
	if p == 0 {
		j = 0
		goto G
	}
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(p+24))) = ng
	ej = Fn770(m, ng, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+28))) = ej
	if ej != 0 {
		goto h2
	}
	nh = *(*int32)(unsafe.Add(a, uint32(p)))
	if nh <= 1073741823 {
		goto h3
	}
	j = 0
	goto G
h2:
	nj = 16
	nk = ej + nj
	*(*int32)(unsafe.Add(a, uint32(p+20))) = nk
	*(*int32)(unsafe.Add(a, uint32(p+nj))) = nk
	nl = 8
	E6 = *(*int32)(unsafe.Add(a, uint32(ej+nl)))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = E6
	*(*int32)(unsafe.Add(a, uint32(p+nl))) = ct
	j = p
	goto G
h3:
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ni
	if ni != 0 {
		j = 0
		goto G
	}
	Fn2323(m, p)
	a = m.M
	j = 0
	goto G
h4:
	nr = 8
	be = *(*int32)(unsafe.Add(a, uint32(l1+nr)))
	ns = *(*int32)(unsafe.Add(a, uint32(be+12)))
	nt = be + nr
	cu = *(*int32)(unsafe.Add(a, uint32(nt)))
	Fa = *(*int32)(unsafe.Add(a, uint32(be+24)))
	if cu != Fa {
		hk = cu
		nv = ns
		goto h5
	}
	nu = int32(uint32(cu)>>3) + 6
	if uint32(cu^2147483647) < uint32(nu) {
		goto aG
	}
	hi = nu + cu
	if 536870911 < uint32(hi) {
		goto aG
	}
	hj = Fn2581(m, ns, hi<<2)
	a = m.M
	if hj == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(be+24))) = hi
	*(*int32)(unsafe.Add(a, uint32(be+12))) = hj
	Fb = *(*int32)(unsafe.Add(a, uint32(be+8)))
	hk = Fb
	nv = hj
h5:
	*(*int32)(unsafe.Add(a, uint32(nt))) = hk + 1
	*(*int32)(unsafe.Add(a, uint32(nv+hk<<2))) = j
	goto b
h1:
	if ei <= Z {
		goto h4
	}
	no = ei - Z
	if Z < no {
		goto h6
	}
	np = no
h7:
	nq = np + Z
	E9 = Fn674(m, j, nq)
	a = m.M
	if 0 <= E9 {
		hf = nq
		hh = Z
		Z = hf
		hg = hh
		goto h0
	}
	goto a
h6:
	np = Z
	goto h7
aG:
	Fc = *(*int32)(unsafe.Add(a, _consts[10]))
	Fd = Fn1228(m, Fc)
	a = m.M
	goto a
gt:
	nx = Fn592(m, nw)
	a = m.M
	if nx != 0 {
		goto h8
	}
	ny = 0
	Ff = *(*int32)(unsafe.Add(a, _consts[10]))
	nz = *(*int32)(unsafe.Add(a, uint32(Ff+88)))
	if nz == ny {
		nA = ny
		goto h9
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(nz+4)))
	nA = Fg
h9:
	if nA != 0 {
		goto a
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Fh, 16809306)
	a = m.M
	goto a
h8:
	nB = 8
	bf = *(*int32)(unsafe.Add(a, uint32(l1+nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	nD = bf + nB
	cv = *(*int32)(unsafe.Add(a, uint32(nD)))
	Fi = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	if cv != Fi {
		nF = nC
		hn = cv
		goto ia
	}
	nE = int32(uint32(cv)>>3) + 6
	if uint32(cv^2147483647) < uint32(nE) {
		goto aq
	}
	hl = nE + cv
	if 536870911 < uint32(hl) {
		goto aq
	}
	hm = Fn2581(m, nC, hl<<2)
	a = m.M
	if hm == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bf+24))) = hl
	*(*int32)(unsafe.Add(a, uint32(bf+12))) = hm
	Fj = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	nF = hm
	hn = Fj
ia:
	*(*int32)(unsafe.Add(a, uint32(nD))) = hn + 1
	*(*int32)(unsafe.Add(a, uint32(nF+hn<<2))) = nx
	goto b
gq:
	Fn = *(*int32)(unsafe.Add(a, uint32(ek+12)))
	nJ = nH + -1
	el = *(*int32)(unsafe.Add(a, uint32(Fn+nJ<<2)))
	bg = Fn2167(m, el, 284)
	a = m.M
	if bg == 0 {
		goto a
	}
	nK = bg + 44
	Fo = *(*int32)(unsafe.Add(a, uint32(nK)))
	if Fo != 0 {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(nK))) = 1
	Fp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp+12)))
	*(*int32)(unsafe.Add(a, uint32(Fq+nJ<<2))) = bg
	nL = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < nL {
		goto b
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = nM
	if nM != 0 {
		goto b
	}
	Fn2323(m, el)
	a = m.M
	goto b
gr:
	nI = 16921148
	goto gs
ib:
	nN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nN {
		goto b
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nO
	if nO != 0 {
		goto b
	}
	Fn2323(m, bg)
	a = m.M
	goto b
ic:
	Fz = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Fz != 0 {
		goto id
	}
	FA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, FA, 16927231)
	a = m.M
	K = -1
	goto C
bq:
	nV = *(*int32)(unsafe.Add(a, uint32(nR)))
	if nV < 0 {
		goto ic
	}
	if nV <= cw {
		goto ie
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Fy, 16897631)
	a = m.M
	K = -1
	goto C
gm:
	nU = cx + 1
	if nU != ho {
		cx = nU
		goto gl
	}
	goto bq
gn:
	em = nT + 1
	if em == 0 {
		goto ig
	}
	base.MemoryCopy(m, cy, nS+cw, em)
ig:
	Fx = 0
	*(*uint8)(unsafe.Add(a, uint32(cy+em))) = uint8(Fx)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = cy
	*(*int32)(unsafe.Add(a, uint32(nP))) = cy
	K = em
	goto C
ie:
	*(*int32)(unsafe.Add(a, uint32(nR))) = -1
	nW = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nW
	ho = nW
	goto gk
id:
	nX = -1
	cz = Fn6311(m, l0, l1, nX)
	a = m.M
	if cz < 0 {
		nZ = nX
		goto bJ
	}
	if cz == 0 {
		goto ih
	}
	nY = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(nY+cz+-1))))
	if FB == 10 {
		goto ii
	}
ih:
	FC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, FC, 16927231)
	a = m.M
	K = -1
	goto C
bJ:
	K = nZ
	goto C
ii:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cz
	FD = Fn6314(m, l1, nY, cz, nP)
	a = m.M
	nZ = FD
	goto bJ
gp:
	n1 = 0
	FG = m.G0
	L = FG - 32
	m.G0 = L
	N = Fn790(m, hp+1, K+-3, n1, L+28, L+24)
	a = m.M
	if N == n1 {
		goto bK
	}
	en = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if en != -1 {
		goto ij
	}
	c = N
c:
	m.G0 = L + 32
	if c == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1+128)))
	hq = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if eo == 0 {
		eq = hq
		er = eo
		goto aH
	}
	if eo != hq&255 {
		eq = hq
		er = eo
		goto aH
	}
	hr = bh + 1
	hs = 16817290
ik:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if ep == 0 {
		eq = ht
		er = ep
		goto aH
	}
	n9 = 1
	if ep == ht&255 {
		hr = hr + n9
		hs = hs + n9
		goto ik
	}
	eq = ht
	er = ep
aH:
	if er-eq&255 != 0 {
		goto il
	}
	ok = c
im:
	ol = 8
	bi = *(*int32)(unsafe.Add(a, uint32(l1+ol)))
	om = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	on = bi + ol
	cA = *(*int32)(unsafe.Add(a, uint32(on)))
	FX = *(*int32)(unsafe.Add(a, uint32(bi+24)))
	if cA != FX {
		op = om
		hw = cA
		goto in
	}
	oo = int32(uint32(cA)>>3) + 6
	if uint32(cA^2147483647) < uint32(oo) {
		goto aI
	}
	hu = oo + cA
	if 536870911 < uint32(hu) {
		goto aI
	}
	hv = Fn2581(m, om, hu<<2)
	a = m.M
	if hv == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bi+24))) = hu
	*(*int32)(unsafe.Add(a, uint32(bi+12))) = hv
	FY = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	op = hv
	hw = FY
in:
	*(*int32)(unsafe.Add(a, uint32(on))) = hw + 1
	*(*int32)(unsafe.Add(a, uint32(op+hw<<2))) = ok
	goto b
bK:
	c = 0
	goto c
ij:
	n2 = *(*int32)(unsafe.Add(a, _consts[42]))
	if en < 256 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	FH = Fn3699(m, n2, 1, 17032218, L)
	a = m.M
	if FH <= -1 {
		goto ip
	}
	c = N
	goto c
bL:
	Fn2323(m, N)
	a = m.M
	goto bK
io:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = en
	FI = Fn3699(m, n2, 1, 17032307, L+16)
	a = m.M
	if FI <= -1 {
		goto iq
	}
	c = N
	goto c
ip:
	n3 = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < n4 {
		c = n3
		goto c
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = n5
	if n5 == 0 {
		goto bL
	}
	c = n3
	goto c
iq:
	n6 = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < n7 {
		c = n6
		goto c
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = n8
	if n8 != 0 {
		c = n6
		goto c
	}
	goto bL
il:
	es = *(*int32)(unsafe.Add(a, uint32(l1+132)))
	FJ = m.G0
	O = FJ - 48
	m.G0 = O
	if c != 0 {
		goto ir
	}
	Fn4503(m, 16937790, 3475)
	a = m.M
	aa = 0
n:
	m.G0 = O + 48
	oi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oi {
		goto bM
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oj
	if oj != 0 {
		goto bM
	}
	Fn2323(m, c)
	a = m.M
bM:
	if aa == 0 {
		goto a
	}
	ok = aa
	goto im
ir:
	FK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	oa = *(*int32)(unsafe.Add(a, uint32(FK+84)))
	if oa&134217728 == 0 {
		goto is
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ob != 0 {
		goto it
	}
	oc = 0
	FL = Fn3338(m, bh, es)
	a = m.M
	if FL < oc {
		goto iu
	}
	od = 19697544
iv:
	aa = od
	goto n
is:
	if oa&268435456 == 0 {
		goto iw
	}
	FN = 0
	FO = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4467(m, FO, 16924871)
	a = m.M
	aa = FN
	goto n
it:
	FM = Fn3339(m, c+16, ob, bh, es)
	a = m.M
	aa = FM
	goto n
iu:
	od = oc
	goto iv
iw:
	oe = 0
	FP = Fn524(m, c, O+4, oe)
	a = m.M
	if !(-1 < FP) {
		FQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
		FR = *(*int32)(unsafe.Add(a, uint32(FQ+12)))
		*(*int32)(unsafe.Add(a, uint32(O))) = FR
		FS = *(*int32)(unsafe.Add(a, _consts[43]))
		FT = Fn4454(m, FS, 16920786, O)
		a = m.M
		aa = oe
		goto n
	}
	of = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if of != 0 {
		goto ix
	}
	Fn519(m, O+4)
	a = m.M
	og = 0
	FU = Fn3338(m, bh, es)
	a = m.M
	if FU < og {
		goto iy
	}
	oh = 19697544
iz:
	aa = oh
	goto n
ix:
	FV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	FW = Fn3339(m, FV, of, bh, es)
	a = m.M
	Fn519(m, O+4)
	a = m.M
	aa = FW
	goto n
iy:
	oh = og
	goto iz
aI:
	FZ = *(*int32)(unsafe.Add(a, _consts[10]))
	F0 = Fn1228(m, FZ)
	a = m.M
	goto a
iA:
	F7 = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if F7 != 0 {
		goto iB
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, F8, 16927231)
	a = m.M
	ab = -1
	goto B
bp:
	ow = *(*int32)(unsafe.Add(a, uint32(os)))
	if ow < 0 {
		goto iA
	}
	if ow <= cB {
		goto iC
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, F6, 16897631)
	a = m.M
	ab = -1
	goto B
gh:
	ov = cC + 1
	if ov != hx {
		cC = ov
		goto gg
	}
	goto bp
gi:
	et = ou + 1
	if et == 0 {
		goto iD
	}
	base.MemoryCopy(m, cD, ot+cB, et)
iD:
	F5 = 0
	*(*uint8)(unsafe.Add(a, uint32(cD+et))) = uint8(F5)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = cD
	*(*int32)(unsafe.Add(a, uint32(oq))) = cD
	ab = et
	goto B
iC:
	*(*int32)(unsafe.Add(a, uint32(os))) = -1
	ox = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ox
	hx = ox
	goto gf
iB:
	oy = -1
	cE = Fn6311(m, l0, l1, oy)
	a = m.M
	if cE < 0 {
		oA = oy
		goto bN
	}
	if cE == 0 {
		goto iE
	}
	oz = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(oz+cE+-1))))
	if F9 == 10 {
		goto iF
	}
iE:
	Ga = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Ga, 16927231)
	a = m.M
	ab = -1
	goto B
bN:
	ab = oA
	goto B
iF:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cE
	Gb = Fn6314(m, l1, oz, cE, oq)
	a = m.M
	oA = Gb
	goto bN
gj:
	Gd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	oB = 0
	oC = Fn3406(m, Gd, ab+-1, oB, oB)
	a = m.M
	if oC == 0 {
		goto a
	}
	oD = 8
	bj = *(*int32)(unsafe.Add(a, uint32(l1+oD)))
	oE = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	oF = bj + oD
	cF = *(*int32)(unsafe.Add(a, uint32(oF)))
	Ge = *(*int32)(unsafe.Add(a, uint32(bj+24)))
	if cF != Ge {
		oH = oE
		hA = cF
		goto iG
	}
	oG = int32(uint32(cF)>>3) + 6
	if uint32(cF^2147483647) < uint32(oG) {
		goto aJ
	}
	hy = oG + cF
	if 536870911 < uint32(hy) {
		goto aJ
	}
	hz = Fn2581(m, oE, hy<<2)
	a = m.M
	if hz == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj+24))) = hy
	*(*int32)(unsafe.Add(a, uint32(bj+12))) = hz
	Gf = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	oH = hz
	hA = Gf
iG:
	*(*int32)(unsafe.Add(a, uint32(oF))) = hA + 1
	*(*int32)(unsafe.Add(a, uint32(oH+hA<<2))) = oC
	goto b
aJ:
	Gg = *(*int32)(unsafe.Add(a, _consts[10]))
	Gh = Fn1228(m, Gg)
	a = m.M
	goto a
ge:
	eu = oL + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = eu
	hB = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(hB+16))) = base.B2i32(eu != oM)
	Gq = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	oN = Gq + eu<<2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	if eu == oM {
		oP = oJ
		goto iH
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(oN+-4)))
	oP = Gr
iH:
	*(*int32)(unsafe.Add(a, uint32(hB+20))) = oP
	if oO < 0 {
		goto a
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(hB+8)))
	Gt = Fn6303(m, l0, l1, Gs-oO)
	a = m.M
	if 0 <= Gt {
		goto b
	}
	goto a
iI:
	hD = oR
	goto gc
ga:
	oS = Fn4588(m, 19608672)
	a = m.M
	if oS == 0 {
		goto iI
	}
	aE = oS
	goto gb
f9:
	ex = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = ex
	cH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(cH+16))) = base.B2i32(ex != o7)
	GB = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	o8 = GB + ex<<2
	aF = *(*int32)(unsafe.Add(a, uint32(o8)))
	if ex == o7 {
		o9 = o4
		goto iJ
	}
	GC = *(*int32)(unsafe.Add(a, uint32(o8+-4)))
	o9 = GC
iJ:
	*(*int32)(unsafe.Add(a, uint32(cH+20))) = o9
	if aF < 0 {
		goto a
	}
	pa = *(*int32)(unsafe.Add(a, uint32(cH+8)))
	ac = pa - aF
	if -1 < ac {
		goto iK
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	cI = 0
bO:
	if cI == 0 {
		goto a
	}
	if ac < 1 {
		goto bP
	}
	pn = ac & 3
	po = 12
	pp = *(*int32)(unsafe.Add(a, uint32(cI+po)))
	pq = *(*int32)(unsafe.Add(a, uint32(cH+po)))
	if 4294967292 < uint32(aF-pa) {
		pv = 0
		pw = aF
		goto iL
	}
	hI = 0
	eA = hI
	pr = hI
iM:
	eB = pp + eA
	eC = pq + aF<<2 + eA
	GI = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = GI
	ps = 4
	GJ = *(*int32)(unsafe.Add(a, uint32(eC+ps)))
	*(*int32)(unsafe.Add(a, uint32(eB+ps))) = GJ
	pt = 8
	GK = *(*int32)(unsafe.Add(a, uint32(eC+pt)))
	*(*int32)(unsafe.Add(a, uint32(eB+pt))) = GK
	pu = 12
	GL = *(*int32)(unsafe.Add(a, uint32(eC+pu)))
	*(*int32)(unsafe.Add(a, uint32(eB+pu))) = GL
	eD = pr + -4
	if hI-ac&2147483644 != eD {
		eA = eA + 16
		pr = eD
		goto iM
	}
	if pn == 0 {
		goto bP
	}
	pv = 0 - eD
	pw = aF - eD
iL:
	px = 2
	hJ = pq + pw<<(uint(px)%32)
	hK = pp + pv<<(uint(px)%32)
	py = pn
iN:
	GM = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = GM
	pz = 4
	pA = py + -1
	if pA != 0 {
		hJ = hJ + pz
		hK = hK + pz
		py = pA
		goto iN
	}
bP:
	hL = 8
	*(*int32)(unsafe.Add(a, uint32(cH+hL))) = aF
	bl = *(*int32)(unsafe.Add(a, uint32(l1+hL)))
	pB = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	pC = bl + hL
	cJ = *(*int32)(unsafe.Add(a, uint32(pC)))
	GN = *(*int32)(unsafe.Add(a, uint32(bl+24)))
	if cJ != GN {
		pE = pB
		hO = cJ
		goto iO
	}
	pD = int32(uint32(cJ)>>3) + 6
	if uint32(cJ^2147483647) < uint32(pD) {
		goto ao
	}
	hM = pD + cJ
	if 536870911 < uint32(hM) {
		goto ao
	}
	hN = Fn2581(m, pB, hM<<2)
	a = m.M
	if hN == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bl+24))) = hM
	*(*int32)(unsafe.Add(a, uint32(bl+12))) = hN
	GO = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	pE = hN
	hO = GO
iO:
	*(*int32)(unsafe.Add(a, uint32(pC))) = hO + 1
	*(*int32)(unsafe.Add(a, uint32(pE+hO<<2))) = cI
	goto b
iK:
	pb = 0
	ey = *(*int32)(unsafe.Add(a, _consts[3]))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[7])))
	if ez == pb {
		goto iP
	}
	GD = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[7]))) = GD
	GE = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[8]))) = GE + -1
	Fn2386(m, ez)
	a = m.M
	q = ez
iQ:
	if ac != 0 {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
iS:
	ph = *(*int32)(unsafe.Add(a, _consts[3]))
	pi = *(*int32)(unsafe.Add(a, uint32(ph+3836)))
	pj = pi + 4
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	hH = q + -8
	*(*int32)(unsafe.Add(a, uint32(pk))) = hH
	pl = q + -4
	GG = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pk | GG&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(q+8))) = ac
	pm = ph + 3824
	GH = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = GH + 1
	*(*int32)(unsafe.Add(a, uint32(hH))) = pi
	*(*int32)(unsafe.Add(a, uint32(pj))) = hH
	cI = q
	goto bO
bQ:
	cI = pg
	goto bO
iP:
	pc = Fn4588(m, 19608672)
	a = m.M
	if pc == 0 {
		pg = pb
		goto bQ
	}
	q = pc
	goto iQ
iR:
	pd = Fn2580(m, ac, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = pd
	if pd != 0 {
		goto iS
	}
	pe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < pe {
		goto bR
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = pf
	if pf != 0 {
		goto bR
	}
	Fn2323(m, q)
	a = m.M
bR:
	GF = Fn4493(m)
	a = m.M
	pg = GF
	goto bQ
f5:
	pF = Fn4588(m, 19611248)
	a = m.M
	if pF != 0 {
		ad = pF
		goto f6
	}
	Fn1928(m, 19614452)
	a = m.M
	hQ = 0
	goto f7
f4:
	eG = pU + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = eG
	hU = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(hU+16))) = base.B2i32(eG != pV)
	GX = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	pW = GX + eG<<2
	aG = *(*int32)(unsafe.Add(a, uint32(pW)))
	if eG == pV {
		pX = pS
		goto iT
	}
	GY = *(*int32)(unsafe.Add(a, uint32(pW+-4)))
	pX = GY
iT:
	*(*int32)(unsafe.Add(a, uint32(hU+20))) = pX
	if aG < 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(hU+8)))
	GZ = 0
	eH = *(*int32)(unsafe.Add(a, _consts[3]))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[33])))
	if eI == GZ {
		goto iU
	}
	G1 = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[33]))) = G1
	G2 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[34]))) = G2 + -1
	Fn2386(m, eI)
	a = m.M
	ae = eI
iV:
	pZ = 0
	p0 = *(*int32)(unsafe.Add(a, _consts[3]))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0+3836)))
	p2 = p1 + 4
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	hW = ae + -8
	*(*int32)(unsafe.Add(a, uint32(p3))) = hW
	p4 = ae + -4
	G3 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p3 | G3&3
	*(*int32)(unsafe.Add(a, uint32(ae+28))) = pZ
	*(*int32)(unsafe.Add(a, uint32(ae+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(ae+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = pZ
	p5 = p0 + 3824
	G4 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = G4 + 1
	*(*int32)(unsafe.Add(a, uint32(hW))) = p1
	*(*int32)(unsafe.Add(a, uint32(p2))) = hW
	r = ae
iW:
	if r == 0 {
		goto a
	}
	if (hV-aG)&1 == 0 {
		goto iX
	}
	G5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, G5, 16949656)
	a = m.M
	p6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < p6 {
		goto a
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = p7
	if p7 != 0 {
		goto a
	}
	Fn2323(m, r)
	a = m.M
	goto a
iU:
	pY = Fn4588(m, 19611248)
	a = m.M
	if pY != 0 {
		ae = pY
		goto iV
	}
	Fn1928(m, 19614452)
	a = m.M
	r = 0
	goto iW
iX:
	p8 = aG + 1
	if hV <= p8 {
		goto iY
	}
	hX = aG << 2
	p9 = p8
iZ:
	G6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G7 = *(*int32)(unsafe.Add(a, uint32(G6+12)))
	qa = G7 + hX
	hY = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = 4
	hZ = *(*int32)(unsafe.Add(a, uint32(qa+qb)))
	h0 = *(*int32)(unsafe.Add(a, uint32(r+qb)))
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(h0+87))))
	if G8&32 != 0 {
		goto i0
	}
	if h0 == 19614240 {
		goto i1
	}
	G9 = Fn2866(m, h0, 19614240)
	a = m.M
	if G9 == 0 {
		goto i2
	}
i1:
	Ha = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4467(m, Ha, 16789825)
	a = m.M
	h1 = -1
bS:
	if h1 <= -1 {
		goto i3
	}
	qe = p9 + 2
	if !(hV <= qe) {
		hX = hX + 8
		p9 = qe
		goto iZ
	}
iY:
	qh = 8
	eJ = *(*int32)(unsafe.Add(a, uint32(l1+qh)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+qh)))
	if eK <= aG {
		bn = eK
		aH = eJ
		goto i4
	}
	qi = eK
	h2 = eK<<2 + -4
i5:
	qj = qi + -1
	Hc = *(*int32)(unsafe.Add(a, uint32(eJ+12)))
	qk = Hc + h2
	eL = *(*int32)(unsafe.Add(a, uint32(qk)))
	if eL == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(qk))) = 0
	ql = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < ql {
		goto aK
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = qm
	if qm != 0 {
		goto aK
	}
	Fn2323(m, eL)
	a = m.M
aK:
	if aG < qj {
		qi = qj
		h2 = h2 + -4
		goto i5
	}
	h3 = 8
	*(*int32)(unsafe.Add(a, uint32(eJ+h3))) = aG
	qn = *(*int32)(unsafe.Add(a, uint32(l1+h3)))
	Hd = *(*int32)(unsafe.Add(a, uint32(qn+h3)))
	bn = Hd
	aH = qn
i4:
	qo = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	He = *(*int32)(unsafe.Add(a, uint32(aH+24)))
	if bn != He {
		h6 = bn
		qq = qo
		goto i6
	}
	qp = int32(uint32(bn)>>3) + 6
	if uint32(bn^2147483647) < uint32(qp) {
		goto am
	}
	h4 = qp + bn
	if 536870911 < uint32(h4) {
		goto am
	}
	h5 = Fn2581(m, qo, h4<<2)
	a = m.M
	if h5 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aH+24))) = h4
	*(*int32)(unsafe.Add(a, uint32(aH+12))) = h5
	Hf = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	h6 = Hf
	qq = h5
i6:
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = h6 + 1
	*(*int32)(unsafe.Add(a, uint32(qq+h6<<2))) = r
	goto b
i3:
	qf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qf {
		goto a
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qg
	if qg != 0 {
		goto a
	}
	Fn2323(m, r)
	a = m.M
	goto a
i0:
	qc = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < qc {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = qc + 1
i7:
	qd = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < qd {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = qd + 1
i8:
	Hb = Fn1946(m, r, hY, hZ)
	a = m.M
	h1 = Hb
	goto bS
i2:
	Fn4503(m, 16937485, 2799)
	a = m.M
	h1 = -1
	goto bS
f1:
	cM = qE + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	qF = 0
	*(*int32)(unsafe.Add(a, uint32(cN+16))) = base.B2i32(cM != qF)
	Hl = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	qG = Hl + cM<<2
	e = *(*int32)(unsafe.Add(a, uint32(qG)))
	if cM == qF {
		id = qC
		goto i9
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(qG+-4)))
	id = Hm
i9:
	*(*int32)(unsafe.Add(a, uint32(cN+20))) = id
	if e < 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cN+8)))
	if eM < e {
		goto ja
	}
	if id < e {
		goto jb
	}
ja:
	Hn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cM != 0 {
		goto jc
	}
	qH = 16782541
jd:
	Fn4467(m, Hn, qH)
	a = m.M
	goto a
jb:
	Ho = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	eN = *(*int32)(unsafe.Add(a, uint32(Ho+e<<2+-4)))
	ie = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	if ie == 19634640 {
		il = eM
		im = cN
		goto je
	}
	qI = 19634640
	ig = *(*int32)(unsafe.Add(a, uint32(ie+172)))
	if ig != 0 {
		goto jf
	}
	ih = ie
jg:
	if ih != qI {
		goto jh
	}
	ik = 1
bT:
	if ik == 0 {
		goto ji
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Hq = *(*int32)(unsafe.Add(a, uint32(eO+20)))
	if e < Hq {
		goto ey
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(eO+8)))
	il = Hr
	im = eO
je:
	x = il - e
	if x != 0 {
		goto jj
	}
	y = 19731580
aL:
	if y == 0 {
		goto a
	}
	if x < 1 {
		goto bU
	}
	qX = x & 3
	qY = *(*int32)(unsafe.Add(a, uint32(im+12)))
	if 4294967292 < uint32(e-il) {
		q1 = e
		q2 = 0
		goto jk
	}
	ip = 0
	eR = ip
	qZ = ip
jl:
	eS = y + eR
	q0 = 16
	eT = qY + e<<2 + eR
	Hy = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS+q0))) = Hy
	Hz = *(*int32)(unsafe.Add(a, uint32(eT+4)))
	*(*int32)(unsafe.Add(a, uint32(eS+20))) = Hz
	HA = *(*int32)(unsafe.Add(a, uint32(eT+8)))
	*(*int32)(unsafe.Add(a, uint32(eS+24))) = HA
	HB = *(*int32)(unsafe.Add(a, uint32(eT+12)))
	*(*int32)(unsafe.Add(a, uint32(eS+28))) = HB
	eU = qZ + -4
	if ip-x&2147483644 != eU {
		eR = eR + q0
		qZ = eU
		goto jl
	}
	if qX == 0 {
		goto bU
	}
	q1 = e - eU
	q2 = 0 - eU
jk:
	q3 = 2
	iq = qY + q1<<(uint(q3)%32)
	ir = y + q2<<(uint(q3)%32) + 16
	q4 = qX
jm:
	HC = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = HC
	q5 = 4
	q6 = q4 + -1
	if q6 != 0 {
		iq = iq + q5
		ir = ir + q5
		q4 = q6
		goto jm
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(im+8))) = e
	q7 = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	if q7 == 19634640 {
		goto bV
	}
	HD = Fn2866(m, q7, 19634640)
	a = m.M
	if HD != 0 {
		goto bV
	}
	Fn4503(m, 16937459, 3172)
	a = m.M
	q8 = -1
jn:
	q9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < q9 {
		goto bW
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ra
	if ra != 0 {
		goto bW
	}
	Fn2323(m, y)
	a = m.M
bW:
	if 0 <= q8 {
		goto b
	}
	goto a
jc:
	qH = 16921148
	goto jd
ji:
	af = Fn2349(m, eN, 19706028)
	a = m.M
	if af == 0 {
		goto a
	}
	if uint32(eM) <= uint32(e) {
		goto bX
	}
	is = e << 2
	eV = e
jo:
	HF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	HG = *(*int32)(unsafe.Add(a, uint32(HF+12)))
	eW = *(*int32)(unsafe.Add(a, uint32(HG+is)))
	eX = Fn903(m, af, eW)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < rb {
		goto bY
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = rc
	if rc != 0 {
		goto bY
	}
	Fn2323(m, eW)
	a = m.M
bY:
	if eX != 0 {
		goto jp
	}
	rd = eV + 1
	re = 8
	eY = *(*int32)(unsafe.Add(a, uint32(l1+re)))
	it = *(*int32)(unsafe.Add(a, uint32(eY+re)))
	if it <= rd {
		rl = eY
		goto jq
	}
	iu = it<<2 + -4
	rf = it + -1
jr:
	HH = *(*int32)(unsafe.Add(a, uint32(eY+12)))
	rg = HH + iu
	eZ = *(*int32)(unsafe.Add(a, uint32(rg)))
	if eZ == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(rg))) = 0
	rh = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < rh {
		goto aM
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ri
	if ri != 0 {
		goto aM
	}
	Fn2323(m, eZ)
	a = m.M
aM:
	rj = rf + -1
	if eV < rj {
		iu = iu + -4
		rf = rj
		goto jr
	}
	rk = 8
	*(*int32)(unsafe.Add(a, uint32(eY+rk))) = rd
	HI = *(*int32)(unsafe.Add(a, uint32(l1+rk)))
	rl = HI
jq:
	*(*int32)(unsafe.Add(a, uint32(rl+8))) = e
	rm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < rm {
		goto a
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = rn
	if rn != 0 {
		goto a
	}
	Fn2323(m, af)
	a = m.M
	goto a
aN:
	ik = ij
	goto bT
jf:
	qK = 0
	qL = *(*int32)(unsafe.Add(a, uint32(ig+8)))
	if qL < 1 {
		ij = qK
		goto aN
	}
	ii = ig + 16
	qM = qL
js:
	Hp = *(*int32)(unsafe.Add(a, uint32(ii)))
	if Hp == qI {
		goto jt
	}
	qN = qM + -1
	if qN == 0 {
		ij = qK
		goto aN
	}
	ii = ii + 4
	qM = qN
	goto js
ju:
	ij = 0
	goto aN
jh:
	qJ = *(*int32)(unsafe.Add(a, uint32(ih+128)))
	if qJ != 0 {
		ih = qJ
		goto jg
	}
	goto ju
jt:
	ik = 1
	goto bT
jj:
	if !(-1 < x) {
		Fn4503(m, 16937735, 40)
		a = m.M
		y = 0
		goto aL
	}
	if 20 < uint32(x) {
		goto jv
	}
	Hs = 0
	Ht = *(*int32)(unsafe.Add(a, _consts[3]))
	eP = Ht + x<<3
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[14])))
	if eQ == Hs {
		goto bZ
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[14]))) = Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[15]))) = Hv + -1
	Fn2386(m, eQ)
	a = m.M
	in = eQ
jw:
	*(*int32)(unsafe.Add(a, uint32(in+12))) = -1
	cO = in
jx:
	qQ = x << 2
	if qQ == 0 {
		goto jy
	}
	base.MemoryFill(m, cO+16, int32(0), qQ)
jy:
	qR = *(*int32)(unsafe.Add(a, _consts[3]))
	qS = *(*int32)(unsafe.Add(a, uint32(qR+3836)))
	qT = qS + 4
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	io = cO + -8
	*(*int32)(unsafe.Add(a, uint32(qU))) = io
	qV = cO + -4
	Hw = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qU | Hw&3
	qW = qR + 3824
	Hx = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = Hx + 1
	*(*int32)(unsafe.Add(a, uint32(io))) = qS
	*(*int32)(unsafe.Add(a, uint32(qT))) = io
	y = cO
	goto aL
b0:
	y = 0
	goto aL
jz:
	qP = Fn4493(m)
	a = m.M
	if qP != 0 {
		cO = qP
		goto jx
	}
	goto b0
bZ:
	qO = Fn4590(m, 19637168, x)
	a = m.M
	if qO != 0 {
		in = qO
		goto jw
	}
	goto b0
jv:
	if 536870907 < uint32(x) {
		goto jz
	}
	goto bZ
bV:
	HE = Fn2674(m, eN, y)
	a = m.M
	q8 = HE
	goto jn
bX:
	rr = 8
	HJ = *(*int32)(unsafe.Add(a, uint32(l1+rr)))
	*(*int32)(unsafe.Add(a, uint32(HJ+rr))) = e
	rs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < rs {
		goto b
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = rt
	if rt != 0 {
		goto b
	}
	Fn2323(m, af)
	a = m.M
	goto b
jp:
	ro = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ro {
		goto b1
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = rp
	if rp != 0 {
		goto b1
	}
	Fn2323(m, eX)
	a = m.M
b1:
	rq = eV + 1
	if eM != rq {
		is = is + 4
		eV = rq
		goto jo
	}
	goto bX
f0:
	cP = rw + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	rx = 0
	*(*int32)(unsafe.Add(a, uint32(cQ+16))) = base.B2i32(cP != rx)
	HL = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	ry = HL + cP<<2
	ag = *(*int32)(unsafe.Add(a, uint32(ry)))
	if cP == rx {
		iv = ru
		goto jA
	}
	HM = *(*int32)(unsafe.Add(a, uint32(ry+-4)))
	iv = HM
jA:
	*(*int32)(unsafe.Add(a, uint32(cQ+20))) = iv
	if ag < 0 {
		goto a
	}
	if iv <= ag {
		goto jB
	}
	HN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cP != 0 {
		goto jC
	}
	rz = 16782541
jD:
	Fn4467(m, HN, rz)
	a = m.M
	goto a
jB:
	rA = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	z = rA - ag
	if z != 0 {
		goto jE
	}
	A = 19731580
aO:
	if A == 0 {
		goto a
	}
	if z < 1 {
		goto b2
	}
	rK = z & 3
	rL = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	if 4294967292 < uint32(ag-rA) {
		rO = 0
		rP = ag
		goto jF
	}
	iy = 0
	e2 = iy
	rM = iy
jG:
	e3 = A + e2
	rN = 16
	e4 = rL + ag<<2 + e2
	HU = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3+rN))) = HU
	HV = *(*int32)(unsafe.Add(a, uint32(e4+4)))
	*(*int32)(unsafe.Add(a, uint32(e3+20))) = HV
	HW = *(*int32)(unsafe.Add(a, uint32(e4+8)))
	*(*int32)(unsafe.Add(a, uint32(e3+24))) = HW
	HX = *(*int32)(unsafe.Add(a, uint32(e4+12)))
	*(*int32)(unsafe.Add(a, uint32(e3+28))) = HX
	e5 = rM + -4
	if iy-z&2147483644 != e5 {
		e2 = e2 + rN
		rM = e5
		goto jG
	}
	if rK == 0 {
		goto b2
	}
	rO = 0 - e5
	rP = ag - e5
jF:
	rQ = 2
	iz = rL + rP<<(uint(rQ)%32)
	iA = A + rO<<(uint(rQ)%32) + 16
	rR = rK
jH:
	HY = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = HY
	rS = 4
	rT = rR + -1
	if rT != 0 {
		iz = iz + rS
		iA = iA + rS
		rR = rT
		goto jH
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(cQ+8))) = ag
	rU = Fn2682(m, A)
	a = m.M
	rV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rV {
		goto b3
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rW
	if rW != 0 {
		goto b3
	}
	Fn2323(m, A)
	a = m.M
b3:
	if rU == 0 {
		goto a
	}
	rX = 8
	bp = *(*int32)(unsafe.Add(a, uint32(l1+rX)))
	rY = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	rZ = bp + rX
	cS = *(*int32)(unsafe.Add(a, uint32(rZ)))
	HZ = *(*int32)(unsafe.Add(a, uint32(bp+24)))
	if cS != HZ {
		r1 = rY
		iD = cS
		goto jI
	}
	r0 = int32(uint32(cS)>>3) + 6
	if uint32(cS^2147483647) < uint32(r0) {
		goto ak
	}
	iB = r0 + cS
	if 536870911 < uint32(iB) {
		goto ak
	}
	iC = Fn2581(m, rY, iB<<2)
	a = m.M
	if iC == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bp+24))) = iB
	*(*int32)(unsafe.Add(a, uint32(bp+12))) = iC
	H0 = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	r1 = iC
	iD = H0
jI:
	*(*int32)(unsafe.Add(a, uint32(rZ))) = iD + 1
	*(*int32)(unsafe.Add(a, uint32(r1+iD<<2))) = rU
	goto b
jC:
	rz = 16921148
	goto jD
jE:
	if !(-1 < z) {
		Fn4503(m, 16937735, 40)
		a = m.M
		A = 0
		goto aO
	}
	if 20 < uint32(z) {
		goto jJ
	}
	HO = 0
	HP = *(*int32)(unsafe.Add(a, _consts[3]))
	e0 = HP + z<<3
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[14])))
	if e1 == HO {
		goto b4
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[14]))) = HQ
	HR = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[15]))) = HR + -1
	Fn2386(m, e1)
	a = m.M
	iw = e1
jK:
	*(*int32)(unsafe.Add(a, uint32(iw+12))) = -1
	cR = iw
jL:
	rD = z << 2
	if rD == 0 {
		goto jM
	}
	base.MemoryFill(m, cR+16, int32(0), rD)
jM:
	rE = *(*int32)(unsafe.Add(a, _consts[3]))
	rF = *(*int32)(unsafe.Add(a, uint32(rE+3836)))
	rG = rF + 4
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	ix = cR + -8
	*(*int32)(unsafe.Add(a, uint32(rH))) = ix
	rI = cR + -4
	HS = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rH | HS&3
	rJ = rE + 3824
	HT = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = HT + 1
	*(*int32)(unsafe.Add(a, uint32(ix))) = rF
	*(*int32)(unsafe.Add(a, uint32(rG))) = ix
	A = cR
	goto aO
b5:
	A = 0
	goto aO
jN:
	rC = Fn4493(m)
	a = m.M
	if rC != 0 {
		cR = rC
		goto jL
	}
	goto b5
b4:
	rB = Fn4590(m, 19637168, z)
	a = m.M
	if rB != 0 {
		iw = rB
		goto jK
	}
	goto b5
jJ:
	if 536870907 < uint32(z) {
		goto jN
	}
	goto b4
fZ:
	bq = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(r3))) = bq
	cT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(cT+16))) = base.B2i32(bq != r5)
	H2 = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	r6 = H2 + bq<<2
	e6 = *(*int32)(unsafe.Add(a, uint32(r6)))
	if bq == r5 {
		iE = r2
		goto jO
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(r6+-4)))
	iE = H3
jO:
	*(*int32)(unsafe.Add(a, uint32(cT+20))) = iE
	if e6 < 0 {
		goto a
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(cT+8)))
	r8 = r7 - e6
	if 0 < r8 {
		goto jP
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bq != 0 {
		goto jQ
	}
	r9 = 16782541
jR:
	Fn4467(m, H4, r9)
	a = m.M
	goto a
jP:
	cU = e6 + 1
	if iE <= cU {
		goto jS
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bq != 0 {
		goto jT
	}
	sa = 16782541
jU:
	Fn4467(m, H5, sa)
	a = m.M
	goto a
jQ:
	r9 = 16921148
	goto jR
jS:
	B = r7 - cU
	if B != 0 {
		goto jV
	}
	h = 19731580
aP:
	if h == 0 {
		goto a
	}
	if B < 1 {
		goto b6
	}
	sk = 3
	sl = B & sk
	sm = *(*int32)(unsafe.Add(a, uint32(cT+12)))
	if uint32(r8+-2) < uint32(sk) {
		so = 0
		sp = cU
		goto jW
	}
	iH = 0
	e9 = iH
	sn = iH
jX:
	fa = h + e9
	iI = 16
	fb = sm + e6<<2 + e9
	Ic = *(*int32)(unsafe.Add(a, uint32(fb+4)))
	*(*int32)(unsafe.Add(a, uint32(fa+iI))) = Ic
	Id = *(*int32)(unsafe.Add(a, uint32(fb+8)))
	*(*int32)(unsafe.Add(a, uint32(fa+20))) = Id
	Ie = *(*int32)(unsafe.Add(a, uint32(fb+12)))
	*(*int32)(unsafe.Add(a, uint32(fa+24))) = Ie
	If = *(*int32)(unsafe.Add(a, uint32(fb+iI)))
	*(*int32)(unsafe.Add(a, uint32(fa+28))) = If
	fc = sn + -4
	if iH-B&2147483644 != fc {
		e9 = e9 + iI
		sn = fc
		goto jX
	}
	if sl == 0 {
		goto b6
	}
	so = 0 - fc
	sp = cU - fc
jW:
	sq = 2
	iJ = sm + sp<<(uint(sq)%32)
	iK = h + so<<(uint(sq)%32) + 16
	sr = sl
jY:
	Ig = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = Ig
	ss = 4
	st = sr + -1
	if st != 0 {
		iJ = iJ + ss
		iK = iK + ss
		sr = st
		goto jY
	}
b6:
	iL = 8
	*(*int32)(unsafe.Add(a, uint32(cT+iL))) = cU
	fd = *(*int32)(unsafe.Add(a, uint32(l1+iL)))
	su = fd + iL
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	Ih = *(*int32)(unsafe.Add(a, uint32(fd+20)))
	if Ih < sv {
		goto jZ
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Ij = *(*int32)(unsafe.Add(a, uint32(fd+16)))
	if Ij != 0 {
		goto j0
	}
	sw = 16782541
j1:
	Fn4467(m, Ii, sw)
	a = m.M
	br = 0
S:
	sF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < sF {
		goto b7
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = sG
	if sG != 0 {
		goto b7
	}
	Fn2323(m, h)
	a = m.M
b7:
	if br == 0 {
		goto a
	}
	sH = 8
	bs = *(*int32)(unsafe.Add(a, uint32(l1+sH)))
	sI = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	sJ = bs + sH
	cX = *(*int32)(unsafe.Add(a, uint32(sJ)))
	Iw = *(*int32)(unsafe.Add(a, uint32(bs+24)))
	if cX != Iw {
		sL = sI
		iQ = cX
		goto j2
	}
	sK = int32(uint32(cX)>>3) + 6
	if uint32(cX^2147483647) < uint32(sK) {
		goto aj
	}
	iO = sK + cX
	if 536870911 < uint32(iO) {
		goto aj
	}
	iP = Fn2581(m, sI, iO<<2)
	a = m.M
	if iP == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bs+24))) = iO
	*(*int32)(unsafe.Add(a, uint32(bs+12))) = iP
	Ix = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	sL = iP
	iQ = Ix
j2:
	*(*int32)(unsafe.Add(a, uint32(sJ))) = iQ + 1
	*(*int32)(unsafe.Add(a, uint32(sL+iQ<<2))) = br
	goto b
jT:
	sa = 16921148
	goto jU
jV:
	if !(-1 < B) {
		Fn4503(m, 16937735, 40)
		a = m.M
		h = 0
		goto aP
	}
	if 20 < uint32(B) {
		goto j3
	}
	H6 = 0
	H7 = *(*int32)(unsafe.Add(a, _consts[3]))
	e7 = H7 + B<<3
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[14])))
	if e8 == H6 {
		goto b8
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[14]))) = H8
	H9 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[15]))) = H9 + -1
	Fn2386(m, e8)
	a = m.M
	iF = e8
j4:
	*(*int32)(unsafe.Add(a, uint32(iF+12))) = -1
	cV = iF
j5:
	sd = B << 2
	if sd == 0 {
		goto j6
	}
	base.MemoryFill(m, cV+16, int32(0), sd)
j6:
	se = *(*int32)(unsafe.Add(a, _consts[3]))
	sf = *(*int32)(unsafe.Add(a, uint32(se+3836)))
	sg = sf + 4
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	iG = cV + -8
	*(*int32)(unsafe.Add(a, uint32(sh))) = iG
	si = cV + -4
	Ia = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sh | Ia&3
	sj = se + 3824
	Ib = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = Ib + 1
	*(*int32)(unsafe.Add(a, uint32(iG))) = sf
	*(*int32)(unsafe.Add(a, uint32(sg))) = iG
	h = cV
	goto aP
b9:
	h = 0
	goto aP
j7:
	sc = Fn4493(m)
	a = m.M
	if sc != 0 {
		cV = sc
		goto j5
	}
	goto b9
b8:
	sb = Fn4590(m, 19637168, B)
	a = m.M
	if sb != 0 {
		iF = sb
		goto j4
	}
	goto b9
j3:
	if 536870907 < uint32(B) {
		goto j7
	}
	goto b8
jZ:
	sx = sv + -1
	*(*int32)(unsafe.Add(a, uint32(su))) = sx
	Ik = *(*int32)(unsafe.Add(a, uint32(fd+12)))
	C = *(*int32)(unsafe.Add(a, uint32(Ik+sx<<2)))
	if C != 0 {
		goto j8
	}
	br = 0
	goto S
j0:
	sw = 16921148
	goto j1
j8:
	Il = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if Il != 0 {
		goto aQ
	}
	Im = *(*int32)(unsafe.Add(a, uint32(C+4)))
	In = *(*int32)(unsafe.Add(a, uint32(Im+84)))
	if -1 < In {
		goto aQ
	}
	sy = 0
	Io = m.G0
	fe = Io - 16
	m.G0 = fe
	sz = Fn2340(m, C, 19700640, fe+12)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if ff == sy {
		goto aR
	}
	sA = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < sA {
		goto aR
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = sB
	if sB != 0 {
		goto aR
	}
	Fn2323(m, ff)
	a = m.M
aR:
	m.G0 = fe + 16
	if sz < 0 {
		cW = sy
		goto ca
	}
	if sz != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	Ip = Fn920(m, 19702248, b+140, -2147483646, 0)
	a = m.M
	cW = Ip
ca:
	sD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < sD {
		br = cW
		goto S
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = sE
	if sE != 0 {
		br = cW
		goto S
	}
	Fn2323(m, C)
	a = m.M
	br = cW
	goto S
aQ:
	iM = *(*int32)(unsafe.Add(a, _consts[10]))
	if h != 0 {
		goto j9
	}
	Iq = Fn907(m, iM, C)
	a = m.M
	iN = Iq
cb:
	cW = iN
	goto ca
j9:
	sC = 4
	Ir = *(*int32)(unsafe.Add(a, uint32(h+sC)))
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(Ir+87))))
	if Is&sC == 0 {
		It = 0
		Iu = *(*int32)(unsafe.Add(a, _consts[43]))
		Fn4466(m, iM, Iu, 16900965)
		a = m.M
		iN = It
		goto cb
	}
	Iv = Fn900(m, iM, C, h, 0)
	a = m.M
	iN = Iv
	goto cb
fY:
	fg = sO + -1
	*(*int32)(unsafe.Add(a, uint32(sN))) = fg
	sP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	sQ = 0
	*(*int32)(unsafe.Add(a, uint32(sP+16))) = base.B2i32(fg != sQ)
	Iz = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	sR = Iz + fg<<2
	ah = *(*int32)(unsafe.Add(a, uint32(sR)))
	if fg == sQ {
		sS = sM
		goto ka
	}
	IA = *(*int32)(unsafe.Add(a, uint32(sR+-4)))
	sS = IA
ka:
	*(*int32)(unsafe.Add(a, uint32(sP+20))) = sS
	if ah < 0 {
		goto a
	}
	sT = b + 156
	sU = l1 + 88
	IB = *(*int32)(unsafe.Add(a, uint32(sU)))
	cY = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	sV = l1 + 100
	iR = IB
kb:
	if iR <= cY {
		goto cc
	}
	sW = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	cZ = cY
kc:
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(sW+cZ))))
	if IC != 10 {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = cZ + 1
	ID = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	sX = cZ - cY
	c0 = Fn2581(m, ID, sX+2)
	a = m.M
	if c0 != 0 {
		goto ke
	}
	IE = Fn4493(m)
	a = m.M
	ai = -1
H:
	if ai < 0 {
		goto a
	}
	if 1 < uint32(ai) {
		goto kf
	}
	IM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, IM, 16927231)
	a = m.M
	goto a
kg:
	IH = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if IH != 0 {
		goto kh
	}
	II = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, II, 16927231)
	a = m.M
	ai = -1
	goto H
cc:
	sZ = *(*int32)(unsafe.Add(a, uint32(sV)))
	if sZ < 0 {
		goto kg
	}
	if sZ <= cY {
		goto ki
	}
	IG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, IG, 16897631)
	a = m.M
	ai = -1
	goto H
kd:
	sY = cZ + 1
	if sY != iR {
		cZ = sY
		goto kc
	}
	goto cc
ke:
	fh = sX + 1
	if fh == 0 {
		goto kj
	}
	base.MemoryCopy(m, c0, sW+cY, fh)
kj:
	IF = 0
	*(*uint8)(unsafe.Add(a, uint32(c0+fh))) = uint8(IF)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = c0
	*(*int32)(unsafe.Add(a, uint32(sT))) = c0
	ai = fh
	goto H
ki:
	*(*int32)(unsafe.Add(a, uint32(sV))) = -1
	s0 = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = s0
	iR = s0
	goto kb
kh:
	s1 = -1
	c1 = Fn6311(m, l0, l1, s1)
	a = m.M
	if c1 < 0 {
		s3 = s1
		goto cd
	}
	if c1 == 0 {
		goto kk
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(s2+c1+-1))))
	if IJ == 10 {
		goto kl
	}
kk:
	IK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, IK, 16927231)
	a = m.M
	ai = -1
	goto H
cd:
	ai = s3
	goto H
kl:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = c1
	IL = Fn6314(m, l1, s2, c1, sT)
	a = m.M
	s3 = IL
	goto cd
kf:
	IN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aj = Fn3342(m, IN, ai+-1, 16795051)
	a = m.M
	if aj == 0 {
		goto a
	}
	s4 = 0
	s5 = b + 156
	s6 = l1 + 88
	IO = *(*int32)(unsafe.Add(a, uint32(s6)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	s7 = l1 + 100
	iS = IO
km:
	if iS <= c2 {
		goto ce
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	c3 = c2
kn:
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(s8+c3))))
	if IP != 10 {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = c3 + 1
	IQ = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	s9 = c3 - c2
	c4 = Fn2581(m, IQ, s9+2)
	a = m.M
	if c4 != 0 {
		goto kp
	}
	IR = Fn4493(m)
	a = m.M
	ak = -1
I:
	if ak < 0 {
		g = s4
		goto J
	}
	if 1 < uint32(ak) {
		goto kq
	}
	tg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < tg {
		goto cf
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = th
	if th != 0 {
		goto cf
	}
	Fn2323(m, aj)
	a = m.M
cf:
	IZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, IZ, 16927231)
	a = m.M
	goto a
J:
	tt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < tt {
		goto cg
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = tu
	if tu != 0 {
		goto cg
	}
	Fn2323(m, aj)
	a = m.M
cg:
	if g == 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Jb = *(*int32)(unsafe.Add(a, uint32(c8+20)))
	if Jb <= ah {
		goto kr
	}
	Jc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Jd = *(*int32)(unsafe.Add(a, uint32(c8+16)))
	if Jd != 0 {
		goto ks
	}
	tv = 16782541
kt:
	Fn4467(m, Jc, tv)
	a = m.M
	bt = 0
T:
	tY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < tY {
		goto ch
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = tZ
	if tZ != 0 {
		goto ch
	}
	Fn2323(m, g)
	a = m.M
ch:
	if bt == 0 {
		goto a
	}
	t0 = 8
	bu = *(*int32)(unsafe.Add(a, uint32(l1+t0)))
	t1 = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	t2 = bu + t0
	db = *(*int32)(unsafe.Add(a, uint32(t2)))
	JA = *(*int32)(unsafe.Add(a, uint32(bu+24)))
	if db != JA {
		t4 = t1
		i4 = db
		goto ku
	}
	t3 = int32(uint32(db)>>3) + 6
	if uint32(db^2147483647) < uint32(t3) {
		goto aS
	}
	i2 = t3 + db
	if 536870911 < uint32(i2) {
		goto aS
	}
	i3 = Fn2581(m, t1, i2<<2)
	a = m.M
	if i3 == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bu+24))) = i2
	*(*int32)(unsafe.Add(a, uint32(bu+12))) = i3
	JB = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	t4 = i3
	i4 = JB
ku:
	*(*int32)(unsafe.Add(a, uint32(t2))) = i4 + 1
	*(*int32)(unsafe.Add(a, uint32(t4+i4<<2))) = bt
	goto b
kv:
	IU = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if IU != 0 {
		goto kw
	}
	IV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, IV, 16927231)
	a = m.M
	ak = -1
	goto I
ce:
	tb = *(*int32)(unsafe.Add(a, uint32(s7)))
	if tb < 0 {
		goto kv
	}
	if tb <= c2 {
		goto kx
	}
	IT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, IT, 16897631)
	a = m.M
	ak = -1
	goto I
ko:
	ta = c3 + 1
	if ta != iS {
		c3 = ta
		goto kn
	}
	goto ce
kp:
	fi = s9 + 1
	if fi == 0 {
		goto ky
	}
	base.MemoryCopy(m, c4, s8+c2, fi)
ky:
	IS = 0
	*(*uint8)(unsafe.Add(a, uint32(c4+fi))) = uint8(IS)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = c4
	*(*int32)(unsafe.Add(a, uint32(s5))) = c4
	ak = fi
	goto I
kx:
	*(*int32)(unsafe.Add(a, uint32(s7))) = -1
	tc = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = tc
	iS = tc
	goto km
kw:
	td = -1
	c5 = Fn6311(m, l0, l1, td)
	a = m.M
	if c5 < 0 {
		tf = td
		goto ci
	}
	if c5 == 0 {
		goto kz
	}
	te = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	IW = int32(*(*uint8)(unsafe.Add(a, uint32(te+c5+-1))))
	if IW == 10 {
		goto kA
	}
kz:
	IX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, IX, 16927231)
	a = m.M
	ak = -1
	goto I
ci:
	ak = tf
	goto I
kA:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = c5
	IY = Fn6314(m, l1, te, c5, s5)
	a = m.M
	tf = IY
	goto ci
kq:
	I0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c6 = Fn3342(m, I0, ak+-1, 16795051)
	a = m.M
	if c6 == 0 {
		g = s4
		goto J
	}
	ti = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ti
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	tj = b + 64
	I1 = m.G0
	k = I1 - 16
	m.G0 = k
	fj = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == ti {
		goto kB
	}
	tl = 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = tl
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l1 | tl
	I5 = Fn2368(m, fj, k+12, 19712160, k+8)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if -1 < I5 {
		goto kC
	}
	if c7&1 != 0 {
		goto cj
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(c7)))
	tm = I6 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = tm
	if tm != 0 {
		goto cj
	}
	Fn2323(m, c7)
	a = m.M
cj:
	iT = 0
	fk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fk&1 != 0 {
		D = iT
		goto d
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(fk)))
	tn = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = tn
	if tn != 0 {
		D = iT
		goto d
	}
	Fn2323(m, fk)
	a = m.M
	D = iT
d:
	m.G0 = k + 16
	tr = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tr {
		g = D
		goto J
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ts
	if ts != 0 {
		g = D
		goto J
	}
	Fn2323(m, c6)
	a = m.M
	g = D
	goto J
kB:
	tk = *(*int32)(unsafe.Add(a, uint32(fj+88)))
	if tk == 0 {
		goto kD
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(tk+4)))
	if I2 != 0 {
		D = 0
		goto d
	}
kD:
	I3 = 0
	I4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, fj, I4, 16896653)
	a = m.M
	D = I3
	goto d
kC:
	I8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = tj
	to = -2
	iU = Fn922(m, fj, I8&to, c7&to, tj)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fl&1 != 0 {
		goto ck
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(fl)))
	tp = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = tp
	if tp != 0 {
		goto ck
	}
	Fn2323(m, fl)
	a = m.M
ck:
	fm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fm&1 != 0 {
		D = iU
		goto d
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(fm)))
	tq = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = tq
	if tq != 0 {
		D = iU
		goto d
	}
	Fn2323(m, fm)
	a = m.M
	D = iU
	goto d
kr:
	tw = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	E = tw - ah
	if E != 0 {
		goto kE
	}
	i = 19731580
aT:
	if i != 0 {
		goto kF
	}
	bt = 0
	goto T
ks:
	tv = 16921148
	goto kt
kF:
	if E < 1 {
		goto cl
	}
	tG = E & 3
	tH = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	if 4294967292 < uint32(ah-tw) {
		tK = 0
		tL = ah
		goto kG
	}
	iX = 0
	fp = iX
	tI = iX
kH:
	fq = i + fp
	tJ = 16
	fr = tH + ah<<2 + fp
	Jk = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq+tJ))) = Jk
	Jl = *(*int32)(unsafe.Add(a, uint32(fr+4)))
	*(*int32)(unsafe.Add(a, uint32(fq+20))) = Jl
	Jm = *(*int32)(unsafe.Add(a, uint32(fr+8)))
	*(*int32)(unsafe.Add(a, uint32(fq+24))) = Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(fr+12)))
	*(*int32)(unsafe.Add(a, uint32(fq+28))) = Jn
	fs = tI + -4
	if iX-E&2147483644 != fs {
		fp = fp + tJ
		tI = fs
		goto kH
	}
	if tG == 0 {
		goto cl
	}
	tK = 0 - fs
	tL = ah - fs
kG:
	tM = 2
	iY = tH + tL<<(uint(tM)%32)
	iZ = i + tK<<(uint(tM)%32) + 16
	tN = tG
kI:
	Jo = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = Jo
	tO = 4
	tP = tN + -1
	if tP != 0 {
		iY = iY + tO
		iZ = iZ + tO
		tN = tP
		goto kI
	}
cl:
	tQ = 8
	*(*int32)(unsafe.Add(a, uint32(c8+tQ))) = ah
	Jp = *(*int32)(unsafe.Add(a, uint32(i+tQ)))
	if Jp != 0 {
		goto aU
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq+84)))
	if -1 < Jr {
		goto aU
	}
	tR = 0
	Js = m.G0
	ft = Js - 16
	m.G0 = ft
	tS = Fn2340(m, g, 19700640, ft+12)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	if fu == tR {
		goto aV
	}
	tT = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < tT {
		goto aV
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = tU
	if tU != 0 {
		goto aV
	}
	Fn2323(m, fu)
	a = m.M
aV:
	m.G0 = ft + 16
	if tS < 0 {
		da = tR
		goto cm
	}
	if tS != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	Jt = Fn920(m, 19702248, b+140, -2147483646, 0)
	a = m.M
	da = Jt
cm:
	tW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < tW {
		bt = da
		goto T
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = tX
	if tX != 0 {
		bt = da
		goto T
	}
	Fn2323(m, i)
	a = m.M
	bt = da
	goto T
kE:
	if !(-1 < E) {
		Fn4503(m, 16937735, 40)
		a = m.M
		i = 0
		goto aT
	}
	if 20 < uint32(E) {
		goto kJ
	}
	Je = 0
	Jf = *(*int32)(unsafe.Add(a, _consts[3]))
	fn = Jf + E<<3
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[14])))
	if fo == Je {
		goto cn
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[14]))) = Jg
	Jh = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[15]))) = Jh + -1
	Fn2386(m, fo)
	a = m.M
	iV = fo
kK:
	*(*int32)(unsafe.Add(a, uint32(iV+12))) = -1
	c9 = iV
kL:
	tz = E << 2
	if tz == 0 {
		goto kM
	}
	base.MemoryFill(m, c9+16, int32(0), tz)
kM:
	tA = *(*int32)(unsafe.Add(a, _consts[3]))
	tB = *(*int32)(unsafe.Add(a, uint32(tA+3836)))
	tC = tB + 4
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	iW = c9 + -8
	*(*int32)(unsafe.Add(a, uint32(tD))) = iW
	tE = c9 + -4
	Ji = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tD | Ji&3
	tF = tA + 3824
	Jj = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = Jj + 1
	*(*int32)(unsafe.Add(a, uint32(iW))) = tB
	*(*int32)(unsafe.Add(a, uint32(tC))) = iW
	i = c9
	goto aT
co:
	i = 0
	goto aT
kN:
	ty = Fn4493(m)
	a = m.M
	if ty != 0 {
		c9 = ty
		goto kL
	}
	goto co
cn:
	tx = Fn4590(m, 19637168, E)
	a = m.M
	if tx != 0 {
		iV = tx
		goto kK
	}
	goto co
kJ:
	if 536870907 < uint32(E) {
		goto kN
	}
	goto cn
aU:
	i0 = *(*int32)(unsafe.Add(a, _consts[10]))
	if i != 0 {
		goto kO
	}
	Ju = Fn907(m, i0, g)
	a = m.M
	i1 = Ju
cp:
	da = i1
	goto cm
kO:
	tV = 4
	Jv = *(*int32)(unsafe.Add(a, uint32(i+tV)))
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(Jv+87))))
	if Jw&tV == 0 {
		Jx = 0
		Jy = *(*int32)(unsafe.Add(a, _consts[43]))
		Fn4466(m, i0, Jy, 16900965)
		a = m.M
		i1 = Jx
		goto cp
	}
	Jz = Fn900(m, i0, g, i, 0)
	a = m.M
	i1 = Jz
	goto cp
aS:
	JC = *(*int32)(unsafe.Add(a, _consts[10]))
	JD = Fn1228(m, JC)
	a = m.M
	goto a
kP:
	JM = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if JM != 0 {
		goto kQ
	}
	JN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, JN, 16927231)
	a = m.M
	al = -1
	goto A
bo:
	uc = *(*int32)(unsafe.Add(a, uint32(t8)))
	if uc < 0 {
		goto kP
	}
	if uc <= dc {
		goto kR
	}
	JL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, JL, 16897631)
	a = m.M
	al = -1
	goto A
fV:
	ub = dd + 1
	if ub != i5 {
		dd = ub
		goto fU
	}
	goto bo
fW:
	fv = ua + 1
	if fv == 0 {
		goto kS
	}
	base.MemoryCopy(m, de, t9+dc, fv)
kS:
	JK = 0
	*(*uint8)(unsafe.Add(a, uint32(de+fv))) = uint8(JK)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = de
	*(*int32)(unsafe.Add(a, uint32(t6))) = de
	al = fv
	goto A
kR:
	*(*int32)(unsafe.Add(a, uint32(t8))) = -1
	ud = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = ud
	i5 = ud
	goto fT
kQ:
	ue = -1
	df = Fn6311(m, l0, l1, ue)
	a = m.M
	if df < 0 {
		ug = ue
		goto cq
	}
	if df == 0 {
		goto kT
	}
	uf = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(uf+df+-1))))
	if JO == 10 {
		goto kU
	}
kT:
	JP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, JP, 16927231)
	a = m.M
	al = -1
	goto A
cq:
	al = ug
	goto A
kU:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = df
	JQ = Fn6314(m, l1, uf, df, t6)
	a = m.M
	ug = JQ
	goto cq
fX:
	JS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	am = Fn3308(m, JS, al+-1, 0, 16795051, 0)
	a = m.M
	if am == 0 {
		goto a
	}
	uh = 0
	ui = b + 140
	uj = l1 + 88
	JT = *(*int32)(unsafe.Add(a, uint32(uj)))
	dg = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	uk = l1 + 100
	i6 = JT
kV:
	if i6 <= dg {
		goto cr
	}
	ul = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	dh = dg
kW:
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(ul+dh))))
	if JU != 10 {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dh + 1
	JV = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	um = dh - dg
	di = Fn2581(m, JV, um+2)
	a = m.M
	if di != 0 {
		goto kY
	}
	JW = Fn4493(m)
	a = m.M
	an = -1
K:
	if an < 0 {
		bv = uh
		goto L
	}
	if 1 < uint32(an) {
		goto kZ
	}
	ut = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ut {
		goto cs
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = uu
	if uu != 0 {
		goto cs
	}
	Fn2323(m, am)
	a = m.M
cs:
	J4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, J4, 16927231)
	a = m.M
	goto a
L:
	uG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < uG {
		goto ct
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = uH
	if uH != 0 {
		goto ct
	}
	Fn2323(m, am)
	a = m.M
ct:
	if bv == 0 {
		goto a
	}
	uI = 8
	bw = *(*int32)(unsafe.Add(a, uint32(l1+uI)))
	uJ = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	uK = bw + uI
	dm = *(*int32)(unsafe.Add(a, uint32(uK)))
	Kg = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	if dm != Kg {
		jb = dm
		uM = uJ
		goto k0
	}
	uL = int32(uint32(dm)>>3) + 6
	if uint32(dm^2147483647) < uint32(uL) {
		goto aW
	}
	i9 = uL + dm
	if 536870911 < uint32(i9) {
		goto aW
	}
	ja = Fn2581(m, uJ, i9<<2)
	a = m.M
	if ja == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bw+24))) = i9
	*(*int32)(unsafe.Add(a, uint32(bw+12))) = ja
	Kh = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	jb = Kh
	uM = ja
k0:
	*(*int32)(unsafe.Add(a, uint32(uK))) = jb + 1
	*(*int32)(unsafe.Add(a, uint32(uM+jb<<2))) = bv
	goto b
k1:
	JZ = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if JZ != 0 {
		goto k2
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, J0, 16927231)
	a = m.M
	an = -1
	goto K
cr:
	uo = *(*int32)(unsafe.Add(a, uint32(uk)))
	if uo < 0 {
		goto k1
	}
	if uo <= dg {
		goto k3
	}
	JY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, JY, 16897631)
	a = m.M
	an = -1
	goto K
kX:
	un = dh + 1
	if un != i6 {
		dh = un
		goto kW
	}
	goto cr
kY:
	fw = um + 1
	if fw == 0 {
		goto k4
	}
	base.MemoryCopy(m, di, ul+dg, fw)
k4:
	JX = 0
	*(*uint8)(unsafe.Add(a, uint32(di+fw))) = uint8(JX)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = di
	*(*int32)(unsafe.Add(a, uint32(ui))) = di
	an = fw
	goto K
k3:
	*(*int32)(unsafe.Add(a, uint32(uk))) = -1
	up = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = up
	i6 = up
	goto kV
k2:
	uq = -1
	dj = Fn6311(m, l0, l1, uq)
	a = m.M
	if dj < 0 {
		us = uq
		goto cu
	}
	if dj == 0 {
		goto k5
	}
	ur = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	J1 = int32(*(*uint8)(unsafe.Add(a, uint32(ur+dj+-1))))
	if J1 == 10 {
		goto k6
	}
k5:
	J2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, J2, 16927231)
	a = m.M
	an = -1
	goto K
cu:
	an = us
	goto K
k6:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dj
	J3 = Fn6314(m, l1, ur, dj, ui)
	a = m.M
	us = J3
	goto cu
kZ:
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dk = Fn3308(m, J5, an+-1, 0, 16795051, 0)
	a = m.M
	if dk == 0 {
		bv = uh
		goto L
	}
	uv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = uv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dk
	uw = b + 80
	J6 = m.G0
	l = J6 - 16
	m.G0 = l
	fx = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == uv {
		goto k7
	}
	uy = 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = uy
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1 | uy
	Ka = Fn2368(m, fx, l+12, 19712160, l+8)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if -1 < Ka {
		goto k8
	}
	if dl&1 != 0 {
		goto cv
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(dl)))
	uz = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = uz
	if uz != 0 {
		goto cv
	}
	Fn2323(m, dl)
	a = m.M
cv:
	i7 = 0
	fy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fy&1 != 0 {
		F = i7
		goto e
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(fy)))
	uA = Kc + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = uA
	if uA != 0 {
		F = i7
		goto e
	}
	Fn2323(m, fy)
	a = m.M
	F = i7
e:
	m.G0 = l + 16
	uE = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < uE {
		bv = F
		goto L
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = uF
	if uF != 0 {
		bv = F
		goto L
	}
	Fn2323(m, dk)
	a = m.M
	bv = F
	goto L
k7:
	ux = *(*int32)(unsafe.Add(a, uint32(fx+88)))
	if ux == 0 {
		goto k9
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(ux+4)))
	if J7 != 0 {
		F = 0
		goto e
	}
k9:
	J8 = 0
	J9 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, fx, J9, 16896653)
	a = m.M
	F = J8
	goto e
k8:
	Kd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = uw
	uB = -2
	i8 = Fn922(m, fx, Kd&uB, dl&uB, uw)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fz&1 != 0 {
		goto cw
	}
	Ke = *(*int32)(unsafe.Add(a, uint32(fz)))
	uC = Ke + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = uC
	if uC != 0 {
		goto cw
	}
	Fn2323(m, fz)
	a = m.M
cw:
	fA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fA&1 != 0 {
		F = i8
		goto e
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(fA)))
	uD = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = uD
	if uD != 0 {
		F = i8
		goto e
	}
	Fn2323(m, fA)
	a = m.M
	F = i8
	goto e
aW:
	Ki = *(*int32)(unsafe.Add(a, _consts[10]))
	Kj = Fn1228(m, Ki)
	a = m.M
	goto a
fQ:
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(uO))) = jd
	uR = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	n = *(*int32)(unsafe.Add(a, uint32(uR+jd<<2)))
	if n == 0 {
		goto a
	}
	if uP < jd {
		goto la
	}
	Km = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Kn = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	if Kn != 0 {
		goto lb
	}
	uS = 16782541
lc:
	Fn4467(m, Km, uS)
	a = m.M
ld:
	uU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < uU {
		goto a
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = uV
	if uV != 0 {
		goto a
	}
	Fn2323(m, n)
	a = m.M
	goto a
fR:
	uQ = 16921148
	goto fS
le:
	Ko = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if Ko != 19646544 {
		goto lf
	}
	Kp = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if Kp == 19646544 {
		goto lg
	}
lf:
	Kq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Kq, 16835145)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < uW {
		goto cx
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = uX
	if uX != 0 {
		goto cx
	}
	Fn2323(m, n)
	a = m.M
cx:
	uY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < uY {
		goto a
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = uZ
	if uZ != 0 {
		goto a
	}
	Fn2323(m, P)
	a = m.M
	goto a
la:
	uT = jc + -2
	*(*int32)(unsafe.Add(a, uint32(bx+8))) = uT
	P = *(*int32)(unsafe.Add(a, uint32(uR+uT<<2)))
	if P != 0 {
		goto le
	}
	goto ld
lb:
	uS = 16921148
	goto lc
lg:
	u0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	u1 = b + 96
	Kr = m.G0
	o = Kr - 16
	m.G0 = o
	fB = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == u0 {
		goto lh
	}
	u3 = 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u3
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l1 | u3
	Kv = Fn2368(m, fB, o+12, 19712160, o+8)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if -1 < Kv {
		goto li
	}
	if dn&1 != 0 {
		goto cy
	}
	Kw = *(*int32)(unsafe.Add(a, uint32(dn)))
	u4 = Kw + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = u4
	if u4 != 0 {
		goto cy
	}
	Fn2323(m, dn)
	a = m.M
cy:
	je = 0
	fC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fC&1 != 0 {
		Q = je
		goto f
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(fC)))
	u5 = Kx + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = u5
	if u5 != 0 {
		Q = je
		goto f
	}
	Fn2323(m, fC)
	a = m.M
	Q = je
f:
	m.G0 = o + 16
	u9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u9 {
		goto cz
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = va
	if va != 0 {
		goto cz
	}
	Fn2323(m, n)
	a = m.M
cz:
	vb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < vb {
		goto cA
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = vc
	if vc != 0 {
		goto cA
	}
	Fn2323(m, P)
	a = m.M
cA:
	if Q == 0 {
		goto a
	}
	vd = 8
	by = *(*int32)(unsafe.Add(a, uint32(l1+vd)))
	ve = *(*int32)(unsafe.Add(a, uint32(by+12)))
	vf = by + vd
	do = *(*int32)(unsafe.Add(a, uint32(vf)))
	KB = *(*int32)(unsafe.Add(a, uint32(by+24)))
	if do != KB {
		vh = ve
		ji = do
		goto lj
	}
	vg = int32(uint32(do)>>3) + 6
	if uint32(do^2147483647) < uint32(vg) {
		goto ai
	}
	jg = vg + do
	if 536870911 < uint32(jg) {
		goto ai
	}
	jh = Fn2581(m, ve, jg<<2)
	a = m.M
	if jh == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(by+24))) = jg
	*(*int32)(unsafe.Add(a, uint32(by+12))) = jh
	KC = *(*int32)(unsafe.Add(a, uint32(by+8)))
	vh = jh
	ji = KC
lj:
	*(*int32)(unsafe.Add(a, uint32(vf))) = ji + 1
	*(*int32)(unsafe.Add(a, uint32(vh+ji<<2))) = Q
	goto b
lh:
	u2 = *(*int32)(unsafe.Add(a, uint32(fB+88)))
	if u2 == 0 {
		goto lk
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(u2+4)))
	if Ks != 0 {
		Q = 0
		goto f
	}
lk:
	Kt = 0
	Ku = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, fB, Ku, 16896653)
	a = m.M
	Q = Kt
	goto f
li:
	Ky = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u1
	u6 = -2
	jf = Fn922(m, fB, Ky&u6, dn&u6, u1)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fD&1 != 0 {
		goto cB
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(fD)))
	u7 = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = u7
	if u7 != 0 {
		goto cB
	}
	Fn2323(m, fD)
	a = m.M
cB:
	fE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fE&1 != 0 {
		Q = jf
		goto f
	}
	KA = *(*int32)(unsafe.Add(a, uint32(fE)))
	u8 = KA + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = u8
	if u8 != 0 {
		Q = jf
		goto f
	}
	Fn2323(m, fE)
	a = m.M
	Q = jf
	goto f
fN:
	KH = Fn6305(m, l0, l1, vj)
	a = m.M
	if 0 <= KH {
		goto b
	}
	goto a
fO:
	vk = 16921148
	goto fP
fM:
	fF = vn + -1
	*(*int32)(unsafe.Add(a, uint32(vm))) = fF
	vo = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	vp = 0
	*(*int32)(unsafe.Add(a, uint32(vo+16))) = base.B2i32(fF != vp)
	KJ = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	vq = KJ + fF<<2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	if fF == vp {
		vs = vl
		goto ll
	}
	KK = *(*int32)(unsafe.Add(a, uint32(vq+-4)))
	vs = KK
ll:
	*(*int32)(unsafe.Add(a, uint32(vo+20))) = vs
	if vr < 0 {
		goto a
	}
	KL = Fn6305(m, l0, l1, vr)
	a = m.M
	if 0 <= KL {
		goto b
	}
	goto a
fJ:
	if vu < jk {
		goto lm
	}
	KO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	KP = *(*int32)(unsafe.Add(a, uint32(bz+16)))
	if KP != 0 {
		goto ln
	}
	vw = 16782541
lo:
	Fn4467(m, KO, vw)
	a = m.M
	goto a
fK:
	vv = 16921148
	goto fL
lm:
	vx = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bz+8))) = vx
	KQ = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	vy = KQ + vx<<2
	d = *(*int32)(unsafe.Add(a, uint32(vy)))
	if d == 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(vy+-4)))
	KR = Fn2340(m, jl, 19703548, b+140)
	a = m.M
	if -1 < KR {
		goto lp
	}
	vz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < vz {
		goto a
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = vA
	if vA != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
ln:
	vw = 16921148
	goto lo
lp:
	vB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if vB == 0 {
		goto lq
	}
	fG = Fn903(m, vB, d)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < vC {
		goto cC
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = vD
	if vD != 0 {
		goto cC
	}
	Fn2323(m, d)
	a = m.M
cC:
	jm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	vE = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < vE {
		goto cD
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = vF
	if vF != 0 {
		goto cD
	}
	Fn2323(m, jm)
	a = m.M
cD:
	if fG == 0 {
		goto a
	}
	vG = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < vG {
		goto b
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = vH
	if vH != 0 {
		goto b
	}
	Fn2323(m, fG)
	a = m.M
	goto b
lq:
	vI = 0
	vJ = 4
	KS = *(*int32)(unsafe.Add(a, uint32(d+vJ)))
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(KS+87))))
	if KT&vJ != 0 {
		goto lr
	}
	s = d
	t = vI
U:
	if s == 19619644 {
		goto V
	}
	KV = *(*int32)(unsafe.Add(a, uint32(s+4)))
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(KV+87))))
	if KW&32 != 0 {
		goto ls
	}
	KX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, KX, 16779297)
	a = m.M
	d5 = 1
	goto w
lr:
	KU = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if KU != 2 {
		s = d
		t = vI
		goto U
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d+20)))
	dq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	vK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < vK {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = vK + 1
lt:
	vL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < vL {
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = vL + 1
lu:
	vM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < vM {
		s = dq
		t = dp
		goto U
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = vN
	if vN != 0 {
		s = dq
		t = dp
		goto U
	}
	Fn2323(m, d)
	a = m.M
	s = dq
	t = dp
	goto U
V:
	if t == 0 {
		goto cE
	}
	K9 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	La = int32(*(*uint8)(unsafe.Add(a, uint32(K9+87))))
	if La&32 != 0 {
		goto lv
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Lb, 16779292)
	a = m.M
	d5 = 1
	goto w
ls:
	ao = Fn2349(m, jl, 19700032)
	a = m.M
	if ao == 0 {
		goto Q
	}
	vO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vO
	KY = Fn1938(m, s, b+148, b+156, b+152, vO)
	a = m.M
	if KY == 0 {
		goto cF
	}
lw:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	vP = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < vP {
		jo = jn
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(jn))) = vP + 1
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jo = KZ
lx:
	K0 = *(*int32)(unsafe.Add(a, uint32(jo+4)))
	if K0 != 19646544 {
		vR = jo
		goto ly
	}
	K1 = 0
	K2 = *(*int32)(unsafe.Add(a, _consts[3]))
	vQ = b + 156
	K3 = *(*int32)(unsafe.Add(a, uint32(vQ)))
	K4 = Fn3312(m, K2, K3, K1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vQ))) = K4
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	vR = K5
ly:
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	K7 = Fn512(m, ao, vR, K6)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if -1 < K7 {
		goto lz
	}
	if 1073741823 < fH {
		goto cG
	}
	vS = fH + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = vS
	if vS != 0 {
		goto cG
	}
	Fn2323(m, dr)
	a = m.M
cG:
	vT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < vT {
		goto Q
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = vU
	if vU != 0 {
		goto Q
	}
	Fn2323(m, ao)
	a = m.M
	goto Q
cF:
	vW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < vW {
		goto V
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = vX
	if vX != 0 {
		goto V
	}
	Fn2323(m, ao)
	a = m.M
	goto V
lz:
	if 1073741823 < fH {
		goto cH
	}
	vV = fH + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = vV
	if vV != 0 {
		goto cH
	}
	Fn2323(m, dr)
	a = m.M
cH:
	K8 = Fn1938(m, s, b+148, b+156, b+152, 0)
	a = m.M
	if K8 != 0 {
		goto lw
	}
	goto cF
cE:
	d5 = 0
	goto w
lv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
lA:
	Lc = Fn1938(m, t, b+148, b+156, b+152, 0)
	a = m.M
	if Lc == 0 {
		goto cE
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Le = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Lf = Fn2355(m, jl, Ld, Le)
	a = m.M
	if -1 < Lf {
		goto lA
	}
	d5 = 1
	goto w
fG:
	v0 = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	jq = *(*int32)(unsafe.Add(a, uint32(v0+jp<<2+-4)))
	v1 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < v1 {
		js = v0
		bA = ds
		bB = jp
		goto lB
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = v1 + 1
	v2 = 8
	jr = *(*int32)(unsafe.Add(a, uint32(l1+v2)))
	Lj = *(*int32)(unsafe.Add(a, uint32(jr+12)))
	Lk = *(*int32)(unsafe.Add(a, uint32(jr+v2)))
	js = Lj
	bA = jr
	bB = Lk
lB:
	Ll = *(*int32)(unsafe.Add(a, uint32(bA+24)))
	if bB != Ll {
		v4 = js
		jv = bB
		goto lC
	}
	v3 = int32(uint32(bB)>>3) + 6
	if uint32(bB^2147483647) < uint32(v3) {
		goto ah
	}
	jt = v3 + bB
	if 536870911 < uint32(jt) {
		goto ah
	}
	ju = Fn2581(m, js, jt<<2)
	a = m.M
	if ju == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bA+24))) = jt
	*(*int32)(unsafe.Add(a, uint32(bA+12))) = ju
	Lm = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	v4 = ju
	jv = Lm
lC:
	*(*int32)(unsafe.Add(a, uint32(bA+8))) = jv + 1
	*(*int32)(unsafe.Add(a, uint32(v4+jv<<2))) = jq
	goto b
fH:
	vZ = 16921148
	goto fI
fz:
	jx = b + 140
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(jx))) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if dt <= 2147483646 {
		goto lD
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Lp, 17013340)
	a = m.M
	aJ = -1
o:
	if aJ < 0 {
		goto a
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	v9 = Lw
	goto fA
lD:
	v6 = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if v6 < 0 {
		goto cI
	}
	if v6 <= dt {
		goto lE
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Lq, 16897631)
	a = m.M
	aJ = -1
	goto o
cI:
	Ls = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Ls != 0 {
		goto lF
	}
	Lt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Lt, 16927231)
	a = m.M
	aJ = -1
	goto o
lE:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	v7 = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = v7
	if v7-dt < aI {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dt + aI
	Lr = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = Lr + dt
	aJ = aI
	goto o
lF:
	v8 = Fn6311(m, l0, l1, aI)
	a = m.M
	if !(0 <= v8) {
		aJ = -1
		goto o
	}
	if !(uint32(aI) <= uint32(v8)) {
		Lu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, Lu, 16927231)
		a = m.M
		aJ = -1
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aI
	Lv = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = Lv
	aJ = aI
	goto o
bm:
	aK = 0
	goto au
bl:
	LH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	LI = Fn4454(m, LH, 16913826, G)
	a = m.M
	goto bm
fC:
	we = Fn1956(m, wb, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = we
	jz = we
	goto fD
av:
	LL = *(*int32)(unsafe.Add(a, _consts[10]))
	LM = Fn1228(m, LL)
	a = m.M
	goto a
fs:
	jE = b + 140
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(jE))) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if dv <= 2147483643 {
		goto lG
	}
	LP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, LP, 17013340)
	a = m.M
	aM = -1
p:
	if aM < 0 {
		goto a
	}
	LW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	wr = LW
	goto ft
lG:
	wo = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if wo < 0 {
		goto cJ
	}
	if wo <= dv {
		goto lH
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, LQ, 16897631)
	a = m.M
	aM = -1
	goto p
cJ:
	LS = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if LS != 0 {
		goto lI
	}
	LT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, LT, 16927231)
	a = m.M
	aM = -1
	goto p
lH:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	wp = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = wp
	if wp-dv < aL {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dv + aL
	LR = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = LR + dv
	aM = aL
	goto p
lI:
	wq = Fn6311(m, l0, l1, aL)
	a = m.M
	if !(0 <= wq) {
		aM = -1
		goto p
	}
	if !(uint32(aL) <= uint32(wq)) {
		LU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, LU, 16927231)
		a = m.M
		aM = -1
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aL
	LV = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = LV
	aM = aL
	goto p
bj:
	aN = 0
	goto as
bi:
	Ma = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	Mb = Fn4454(m, Ma, 16913826, H)
	a = m.M
	goto bj
fv:
	wx = Fn1956(m, wu, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = wx
	jG = wx
	goto fw
at:
	Me = *(*int32)(unsafe.Add(a, _consts[10]))
	Mf = Fn1228(m, Me)
	a = m.M
	goto a
lJ:
	Mm = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Mm != 0 {
		goto lK
	}
	Mn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Mn, 16927231)
	a = m.M
	aO = -1
	goto z
bh:
	wM = *(*int32)(unsafe.Add(a, uint32(wI)))
	if wM < 0 {
		goto lJ
	}
	if wM <= dx {
		goto lL
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Ml, 16897631)
	a = m.M
	aO = -1
	goto z
fp:
	wL = dy + 1
	if wL != jK {
		dy = wL
		goto fo
	}
	goto bh
fq:
	fK = wK + 1
	if fK == 0 {
		goto lM
	}
	base.MemoryCopy(m, dz, wJ+dx, fK)
lM:
	Mk = 0
	*(*uint8)(unsafe.Add(a, uint32(dz+fK))) = uint8(Mk)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = dz
	*(*int32)(unsafe.Add(a, uint32(wG))) = dz
	aO = fK
	goto z
lL:
	*(*int32)(unsafe.Add(a, uint32(wI))) = -1
	wN = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wN
	jK = wN
	goto fn
lK:
	wO = -1
	dA = Fn6311(m, l0, l1, wO)
	a = m.M
	if dA < 0 {
		wQ = wO
		goto cK
	}
	if dA == 0 {
		goto lN
	}
	wP = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(wP+dA+-1))))
	if Mo == 10 {
		goto lO
	}
lN:
	Mp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Mp, 16927231)
	a = m.M
	aO = -1
	goto z
cK:
	aO = wQ
	goto z
lO:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dA
	Mq = Fn6314(m, l1, wP, dA, wG)
	a = m.M
	wQ = Mq
	goto cK
fr:
	Ms = *(*int32)(unsafe.Add(a, uint32(b)+140))
	wR = 0
	R = Fn1831(m, Ms, wR, 10)
	a = m.M
	if R == wR {
		goto a
	}
	if R != 0 {
		goto lP
	}
	Fn4503(m, 16937622, 714)
	a = m.M
cL:
	wZ = -1
lQ:
	S = wZ
cM:
	w0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < w0 {
		goto cN
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = w1
	if w1 != 0 {
		goto cN
	}
	Fn2323(m, R)
	a = m.M
cN:
	if S != -1 {
		goto lR
	}
	w2 = 0
	MA = *(*int32)(unsafe.Add(a, _consts[10]))
	w3 = *(*int32)(unsafe.Add(a, uint32(MA+88)))
	if w3 == w2 {
		w4 = w2
		goto lS
	}
	MB = *(*int32)(unsafe.Add(a, uint32(w3+4)))
	w4 = MB
lS:
	if w4 != 0 {
		goto a
	}
lR:
	MC = m.G0
	w5 = 16
	I = MC - w5
	m.G0 = I
	MD = *(*int32)(unsafe.Add(a, uint32(l1+w5)))
	if uint32(MD) <= uint32(S) {
		goto lT
	}
	ME = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jN = *(*int32)(unsafe.Add(a, uint32(ME+S<<2)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = jN
	if jN != 0 {
		aP = jN
		goto aX
	}
lT:
	MF = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if MF == 0 {
		goto cO
	}
	bI = Fn1787(m, S)
	a = m.M
	if bI == 0 {
		goto cP
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	MG = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(MG) <= uint32(S) {
		goto lU
	}
	w7 = 12
	MH = Fn1979(m, w6, bI, I+w7)
	a = m.M
	MI = *(*int32)(unsafe.Add(a, uint32(l1+w7)))
	w8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(MI+S<<2))) = w8
	jO = w8
lV:
	xa = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < xa {
		fN = jO
		goto cQ
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = xb
	if xb != 0 {
		fN = jO
		goto cQ
	}
	Fn2323(m, bI)
	a = m.M
	MJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fN = MJ
cQ:
	if fN != 0 {
		aP = fN
		goto aX
	}
	MK = Fn4469(m)
	a = m.M
	if MK == 0 {
		goto cO
	}
	ML = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aP = ML
aX:
	m.G0 = I + 16
	if aP == 0 {
		goto a
	}
	xc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < xc {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = xc + 1
lW:
	xd = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+xd)))
	xe = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	xf = bJ + xd
	dB = *(*int32)(unsafe.Add(a, uint32(xf)))
	MO = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	if dB != MO {
		jR = dB
		xh = xe
		goto lX
	}
	xg = int32(uint32(dB)>>3) + 6
	if uint32(dB^2147483647) < uint32(xg) {
		goto aY
	}
	jP = xg + dB
	if 536870911 < uint32(jP) {
		goto aY
	}
	jQ = Fn2581(m, xe, jP<<2)
	a = m.M
	if jQ == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bJ+24))) = jP
	*(*int32)(unsafe.Add(a, uint32(bJ+12))) = jQ
	MP = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	jR = MP
	xh = jQ
lX:
	*(*int32)(unsafe.Add(a, uint32(xf))) = jR + 1
	*(*int32)(unsafe.Add(a, uint32(xh+jR<<2))) = aP
	goto b
lP:
	Mt = *(*int32)(unsafe.Add(a, uint32(R+4)))
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(Mt+87))))
	if Mu&1 == 0 {
		Mv = *(*int32)(unsafe.Add(a, _consts[43]))
		Fn4467(m, Mv, 16928100)
		a = m.M
		goto cL
	}
	fL = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if !(15 < uint32(fL)) {
		Mw = *(*int32)(unsafe.Add(a, uint32(R+12)))
		S = Mw * (1 - fL&3)
		goto cM
	}
	wS = 3
	wT = int32(uint32(fL) >> (uint(wS) % 32))
	wU = fL & wS
	wV = wT<<2 + R
	Mx = *(*int32)(unsafe.Add(a, uint32(wV+8)))
	jL = Mx
	jM = wV + 4
	wW = wT + -1
lY:
	if 3 < uint32(jL) {
		goto aZ
	}
	My = *(*int32)(unsafe.Add(a, uint32(jM)))
	fM = My | jL<<30
	wX = wW + -1
	if 0 < wX {
		jL = fM
		jM = jM + -4
		wW = wX
		goto lY
	}
	if fM < 0 {
		goto lZ
	}
	S = fM * (1 - wU)
	goto cM
aZ:
	Mz = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Mz, 16800745)
	a = m.M
	goto cL
lZ:
	if uint32(wU) < 2 {
		goto aZ
	}
	wY = -2147483648
	if fM == wY {
		wZ = wY
		goto lQ
	}
	goto aZ
cP:
	aP = 0
	goto aX
cO:
	MM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = S
	MN = Fn4454(m, MM, 16913826, I)
	a = m.M
	goto cP
lU:
	w9 = Fn1956(m, w6, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = w9
	jO = w9
	goto lV
aY:
	MQ = *(*int32)(unsafe.Add(a, _consts[10]))
	MR = Fn1228(m, MQ)
	a = m.M
	goto a
fl:
	jT = jS<<1 + 20
	if 536870911 < uint32(jT) {
		goto bb
	}
	xi = l1 + 136
	MU = *(*int32)(unsafe.Add(a, uint32(xi)))
	jU = Fn2581(m, MU, jT<<2)
	a = m.M
	if jU == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l1+144))) = jT
	*(*int32)(unsafe.Add(a, uint32(xi))) = jU
	MV = *(*int32)(unsafe.Add(a, uint32(l1+140)))
	xj = jU
	jV = MV
	goto fm
fg:
	jY = b + 140
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if dC <= 2147483646 {
		goto l0
	}
	MY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, MY, 17013340)
	a = m.M
	aR = -1
q:
	if aR < 0 {
		goto a
	}
	goto fh
l0:
	xo = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if xo < 0 {
		goto cR
	}
	if xo <= dC {
		goto l1
	}
	MZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, MZ, 16897631)
	a = m.M
	aR = -1
	goto q
cR:
	M1 = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if M1 != 0 {
		goto l2
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, M2, 16927231)
	a = m.M
	aR = -1
	goto q
l1:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	xp = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = xp
	if xp-dC < aQ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dC + aQ
	M0 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = M0 + dC
	aR = aQ
	goto q
l2:
	xq = Fn6311(m, l0, l1, aQ)
	a = m.M
	if !(0 <= xq) {
		aR = -1
		goto q
	}
	if !(uint32(aQ) <= uint32(xq)) {
		M3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, M3, 16927231)
		a = m.M
		aR = -1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aQ
	M4 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = M4
	aR = aQ
	goto q
fi:
	M8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(M8))))
	M9 = *(*int32)(unsafe.Add(a, uint32(fO+12)))
	fP = *(*int32)(unsafe.Add(a, uint32(M9+xs<<2+-4)))
	Na = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(Na) <= uint32(bK) {
		goto l3
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	j0 = Nb
l4:
	xE = bK << 2
	fR = *(*int32)(unsafe.Add(a, uint32(j0+xE)))
	xF = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < xF {
		xG = j0
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = xF + 1
	Ni = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	xG = Ni
l5:
	*(*int32)(unsafe.Add(a, uint32(xG+xE))) = fP
	if fR == 0 {
		goto l6
	}
	xH = 0
	xI = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < xI {
		j1 = xH
		goto a0
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = xJ
	if xJ != 0 {
		j1 = xH
		goto a0
	}
	Fn2323(m, fR)
	a = m.M
	bL = 0
M:
	if 0 <= bL {
		goto b
	}
	goto a
fj:
	xt = 16921148
	goto fk
l3:
	Nc = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if uint32(bK) <= uint32(Nc<<1) {
		goto l7
	}
	xu = l1 + 24
	Nd = *(*int32)(unsafe.Add(a, uint32(xu)))
	if Nd != 0 {
		goto cS
	}
	xv = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xu))) = xv
	if xv != 0 {
		goto cS
	}
	bL = -1
	goto M
l7:
	jZ = bK << 1
	if 536870911 < uint32(jZ) {
		goto l8
	}
	xy = l1 + 12
	Ng = *(*int32)(unsafe.Add(a, uint32(xy)))
	xz = bK << 3
	fQ = Fn2581(m, Ng, xz)
	a = m.M
	if fQ != 0 {
		goto l9
	}
l8:
	Nh = Fn4493(m)
	a = m.M
	bL = -1
	goto M
cS:
	dD = Fn1787(m, bK)
	a = m.M
	if dD == 0 {
		bL = -1
		goto M
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	Nf = Fn1964(m, Ne, dD, fP)
	a = m.M
	xw = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < xw {
		goto cT
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = xx
	if xx != 0 {
		goto cT
	}
	Fn2323(m, dD)
	a = m.M
cT:
	bL = Nf >> 31
	goto M
l9:
	*(*int32)(unsafe.Add(a, uint32(xy))) = fQ
	xA = l1 + 16
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	if uint32(jZ) <= uint32(xB) {
		goto cU
	}
	xC = xB << 2
	xD = xz - xC
	if xD == 0 {
		goto cU
	}
	base.MemoryFill(m, fQ+xC, int32(0), xD)
cU:
	*(*int32)(unsafe.Add(a, uint32(xA))) = jZ
	j0 = fQ
	goto l4
a0:
	bL = j1
	goto M
l6:
	xK = l1 + 20
	Nj = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = Nj + 1
	j1 = 0
	goto a0
fb:
	j3 = b + 140
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(j3))) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if dE <= 2147483643 {
		goto ma
	}
	Nm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Nm, 17013340)
	a = m.M
	aT = -1
r:
	if aT < 0 {
		goto a
	}
	goto fc
ma:
	xM = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if xM < 0 {
		goto cV
	}
	if xM <= dE {
		goto mb
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Nn, 16897631)
	a = m.M
	aT = -1
	goto r
cV:
	Np = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Np != 0 {
		goto mc
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Nq, 16927231)
	a = m.M
	aT = -1
	goto r
mb:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	xN = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = xN
	if xN-dE < aS {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dE + aS
	No = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = No + dE
	aT = aS
	goto r
mc:
	xO = Fn6311(m, l0, l1, aS)
	a = m.M
	if !(0 <= xO) {
		aT = -1
		goto r
	}
	if !(uint32(aS) <= uint32(xO)) {
		Nr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, Nr, 16927231)
		a = m.M
		aT = -1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aS
	Ns = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = Ns
	aT = aS
	goto r
fd:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(fT+3))))
	xS = Nw << 24
	if -1 < xS {
		goto md
	}
	Nx = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, Nx, 16789630)
	a = m.M
	goto a
fe:
	xR = 16921148
	goto ff
md:
	xT = 2
	Ny = int32(*(*uint8)(unsafe.Add(a, uint32(fT+xT))))
	xU = 16
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	NA = int32(*(*uint8)(unsafe.Add(a, uint32(fT+1))))
	bM = Ny<<(uint(xU)%32) | Nz | NA<<8 | xS
	NB = *(*int32)(unsafe.Add(a, uint32(fS+12)))
	fU = *(*int32)(unsafe.Add(a, uint32(NB+xQ<<(uint(xT)%32)+-4)))
	NC = *(*int32)(unsafe.Add(a, uint32(l1+xU)))
	if uint32(NC) <= uint32(bM) {
		goto me
	}
	ND = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	j5 = ND
mf:
	x5 = bM << 2
	fW = *(*int32)(unsafe.Add(a, uint32(j5+x5)))
	x6 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < x6 {
		x7 = j5
		goto mg
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = x6 + 1
	NK = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	x7 = NK
mg:
	*(*int32)(unsafe.Add(a, uint32(x7+x5))) = fU
	if fW == 0 {
		goto mh
	}
	x8 = 0
	x9 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < x9 {
		j6 = x8
		goto a1
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = ya
	if ya != 0 {
		j6 = x8
		goto a1
	}
	Fn2323(m, fW)
	a = m.M
	bN = 0
N:
	if 0 <= bN {
		goto b
	}
	goto a
me:
	NE = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if uint32(bM) <= uint32(NE<<1) {
		goto mi
	}
	xV = l1 + 24
	NF = *(*int32)(unsafe.Add(a, uint32(xV)))
	if NF != 0 {
		goto cW
	}
	xW = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xV))) = xW
	if xW != 0 {
		goto cW
	}
	bN = -1
	goto N
mi:
	j4 = bM << 1
	if 536870911 < uint32(j4) {
		goto mj
	}
	xZ = l1 + 12
	NI = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x0 = bM << 3
	fV = Fn2581(m, NI, x0)
	a = m.M
	if fV != 0 {
		goto mk
	}
mj:
	NJ = Fn4493(m)
	a = m.M
	bN = -1
	goto N
cW:
	dF = Fn1787(m, bM)
	a = m.M
	if dF == 0 {
		bN = -1
		goto N
	}
	NG = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	NH = Fn1964(m, NG, dF, fU)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < xX {
		goto cX
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = xY
	if xY != 0 {
		goto cX
	}
	Fn2323(m, dF)
	a = m.M
cX:
	bN = NH >> 31
	goto N
mk:
	*(*int32)(unsafe.Add(a, uint32(xZ))) = fV
	x1 = l1 + 16
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	if uint32(j4) <= uint32(x2) {
		goto cY
	}
	x3 = x2 << 2
	x4 = x0 - x3
	if x4 == 0 {
		goto cY
	}
	base.MemoryFill(m, fV+x3, int32(0), x4)
cY:
	*(*int32)(unsafe.Add(a, uint32(x1))) = j4
	j5 = fV
	goto mf
a1:
	bN = j6
	goto N
mh:
	yb = l1 + 20
	NL = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(yb))) = NL + 1
	j6 = 0
	goto a1
ml:
	NS = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if NS != 0 {
		goto mm
	}
	NT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, NT, 16927231)
	a = m.M
	aU = -1
	goto y
bg:
	yi = *(*int32)(unsafe.Add(a, uint32(ye)))
	if yi < 0 {
		goto ml
	}
	if yi <= dG {
		goto mn
	}
	NR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, NR, 16897631)
	a = m.M
	aU = -1
	goto y
e8:
	yh = dH + 1
	if yh != j7 {
		dH = yh
		goto e7
	}
	goto bg
e9:
	fX = yg + 1
	if fX == 0 {
		goto mo
	}
	base.MemoryCopy(m, dI, yf+dG, fX)
mo:
	NQ = 0
	*(*uint8)(unsafe.Add(a, uint32(dI+fX))) = uint8(NQ)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = dI
	*(*int32)(unsafe.Add(a, uint32(yc))) = dI
	aU = fX
	goto y
mn:
	*(*int32)(unsafe.Add(a, uint32(ye))) = -1
	yj = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(yd))) = yj
	j7 = yj
	goto e6
mm:
	yk = -1
	dJ = Fn6311(m, l0, l1, yk)
	a = m.M
	if dJ < 0 {
		ym = yk
		goto cZ
	}
	if dJ == 0 {
		goto mp
	}
	yl = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(yl+dJ+-1))))
	if NU == 10 {
		goto mq
	}
mp:
	NV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, NV, 16927231)
	a = m.M
	aU = -1
	goto y
cZ:
	aU = ym
	goto y
mq:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dJ
	NW = Fn6314(m, l1, yl, dJ, yc)
	a = m.M
	ym = NW
	goto cZ
fa:
	yn = 8
	fY = *(*int32)(unsafe.Add(a, uint32(l1+yn)))
	yo = *(*int32)(unsafe.Add(a, uint32(fY+yn)))
	NY = *(*int32)(unsafe.Add(a, uint32(fY+20)))
	if NY < yo {
		goto mr
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N0 = *(*int32)(unsafe.Add(a, uint32(fY+16)))
	if N0 != 0 {
		goto ms
	}
	yp = 16782541
mt:
	Fn4467(m, NZ, yp)
	a = m.M
	goto a
mr:
	N1 = *(*int32)(unsafe.Add(a, uint32(fY+12)))
	fZ = *(*int32)(unsafe.Add(a, uint32(N1+yo<<2+-4)))
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	yq = 0
	T = Fn1831(m, N2, yq, 10)
	a = m.M
	if T == yq {
		goto a
	}
	if T != 0 {
		goto mu
	}
	Fn4503(m, 16937622, 714)
	a = m.M
c0:
	yy = -1
mv:
	U = yy
c1:
	yz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < yz {
		goto c2
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = yA
	if yA != 0 {
		goto c2
	}
	Fn2323(m, T)
	a = m.M
c2:
	if -1 < U {
		goto mw
	}
	yB = 0
	Oa = *(*int32)(unsafe.Add(a, _consts[10]))
	yC = *(*int32)(unsafe.Add(a, uint32(Oa+88)))
	if yC == yB {
		yD = yB
		goto mx
	}
	Ob = *(*int32)(unsafe.Add(a, uint32(yC+4)))
	yD = Ob
mx:
	if yD != 0 {
		goto a
	}
	Oc = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, Oc, 16789660)
	a = m.M
	goto a
ms:
	yp = 16921148
	goto mt
mu:
	N3 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	N4 = int32(*(*uint8)(unsafe.Add(a, uint32(N3+87))))
	if N4&1 == 0 {
		N5 = *(*int32)(unsafe.Add(a, _consts[43]))
		Fn4467(m, N5, 16928100)
		a = m.M
		goto c0
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if !(15 < uint32(f0)) {
		N6 = *(*int32)(unsafe.Add(a, uint32(T+12)))
		U = N6 * (1 - f0&3)
		goto c1
	}
	yr = 3
	ys = int32(uint32(f0) >> (uint(yr) % 32))
	yt = f0 & yr
	yu = ys<<2 + T
	N7 = *(*int32)(unsafe.Add(a, uint32(yu+8)))
	j8 = N7
	j9 = yu + 4
	yv = ys + -1
my:
	if 3 < uint32(j8) {
		goto a2
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(j9)))
	f1 = N8 | j8<<30
	yw = yv + -1
	if 0 < yw {
		j8 = f1
		j9 = j9 + -4
		yv = yw
		goto my
	}
	if f1 < 0 {
		goto mz
	}
	U = f1 * (1 - yt)
	goto c1
a2:
	N9 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, N9, 16800745)
	a = m.M
	goto c0
mz:
	if uint32(yt) < 2 {
		goto a2
	}
	yx = -2147483648
	if f1 == yx {
		yy = yx
		goto mv
	}
	goto a2
mw:
	Od = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(Od) <= uint32(U) {
		goto mA
	}
	Oe = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	kb = Oe
mB:
	yO = U << 2
	f3 = *(*int32)(unsafe.Add(a, uint32(kb+yO)))
	yP = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < yP {
		yQ = kb
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = yP + 1
	Ol = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	yQ = Ol
mC:
	*(*int32)(unsafe.Add(a, uint32(yQ+yO))) = fZ
	if f3 == 0 {
		goto mD
	}
	yR = 0
	yS = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < yS {
		kc = yR
		goto a3
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = yT
	if yT != 0 {
		kc = yR
		goto a3
	}
	Fn2323(m, f3)
	a = m.M
	bO = 0
O:
	if 0 <= bO {
		goto b
	}
	goto a
mA:
	Of = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if uint32(U) <= uint32(Of<<1) {
		goto mE
	}
	yE = l1 + 24
	Og = *(*int32)(unsafe.Add(a, uint32(yE)))
	if Og != 0 {
		goto c3
	}
	yF = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yE))) = yF
	if yF != 0 {
		goto c3
	}
	bO = -1
	goto O
mE:
	ka = U << 1
	if 536870911 < uint32(ka) {
		goto mF
	}
	yI = l1 + 12
	Oj = *(*int32)(unsafe.Add(a, uint32(yI)))
	yJ = U << 3
	f2 = Fn2581(m, Oj, yJ)
	a = m.M
	if f2 != 0 {
		goto mG
	}
mF:
	Ok = Fn4493(m)
	a = m.M
	bO = -1
	goto O
c3:
	dK = Fn1787(m, U)
	a = m.M
	if dK == 0 {
		bO = -1
		goto O
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	Oi = Fn1964(m, Oh, dK, fZ)
	a = m.M
	yG = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < yG {
		goto c4
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = yH
	if yH != 0 {
		goto c4
	}
	Fn2323(m, dK)
	a = m.M
c4:
	bO = Oi >> 31
	goto O
mG:
	*(*int32)(unsafe.Add(a, uint32(yI))) = f2
	yK = l1 + 16
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	if uint32(ka) <= uint32(yL) {
		goto c5
	}
	yM = yL << 2
	yN = yJ - yM
	if yN == 0 {
		goto c5
	}
	base.MemoryFill(m, f2+yM, int32(0), yN)
c5:
	*(*int32)(unsafe.Add(a, uint32(yK))) = ka
	kb = f2
	goto mB
a3:
	bO = kc
	goto O
mD:
	yU = l1 + 20
	Om = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = Om + 1
	kc = 0
	goto a3
e3:
	bP = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	Oq = *(*int32)(unsafe.Add(a, uint32(f4+12)))
	f5 = *(*int32)(unsafe.Add(a, uint32(Oq+yW<<2+-4)))
	Or = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(Or) <= uint32(bP) {
		goto mH
	}
	Os = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ke = Os
mI:
	y8 = bP << 2
	f7 = *(*int32)(unsafe.Add(a, uint32(ke+y8)))
	y9 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < y9 {
		za = ke
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = y9 + 1
	Oz = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	za = Oz
mJ:
	*(*int32)(unsafe.Add(a, uint32(za+y8))) = f5
	if f7 == 0 {
		goto mK
	}
	zb = 0
	zc = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < zc {
		kf = zb
		goto a4
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = zd
	if zd != 0 {
		kf = zb
		goto a4
	}
	Fn2323(m, f7)
	a = m.M
	bQ = 0
P:
	if 0 <= bQ {
		goto b
	}
	goto a
e4:
	yX = 16921148
	goto e5
mH:
	Ot = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if uint32(bP) <= uint32(Ot<<1) {
		goto mL
	}
	yY = l1 + 24
	Ou = *(*int32)(unsafe.Add(a, uint32(yY)))
	if Ou != 0 {
		goto c6
	}
	yZ = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yY))) = yZ
	if yZ != 0 {
		goto c6
	}
	bQ = -1
	goto P
mL:
	kd = bP << 1
	if 536870911 < uint32(kd) {
		goto mM
	}
	y2 = l1 + 12
	Ox = *(*int32)(unsafe.Add(a, uint32(y2)))
	y3 = bP << 3
	f6 = Fn2581(m, Ox, y3)
	a = m.M
	if f6 != 0 {
		goto mN
	}
mM:
	Oy = Fn4493(m)
	a = m.M
	bQ = -1
	goto P
c6:
	dL = Fn1787(m, bP)
	a = m.M
	if dL == 0 {
		bQ = -1
		goto P
	}
	Ov = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	Ow = Fn1964(m, Ov, dL, f5)
	a = m.M
	y0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < y0 {
		goto c7
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = y1
	if y1 != 0 {
		goto c7
	}
	Fn2323(m, dL)
	a = m.M
c7:
	bQ = Ow >> 31
	goto P
mN:
	*(*int32)(unsafe.Add(a, uint32(y2))) = f6
	y4 = l1 + 16
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	if uint32(kd) <= uint32(y5) {
		goto c8
	}
	y6 = y5 << 2
	y7 = y3 - y6
	if y7 == 0 {
		goto c8
	}
	base.MemoryFill(m, f6+y6, int32(0), y7)
c8:
	*(*int32)(unsafe.Add(a, uint32(y4))) = kd
	ke = f6
	goto mI
a4:
	bQ = kf
	goto P
mK:
	ze = l1 + 20
	OA = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(ze))) = OA + 1
	kf = 0
	goto a4
bf:
	OE = *(*int32)(unsafe.Add(a, uint32(bR+20)))
	if OE < kg {
		goto mO
	}
	OF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	OG = *(*int32)(unsafe.Add(a, uint32(bR+16)))
	if OG != 0 {
		goto mP
	}
	zi = 16782541
mQ:
	Fn4467(m, OF, zi)
	a = m.M
	goto a
mO:
	OH = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	zj = kg + -1
	kk = *(*int32)(unsafe.Add(a, uint32(OH+zj<<2)))
	zk = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < zk {
		goto c9
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = zl
	if zl != 0 {
		goto c9
	}
	Fn2323(m, kk)
	a = m.M
c9:
	zm = 8
	OI = *(*int32)(unsafe.Add(a, uint32(l1+zm)))
	*(*int32)(unsafe.Add(a, uint32(OI+zm))) = zj
	goto b
mP:
	zi = 16921148
	goto mQ
e1:
	f8 = zp + -1
	*(*int32)(unsafe.Add(a, uint32(zo))) = f8
	dM = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	zq = 0
	*(*int32)(unsafe.Add(a, uint32(dM+16))) = base.B2i32(f8 != zq)
	OK = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	zr = OK + f8<<2
	f9 = *(*int32)(unsafe.Add(a, uint32(zr)))
	if f8 == zq {
		zs = zn
		goto mR
	}
	OL = *(*int32)(unsafe.Add(a, uint32(zr+-4)))
	zs = OL
mR:
	*(*int32)(unsafe.Add(a, uint32(dM+20))) = zs
	if f9 < 0 {
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(dM+8)))
	if kl <= f9 {
		goto b
	}
	zt = kl
	km = kl<<2 + -4
mS:
	zu = zt + -1
	OM = *(*int32)(unsafe.Add(a, uint32(dM+12)))
	zv = OM + km
	ga = *(*int32)(unsafe.Add(a, uint32(zv)))
	if ga == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(zv))) = 0
	zw = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < zw {
		goto a5
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = zx
	if zx != 0 {
		goto a5
	}
	Fn2323(m, ga)
	a = m.M
a5:
	if f9 < zu {
		zt = zu
		km = km + -4
		goto mS
	}
	*(*int32)(unsafe.Add(a, uint32(dM+8))) = f9
	goto b
eY:
	if (aV-aW)&1 == 0 {
		goto mT
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, OQ, 16955962)
	a = m.M
	kq = -1
	goto be
eZ:
	zz = 16921148
	goto e0
mT:
	zA = aV + -1
	if aV <= zA {
		ko = dN
		gb = aV
		zJ = 0
		goto mU
	}
	OR = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	zB = aW << 2
	OS = *(*int32)(unsafe.Add(a, uint32(OR+zB+-4)))
	kn = zB
	zC = zA
mV:
	zD = -1
	OT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	OU = *(*int32)(unsafe.Add(a, uint32(OT+12)))
	zE = OU + kn
	OV = *(*int32)(unsafe.Add(a, uint32(zE)))
	OW = *(*int32)(unsafe.Add(a, uint32(zE+4)))
	OX = Fn512(m, OS, OV, OW)
	a = m.M
	if OX <= zD {
		zG = zD
		goto mW
	}
	zF = zC + 2
	if zF < aV {
		kn = kn + 8
		zC = zF
		goto mV
	}
	zG = 0
mW:
	zH = 8
	zI = *(*int32)(unsafe.Add(a, uint32(l1+zH)))
	OY = *(*int32)(unsafe.Add(a, uint32(zI+zH)))
	ko = zI
	gb = OY
	zJ = zG
mU:
	if gb <= aW {
		goto mX
	}
	kp = gb<<2 + -4
	zK = gb + -1
mY:
	OZ = *(*int32)(unsafe.Add(a, uint32(ko+12)))
	zL = OZ + kp
	gc = *(*int32)(unsafe.Add(a, uint32(zL)))
	if gc == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(zL))) = 0
	zM = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < zM {
		goto a6
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = zN
	if zN != 0 {
		goto a6
	}
	Fn2323(m, gc)
	a = m.M
a6:
	zO = zK + -1
	if aW <= zO {
		kp = kp + -4
		zK = zO
		goto mY
	}
	*(*int32)(unsafe.Add(a, uint32(ko+8))) = aW
mX:
	kq = zJ
	goto be
eW:
	gd = zR + -1
	*(*int32)(unsafe.Add(a, uint32(zQ))) = gd
	zS = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	zT = 0
	*(*int32)(unsafe.Add(a, uint32(zS+16))) = base.B2i32(gd != zT)
	O1 = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	zU = O1 + gd<<2
	V = *(*int32)(unsafe.Add(a, uint32(zU)))
	if gd == zT {
		zV = zP
		goto mZ
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(zU+-4)))
	zV = O2
mZ:
	*(*int32)(unsafe.Add(a, uint32(zS+20))) = zV
	if V < 0 {
		goto a
	}
	zW = 8
	dO = *(*int32)(unsafe.Add(a, uint32(l1+zW)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+zW)))
	if dP < V {
		goto m0
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(dO+20)))
	if O3 < V {
		goto m1
	}
m0:
	O4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O5 = *(*int32)(unsafe.Add(a, uint32(dO+16)))
	if O5 != 0 {
		goto m2
	}
	zX = 16782541
m3:
	Fn4467(m, O4, zX)
	a = m.M
	ku = -1
da:
	if 0 <= ku {
		goto b
	}
	goto a
m1:
	if (dP-V)&1 == 0 {
		goto m4
	}
	O6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, O6, 16955962)
	a = m.M
	ku = -1
	goto da
m2:
	zX = 16921148
	goto m3
m4:
	zY = V + 1
	if dP <= zY {
		ks = dO
		ge = dP
		z7 = 0
		goto m5
	}
	O7 = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	zZ = V << 2
	O8 = *(*int32)(unsafe.Add(a, uint32(O7+zZ+-4)))
	kr = zZ
	z0 = zY
m6:
	z1 = -1
	O9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Pa = *(*int32)(unsafe.Add(a, uint32(O9+12)))
	z2 = Pa + kr
	Pb = *(*int32)(unsafe.Add(a, uint32(z2)))
	Pc = *(*int32)(unsafe.Add(a, uint32(z2+4)))
	Pd = Fn512(m, O8, Pb, Pc)
	a = m.M
	if Pd <= z1 {
		z4 = z1
		goto m7
	}
	z3 = z0 + 2
	if z3 < dP {
		kr = kr + 8
		z0 = z3
		goto m6
	}
	z4 = 0
m7:
	z5 = 8
	z6 = *(*int32)(unsafe.Add(a, uint32(l1+z5)))
	Pe = *(*int32)(unsafe.Add(a, uint32(z6+z5)))
	ks = z6
	ge = Pe
	z7 = z4
m5:
	if ge <= V {
		goto m8
	}
	kt = ge<<2 + -4
	z8 = ge + -1
m9:
	Pf = *(*int32)(unsafe.Add(a, uint32(ks+12)))
	z9 = Pf + kt
	gf = *(*int32)(unsafe.Add(a, uint32(z9)))
	if gf == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(z9))) = 0
	Aa = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < Aa {
		goto a7
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = Ab
	if Ab != 0 {
		goto a7
	}
	Fn2323(m, gf)
	a = m.M
a7:
	Ac = z8 + -1
	if V <= Ac {
		kt = kt + -4
		z8 = Ac
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(ks+8))) = V
m8:
	ku = z7
	goto da
na:
	Pm = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Pm != 0 {
		goto nb
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Pn, 16927231)
	a = m.M
	ap = -1
	goto x
bd:
	Aj = *(*int32)(unsafe.Add(a, uint32(Af)))
	if Aj < 0 {
		goto na
	}
	if Aj <= dQ {
		goto nc
	}
	Pl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Pl, 16897631)
	a = m.M
	ap = -1
	goto x
eT:
	Ai = dR + 1
	if Ai != kv {
		dR = Ai
		goto eS
	}
	goto bd
eU:
	gg = Ah + 1
	if gg == 0 {
		goto nd
	}
	base.MemoryCopy(m, dS, Ag+dQ, gg)
nd:
	Pk = 0
	*(*uint8)(unsafe.Add(a, uint32(dS+gg))) = uint8(Pk)
	*(*int32)(unsafe.Add(a, uint32(l1+84))) = dS
	*(*int32)(unsafe.Add(a, uint32(Ad))) = dS
	ap = gg
	goto x
nc:
	*(*int32)(unsafe.Add(a, uint32(Af))) = -1
	Ak = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Ak
	kv = Ak
	goto eR
nb:
	Al = -1
	dT = Fn6311(m, l0, l1, Al)
	a = m.M
	if dT < 0 {
		An = Al
		goto db
	}
	if dT == 0 {
		goto ne
	}
	Am = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(Am+dT+-1))))
	if Po == 10 {
		goto nf
	}
ne:
	Pp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Pp, 16927231)
	a = m.M
	ap = -1
	goto x
db:
	ap = An
	goto x
nf:
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = dT
	Pq = Fn6314(m, l1, Am, dT, Ad)
	a = m.M
	An = Pq
	goto db
eV:
	Ps = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dU = Fn3342(m, Ps, ap+-1, 16795051)
	a = m.M
	if dU != 0 {
		goto ng
	}
	Ao = 0
	Pt = *(*int32)(unsafe.Add(a, _consts[44]))
	Pu = *(*int32)(unsafe.Add(a, _consts[10]))
	Ap = *(*int32)(unsafe.Add(a, uint32(Pu+88)))
	if Ap == Ao {
		Aq = Ao
		goto nh
	}
	Pv = *(*int32)(unsafe.Add(a, uint32(Ap+4)))
	Aq = Pv
nh:
	Pw = Fn4470(m, Aq, Pt)
	a = m.M
	if Pw == 0 {
		goto a
	}
	Px = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Px, 16814759)
	a = m.M
	goto a
ng:
	Py = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Ar = Fn903(m, Py, dU)
	a = m.M
	As = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < As {
		goto dc
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = At
	if At != 0 {
		goto dc
	}
	Fn2323(m, dU)
	a = m.M
dc:
	if Ar == 0 {
		goto a
	}
	Au = 8
	bS = *(*int32)(unsafe.Add(a, uint32(l1+Au)))
	Av = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	Aw = bS + Au
	dV = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Pz = *(*int32)(unsafe.Add(a, uint32(bS+24)))
	if dV != Pz {
		Ay = Av
		ky = dV
		goto ni
	}
	Ax = int32(uint32(dV)>>3) + 6
	if uint32(dV^2147483647) < uint32(Ax) {
		goto a8
	}
	kw = Ax + dV
	if 536870911 < uint32(kw) {
		goto a8
	}
	kx = Fn2581(m, Av, kw<<2)
	a = m.M
	if kx == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bS+24))) = kw
	*(*int32)(unsafe.Add(a, uint32(bS+12))) = kx
	PA = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	Ay = kx
	ky = PA
ni:
	*(*int32)(unsafe.Add(a, uint32(Aw))) = ky + 1
	*(*int32)(unsafe.Add(a, uint32(Ay+ky<<2))) = Ar
	goto b
a8:
	PB = *(*int32)(unsafe.Add(a, _consts[10]))
	PC = Fn1228(m, PB)
	a = m.M
	goto a
eO:
	AD = AB + -1
	*(*int32)(unsafe.Add(a, uint32(AA))) = AD
	PG = *(*int32)(unsafe.Add(a, uint32(gh+12)))
	dW = *(*int32)(unsafe.Add(a, uint32(PG+AD<<2)))
	if dW == 0 {
		goto a
	}
	PH = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	AE = Fn903(m, PH, dW)
	a = m.M
	AF = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < AF {
		goto dd
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = AG
	if AG != 0 {
		goto dd
	}
	Fn2323(m, dW)
	a = m.M
dd:
	if AE == 0 {
		goto a
	}
	AH = 8
	bT = *(*int32)(unsafe.Add(a, uint32(l1+AH)))
	AI = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	AJ = bT + AH
	dX = *(*int32)(unsafe.Add(a, uint32(AJ)))
	PI = *(*int32)(unsafe.Add(a, uint32(bT+24)))
	if dX != PI {
		AL = AI
		kB = dX
		goto nj
	}
	AK = int32(uint32(dX)>>3) + 6
	if uint32(dX^2147483647) < uint32(AK) {
		goto ag
	}
	kz = AK + dX
	if 536870911 < uint32(kz) {
		goto ag
	}
	kA = Fn2581(m, AI, kz<<2)
	a = m.M
	if kA == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bT+24))) = kz
	*(*int32)(unsafe.Add(a, uint32(bT+12))) = kA
	PJ = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	AL = kA
	kB = PJ
nj:
	*(*int32)(unsafe.Add(a, uint32(AJ))) = kB + 1
	*(*int32)(unsafe.Add(a, uint32(AL+kB<<2))) = AE
	goto b
eP:
	AC = 16921148
	goto eQ
eL:
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(AN))) = kD
	AQ = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	aX = *(*int32)(unsafe.Add(a, uint32(AQ+kD<<2)))
	if aX == 0 {
		goto a
	}
	if AO < kD {
		goto nk
	}
	PM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	PN = *(*int32)(unsafe.Add(a, uint32(bU+16)))
	if PN != 0 {
		goto nl
	}
	AR = 16782541
nm:
	Fn4467(m, PM, AR)
	a = m.M
	bW = 0
W:
	AW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < AW {
		goto de
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = AX
	if AX != 0 {
		goto de
	}
	Fn2323(m, aX)
	a = m.M
de:
	if bW == 0 {
		goto a
	}
	AY = 8
	bX = *(*int32)(unsafe.Add(a, uint32(l1+AY)))
	AZ = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	A0 = bX + AY
	dZ = *(*int32)(unsafe.Add(a, uint32(A0)))
	PU = *(*int32)(unsafe.Add(a, uint32(bX+24)))
	if dZ != PU {
		A2 = AZ
		kH = dZ
		goto nn
	}
	A1 = int32(uint32(dZ)>>3) + 6
	if uint32(dZ^2147483647) < uint32(A1) {
		goto af
	}
	kF = A1 + dZ
	if 536870911 < uint32(kF) {
		goto af
	}
	kG = Fn2581(m, AZ, kF<<2)
	a = m.M
	if kG == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bX+24))) = kF
	*(*int32)(unsafe.Add(a, uint32(bX+12))) = kG
	PV = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	A2 = kG
	kH = PV
nn:
	*(*int32)(unsafe.Add(a, uint32(A0))) = kH + 1
	*(*int32)(unsafe.Add(a, uint32(A2+kH<<2))) = bW
	goto b
eM:
	AP = 16921148
	goto eN
nk:
	AS = kC + -2
	*(*int32)(unsafe.Add(a, uint32(bU+8))) = AS
	bV = *(*int32)(unsafe.Add(a, uint32(AQ+AS<<2)))
	if bV != 0 {
		goto no
	}
	bW = 0
	goto W
nl:
	AR = 16921148
	goto nm
no:
	kE = *(*int32)(unsafe.Add(a, _consts[10]))
	if aX != 0 {
		goto np
	}
	PO = Fn907(m, kE, bV)
	a = m.M
	dY = PO
df:
	AU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < AU {
		bW = dY
		goto W
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = AV
	if AV != 0 {
		bW = dY
		goto W
	}
	Fn2323(m, bV)
	a = m.M
	bW = dY
	goto W
np:
	AT = 4
	PP = *(*int32)(unsafe.Add(a, uint32(aX+AT)))
	PQ = int32(*(*uint8)(unsafe.Add(a, uint32(PP+87))))
	if PQ&AT == 0 {
		PR = 0
		PS = *(*int32)(unsafe.Add(a, _consts[43]))
		Fn4466(m, kE, PS, 16900965)
		a = m.M
		dY = PR
		goto df
	}
	PT = Fn900(m, kE, bV, aX, 0)
	a = m.M
	dY = PT
	goto df
eI:
	kJ = b + 140
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if d0 <= 2147483646 {
		goto nq
	}
	PY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, PY, 17013340)
	a = m.M
	aZ = -1
s:
	if aZ < 0 {
		goto a
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	A7 = P5
	goto eJ
nq:
	A4 = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if A4 < 0 {
		goto dg
	}
	if A4 <= d0 {
		goto nr
	}
	PZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, PZ, 16897631)
	a = m.M
	aZ = -1
	goto s
dg:
	P1 = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if P1 != 0 {
		goto ns
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, P2, 16927231)
	a = m.M
	aZ = -1
	goto s
nr:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	A5 = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = A5
	if A5-d0 < aY {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = d0 + aY
	P0 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = P0 + d0
	aZ = aY
	goto s
ns:
	A6 = Fn6311(m, l0, l1, aY)
	a = m.M
	if !(0 <= A6) {
		aZ = -1
		goto s
	}
	if !(uint32(aY) <= uint32(A6)) {
		P3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, P3, 16927231)
		a = m.M
		aZ = -1
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = aY
	P4 = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = P4
	aZ = aY
	goto s
eK:
	*(*int32)(unsafe.Add(a, uint32(l1+148))) = kK
	goto b
eF:
	kM = b + 140
	a0 = 8
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if d1 <= 2147483639 {
		goto nt
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Qa, 17013340)
	a = m.M
	a1 = -1
t:
	if a1 < 0 {
		goto a
	}
	goto eG
nt:
	A9 = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if A9 < 0 {
		goto dh
	}
	if A9 <= d1 {
		goto nu
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Qb, 16897631)
	a = m.M
	a1 = -1
	goto t
dh:
	Qd = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Qd != 0 {
		goto nv
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Qe, 16927231)
	a = m.M
	a1 = -1
	goto t
nu:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	Ba = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = Ba
	if Ba-d1 < a0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = d1 + a0
	Qc = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = Qc + d1
	a1 = a0
	goto t
nv:
	Bb = Fn6311(m, l0, l1, a0)
	a = m.M
	if !(0 <= Bb) {
		a1 = -1
		goto t
	}
	if !(uint32(a0) <= uint32(Bb)) {
		Qf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, Qf, 16927231)
		a = m.M
		a1 = -1
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = a0
	Qg = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = Qg
	a1 = a0
	goto t
bc:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(a2+4))))
	if Qk != 0 {
		goto X
	}
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(a2+5))))
	if Ql != 0 {
		goto X
	}
	Qm = int32(*(*uint8)(unsafe.Add(a, uint32(a2+6))))
	if Qm != 0 {
		goto X
	}
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(a2+7))))
	if Qn != 0 {
		goto X
	}
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(a2+3))))
	kN = Qo << 24
	if -1 < kN {
		goto nw
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2147483647
	Qp = *(*int32)(unsafe.Add(a, _consts[2]))
	Qq = Fn4454(m, Qp, 16816956, b+128)
	a = m.M
	goto a
eH:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	Qj = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = Qj
	goto bc
nw:
	Qr = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	Qs = int32(*(*uint8)(unsafe.Add(a, uint32(a2+2))))
	u = Qr | Qs<<16 | kN | kN>>31
	Bd = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	Be = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if Bd-Be < u {
		goto nx
	}
	Bi = Bd
	gi = Be + u
ny:
	*(*int32)(unsafe.Add(a, uint32(l1+104))) = Bi
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = gi
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = gi - u
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = gi
	goto b
nx:
	kO = b + 140
	*(*int32)(unsafe.Add(a, uint32(kO))) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if d2 <= u^2147483647 {
		goto nz
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Qt, 17013340)
	a = m.M
	a3 = -1
u:
	if a3 < 0 {
		goto a
	}
	QA = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	QB = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	Bi = QA
	gi = QB
	goto ny
nz:
	Bf = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if Bf < 0 {
		goto di
	}
	if Bf <= d2 {
		goto nA
	}
	Qu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Qu, 16897631)
	a = m.M
	a3 = -1
	goto u
di:
	Qw = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if Qw != 0 {
		goto nB
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, Qx, 16927231)
	a = m.M
	a3 = -1
	goto u
nA:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	Bg = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = Bg
	if Bg-d2 < u {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = d2 + u
	Qv = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = Qv + d2
	a3 = u
	goto u
nB:
	Bh = Fn6311(m, l0, l1, u)
	a = m.M
	if !(0 <= Bh) {
		a3 = -1
		goto u
	}
	if !(uint32(u) <= uint32(Bh)) {
		Qy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, Qy, 16927231)
		a = m.M
		a3 = -1
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = u
	Qz = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = Qz
	a3 = u
	goto u
ez:
	Bv = 16921148
	goto eA
ev:
	BP = BN + -1
	*(*int32)(unsafe.Add(a, uint32(BM))) = BP
	Rw = *(*int32)(unsafe.Add(a, uint32(gl+12)))
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw+BP<<2)))
	b0 = Rx
	goto v
ew:
	BO = 16921148
	goto ex
es:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(BQ))) = gn
	BR = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < BR {
		b0 = gn
		goto v
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = BS
	if BS != 0 {
		b0 = gn
		goto v
	}
	Fn2323(m, gm)
	a = m.M
	b0 = gn
	goto v
}
