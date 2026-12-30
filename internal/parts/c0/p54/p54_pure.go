//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p53"
	"unsafe"
)

func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, fC, b, bW, bi, bj, bX, bk, bY, bl, bZ, bm, fD, fE, b0, fF int32
	var b1, fG, b2, aQ, fH, bn, fI, aR, b3, bo, bp, b4, bq, b5, fJ, b6 int32
	var fK, b7, ae, fL, b8, b9, fM, fN, fO, s, K, ca, g, cb, cc, fP int32
	var br, fQ, af, cd, ce, fR, fS, fT, cf, z, fU, fV, bs, bt, cg, ch int32
	var ci, cj, ck, ag, R, cl, d, cm, cn, co, cp, aS, cq, cr, fW, fX int32
	var cs, ct, fY, cu, fZ, bu, f0, ah, cv, cw, f1, f2, f3, f4, f5, cx int32
	var A, f6, f7, bv, bw, cy, cz, cA, cB, ai, cC, S, cD, cE, cF, cG int32
	var cH, cI, cJ, f8, f9, cK, ga, cL, gb, c, cM, gc, gd, bx, f, cN int32
	var cO, ge, gf, gg, gh, cP, cQ, cR, cS, aT, cT, cU, cV, gi, cW, gj int32
	var cX, gk, gl, F, gm, cY, gn, cZ, gp, gq, L, c0, c1, c2, e, c3 int32
	var c4, c5, c6, c7, by, gr, gs, u, c8, c9, gt, gu, gv, gw, da, db int32
	var dc, dd, de, df, aU, gx, gy, v, dg, dh, gz, gA, gB, gC, di, dj int32
	var gD, gE, gF, gG, dk, dl, dm, gH, gI, gJ, gK, dn, do, dp, gL, gM int32
	var dq, p, dr, ds, dt, gN, gO, du, dv, aV, dw, gP, dx, bz, dy, dz int32
	var aj, gQ, gR, gS, gT, bA, dA, dB, dC, gU, gV, gW, aW, dD, bB, dE int32
	var dF, dG, bC, ak, al, dH, dI, r, dJ, dK, gX, bD, G, am, dL, gY int32
	var gZ, dM, dN, dO, dP, dQ, t, q, dR, g0, g1, N, dS, dT, dU, dV int32
	var an, dW, dX, dY, dZ, d0, d1, d2, g2, d3, d4, g3, g4, g5, bE, bF int32
	var d5, aX, g6, g7, ao, d6, g8, g9, H, d7, d8, d9, ea, eb, ec, ed int32
	var aY, ee, ef, ha, hb, ap, eg, eh, hc, hd, aq, ei, ej, ek, el, em int32
	var en, he, hf, ar, eo, ep, hg, hh, bG, eq, er, es, et, as, eu, ev int32
	var ew, ex, ey, hi, hj, at, ez, eA, hk, hl, I, eB, eC, eD, eE, eF int32
	var eG, eH, aZ, eI, eJ, hm, hn, T, au, eK, eL, eM, eN, ho, hp, av int32
	var eO, hq, hr, bH, eP, eQ, eR, eS, eT, aw, eU, U, V, W, X, Y int32
	var a0, a1, a2, a3, ax, a4, eV, eW, ay, az, aA, aB, aC, eX, eY, B int32
	var C, D, E, Z, aa, ab, ac, eZ, e0, aD, aE, aF, e1, e2, e3, a5 int32
	var e4, e5, a6, bI, bJ, bK, aG, aH, a7, bL, bM, bN, bO, e6, e7, bP int32
	var bQ, e8, e9, fa, bR, fb, bS, h, i, o, j, k, l, n, fc, bT int32
	var aI, aJ, aK, aL, aM, aN, aO, fd, fe, J, O, P, w, x, y, ff int32
	var fg, fh, fi, fj, fk, hs, bU, bV, a8, a9, fl, Q, ad, fm, fn, ba int32
	var fo, fp, bb, fq, fr, bc, fs, ft, fu, bd, ht, hu, hv, be, fv, fw int32
	var bf, fx, fy, bg, fz, fA, fB, aP int32
	var hw, hx int64
	_, _, _, _, _, _ = fL, fO, gT, gW, g5, hv
	bh = 0
	fC = m.G0
	b = fC - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bW = m.G1
	hw = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hx
	if l3 == bh {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto j
	}
	if bi == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 115116
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 30796
	fL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aM
	}
	b8 = ae + 6360
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	if l2 < 2 {
		goto aO
	}
	b9 = 3
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b9
	fM = m.G10
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, ae+124823, b)
	a = m.M
f:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto k
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fx {
		goto k
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fy
	if fy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg == 0 {
		goto l
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fz {
		goto l
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA
	if fA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
l:
	fB = m.G1
	Fn389(m, fB+115097, 1473, fB+2451)
	a = m.M
	aP = 0
g:
	m.G0 = b + 144
	return aP
j:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be == 0 {
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fv {
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fw
	if fw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd + 115116
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd + 30796
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, bd+124823, b+80)
	a = m.M
	goto j
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ca + 1
aQ:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cb + 1
aR:
	cc = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[2])))
	br = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3])))
	fQ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fP, br, fQ)
	a = m.M
	if af == 0 {
		goto aS
	}
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		z = af
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cd + 1
	z = af
F:
	fU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fV = m.G43
	if fU == fV {
		goto aT
	}
	ck = b + 132
	ag = z
	R = 0
	cl = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	d = Fn400(m, ag, ck, cl)
	a = m.M
	if R == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	co = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < co {
		goto G
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	if cp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	aS = 0
	if d == aS {
		fb = aS
		goto H
	}
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto I
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[4])))
	if d != fX {
		goto aV
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if cs <= 1073741823 {
		goto aW
	}
	Q = d
	ad = s
n:
	fm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fm {
		goto J
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fn
	if fn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fo {
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fp
	if fp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
o:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bb == 0 {
		goto p
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fq {
		goto p
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fr
	if fr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bc == 0 {
		aP = Q
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fs {
		aP = Q
		goto g
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ft
	if ft != 0 {
		aP = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aP = Q
	goto g
A:
	switch l2 + -2 {
	case 0:
		bo = bh
		goto K
	case 1:
		goto aX
	default:
		goto aL
	}
B:
	bm = 0
	fD = m.G1
	fE = Fn526(m, l3, l1+l2<<2, b+128, bm, b+112, l2, bi, fD+115116, bm)
	a = m.M
	if fE < bm {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 != 0 {
		aQ = b0
		goto aY
	}
	fF = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < b1 {
		goto aZ
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(fG))) = b1 + 1
aZ:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	aQ = b2
aY:
	if 1 < uint32(l2) {
		s = aQ
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fH == 0 {
		fu = l2
		goto E
	}
	bn = l2 + 1
	if bn == 2 {
		s = aQ
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b+112+bn<<2)))
	if fI == 0 {
		fu = bn
		goto E
	}
	s = aQ
	goto d
C:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bZ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bZ + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	goto B
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bY {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bY + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	goto C
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bX + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	goto D
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b4 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b5 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	if bo != 0 {
		s = bo
		goto d
	}
	fJ = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < b6 {
		goto a5
	}
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(fK))) = b6 + 1
a5:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	s = b7
	goto d
aX:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b3 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	bo = aR
	goto K
aM:
	b8 = ae + 7330
	goto aN
aO:
	b9 = 2
	goto aP
L:
	if 1073741823 < bV {
		Q = a8
		ad = a9
		goto n
	}
	fl = bV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fl
	if fl != 0 {
		Q = a8
		ad = a9
		goto n
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	Q = a8
	ad = a9
	goto n
b:
	if y == 0 {
		goto q
	}
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto q
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto r
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fj {
		goto s
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fk
	if fk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	hs = *(*int32)(unsafe.Add(a, uint32(J)))
	bU = J
	bV = hs
	a8 = O
	a9 = P
	goto L
t:
	fd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fd {
		J = aI
		O = aK
		P = aL
		w = aM
		x = aN
		y = aO
		goto b
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fe
	if fe != 0 {
		J = aI
		O = aK
		P = aL
		w = aM
		x = aN
		y = aO
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	J = aI
	O = aK
	P = aL
	w = aM
	x = aN
	y = aO
	goto b
a:
	fc = m.G1
	Fn389(m, fc+115097, o, fc+2451)
	a = m.M
	bT = 0
	if i == bT {
		J = h
		O = bT
		P = j
		w = k
		x = l
		y = n
		goto b
	}
	aI = h
	aJ = i
	aK = bT
	aL = j
	aM = k
	aN = l
	aO = n
	goto t
H:
	bS = 0
	h = K
	i = bS
	o = 1477
	j = s
	k = fb
	l = bS
	n = bS
	goto a
M:
	fb = 0
	goto H
aS:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto a7
	}
	fR = m.G11
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, ce, fS)
	a = m.M
	if fT == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cf = Fn411(m, br)
	a = m.M
	if cf == 0 {
		goto M
	}
	z = cf
	goto F
aT:
	bs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cg {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cg + 1
a8:
	ch = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ch {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ch + 1
a9:
	ci = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ci {
		goto N
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cj
	if cj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	ck = b + 128
	ag = bs
	R = bt
	cl = 2
	goto aU
aV:
	fY = m.G5
	if s != fY {
		c = s
		goto O
	}
	cu = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[2])))
	bu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[5])))
	f0 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, bu, f0)
	a = m.M
	if ah == 0 {
		goto ba
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cv {
		A = ah
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cv + 1
	A = ah
P:
	f6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f7 = m.G43
	if f6 == f7 {
		goto bb
	}
	ai = A
	cC = b + 132
	S = 0
	cD = -2147483648
bc:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	cF = Fn400(m, ai, cC, cD)
	a = m.M
	if S == cE {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		goto u
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cH
	if cH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	f8 = m.G5
	if cF != 0 {
		goto bd
	}
	bP = f8
	bQ = 0
R:
	e8 = 1482
	e9 = bP
	fa = bQ
be:
	bR = 0
	h = d
	i = bR
	o = e8
	j = e9
	k = fa
	l = bR
	n = bR
	goto a
aW:
	ct = cs + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	bU = d
	bV = ct
	a8 = d
	a9 = s
	goto L
O:
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cM + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	bx = 0
	f = m.Env.PyObject_VectorcallMethod(m, gd, b+128, int32(-2147483645), bx)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto S
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	if f != 0 {
		goto bg
	}
	e8 = 1484
	e9 = c
	fa = bx
	goto be
ba:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bh
	}
	f1 = m.G11
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.G5
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cw, f2)
	a = m.M
	if f4 == 0 {
		bP = f3
		bQ = aS
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	f5 = m.G5
	cx = Fn411(m, bu)
	a = m.M
	if cx == 0 {
		bP = f5
		bQ = aS
		goto R
	}
	A = cx
	goto P
bb:
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cy + 1
bi:
	cz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cz + 1
bj:
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cA {
		goto T
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cB
	if cB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	ai = bv
	cC = b + 128
	S = bw
	cD = 1
	goto bc
bd:
	f9 = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < cK {
		goto U
	}
	ga = m.G5
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = cL
	if cL != 0 {
		goto U
	}
	gb = m.G5
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
U:
	c = cF
	goto O
bg:
	ge = m.G31
	if f == ge {
		goto V
	}
	gf = m.G30
	if f == gf {
		goto V
	}
	gg = m.G5
	if f != gg {
		goto bk
	}
V:
	gh = m.G31
	cS = base.B2i32(f == gh)
bl:
	if cS == 0 {
		goto bm
	}
	aT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aT != 0 {
		goto bn
	}
	e6 = 1486
bo:
	e7 = 0
	h = d
	i = f
	o = e6
	j = c
	k = bx
	l = e7
	n = e7
	goto a
bk:
	cP = 0
	cQ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cP <= cQ {
		cS = cQ
		goto bl
	}
	cR = 0
	h = d
	i = f
	o = 1485
	j = c
	k = cR
	l = cP
	n = cR
	goto a
v:
	aI = d
	aJ = bL
	aK = bM
	aL = c
	aM = 0
	aN = bN
	aO = bO
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = aG
	bL = aG
	bM = aH
	bN = 0
	bO = a7
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(a6))) = bJ + 1
	aG = a6
	aH = bI
	a7 = bK
	goto h
bm:
	gi = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[7])))
	gj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cX == 0 {
		goto bp
	}
	gk = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, g, cW)
	a = m.M
	F = gk
bq:
	if F != 0 {
		goto br
	}
	e6 = 1488
	goto bo
bn:
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cT + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = f
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= cV {
		aG = f
		aH = aT
		a7 = cU
		goto h
	}
	a6 = f
	bI = aT
	bJ = cV
	bK = cU
	goto w
bp:
	gl = m.Env.PyObject_GetAttr(m, g, cW)
	a = m.M
	F = gl
	goto bq
br:
	gm = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[7])))
	gn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cZ == 0 {
		goto bt
	}
	gp = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, d, cY)
	a = m.M
	L = gp
bu:
	c0 = 1488
	c1 = 0
	if L != 0 {
		goto bv
	}
	c2 = 0
	U = c0
	V = c2
	W = c1
	X = c2
	Y = F
e:
	a0 = U
	a1 = V
	a2 = W
	a3 = X
	ax = Y
	a4 = 0
W:
	eV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eV {
		goto X
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eW
	if eW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	if a1 == 0 {
		B = a0
		C = a2
		D = a3
		E = a4
		goto c
	}
	ay = a0
	az = a1
	aA = a2
	aB = a3
	aC = a4
Y:
	eX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eX {
		B = ay
		C = aA
		D = aB
		E = aC
		goto c
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eY
	if eY != 0 {
		B = ay
		C = aA
		D = aB
		E = aC
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	B = ay
	C = aA
	D = aB
	E = aC
c:
	if C == 0 {
		aD = B
		aE = D
		aF = E
		goto x
	}
	Z = B
	aa = C
	ab = D
	ac = E
y:
	eZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eZ {
		aD = Z
		aE = ab
		aF = ac
		goto x
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e0
	if e0 != 0 {
		aD = Z
		aE = ab
		aF = ac
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aD = Z
	aE = ab
	aF = ac
x:
	if aF != 0 {
		e2 = aD
		e3 = aE
		a5 = aF
		goto Z
	}
	e1 = 0
	h = d
	i = f
	o = aD
	j = c
	k = e1
	l = e1
	n = aE
	goto a
bt:
	gq = m.Env.PyObject_GetAttr(m, d, cY)
	a = m.M
	L = gq
	goto bu
Z:
	e4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aa:
	h = d
	i = f
	o = e2
	j = c
	k = 0
	l = 0
	n = e3
	goto a
bv:
	e = Fn644(m, F, L)
	a = m.M
	if e == 0 {
		U = c0
		V = L
		W = c1
		X = 0
		Y = F
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c7 + 1
bw:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	u = m.Env.PyObject_VectorcallMethod(m, gs, b+128, int32(-2147483647), by)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto ad
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	if u == 0 {
		h = d
		i = f
		o = 1489
		j = c
		k = by
		l = 0
		n = e
		goto a
	}
	gt = m.G31
	if u == gt {
		goto ae
	}
	gu = m.G30
	if u == gu {
		goto ae
	}
	gv = m.G5
	if u != gv {
		goto bx
	}
ae:
	gw = m.G31
	dc = base.B2i32(u == gw)
by:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dd {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if dc == 0 {
		goto bz
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df + 1
bA:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	v = m.Env.PyObject_VectorcallMethod(m, gy, b+128, int32(-2147483647), aU)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto ag
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if v != 0 {
		goto bB
	}
	h = d
	i = f
	o = 1490
	j = c
	k = aU
	l = 0
	n = e
	goto a
bx:
	da = 0
	db = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if da <= db {
		dc = db
		goto by
	}
	B = 1489
	C = u
	D = e
	E = da
	goto c
ah:
	ew = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ew {
		goto ai
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ex
	if ex != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	if ev == 0 {
		goto bC
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ey + 1
bD:
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[9])))
	at = Fn383(m, hj)
	a = m.M
	if at != 0 {
		goto bE
	}
	ez = 0
	ay = 1491
	az = c
	aA = ez
	aB = e
	aC = ez
	goto Y
bz:
	gD = m.G31
	if d == gD {
		goto aj
	}
	gE = m.G30
	if d == gE {
		goto aj
	}
	gF = m.G5
	if d != gF {
		goto bF
	}
aj:
	gG = m.G31
	dm = base.B2i32(d == gG)
bG:
	if dm != 0 {
		goto bH
	}
	gH = m.G31
	if g == gH {
		goto ak
	}
	gI = m.G30
	if g == gI {
		goto ak
	}
	gJ = m.G5
	if g != gJ {
		goto bI
	}
ak:
	gK = m.G31
	d5 = base.B2i32(g == gK)
bJ:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if d5 != 0 {
		goto bK
	}
	if 1073741823 < aX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
bL:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[10])))
	ao = Fn383(m, g7)
	a = m.M
	if ao != 0 {
		goto bM
	}
	Z = 1499
	aa = c
	ab = e
	ac = 0
	goto y
bB:
	gz = m.G31
	if v == gz {
		goto al
	}
	gA = m.G30
	if v == gA {
		goto al
	}
	gB = m.G5
	if v != gB {
		goto bN
	}
al:
	gC = m.G31
	ev = base.B2i32(v == gC)
	goto ah
bN:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if di <= dj {
		ev = dj
		goto ah
	}
	B = 1490
	C = v
	D = e
	E = di
	goto c
bF:
	dk = 0
	dl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dk <= dl {
		dm = dl
		goto bG
	}
	h = d
	i = f
	o = 1497
	j = c
	k = dk
	l = 0
	n = e
	goto a
bH:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dp + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	dq = 0
	p = m.Env.PyObject_VectorcallMethod(m, gM, b+128, int32(-2147483645), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	if p != 0 {
		goto bP
	}
	h = d
	i = f
	o = 1505
	j = c
	k = dq
	l = 0
	n = e
	goto a
bI:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if dn <= do {
		d5 = do
		goto bJ
	}
	h = d
	i = f
	o = 1498
	j = c
	k = dn
	l = 0
	n = e
	goto a
bP:
	dt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gN = m.G21
	if dt == gN {
		goto bQ
	}
	gO = m.G20
	if dt != gO {
		goto bR
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if du != 2 {
		aj = du
		goto an
	}
	dv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dw {
		dx = dv
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dw + 1
	gP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dx = gP
bS:
	bz = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if dy <= 1073741823 {
		dF = dy
		dG = aV
		bC = bz
		goto ao
	}
	ak = aV
	al = bz
ap:
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dH {
		t = ak
		q = al
		goto i
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dI
	if dI == 0 {
		dO = p
		dP = ak
		dQ = al
		goto aq
	}
	t = ak
	q = al
i:
	dR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dR {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dR + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	N = m.Env.PyObject_VectorcallMethod(m, g1, b+128, int32(-2147483646), int32(0))
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	if N != 0 {
		goto bU
	}
	h = d
	i = f
	o = 1506
	j = c
	k = q
	l = t
	n = e
	goto a
z:
	ay = bE
	az = p
	aA = 0
	aB = e
	aC = bF
	goto Y
as:
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dZ {
		goto at
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	d1 = 0
	d2 = 1505
	g2 = Fn555(m)
	a = m.M
	if g2 != 0 {
		B = d2
		C = G
		D = e
		E = d1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	d3 = m.G1
	if G != 0 {
		goto bV
	}
	d4 = 30796
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3 + d4
	g3 = m.G25
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, d3+60307, b+64)
	a = m.M
	B = d2
	C = G
	D = e
	E = d1
	goto c
aq:
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	t = dP
	q = dQ
	goto i
bX:
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dJ {
		goto au
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dK
	if dK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	gX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(gX)+112))
	G = m.T0[bD].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if G != 0 {
		goto bY
	}
	dY = 0
	goto as
av:
	bE = 1505
	bF = 0
	goto z
bR:
	r = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if r != 0 {
		goto bX
	}
	goto av
ao:
	*(*int32)(unsafe.Add(a, uint32(bC))) = dF + 1
	ak = dG
	al = bC
	goto ap
bZ:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dD + 1
b0:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= dE {
		ak = aW
		al = bB
		goto ap
	}
	dF = dE
	dG = aW
	bC = bB
	goto ao
an:
	if aj < 3 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gQ = m.G1
	gR = m.G25
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, gQ+124907, b+32)
	a = m.M
	goto av
bQ:
	dz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dz == 2 {
		goto bZ
	}
	aj = dz
	goto an
b1:
	bA = 0
	dA = 1505
	if aj < bA {
		bE = dA
		bF = bA
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	dB = m.G1
	if aj == 1 {
		goto b2
	}
	dC = 30796
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB + dC
	gU = m.G25
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, dB+60307, b+48)
	a = m.M
	bE = dA
	bF = bA
	goto z
b2:
	dC = 125401
	goto b3
bY:
	am = m.T0[bD].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if am == 0 {
		dY = 1
		goto as
	}
	dL = 0
	gY = m.T0[bD].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	gZ = Fn558(m, gY)
	a = m.M
	if !(dL <= gZ) {
		a0 = 1505
		a1 = dL
		a2 = G
		a3 = e
		ax = r
		a4 = am
		goto W
	}
	dM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dM {
		t = G
		q = am
		goto i
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dN
	if dN != 0 {
		t = G
		q = am
		goto i
	}
	dO = r
	dP = G
	dQ = am
	goto aq
bU:
	dU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dU {
		goto aw
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dV
	if dV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	an = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if an == 0 {
		h = d
		i = f
		o = 1507
		j = c
		k = N
		l = t
		n = e
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dW {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dW + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = t
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dX {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dX + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = N
	if f == 0 {
		J = d
		O = an
		P = c
		w = N
		x = t
		y = e
		goto b
	}
	aI = d
	aJ = f
	aK = an
	aL = c
	aM = N
	aN = t
	aO = e
	goto t
bV:
	d4 = 125401
	goto bW
bK:
	if 1073741823 < aX {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
b6:
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[13])))
	ap = Fn383(m, hb)
	a = m.M
	if ap != 0 {
		goto b7
	}
	eg = 0
	U = 1502
	V = eg
	W = eg
	X = e
	Y = c
	goto e
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	d6 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	H = m.Env.PyObject_VectorcallMethod(m, g9, b+128, int32(-2147483645), int32(0))
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto ax
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d8
	if d8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	d9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d9 {
		goto ay
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ea
	if ea != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ay:
	eb = 0
	if H == 0 {
		h = d
		i = f
		o = 1499
		j = c
		k = eb
		l = 0
		n = e
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto az
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ed
	if ed != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	aY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aY == 0 {
		h = d
		i = H
		o = 1500
		j = c
		k = eb
		l = 0
		n = e
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ee + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = H
	ef = *(*int32)(unsafe.Add(a, uint32(H)))
	if ef < 1073741824 {
		a6 = H
		bI = aY
		bJ = ef
		bK = e
		goto w
	}
	aG = H
	aH = aY
	a7 = e
	goto h
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	eh = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hd, b+128, int32(-2147483644), int32(0))
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto aA
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ej
	if ej != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	ek = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ek {
		goto aB
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = el
	if el != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aB:
	if aq == 0 {
		em = 0
		h = d
		i = f
		o = 1502
		j = c
		k = em
		l = em
		n = e
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
b9:
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[9])))
	ar = Fn383(m, hf)
	a = m.M
	if ar == 0 {
		eo = 0
		a0 = 1503
		a1 = eo
		a2 = eo
		a3 = e
		ax = c
		a4 = aq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	ep = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bG = m.Env.PyObject_VectorcallMethod(m, hh, b+128, int32(-2147483645), int32(0))
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto aC
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = er
	if er != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	es = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < es {
		goto aD
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = et
	if et != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aD:
	if bG == 0 {
		e2 = 1503
		e3 = e
		a5 = aq
		goto Z
	}
	as = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if as == 0 {
		Z = 1502
		aa = bG
		ab = e
		ac = aq
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = aq
	eu = 0
	if f != 0 {
		bL = f
		bM = as
		bN = eu
		bO = e
		goto v
	}
	J = d
	O = as
	P = c
	w = 0
	x = eu
	y = e
	goto b
bC:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[18])))
	T = Fn383(m, hn)
	a = m.M
	if T != 0 {
		goto ca
	}
	h = d
	i = f
	o = 1494
	j = c
	k = aU
	l = 0
	n = e
	goto a
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = at
	eA = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	I = m.Env.PyObject_VectorcallMethod(m, hl, b+128, int32(-2147483645), int32(0))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eB {
		goto aE
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eC
	if eC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	eD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eD {
		goto aF
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eE
	if eE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aF:
	eF = 0
	if I == 0 {
		h = d
		i = f
		o = 1491
		j = c
		k = eF
		l = 0
		n = e
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	aZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aZ == 0 {
		h = d
		i = I
		o = 1492
		j = c
		k = eF
		l = 0
		n = e
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eI {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eI + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = I
	eJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if eJ < 1073741824 {
		a6 = I
		bI = aZ
		bJ = eJ
		bK = e
		goto w
	}
	aG = I
	aH = aZ
	a7 = e
	goto h
ca:
	au = Fn538(m, T, e)
	a = m.M
	if au == 0 {
		Z = 1494
		aa = T
		ab = e
		ac = 0
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eK {
		goto aH
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eL
	if eL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aH:
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eM + 1
cc:
	eN = 1495
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[9])))
	av = Fn383(m, hp)
	a = m.M
	if av == 0 {
		U = eN
		V = c
		W = 0
		X = e
		Y = au
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	eO = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bH = m.Env.PyObject_VectorcallMethod(m, hr, b+128, int32(-2147483645), int32(0))
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto aI
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	eR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eR {
		goto aJ
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eS
	if eS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aJ:
	eT = 0
	if bH == 0 {
		U = eN
		V = eT
		W = 0
		X = e
		Y = au
		goto e
	}
	aw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aw == 0 {
		U = 1494
		V = eT
		W = bH
		X = e
		Y = au
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = au
	eU = 0
	if f != 0 {
		bL = f
		bM = aw
		bN = eU
		bO = e
		goto v
	}
	J = d
	O = aw
	P = c
	w = 0
	x = eU
	y = e
	goto b
}
func Fn6781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, ex, b, c, ey, ez, bx, eA, eB, eC, w, by, bz, eD, eE, eF int32
	var W, eG, eH, eI, eJ, ax, X, bA, x, bB, bC, eK, eL, eM, Y, eN int32
	var eO, eP, eQ, aZ, Z, a0, bD, eR, a1, eS, aa, bE, bF, eT, eU, eV int32
	var a2, ab, ac, ad, a3, eW, eX, eY, bG, bH, bI, bJ, bK, bL, bM, eZ int32
	var a4, y, e0, bN, ae, bO, ay, bP, e1, D, j, k, q, bQ, e2, az int32
	var e3, bR, e4, bS, bT, bU, e5, e6, e7, e8, bV, r, E, F, bW, e9 int32
	var aA, fa, bX, fb, bY, bZ, b0, b1, b2, b3, af, fc, fd, fe, G, b4 int32
	var ff, fg, ag, b5, b6, b7, b8, a5, b9, ca, a6, fh, fi, fj, a7, ah int32
	var fk, fl, fm, fn, fo, aB, cb, cc, cd, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, a8, fy, fz, fA, fB, fC, fD, fE, fF, fG, a9, ai, fH, fI int32
	var fJ, H, ce, fK, fL, aj, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, ba, bb, fM, I, z, fN, cu, fO, fP, fQ, fR int32
	var fS, bc, cv, bd, cw, fT, cx, be, cy, fU, fV, bf, cz, cA, aC, cB int32
	var cC, cD, aD, cE, cF, cG, cH, cI, cJ, cK, aE, cL, cM, cN, cO, aF int32
	var cP, cQ, J, cR, cS, fW, fX, ak, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var A, fY, fZ, aG, aH, c1, c2, c3, c4, P, al, c5, c6, c7, bg, c8 int32
	var c9, da, db, dc, dd, f0, bh, f1, am, de, df, f2, f3, f4, bi, K int32
	var f5, dg, f6, dh, f7, f8, L, di, dj, f9, ga, u, gb, gc, gd, ge int32
	var gf, bj, dk, dl, dm, dn, do, dp, dq, gg, bk, gh, an, dr, ds, gi int32
	var gj, gk, bl, B, gl, gm, aI, aJ, dt, du, dv, dw, Q, ao, dx, dy int32
	var dz, R, dA, dB, dC, dD, dE, dF, gn, gp, gq, gr, dG, dH, dI, gs int32
	var bm, gt, ap, dJ, dK, gu, gv, gw, bn, aq, p, bo, gx, gy, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, C, dL, dM, dN int32
	var dO, dP, dQ, gN, gO, ar, dR, dS, aK, dT, bp, gP, gQ, dU, bq, dV int32
	var gR, dW, gS, gT, gU, t, s, dX, v, aL, gV, dY, dZ, br, d0, as int32
	var d1, bs, d2, S, T, bt, N, d3, d4, gW, gX, at, d5, d6, d7, d8 int32
	var d9, ea, aM, eb, ec, ed, ee, ef, eg, eh, U, aN, aO, gY, gZ, aP int32
	var ei, ej, ek, el, em, en, g0, g1, g2, eo, e, f, d, g, aQ, ep int32
	var eq, l, n, h, o, er, aR, aS, aT, aU, aV, es, et, V, au, O int32
	var av, aW, eu, ev, bu, g3, ew, aw, aX, aY, bv, bw int32
	_ = gZ
	i = 0
	ex = m.G0
	b = ex - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ey {
	case 0:
		goto as
	case 1:
		goto at
	default:
		bv = b
		bw = i
	}
H:
	m.G0 = bv + 64
	return bw
f:
	*(*int32)(unsafe.Add(a, uint32(aw)+56)) = -1
	Fn6566(m, aw)
	a = m.M
	bv = aX
	bw = aY
	goto H
e:
	aW = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if aW == 0 {
		goto j
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eu {
		goto j
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ev
	if ev != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
j:
	bu = 0
	g3 = *(*int32)(unsafe.Add(a, uint32(au)+88))
	if g3 == bu {
		aw = V
		aX = O
		aY = bu
		goto f
	}
	ew = m.G1
	Fn6730(m)
	a = m.M
	Fn6553(m, ew+57238, av, ew+2799)
	a = m.M
	aw = V
	aX = O
	aY = bu
	goto f
I:
	es = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < es {
		V = aR
		au = aS
		O = aT
		av = aV
		goto e
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = et
	if et != 0 {
		V = aR
		au = aS
		O = aT
		av = aV
		goto e
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	V = aR
	au = aS
	O = aT
	av = aV
	goto e
b:
	er = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if er == 0 {
		V = l
		au = n
		O = h
		av = o
		goto e
	}
	aR = l
	aS = n
	aT = h
	aU = er
	aV = o
	goto I
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if aQ == 0 {
		l = e
		n = f
		h = d
		o = g
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ep {
		l = e
		n = f
		h = d
		o = g
		goto b
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eq
	if eq != 0 {
		l = e
		n = f
		h = d
		o = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	l = e
	n = f
	h = d
	o = g
	goto b
J:
	e = l0
	f = eo
	d = b
	g = 667
	goto a
c:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(s)+92))
	v = *(*int32)(unsafe.Add(a, uint32(dX)))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(dX))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	if v == aL {
		goto au
	}
	gV = m.G5
	if v != gV {
		goto av
	}
au:
	if v == 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	d2 = 0
	S = d2
	T = d2
	bt = aL
aw:
	Fn6713(m, s, b+28, b+32, b+36)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	d3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = d3 + 1
ax:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d4
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	at = m.Env.PyObject_VectorcallMethod(m, gX, b+4, int32(-2147483647), d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	d5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d5 {
		goto K
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d6
	if d6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d7
	if at == d7 {
		goto ay
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d8 {
		goto L
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d9
	if d9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
L:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bt
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	if aM == eb {
		goto l
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ec {
		goto l
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ed
	if ed != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	if T == 0 {
		goto m
	}
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto m
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ef
	if ef != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	if S == 0 {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eg {
		goto n
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eh
	if eh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aO == 0 {
		goto M
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if gY == U {
		goto M
	}
	gZ = m.Env.PyException_SetTraceback(m, aO, U)
	a = m.M
M:
	aP = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = aO
	if aP == 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ei {
		goto o
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ej
	if ej != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
o:
	if aN == 0 {
		goto p
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ek {
		goto p
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = el
	if el != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
p:
	if U == 0 {
		e = l0
		f = s
		d = b
		g = t
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < em {
		e = l0
		f = s
		d = b
		g = t
		goto a
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = en
	if en != 0 {
		e = l0
		f = s
		d = b
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = l0
	f = s
	d = b
	g = t
	goto a
N:
	fY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fZ = m.G43
	if fY == fZ {
		goto az
	}
	P = 0
	al = A
	c5 = b + 8
	c6 = -2147483648
aA:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	bg = Fn6546(m, al, c5, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	if P == c7 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		goto O
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = db
	if db != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if bg != 0 {
		goto aB
	}
	e = l0
	f = l1
	d = b
	g = 646
	goto a
at:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	if l2 != 0 {
		goto aC
	}
	a3 = 0
	Fn6522(m, a3)
	a = m.M
	Fn6522(m, a3)
	a = m.M
	Fn6522(m, a3)
	a = m.M
	eW = m.G70
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = Fn6711(m, l1, eX)
	a = m.M
	if eY != 0 {
		goto aD
	}
	bV = 657
aE:
	Fn6712(m, l1, ac, ab, ad)
	a = m.M
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	Fn6522(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	Fn6522(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	Fn6522(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	Fn6732(m, r, b+36, b+32, b+28)
	a = m.M
	Fn6713(m, r, b+48, b+44, b+40)
	a = m.M
	Fn6718(m, r, b+24, b+20, b+16)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		aA = F
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bW + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = e9
aF:
	fa = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[22])))
	fb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if bY == 0 {
		goto aG
	}
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, aA, bX)
	a = m.M
	if bZ == 0 {
		a7 = F
		goto r
	}
	af = bZ
aH:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fd = m.G30
	fe = m.G31
	if fc != 0 {
		goto aI
	}
	G = fd
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ag = m.Env.PyObject_VectorcallMethod(m, fg, b+4, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	Fn6522(m, F)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b5 {
		goto P
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b6
	if b6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto Q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	if ag == a5 {
		a7 = a5
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn6522(m, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	fi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn6522(m, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a6
	fj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn6522(m, fj)
	a = m.M
aL:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6712(m, r, fs, ft, fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6583(m, r, fv, fw, fx)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a8
	t = bV
	goto c
as:
	ez = m.G5
	if l2 == ez {
		goto aM
	}
	bx = 606
	if l2 == 0 {
		e = l0
		f = l1
		d = b
		g = bx
		goto a
	}
	eA = m.G1
	eB = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.Env.PyErr_SetString(m, eC, eA+34698)
	a = m.M
	e = l0
	f = l1
	d = b
	g = bx
	goto a
aM:
	w = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	if w == 0 {
		l = l0
		n = l1
		h = b
		o = 628
		goto b
	}
	by = 628
	bz = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[24])))
	eE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[25])))
	eF = m.Env.PyDict_SetItem(m, w, eD, eE)
	a = m.M
	if eF < 0 {
		e = l0
		f = l1
		d = b
		g = by
		goto a
	}
	W = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[26])))
	eH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[27])))
	eI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[28])))
	eJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	ax = Fn6547(m, W+779696, 8, eG, c, eH, eI, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	if ax == 0 {
		e = l0
		f = l1
		d = b
		g = by
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = w
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
	if X == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	if X != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ax
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	x = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	bB = 636
	if x == bA {
		e = l0
		f = l1
		d = b
		g = bB
		goto a
	}
	bC = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[24])))
	eL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[25])))
	eM = m.Env.PyDict_SetItem(m, x, eK, eL)
	a = m.M
	if eM < 0 {
		e = l0
		f = l1
		d = b
		g = bB
		goto a
	}
	Y = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[30])))
	eO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[27])))
	eP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[28])))
	eQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
	aZ = Fn6547(m, Y+779712, 0, eN, c, eO, eP, eQ)
	a = m.M
	if aZ == 0 {
		l = l0
		n = l1
		h = b
		o = 636
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = x
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
	if Z == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aZ
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	bD = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[28])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[32])))
	eS = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a1, eS)
	a = m.M
	if aa == a0 {
		goto aN
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bE {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bE + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	A = aa
	goto N
aN:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto S
	}
	eT = m.G11
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, bF, eU)
	a = m.M
	if eV != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	e = l0
	f = l1
	d = b
	g = 646
	goto a
S:
	a2 = Fn6556(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	if a2 != 0 {
		A = a2
		goto N
	}
	e = l0
	f = l1
	d = b
	g = 646
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	cR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cR + 1
aQ:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cS
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	ak = m.Env.PyObject_VectorcallMethod(m, fX, b+4, int32(-2147483647), cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto T
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	if ak == cV {
		eo = l1
		goto J
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cW {
		goto U
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cX
	if cX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	cY = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < cZ {
		aw = l0
		aX = b
		aY = cY
		goto f
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ + 1
	aw = l0
	aX = b
	aY = c0
	goto f
V:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
g:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	fM = m.G6
	if bb == ba {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	z = *(*int32)(unsafe.Add(a, uint32(fM)))
	if I != z {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	aC = bb
aS:
	cB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
u:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = D
	if aD == 0 {
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cE {
		goto v
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cF
	if cF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		goto w
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	if cH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if j == 0 {
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ == 0 {
		goto V
	}
	goto d
W:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fI = m.G30
	fJ = m.G31
	if fH != 0 {
		goto aT
	}
	H = fI
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ce + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	aj = m.Env.PyObject_VectorcallMethod(m, fL, b+4, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto X
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ch {
		goto Y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ci
	if ci != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if aj != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto g
aX:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn6712(m, r, fy, fz, fA)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6712(m, r, fB, fC, fD)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6522(m, fE)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn6522(m, fF)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6522(m, fG)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9
	t = 663
	goto c
r:
	ah = 0
	Fn6522(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	Fn6522(m, a7)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6522(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	fl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6522(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	fm = m.G6
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = Fn6711(m, r, fn)
	a = m.M
	if fo == ah {
		goto aX
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)+88))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = cb
	if aB == cb {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cc {
		goto x
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn6712(m, r, fp, fq, fr)
	a = m.M
	goto aL
aG:
	b3 = m.Env.PyObject_GetAttr(m, aA, bX)
	a = m.M
	if b3 == 0 {
		a7 = F
		goto r
	}
	af = b3
	goto aH
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto g
aY:
	b0 = m.Env.PyObject_GetAttr(m, az, bR)
	a = m.M
	if b0 != 0 {
		ai = b0
		goto W
	}
	goto aa
aD:
	bU = m.G1
	Fn6553(m, bU+57220, 657, bU+2799)
	a = m.M
	Fn6713(m, l1, b+60, b+56, b+52)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	e5 = m.Env.PyThreadState_Get(m)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6583(m, e5, e6, e7, e8)
	a = m.M
	bV = 660
	goto aE
aC:
	if ac == 0 {
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bG {
		goto y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	if ab == bI {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bJ {
		goto z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bK
	if bK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	if ad == 0 {
		goto A
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a4 = eZ
aZ:
	y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if y == 0 {
		goto a0
	}
	e0 = m.G5
	if y != e0 {
		goto a1
	}
a0:
	bN = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if bN != 0 {
		a4 = bN
		goto aZ
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	D = ae
	j = ae
	k = ae
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		az = q
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	az = e2
a3:
	e3 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[22])))
	e4 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if bS == 0 {
		goto aY
	}
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, az, bR)
	a = m.M
	if bT == 0 {
		goto aa
	}
	ai = bT
	goto W
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bO + 1
a4:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bP {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bP + 1
a5:
	e1 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	D = y
	j = e1
	k = ay
	goto a2
aI:
	G = fe
	goto aJ
aT:
	H = fJ
	goto aU
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cl {
		goto ab
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cm
	if cm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	if k == cn {
		goto B
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if D == 0 {
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto C
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	if j == 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto d
	}
	goto V
h:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = D
	if aE == 0 {
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	if k == 0 {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	aF = 663
	if j == 0 {
		t = aF
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		t = aF
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		t = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = aF
	goto c
aR:
	fN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+84))
	if cu&67108864 == 0 {
		goto a6
	}
	fO = Fn6719(m, I, z)
	a = m.M
	bf = fO
ac:
	if bf == 0 {
		goto h
	}
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cA
	if cz == cA {
		goto u
	}
	aC = cz
	goto aS
a6:
	fP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+84))
	if -1 < fQ {
		goto i
	}
	if -1 < cu {
		goto i
	}
	fR = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if fR&1073741824 == 0 {
		goto i
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if fS&64 == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bc == 0 {
		goto a7
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if cv < 1 {
		goto h
	}
	bd = bc + 16
	cw = cv
a8:
	fT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fT == z {
		goto ad
	}
	cx = cw + -1
	if cx == 0 {
		goto h
	}
	bd = bd + 4
	cw = cx
	goto a8
i:
	fV = m.Env.PyErr_GivenExceptionMatches(m, I, z)
	a = m.M
	bf = fV
	goto ac
a7:
	be = I
a9:
	if be == 0 {
		goto ba
	}
	cy = *(*int32)(unsafe.Add(a, uint32(be)+128))
	if cy != z {
		be = cy
		goto a9
	}
	goto ad
ba:
	fU = m.G14
	bf = base.B2i32(z == fU)
	goto ac
az:
	aG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c1 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = c1 + 1
bb:
	c2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c2 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = c2 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c3 {
		goto ae
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c4
	if c4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	P = aG
	al = aH
	c5 = b + 4
	c6 = 1
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bg
	dc = m.Env.PyDict_New(m)
	a = m.M
	if dc == 0 {
		l = l0
		n = l1
		h = b
		o = 647
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dc
	dd = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[28])))
	bh = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[33])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bh, f1)
	a = m.M
	if am == 0 {
		goto bd
	}
	de = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < de {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = de + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	K = am
bf:
	f5 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[34])))
	f6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dh == 0 {
		goto bg
	}
	f7 = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, K, dg)
	a = m.M
	L = f7
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	if L != 0 {
		goto bi
	}
	e = l0
	f = l1
	d = b
	g = 648
	goto a
bd:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto af
	}
	f2 = m.G11
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, df, f3)
	a = m.M
	if f4 != 0 {
		goto bj
	}
	l = l0
	n = l1
	h = b
	o = 648
	goto b
af:
	bi = Fn6556(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	if bi != 0 {
		K = bi
		goto bf
	}
	l = l0
	n = l1
	h = b
	o = 648
	goto b
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bg:
	f8 = m.Env.PyObject_GetAttr(m, K, dg)
	a = m.M
	L = f8
	goto bh
bi:
	di = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < di {
		goto ag
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[35])))
	u = m.Env.PyObject_RichCompare(m, L, ga, int32(5))
	a = m.M
	if u == 0 {
		l = l0
		n = l1
		h = b
		o = 648
		goto b
	}
	gb = m.G31
	if u == gb {
		goto ah
	}
	gc = m.G30
	if u == gc {
		goto ah
	}
	gd = m.G5
	if u != gd {
		goto bk
	}
ah:
	ge = m.G31
	bj = base.B2i32(u == ge)
bl:
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto ai
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	if 0 <= bj {
		goto bm
	}
	e = l0
	f = l1
	d = b
	g = 648
	goto a
bk:
	gf = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bj = gf
	goto bl
bm:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto aj
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = do
	if bj == do {
		goto F
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dp
	dq = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[28])))
	bk = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[36])))
	gh = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bk, gh)
	a = m.M
	if an == dp {
		goto bn
	}
	dr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dr {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dr + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	B = an
bp:
	gl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gm = m.G43
	if gl == gm {
		goto bq
	}
	Q = 0
	ao = B
	dx = b + 8
	dy = -2147483648
br:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	R = Fn6546(m, ao, dx, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	if Q == dz {
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	if dB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dC {
		goto ak
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dD
	if dD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ak:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dE
	dF = 649
	if R == dE {
		e = l0
		f = l1
		d = b
		g = dF
		goto a
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gq = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[37])))
	gr = m.Env.PyDict_SetItem(m, gp, gq, R)
	a = m.M
	if gr < 0 {
		e = l0
		f = l1
		d = b
		g = dF
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto F
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
F:
	dI = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[28])))
	bm = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[38])))
	gt = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bm, gt)
	a = m.M
	if ap == 0 {
		goto bs
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = ap
bu:
	p = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	if p != 0 {
		goto bv
	}
	l = l0
	n = l1
	h = b
	o = 651
	goto b
bn:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto al
	}
	gi = m.G11
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, ds, gj)
	a = m.M
	if gk != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	e = l0
	f = l1
	d = b
	g = 649
	goto a
al:
	bl = Fn6556(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	if bl != 0 {
		B = bl
		goto bp
	}
	e = l0
	f = l1
	d = b
	g = 649
	goto a
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bq:
	aI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dt {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dt + 1
bx:
	du = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < du {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	dv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dv {
		goto am
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dw
	if dw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
am:
	Q = aI
	ao = aJ
	dx = b + 4
	dy = 1
	goto br
bs:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto an
	}
	gu = m.G11
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, dK, gv)
	a = m.M
	if gw != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	e = l0
	f = l1
	d = b
	g = 651
	goto a
an:
	bn = Fn6556(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	if bn != 0 {
		aq = bn
		goto bu
	}
	e = l0
	f = l1
	d = b
	g = 651
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bv:
	bo = 651
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[39])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gA = m.Env.PyDict_SetItem(m, p, gy, gz)
	a = m.M
	if gA < 0 {
		e = l0
		f = l1
		d = b
		g = bo
		goto a
	}
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[40])))
	gD = m.G31
	gE = m.Env.PyDict_SetItem(m, p, gC, gD)
	a = m.M
	if gE < 0 {
		e = l0
		f = l1
		d = b
		g = bo
		goto a
	}
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[41])))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gI = m.Env.PyDict_SetItem(m, p, gG, gH)
	a = m.M
	if gI < 0 {
		e = l0
		f = l1
		d = b
		g = bo
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gK = Fn6782(m, p, gJ)
	a = m.M
	if !(0 <= gK) {
		aR = l0
		aS = l1
		aT = b
		aU = p
		aV = 651
		goto I
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[42])))
	C = Fn6590(m, aq, gM, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	if C == 0 {
		l = l0
		n = l1
		h = b
		o = 651
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		goto ao
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM
	if dM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dN {
		goto ap
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dO
	if dO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dP + 1
bA:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[43])))
	ar = m.Env.PyObject_VectorcallMethod(m, gO, b+4, int32(-2147483647), dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	Fn6522(m, C)
	a = m.M
	if ar == 0 {
		V = l0
		au = l1
		O = b
		av = 652
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dR {
		goto aq
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dS
	if dS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dT {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dT + 1
bB:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[44])))
	dU = m.Env.PyObject_VectorcallMethod(m, gQ, b+4, int32(-2147483647), bp)
	a = m.M
	Fn6522(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	if dU == 0 {
		t = 655
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dU
	Fn6718(m, l1, b+48, b+44, b+40)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dV {
		dW = bq
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dV + 1
	gR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dW = gR
bC:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gU
	Fn6576(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bv = b
	bw = dW
	goto H
av:
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d0 + 1
bD:
	as = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if as != 0 {
		goto bE
	}
	bs = 0
ar:
	S = bs
	T = br
	bt = v
	goto aw
bE:
	d1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d1 {
		bs = as
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d1 + 1
	bs = as
	goto ar
ay:
	Fn6712(m, s, T, bt, S)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6522(m, g0)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn6522(m, g1)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6522(m, g2)
	a = m.M
	eo = s
	goto J
}
func Fn7379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, e1, b, c, e2, e3, bT, e4, e5, e6, bU, bV, e7, aY, e8, X int32
	var bW, bX, e9, fa, fb, aZ, a0, a1, a2, bY, bZ, fc, fd, b0, fe, b1 int32
	var b2, ff, b3, at, Y, b4, Z, fg, b5, fh, fi, fj, fk, fl, b6, b7 int32
	var fm, b8, b9, ca, cb, fn, o, fo, fp, au, av, cc, cd, ce, cf, aa int32
	var F, cg, ch, fq, a3, ci, cj, ck, cl, fr, a4, x, fs, cm, a5, cn int32
	var a6, co, ft, y, z, A, cp, fu, a7, fv, ab, cq, cr, fw, fx, fy int32
	var cs, ac, ct, fz, G, cu, cv, cw, cx, cy, cz, fA, aw, cA, cB, a8 int32
	var H, I, J, cC, cD, cE, cF, cG, cH, cI, ax, fB, cJ, a9, cK, fC int32
	var g, h, i, ay, cL, fD, cM, p, j, fE, cN, fF, fG, fH, fI, fJ int32
	var cO, ba, cP, bb, bc, cQ, cR, bd, cS, fK, ad, cT, fL, be, bf, bg int32
	var fM, q, fN, fO, bh, bi, cU, cV, cW, cX, ae, cY, bj, cZ, af, c0 int32
	var c1, c2, c3, c4, bk, c5, c6, az, B, C, c7, c8, fP, bl, c9, da int32
	var bm, db, dc, bn, dd, de, df, aA, dg, dh, di, dj, dk, dl, dm, fQ int32
	var fR, fS, K, L, N, O, dn, do, fT, r, fU, fV, aB, bo, dp, dq int32
	var dr, ds, ag, P, dt, du, fW, Q, dv, dw, dx, dy, dz, dA, dB, dC int32
	var fX, fY, aC, dD, dE, bp, aD, aE, bq, dF, fZ, dG, f0, f1, R, br int32
	var f2, dH, dI, dJ, f3, ah, dK, dL, f4, f5, f6, f7, f8, bs, s, bt int32
	var aF, aG, S, T, dM, dN, dO, f9, aH, dP, dQ, bu, dR, dS, ai, dT int32
	var bv, dU, ga, dV, aj, gb, dW, gc, gd, ge, gf, gg, dX, gh, t, gi int32
	var gj, U, ak, dY, dZ, bw, bx, d0, d1, aI, u, D, aJ, gk, al, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, gl, ea, aK, eb, ec, aL, ed, ee, f int32
	var am, gm, e, ef, gn, gp, by, gq, eg, k, gr, gs, gt, gu, gv, aM int32
	var eh, ei, gw, ej, gx, aN, bz, ek, el, em, en, an, eo, bA, bB, bC int32
	var gy, gz, bD, ep, gA, bE, gB, eq, l, gC, gD, gE, gF, gG, aO, er int32
	var es, gH, gI, gJ, gK, gL, et, gM, gN, gO, gP, gQ, eu, gR, gS, gT int32
	var gU, n, gV, gW, gX, gY, gZ, aP, ev, ew, bF, bG, v, ex, g0, g1 int32
	var bH, aQ, ao, ey, aR, ez, g2, ap, bI, eA, g3, eB, bJ, eC, g4, eD int32
	var g5, bK, eE, g6, eF, bL, eG, eH, aS, bM, eI, g7, eJ, g8, bN, eK int32
	var eL, bO, eM, g9, eN, ha, hb, bP, V, eO, eP, aq, bQ, eQ, hc, eR int32
	var bR, eS, hd, eT, he, d, aT, eU, eV, aU, eW, eX, aV, eY, eZ, hf int32
	var e0, w, E, hg, aW, aX int32
	var bS int64
	var hh, hi, ar, as float64
	_ = f8
	W = 0
	e1 = m.G0
	b = e1 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch e2 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	case 5:
		goto az
	case 6:
		goto aA
	case 7:
		goto aB
	default:
		aW = b
		aX = W
	}
n:
	m.G0 = aW + 32
	return aX
f:
	hg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aW = E
	aX = hg
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7081(m, l0)
	a = m.M
	E = w
	goto f
a:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aT == 0 {
		goto o
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eU {
		goto o
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV
	if eV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
o:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aU == 0 {
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eW {
		goto p
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eX
	if eX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
p:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aV == 0 {
		goto q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eY {
		goto q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eZ
	if eZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
q:
	hf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hf == 0 {
		w = b
		goto d
	}
	Fn7332(m, 1)
	a = m.M
	e0 = m.G1
	Fn7068(m, e0+4122, d, e0+1506)
	a = m.M
	w = b
	goto d
k:
	m.Env.PyErr_Clear(m)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eO {
		goto N
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eP
	if eP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
N:
	aq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	if aq != 0 {
		goto aC
	}
	d = 373
	goto a
r:
	aF = bs
	aG = bt
s:
	switch aG {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	if aL == 0 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		goto t
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ee
	if ee != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gm = m.G35
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if am != gm {
		goto aF
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gn = m.G35
	if ef != gn {
		goto aG
	}
	hh = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hi = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_eq(hh, hi) != 0 {
		goto c
	}
b:
	ap = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	if ap != 0 {
		goto aH
	}
	d = 366
	goto a
O:
	d = 363
	goto a
P:
	f4 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f4
	f5 = m.G1
	f6 = m.G10
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, f5+30653, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto O
Q:
	bs = dK
	s = dL
	bt = 0
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	aE = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	if aE != 0 {
		goto aI
	}
	d = 361
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aD = bp
	goto u
aJ:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		r = ax
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = do + 1
	fT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = fT
aK:
	fU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fV = m.G43
	if fU == fV {
		goto aL
	}
	ag = r
	P = dn
	dt = -2147483647
	du = b + 12
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	fW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fW
	Q = Fn7060(m, ag, du, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	if P == 0 {
		goto w
	}
	dv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dv {
		goto w
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dw
	if dw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy
	if dy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	dz = 360
	if Q == 0 {
		d = dz
		goto a
	}
	dA = Fn7328(m, l0, Q, b+28)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dB {
		goto S
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dC
	if dC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if dA == 1 {
		goto aN
	}
	if dA != 0 {
		d = dz
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bp = fX
	goto v
g:
	Fn7336(m, l1, N, K, O)
	a = m.M
	d = L
	goto a
aO:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fR
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	fS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fS
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	E = b
	goto f
l:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		goto aP
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = c8 + 1
aP:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c9 {
		goto T
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = da
	if da != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	db = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < db {
		goto U
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dc
	if dc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dd {
		goto V
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = de
	if de != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
V:
	df = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = az
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	if aA == dg {
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dh {
		goto x
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = di
	if di != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if C == 0 {
		w = b
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dl {
		w = b
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dm
	if dm != 0 {
		w = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = b
	goto d
i:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	fD = m.G63
	cM = 355
	if cL == ay {
		K = g
		L = cM
		N = h
		O = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	j = *(*int32)(unsafe.Add(a, uint32(fD)))
	if p == j {
		goto aQ
	}
	fE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if cN&67108864 == 0 {
		goto aR
	}
	fF = Fn7335(m, p, j)
	a = m.M
	be = fF
W:
	if be == 0 {
		K = g
		L = cM
		N = h
		O = i
		goto g
	}
aQ:
	bf = m.G1
	Fn7068(m, bf+4106, 355, bf+1506)
	a = m.M
	Fn7331(m, l1, b+24, b+20, b+16)
	a = m.M
	bg = 357
	fM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[45])))
	q = Fn7058(m, fM)
	a = m.M
	if q == 0 {
		K = g
		L = bg
		N = h
		O = i
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fO = m.G43
	if fN == fO {
		goto aS
	}
	ae = q
	cY = b + 12
	bj = 0
	cZ = -2147483648
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	af = Fn7060(m, ae, cY, cZ)
	a = m.M
	Fn7023(m, bj)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c0 {
		goto X
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c1
	if c1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	if af == 0 {
		K = g
		L = bg
		N = h
		O = i
		goto g
	}
	c2 = Fn7328(m, l0, af, b+28)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c3 {
		goto Y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c4
	if c4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	if c2 == 1 {
		goto aO
	}
	if c2 != 0 {
		K = g
		L = bg
		N = h
		O = i
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < c5 {
		az = g
		B = h
		C = i
		goto l
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = c6
	if c6 != 0 {
		az = g
		B = h
		C = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	az = g
	B = h
	C = i
	goto l
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	if I == cC {
		goto A
	}
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cD {
		goto A
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if H == 0 {
		goto B
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto B
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if J == 0 {
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		goto C
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fB = m.G5
	cJ = base.B2i32(ax == fB)
	if cJ == 0 {
		goto aJ
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cK {
		aD = a9
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cK + 1
	fC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = fC
	goto u
Z:
	fo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fp = m.G43
	if fo == fp {
		goto aU
	}
	aa = o
	F = 0
	cg = b + 12
	ch = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	fq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fq
	a3 = Fn7060(m, aa, cg, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	if F == 0 {
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ck {
		goto aa
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cl
	if cl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if a3 != 0 {
		goto aW
	}
	d = 353
	goto a
aB:
	if l2 != 0 {
		goto aX
	}
	d = 373
	goto a
aA:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	if l2 != 0 {
		dK = l2
		dL = b9
		goto Q
	}
	d = 369
	goto a
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	if l2 != 0 {
		goto aY
	}
	d = 364
	goto a
ay:
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	if l2 != 0 {
		goto aZ
	}
	Y = 363
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b4 == 0 {
		d = Y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if Z == 0 {
		d = Y
		goto a
	}
	fg = m.G63
	b5 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if Z == b5 {
		V = at
		goto k
	}
	fh = m.G22
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.G29
	if Z == fi {
		d = Y
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	if Z == fk {
		d = Y
		goto a
	}
	fl = Fn7105(m, Z, b5)
	a = m.M
	if fl == 0 {
		d = Y
		goto a
	}
	V = at
	goto k
ax:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ff
	if l2 != 0 {
		goto a0
	}
	d = 360
	goto a
aw:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bS
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bS
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fe
	if l2 != 0 {
		az = b2
		B = b0
		C = b1
		goto l
	}
	K = b2
	L = 357
	N = b0
	O = b1
	goto g
av:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bY
	if l2 == bY {
		g = a0
		h = a1
		i = a2
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bZ {
		a8 = l2
		H = a0
		I = a1
		J = a2
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bZ + 1
	a8 = l2
	H = a0
	I = a1
	J = a2
	goto z
au:
	e3 = m.G5
	if l2 == e3 {
		goto a1
	}
	bT = 349
	if l2 == 0 {
		d = bT
		goto a
	}
	e4 = m.G1
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetString(m, e6, e4+34790)
	a = m.M
	d = bT
	goto a
a1:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU
	bV = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[46])))
	aY = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[47])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aY, e8)
	a = m.M
	if X == bU {
		goto a2
	}
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bW {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bW + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	o = X
	goto Z
a2:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto ab
	}
	e9 = m.G11
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, bX, fa)
	a = m.M
	if fb != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	d = 353
	goto a
ab:
	aZ = Fn7071(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	if aZ != 0 {
		o = aZ
		goto Z
	}
	d = 353
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
a0:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b3 {
		bp = l2
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b3 + 1
	bp = l2
	goto v
aZ:
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b6 + 1
a5:
	bs = l2
	s = at
	bt = 1
	goto r
aY:
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b8 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b8 + 1
a6:
	bs = l2
	s = b7
	bt = 2
	goto r
aX:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		w = b
		goto d
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = cb + 1
	w = b
	goto d
aU:
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cc + 1
a7:
	cd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cd {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cd + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		goto ac
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cf
	if cf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	aa = av
	F = au
	cg = b + 8
	ch = 2
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a4 = fr
a9:
	x = *(*int32)(unsafe.Add(a, uint32(a4)))
	if x == 0 {
		goto ba
	}
	fs = m.G5
	if x != fs {
		goto bb
	}
ba:
	cm = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if cm != 0 {
		a4 = cm
		goto a9
	}
	a5 = 0
	y = a5
	z = a5
	A = a5
bc:
	cp = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[46])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[48])))
	fv = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a7, fv)
	a = m.M
	if ab == 0 {
		goto bd
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	ac = ab
bf:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	fz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fz
	G = Fn7060(m, ac, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto ad
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw
	if G == cw {
		g = y
		h = z
		i = A
		goto i
	}
	cx = Fn7328(m, l0, G, b+28)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ae:
	if cx == 1 {
		goto bg
	}
	if cx != 0 {
		g = y
		h = z
		i = A
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a8 = fA
	H = y
	I = z
	J = A
	goto z
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cn + 1
bh:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	co = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < co {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = co + 1
bi:
	ft = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	z = a6
	A = ft
	goto bc
bd:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bj
	}
	fw = m.G11
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cr, fx)
	a = m.M
	if fy == 0 {
		g = y
		h = z
		i = A
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cs = Fn7071(m, a7)
	a = m.M
	if cs == 0 {
		g = y
		h = z
		i = A
		goto i
	}
	ac = cs
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cA {
		goto E
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cB
	if cB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	E = b
	goto f
aR:
	fG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+84))
	if -1 < fH {
		goto m
	}
	if -1 < cN {
		goto m
	}
	fI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if fI&1073741824 == 0 {
		goto m
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if fJ&64 == 0 {
		goto m
	}
	cO = 1
	if p == j {
		ad = cO
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if ba == 0 {
		goto bk
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if 1 <= cP {
		goto bl
	}
	cT = 0
bm:
	be = cT
	goto W
m:
	fL = m.Env.PyErr_GivenExceptionMatches(m, p, j)
	a = m.M
	be = fL
	goto W
j:
	cT = ad
	goto bm
bk:
	bd = p
bn:
	if bd == 0 {
		goto bo
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bd)+128))
	if cS != j {
		bd = cS
		goto bn
	}
	ad = cO
	goto j
bl:
	bb = ba + 16
	bc = cP + -1
bp:
	cQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	cR = base.B2i32(cQ == j)
	if cQ == j {
		ad = cR
		goto j
	}
	if bc != 0 {
		bb = bb + 4
		bc = bc + -1
		goto bp
	}
	ad = cR
	goto j
bo:
	fK = m.G14
	ad = base.B2i32(j == fK)
	goto j
aS:
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cU {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cU + 1
bq:
	cV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cV {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cV + 1
br:
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cW {
		goto af
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	if cX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	ae = bh
	cY = b + 8
	bj = bi
	cZ = 1
	goto aT
aL:
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	bo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dp {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dp + 1
bs:
	dq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dq {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dq + 1
bt:
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto ag
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ds
	if ds != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	ag = bo
	P = aB
	dt = 2
	du = b + 8
	goto aM
aN:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cJ
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aC == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	E = b
	goto f
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dF {
		dG = bq
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dF + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dG = fZ
bu:
	f0 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(f0))) = dG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aE
	f1 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	br = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[49])))
	if br != f2 {
		goto bv
	}
	dH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dH {
		ah = R
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dH + 1
	ah = R
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	if ah == 0 {
		goto O
	}
	dK = aD
	dL = ah
	goto Q
bv:
	dI = *(*int32)(unsafe.Add(a, uint32(br)+40))
	if dI == 0 {
		goto P
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto P
	}
	f3 = m.T0[dJ].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	ah = f3
	goto ah
G:
	aF = bP
	aG = 2
	goto s
bw:
	aF = f9
	aG = 1
	goto s
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dX {
		t = ai
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dX + 1
	gh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = gh
by:
	gi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gj = m.G43
	if gi == gj {
		goto bz
	}
	aI = -2147483647
	u = 0
	D = t
	aJ = b + 12
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	gk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gk
	al = Fn7060(m, D, aJ, aI)
	a = m.M
	if u == 0 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d4 {
		goto ai
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d5
	if d5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	d6 = 364
	if al == 0 {
		d = d6
		goto a
	}
	d7 = Fn7328(m, l0, al, b+28)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d8 {
		goto aj
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d9
	if d9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aj:
	if d7 == 1 {
		goto bA
	}
	if d7 != 0 {
		d = d6
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bP = gl
	goto G
bB:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dV == 0 {
		d = T
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if aj == 0 {
		d = T
		goto a
	}
	gb = m.G63
	dW = *(*int32)(unsafe.Add(a, uint32(gb)))
	if aj == dW {
		V = s
		goto k
	}
	gc = m.G22
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.G29
	if aj == gd {
		d = T
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	if aj == gf {
		d = T
		goto a
	}
	gg = Fn7105(m, aj, dW)
	a = m.M
	if gg != 0 {
		V = s
		goto k
	}
	d = T
	goto a
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	dR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dR {
		goto ak
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dS
	if dS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dT = m.G5
	if ai != dT {
		goto bx
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dU {
		bP = bv
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dU + 1
	ga = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = ga
	goto G
aD:
	S = Fn7349(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	T = 363
	if S == 0 {
		d = T
		goto a
	}
	dM = Fn7328(m, l0, S, b+28)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dN {
		goto al
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dO
	if dO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if dM == 1 {
		goto bC
	}
	if dM != 0 {
		goto bB
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto bw
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dP {
		goto J
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dQ
	if dQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	E = b
	goto f
bz:
	U = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dY {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dY + 1
bD:
	dZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dZ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dZ + 1
bE:
	bw = 2
	bx = b + 8
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		aI = bw
		u = U
		D = ak
		aJ = bx
		goto H
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d1
	if d1 != 0 {
		aI = bw
		u = U
		D = ak
		aJ = bx
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aI = bw
	u = U
	D = ak
	aJ = bx
	goto H
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = base.B2i32(ai == dT)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aK == ea {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eb {
		goto K
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ec
	if ec != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	E = b
	goto f
am:
	aG = 0
	goto s
an:
	hb = m.Env.PyList_Append(m, ao, aQ)
	a = m.M
	if hb != -1 {
		goto am
	}
	d = 371
	goto a
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if ey <= aR {
		goto an
	}
	if aR <= ey>>1 {
		goto an
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ez {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ez + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aR + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(g2+aR<<2))) = aQ
	goto am
L:
	if bH != 0 {
		goto b
	}
	goto c
bG:
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = g0 - g1
	goto L
bH:
	d = 365
	goto a
ao:
	if ex == 0 {
		goto c
	}
	goto b
e:
	if v < 0 {
		goto bH
	}
	ex = v
	goto ao
M:
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	v = bG
	goto e
h:
	n = m.Env.PyObject_RichCompare(m, f, e, int32(3))
	a = m.M
	if n != 0 {
		goto bI
	}
	d = 365
	goto a
aF:
	gw = m.G36
	if am != gw {
		goto bJ
	}
	if f == e {
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gx = m.G36
	if ej != gx {
		goto bK
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN != bz {
		goto bL
	}
	an = int32(uint32(aN) >> 3)
bM:
	if an == 0 {
		goto c
	}
	if an == 1 {
		goto bG
	}
	eo = an<<2 + 8
	bA = f + eo
	bB = an
	bC = e + eo
bN:
	gy = *(*int32)(unsafe.Add(a, uint32(bA)))
	gz = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = gy - gz
	if uint32(bB) < 2 {
		bH = bD
		goto L
	}
	ep = -4
	if bD == 0 {
		bA = bA + ep
		bB = bB + -1
		bC = bC + ep
		goto bN
	}
	bH = bD
	goto L
aG:
	gp = m.G36
	if ef != gp {
		goto h
	}
	ar = *(*float64)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(by) {
		goto bO
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ne(ar, base.F64_convert_i32_s(gq*(1-by&3))) != 0 {
		goto b
	}
	goto c
bO:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ar)<<1) {
		goto b
	}
	eg = by & 3
	if base.F64_ge(ar, float64(0)) == 0 {
		goto bP
	}
	if 1 < uint32(eg) {
		goto b
	}
	if base.F64_lt(ar, float64(1.073741824e+09)) != 0 {
		goto b
	}
bQ:
	k = m.Env.PyObject_RichCompare(m, f, e, int32(3))
	a = m.M
	if k != 0 {
		goto bR
	}
	d = 365
	goto a
bP:
	if eg == 0 {
		goto b
	}
	if base.F64_gt(ar, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bQ
bR:
	gr = m.G31
	if k == gr {
		goto ap
	}
	gs = m.G30
	if k == gs {
		goto ap
	}
	gt = m.G5
	if k != gt {
		goto bS
	}
ap:
	gu = m.G31
	aM = base.B2i32(k == gu)
bT:
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		v = aM
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei == 0 {
		bF = k
		bG = aM
		goto M
	}
	v = aM
	goto e
bS:
	gv = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aM = gv
	goto bT
bJ:
	gH = m.G17
	if am != gH {
		goto bU
	}
	if f == e {
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gJ = m.G17
	if gI != gJ {
		goto h
	}
	gK = m.Env.PyUnicode_Equal(m, f, e)
	a = m.M
	if gK != 0 {
		goto c
	}
	goto b
bK:
	gA = m.G35
	if ej != gA {
		goto h
	}
	as = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bE) {
		goto bV
	}
	gB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_eq(as, base.F64_convert_i32_s(gB*(1-bE&3))) != 0 {
		goto c
	}
	goto b
bL:
	ek = 3
	el = aN & ek
	if el != bz&ek {
		goto b
	}
	em = 3
	en = int32(uint32(aN) >> (uint(em) % 32))
	if base.B2i32(en-int32(uint32(bz)>>(uint(em)%32)) != 0)&base.B2i32(el != 1) != 0 {
		goto b
	}
	an = en
	goto bM
bV:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(as)<<1) {
		goto b
	}
	eq = bE & 3
	if base.F64_ge(as, float64(0)) == 0 {
		goto bW
	}
	if 1 < uint32(eq) {
		goto b
	}
	if base.F64_lt(as, float64(1.073741824e+09)) != 0 {
		goto b
	}
bX:
	l = m.Env.PyObject_RichCompare(m, f, e, int32(3))
	a = m.M
	if l != 0 {
		goto bY
	}
	d = 365
	goto a
bW:
	if eq == 0 {
		goto b
	}
	if base.F64_gt(as, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bX
bY:
	gC = m.G31
	if l == gC {
		goto aq
	}
	gD = m.G30
	if l == gD {
		goto aq
	}
	gE = m.G5
	if l != gE {
		goto bZ
	}
aq:
	gF = m.G31
	aO = base.B2i32(l == gF)
b0:
	er = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < er {
		v = aO
		goto e
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = es
	if es == 0 {
		bF = l
		bG = aO
		goto M
	}
	v = aO
	goto e
bZ:
	gG = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aO = gG
	goto b0
bU:
	gL = m.G37
	if am != gL {
		goto b1
	}
	if f == e {
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gM = m.G37
	if et != gM {
		goto b2
	}
	gN = Fn7380(m, f, e)
	a = m.M
	if gN == 0 {
		goto c
	}
	goto b
b1:
	gQ = m.G38
	if am != gQ {
		goto h
	}
	if f == e {
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gR = m.G38
	if eu != gR {
		goto b3
	}
	gS = Fn7382(m, f, e)
	a = m.M
	if gS == 0 {
		goto c
	}
	goto b
b2:
	gO = m.G38
	if et != gO {
		goto h
	}
	gP = Fn7381(m, f, e)
	a = m.M
	if gP == 0 {
		goto c
	}
	goto b
b3:
	gT = m.G37
	if eu != gT {
		goto h
	}
	gU = Fn7383(m, f, e)
	a = m.M
	ex = gU
	goto ao
bI:
	gV = m.G31
	if n == gV {
		goto ar
	}
	gW = m.G30
	if n == gW {
		goto ar
	}
	gX = m.G5
	if n != gX {
		goto b4
	}
ar:
	gY = m.G31
	aP = base.B2i32(n == gY)
b5:
	ev = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ev {
		v = aP
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ew
	if ew != 0 {
		v = aP
		goto e
	}
	bF = n
	bG = aP
	goto M
b4:
	gZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aP = gZ
	goto b5
aH:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eA {
		eB = bI
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eA + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eB = g3
b6:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = eB
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eC {
		eD = bJ
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eC + 1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eD = g4
b7:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = eD
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	Fn7023(m, g5)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eE {
		eF = bK
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eE + 1
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eF = g6
b8:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eG {
		goto as
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eH
	if eH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
as:
	aS = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	if aS == 0 {
		d = 368
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eI {
		eJ = bM
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eI + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eJ = g7
b9:
	g8 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(g8))) = eJ
	bN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aS
	eK = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eK {
		goto at
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eL
	if eL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
at:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eM {
		eN = bO
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eM + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eN = g9
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	ha = Fn7350(m, eN)
	a = m.M
	aW = b
	aX = ha
	goto n
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eQ {
		eR = bQ
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eQ + 1
	hc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eR = hc
cb:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = eR
	bR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eS {
		eT = bR
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eS + 1
	hd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eT = hd
cc:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = eT
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	he = Fn7350(m, aq)
	a = m.M
	aW = b
	aX = he
	goto n
}
func Fn7759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, e0, b, c, e1, e2, bK, e3, e4, e5, e6, bL, aS, e7, bM, e8 int32
	var e9, r, fa, fb, fc, fd, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var aD, fe, ff, ab, aT, bX, bY, fg, bZ, aE, fh, fi, fj, fk, b0, fl int32
	var aU, b1, fm, fn, b2, b3, b4, b5, b6, b7, aV, b8, b9, ca, fo, cb int32
	var aW, fp, cc, fq, fr, o, cd, ce, fs, ft, fu, fv, aX, cf, aY, cg int32
	var ch, ci, cj, aF, aZ, ck, cl, fw, u, fx, y, cm, fy, a0, fz, cn int32
	var v, fA, fB, fC, fD, fE, aG, co, cp, fF, ac, a1, cq, a2, cr, cs int32
	var ct, cu, ad, cv, a3, a4, a5, fG, fH, a6, cw, fI, fJ, ae, fK, cx int32
	var fL, cy, a7, fM, cz, fN, fO, z, cA, cB, cC, k, fP, w, fQ, cD int32
	var cE, fR, cF, cG, fS, fT, fU, cH, fV, cI, cJ, fW, fX, cK, cL, fY int32
	var cM, fZ, cN, f0, cO, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb int32
	var j, af, cP, cQ, cR, gc, gd, I, a8, cS, cT, cU, ge, gf, gg, gh int32
	var gi, gj, gk, gl, cV, cW, gm, B, n, cX, cY, a9, s, gn, gp, ba int32
	var ag, bb, cZ, bc, c0, c1, c2, c3, ah, c4, bd, be, bf, gq, gr, bg int32
	var c5, gs, c6, gt, gu, ai, c7, aH, c8, gv, c9, bh, gw, da, gx, gy int32
	var A, db, dc, dd, p, gz, C, de, df, gA, aj, bi, dg, bj, dh, di int32
	var dj, dk, ak, dl, bk, bl, bm, gB, gC, bn, dm, gD, gE, gF, gG, bo int32
	var gH, gI, al, dn, aI, am, do, dp, dq, dr, gJ, gK, x, ds, gL, gM int32
	var J, an, dt, du, bp, bq, dv, dw, aJ, ao, aK, D, gN, K, dx, dy int32
	var dz, br, bs, dA, dB, gO, bt, E, gP, dC, bu, dD, bv, dE, gQ, L int32
	var N, O, gR, dF, bw, gS, dG, gT, gU, t, dH, dI, gV, gW, P, dJ int32
	var bx, dK, dL, dM, dN, dO, dP, dQ, gX, aL, dR, dS, gY, gZ, ap, dT int32
	var aM, aq, dU, dV, dW, dX, aN, g0, g1, g2, g3, dY, dZ, d0, d1, ar int32
	var as, by, d2, d3, d4, g4, d5, bz, g5, d6, g6, g7, q, d7, d8, g8 int32
	var g9, ha, at, d9, bA, ea, eb, ec, ed, ee, ef, eg, Q, R, S, T int32
	var au, eh, U, ei, V, ej, av, aO, hb, hc, aw, hd, ek, el, bB, em int32
	var bC, en, he, hf, ax, eo, hg, ep, eq, W, er, bD, es, et, F, hh int32
	var hi, hj, hk, hl, hm, hn, eu, bE, ho, ev, hp, hq, G, bF, ew, ex int32
	var ey, hr, ez, bG, hs, eA, ht, hu, H, eB, hv, eC, X, hw, Y, eD int32
	var eE, eF, Z, eG, eH, eI, hx, eJ, eK, eL, eM, bH, hy, hz, eN, hA int32
	var d, e, eO, ay, az, aA, aB, aC, eP, eQ, g, h, f, i, aP, eR int32
	var eS, aQ, eT, eU, hB, eV, aR, bI, bJ, hC, eW, eX int32
	var aa, hD float64
	var hE, hF, eY, eZ int64
	_ = f9
	l = 0
	e0 = m.G0
	b = e0 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch e1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
		eW = b
		eX = l
	}
an:
	m.G0 = eW + 64
	return eX
E:
	hC = *(*int32)(unsafe.Add(a, uint32(bJ)+60))
	eW = bJ
	eX = hC
	goto an
n:
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = -1
	Fn7624(m, aR)
	a = m.M
	bJ = bI
	goto E
b:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if aP == 0 {
		goto o
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eR {
		goto o
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eS
	if eS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if aQ == 0 {
		goto p
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eT {
		goto p
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eU
	if eU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
p:
	hB = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if hB == 0 {
		aR = g
		bI = f
		goto n
	}
	eV = m.G1
	Fn7742(m)
	a = m.M
	Fn7613(m, eV+56568, i, eV+2708)
	a = m.M
	aR = g
	bI = f
	goto n
q:
	eP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eP {
		g = ay
		h = az
		f = aA
		i = aC
		goto b
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eQ
	if eQ != 0 {
		g = ay
		h = az
		f = aA
		i = aC
		goto b
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	g = ay
	h = az
	f = aA
	i = aC
	goto b
a:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eO == 0 {
		g = l0
		h = d
		f = b
		i = e
		goto b
	}
	ay = l0
	az = d
	aA = b
	aB = eO
	aC = e
	goto q
c:
	hn = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[50])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ho = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if ev == 0 {
		goto ao
	}
	hp = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, bE, eu)
	a = m.M
	G = hp
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	if G != 0 {
		goto aq
	}
	g = l0
	h = l1
	f = b
	i = 149
	goto b
h:
	T = 0
	Fn7588(m, T)
	a = m.M
	Fn7588(m, T)
	a = m.M
	Fn7588(m, T)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	if au != 0 {
		goto ar
	}
	eh = 0
	av = eh
	aO = eh
r:
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[51])))
	aw = Fn7604(m, hc)
	a = m.M
	if aw != 0 {
		goto as
	}
	Fn7757(m, l1, R, Q, S)
	a = m.M
	d = l1
	e = 160
	goto a
F:
	b7 = l2
	aV = b3
	b8 = b4
	b9 = b5
	ca = b6
G:
	switch aV {
	case 0:
		goto at
	default:
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b7
	Fn7588(m, fK)
	a = m.M
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	Fn7588(m, b9)
	a = m.M
	Fn7588(m, b8)
	a = m.M
	Fn7588(m, ca)
	a = m.M
	fL = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[50])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fM = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cz == cx {
		goto au
	}
	fN = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, a7, cy)
	a = m.M
	z = fN
av:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	if z != 0 {
		goto aw
	}
	g = l0
	h = l1
	f = b
	i = 164
	goto b
H:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto I
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	if bT == bW {
		goto ax
	}
	aD = 141
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[52])))
	ab = Fn7604(m, ff)
	a = m.M
	if ab == 0 {
		g = l0
		h = l1
		f = b
		i = aD
		goto b
	}
	aT = 0
	Fn7645(m, ab, aT, aT, aT)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bX {
		g = l0
		h = l1
		f = b
		i = aD
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY
	if bY != 0 {
		g = l0
		h = l1
		f = b
		i = aD
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	g = l0
	h = l1
	f = b
	i = aD
	goto b
am:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bR
	if l2 == bR {
		Q = bO
		R = bP
		S = bQ
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bS + 1
ay:
	b3 = 1
	b4 = bO
	b5 = bP
	b6 = bQ
	goto F
al:
	e2 = m.G5
	if l2 == e2 {
		goto az
	}
	bK = 125
	if l2 == 0 {
		d = l1
		e = bK
		goto a
	}
	e3 = m.G1
	e4 = m.G10
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetString(m, e5, e3+79133)
	a = m.M
	d = l1
	e = bK
	goto a
az:
	e6 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[53])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e7 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if bM == 0 {
		goto aA
	}
	e8 = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, aS, bL)
	a = m.M
	r = e8
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if r != 0 {
		goto aC
	}
	g = l0
	h = l1
	f = b
	i = 140
	goto b
aA:
	e9 = m.Env.PyObject_GetAttr(m, aS, bL)
	a = m.M
	r = e9
	goto aB
aC:
	fa = m.G31
	if r == fa {
		goto J
	}
	fb = m.G30
	if r == fb {
		goto J
	}
	fc = m.G5
	if r != fc {
		goto aD
	}
J:
	fd = m.G31
	bT = base.B2i32(r == fd)
	goto H
aD:
	bN = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= bN {
		bT = bN
		goto H
	}
	d = l1
	e = 140
	goto a
ax:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = m.Env.PyObject_Size(m, fg)
	a = m.M
	if bZ == -1 {
		d = l1
		e = 143
		goto a
	}
	aE = m.Env.PyLong_FromSsize_t(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	if aE == 0 {
		g = l0
		h = l1
		f = b
		i = 143
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fi = m.G36
	if fh == fi {
		b0 = aE
		goto K
	}
	fj = Fn7760(m, b+56)
	a = m.M
	if 0 <= fj {
		goto aE
	}
	d = l1
	e = 143
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fl = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[54])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b1 {
		b2 = aU
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b1 + 1
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[54])))
	b2 = fn
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b2
	b3 = 0
	b4 = l
	b5 = l
	b6 = l
	goto F
aE:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b0 = fk
	goto K
aG:
	b7 = gX
	aV = 1
	b8 = L
	b9 = N
	ca = O
	goto G
e:
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dU {
		goto L
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dW
	if aq == dW {
		goto aH
	}
	dX = 0
	aN = m.Env.PyLong_FromLong(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	if aN == dX {
		d = l1
		e = af
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	g1 = m.G36
	if g0 == g1 {
		dY = aN
		goto aI
	}
	g2 = Fn7760(m, b+52)
	a = m.M
	if g2 < 0 {
		d = l1
		e = af
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dY = g3
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dY
aJ:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = as + 1
	if as == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	by = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d2 {
		goto N
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = d3
	if d3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
N:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	g4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[50])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g5 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if d6 == d4 {
		goto aK
	}
	g6 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, bz, d5)
	a = m.M
	q = g6
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	d7 = 165
	if q == 0 {
		d = l1
		e = d7
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = d8 + 1
aM:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g8
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	at = m.Env.PyObject_VectorcallMethod(m, ha, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	d9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if d9 < 1073741824 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
t:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ed
	if at == ed {
		d = l1
		e = d7
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ee {
		goto O
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ef
	if ef != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
O:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	aV = eg
	goto G
i:
	aq = base.B2i32(0 < aM)
	goto e
u:
	if ap == 0 {
		aq = ba
		goto e
	}
	if ag&2 != 0 {
		goto aO
	}
	dT = ap
aP:
	aM = dT
	goto i
aQ:
	gY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ap = gY - gZ
	goto u
f:
	gv = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[50])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gw = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if da == 0 {
		goto aR
	}
	gx = m.T0[da].(func(*base.Module, int32, int32) int32)(m, bh, c9)
	a = m.M
	A = gx
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if A != 0 {
		goto aT
	}
	g = l0
	h = l1
	f = b
	i = 154
	goto b
P:
	if c8 != 0 {
		goto c
	}
	goto f
j:
	c8 = int32(uint32(aH^-1) >> 31)
	goto P
v:
	if ai == 0 {
		goto c
	}
	if ac&2 != 0 {
		goto aU
	}
	c7 = ai
aV:
	aH = c7
	goto j
aW:
	gt = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ai = gt - gu
	goto v
at:
	fo = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[50])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fp = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cc == 0 {
		goto aX
	}
	fq = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, aW, cb)
	a = m.M
	o = fq
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	cd = 147
	if o == 0 {
		d = l1
		e = cd
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ce + 1
aZ:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ft
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	aX = m.Env.PyObject_VectorcallMethod(m, fv, b+12, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if cf < 1073741824 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
w:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	if aX == cj {
		d = l1
		e = cd
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aX
	aZ = c + 28
	if aF == 0 {
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ck {
		goto x
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cl
	if cl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fw = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[54])))
	fx = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if u == fx {
		goto Q
	}
	if y == u {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fy = m.G35
	if cm != fy {
		goto a1
	}
	aa = *(*float64)(unsafe.Add(a, uint32(y)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(a0) {
		goto a2
	}
	fz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if base.F64_ge(aa, base.F64_convert_i32_s(fz*(1-a0&3))) == 0 {
		goto f
	}
	goto c
aX:
	fr = m.Env.PyObject_GetAttr(m, aW, cb)
	a = m.M
	o = fr
	goto aY
a0:
	aY = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ch = aY
a4:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto w
a3:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg
	goto a4
k:
	if 0 <= ae {
		c8 = ae
		goto P
	}
	d = l1
	e = 148
	goto a
Q:
	fI = m.Env.PyObject_RichCompare(m, y, u, int32(5))
	a = m.M
	fJ = Fn7605(m, fI)
	a = m.M
	ae = fJ
	goto k
a1:
	fF = m.G36
	if cm != fF {
		goto Q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ac != a1 {
		goto a5
	}
	ad = int32(uint32(ac) >> 3)
a6:
	if ad == 0 {
		goto c
	}
	if ad == 1 {
		goto aW
	}
	cv = ad<<2 + 8
	a3 = ad
	a4 = u + cv
	a5 = y + cv
a7:
	fG = *(*int32)(unsafe.Add(a, uint32(a5)))
	fH = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = fG - fH
	if uint32(a3) < 2 {
		ai = a6
		goto v
	}
	cw = -4
	if a6 == 0 {
		a3 = a3 + -1
		a4 = a4 + cw
		a5 = a5 + cw
		goto a7
	}
	ai = a6
	goto v
a2:
	if uint64(base.I64_reinterpret_f64(aa)<<1) < 18437736874454810624 {
		goto a8
	}
	if base.F64_ge(aa, float64(0)) != 0 {
		goto c
	}
	goto f
a8:
	cn = a0 & 3
	if base.F64_ge(aa, float64(0)) == 0 {
		goto a9
	}
	if 1 < uint32(cn) {
		goto c
	}
	if base.F64_lt(aa, float64(1.073741824e+09)) != 0 {
		goto f
	}
ba:
	v = m.Env.PyObject_RichCompare(m, y, u, int32(5))
	a = m.M
	if v != 0 {
		goto bb
	}
	d = l1
	e = 148
	goto a
a9:
	if cn == 0 {
		goto f
	}
	if base.F64_gt(aa, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto ba
bb:
	fA = m.G31
	if v == fA {
		goto R
	}
	fB = m.G30
	if v == fB {
		goto R
	}
	fC = m.G5
	if v != fC {
		goto bc
	}
R:
	fD = m.G31
	aG = base.B2i32(v == fD)
bd:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		ae = aG
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		ae = aG
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ae = aG
	goto k
bc:
	fE = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aG = fE
	goto bd
a5:
	cq = 3
	a2 = ac & cq
	cr = a1 & cq
	if uint32(cr) < uint32(a2) {
		aH = -1
		goto j
	}
	if uint32(a2) < uint32(cr) {
		aH = 1
		goto j
	}
	cs = 3
	ct = int32(uint32(ac) >> (uint(cs) % 32))
	cu = (ct - int32(uint32(a1)>>(uint(cs)%32))) * (1 - a2)
	if cu != 0 {
		aH = cu
		goto j
	}
	ad = ct
	goto a6
au:
	fO = m.Env.PyObject_GetAttr(m, a7, cy)
	a = m.M
	z = fO
	goto av
aw:
	cA = m.Env.PyObject_Size(m, z)
	a = m.M
	if cA == -1 {
		ay = l0
		az = l1
		aA = b
		aB = z
		aC = 164
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cB {
		goto S
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cC
	if cC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	k = m.Env.PyLong_FromSsize_t(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	if k == 0 {
		g = l0
		h = l1
		f = b
		i = 164
		goto b
	}
	fP = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k == fP {
		goto be
	}
	fQ = m.G5
	if w == fQ {
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(cD) {
		goto bf
	}
	cE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 15 < uint32(cE) {
		goto T
	}
	fR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cF = fR * (1 - cE&3)
	if cF != 0 {
		goto bg
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		j = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cG + 1
	j = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	af = 164
	if j == 0 {
		d = l1
		e = af
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		goto U
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gc = m.G36
	gd = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[57])))
	if cR != gc {
		goto bh
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a8&1 == 0 {
		goto bi
	}
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cS + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	n = I
bk:
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto V
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	s = m.Env.PyLong_FromLong(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	if s == a9 {
		d = l1
		e = af
		goto a
	}
	gn = m.G5
	if n == gn {
		goto W
	}
	gp = m.G5
	if s == gp {
		goto W
	}
	ba = 0
	if s == n {
		aq = ba
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ag != bb {
		goto bl
	}
	ah = int32(uint32(ag) >> 3)
bm:
	if ah == 0 {
		aq = ba
		goto e
	}
	if ah == 1 {
		goto aQ
	}
	c4 = ah<<2 + 8
	bd = ah
	be = s + c4
	bf = n + c4
bn:
	gq = *(*int32)(unsafe.Add(a, uint32(be)))
	gr = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = gq - gr
	if uint32(bd) < 2 {
		ap = bg
		goto u
	}
	c5 = -4
	if bg == 0 {
		bd = bd + -1
		be = be + c5
		bf = bf + c5
		goto bn
	}
	ap = bg
	goto u
be:
	ga = m.G5
	gb = m.Env.PyNumber_Subtract(m, ga, w)
	a = m.M
	j = gb
	goto d
y:
	fX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fX)+48))
	if cK == 0 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if cL == 0 {
		goto l
	}
	fY = m.G41
	cM = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, k, w)
	a = m.M
	if fY != cM {
		j = cM
		goto d
	}
	fZ = m.G41
	cN = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < cN {
		goto l
	}
	f0 = m.G41
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = cO
	if cO != 0 {
		goto l
	}
	f1 = m.G41
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45
	f2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f3
	f6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f7 = m.G10
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, f6+125184, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	d = l1
	e = 164
	goto a
T:
	fV = m.G36
	cI = *(*int32)(unsafe.Add(a, uint32(fV)+48))
	if cI == 0 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if cJ == 0 {
		goto y
	}
	fW = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, k, w)
	a = m.M
	j = fW
	goto d
bf:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if fU&1 == 0 {
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		j = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cH + 1
	j = k
	goto d
bg:
	fS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fT = m.Env.PyLong_FromSsize_t(m, fS*(1-cD&3)-cF)
	a = m.M
	j = fT
	goto d
W:
	gs = m.Env.PyObject_RichCompare(m, s, n, int32(4))
	a = m.M
	c6 = Fn7605(m, gs)
	a = m.M
	if c6 < 0 {
		d = l1
		e = af
		goto a
	}
	aq = c6
	goto e
bl:
	cZ = 3
	bc = ag & cZ
	c0 = bb & cZ
	if uint32(c0) < uint32(bc) {
		aM = -1
		goto i
	}
	if uint32(bc) < uint32(c0) {
		aM = 1
		goto i
	}
	c1 = 3
	c2 = int32(uint32(ag) >> (uint(c1) % 32))
	c3 = (c2 - int32(uint32(bb)>>(uint(c1)%32))) * (1 - bc)
	if c3 != 0 {
		aM = c3
		goto i
	}
	ah = c2
	goto bm
bo:
	g = l0
	h = l1
	f = b
	i = 164
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if B == 0 {
		goto bo
	}
	n = B
	goto bk
bp:
	cV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cT != 0 {
		goto bq
	}
	cW = cV
br:
	gm = m.Env.PyLong_FromLong(m, cW+1)
	a = m.M
	B = gm
	goto g
bh:
	gj = m.G35
	if cR != gj {
		goto bs
	}
	hD = *(*float64)(unsafe.Add(a, uint32(j)+8))
	gk = m.Env.PyFloat_FromDouble(m, base.F64_add(hD, float64(1)))
	a = m.M
	B = gk
	goto g
bi:
	cT = a8 & 2
	cU = int32(uint32(a8) >> 3)
	if cU == 1 {
		goto bp
	}
	if cU != 2 {
		goto bt
	}
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	eY = hE<<30 | hF
	if cT != 0 {
		goto bu
	}
	eZ = eY
bv:
	ge = m.Env.PyLong_FromLongLong(m, eZ+1)
	a = m.M
	B = ge
	goto g
bt:
	gf = m.G36
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+48))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, j, I)
	a = m.M
	B = gi
	goto g
bu:
	eZ = 0 - eY
	goto bv
bs:
	gl = m.Env.PyNumber_Add(m, j, I)
	a = m.M
	B = gl
	goto g
bq:
	cW = 0 - cV
	goto br
aU:
	c7 = 0 - ai
	goto aV
aR:
	gy = m.Env.PyObject_GetAttr(m, bh, c9)
	a = m.M
	A = gy
	goto aS
aT:
	db = m.Env.PyObject_Size(m, A)
	a = m.M
	if db == -1 {
		ay = l0
		az = l1
		aA = b
		aB = A
		aC = 154
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dc {
		goto X
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dd
	if dd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	p = m.Env.PyLong_FromSsize_t(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	if p == 0 {
		g = l0
		h = l1
		f = b
		i = 154
		goto b
	}
	gz = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if p == gz {
		goto Y
	}
	de = 1
	if p == C {
		am = de
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gA = m.G36
	if df != gA {
		goto bw
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aj != bi {
		goto bx
	}
	ak = int32(uint32(aj) >> 3)
by:
	if ak == 0 {
		am = de
		goto m
	}
	if ak == 1 {
		goto bz
	}
	dl = ak<<2 + 8
	bk = ak
	bl = C + dl
	bm = p + dl
bA:
	gB = *(*int32)(unsafe.Add(a, uint32(bm)))
	gC = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = gB - gC
	if uint32(bk) < 2 {
		al = bn
		goto Z
	}
	dm = -4
	if bn == 0 {
		bk = bk + -1
		bl = bl + dm
		bm = bm + dm
		goto bA
	}
	al = bn
Z:
	if al == 0 {
		am = 1
		goto m
	}
	if aj&2 != 0 {
		goto bB
	}
	dn = al
bC:
	aI = dn
z:
	am = int32(uint32(aI^-1) >> 31)
m:
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < do {
		goto aa
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dp
	if dp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dq
	if am == dq {
		goto bD
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dr
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[58])))
	x = Fn7604(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ds = 155
	if x == dr {
		d = l1
		e = ds
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gM = m.G43
	if gL == gM {
		goto bE
	}
	aJ = b + 16
	ao = 0
	aK = -2147483647
	D = x
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	gN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gN
	K = Fn7610(m, D, aJ, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	Fn7588(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dx {
		goto ab
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dy
	if dy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	if K == dz {
		d = l1
		e = ds
		goto a
	}
	br = 0
	Fn7645(m, K, br, br, br)
	a = m.M
	bs = 155
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		g = l0
		h = l1
		f = b
		i = bs
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dB
	if dB != 0 {
		g = l0
		h = l1
		f = b
		i = bs
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g = l0
	h = l1
	f = b
	i = bs
	goto b
bz:
	gH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(C)+12))
	al = gH - gI
	goto Z
ac:
	if 0 <= bo {
		am = bo
		goto m
	}
	d = l1
	e = 154
	goto a
Y:
	gF = m.Env.PyObject_RichCompare(m, p, C, int32(5))
	a = m.M
	gG = Fn7605(m, gF)
	a = m.M
	bo = gG
	goto ac
bw:
	gD = m.G35
	if df != gD {
		goto Y
	}
	gE = Fn7761(m, p, C)
	a = m.M
	bo = gE
	goto ac
bx:
	dg = 3
	bj = aj & dg
	dh = bi & dg
	if uint32(dh) < uint32(bj) {
		aI = -1
		goto z
	}
	if uint32(bj) < uint32(dh) {
		aI = 1
		goto z
	}
	di = 3
	dj = int32(uint32(aj) >> (uint(di) % 32))
	dk = (dj - int32(uint32(bi)>>(uint(di)%32))) * (1 - bj)
	if dk != 0 {
		aI = dk
		goto z
	}
	ak = dj
	goto by
bB:
	dn = 0 - al
	goto bC
bD:
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bt = gO
bF:
	E = *(*int32)(unsafe.Add(a, uint32(bt)))
	if E == 0 {
		goto bG
	}
	gP = m.G5
	if E != gP {
		goto bH
	}
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if dC != 0 {
		bt = dC
		goto bF
	}
	bu = 0
	L = bu
	N = bu
	O = bu
bI:
	gR = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[59])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gS = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dG == 0 {
		goto bJ
	}
	gT = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, bw, dF)
	a = m.M
	t = gT
bK:
	if t == 0 {
		Q = L
		R = N
		S = O
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dH {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dH + 1
bL:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dI
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	P = m.Env.PyObject_VectorcallMethod(m, gW, b+12, int32(-2147483647), dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	dJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if dJ < 1073741824 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
B:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dN
	if P == dN {
		Q = L
		R = N
		S = O
		goto h
	}
	dO = Fn7741(m, l0, P, b+60)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dP {
		goto ad
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ
	if dQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ad:
	if dO == 1 {
		goto bN
	}
	if dO != 0 {
		Q = L
		R = N
		S = O
		goto h
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto aG
bE:
	J = *(*int32)(unsafe.Add(a, uint32(x)+8))
	an = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dt + 1
bO:
	du = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < du {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = du + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	bp = 2
	bq = b + 12
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		aJ = bq
		ao = an
		aK = bp
		D = J
		goto A
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		aJ = bq
		ao = an
		aK = bp
		D = J
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aJ = bq
	ao = an
	aK = bp
	D = J
	goto A
bH:
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dD + 1
bQ:
	bv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dE {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dE + 1
bR:
	gQ = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	L = E
	N = bv
	O = gQ
	goto bI
bJ:
	gU = m.Env.PyObject_GetAttr(m, bw, dF)
	a = m.M
	t = gU
	goto bK
bM:
	bx = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dL = bx
bT:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dM
	if dM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto B
bS:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		goto B
	}
	dL = dK
	goto bT
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dR {
		goto C
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dS
	if dS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bJ = b
	goto E
aO:
	dT = 0 - ap
	goto aP
aH:
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dZ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dZ + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	goto aJ
aK:
	g7 = m.Env.PyObject_GetAttr(m, bz, d5)
	a = m.M
	q = g7
	goto aL
aN:
	bA = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	eb = bA
bW:
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ec
	if ec != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto t
bV:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ea {
		goto t
	}
	eb = ea
	goto bW
ar:
	U = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	ei = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ei {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ei + 1
bX:
	V = *(*int32)(unsafe.Add(a, uint32(au)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	if V == 0 {
		av = U
		aO = 0
		goto r
	}
	ej = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ej {
		av = U
		aO = V
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ej + 1
	av = U
	aO = V
	goto r
as:
	hd = Fn7646(m, av, aw)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ek {
		goto ae
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = el
	if el != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	Fn7640(m, l1, av, au, aO)
	a = m.M
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	if hd == 0 {
		Fn7757(m, l1, R, Q, S)
		a = m.M
		d = l1
		e = 159
		goto a
	}
	em = m.G1
	Fn7613(m, em+56519, 159, em+2708)
	a = m.M
	Fn7744(m, l1, b+52, b+48, b+56)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	en = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < en {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = en + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[61])))
	ax = Fn7604(m, hf)
	a = m.M
	if ax == 0 {
		goto D
	}
	eo = 0
	hg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn7645(m, ax, eo, eo, hg)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ep {
		goto D
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eq
	if eq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = er
	Fn7588(m, er)
	a = m.M
	Fn7756(m, W, b+32, b+28, b+24)
	a = m.M
	Fn7744(m, W, b+44, b+40, b+36)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	es = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < es {
		goto af
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = et
	if et != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
af:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	hh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7757(m, W, hh, hi, hj)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn7640(m, W, hk, hl, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	Fn7757(m, W, R, Q, S)
	a = m.M
	d = W
	e = 161
	goto a
ao:
	hq = m.Env.PyObject_GetAttr(m, bE, eu)
	a = m.M
	G = hq
	goto ap
aq:
	bF = Fn7751(m, G, 0, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	if bF == 0 {
		d = l1
		e = 149
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto ag
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ey
	hr = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[50])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hs = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if eA == ey {
		goto bZ
	}
	ht = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, bG, ez)
	a = m.M
	H = ht
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	eB = 150
	if H == 0 {
		d = l1
		e = eB
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eC = m.Env.PyObject_Size(m, hv)
	a = m.M
	if eC == -1 {
		d = l1
		e = eB
		goto a
	}
	X = m.Env.PyLong_FromSsize_t(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	if X != 0 {
		goto b1
	}
	g = l0
	h = l1
	f = b
	i = 150
	goto b
bZ:
	hu = m.Env.PyObject_GetAttr(m, bG, ez)
	a = m.M
	H = hu
	goto b0
b1:
	hw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Y = Fn7762(m, hw, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	if Y == 0 {
		d = l1
		e = 150
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eD {
		goto ah
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eE
	if eE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	eF = m.G5
	Z = m.Env.PySlice_New(m, eF, Y, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	if Z == 0 {
		g = l0
		h = l1
		f = b
		i = 150
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eG {
		goto ai
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eH
	if eH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eI
	hx = m.Env.PyObject_DelItem(m, H, Z)
	a = m.M
	if !(eI <= hx) {
		d = l1
		e = 150
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eJ {
		goto aj
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eK
	if eK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eL {
		goto ak
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eM
	if eM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	hy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hy
	hz = m.G37
	eN = Fn7610(m, hz, b+16, -2147483647)
	a = m.M
	Fn7588(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	if eN == 0 {
		g = l0
		h = l1
		f = b
		i = 151
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eN
	Fn7588(m, hA)
	a = m.M
	aR = l0
	bI = b
	goto n
}
func Fn10170(m *base.Module, l0 int32) int32 {
	a := m.M
	var e1, e, e2, bt, e3, e4, e5, bu, bv, aC, aU, bw, bx, by, bz, bA int32
	var bB, aV, e6, e7, e8, e9, aW, bC, aX, bD, fa, bE, aY, fb, bF, fc int32
	var bG, bH, bI, bJ, bK, bL, bM, aZ, C, al, bN, bO, a0, fd, fe, ae int32
	var aD, Y, ff, fg, bP, bQ, fh, bR, bS, a1, am, fi, fj, a2, aE, a3 int32
	var a4, aF, aG, a5, aH, a6, a7, fk, bT, bU, aI, fl, aJ, bV, bW, fm int32
	var bX, bY, fn, aK, bZ, fo, b0, fp, b1, fq, b2, b3, b4, a8, fr, fs int32
	var ft, b5, fu, fv, b6, an, b7, b8, b9, ca, fw, fx, cb, fy, fz, fA int32
	var fB, a9, fC, fD, fE, fF, ba, fG, fH, cc, fI, fJ, fK, fL, fM, fN int32
	var bb, fO, fP, fQ, fR, fS, fT, Z, p, cd, aL, D, ce, cf, bc, J int32
	var bd, cg, fU, fV, O, ch, fW, fX, ci, cj, fY, fZ, aa, f0, ck, cl int32
	var f1, f2, f3, cm, cn, co, cp, cq, cr, cs, ct, f4, f5, af, cu, cv int32
	var f6, f7, f8, cw, cx, f9, ga, q, cy, E, cz, cA, K, be, cB, gb int32
	var gc, P, cC, gd, ge, cD, cE, cF, gf, gg, ab, cG, gh, cH, cI, gi int32
	var gj, gk, cJ, cK, cL, cM, cN, cO, cP, cQ, gl, gm, r, cR, F, cS int32
	var cT, ao, cU, L, cV, bf, cW, gn, gp, Q, cX, gq, gr, cY, cZ, gs int32
	var gt, ac, gu, c0, c1, gv, gw, gx, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var gy, gz, s, da, aM, n, db, dc, bg, A, bh, dd, gA, gB, k, de int32
	var gC, gD, df, dg, dh, H, di, ap, gE, gF, gG, gH, R, gI, gJ, gK int32
	var gL, gM, dj, gN, gO, dk, dl, dm, dn, aq, gP, gQ, gR, gS, U, gT int32
	var gU, gV, gW, do, gX, gY, dp, dq, dr, gZ, g0, V, g1, ds, dt, du int32
	var g2, g3, g4, dv, dw, dx, dy, dz, dA, dB, dC, g5, g6, t, dD, o int32
	var dE, dF, B, aN, bi, dG, g7, g8, l, g9, ha, dH, dI, I, ar, hb int32
	var hc, hd, he, S, hf, hg, hh, hi, hj, dJ, hk, hl, dK, dL, dM, as int32
	var hm, hn, ho, hp, W, hq, hr, hs, ht, dN, hu, hv, dO, dP, dQ, hw int32
	var hx, X, hy, dR, dS, dT, dU, hz, hA, hB, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, hC, hD, u, d3, d4, G, d5, bj, d6, d7, d8, N, bk, d9 int32
	var hE, hF, T, ea, hG, hH, eb, ec, ed, hI, hJ, ad, ee, hK, ef, eg int32
	var hL, hM, hN, eh, ei, ej, ek, el, em, en, eo, ag, ep, hO, hP, hQ int32
	var eq, er, es, bl, et, eu, ev, ew, ex, ey, bm, ez, eA, eB, eC, eD int32
	var eE, d, f, g, h, i, j, eF, eG, v, w, x, y, z, eH, eI int32
	var at, au, av, aw, ah, ai, aj, ak, eJ, eK, ax, ay, az, aO, aP, aQ int32
	var eL, eM, aA, aB, aR, aS, eN, eO, eP, bn, bo, eQ, eR, hR, hS, hT int32
	var bp, bq, eS, eT, eU, eV, b, c, hU, eW, hV, hW, br, eX, aT, hX int32
	var eY, eZ, hY, hZ, h0, h1, h2, h3, e0, bs int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = fa, f0, gh, gu, gI, gJ, gT, g1, hf, hg, hq, hy, hK
	e1 = m.G0
	e = e1 - 256
	m.G0 = e
	e2 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[62])))
	if bt == 0 {
		goto am
	}
	if bt != l0 {
		goto an
	}
	bs = 0
l:
	m.G0 = e + 256
	return bs
am:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bu {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bu + 1
ao:
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[62]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[63]))) = aC
	aU = 0
	if aC != 0 {
		goto ap
	}
	b = aU
	c = 1
a:
	hU = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[62])))
	if eW == 0 {
		goto aq
	}
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[63])))
	if b^1|base.B2i32(hW == 0) != 0 {
		aT = eW
		goto ar
	}
	br = m.G1
	Fn10183(m, br+24676, c, br+1325)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[62])))
	if eX == 0 {
		goto e
	}
	aT = eX
ar:
	hX = m.G1
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[62]))) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eY {
		goto e
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eZ
	if eZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
e:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[62])))
	if h3 != 0 {
		goto as
	}
	e0 = -1
at:
	bs = e0
	goto l
an:
	e3 = m.G1
	e4 = m.G6
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetString(m, e5, e3+120513)
	a = m.M
	bs = -1
	goto l
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bw + 1
au:
	bx = m.G1
	by = m.Env.PyImport_AddModuleRef(m, bx+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[64]))) = by
	if by == 0 {
		b = aU
		c = 1
		goto a
	}
	bz = m.G1
	bA = m.Env.PyImport_AddModuleRef(m, bz+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[65]))) = bA
	if bA == 0 {
		b = aU
		c = 1
		goto a
	}
	bB = 0
	aV = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[62])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[64])))
	e8 = m.Env.PyObject_SetAttrString(m, e6, aV+106005, e7)
	a = m.M
	if !(bB <= e8) {
		b = bB
		c = 1
		goto a
	}
	e9 = m.G7
	aW = *(*int32)(unsafe.Add(a, uint32(e9)))
	if aW&-65536 == 51314688 {
		goto av
	}
	bC = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(aW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(aW)>>(uint(bC)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aX + 24681
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aX + 61814
	bD = e + 48
	fa = m.Env.PyOS_snprintf(m, bD, int32(200), aX+92658, e+bC)
	a = m.M
	bE = 1
	aY = 0
	fb = m.Env.PyErr_WarnEx(m, aY, bD, bE)
	a = m.M
	if fb < aY {
		b = aY
		c = bE
		goto a
	}
av:
	bF = 0
	fc = m.G1
	bG = m.Env.PyTuple_New(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[66]))) = bG
	if bG == 0 {
		b = bF
		c = 1
		goto a
	}
	bH = 0
	bI = m.G1
	bJ = m.Env.PyBytes_FromStringAndSize(m, bI+125401, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[67]))) = bJ
	if bJ == 0 {
		b = bH
		c = 1
		goto a
	}
	bK = 0
	bL = m.G1
	bM = m.Env.PyUnicode_FromStringAndSize(m, bL+125401, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[68]))) = bM
	if bM == 0 {
		b = bK
		c = 1
		goto a
	}
	aZ = 0
	C = m.Env.PyBytes_FromStringAndSize(m, aZ, int32(1297))
	a = m.M
	if C == aZ {
		b = aZ
		c = 1
		goto a
	}
	al = C + 16
	bN = 0
	bO = bN
	a0 = bN
aw:
	fd = m.G1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+489296+a0))))
	ae = bO
	aD = fe | 65280
	Y = a0 + 1
ax:
	if aD&1 == 0 {
		goto ay
	}
	ff = m.G1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff+489296+Y))))
	*(*uint8)(unsafe.Add(a, uint32(al+ae))) = uint8(fg)
	bP = 1
	aF = ae + bP
	aG = Y + bP
az:
	if 1297 <= uint32(aF) {
		goto aA
	}
	if aD&512 == 0 {
		bO = aF
		a0 = aG
		goto aw
	}
	ae = aF
	aD = int32(uint32(aD) >> 1)
	Y = aG
	goto ax
aA:
	if aG != 917 {
		goto aB
	}
	a5 = 0
	aH = a5
	a6 = a5
	a7 = a5
aC:
	fk = m.G1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(fk+489072+aH))))
	bU = 0
	aI = m.Env.PyUnicode_DecodeUTF8(m, al+a6, bT, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aI
	if aI == bU {
		aJ = aI
		goto m
	}
	if uint32(a7) < 11 {
		aJ = aI
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aJ = fl
m:
	if aJ != 0 {
		goto aD
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	b = 0
	c = 1
	goto a
ay:
	bQ = Y + 2
	fh = m.G1
	bR = fh + 489296 + Y
	bS = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	a1 = bS & 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bR+1))))
	if bS <= -1 {
		goto aE
	}
	a2 = bQ
	aE = am
	a3 = a1
n:
	a4 = aE + 3
	if a4 == 0 {
		goto aF
	}
	base.MemoryCopy(m, al+ae, al+(ae-(a3+aE))+-3, a4)
aF:
	aF = a4 + ae
	aG = a2
	goto az
aE:
	if !(base.I32_extend8_s(am) < 0) {
		a2 = bQ
		aE = am & 31
		a3 = am<<2&384 + a1
		goto n
	}
	fi = m.G1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi+489296+Y+2))))
	a2 = Y + 3
	aE = fj
	a3 = am<<7&16256 + a1
	goto n
o:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	b = eU
	c = eV
	goto a
aB:
	hR = m.G1
	hS = m.G6
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+90949)
	a = m.M
	bp = 1
	bq = 0
	eS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eS {
		b = bq
		c = bp
		goto a
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eT
	if eT != 0 {
		b = bq
		c = bp
		goto a
	}
	eU = bq
	eV = bp
	goto o
aG:
	fn = m.G1
	aK = al + bX
	bZ = m.Env.PyBytes_FromStringAndSize(m, aK, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[69]))) = bZ
	if bZ == 0 {
		goto f
	}
	fo = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, aK+20, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[70]))) = b0
	if b0 == 0 {
		goto f
	}
	fp = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, aK+43, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[71]))) = b1
	if b1 == 0 {
		goto f
	}
	fq = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, aK+62, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[72]))) = b2
	if b2 == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	a8 = 104
aH:
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr+990548+a8)))
	ft = m.Env.PyObject_Hash(m, fs)
	a = m.M
	if ft == -1 {
		goto g
	}
	b5 = a8 + 4
	if b5 != 336 {
		a8 = b5
		goto aH
	}
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto d
	}
	fv = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	b6 = 1
	an = m.Env.PyTuple_Pack(m, b6, e)
	a = m.M
	if an == 0 {
		goto aI
	}
	b7 = m.G1
	b8 = Fn10171(m, 0, b7+839744, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[73]))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b9 {
		cb = b8
		goto aJ
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ca
	if ca != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aK:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[73])))
	cb = fx
aJ:
	if cb != 0 {
		goto q
	}
aI:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto q
	}
	b = b6
	c = 1
	goto a
aD:
	fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(fm+990548+aH+104))) = aJ
	bX = a6 + bT
	bY = a7 + 1
	if bY != 54 {
		aH = aH + 4
		a6 = bX
		a7 = bY
		goto aC
	}
	goto aG
f:
	bn = 1
	bo = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		b = bo
		c = bn
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR == 0 {
		eU = bo
		eV = bn
		goto o
	}
	b = bo
	c = bn
	goto a
d:
	eP = 1
	b = eP
	c = eP
	goto a
q:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz != 0 {
		goto d
	}
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[74])))
	if fB == 0 {
		goto aL
	}
	a9 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[62])))
	fD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[75])))
	fE = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[76])))
	fF = m.Env.PyObject_SetAttr(m, fC, fD, fE)
	a = m.M
	if fF < 0 {
		goto d
	}
aL:
	ba = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ba == 0 {
		goto d
	}
	fG = m.G1
	fH = m.Env.PyDict_GetItemString(m, ba, fG+24681)
	a = m.M
	if fH != 0 {
		goto aM
	}
	cc = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[62])))
	fJ = m.Env.PyDict_SetItemString(m, ba, cc+24681, fI)
	a = m.M
	if fJ < 0 {
		goto d
	}
aM:
	fK = Fn10172(m)
	a = m.M
	if fK < 0 {
		goto d
	}
	fL = Fn10173(m)
	a = m.M
	if fL < 0 {
		goto d
	}
	fM = Fn10174(m)
	a = m.M
	if fM < 0 {
		goto d
	}
	fN = Fn10175(m)
	a = m.M
	if fN < 0 {
		goto d
	}
	bb = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[63])))
	fP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[77])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[78])))
	fR = m.Env.PyDict_SetItem(m, fO, fP, fQ)
	a = m.M
	if !(0 <= fR) {
		b = 1
		c = 4
		goto a
	}
	fS = m.G70
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fT
	Z = 1
	p = m.Env.PyTuple_FromArray(m, e+48, Z)
	a = m.M
	if p == 0 {
		b = Z
		c = 10
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cd + 1
aN:
	aL = 10
	D = Fn10176(m, p)
	a = m.M
	if D == 0 {
		bm = p
		ez = aL
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bc = 0
	J = Fn10177(m, D)
	a = m.M
	if J == bc {
		eu = p
		ev = aL
		ew = D
		ex = bc
		goto t
	}
	bd = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[79])))
	fU = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[80])))
	fV = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[81])))
	O = Fn10178(m, J, D, cg, cg, fU, fV)
	a = m.M
	if O != 0 {
		goto aO
	}
	d = p
	f = aL
	g = 0
	h = D
	i = J
	j = bc
b:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto u
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if i == 0 {
		at = f
		au = g
		av = h
		aw = j
		goto h
	}
	v = f
	w = g
	x = h
	y = i
	z = j
c:
	eH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eH {
		at = v
		au = w
		av = x
		aw = z
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eI
	if eI != 0 {
		at = v
		au = w
		av = x
		aw = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	at = v
	au = w
	av = x
	aw = z
h:
	if av == 0 {
		ax = at
		ay = au
		az = aw
		goto i
	}
	ah = at
	ai = au
	aj = av
	ak = aw
j:
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eJ {
		ax = ah
		ay = ai
		az = ak
		goto i
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eK
	if eK != 0 {
		ax = ah
		ay = ai
		az = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ax = ah
	ay = ai
	az = ak
i:
	if ay == 0 {
		aA = ax
		aB = az
		goto k
	}
	aO = ax
	aP = ay
	aQ = az
aP:
	eL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eL {
		aA = aO
		aB = aQ
		goto k
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eM
	if eM != 0 {
		aA = aO
		aB = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aA = aO
	aB = aQ
k:
	if aB == 0 {
		b = Z
		c = aA
		goto a
	}
	aR = aA
	aS = aB
aQ:
	eN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eN {
		b = Z
		c = aR
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eO
	if eO != 0 {
		b = Z
		c = aR
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	b = Z
	c = aR
	goto a
v:
	eE = 0
	d = eA
	f = eB
	g = eE
	h = eC
	i = eD
	j = eE
	goto b
r:
	eA = bm
	eB = ez
	eC = 0
	eD = bm
	goto v
t:
	ey = 0
	d = eu
	f = ev
	g = ey
	h = ew
	i = ey
	j = ex
	goto b
aO:
	if D == p {
		goto aR
	}
	ch = 0
	fW = m.G1
	fX = m.Env.PyDict_SetItemString(m, O, fW+106098, p)
	a = m.M
	if fX < ch {
		d = p
		f = aL
		g = O
		h = D
		i = J
		j = ch
		goto b
	}
aR:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto w
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[79])))
	aa = Fn10179(m, J, fZ, D, O)
	a = m.M
	if aa == 0 {
		v = 10
		w = O
		x = D
		y = J
		z = 0
		goto c
	}
	f0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	ck = 0
	cl = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[63])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[79])))
	f3 = m.Env.PyDict_SetItem(m, f1, f2, aa)
	a = m.M
	if !(ck <= f3) {
		d = aa
		f = 10
		g = O
		h = D
		i = J
		j = ck
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cm {
		goto x
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cn
	if cn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[82])))
	af = Fn10180(m, f5)
	a = m.M
	if af == 0 {
		b = Z
		c = 14
		goto a
	}
	cu = 0
	cv = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[63])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[82])))
	f8 = m.Env.PyDict_SetItem(m, f6, f7, af)
	a = m.M
	if !(cu <= f8) {
		ah = 14
		ai = 0
		aj = af
		ak = cu
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cw {
		goto B
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	f9 = m.G11
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ga
	q = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if q == 0 {
		b = 1
		c = 17
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cy + 1
aS:
	E = Fn10176(m, q)
	a = m.M
	if E != 0 {
		goto aT
	}
	es = 17
	bl = q
aU:
	et = 0
	v = es
	w = et
	x = bl
	y = bl
	z = et
	goto c
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	K = Fn10177(m, E)
	a = m.M
	if K == 0 {
		ah = 17
		ai = E
		aj = q
		ak = 0
		goto j
	}
	be = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[83])))
	gb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[80])))
	gc = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[84])))
	P = Fn10178(m, K, E, cB, cB, gb, gc)
	a = m.M
	if P == 0 {
		v = 17
		w = E
		x = q
		y = K
		z = 0
		goto c
	}
	if E == q {
		goto aV
	}
	cC = 0
	gd = m.G1
	ge = m.Env.PyDict_SetItemString(m, P, gd+106098, q)
	a = m.M
	if !(cC <= ge) {
		d = P
		f = 17
		g = E
		h = q
		i = K
		j = cC
		goto b
	}
aV:
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto D
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	cF = 17
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[83])))
	ab = Fn10179(m, K, gg, E, P)
	a = m.M
	if ab == 0 {
		cG = 0
		d = P
		f = cF
		g = E
		h = cG
		i = K
		j = cG
		goto b
	}
	gh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	cH = 0
	cI = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[63])))
	gj = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[83])))
	gk = m.Env.PyDict_SetItem(m, gi, gj, ab)
	a = m.M
	if gk < cH {
		d = P
		f = cF
		g = E
		h = ab
		i = K
		j = cH
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cL {
		goto F
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cM
	if cM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	cN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	cP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cP {
		goto H
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	gl = m.G6
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gm
	r = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if r == 0 {
		b = 1
		c = 21
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cR {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cR + 1
aW:
	F = Fn10176(m, r)
	a = m.M
	if F != 0 {
		goto aX
	}
	d5 = 21
	bj = r
	d6 = 0
aY:
	v = d5
	w = bj
	x = d6
	y = bj
	z = 0
	goto c
aZ:
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d7 {
		goto I
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d8
	if d8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	N = Fn10177(m, G)
	a = m.M
	if N != 0 {
		goto a0
	}
	aO = 61
	aP = u
	aQ = G
	goto aP
aX:
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	ao = 21
	cU = 0
	L = Fn10177(m, F)
	a = m.M
	if L == 0 {
		cV = 0
		d = F
		f = ao
		g = r
		h = cV
		i = cV
		j = cU
		goto b
	}
	bf = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[85])))
	gn = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[80])))
	gp = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[86])))
	Q = Fn10178(m, L, F, cW, cW, gn, gp)
	a = m.M
	if Q == 0 {
		d = F
		f = ao
		g = r
		h = 0
		i = L
		j = cU
		goto b
	}
	if F == r {
		goto a1
	}
	cX = 0
	gq = m.G1
	gr = m.Env.PyDict_SetItemString(m, Q, gq+106098, r)
	a = m.M
	if gr < cX {
		d = F
		f = ao
		g = r
		h = Q
		i = L
		j = cX
		goto b
	}
a1:
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cY {
		goto K
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ
	if cZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[85])))
	ac = Fn10179(m, L, gt, F, Q)
	a = m.M
	if ac == 0 {
		eA = F
		eB = ao
		eC = Q
		eD = L
		goto v
	}
	gu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	c0 = 0
	c1 = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[63])))
	gw = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[85])))
	gx = m.Env.PyDict_SetItem(m, gv, gw, ac)
	a = m.M
	if gx < c0 {
		d = F
		f = ao
		g = ac
		h = Q
		i = L
		j = c0
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto L
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
L:
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c4 {
		goto M
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c5
	if c5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	c6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c6 {
		goto N
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c7
	if c7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c8 {
		goto O
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c9
	if c9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	gy = m.G74
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gz
	s = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if s == 0 {
		b = 1
		c = 29
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = da + 1
a2:
	aM = 29
	n = Fn10176(m, s)
	a = m.M
	if n == 0 {
		bm = s
		ez = aM
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bg = 0
	A = Fn10177(m, n)
	a = m.M
	if A == bg {
		eu = s
		ev = aM
		ew = n
		ex = bg
		goto t
	}
	bh = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[87])))
	gA = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[80])))
	gB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[88])))
	k = Fn10178(m, A, n, dd, dd, gA, gB)
	a = m.M
	if k == 0 {
		d = s
		f = aM
		g = 0
		h = n
		i = A
		j = bg
		goto b
	}
	if n == s {
		goto a3
	}
	de = 0
	gC = m.G1
	gD = m.Env.PyDict_SetItemString(m, k, gC+106098, s)
	a = m.M
	if gD < de {
		d = s
		f = aM
		g = k
		h = n
		i = A
		j = de
		goto b
	}
a3:
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto Q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	dh = 0
	H = m.Env.PyList_New(m, dh)
	a = m.M
	if H == 0 {
		v = 29
		w = k
		x = n
		y = A
		z = dh
		goto c
	}
	di = 36
	ap = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[89])))
	gF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[80])))
	gG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[63])))
	gH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[90])))
	R = Fn10181(m, ap+839680, gE, gF, gG, gH)
	a = m.M
	if R == 0 {
		d = H
		f = di
		g = k
		h = n
		i = A
		j = 0
		goto b
	}
	gI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	gJ = m.Env.PyList_Append(m, H, R)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gL = m.G9
	gM = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[91])))
	if gK != gL {
		goto a4
	}
	gN = m.Env.PyDict_SetItem(m, k, dj, R)
	a = m.M
	dk = gN
a5:
	if dk < 0 {
		d = H
		f = di
		g = k
		h = n
		i = A
		j = R
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dl {
		goto R
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dm
	if dm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	dn = 43
	aq = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[80])))
	gR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[63])))
	gS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[93])))
	U = Fn10181(m, aq+839696, gP, gQ, gR, gS)
	a = m.M
	if U != 0 {
		goto a6
	}
	d = H
	f = dn
	g = k
	h = n
	i = A
	j = 0
	goto b
a4:
	gO = m.Env.PyObject_SetItem(m, k, dj, R)
	a = m.M
	dk = gO
	goto a5
a6:
	gT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gV = m.G9
	gW = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[94])))
	if gU != gV {
		goto a7
	}
	gX = m.Env.PyDict_SetItem(m, k, do, U)
	a = m.M
	dp = gX
a8:
	if dp < 0 {
		d = H
		f = dn
		g = k
		h = n
		i = A
		j = U
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dq {
		goto S
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dr
	if dr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[87])))
	V = Fn10179(m, A, g0, n, k)
	a = m.M
	if V != 0 {
		goto a9
	}
	d = H
	f = 29
	g = k
	h = n
	i = A
	j = 0
	goto b
a7:
	gY = m.Env.PyObject_SetItem(m, k, do, U)
	a = m.M
	dp = gY
	goto a8
a9:
	g1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	Fn10182(m, H, V)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ds {
		goto T
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dt
	if dt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	du = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[63])))
	g3 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[87])))
	g4 = m.Env.PyDict_SetItem(m, g2, g3, V)
	a = m.M
	if !(0 <= g4) {
		v = 29
		w = k
		x = n
		y = A
		z = V
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dv {
		goto U
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dw
	if dw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto V
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	dz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dz {
		goto W
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dA
	if dA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	g5 = m.G11
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g6
	t = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if t == 0 {
		b = 1
		c = 47
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dD {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dD + 1
ba:
	o = Fn10176(m, t)
	a = m.M
	if o == 0 {
		es = 47
		bl = t
		goto aU
	}
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto Y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	B = Fn10177(m, o)
	a = m.M
	if B == 0 {
		ah = 47
		ai = o
		aj = t
		ak = 0
		goto j
	}
	aN = 47
	bi = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[95])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[80])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[96])))
	l = Fn10178(m, B, o, dG, dG, g7, g8)
	a = m.M
	if l == 0 {
		v = aN
		w = o
		x = t
		y = B
		z = 0
		goto c
	}
	if o == t {
		goto bb
	}
	g9 = m.G1
	ha = m.Env.PyDict_SetItemString(m, l, g9+106098, t)
	a = m.M
	if ha < 0 {
		v = aN
		w = o
		x = t
		y = B
		z = l
		goto c
	}
bb:
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dH {
		goto Z
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	if dI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	I = m.Env.PyList_New(m, int32(0))
	a = m.M
	if I == 0 {
		v = aN
		w = o
		x = 0
		y = B
		z = l
		goto c
	}
	ar = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[97])))
	hc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[80])))
	hd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[63])))
	he = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[98])))
	S = Fn10181(m, ar+839712, hb, hc, hd, he)
	a = m.M
	if S == 0 {
		v = 53
		w = o
		x = I
		y = B
		z = l
		goto c
	}
	hf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	hg = m.Env.PyList_Append(m, I, S)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hi = m.G9
	hj = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[91])))
	if hh != hi {
		goto bc
	}
	hk = m.Env.PyDict_SetItem(m, l, dJ, S)
	a = m.M
	dK = hk
bd:
	if 0 <= dK {
		goto be
	}
	d = S
	f = 53
	g = o
	h = I
	i = B
	j = l
	goto b
bc:
	hl = m.Env.PyObject_SetItem(m, l, dJ, S)
	a = m.M
	dK = hl
	goto bd
be:
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dL {
		goto aa
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dM
	if dM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	as = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[99])))
	hn = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[80])))
	ho = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
	hp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[100])))
	W = Fn10181(m, as+839728, hm, hn, ho, hp)
	a = m.M
	if W == 0 {
		v = 57
		w = o
		x = I
		y = B
		z = l
		goto c
	}
	hq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hs = m.G9
	ht = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[94])))
	if hr != hs {
		goto bf
	}
	hu = m.Env.PyDict_SetItem(m, l, dN, W)
	a = m.M
	dO = hu
bg:
	if 0 <= dO {
		goto bh
	}
	d = W
	f = 57
	g = o
	h = I
	i = B
	j = l
	goto b
bf:
	hv = m.Env.PyObject_SetItem(m, l, dN, W)
	a = m.M
	dO = hv
	goto bg
bh:
	dP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dP {
		goto ab
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dQ
	if dQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[95])))
	X = Fn10179(m, B, hx, o, l)
	a = m.M
	if X == 0 {
		v = aN
		w = o
		x = I
		y = B
		z = l
		goto c
	}
	hy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	Fn10182(m, I, X)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto ac
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	dT = 0
	dU = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[63])))
	hA = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[95])))
	hB = m.Env.PyDict_SetItem(m, hz, hA, X)
	a = m.M
	if !(dT <= hB) {
		d = X
		f = 47
		g = o
		h = dT
		i = B
		j = l
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dV {
		goto ad
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dW
	if dW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dX {
		goto ae
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dY
	if dY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	dZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dZ {
		goto af
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d0
	if d0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto ag
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	hC = m.G6
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hD
	u = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if u == 0 {
		b = 1
		c = 61
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d3 + 1
bi:
	d4 = 0
	G = Fn10176(m, u)
	a = m.M
	if G != 0 {
		goto aZ
	}
	d5 = 61
	bj = u
	d6 = d4
	goto aY
a0:
	bk = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[101])))
	hE = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[80])))
	hF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[102])))
	T = Fn10178(m, N, G, d9, d9, hE, hF)
	a = m.M
	if T == 0 {
		v = 61
		w = u
		x = d4
		y = N
		z = G
		goto c
	}
	if G == u {
		goto bj
	}
	ea = 0
	hG = m.G1
	hH = m.Env.PyDict_SetItemString(m, T, hG+106098, u)
	a = m.M
	if !(ea <= hH) {
		d = T
		f = 61
		g = u
		h = ea
		i = N
		j = G
		goto b
	}
bj:
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eb {
		goto ah
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ec
	if ec != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	ed = 61
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[101])))
	ad = Fn10179(m, N, hJ, G, T)
	a = m.M
	if ad == 0 {
		ee = 0
		d = T
		f = ed
		g = ee
		h = ee
		i = N
		j = G
		goto b
	}
	hK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	ef = 0
	eg = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[63])))
	hM = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[101])))
	hN = m.Env.PyDict_SetItem(m, hL, hM, ad)
	a = m.M
	if hN < ef {
		d = T
		f = ed
		g = ad
		h = ef
		i = N
		j = G
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eh {
		goto ai
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ei
	if ei != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ai:
	ej = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ej {
		goto aj
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ek
	if ek != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	el = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < el {
		goto ak
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = em
	if em != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	en = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < en {
		goto al
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto d
	}
	ep = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[63])))
	hP = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[103])))
	hQ = m.Env.PyDict_SetItem(m, hO, hP, ag)
	a = m.M
	if !(0 <= hQ) {
		aR = 1
		aS = ag
		goto aQ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eq {
		goto e
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = er
	if er != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
aq:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY != 0 {
		goto e
	}
	hZ = m.G1
	h0 = m.G3
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	m.Env.PyErr_SetString(m, h1, hZ+24676)
	a = m.M
	goto e
as:
	e0 = 0
	goto at
}
func Fn11286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, fz, b, fA, bp, bq, b2, fB, fC, J, aM, fD, fE, fF, aN, b3 int32
	var d, fG, b4, fH, b5, fI, aO, fJ, fK, fL, b6, b7, fM, t, b8, fN int32
	var b9, fO, ca, fP, fQ, aP, cb, cc, cd, c, fR, fS, ce, fT, cf, fU int32
	var fV, ac, cg, ch, fW, ci, aQ, fX, aR, cj, fY, fZ, f0, ck, f1, cl int32
	var f2, f3, l, f4, f5, f6, f7, cm, cn, co, cp, cq, cr, aS, f8, aT int32
	var cs, f9, ga, gb, ct, gc, cu, gd, ge, h, br, gf, cv, cw, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, aU, gs, aV, bs, cx, B, gt int32
	var gu, u, cy, cz, cA, aW, cB, gv, gw, cC, cD, gx, cE, gy, cF, gz int32
	var gA, ad, bt, cG, cH, gB, gC, cI, gD, cJ, gE, gF, n, cK, bu, gG int32
	var gH, p, cL, bv, cM, cN, cO, bw, gI, gJ, gK, gL, cP, cQ, cR, cS int32
	var cT, cU, gM, bx, gN, at, cV, cW, gO, gP, gQ, cX, i, gR, cY, gS int32
	var cZ, gT, gU, v, aX, gV, c0, gW, c1, gX, gY, q, c2, c3, gZ, c4 int32
	var g0, c5, g1, g2, w, aY, c6, g3, by, g4, au, c7, c8, g5, g6, g7 int32
	var c9, x, g8, da, g9, db, ha, hb, ae, dc, dd, hc, hd, bz, bA, de int32
	var df, dg, dh, af, av, di, dj, e, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, aZ, he, hf, hg, hh, du, dv, dw, dx, a0, dy, hi, a1, dz int32
	var hj, hk, a2, dA, hl, bB, dB, bC, hm, dC, hn, bD, ho, aw, dD, dE int32
	var hp, hq, hr, dF, f, hs, dG, ht, dH, hu, hv, y, dI, hw, dJ, hx int32
	var dK, hy, hz, o, dL, dM, dN, hA, dO, hB, dP, hC, hD, r, dQ, hE int32
	var bE, hF, ax, dR, dS, hG, hH, hI, dT, s, hJ, dU, hK, dV, hL, hM int32
	var ag, a3, dW, hN, hO, bF, bG, dX, dY, dZ, d0, ay, ah, d1, d2, j int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, hP, hQ, hR, hS int32
	var ef, eg, bH, bI, eh, ei, ej, bJ, ek, el, bK, em, en, eo, ep, hT int32
	var k, eq, bL, hU, hV, g, er, es, bM, hW, et, hX, hY, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, a4, z, bN, h8, h9, ia, eu, ib, ic, ev int32
	var ew, ex, ey, ez, A, eA, eB, eC, a5, eD, id, ie, eE, eF, eG, bO int32
	var C, D, E, ig, K, eH, ih, ii, az, ij, ik, aA, eI, eJ, eK, eL int32
	var eM, il, eN, eO, im, in, io, ip, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, F, eY, L, N, O, aB, aC, aD, aE, eZ, e0, a6, a7, a8, a9 int32
	var e1, ba, bb, bc, bd, be, bf, e2, e3, e4, e5, bP, G, P, Q, R int32
	var S, e6, e7, aF, ai, aj, H, ak, al, am, e8, e9, bQ, bR, bS, bT int32
	var bU, bg, bh, bi, bj, bk, fa, fb, bl, bm, bn, T, fc, fd, fe, bV int32
	var bW, bX, bY, bZ, aG, aH, aI, aJ, aK, ff, fg, fh, fi, fj, fk, fl int32
	var fm, U, V, W, X, an, fn, b0, ao, ap, aq, ar, as, fo, fp, Y int32
	var Z, aa, ab, fq, fr, fs, ft, fu, fv, I, bo, fw, fx, fy, aL int32
	var iq int64
	_, _, _ = fF, fL, ip
	b1 = 0
	fz = m.G0
	b = fz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	fA = m.G1
	iq = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iq
	if l3 == b1 {
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto b
	}
	if bp == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO + 125401
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, aO+124823, b+16)
	a = m.M
b:
	fy = m.G1
	Fn11032(m, fy+106680, 807, fy+933)
	a = m.M
	aL = 0
g:
	m.G0 = b + 112
	return aL
A:
	if t != 0 {
		goto aL
	}
	b8 = m.G1
	Fn11032(m, b8+106680, 808, b8+933)
	a = m.M
	I = 0
h:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bo == 0 {
		aL = I
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fw {
		aL = I
		goto g
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fx
	if fx != 0 {
		aL = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aL = I
	goto g
aM:
	fM = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	t = fM
	goto A
aN:
	if J == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
m:
	fG = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[105])))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if b5 == 0 {
		goto aM
	}
	fI = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	t = fI
	goto A
y:
	if l2 != 1 {
		goto aK
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b3 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	d = aN
	goto m
z:
	fB = m.G1
	fC = Fn11199(m, l3, l1+l2<<2, b+80, b+68, l2, bp, fB+108023)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fC < 0 {
		goto aN
	}
	if l2 != 0 {
		d = J
		goto m
	}
	if J != 0 {
		d = J
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM + 125401
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, aM+124823, b+48)
	a = m.M
	goto b
aJ:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b2 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	goto z
aL:
	fN = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[106])))
	fO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if ca == 0 {
		goto aQ
	}
	fP = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, t, b9)
	a = m.M
	aP = fP
aR:
	if aP != 0 {
		goto aS
	}
	cb = 0
	a6 = cb
	a7 = t
	a8 = cb
	a9 = 808
n:
	e1 = 0
	ba = a6
	bb = a7
	bc = e1
	bd = a8
	be = e1
	bf = a9
aT:
	e2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e2 {
		U = ba
		V = bc
		W = bd
		X = be
		an = bf
		goto f
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e3
	if e3 == 0 {
		fh = ba
		fi = bb
		fj = bc
		fk = bd
		fl = be
		fm = bf
		goto B
	}
	U = ba
	V = bc
	W = bd
	X = be
	an = bf
f:
	fn = m.G1
	Fn11032(m, fn+106680, an, fn+933)
	a = m.M
	b0 = 0
	if U == b0 {
		Y = V
		Z = W
		aa = X
		ab = b0
		goto o
	}
	ao = U
	ap = V
	aq = W
	ar = X
	as = b0
p:
	fo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fo {
		Y = ap
		Z = aq
		aa = ar
		ab = as
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fp
	if fp != 0 {
		Y = ap
		Z = aq
		aa = ar
		ab = as
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = ap
	Z = aq
	aa = ar
	ab = as
o:
	if Z == 0 {
		goto q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fq {
		goto q
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fr
	if fr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	if Y == 0 {
		goto r
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto r
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if aa == 0 {
		I = ab
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fu {
		I = ab
		goto h
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fv
	if fv != 0 {
		I = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = ab
	goto h
aQ:
	fQ = m.Env.PyObject_GetAttr(m, t, b9)
	a = m.M
	aP = fQ
	goto aR
B:
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	U = fh
	V = fj
	W = fk
	X = fl
	an = fm
	goto f
s:
	ff = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ff {
		U = c
		V = aH
		W = aI
		X = aJ
		an = aK
		goto f
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fg
	if fg != 0 {
		U = c
		V = aH
		W = aI
		X = aJ
		an = aK
		goto f
	}
	fh = c
	fi = aG
	fj = aH
	fk = aI
	fl = aJ
	fm = aK
	goto B
C:
	if bV == 0 {
		U = c
		V = bW
		W = bX
		X = bY
		an = bZ
		goto f
	}
	aG = bV
	aH = bW
	aI = bX
	aJ = bY
	aK = bZ
	goto s
i:
	fc = 0
	if T == fc {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fe
	if fe != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	bV = bm
	bW = 0
	bX = bl
	bY = fc
	bZ = bn
	goto C
D:
	fa = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fa {
		bl = bg
		bm = bh
		bn = bi
		T = bk
		goto i
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fb
	if fb != 0 {
		bl = bg
		bm = bh
		bn = bi
		T = bk
		goto i
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	bl = bg
	bm = bh
	bn = bi
	T = bk
	goto i
E:
	if bT == 0 {
		bl = bQ
		bm = bR
		bn = bS
		T = bU
		goto i
	}
	bg = bQ
	bh = bR
	bi = bS
	bj = bT
	bk = bU
	goto D
c:
	e8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e8 {
		goto F
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e9
	if e9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	bQ = aj
	bR = ai
	bS = ak
	bT = al
	bU = am
	goto E
d:
	e6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e6 {
		goto G
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e7
	if e7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	aF = 0
	if P == aF {
		bQ = aF
		bR = aF
		bS = Q
		bT = R
		bU = S
		goto E
	}
	ai = aF
	aj = aF
	H = P
	ak = Q
	al = R
	am = S
	goto c
H:
	bP = 0
	G = e4
	P = bP
	Q = e5
	R = bP
	S = bP
	goto d
aS:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto I
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c == 0 {
		e4 = aP
		e5 = 808
		goto H
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fR))) = aP
	fS = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[107])))
	fT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if cf == 0 {
		goto aU
	}
	fU = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	ac = fU
aV:
	if ac != 0 {
		goto aW
	}
	F = 809
a:
	eY = 0
	L = eY
	N = eY
	O = F
e:
	aB = L
	aC = N
	aD = 0
	aE = O
j:
	eZ = m.G1
	Fn11032(m, eZ+106680, aE, eZ+933)
	a = m.M
	ao = c
	ap = aB
	aq = aC
	ar = aD
	as = 0
	goto p
aU:
	fV = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	ac = fV
	goto aV
J:
	a6 = c
	a7 = e0
	a8 = 0
	a9 = 813
	goto n
aW:
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto K
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	fW = m.G5
	if ac != fW {
		goto aX
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fX = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[112])))
	if ci <= aQ {
		goto L
	}
	if aQ <= ci>>1 {
		goto L
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ + 1
	fY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fY+aQ<<2))) = aR
k:
	gb = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[109])))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cu == 0 {
		goto aZ
	}
	gd = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, d, ct)
	a = m.M
	h = gd
a0:
	if h != 0 {
		goto a1
	}
	F = 813
	goto a
aX:
	f0 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[108])))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cl == 0 {
		goto a2
	}
	f2 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	l = f2
a3:
	if l != 0 {
		goto a4
	}
	F = 811
	goto a
L:
	fZ = m.Env.PyList_Append(m, c, aR)
	a = m.M
	if fZ != -1 {
		goto k
	}
	F = 810
	goto a
a2:
	f3 = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	l = f3
	goto a3
a4:
	f4 = m.G31
	if l == f4 {
		goto M
	}
	f5 = m.G30
	if l == f5 {
		goto M
	}
	f6 = m.G5
	if l != f6 {
		goto a5
	}
M:
	f7 = m.G31
	co = base.B2i32(l == f7)
a6:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto N
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if co == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f8 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[113])))
	if cr <= aS {
		goto O
	}
	if aS <= cr>>1 {
		goto O
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cs + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f9+aS<<2))) = aT
	goto k
a5:
	cm = 0
	cn = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cm <= cn {
		co = cn
		goto a6
	}
	a6 = c
	a7 = l
	a8 = cm
	a9 = 811
	goto n
O:
	ga = m.Env.PyList_Append(m, c, aT)
	a = m.M
	if ga != -1 {
		goto k
	}
	F = 812
	goto a
aZ:
	ge = m.Env.PyObject_GetAttr(m, d, ct)
	a = m.M
	h = ge
	goto a0
a1:
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gf = m.G17
	if br != gf {
		goto a8
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if cv <= 1073741823 {
		goto a9
	}
	B = h
u:
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[111])))
	u = m.Env.PyUnicode_Concat(m, gu, B)
	a = m.M
	if u != 0 {
		goto ba
	}
	e4 = B
	e5 = 813
	goto H
P:
	if 1073741823 < bs {
		B = aV
		goto u
	}
	cx = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		B = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = aV
	goto u
a8:
	gg = m.G36
	if br != gg {
		goto bb
	}
	gh = m.G36
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+44))
	gj = m.T0[gi].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aU = gj
Q:
	if aU == 0 {
		e0 = h
		goto J
	}
	gs = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = aU
	bs = gs
	goto P
a9:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	aV = h
	bs = cw
	goto P
bb:
	gk = m.G35
	if br == gk {
		gl = m.G35
		gm = *(*int32)(unsafe.Add(a, uint32(gl)+44))
		gn = m.T0[gm].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aU = gn
		goto Q
	}
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[110])))
	gr = m.Env.PyObject_Format(m, h, gq)
	a = m.M
	aU = gr
	goto Q
ba:
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cy {
		goto R
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cz
	if cz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cA <= aW {
		goto S
	}
	if aW <= cA>>1 {
		goto S
	}
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cB + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW + 1
	gv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gv+aW<<2))) = u
bd:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	gx = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[114])))
	gy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cF == 0 {
		goto be
	}
	gz = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, d, cE)
	a = m.M
	ad = gz
bf:
	bt = 815
	if ad == 0 {
		F = bt
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	gB = m.G5
	if ad == gB {
		goto V
	}
	gC = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[114])))
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if cJ == 0 {
		goto bg
	}
	gE = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, d, cI)
	a = m.M
	n = gE
bh:
	if n == 0 {
		F = bt
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cK + 1
bi:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	p = m.Env.PyObject_VectorcallMethod(m, gH, b+80, int32(-2147483647), bu)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto v
	}
	bv = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		cN = bv
		goto bj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto v
	}
	cN = cM
bj:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bw = 0
	if p == bw {
		aB = bw
		aC = bu
		aD = bw
		aE = bt
		goto j
	}
	gI = m.G31
	if p == gI {
		goto W
	}
	gJ = m.G30
	if p == gJ {
		goto W
	}
	gK = m.G5
	if p != gK {
		goto bk
	}
W:
	gL = m.G31
	cR = base.B2i32(p == gL)
bl:
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	if cR != 0 {
		goto V
	}
	cU = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[116])))
	bx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[117])))
	gN = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bx, gN)
	a = m.M
	if at == 0 {
		goto bm
	}
	cV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cV {
		i = at
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cV + 1
	i = at
Y:
	gR = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[114])))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cZ == 0 {
		goto bn
	}
	gT = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, d, cY)
	a = m.M
	v = gT
bo:
	aX = 0
	if v != 0 {
		goto bp
	}
	eG = 0
bq:
	G = i
	P = eG
	Q = 816
	R = 0
	S = aX
	goto d
S:
	gw = m.Env.PyList_Append(m, c, u)
	a = m.M
	if gw == -1 {
		e0 = u
		goto J
	}
	goto bd
be:
	gA = m.Env.PyObject_GetAttr(m, d, cE)
	a = m.M
	ad = gA
	goto bf
Z:
	ba = c
	bb = eT
	bc = eU
	bd = eX
	be = eW
	bf = eV
	goto aT
aa:
	aB = eP
	aC = eS
	aD = eR
	aE = eQ
	goto j
l:
	ig = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[118])))
	eH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eH {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eH + 1
br:
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[119])))
	az = m.Env.PyUnicode_Join(m, ii, c)
	a = m.M
	if az != 0 {
		goto bs
	}
	eT = K
	eU = C
	eV = 833
	eW = D
	eX = E
	goto Z
V:
	bO = 0
	C = bO
	D = bO
	E = bO
	goto l
bg:
	gF = m.Env.PyObject_GetAttr(m, d, cI)
	a = m.M
	n = gF
	goto bh
bk:
	cP = 0
	cQ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cP <= cQ {
		cR = cQ
		goto bl
	}
	a6 = c
	a7 = p
	a8 = cP
	a9 = 815
	goto n
ab:
	F = 816
	goto a
bm:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bt
	}
	gO = m.G11
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, cW, gP)
	a = m.M
	if gQ == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cX = Fn11053(m, bx)
	a = m.M
	if cX == 0 {
		goto ab
	}
	i = cX
	goto Y
bn:
	gU = m.Env.PyObject_GetAttr(m, d, cY)
	a = m.M
	v = gU
	goto bo
bp:
	gV = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[120])))
	gW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if c1 == 0 {
		goto bu
	}
	gX = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, v, c0)
	a = m.M
	q = gX
bv:
	if q == 0 {
		eG = v
		goto bq
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	gZ = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[109])))
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if c5 == 0 {
		goto bw
	}
	g1 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, c4)
	a = m.M
	w = g1
bx:
	aY = 817
	if w != 0 {
		goto by
	}
	G = i
	P = 0
	Q = aY
	R = q
	S = aX
	goto d
bu:
	gY = m.Env.PyObject_GetAttr(m, v, c0)
	a = m.M
	q = gY
	goto bv
bw:
	g2 = m.Env.PyObject_GetAttr(m, d, c4)
	a = m.M
	w = g2
	goto bx
by:
	c6 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[116])))
	by = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[121])))
	g4 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, g3, by, g4)
	a = m.M
	if au == 0 {
		goto bz
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		x = au
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c7 + 1
	x = au
ad:
	g8 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[122])))
	g9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	db = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if db == 0 {
		goto bA
	}
	ha = m.T0[db].(func(*base.Module, int32, int32) int32)(m, x, da)
	a = m.M
	ae = ha
bB:
	if ae != 0 {
		goto bC
	}
	G = i
	P = w
	Q = aY
	R = q
	S = x
	goto d
bz:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bD
	}
	g5 = m.G11
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, c8, g6)
	a = m.M
	if g7 == 0 {
		G = i
		P = w
		Q = aY
		R = q
		S = aX
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c9 = Fn11053(m, by)
	a = m.M
	if c9 == 0 {
		G = i
		P = w
		Q = aY
		R = q
		S = aX
		goto d
	}
	x = c9
	goto ad
bA:
	hb = m.Env.PyObject_GetAttr(m, x, da)
	a = m.M
	ae = hb
	goto bB
bC:
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	hc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hd = m.G43
	if hc == hd {
		goto bE
	}
	af = 0
	av = i
	di = b + 80 | 4
	dj = -2147483645
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	e = Fn11037(m, av, di, dj)
	a = m.M
	if af == 0 {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ah:
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ai:
	aZ = 0
	if e != 0 {
		goto bG
	}
	L = aZ
	N = 0
	O = 816
	goto e
bE:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < de {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = de + 1
bH:
	df = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < df {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = df + 1
bI:
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto aj
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	af = bA
	av = bz
	di = b + 80
	dj = 4
	goto bF
bG:
	he = m.G31
	if e == he {
		goto ak
	}
	hf = m.G30
	if e == hf {
		goto ak
	}
	hg = m.G5
	if e != hg {
		goto bJ
	}
ak:
	hh = m.G31
	dw = base.B2i32(e == hh)
bK:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = base.B2i32(a0 < dx) & base.B2i32(dx>>1 < a0)
	if dw == 0 {
		goto bL
	}
	hi = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[123])))
	if dy == 0 {
		goto bM
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741824 <= dz {
		bC = a1
		goto al
	}
	bB = a1
	dB = dz
bN:
	*(*int32)(unsafe.Add(a, uint32(bB))) = dB + 1
	bC = bB
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0 + 1
	hm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hm+a0<<2))) = bC
am:
	dC = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[116])))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[117])))
	ho = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bD, ho)
	a = m.M
	if aw == 0 {
		goto bO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		f = aw
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD + 1
	f = aw
an:
	hs = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[114])))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dH == 0 {
		goto bP
	}
	hu = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, d, dG)
	a = m.M
	y = hu
bQ:
	if y != 0 {
		goto bR
	}
	dI = 0
	aG = f
	aH = dI
	aI = e
	aJ = dI
	aK = 823
	goto s
bJ:
	du = 0
	dv = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if du <= dv {
		dw = dv
		goto bK
	}
	aB = 0
	aC = e
	aD = du
	aE = 818
	goto j
bL:
	hk = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[124])))
	if dy == 0 {
		goto bS
	}
	dA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dA < 1073741824 {
		bB = a2
		dB = dA
		goto bN
	}
	bC = a2
	goto al
bM:
	hj = m.Env.PyList_Append(m, c, a1)
	a = m.M
	if hj != -1 {
		goto am
	}
	L = aZ
	N = e
	O = 819
	goto e
bS:
	hl = m.Env.PyList_Append(m, c, a2)
	a = m.M
	if hl != -1 {
		goto am
	}
	L = aZ
	N = e
	O = 821
	goto e
ao:
	L = aZ
	N = e
	O = 823
	goto e
bO:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto bT
	}
	hp = m.G11
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_GivenExceptionMatches(m, dE, hq)
	a = m.M
	if hr == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dF = Fn11053(m, bD)
	a = m.M
	if dF == 0 {
		goto ao
	}
	f = dF
	goto an
bP:
	hv = m.Env.PyObject_GetAttr(m, d, dG)
	a = m.M
	y = hv
	goto bQ
bR:
	hw = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[120])))
	hx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dK == 0 {
		goto bU
	}
	hy = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, y, dJ)
	a = m.M
	o = hy
bV:
	if o != 0 {
		goto bW
	}
	dL = 0
	ai = f
	aj = e
	H = y
	ak = 823
	al = dL
	am = dL
	goto c
bU:
	hz = m.Env.PyObject_GetAttr(m, y, dJ)
	a = m.M
	o = hz
	goto bV
bW:
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dM {
		goto ap
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dN
	if dN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	hA = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[109])))
	hB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if dP == 0 {
		goto bX
	}
	hC = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, d, dO)
	a = m.M
	r = hC
bY:
	if r != 0 {
		goto bZ
	}
	bg = e
	bh = f
	bi = 824
	bj = o
	bk = 0
	goto D
bX:
	hD = m.Env.PyObject_GetAttr(m, d, dO)
	a = m.M
	r = hD
	goto bY
bZ:
	dQ = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[116])))
	bE = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[121])))
	hF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bE, hF)
	a = m.M
	if ax == 0 {
		goto b0
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dR {
		s = ax
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR + 1
	s = ax
aq:
	hJ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[125])))
	hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dV == 0 {
		goto b1
	}
	hL = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, s, dU)
	a = m.M
	ag = hL
b2:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if ag == 0 {
		goto b3
	}
	if 1073741823 < a3 {
		goto ar
	}
	dW = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	hN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hO = m.G43
	if hN == hO {
		goto b4
	}
	ay = f
	ah = 0
	d1 = -2147483645
	d2 = b + 80 | 4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	j = Fn11037(m, ay, d2, d1)
	a = m.M
	if ah == 0 {
		goto x
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d3 {
		goto x
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d4
	if d4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d5 {
		goto as
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d6
	if d6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	d7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d7 {
		goto at
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d8
	if d8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d9 {
		goto au
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ea
	if ea != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
au:
	eb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eb {
		goto av
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ec
	if ec != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
av:
	if j != 0 {
		goto b6
	}
	L = 0
	N = e
	O = 823
	goto e
aw:
	ai = f
	aj = e
	H = r
	ak = 825
	al = o
	am = 0
	goto c
b0:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto b7
	}
	hG = m.G11
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dS, hH)
	a = m.M
	if hI == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dT = Fn11053(m, bE)
	a = m.M
	if dT == 0 {
		goto aw
	}
	s = dT
	goto aq
b1:
	hM = m.Env.PyObject_GetAttr(m, s, dU)
	a = m.M
	ag = hM
	goto b2
ax:
	if ei == 0 {
		goto b8
	}
	ej = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[126])))
	ek = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741824 <= ek {
		k = bJ
		goto ay
	}
	en = ek
	eo = bJ
	ep = ej + 998016
b9:
	*(*int32)(unsafe.Add(a, uint32(eo))) = en + 1
	hT = *(*int32)(unsafe.Add(a, uint32(ep)))
	k = hT
ay:
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eq + 1
ca:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	g = m.Env.PyObject_VectorcallMethod(m, hV, b+80, int32(-2147483647), bL)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto az
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	if g != 0 {
		goto cb
	}
	aB = k
	aC = j
	aD = bL
	aE = 831
	goto j
b3:
	bH = 825
	bI = 0
	if 1073741823 < a3 {
		ai = f
		aj = e
		H = r
		ak = bH
		al = o
		am = bI
		goto c
	}
	eh = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		ai = f
		aj = e
		H = r
		ak = bH
		al = o
		am = bI
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ai = f
	aj = e
	H = r
	ak = bH
	al = o
	am = bI
	goto c
b4:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dX {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dX + 1
cc:
	dY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dY {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dY + 1
cd:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dZ {
		goto aA
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d0
	if d0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	ay = bF
	ah = bG
	d1 = 4
	d2 = b + 80
	goto b5
b6:
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aB:
	hP = m.G31
	if j == hP {
		goto aC
	}
	hQ = m.G30
	if j == hQ {
		goto aC
	}
	hR = m.G5
	if j != hR {
		goto ce
	}
aC:
	hS = m.G31
	ei = base.B2i32(j == hS)
	goto ax
ce:
	ef = 0
	eg = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ef <= eg {
		ei = eg
		goto ax
	}
	L = ef
	N = j
	O = 826
	goto e
b8:
	el = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[128])))
	em = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < em {
		k = bK
		goto ay
	}
	en = em
	eo = bK
	ep = el + 997904
	goto b9
cb:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hW = m.G17
	if bM != hW {
		goto cf
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < et {
		z = g
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = et + 1
	z = g
aD:
	bN = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	eu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	ib = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ew = 25
	ex = 31
	ey = 2
	ez = 7
	A = Fn11238(m, b+80, 5, ib+ic+18, ev<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(ev)>>(uint(ey)%32))&ez|(eu<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(eu)>>(uint(ey)%32))&ez))
	a = m.M
	if A != 0 {
		goto cg
	}
	eT = z
	eU = k
	eV = 832
	eW = g
	eX = j
	goto Z
cf:
	hX = m.G36
	if bM != hX {
		goto ch
	}
	hY = m.G36
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+44))
	h0 = m.T0[hZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a4 = h0
aE:
	if a4 != 0 {
		z = a4
		goto aD
	}
	eP = k
	eQ = 832
	eR = g
	eS = j
	goto aa
ch:
	h1 = m.G35
	if bM == h1 {
		h2 = m.G35
		h3 = *(*int32)(unsafe.Add(a, uint32(h2)+44))
		h4 = m.T0[h3].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		a4 = h4
		goto aE
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[110])))
	h7 = m.Env.PyObject_Format(m, g, h6)
	a = m.M
	a4 = h7
	goto aE
cg:
	eA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eA {
		goto aF
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eB
	if eB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eC <= a5 {
		goto aG
	}
	if a5 <= eC>>1 {
		goto aG
	}
	eD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eD {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eD + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5 + 1
	id = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(id+a5<<2))) = A
cj:
	eE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eE {
		C = k
		D = g
		E = j
		goto l
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eF
	if eF != 0 {
		C = k
		D = g
		E = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	C = k
	D = g
	E = j
	goto l
aG:
	ie = m.Env.PyList_Append(m, c, A)
	a = m.M
	if ie != -1 {
		goto cj
	}
	aG = A
	aH = k
	aI = j
	aJ = g
	aK = 832
	goto s
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	aA = m.Env.PyObject_VectorcallMethod(m, ik, b+72, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eI {
		goto aH
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eJ
	if eJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aH:
	eK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eK {
		goto aI
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eL
	if eL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aI:
	if aA == 0 {
		eP = C
		eQ = 833
		eR = D
		eS = E
		goto aa
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	il = m.G17
	if eM == il {
		ao = c
		ap = C
		aq = E
		ar = D
		as = aA
		goto p
	}
	eN = m.G5
	if aA == eN {
		ao = c
		ap = C
		aq = E
		ar = D
		as = eN
		goto p
	}
	eO = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO + 30862
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = im
	in = m.G10
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eO+30561, b)
	a = m.M
	bV = aA
	bW = C
	bX = E
	bY = D
	bZ = 833
	goto C
}
func Fn12180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, fW, b, c, fX, fY, b5, fZ, f0, f1, f2, f3, ak, f4, f5, f6 int32
	var f7, b6, b7, f8, f9, ga, gb, b8, U, b9, ca, gc, gd, cb, cc, cd int32
	var ge, ce, gf, cf, gg, z, cg, ch, gh, bf, gi, al, ci, cj, gj, gk int32
	var gl, ck, V, gm, gn, gp, gq, cl, cm, cn, co, cp, bg, cq, cr, cs int32
	var gr, ct, cu, cv, gs, bh, gt, am, cw, cx, gu, gv, gw, cy, n, gx int32
	var gy, bi, bj, cz, cA, cB, cC, W, an, cD, cE, bk, cF, cG, cH, cI int32
	var cJ, ao, gz, gA, gB, gC, cK, ap, cL, gD, gE, cM, cN, ay, gF, cO int32
	var i, cP, bl, o, gG, gH, cQ, gI, bm, cR, bn, cS, cT, bo, bp, cU int32
	var cV, gJ, gK, gL, cW, cX, gM, cY, bq, cZ, c0, az, c1, c2, c3, aA int32
	var aB, c4, c5, X, c6, gN, gO, gP, aC, c7, c8, br, c9, da, db, gQ int32
	var bs, gR, aq, dc, dd, gS, gT, gU, de, p, gV, df, gW, dg, gX, gY int32
	var q, dh, di, dj, gZ, g0, bt, bu, dk, dl, dm, dn, ar, Y, do, dp int32
	var g1, g2, dq, aD, dr, ds, dt, du, dv, dw, A, dx, as, g3, dy, bv int32
	var g4, g5, aE, dz, dA, Z, dB, g6, g7, dC, dD, bw, dE, aF, g8, dF int32
	var h, bx, aG, r, g9, ha, dG, hb, by, dH, bz, dI, bA, dJ, bB, dK int32
	var dL, hc, hd, he, dM, dN, hf, hg, hh, hi, hj, hk, dO, aH, hl, aI int32
	var dP, hm, bC, hn, ho, aJ, dQ, dR, bD, hp, hq, x, hr, dS, hs, dT int32
	var ht, hu, s, dU, dV, hv, hw, bE, bF, dW, dX, dY, dZ, at, d0, bG int32
	var d1, hx, hy, aK, d2, d3, d4, d5, d6, d7, B, C, D, hz, hA, hB int32
	var hC, E, hD, hE, F, hF, d8, d9, hG, hH, aL, ea, eb, ec, ed, au int32
	var ee, hI, hJ, ef, eg, aM, hK, eh, j, ei, bH, t, hL, hM, ej, hN int32
	var bI, ek, bJ, el, em, bK, bL, en, eo, hO, hP, hQ, ep, eq, er, bM int32
	var es, av, et, hR, hS, eu, ev, aN, hT, ew, bN, ex, k, y, hU, hV int32
	var ey, hW, bO, ez, bP, eA, bQ, eB, bR, eC, eD, hX, hY, hZ, eE, eF int32
	var aO, bS, eG, h0, eH, bT, eI, h1, eJ, aP, eK, eL, eM, bU, aQ, eN int32
	var eO, aa, eP, eQ, h2, h3, l, eR, eS, h4, h5, h6, h7, eT, eU, eV int32
	var eW, eX, eY, eZ, h8, h9, ia, ib, e0, bV, e1, e2, aR, aS, e3, e4 int32
	var ab, e5, ic, id, ie, aT, e6, e7, bW, e8, e9, fa, ig, bX, ih, aw int32
	var fb, fc, ii, ij, ik, fd, u, il, fe, im, ff, in, io, v, fg, fh int32
	var fi, fj, ip, iq, bY, bZ, fk, fl, fm, fn, ac, ax, fo, fp, ir, is int32
	var fq, aU, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, G, H, I, J int32
	var K, fB, aV, aW, aX, aY, aZ, a0, a1, fC, fD, fE, fF, fG, fH, b0 int32
	var a2, a3, a4, a5, a6, a7, a8, fI, fJ, ad, ae, af, ag, ah, ai, b1 int32
	var b2, b3, fK, a9, ba, bb, bc, bd, be, fL, fM, L, N, O, P, Q int32
	var R, S, fN, fO, fP, fQ, fR, fS, d, f, e, g, it, fT, T, aj int32
	var b4, iu, fU, fV int32
	w = 0
	fW = m.G0
	b = fW - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fX {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
		fU = b
		fV = w
	}
aM:
	m.G0 = fU + 48
	return fV
B:
	iu = *(*int32)(unsafe.Add(a, uint32(b4)+44))
	fU = b4
	fV = iu
	goto aM
c:
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = -1
	Fn11966(m, T)
	a = m.M
	b4 = aj
	goto B
a:
	it = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if it == 0 {
		T = d
		aj = e
		goto c
	}
	fT = m.G1
	Fn12169(m)
	a = m.M
	Fn11952(m, fT+14116, g, fT+1743)
	a = m.M
	T = d
	aj = e
	goto c
f:
	if O == 0 {
		goto n
	}
	fN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fN {
		goto n
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fO
	if fO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if R == 0 {
		goto o
	}
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fP {
		goto o
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fQ
	if fQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if S == 0 {
		d = L
		f = N
		e = P
		g = Q
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		d = L
		f = N
		e = P
		g = Q
		goto a
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fS
	if fS != 0 {
		d = L
		f = N
		e = P
		g = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = L
	f = N
	e = P
	g = Q
	goto a
C:
	fL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fL {
		L = l0
		N = a9
		O = ba
		P = b
		Q = bb
		R = bc
		S = be
		goto f
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fM
	if fM != 0 {
		L = l0
		N = a9
		O = ba
		P = b
		Q = bb
		R = bc
		S = be
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	L = l0
	N = a9
	O = ba
	P = b
	Q = bb
	R = bc
	S = be
	goto f
p:
	fK = 0
	a9 = l1
	ba = fK
	bb = b1
	bc = fK
	bd = b2
	be = b3
	goto C
D:
	b1 = 506
	b2 = z
	b3 = 0
	goto p
e:
	if ah == 0 {
		L = l0
		N = ad
		O = ae
		P = b
		Q = af
		R = ag
		S = ai
		goto f
	}
	a9 = ad
	ba = ae
	bb = af
	bc = ag
	bd = ah
	be = ai
	goto C
E:
	fI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fI {
		ad = a2
		ae = a3
		af = a5
		ag = a6
		ah = a7
		ai = a8
		goto e
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fJ
	if fJ != 0 {
		ad = a2
		ae = a3
		af = a5
		ag = a6
		ah = a7
		ai = a8
		goto e
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	ad = a2
	ae = a3
	af = a5
	ag = a6
	ah = a7
	ai = a8
	goto e
F:
	b0 = 0
	a2 = l1
	a3 = b0
	a4 = fF
	a5 = fG
	a6 = b0
	a7 = fH
	a8 = b0
	goto E
G:
	fF = fD
	fG = fE
	fH = 0
	goto F
H:
	fD = fC
	fE = 523
	goto G
q:
	if aX == 0 {
		ad = aV
		ae = aW
		af = aY
		ag = aZ
		ah = a0
		ai = a1
		goto e
	}
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
	a7 = a0
	a8 = a1
	goto E
b:
	fB = 0
	aV = G
	aW = fB
	aX = H
	aY = I
	aZ = J
	a0 = fB
	a1 = K
	goto q
I:
	fA = 0
	G = l1
	H = fy
	I = fz
	J = fA
	K = fA
	goto b
J:
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hF = m.G5
	if F == hF {
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d8 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d8 + 1
aN:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	aL = m.Env.PyObject_VectorcallMethod(m, hH, b, int32(-2147483647), d9)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		goto K
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eb
	if eb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if aL != 0 {
		goto aO
	}
	d = l0
	f = l1
	e = b
	g = 531
	goto a
L:
	G = l1
	H = i
	I = 525
	J = 0
	K = br
	goto b
M:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dx
	Fn11915(m, dx)
	a = m.M
	Fn12156(m, A, b+28, b+24, b+20)
	a = m.M
	Fn12132(m, A, b+40, b+36, b+32)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g3 = m.G5
	if as == g3 {
		goto h
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dy + 1
aP:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[133])))
	aE = m.Env.PyObject_VectorcallMethod(m, g5, b, int32(-2147483647), bv)
	a = m.M
	Fn11915(m, as)
	a = m.M
	if aE != 0 {
		goto aQ
	}
	d6 = 531
	d7 = bv
aR:
	B = 0
	C = d6
	D = d7
d:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11950(m, A, hz, hA, hB)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11915(m, hC)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	hD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11915(m, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	hE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11915(m, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	G = A
	H = B
	I = C
	J = E
	K = D
	goto b
N:
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b9 + 1
aS:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	cb = m.Env.PyObject_VectorcallMethod(m, gd, b, int32(-2147483647), ca)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if cb != 0 {
		goto aT
	}
	d = l0
	f = l1
	e = b
	g = 503
	goto a
P:
	if b7 != 0 {
		goto N
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[135])))
	ga = m.G23
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	b8 = 0
	Fn11986(m, gb, f9, b8, b8)
	a = m.M
	d = l0
	f = l1
	e = b
	g = 502
	goto a
aL:
	if l2 != 0 {
		goto J
	}
	goto M
aK:
	fY = m.G5
	if l2 == fY {
		goto aU
	}
	b5 = 497
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = b5
		goto a
	}
	fZ = m.G1
	f0 = m.G10
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetString(m, f1, fZ+79133)
	a = m.M
	d = l0
	f = l1
	e = b
	g = b5
	goto a
aU:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[136])))
	if f3 == 0 {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f4 = m.G31
	if ak == f4 {
		goto Q
	}
	f5 = m.G30
	if ak == f5 {
		goto Q
	}
	f6 = m.G5
	if ak != f6 {
		goto aV
	}
Q:
	f7 = m.G31
	b7 = base.B2i32(ak == f7)
	goto P
aV:
	b6 = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto P
	}
	d = l0
	f = l1
	e = b
	g = 502
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cb
	ge = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < ce {
		goto aW
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = ce + 1
aW:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cf
	gg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cf == gg {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cg + 1
aX:
	ch = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[137])))
	bf = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[138])))
	gi = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bf, gi)
	a = m.M
	if al == 0 {
		goto aY
	}
	ci = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ci {
		V = al
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ci + 1
	V = al
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	gm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gn
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	cl = m.Env.PyObject_VectorcallMethod(m, gq, b, int32(-2147483644), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto S
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	if cl != 0 {
		goto aZ
	}
	d = l0
	f = l1
	e = b
	g = 506
	goto a
i:
	cs = 507
	gr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ct = m.Env.PyObject_Size(m, gr)
	a = m.M
	if ct == -1 {
		d = l0
		f = l1
		e = b
		g = cs
		goto a
	}
	cu = m.Env.PyLong_FromSsize_t(m, ct)
	a = m.M
	if cu == 0 {
		d = l0
		f = l1
		e = b
		g = cs
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu
	cv = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[137])))
	bh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[140])))
	gt = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bh, gt)
	a = m.M
	if am == 0 {
		goto a0
	}
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cw {
		n = am
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cw + 1
	n = am
U:
	gx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gy = m.G43
	if gx == gy {
		goto a1
	}
	W = 0
	an = n
	cD = b + 4
	cE = -2147483648
a2:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	cF = Fn11940(m, an, cD, cE, bk)
	a = m.M
	if W == bk {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cH
	if cH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	cI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cI {
		goto V
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	if cF != 0 {
		goto a3
	}
	d = l0
	f = l1
	e = b
	g = 508
	goto a
aY:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto a4
	}
	gj = m.G11
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cj, gk)
	a = m.M
	if gl == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	ck = Fn11955(m, bf)
	a = m.M
	if ck == 0 {
		goto D
	}
	V = ck
	goto R
aZ:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cl
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cq {
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cr
	if cr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto i
a0:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto W
	}
	gu = m.G11
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cx, gv)
	a = m.M
	if gw != 0 {
		goto a5
	}
	d = l0
	f = l1
	e = b
	g = 508
	goto a
W:
	cy = Fn11955(m, bh)
	a = m.M
	if cy != 0 {
		n = cy
		goto U
	}
	d = l0
	f = l1
	e = b
	g = 508
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
a1:
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cz {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cz + 1
a6:
	cA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cA + 1
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	W = bj
	an = bi
	cD = b
	cE = 1
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cF
	ao = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[141])))
	gA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[142])))
	gB = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[137])))
	gC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[143])))
	cK = Fn11941(m, ao+874548, 0, gz, c, gA, gB, gC)
	a = m.M
	if cK == 0 {
		d = l0
		f = l1
		e = b
		g = 510
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cK
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gD = m.G20
	if cL == gD {
		goto a8
	}
	gE = m.G21
	if cL != gE {
		goto a9
	}
a8:
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		cN = 0
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM + 1
	cN = 0
ba:
	i = ap
	cP = 0
	bl = cN
bb:
	o = cP
s:
	if bl != 0 {
		goto bc
	}
	gG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gH = m.G20
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gG != gH {
		goto bd
	}
	if cQ <= o {
		goto j
	}
	gI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(gI+o<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cR < 1073741824 {
		cT = cR
		bo = bm
		goto Y
	}
	bp = bm
Z:
	c3 = bp
	aA = o + 1
be:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c3
	if aB == 0 {
		goto t
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c4 {
		goto t
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c5
	if c5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c6 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c6 + 1
bf:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gN
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	aC = m.Env.PyObject_VectorcallMethod(m, gP, b, int32(-2147483646), int32(0))
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c7 {
		goto aa
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c8
	if c8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aa:
	br = 0
	if aC != 0 {
		goto bg
	}
	G = l1
	H = i
	I = 524
	J = 0
	K = br
	goto b
a9:
	ay = m.Env.PyObject_GetIter(m, ap)
	a = m.M
	if ay == 0 {
		d = l0
		f = l1
		e = b
		g = 523
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gF)+112))
	if cO == 0 {
		fC = ay
		goto H
	}
	i = ay
	cP = -1
	bl = cO
	goto bb
j:
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto ab
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cY = Fn12168(m, l0, gM, b+44)
	a = m.M
	if cY == 1 {
		goto bh
	}
	if cY != 0 {
		goto M
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cZ {
		goto ac
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = c0
	if c0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto J
bc:
	cU = m.T0[bl].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cU != 0 {
		c3 = cU
		aA = o
		goto be
	}
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto j
	}
	gJ = m.G22
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = Fn11987(m, cV, gK)
	a = m.M
	if gL == 0 {
		fC = i
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cT + 1
	bp = bo
	goto Z
bd:
	if cQ <= o {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i+16+o<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cS {
		bp = bn
		goto Z
	}
	cT = cS
	bo = bn
	goto Y
bh:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	b4 = b
	goto B
bg:
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c9 {
		goto ad
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = da
	if da != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	db = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[137])))
	bs = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[145])))
	gR = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bs, gR)
	a = m.M
	if aq == 0 {
		goto bi
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		p = aq
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dc + 1
	p = aq
ae:
	gV = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[146])))
	gW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dg == 0 {
		goto bj
	}
	gX = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, p, df)
	a = m.M
	q = gX
bk:
	dh = 525
	if q == 0 {
		G = l1
		H = i
		I = dh
		J = p
		K = br
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < di {
		goto af
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	if dj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	gZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g0 = m.G43
	if gZ == g0 {
		goto bl
	}
	ar = q
	Y = 0
	do = -2147483646
	dp = b + 4
bm:
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g2
	dq = 0
	aD = Fn11940(m, ar, dp, do, dq)
	a = m.M
	if Y == dq {
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dr {
		goto v
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ds
	if ds != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dt {
		goto ag
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = du
	if du != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ag:
	if aD == 0 {
		fy = i
		fz = dh
		goto I
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dv {
		o = aA
		goto s
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw
	if dw != 0 {
		o = aA
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	o = aA
	goto s
bi:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bn
	}
	gS = m.G11
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dd, gT)
	a = m.M
	if gU == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	de = Fn11955(m, bs)
	a = m.M
	if de == 0 {
		goto L
	}
	p = de
	goto ae
bj:
	gY = m.Env.PyObject_GetAttr(m, p, df)
	a = m.M
	q = gY
	goto bk
bl:
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dk {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dk + 1
bo:
	dl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dl + 1
bp:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	ar = bt
	Y = bu
	do = 3
	dp = b
	goto bm
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	g6 = m.G20
	if dB == g6 {
		goto bq
	}
	g7 = m.G21
	if dB != g7 {
		goto br
	}
bq:
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dC <= 1073741823 {
		goto bs
	}
	h = Z
	bx = 0
	aG = 0
ai:
	r = bx
w:
	if aG != 0 {
		goto bt
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ha = m.G20
	dG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g9 != ha {
		goto bu
	}
	if dG <= r {
		goto k
	}
	hb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	by = *(*int32)(unsafe.Add(a, uint32(hb+r<<2)))
	dH = *(*int32)(unsafe.Add(a, uint32(by)))
	if dH < 1073741824 {
		bA = by
		dJ = dH
		goto aj
	}
	bB = by
ak:
	dO = bB
	aH = r + 1
bv:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dO
	Fn11915(m, hl)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dP + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	hm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hm
	bC = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[147])))
	aJ = m.Env.PyObject_VectorcallMethod(m, ho, b, int32(-2147483646), bC)
	a = m.M
	Fn11915(m, aI)
	a = m.M
	if aJ != 0 {
		goto bx
	}
	B = h
	C = 533
	D = bC
	goto d
aQ:
	dz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dz {
		goto h
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dA
	if dA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto h
br:
	bw = 0
	dE = 532
	aF = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	if aF == bw {
		d6 = dE
		d7 = bw
		goto aR
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(g8)+112))
	if dF == 0 {
		B = aF
		C = dE
		D = bw
		goto d
	}
	h = aF
	bx = -1
	aG = dF
	goto ai
bs:
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC + 1
	dD = 0
	h = Z
	bx = dD
	aG = dD
	goto ai
k:
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11950(m, A, hf, hg, hh)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11962(m, A, hi, hj, hk)
	a = m.M
	d = l0
	f = A
	e = b
	g = 528
	goto a
bt:
	dK = m.T0[aG].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dK != 0 {
		dO = dK
		aH = r
		goto bv
	}
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto k
	}
	hc = m.G22
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = Fn11987(m, dL, hd)
	a = m.M
	if he != 0 {
		goto by
	}
	B = h
	C = 532
	D = 0
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(bA))) = dJ + 1
	bB = bA
	goto ak
bu:
	if dG <= r {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h+16+r<<2)))
	dI = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dI {
		bB = bz
		goto ak
	}
	bA = bz
	dJ = dI
	goto aj
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bx:
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dQ {
		goto am
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dR
	if dR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	bD = 534
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[145])))
	x = Fn11939(m, hq)
	a = m.M
	if x == 0 {
		B = h
		C = bD
		D = bC
		goto d
	}
	hr = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[148])))
	hs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dT == 0 {
		goto bz
	}
	ht = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, x, dS)
	a = m.M
	s = ht
bA:
	if s != 0 {
		goto bB
	}
	B = h
	C = bD
	D = x
	goto d
bz:
	hu = m.Env.PyObject_GetAttr(m, x, dS)
	a = m.M
	s = hu
	goto bA
bB:
	dU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dU {
		goto an
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dV
	if dV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	hv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hw = m.G43
	if hv == hw {
		goto bC
	}
	at = s
	d0 = -2147483646
	bG = 0
	d1 = b + 4
bD:
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	hx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hy
	aK = Fn11940(m, at, d1, d0, 0)
	a = m.M
	Fn11915(m, bG)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ao:
	if aK != 0 {
		goto bE
	}
	B = h
	C = bD
	D = 0
	goto d
bC:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dW + 1
bF:
	dX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dX {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dX + 1
bG:
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	at = bE
	d0 = 3
	bG = bF
	d1 = b
	goto bD
bE:
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d4 {
		r = aH
		goto w
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d5
	if d5 != 0 {
		r = aH
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	r = aH
	goto w
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hI = m.G20
	if ee == hI {
		goto bH
	}
	hJ = m.G21
	if ee != hJ {
		goto bI
	}
bH:
	ef = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ef {
		eg = 0
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ef + 1
	eg = 0
bJ:
	j = au
	ei = 0
	bH = eg
bK:
	t = ei
x:
	if bH != 0 {
		goto bL
	}
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hM = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hL != hM {
		goto bM
	}
	if ej <= t {
		goto l
	}
	hN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(hN+t<<2)))
	ek = *(*int32)(unsafe.Add(a, uint32(bI)))
	if ek < 1073741824 {
		em = ek
		bK = bI
		goto aq
	}
	bL = bI
ar:
	e2 = bL
	aR = t + 1
bN:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e2
	if aS == 0 {
		goto y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e3 {
		goto y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e4
	if e4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
y:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e5 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = e5 + 1
bO:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ic
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	aT = m.Env.PyObject_VectorcallMethod(m, ie, b, int32(-2147483646), int32(0))
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e6 {
		goto as
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e7
	if e7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	bW = 0
	if aT != 0 {
		goto bP
	}
	G = l1
	H = j
	I = 533
	J = 0
	K = bW
	goto b
aO:
	ec = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ec {
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ed
	if ed != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto g
at:
	fD = fx
	fE = 532
	goto G
bI:
	aM = m.Env.PyObject_GetIter(m, au)
	a = m.M
	if aM == 0 {
		d = l0
		f = l1
		e = b
		g = 532
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hK)+112))
	if eh == 0 {
		fx = aM
		goto at
	}
	j = aM
	ei = -1
	bH = eh
	goto bK
bQ:
	G = l1
	H = j
	I = 534
	J = 0
	K = bW
	goto b
l:
	ep = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	er = 0
	bM = m.Env.PySet_New(m, er)
	a = m.M
	if bM != 0 {
		goto bR
	}
	d = l0
	f = l1
	e = b
	g = 536
	goto a
bL:
	en = m.T0[bH].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if en != 0 {
		e2 = en
		aR = t
		goto bN
	}
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto l
	}
	hO = m.G22
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = Fn11987(m, eo, hP)
	a = m.M
	if hQ == 0 {
		fx = j
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
aq:
	*(*int32)(unsafe.Add(a, uint32(bK))) = em + 1
	bL = bK
	goto ar
bM:
	if ej <= t {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j+16+t<<2)))
	el = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < el {
		bL = bJ
		goto ar
	}
	em = el
	bK = bJ
	goto aq
bR:
	es = m.Env.PySet_New(m, int32(0))
	a = m.M
	if es == 0 {
		fF = bM
		fG = 536
		fH = er
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bM
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	et = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hR = m.G20
	if et == hR {
		goto bS
	}
	hS = m.G21
	if et != hS {
		goto bT
	}
bS:
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		ev = 0
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eu + 1
	ev = 0
bU:
	bN = ev
	ex = 0
	k = av
bV:
	y = ex
av:
	if bN != 0 {
		goto bW
	}
	hU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hV = m.G20
	ey = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hU != hV {
		goto bX
	}
	if ey <= y {
		goto m
	}
	hW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(hW+y<<2)))
	ez = *(*int32)(unsafe.Add(a, uint32(bO)))
	if ez < 1073741824 {
		bQ = bO
		eB = ez
		goto aw
	}
	bR = bO
ax:
	eM = bR
	bU = y + 1
bY:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eM
	if aQ == 0 {
		goto z
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		goto z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eO
	if eO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eP {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eP + 1
bZ:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	l = m.Env.PyObject_VectorcallMethod(m, h3, b, int32(-2147483647), eQ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eR {
		goto ay
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eS
	if eS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	if l != 0 {
		goto b0
	}
	b1 = 538
	b2 = k
	b3 = 0
	goto p
az:
	b1 = 537
	b2 = e1
	b3 = 0
	goto p
bT:
	aN = m.Env.PyObject_GetIter(m, av)
	a = m.M
	if aN == 0 {
		d = l0
		f = l1
		e = b
		g = 537
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(hT)+112))
	if ew == 0 {
		e1 = aN
		goto az
	}
	bN = ew
	ex = -1
	k = aN
	goto bV
aA:
	bV = 0
	ad = l1
	ae = bV
	af = e0
	ag = bV
	ah = k
	ai = bV
	goto e
b1:
	e0 = 541
	goto aA
m:
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eE {
		goto aB
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eF
	if eF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	aO = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aO != 0 {
		goto b2
	}
	d = l0
	f = l1
	e = b
	g = 542
	goto a
bW:
	eC = m.T0[bN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if eC != 0 {
		eM = eC
		bU = y
		goto bY
	}
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto m
	}
	hX = m.G22
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = Fn11987(m, eD, hY)
	a = m.M
	if hZ == 0 {
		e1 = k
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aw:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eB + 1
	bR = bQ
	goto ax
bX:
	if ey <= y {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+16+y<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eA {
		bR = bP
		goto ax
	}
	bQ = bP
	eB = eA
	goto aw
b2:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eG {
		eH = bS
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eG + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eH = h0
b3:
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = eH
	bT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eI = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eI {
		eJ = bT
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eI + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eJ = h1
b4:
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = eJ
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	if aP == 0 {
		T = l0
		aj = b
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eK {
		T = l0
		aj = b
		goto c
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eL
	if eL != 0 {
		T = l0
		aj = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	T = l0
	aj = b
	goto c
b0:
	h4 = m.G31
	if l == h4 {
		goto aC
	}
	h5 = m.G30
	if l == h5 {
		goto aC
	}
	h6 = m.G5
	if l != h6 {
		goto b5
	}
aC:
	h7 = m.G31
	eW = base.B2i32(l == h7)
b6:
	eX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eX {
		goto aD
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eY
	if eY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aD:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eW == 0 {
		goto b7
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h9 = m.Env.PySet_Add(m, h8, eZ)
	a = m.M
	if h9 != -1 {
		y = bU
		goto av
	}
	e0 = 539
	goto aA
b5:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if eT <= eU {
		eW = eU
		goto b6
	}
	eV = 0
	aV = l1
	aW = eV
	aX = l
	aY = 538
	aZ = eV
	a0 = k
	a1 = eT
	goto q
b7:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ib = m.Env.PySet_Add(m, ia, eZ)
	a = m.M
	if ib != -1 {
		y = bU
		goto av
	}
	goto b1
bP:
	e8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e8 {
		goto aE
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e9
	if e9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aE:
	fa = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[137])))
	bX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[145])))
	ih = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, ig, bX, ih)
	a = m.M
	if aw == 0 {
		goto b8
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fb {
		u = aw
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fb + 1
	u = aw
aF:
	il = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[148])))
	im = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if ff == 0 {
		goto b9
	}
	in = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, u, fe)
	a = m.M
	v = in
ca:
	fg = 534
	if v != 0 {
		goto cb
	}
	fh = 0
	aV = l1
	aW = u
	aX = j
	aY = fg
	aZ = fh
	a0 = fh
	a1 = bW
	goto q
aG:
	goto bQ
b8:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cc
	}
	ii = m.G11
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, fc, ij)
	a = m.M
	if ik == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	fd = Fn11955(m, bX)
	a = m.M
	if fd == 0 {
		goto aG
	}
	u = fd
	goto aF
b9:
	io = m.Env.PyObject_GetAttr(m, u, fe)
	a = m.M
	v = io
	goto ca
cb:
	fi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fi {
		goto aH
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fj
	if fj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	ip = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iq = m.G43
	if ip == iq {
		goto cd
	}
	ac = 0
	ax = v
	fo = -2147483646
	fp = b + 4
ce:
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ir = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = is
	fq = 0
	aU = Fn11940(m, ax, fp, fo, fq)
	a = m.M
	if ac == fq {
		goto A
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fr {
		goto A
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fs
	if fs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	ft = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ft {
		goto aI
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fu
	if fu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aI:
	if aU == 0 {
		fy = j
		fz = fg
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fv {
		t = aR
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fw
	if fw != 0 {
		t = aR
		goto x
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	t = aR
	goto x
cd:
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fk {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fk + 1
cf:
	fl = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fl {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fl + 1
cg:
	fm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fm {
		goto aJ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fn
	if fn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	ac = bZ
	ax = bY
	fo = 3
	fp = b
	goto ce
}
func Fn12652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, gG, b, gH, bF, bG, cy, bH, gI, gJ, ac, a6, gK, gL, gM, a7 int32
	var cz, c, gN, cA, gO, cB, gP, a8, gQ, gR, gS, cC, cD, gT, ad, bI int32
	var cE, aA, o, bJ, cF, cG, bK, gU, cH, cI, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, a9, av, g6, ba, bL, cJ, l, g7, cK, g8, cL int32
	var g9, ha, ae, bM, hb, bb, hc, hd, he, cM, r, cN, cO, hf, cP, hg int32
	var cQ, hh, hi, af, cR, cS, cT, cU, cV, cW, cX, cY, cZ, bN, hj, bc int32
	var hk, hl, hm, c0, v, c1, c2, hn, c3, ho, c4, hp, hq, n, bd, bO int32
	var hr, c5, c6, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, be, bP int32
	var hD, bQ, bf, c7, w, bg, hE, hF, hG, hH, c8, hI, hJ, hK, hL, bh int32
	var bi, bj, bk, c9, da, db, f, bR, dc, dd, de, df, dg, dh, di, dj int32
	var dk, bS, hM, hN, u, dl, dm, hO, dn, do, hP, hQ, hR, dp, hS, dq int32
	var bl, hT, aB, dr, ds, dt, C, hU, bT, ag, hV, du, bU, dv, bV, dw int32
	var hW, s, ah, p, dx, dy, hX, hY, d, dz, dA, hZ, h0, h1, h2, dB int32
	var dC, bW, h3, dD, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, bm int32
	var x, ig, ih, dE, ii, ij, dF, dG, dH, dI, dJ, dK, bn, dL, dM, dN int32
	var aC, dO, dP, dQ, dR, dS, dT, bX, dU, aw, I, dV, aD, dW, aE, dX int32
	var y, g, dY, ik, bY, il, aF, dZ, d0, im, in, io, d1, D, ip, d2 int32
	var iq, d3, ir, is, j, d4, d5, it, iu, iv, iw, d6, ix, d7, bZ, d8 int32
	var d9, b0, ea, iy, eb, b1, ec, iz, aG, ed, b2, b3, ee, iA, ef, b4 int32
	var ax, iB, iC, iD, bo, b5, eg, b6, eh, iE, ei, b7, ej, iF, ek, aH int32
	var b8, iG, bp, el, em, iH, iI, bq, en, eo, ep, eq, er, es, br, bs int32
	var et, eu, ev, ew, bt, ex, ey, ez, eA, eB, eC, eD, h, E, iJ, b9 int32
	var ai, iK, eE, ca, eF, cb, eG, iL, aj, q, t, eH, eI, iM, iN, e int32
	var eJ, eK, iO, iP, iQ, iR, eL, eM, cc, iS, eN, iT, iU, iV, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, bu, z, i4, i5, eO, i6, i7, eP, eQ, eR int32
	var eS, eT, eU, bv, eV, eW, eX, aI, eY, eZ, e0, e1, e2, e3, cd, e4 int32
	var ay, J, e5, aJ, e6, aK, e7, i, A, e8, i8, ce, i9, aL, e9, fa int32
	var ja, jb, jc, fb, F, jd, fc, je, fd, jf, jg, k, fe, ff, jh, ji int32
	var jj, jk, fg, jl, fh, cf, fi, fj, cg, fk, jm, fl, ch, fm, jn, aM int32
	var fn, ci, cj, fo, jo, fp, ck, az, jp, jq, jr, bw, cl, fq, cm, fr int32
	var js, fs, cn, ft, jt, fu, aN, co, ju, bx, fv, fw, jv, jw, by, fx int32
	var fy, fz, fA, fB, fC, bz, bA, fD, fE, fF, fG, bB, fH, fI, fJ, fK int32
	var fL, fM, fN, B, G, H, jx, jy, fO, fP, cp, cq, cr, cs, ct, fQ int32
	var bC, fR, fS, fT, fU, fV, fW, cu, fX, aO, aP, aQ, aR, aS, fY, bD int32
	var fZ, f0, f1, f2, cv, f3, f4, f5, f6, cw, f7, f8, f9, ga, gb, K int32
	var L, N, O, P, Q, R, S, T, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, U, V, W, X, Y, Z, aa, ab, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, gn, gp, ak, al, am, an, ao, ap, aq, gq, gr, gs, gt int32
	var gu, gv, ar, as, at, au, gw, a1, a2, a3, a4, gx, gy, gz, gA, gB int32
	var gC, bE, gD, gE, gF, a5 int32
	var jz int64
	var jA float64
	_, _, _, _ = gM, gS, iI, jw
	cx = 0
	gG = m.G0
	b = gG - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	gH = m.G1
	jz = *(*int64)(unsafe.Add(a, uint32(gH)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jz
	if l3 == cx {
		goto aa
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto c
	}
	if bF == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto a2
	default:
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8 + 125401
	gQ = m.G10
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, a8+124823, b)
	a = m.M
c:
	gF = m.G1
	Fn12603(m, gF+106866, 30, gF+2472)
	a = m.M
	a5 = 0
o:
	m.G0 = b + 112
	return a5
ac:
	if ad != 0 {
		goto a4
	}
	bI = 0
	ar = 32
	as = bI
	at = bI
	au = bI
d:
	gw = m.G1
	Fn12603(m, gw+106866, ar, gw+2472)
	a = m.M
	a1 = 0
	a2 = as
	a3 = at
	a4 = au
a5:
	if a2 == 0 {
		goto s
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gx {
		goto s
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gy
	if gy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	if a3 == 0 {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gz {
		goto t
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gA
	if gA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	if a4 == 0 {
		goto u
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gB {
		goto u
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gC
	if gC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bE == 0 {
		a5 = a1
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gD {
		a5 = a1
		goto o
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gE
	if gE != 0 {
		a5 = a1
		goto o
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a5 = a1
	goto o
a6:
	gT = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	ad = gT
	goto ac
a7:
	if ac == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto c
v:
	gN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[151])))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if cB == 0 {
		goto a6
	}
	gP = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	ad = gP
	goto ac
aa:
	if l2 != 1 {
		goto a3
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cz {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cz + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	c = a7
	goto v
ab:
	bH = 0
	gI = m.G1
	gJ = Fn12643(m, l3, l1+l2<<2, b+80, bH, b+56, l2, bF, gI+108023, bH)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gJ < bH {
		goto a7
	}
	if l2 != 0 {
		c = ac
		goto v
	}
	if ac != 0 {
		c = ac
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6 + 125401
	gK = m.G10
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, a6+124823, b+32)
	a = m.M
	goto c
a2:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cy + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	goto ab
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cE = 32
	aA = 0
	o = Fn12601(m, ad, b+80|4, -2147483648)
	a = m.M
	if o != 0 {
		goto ba
	}
	bJ = 0
	cV = ad
	cW = bJ
	cX = cE
	cY = bJ
	cZ = bJ
bb:
	bN = 0
	K = cV
	L = bN
	N = bN
	O = cW
	P = cX
	Q = cY
	R = aA
	S = cZ
	T = bN
f:
	gc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gc {
		U = L
		V = N
		W = O
		X = P
		Y = Q
		Z = R
		aa = S
		ab = T
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gd
	if gd != 0 {
		U = L
		V = N
		W = O
		X = P
		Y = Q
		Z = R
		aa = S
		ab = T
		goto e
	}
	ge = K
	gf = L
	gg = N
	gh = O
	gi = P
	gj = Q
	gk = R
	gl = S
	gm = T
bc:
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	U = gf
	V = gg
	W = gh
	X = gi
	Y = gj
	Z = gk
	aa = gl
	ab = gm
e:
	if U == 0 {
		ak = V
		al = W
		am = X
		an = Y
		ao = Z
		ap = aa
		aq = ab
		goto w
	}
	aT = U
	aU = V
	aV = W
	aW = X
	aX = Y
	aY = Z
	aZ = aa
	a0 = ab
ad:
	gn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gn {
		ak = aU
		al = aV
		am = aW
		an = aX
		ao = aY
		ap = aZ
		aq = a0
		goto w
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gp
	if gp != 0 {
		ak = aU
		al = aV
		am = aW
		an = aX
		ao = aY
		ap = aZ
		aq = a0
		goto w
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ak = aU
	al = aV
	am = aW
	an = aX
	ao = aY
	ap = aZ
	aq = a0
w:
	if al == 0 {
		goto x
	}
	gq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gq {
		goto x
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gr
	if gr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gs {
		goto y
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gt
	if gt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if aq == 0 {
		ar = am
		as = an
		at = ao
		au = ap
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gu {
		ar = am
		as = an
		at = ao
		au = ap
		goto d
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gv
	if gv != 0 {
		ar = am
		as = an
		at = ao
		au = ap
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ar = am
	as = an
	at = ao
	au = ap
	goto d
ae:
	gb = 0
	K = l
	L = f7
	N = gb
	O = f8
	P = 33
	Q = f9
	R = aA
	S = ga
	T = gb
	goto f
af:
	cw = 0
	f7 = ae
	f8 = cw
	f9 = cw
	ga = cw
	goto ae
bd:
	hj = m.G1
	bc = m.Env.PyObject_Str(m, af)
	a = m.M
	if bc == 0 {
		goto ag
	}
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[152])))
	hl = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	hm = m.G17
	if hl == hm {
		v = bc
		goto be
	}
	c0 = Fn12653(m, bc, hk)
	a = m.M
	if c0 == 0 {
		goto ag
	}
	v = c0
be:
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	hn = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[153])))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if c4 == 0 {
		goto bf
	}
	hp = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	n = hp
bg:
	if n != 0 {
		goto bh
	}
	bd = 0
	K = l
	L = bd
	N = v
	O = r
	P = 34
	Q = bd
	R = aA
	S = bd
	T = bd
	goto f
ba:
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ai:
	bK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gU = m.G17
	if bK != gU {
		goto bi
	}
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if cH <= 1073741823 {
		goto bj
	}
	l = o
z:
	g7 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[154])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if cL == 0 {
		goto bk
	}
	g9 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	ae = g9
bl:
	if ae != 0 {
		goto bm
	}
	bM = 0
	cS = bM
	cT = bM
	cU = bM
bn:
	cV = l
	cW = cS
	cX = 33
	cY = cT
	cZ = cU
	goto bb
aj:
	if 1073741823 < bL {
		l = ba
		goto z
	}
	cJ = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ != 0 {
		l = ba
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = ba
	goto z
bi:
	gV = m.G36
	if bK != gV {
		goto bo
	}
	gW = m.G36
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+44))
	gY = m.T0[gX].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	a9 = gY
ak:
	if a9 != 0 {
		goto bp
	}
	av = 0
	aT = o
	aU = av
	aV = av
	aW = 32
	aX = av
	aY = av
	aZ = av
	a0 = av
	goto ad
bj:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	ba = o
	bL = cI
	goto aj
bo:
	gZ = m.G35
	if bK == gZ {
		g0 = m.G35
		g1 = *(*int32)(unsafe.Add(a, uint32(g0)+44))
		g2 = m.T0[g1].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		a9 = g2
		goto ak
	}
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[152])))
	g5 = m.Env.PyObject_Format(m, o, g4)
	a = m.M
	a9 = g5
	goto ak
bp:
	g6 = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = a9
	bL = g6
	goto aj
bk:
	ha = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	ae = ha
	goto bl
bm:
	hb = m.G1
	bb = m.Env.PyObject_Str(m, ae)
	a = m.M
	if bb == 0 {
		goto af
	}
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[152])))
	hd = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	he = m.G17
	if hd == he {
		r = bb
		goto bq
	}
	cM = Fn12653(m, bb, hc)
	a = m.M
	if cM == 0 {
		goto af
	}
	r = cM
bq:
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto al
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	hf = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[155])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if cQ == 0 {
		goto br
	}
	hh = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	af = hh
bs:
	if af != 0 {
		goto bd
	}
	cR = 0
	cS = r
	cT = cR
	cU = cR
	goto bn
br:
	hi = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	af = hi
	goto bs
ag:
	f6 = 0
	f7 = af
	f8 = r
	f9 = f6
	ga = f6
	goto ae
bf:
	hq = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	n = hq
	goto bg
bh:
	bO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hr = m.G17
	if bO != hr {
		goto bt
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c5 <= 1073741823 {
		goto bu
	}
	w = n
A:
	bg = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hH
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	hI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bh = 25
	bi = 31
	bj = 2
	bk = 7
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	da = *(*int32)(unsafe.Add(a, uint32(v)+16))
	db = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f = Fn12654(m, b+80, 8, hI+hJ+hK+hL+52, c8<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c8)>>(uint(bj)%32))&bk|(c9<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c9)>>(uint(bj)%32))&bk)|(da<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(da)>>(uint(bj)%32))&bk)|(db<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(db)>>(uint(bj)%32))&bk))
	a = m.M
	if f != 0 {
		goto bv
	}
	bR = 0
	K = l
	L = bR
	N = v
	O = r
	P = cE
	Q = bR
	R = aA
	S = bR
	T = w
	goto f
am:
	if 1073741823 < bQ {
		w = bf
		goto A
	}
	c7 = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c7
	if c7 != 0 {
		w = bf
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = bf
	goto A
bt:
	hs = m.G36
	if bO != hs {
		goto bw
	}
	ht = m.G36
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+44))
	hv = m.T0[hu].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	be = hv
an:
	if be != 0 {
		goto bx
	}
	bP = 0
	K = l
	L = n
	N = v
	O = r
	P = 34
	Q = bP
	R = aA
	S = bP
	T = bP
	goto f
bu:
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = c6
	bQ = c6
	bf = n
	goto am
bw:
	hw = m.G35
	if bO == hw {
		hx = m.G35
		hy = *(*int32)(unsafe.Add(a, uint32(hx)+44))
		hz = m.T0[hy].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		be = hz
		goto an
	}
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[152])))
	hC = m.Env.PyObject_Format(m, n, hB)
	a = m.M
	be = hC
	goto an
bx:
	hD = *(*int32)(unsafe.Add(a, uint32(n)))
	bQ = hD
	bf = be
	goto am
bv:
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto ar
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dj
	if dj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
by:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	u = m.Env.PyObject_VectorcallMethod(m, hN, b+68, int32(-2147483647), bS)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto as
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if u == 0 {
		ar = 37
		as = f
		at = bS
		au = 0
		goto d
	}
	hO = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[160])))
	if u != dn {
		goto bz
	}
	aB = 0
p:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		goto at
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	if ds != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	if aB != 0 {
		goto bA
	}
	dt = 0
	B = f
	G = dt
	H = dt
a:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[161])))
	fO = m.Env.PyUnicode_Concat(m, B, jy)
	a = m.M
	if fO == 0 {
		goto bB
	}
	a1 = fO
	a2 = B
	a3 = G
	a4 = H
	goto a5
bz:
	do = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hP = m.G36
	if do != hP {
		goto bC
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hQ&-6 != 10 {
		aB = 1
		goto p
	}
	hT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aB = base.B2i32(hT != 1)
	goto p
bC:
	hR = m.G35
	if do == hR {
		jA = *(*float64)(unsafe.Add(a, uint32(u)+8))
		aB = base.F64_ne(jA, float64(-1))
		goto p
	}
	dp = 0
	hS = m.Env.PyObject_RichCompare(m, u, dn, int32(3))
	a = m.M
	dq = Fn12655(m, hS)
	a = m.M
	if dp <= dq {
		aB = dq
		goto p
	}
	bl = 0
	aT = u
	aU = dp
	aV = bl
	aW = 37
	aX = f
	aY = bl
	aZ = bl
	a0 = bl
	goto ad
au:
	fY = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = ah
	if bD == 0 {
		goto B
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fZ {
		goto B
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f0
	if f0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
B:
	if p == 0 {
		goto C
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto C
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	cv = 0
	if s == cv {
		U = aO
		V = aP
		W = aQ
		X = aR
		Y = f
		Z = d
		aa = cv
		ab = aS
		goto e
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f3 {
		U = aO
		V = aP
		W = aQ
		X = aR
		Y = f
		Z = d
		aa = cv
		ab = aS
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f4
	f5 = 0
	if f4 != 0 {
		U = aO
		V = aP
		W = aQ
		X = aR
		Y = f
		Z = d
		aa = f5
		ab = aS
		goto e
	}
	ge = s
	gf = aO
	gg = aP
	gh = aQ
	gi = aR
	gj = f
	gk = d
	gl = f5
	gm = aS
	goto bc
av:
	aO = I
	aP = y
	aQ = fX
	aR = 42
	aS = g
	goto au
aw:
	fX = 0
	goto av
ax:
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+92))
	bC = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = aj
	if bC == 0 {
		goto D
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fR {
		goto D
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fS
	if fS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
D:
	if q == 0 {
		goto E
	}
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fT {
		goto E
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fU
	if fU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	if t == 0 {
		goto F
	}
	fV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fV {
		goto F
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fW
	if fW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cu = 0
	if cp == cu {
		U = cq
		V = cr
		W = cu
		X = cs
		Y = h
		Z = d
		aa = e
		ab = ct
		goto e
	}
	K = cp
	L = cq
	N = cr
	O = cu
	P = cs
	Q = h
	R = d
	S = e
	T = ct
	goto f
ay:
	cp = fP
	cq = i
	cr = J
	cs = 48
	ct = A
	goto ax
az:
	fP = 0
	goto ay
bA:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bT = hU
bD:
	ag = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ag == 0 {
		goto bE
	}
	hV = m.G5
	if ag != hV {
		goto bF
	}
bE:
	du = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if du != 0 {
		bT = du
		goto bD
	}
	bU = 0
	s = bU
	ah = bU
	p = bU
bG:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
bH:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dy
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	d = m.Env.PyObject_VectorcallMethod(m, hY, b+68, int32(-2147483647), dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto aA
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if d != 0 {
		goto bI
	}
	aw = 39
g:
	I = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = 0
	if I != 0 {
		goto bJ
	}
	dV = 0
	y = dV
	g = dV
G:
	dY = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[163])))
	bY = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[164])))
	il = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ik, bY, il)
	a = m.M
	if aF == 0 {
		goto bK
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dZ {
		D = aF
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dZ + 1
	D = aF
aB:
	ip = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[165])))
	iq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if d3 == 0 {
		goto bL
	}
	ir = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, D, d2)
	a = m.M
	j = ir
bM:
	if j == 0 {
		fX = D
		goto av
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d4 {
		goto aC
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d5
	if d5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	if g == j {
		bp = 1
		goto q
	}
	it = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+84))
	if -1 < iu {
		goto H
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iv&64 == 0 {
		goto H
	}
	iw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(iw)+84))
	if -1 < d6 {
		goto aD
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if ix&64 == 0 {
		goto aD
	}
	d7 = 1
	if g == j {
		aG = d7
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bZ == 0 {
		goto bN
	}
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if d9 < 1 {
		aG = d8
		goto h
	}
	b0 = bZ + 16
	ea = d9
bO:
	iy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if iy == j {
		goto bP
	}
	eb = ea + -1
	if eb == 0 {
		aG = d8
		goto h
	}
	b0 = b0 + 4
	ea = eb
	goto bO
bF:
	dv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dv + 1
bQ:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dw {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dw + 1
bR:
	hW = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	s = hW
	ah = ag
	p = bV
	goto bG
b:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+92))
	b9 = iJ
bS:
	ai = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ai == 0 {
		goto bT
	}
	iK = m.G5
	if ai != iK {
		goto bU
	}
bT:
	eE = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if eE != 0 {
		b9 = eE
		goto bS
	}
	ca = 0
	aj = ca
	q = ca
	t = ca
bV:
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eH {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eH + 1
bW:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	e = m.Env.PyObject_VectorcallMethod(m, iN, b+60, int32(-2147483647), eI)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	if e != 0 {
		goto bX
	}
	ay = 45
i:
	J = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = 0
	if J != 0 {
		goto bY
	}
	e5 = 0
	i = e5
	A = e5
I:
	e8 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[163])))
	ce = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[164])))
	i9 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, i8, ce, i9)
	a = m.M
	if aL == 0 {
		goto bZ
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e9 {
		F = aL
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e9 + 1
	F = aL
aF:
	jd = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[165])))
	je = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fd == 0 {
		goto b0
	}
	jf = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, F, fc)
	a = m.M
	k = jf
b1:
	if k == 0 {
		fP = F
		goto ay
	}
	fe = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fe {
		goto aG
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ff
	if ff != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	if i == k {
		bx = 1
		goto r
	}
	jh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+84))
	if -1 < ji {
		goto J
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jj&64 == 0 {
		goto J
	}
	jk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jk)+84))
	if -1 < fg {
		goto aH
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if jl&64 == 0 {
		goto aH
	}
	fh = 1
	if i == k {
		aM = fh
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cf == 0 {
		goto b2
	}
	fi = 0
	fj = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if fj < 1 {
		aM = fi
		goto j
	}
	cg = cf + 16
	fk = fj
b3:
	jm = *(*int32)(unsafe.Add(a, uint32(cg)))
	if jm == k {
		goto b4
	}
	fl = fk + -1
	if fl == 0 {
		aM = fi
		goto j
	}
	cg = cg + 4
	fk = fl
	goto b3
aI:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = eD
	goto b
bI:
	hZ = m.G31
	if d == hZ {
		goto aJ
	}
	h0 = m.G30
	if d == h0 {
		goto aJ
	}
	h1 = m.G5
	if d != h1 {
		goto b5
	}
aJ:
	h2 = m.G31
	dC = base.B2i32(d == h2)
b6:
	if dC == 0 {
		aC = f
		goto b7
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h3 = m.G17
	if bW != h3 {
		goto b8
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		x = d
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dD + 1
	x = d
aK:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	dE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	ii = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dG = 25
	dH = 31
	dI = 2
	dJ = 7
	dK = Fn12654(m, b+68, 3, ii+ij+8, dF<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dF)>>(uint(dI)%32))&dJ|(dE<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dE)>>(uint(dI)%32))&dJ))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if dK == 0 {
		goto b9
	}
	if 1073741823 < bn {
		goto aL
	}
	dL = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto aM
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aM:
	aC = dK
b7:
	if p == 0 {
		goto K
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if ah == 0 {
		goto L
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dQ {
		goto L
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if dR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	if s == 0 {
		h = aC
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		h = aC
		goto b
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT == 0 {
		eD = aC
		goto aI
	}
	h = aC
	goto b
b5:
	dB = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= dB {
		dC = dB
		goto b6
	}
	aw = 40
	goto g
b9:
	bX = 41
	if 1073741823 < bn {
		aw = bX
		goto g
	}
	dU = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dU
	if dU != 0 {
		aw = bX
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aw = bX
	goto g
b8:
	h4 = m.G36
	if bW != h4 {
		goto ca
	}
	h5 = m.G36
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+44))
	h7 = m.T0[h6].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bm = h7
aN:
	if bm != 0 {
		x = bm
		goto aK
	}
	aw = 41
	goto g
ca:
	h8 = m.G35
	if bW == h8 {
		h9 = m.G35
		ia = *(*int32)(unsafe.Add(a, uint32(h9)+44))
		ib = m.T0[ia].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bm = ib
		goto aN
	}
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[152])))
	ie = m.Env.PyObject_Format(m, d, id)
	a = m.M
	bm = ie
	goto aN
bJ:
	aD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dW + 1
cb:
	aE = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aE == 0 {
		y = 0
		g = aD
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dX {
		y = aE
		g = aD
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dX + 1
	y = aE
	g = aD
	goto G
bK:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto cc
	}
	im = m.G11
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, d0, in)
	a = m.M
	if io == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d1 = Fn12611(m, bY)
	a = m.M
	if d1 == 0 {
		goto aw
	}
	D = d1
	goto aB
bL:
	is = m.Env.PyObject_GetAttr(m, D, d2)
	a = m.M
	j = is
	goto bM
q:
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < el {
		goto aO
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = em
	if em != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	if I == 0 {
		goto aP
	}
	iH = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if iH == y {
		goto aP
	}
	iI = m.Env.PyException_SetTraceback(m, I, y)
	a = m.M
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = I
	if bq == 0 {
		goto M
	}
	en = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < en {
		goto M
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eo
	if eo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
M:
	if g == 0 {
		goto N
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto N
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if y == 0 {
		goto O
	}
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < er {
		goto O
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = es
	if es != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if bp != 0 {
		goto cd
	}
	br = 0
	aO = br
	aP = br
	aQ = br
	aR = aw
	aS = br
	goto au
H:
	iG = m.Env.PyErr_GivenExceptionMatches(m, g, j)
	a = m.M
	bp = iG
	goto q
aD:
	if d6&67108864 == 0 {
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= b2 {
		goto ce
	}
	b8 = 0
aQ:
	bp = b8
	goto q
aR:
	bp = ed
	goto q
h:
	ed = aG
	goto aR
bN:
	b1 = g
cf:
	if b1 == 0 {
		goto cg
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if ec != j {
		b1 = ec
		goto cf
	}
	aG = d7
	goto h
bP:
	ed = 1
	goto aR
cg:
	iz = m.G14
	aG = base.B2i32(j == iz)
	goto h
ce:
	b3 = j + 16
	ee = b2
ch:
	iA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if g == iA {
		goto ci
	}
	ef = ee + -1
	if ef != 0 {
		b3 = b3 + 4
		ee = ef
		goto ch
	}
	b4 = 0
cj:
	ax = *(*int32)(unsafe.Add(a, uint32(j+16+b4<<2)))
	iB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+84))
	if -1 < iC {
		goto k
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if iD&64 == 0 {
		goto k
	}
	bo = 1
	if g == ax {
		aH = bo
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if b5 == 0 {
		goto ck
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if eg < 1 {
		goto k
	}
	b6 = b5 + 16
	eh = eg
cl:
	iE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if iE == ax {
		aH = bo
		goto l
	}
	ei = eh + -1
	if ei == 0 {
		goto k
	}
	b6 = b6 + 4
	eh = ei
	goto cl
ci:
	b8 = 1
	goto aQ
l:
	b8 = aH
	goto aQ
cm:
	aH = 0
	goto l
k:
	ek = b4 + 1
	if ek != b2 {
		b4 = ek
		goto cj
	}
	goto cm
ck:
	b7 = g
cn:
	if b7 == 0 {
		goto co
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if ej != ax {
		b7 = ej
		goto cn
	}
	aH = bo
	goto l
co:
	iF = m.G14
	if ax == iF {
		aH = bo
		goto l
	}
	goto k
cd:
	bs = *(*int32)(unsafe.Add(a, uint32(C)+88))
	et = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = et
	if bs == et {
		goto P
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eu {
		goto P
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ev
	if ev != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
P:
	ew = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bt = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ah
	if bt == 0 {
		goto Q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ex {
		goto Q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ey
	if ey != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Q:
	if p == 0 {
		goto R
	}
	ez = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	if s == 0 {
		h = f
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		h = f
		goto b
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		h = f
		goto b
	}
	eD = f
	goto aI
bU:
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eF {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eF + 1
cp:
	cb = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eG {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eG + 1
cq:
	iL = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	q = cb
	t = iL
	goto bV
aS:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	B = fN
	G = d
	H = e
	goto a
bX:
	iO = m.G31
	if e == iO {
		goto aT
	}
	iP = m.G30
	if e == iP {
		goto aT
	}
	iQ = m.G5
	if e != iQ {
		goto cr
	}
aT:
	iR = m.G31
	eM = base.B2i32(e == iR)
cs:
	if eM == 0 {
		aI = h
		goto ct
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iS = m.G17
	if cc != iS {
		goto cu
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eN {
		z = e
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eN + 1
	z = e
aU:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	eO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	i6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eQ = 25
	eR = 31
	eS = 2
	eT = 7
	eU = Fn12654(m, b+68, 3, i6+i7+8, eP<<(uint(eQ)%32)>>(uint(eR)%32)+int32(uint32(eP)>>(uint(eS)%32))&eT|(eO<<(uint(eQ)%32)>>(uint(eR)%32)+int32(uint32(eO)>>(uint(eS)%32))&eT))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if eU == 0 {
		goto cv
	}
	if 1073741823 < bv {
		goto aV
	}
	eV = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eW {
		goto aW
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eX
	if eX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	aI = eU
ct:
	if q == 0 {
		goto S
	}
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eY {
		goto S
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ
	if eZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if aj == 0 {
		goto T
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e0 {
		goto T
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e1
	if e1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	if t == 0 {
		B = aI
		G = d
		H = e
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e2 {
		B = aI
		G = d
		H = e
		goto a
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e3
	if e3 == 0 {
		fN = aI
		goto aS
	}
	B = aI
	G = d
	H = e
	goto a
cr:
	eL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= eL {
		eM = eL
		goto cs
	}
	ay = 46
	goto i
cv:
	cd = 47
	if 1073741823 < bv {
		ay = cd
		goto i
	}
	e4 = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e4
	if e4 != 0 {
		ay = cd
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ay = cd
	goto i
cu:
	iT = m.G36
	if cc != iT {
		goto cw
	}
	iU = m.G36
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+44))
	iW = m.T0[iV].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bu = iW
aX:
	if bu != 0 {
		z = bu
		goto aU
	}
	ay = 47
	goto i
cw:
	iX = m.G35
	if cc == iX {
		iY = m.G35
		iZ = *(*int32)(unsafe.Add(a, uint32(iY)+44))
		i0 = m.T0[iZ].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bu = i0
		goto aX
	}
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[152])))
	i3 = m.Env.PyObject_Format(m, e, i2)
	a = m.M
	bu = i3
	goto aX
bY:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e6 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e6 + 1
cx:
	aK = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aK == 0 {
		i = aJ
		A = 0
		goto I
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e7 {
		i = aJ
		A = aK
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = e7 + 1
	i = aJ
	A = aK
	goto I
bZ:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto cy
	}
	ja = m.G11
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_GivenExceptionMatches(m, fa, jb)
	a = m.M
	if jc == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	fb = Fn12611(m, ce)
	a = m.M
	if fb == 0 {
		goto az
	}
	F = fb
	goto aF
b0:
	jg = m.Env.PyObject_GetAttr(m, F, fc)
	a = m.M
	k = jg
	goto b1
r:
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fv {
		goto aY
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fw
	if fw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aY:
	if J == 0 {
		goto aZ
	}
	jv = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if jv == A {
		goto aZ
	}
	jw = m.Env.PyException_SetTraceback(m, J, A)
	a = m.M
aZ:
	by = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = J
	if by == 0 {
		goto U
	}
	fx = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fx {
		goto U
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fy
	if fy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
U:
	if i == 0 {
		goto V
	}
	fz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fz {
		goto V
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fA
	if fA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	if A == 0 {
		goto W
	}
	fB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fB {
		goto W
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fC
	if fC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	if bx != 0 {
		goto cz
	}
	bz = 0
	cp = bz
	cq = bz
	cr = bz
	cs = ay
	ct = bz
	goto ax
J:
	ju = m.Env.PyErr_GivenExceptionMatches(m, i, k)
	a = m.M
	bx = ju
	goto r
aH:
	if fg&67108864 == 0 {
		goto J
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= ci {
		goto cA
	}
	co = 0
a0:
	bx = co
	goto r
a1:
	bx = fn
	goto r
j:
	fn = aM
	goto a1
b2:
	ch = i
cB:
	if ch == 0 {
		goto cC
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ch)+128))
	if fm != k {
		ch = fm
		goto cB
	}
	aM = fh
	goto j
b4:
	fn = 1
	goto a1
cC:
	jn = m.G14
	aM = base.B2i32(k == jn)
	goto j
cA:
	cj = k + 16
	fo = ci
cD:
	jo = *(*int32)(unsafe.Add(a, uint32(cj)))
	if i == jo {
		goto cE
	}
	fp = fo + -1
	if fp != 0 {
		cj = cj + 4
		fo = fp
		goto cD
	}
	ck = 0
cF:
	az = *(*int32)(unsafe.Add(a, uint32(k+16+ck<<2)))
	jp = *(*int32)(unsafe.Add(a, uint32(az)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+84))
	if -1 < jq {
		goto m
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if jr&64 == 0 {
		goto m
	}
	bw = 1
	if i == az {
		aN = bw
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cl == 0 {
		goto cG
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if fq < 1 {
		goto m
	}
	cm = cl + 16
	fr = fq
cH:
	js = *(*int32)(unsafe.Add(a, uint32(cm)))
	if js == az {
		aN = bw
		goto n
	}
	fs = fr + -1
	if fs == 0 {
		goto m
	}
	cm = cm + 4
	fr = fs
	goto cH
cE:
	co = 1
	goto a0
n:
	co = aN
	goto a0
cI:
	aN = 0
	goto n
m:
	fu = ck + 1
	if fu != ci {
		ck = fu
		goto cF
	}
	goto cI
cG:
	cn = i
cJ:
	if cn == 0 {
		goto cK
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	if ft != az {
		cn = ft
		goto cJ
	}
	aN = bw
	goto n
cK:
	jt = m.G14
	if az == jt {
		aN = bw
		goto n
	}
	goto m
cz:
	bA = *(*int32)(unsafe.Add(a, uint32(E)+88))
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = fD
	if bA == fD {
		goto X
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
X:
	fG = *(*int32)(unsafe.Add(a, uint32(E)+92))
	bB = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = aj
	if bB == 0 {
		goto Y
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fH {
		goto Y
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fI
	if fI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
Y:
	if q == 0 {
		goto Z
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fJ {
		goto Z
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fK
	if fK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	if t == 0 {
		B = h
		G = d
		H = e
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fL {
		B = h
		G = d
		H = e
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	if fM != 0 {
		B = h
		G = d
		H = e
		goto a
	}
	fN = h
	goto aS
bB:
	ar = 51
	as = B
	at = G
	au = H
	goto d
}
func Fn13405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eW, b, bo, eX, au, bp, aV, bq, aW, br, aX, eY, eZ, aY, bs, aZ int32
	var bt, av, e0, e1, e2, a0, e3, e4, bu, a1, a2, bv, e5, bw, bx, a3 int32
	var P, Q, e6, e7, e8, e9, by, v, fa, a4, x, bz, fb, bA, bB, E int32
	var fc, bC, bD, fd, fe, bE, c, bF, ff, bG, bH, F, bI, bJ, bK, aw int32
	var fg, G, bL, fh, ax, ay, bM, bN, bO, bP, R, ad, bQ, bR, bS, d int32
	var bT, bU, bV, bW, bX, bY, bZ, az, fi, a5, H, fj, b0, a6, b1, a7 int32
	var b2, fk, I, h, i, b3, b4, fl, fm, b5, y, b6, b7, a8, fn, b8 int32
	var b9, J, fo, ca, cb, fp, fq, cc, fr, fs, a9, ba, cd, ce, aA, aB int32
	var cf, e, ft, cg, ch, K, ci, cj, ck, aC, fu, L, cl, fv, aD, bb int32
	var cm, cn, co, cp, ae, cq, S, cr, cs, g, ct, cu, cv, cw, cx, cy int32
	var cz, aE, fw, bc, N, fx, cA, bd, cB, be, cC, fy, O, j, k, cD int32
	var cE, af, fz, fA, l, cF, cG, cH, cI, ag, cJ, cK, bf, fB, ah, cL int32
	var ai, cM, cN, fC, fD, cO, cP, cQ, cR, cS, cT, cU, cV, fE, cW, fF int32
	var cX, fG, bg, bh, cY, cZ, fH, fI, c0, fJ, fK, fL, fM, T, c1, c2 int32
	var c3, c4, fN, fO, bi, c5, c6, aj, fP, fQ, fR, fS, fT, f, z, c7 int32
	var U, V, W, X, fU, c8, fV, fW, fX, c9, fY, fZ, f0, f1, t, da int32
	var db, dc, dd, f2, f3, f4, f5, f6, bj, de, df, f7, bk, dg, aF, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, aG, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, A, B, aH, dF, dG, n, o, aI int32
	var dH, dI, aJ, dJ, dK, dL, Y, Z, aa, ab, f8, dM, f9, ga, gb, dN int32
	var gc, gd, ge, gf, u, dO, dP, dQ, dR, gg, gh, gi, gj, gk, bl, dS int32
	var dT, gl, bm, dU, aK, dV, dW, dX, dY, aL, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, aM, ea, eb, ec, ed, ee, ef, eg, C, eh, ei int32
	var ej, ek, el, em, gm, en, gn, eo, gp, gq, gr, ep, gs, gt, gu, gv int32
	var ac, eq, er, es, et, eu, ev, ew, w, D, ex, gw, gx, gy, ey, ez int32
	var bn, p, q, r, s, aN, eA, eB, ak, al, am, an, aO, eC, eD, aP int32
	var eE, eF, eG, ao, ap, aq, ar, eH, eI, eJ, eK, eL, eM, aQ, eN, eO int32
	var aR, eP, eQ, as, aS, gz, gA, gB, aT, eR, eS, aU, eT, eU, eV, at int32
	var gC int64
	_, _, _, _ = e2, fT, gy, gB
	eW = m.G0
	b = eW - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bo = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX
	gC = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gC
	if l3 == 0 {
		goto Y
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto h
	}
	if au == 0 {
		goto Y
	}
	bp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto Z
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 46185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 30796
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, av+124823, b+32)
	a = m.M
i:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aU == 0 {
		goto o
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eT {
		goto o
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eU
	if eU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
o:
	eV = m.G1
	Fn13344(m, eV+46048, 66, eV+1379)
	a = m.M
	at = 0
j:
	m.G0 = b + 128
	return at
h:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aT == 0 {
		goto i
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eR {
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eS
	if eS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS + 46185
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS + 30796
	gz = m.G10
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aS+124823, b+64)
	a = m.M
	goto h
aN:
	as = P + 2
	goto e
aO:
	as = P + 3
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	x = m.Env.PyMemoryView_FromObject(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	if x != 0 {
		goto aP
	}
	bz = 0
	ak = 67
	al = bz
	am = a4
	an = bz
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO == 0 {
		goto p
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eC {
		goto p
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eD
	if eD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aP == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eE {
		goto q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eF
	if eF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	eG = m.G1
	Fn13344(m, eG+46048, ak, eG+1379)
	a = m.M
	ao = 0
	ap = al
	aq = am
	ar = an
aQ:
	if aq == 0 {
		goto r
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eH {
		goto r
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eI
	if eI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	if ar == 0 {
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		goto s
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK
	if eK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if ap == 0 {
		goto t
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eL {
		goto t
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eM
	if eM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ == 0 {
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		goto u
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eO
	if eO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
u:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aR == 0 {
		at = ao
		goto j
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eP {
		at = ao
		goto j
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eQ
	if eQ != 0 {
		at = ao
		goto j
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	at = ao
	goto j
aa:
	bu = (2 - l2) & 3
	if bu == 0 {
		a3 = l2
		goto aR
	}
	a1 = l2
	a2 = b + 96 + l2<<2
	bv = bu
aS:
	e5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if e5 == 0 {
		as = a1
		goto e
	}
	bw = a1 + 1
	bx = bv + -1
	if bx != 0 {
		a1 = bw
		a2 = a2 + 4
		bv = bx
		goto aS
	}
	a3 = bw
aR:
	if uint32(l2+1) < 3 {
		goto k
	}
	P = a3
	Q = b + 96 + a3<<2
aT:
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if e6 == 0 {
		as = P
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if e7 != 0 {
		goto aU
	}
	as = P + 1
	goto e
aK:
	a0 = 0
	e3 = m.G1
	e4 = Fn13391(m, l3, bp, b+104, a0, b+96, l2, au, e3+46185, a0)
	a = m.M
	if e4 < a0 {
		goto h
	}
	goto aa
Y:
	if l2 != 2 {
		goto aM
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bs {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bs + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	goto k
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < br {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = br + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = 0
	eY = m.G1
	eZ = Fn13391(m, l3, bp, b+104, aX, b+96, l2, au, eY+46185, aX)
	a = m.M
	if eZ < aX {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto aa
aL:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bq + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	goto Z
aU:
	e8 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if e8 == 0 {
		goto aN
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if e9 == 0 {
		goto aO
	}
	by = P + 4
	if by != 2 {
		P = by
		Q = Q + 16
		goto aT
	}
	goto k
aP:
	fb = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[171])))
	E = m.Env.X_PyType_Lookup(m, bA, bB)
	a = m.M
	if E == 0 {
		goto aZ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(fc)+136))
	if bC != 0 {
		goto a0
	}
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		c = E
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD + 1
	c = E
ab:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	ff = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[172])))
	F = m.Env.X_PyType_Lookup(m, bG, bH)
	a = m.M
	if F == bF {
		goto a1
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+136))
	if bJ != 0 {
		goto a2
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bK + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	G = F
	bL = bI
a4:
	fh = m.G43
	if bL == fh {
		goto a5
	}
	R = 0
	ad = G
	bQ = b + 108
	bR = -2147483648
a6:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	d = Fn13347(m, ad, bQ, bR)
	a = m.M
	if R == bS {
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	if bU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto ac
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	if d == bX {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto ad
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(az)+92))
	a5 = fi
a7:
	H = *(*int32)(unsafe.Add(a, uint32(a5)))
	if H == 0 {
		goto a8
	}
	fj = m.G5
	if H != fj {
		goto a9
	}
a8:
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if b0 != 0 {
		a5 = b0
		goto a7
	}
	a6 = 0
	I = a6
	h = a6
	i = a6
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b3 + 1
bb:
	b4 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	b5 = 0
	y = m.Env.PyObject_VectorcallMethod(m, fm, b+104, int32(-2147483646), b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ae
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	if y == a8 {
		n = a8
		o = b5
		goto m
	}
	fn = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[171])))
	J = m.Env.X_PyType_Lookup(m, b8, b9)
	a = m.M
	if J == 0 {
		goto bc
	}
	fo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fo)+136))
	if ca != 0 {
		goto bd
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		e = J
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cb + 1
	e = J
af:
	ft = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[172])))
	K = m.Env.X_PyType_Lookup(m, cg, ch)
	a = m.M
	if K == 0 {
		goto be
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+136))
	if cj != 0 {
		goto bf
	}
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ck + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	L = K
	cl = ci
bh:
	fv = m.G43
	if cl == fv {
		goto bi
	}
	ae = L
	cq = b + 108
	S = 0
	cr = -2147483648
bj:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	g = Fn13347(m, ae, cq, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if S == cs {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cx
	if g == cx {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto ah
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cz
	if cz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	bc = fw
bk:
	N = *(*int32)(unsafe.Add(a, uint32(bc)))
	if N == 0 {
		goto bl
	}
	fx = m.G5
	if N != fx {
		goto bm
	}
bl:
	cA = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if cA != 0 {
		bc = cA
		goto bk
	}
	bd = 0
	O = bd
	j = bd
	k = bd
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cD + 1
bo:
	cE = m.Env.PyObject_Size(m, g)
	a = m.M
	if cE == -1 {
		goto ai
	}
	af = m.Env.PyLong_FromSsize_t(m, cE)
	a = m.M
	if af == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	l = m.Env.PyObject_VectorcallMethod(m, fA, b+104, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if l != 0 {
		goto bp
	}
	f = 0
	z = 68
a:
	c7 = m.G1
	Fn13344(m, c7+46048, z, c7+1379)
	a = m.M
	Fn13406(m, aE, b+120, b+124, b+116)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	X = m.Env.PyTuple_FromArray(m, b+104, int32(3))
	a = m.M
	if X == 0 {
		goto z
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fU)+64))
	if c8 != 0 {
		goto bq
	}
	fV = m.Env.PyObject_Call(m, e, X, int32(0))
	a = m.M
	t = fV
al:
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	if t == 0 {
		goto z
	}
	f2 = m.G31
	if t == f2 {
		goto ao
	}
	f3 = m.G30
	if t == f3 {
		goto ao
	}
	f4 = m.G5
	if t != f4 {
		goto br
	}
ao:
	f5 = m.G31
	bj = base.B2i32(t == f5)
bs:
	de = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	if bj < 0 {
		goto z
	}
	if bj != 0 {
		goto bt
	}
	f7 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13407(m, f7, U, V, W)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
z:
	dg = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = O
	if aF == 0 {
		goto A
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dh {
		goto A
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = di
	if di != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
A:
	if k == 0 {
		goto B
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto B
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if j == 0 {
		A = f
		B = g
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		A = f
		B = g
		goto f
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		A = f
		B = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = f
	B = g
f:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == 0 {
		n = A
		o = B
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dF {
		n = A
		o = B
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dG
	if dG != 0 {
		n = A
		o = B
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	n = A
	o = B
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aI == 0 {
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dH {
		goto C
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dI
	if dI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aJ == 0 {
		goto D
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	dL = m.G1
	Fn13344(m, dL+46048, 67, dL+1379)
	a = m.M
	Fn13406(m, az, b+116, b+124, b+120)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = m.Env.PyTuple_FromArray(m, b+104, int32(3))
	a = m.M
	if ab == 0 {
		goto E
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(f8)+64))
	if dM != 0 {
		goto bu
	}
	f9 = m.Env.PyObject_Call(m, c, ab, int32(0))
	a = m.M
	u = f9
aq:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto ar
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dQ {
		goto as
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	if u == 0 {
		goto E
	}
	gg = m.G31
	if u == gg {
		goto at
	}
	gh = m.G30
	if u == gh {
		goto at
	}
	gi = m.G5
	if u != gi {
		goto bv
	}
at:
	gj = m.G31
	bl = base.B2i32(u == gj)
bw:
	dS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	if bl < 0 {
		goto E
	}
	if bl != 0 {
		goto bx
	}
	gl = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13407(m, gl, Y, Z, aa)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
E:
	dU = *(*int32)(unsafe.Add(a, uint32(az)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = I
	if aK == 0 {
		goto F
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dV {
		goto F
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dW
	if dW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	aL = 67
	if h == 0 {
		p = aL
		q = n
		r = d
		s = o
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dZ {
		p = aL
		q = n
		r = d
		s = o
		goto b
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d0
	if d0 != 0 {
		p = aL
		q = n
		r = d
		s = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = aL
	q = n
	r = d
	s = o
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == 0 {
		ak = p
		al = q
		am = r
		an = s
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eA {
		ak = p
		al = q
		am = r
		an = s
		goto l
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eB
	if eB != 0 {
		ak = p
		al = q
		am = r
		an = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ak = p
	al = q
	am = r
	an = s
	goto l
c:
	if w != 0 {
		goto by
	}
	ex = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ex + 94515
	gw = m.G27
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, ex+11197, b)
	a = m.M
	p = 70
	q = 0
	r = d
	s = D
	goto b
av:
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	w = eu
	D = ev
	goto c
d:
	if i == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if I == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < el {
		goto J
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = em
	if em != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	gm = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[176])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(gn)+64))
	if eo != 0 {
		goto bz
	}
	gp = m.Env.PyObject_Call(m, c, en, int32(0))
	a = m.M
	ac = gp
aw:
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto ax
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = er
	if er != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if ac != 0 {
		goto bA
	}
	p = 67
	q = C
	r = d
	s = g
	goto b
ay:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	C = dD
	goto d
az:
	fP = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fP
	fQ = m.G1
	fR = m.G10
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, fQ+11246, b+16)
	a = m.M
	f = l
	z = ag
	goto a
g:
	A = aj
	B = 0
	goto f
n:
	cf = 0
	p = aA
	q = aB
	r = cf
	s = cf
	goto b
aA:
	aA = 67
	aB = 0
	goto n
a0:
	bE = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, E, x, bA)
	a = m.M
	if bE != 0 {
		c = bE
		goto ab
	}
	goto aA
aZ:
	fd = m.G4
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	m.Env.PyErr_SetObject(m, fe, bB)
	a = m.M
	goto aA
w:
	a9 = 0
	ba = 67
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		aA = ba
		aB = a9
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		aA = ba
		aB = a9
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aA = ba
	aB = a9
	goto n
a1:
	fr = m.G4
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	m.Env.PyErr_SetObject(m, fs, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto w
a2:
	aw = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, F, x, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	if aw == 0 {
		goto w
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	G = aw
	bL = fg
	goto a4
a5:
	ax = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bM {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bM + 1
bB:
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto aB
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aB:
	R = ax
	ad = ay
	bQ = b + 104
	bR = 1
	goto a6
a9:
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b1 + 1
bD:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b2 + 1
bE:
	fk = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	I = H
	h = fk
	i = a7
	goto ba
bd:
	cc = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, J, y, b8)
	a = m.M
	if cc != 0 {
		e = cc
		goto af
	}
	aj = 0
	goto g
bc:
	fp = m.G4
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	m.Env.PyErr_SetObject(m, fq, b9)
	a = m.M
	aj = 0
	goto g
y:
	bi = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		aj = bi
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c6
	if c6 != 0 {
		aj = bi
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aj = bi
	goto g
be:
	fN = m.G4
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	m.Env.PyErr_SetObject(m, fO, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto y
bf:
	aC = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, K, y, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	if aC == 0 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	L = aC
	cl = fu
	goto bh
bi:
	aD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cm {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cm + 1
bF:
	cn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cn {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cn + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto aC
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aC:
	ae = aD
	cq = b + 104
	S = bb
	cr = 1
	goto bj
bm:
	cB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cB {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cB + 1
bH:
	be = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cC {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cC + 1
bI:
	fy = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	j = fy
	k = be
	goto bn
K:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c1 {
		goto aD
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	if c2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	if T == 0 {
		A = l
		B = g
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c3 {
		C = l
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c4
	if c4 != 0 {
		C = l
		goto d
	}
	dD = l
	dE = T
	goto ay
bJ:
	fH = m.G1
	fI = m.Env.Py_EnterRecursiveCall(m, fH+19531)
	a = m.M
	if fI != 0 {
		goto aE
	}
	c0 = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, e, cW, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c0 != 0 {
		T = c0
		goto K
	}
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ != 0 {
		goto aE
	}
	fK = m.G1
	fL = m.G12
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	m.Env.PyErr_SetString(m, fM, fK+56327)
	a = m.M
aE:
	T = 0
	goto K
ai:
	bg = 0
	bh = 68
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		f = bg
		z = bh
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		f = bg
		z = bh
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = bg
	z = bh
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ag = 69
	cJ = m.Env.PyObject_Size(m, l)
	a = m.M
	if cJ == -1 {
		f = l
		z = ag
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cK)+56))
	if bf == 0 {
		goto az
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if fB == 0 {
		goto az
	}
	ah = m.Env.PyLong_FromSsize_t(m, cJ)
	a = m.M
	if ah == 0 {
		f = l
		z = ag
		goto a
	}
	cL = m.G5
	ai = m.Env.PySlice_New(m, cL, ah, cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cM {
		goto aF
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN
	if cN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	if ai == 0 {
		f = l
		z = ag
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	fD = m.T0[fC].(func(*base.Module, int32, int32, int32) int32)(m, g, ai, l)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto aG
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aG:
	if fD < 0 {
		f = l
		z = ag
		goto a
	}
	if k == 0 {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		goto L
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if O == 0 {
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cS {
		goto M
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cT
	if cT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if j == 0 {
		goto N
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto N
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	fE = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[176])))
	fF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fF)+64))
	if cX != 0 {
		goto bJ
	}
	fG = m.Env.PyObject_Call(m, e, cW, int32(0))
	a = m.M
	T = fG
	goto K
bt:
	if U == 0 {
		goto O
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto O
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	if V == dp {
		goto P
	}
	dq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dq {
		goto P
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ds
	if W == ds {
		goto Q
	}
	dt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dt {
		goto Q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = du
	if du != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	dv = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = O
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	if aG == dw {
		goto R
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dy
	if dy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	if k == 0 {
		goto S
	}
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	if j == 0 {
		C = f
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dB {
		C = f
		goto d
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dC
	if dC != 0 {
		C = f
		goto d
	}
	dD = f
	dE = j
	goto ay
bq:
	fW = m.G1
	fX = m.Env.Py_EnterRecursiveCall(m, fW+19531)
	a = m.M
	if fX != 0 {
		goto aH
	}
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, e, X, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c9 != 0 {
		t = c9
		goto al
	}
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY != 0 {
		goto aH
	}
	fZ = m.G1
	f0 = m.G12
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetString(m, f1, fZ+56327)
	a = m.M
aH:
	t = 0
	goto al
br:
	f6 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bj = f6
	goto bs
bx:
	if Y == 0 {
		goto T
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d1 {
		goto T
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d2
	if d2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d3
	if Z == d3 {
		goto U
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d4 {
		goto U
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d5
	if d5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d6
	if aa == d6 {
		goto V
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d7 {
		goto V
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d8
	if d8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	d9 = *(*int32)(unsafe.Add(a, uint32(az)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = I
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	if aM == ea {
		goto W
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eb {
		goto W
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ec
	if ec != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	if i == 0 {
		goto X
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto X
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if h == 0 {
		w = n
		D = o
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		w = n
		D = o
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eg
	if eg == 0 {
		eu = n
		ev = o
		ew = h
		goto av
	}
	w = n
	D = o
	goto c
bu:
	ga = m.G1
	gb = m.Env.Py_EnterRecursiveCall(m, ga+19531)
	a = m.M
	if gb != 0 {
		goto aI
	}
	dN = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dN != 0 {
		u = dN
		goto aq
	}
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc != 0 {
		goto aI
	}
	gd = m.G1
	ge = m.G12
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	m.Env.PyErr_SetString(m, gf, gd+56327)
	a = m.M
aI:
	u = 0
	goto aq
bv:
	gk = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bl = gk
	goto bw
bz:
	gq = m.G1
	gr = m.Env.Py_EnterRecursiveCall(m, gq+19531)
	a = m.M
	if gr != 0 {
		goto aJ
	}
	ep = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, c, en, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ep != 0 {
		ac = ep
		goto aw
	}
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs != 0 {
		goto aJ
	}
	gt = m.G1
	gu = m.G12
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	m.Env.PyErr_SetString(m, gv, gt+56327)
	a = m.M
aJ:
	ac = 0
	goto aw
bA:
	es = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < es {
		w = C
		D = g
		goto c
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = et
	if et != 0 {
		w = C
		D = g
		goto c
	}
	eu = C
	ev = g
	ew = ac
	goto av
by:
	ey = 70
	ez = m.Env.PyObject_Size(m, w)
	a = m.M
	if ez == -1 {
		p = ey
		q = w
		r = d
		s = D
		goto b
	}
	bn = m.Env.PyLong_FromSsize_t(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	if bn == 0 {
		p = ey
		q = w
		r = d
		s = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ao = bn
	ap = w
	aq = d
	ar = D
	goto aQ
}
