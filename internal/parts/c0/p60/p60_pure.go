//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p59"
	"unsafe"
)

func Fn228(m *base.Module) {
	var a int32
	a = m.G1
	base.MemoryFill(m, 768000+a, int32(0), int32(87172))
	return
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 90447
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 24710
	fL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aM
	}
	b8 = ae + 5792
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
	fO = m.Env.PyErr_Format(m, fN, ae+98279, b)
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
	Fn393(m, fB+90428, 1473, fB+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd + 90447
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd + 24710
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, bd+98279, b+80)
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
	d = Fn404(m, ag, ck, cl)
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
	fE = Fn529(m, l3, l1+l2<<2, b+128, bm, b+112, l2, bi, fD+90447, bm)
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
	b8 = ae + 6863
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
	Fn393(m, fc+90428, o, fc+1936)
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
	cf = Fn415(m, br)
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
	cF = Fn404(m, ai, cC, cD)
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
	cx = Fn415(m, bu)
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
	e = Fn647(m, F, L)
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
	at = Fn387(m, hj)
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
	ao = Fn387(m, g7)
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
	g2 = Fn558(m)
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
	d4 = 24710
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3 + d4
	g3 = m.G25
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, d3+49421, b+64)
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
	gT = m.Env.PyErr_Format(m, gS, gQ+98363, b+32)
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
	dC = 24710
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB + dC
	gU = m.G25
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, dB+49421, b+48)
	a = m.M
	bE = dA
	bF = bA
	goto z
b2:
	dC = 98896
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
	gZ = Fn561(m, gY)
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
	d4 = 98896
	goto bW
bK:
	if 1073741823 < aX {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
b6:
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[13])))
	ap = Fn387(m, hb)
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
	ar = Fn387(m, hf)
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
	T = Fn387(m, hn)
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
	au = Fn541(m, T, e)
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
	av = Fn387(m, hp)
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
func Fn901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, gX, b, cD, bP, bQ, cE, bR, cF, bS, cG, bT, gY, gZ, cH, g0 int32
	var bj, cI, bk, g1, bU, g2, bl, cJ, bV, bW, cK, bX, cL, g3, bm, cM int32
	var aq, g4, cN, cO, g5, g6, g7, f, q, bY, cP, cQ, g8, bZ, g9, ar int32
	var cR, cS, ha, hb, hc, cT, k, cU, cV, aa, as, b0, ab, cW, cX, hd int32
	var he, b1, b2, cY, cZ, c0, c1, ac, at, c2, c3, d, c4, c5, b3, c6 int32
	var c7, b4, c8, c9, hf, hg, da, db, H, dc, dd, de, df, I, dg, hh int32
	var hi, dh, b5, di, dj, dk, hj, hk, hl, hm, hn, ho, hp, hq, au, dl int32
	var J, l, dm, dn, do, dp, hr, hs, dq, bn, bo, dr, ad, ds, dt, ht int32
	var b6, bp, du, E, dv, bq, b7, dw, dx, hu, hv, dy, hw, hx, c, dz int32
	var dA, hy, b8, hz, av, dB, dC, hA, hB, hC, dD, v, hD, hE, b9, ca int32
	var dE, dF, dG, dH, ae, aw, dI, dJ, hF, dK, dL, dM, dN, cb, af, g int32
	var cc, dO, hG, hH, dP, cd, hI, dQ, dR, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, dS, h, dT, dU, dV, hR, r, dW, dX, hS, hT, ce, hU, hV, dY int32
	var hW, dZ, hX, hY, hZ, h0, K, d0, d1, cf, i, cg, h1, ch, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ci, br, ag, F, ea, h2, h3, eb, h4, h5 int32
	var L, ec, ed, ee, ef, h6, cj, h7, ax, eg, eh, h8, h9, ia, ei, s int32
	var ej, ah, ek, el, ai, em, en, ay, eo, ck, cl, cm, ib, ic, cn, co int32
	var ep, eq, er, es, az, aj, et, eu, id, ev, ew, ex, ey, ez, eA, eB int32
	var eC, cp, eD, eE, cq, t, N, eF, ie, ig, ih, eG, eH, cr, eI, ii int32
	var ij, aA, cs, ik, eJ, il, O, eK, eL, n, im, ct, eM, eN, eO, e int32
	var cu, aB, cv, o, cw, ak, cx, eP, eQ, eR, in, io, al, cy, eS, eT int32
	var eU, ip, iq, ir, is, it, iu, iv, iw, eV, eW, ix, am, P, w, eX int32
	var eY, eZ, e0, e1, e2, e3, iy, cz, iz, aC, e4, e5, iA, iB, iC, e6 int32
	var p, e7, an, e8, aD, e9, fa, iD, iE, cA, cB, fb, fc, fd, fe, ao int32
	var ff, aE, fg, bs, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, bt, aF, bu, fu, iF, iG, iH, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, Q, R, S, T, U int32
	var V, W, X, Y, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, f9, ga, aR, aS, aT, aU, aV, aW, aX, aY, gb, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, gc, gd, bv, bw, bx, by int32
	var bz, Z, bA, bB, bC, bD, ge, gf, cC, gg, gh, bE, gi, gj, gk, gl int32
	var bF, gm, ap, j, x, u, y, z, A, B, C, D, bG, gn, gp, gq int32
	var gr, gs, ba, bb, G, bc, bd, be, bf, bg, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, gC, gD, gE, bH, gF, gG, bI, gH, gI, bJ, gJ, gK, gL int32
	var bK, iI, iJ, iK, bL, gM, gN, bM, gO, gP, bN, gQ, gR, gS, bh, bi int32
	var iL, iM, iN, iO, gT, gU, iP, iQ, iR, gV, gW int64
	var iS, iT, iU float64
	_, _, _ = g4, g7, iK
	bO = 0
	gX = m.G0
	b = gX - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cD = m.G1
	iL = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iM
	if l3 == bO {
		goto J
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bP < 0 {
		goto k
	}
	if bP == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 36521
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 24710
	g4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aT
	}
	cN = aq + 5792
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	if l2 < 2 {
		goto aV
	}
	cO = 3
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO
	g5 = m.G10
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, aq+98279, b)
	a = m.M
f:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bM == 0 {
		goto l
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gO {
		goto l
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gP
	if gP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
l:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bN == 0 {
		goto m
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gQ {
		goto m
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gR
	if gR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
m:
	gS = m.G1
	Fn393(m, gS+36510, 5970, gS+1936)
	a = m.M
	bh = 0
	bi = b
g:
	m.G0 = bi + 112
	return bh
k:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bL == 0 {
		goto f
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gM {
		goto f
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gN
	if gN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK + 36521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK + 24710
	iI = m.G10
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, bK+98279, b+32)
	a = m.M
	goto k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cP
	cQ = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[2])))
	bZ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[23])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bZ, g9)
	a = m.M
	if ar == cP {
		goto aX
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cR {
		k = ar
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cR + 1
	k = ar
O:
	cU = 5991
	cV = 0
	aa = m.Env.PyNumber_Lshift(m, bY, f)
	a = m.M
	if aa != 0 {
		goto aY
	}
	as = 0
	aR = as
	aS = k
	aT = cU
	aU = cV
	aV = as
	aW = as
	aX = as
	aY = as
h:
	gb = 0
	aZ = gb
	a0 = aR
	a1 = b
	a2 = aS
	a3 = aT
	a4 = aU
	a5 = gb
	a6 = aV
	a7 = aW
	a8 = aX
	a9 = aY
P:
	gc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gc {
		bv = aZ
		bw = a0
		bx = a1
		by = a3
		bz = a4
		Z = a5
		bA = a6
		bB = a7
		bC = a8
		bD = a9
		goto n
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gd
	if gd != 0 {
		bv = aZ
		bw = a0
		bx = a1
		by = a3
		bz = a4
		Z = a5
		bA = a6
		bB = a7
		bC = a8
		bD = a9
		goto n
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	bv = aZ
	bw = a0
	bx = a1
	by = a3
	bz = a4
	Z = a5
	bA = a6
	bB = a7
	bC = a8
	bD = a9
n:
	if Z == 0 {
		goto o
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ge {
		goto o
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gf
	if gf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	j = bv
	x = bw
	u = bx
	y = bD
	z = by
	A = bz
	B = bB
	C = bC
	D = bA
a:
	bG = *(*int32)(unsafe.Add(a, uint32(u)+108))
	if bG == 0 {
		goto p
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gn {
		goto p
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gp
	if gp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	gq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gq {
		goto q
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gr
	if gr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	gs = m.G1
	Fn393(m, gs+36510, z, gs+1936)
	a = m.M
	ba = 0
	bb = x
	G = u
	bc = y
	bd = A
	be = B
	bf = C
	bg = D
aZ:
	if bd == 0 {
		goto r
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gt {
		goto r
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gu
	if gu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
r:
	if bg == 0 {
		goto s
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gv {
		goto s
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gw
	if gw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
s:
	if be == 0 {
		goto t
	}
	gx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gx {
		goto t
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gy
	if gy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
t:
	if bf == 0 {
		goto u
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gz {
		goto u
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gA
	if gA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
u:
	if bb == 0 {
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gB {
		goto v
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gC
	if gC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
v:
	if bc == 0 {
		goto w
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gD {
		goto w
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gE
	if gE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
w:
	bH = *(*int32)(unsafe.Add(a, uint32(G)+64))
	if bH == 0 {
		goto x
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gF {
		goto x
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gG
	if gG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
x:
	bI = *(*int32)(unsafe.Add(a, uint32(G)+68))
	if bI == 0 {
		goto y
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gH {
		goto y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gI
	if gI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if bJ == 0 {
		bh = ba
		bi = G
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gJ {
		bh = ba
		bi = G
		goto g
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gK
	if gK != 0 {
		bh = ba
		bi = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	bh = ba
	bi = G
	goto g
J:
	switch l2 + -2 {
	case 0:
		bV = bO
		goto Q
	case 1:
		goto a0
	default:
		goto aS
	}
K:
	bT = 0
	gY = m.G1
	gZ = Fn529(m, l3, l1+l2<<2, b+80, bT, b+64, l2, bP, gY+36521, bT)
	a = m.M
	if gZ < bT {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cH != 0 {
		bk = cH
		goto a1
	}
	g0 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[24])))
	cI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cI {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cI + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = bj
a1:
	if 1 < uint32(l2) {
		f = bk
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if g1 == 0 {
		gL = l2
		goto N
	}
	bU = l2 + 1
	if bU == 2 {
		f = bk
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b+64+bU<<2)))
	if g2 == 0 {
		gL = bU
		goto N
	}
	f = bk
	goto c
L:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cG {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cG + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	goto K
M:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cF + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	goto L
aR:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cE + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	goto M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cK {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cK + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cL {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cL + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	if bV != 0 {
		f = bV
		goto c
	}
	g3 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[24])))
	cM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cM {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cM + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	f = bm
	goto c
a0:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cJ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cJ + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	bV = bl
	goto Q
aT:
	cN = aq + 6863
	goto aU
aV:
	cO = 2
	goto aW
R:
	ap = 0
	j = gm
	x = ap
	u = b
	y = ap
	z = 5991
	A = ap
	B = ap
	C = ap
	D = ap
	goto a
S:
	gm = 0
	goto R
aX:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ba
	}
	ha = m.G11
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, cS, hb)
	a = m.M
	if hc == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cT = Fn415(m, bZ)
	a = m.M
	if cT == 0 {
		goto S
	}
	k = cT
	goto O
T:
	bF = 0
	j = gj
	x = bF
	u = b
	y = gk
	z = gl
	A = d
	B = bF
	C = bF
	D = bF
	goto a
U:
	gj = 0
	gk = df
	gl = 5994
	goto T
V:
	gj = gi
	gk = 0
	gl = 5994
	goto T
W:
	bE = 0
	j = gh
	x = bE
	u = b
	y = bE
	z = 5995
	A = d
	B = bE
	C = bE
	D = c
	goto a
X:
	gh = 0
	goto W
z:
	gg = 0
	j = cC
	x = gg
	u = b
	y = gg
	z = 5997
	A = d
	B = af
	C = g
	D = c
	goto a
aY:
	b0 = m.Env.PyNumber_FloorDivide(m, aa, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	if b0 == 0 {
		ab = 0
		aZ = ab
		a0 = ab
		a1 = b
		a2 = k
		a3 = cU
		a4 = cV
		a5 = aa
		a6 = ab
		a7 = ab
		a8 = ab
		a9 = ab
		goto P
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		goto Y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	if cX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	hd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	he = m.G43
	if hd == he {
		goto bb
	}
	ac = 0
	at = k
	c2 = b + 84
	c3 = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	d = Fn404(m, at, c2, c3)
	a = m.M
	if ac == 0 {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c4 {
		goto A
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c5
	if c5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c6 {
		goto Z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = c7
	if c7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
Z:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	c8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c8 {
		goto aa
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c9
	if c9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aa:
	if d == 0 {
		gm = b4
		goto R
	}
	hf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hg = m.G17
	if hf != hg {
		goto bd
	}
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		H = q
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = da + 1
	H = q
ab:
	dc = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if dc == -1 {
		dl = H
		goto ac
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	df = 0
	I = m.Env.PyLong_FromSsize_t(m, dc*-10)
	a = m.M
	if I == df {
		goto U
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hh = m.G36
	hi = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[25])))
	if dg != hh {
		goto be
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b5&1 == 0 {
		goto bf
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		J = f
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = di + 1
	J = f
ae:
	l = m.Env.PyNumber_FloorDivide(m, I, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	if l == 0 {
		bn = I
		bo = J
		goto af
	}
	dm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dm {
		goto ag
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dn
	if dn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	hr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hs = m.G36
	if hr != hs {
		goto bg
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l)))
	if dq <= 1073741823 {
		goto bh
	}
	E = l
B:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dv
	bq = m.Env.PyNumber_Negative(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	if bq != 0 {
		goto bi
	}
	b7 = 0
	d2 = b7
	d3 = E
	d4 = 5994
	d5 = dv
	d6 = b7
	d7 = b7
bj:
	aR = d2
	aS = d3
	aT = d4
	aU = d
	aV = d5
	aW = d6
	aX = d7
	aY = 0
	goto h
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cY {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cY + 1
bk:
	cZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cZ + 1
bl:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c0 {
		goto ai
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	if c1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	ac = b2
	at = b1
	c2 = b + 80
	c3 = 2
	goto bc
bd:
	db = m.Env.PyObject_Str(m, q)
	a = m.M
	if db == 0 {
		gi = b4
		goto V
	}
	H = db
	goto ab
aj:
	aR = t
	aS = f9
	aT = ga
	aU = d
	aV = c
	aW = N
	aX = g
	aY = 0
	goto h
i:
	if aJ == 0 {
		bv = aG
		bw = aH
		bx = aI
		by = aK
		bz = aL
		Z = aM
		bA = aN
		bB = aO
		bC = aP
		bD = aQ
		goto n
	}
	aZ = aG
	a0 = aH
	a1 = aI
	a2 = aJ
	a3 = aK
	a4 = aL
	a5 = aM
	a6 = aN
	a7 = aO
	a8 = aP
	a9 = aQ
	goto P
ak:
	aG = f0
	aH = f8
	aI = b
	aJ = f1
	aK = f6
	aL = d
	aM = f2
	aN = f7
	aO = f3
	aP = f5
	aQ = f4
	goto i
al:
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
	f0 = fQ
	f1 = fS
	f2 = fT
	f3 = fU
	f4 = fV
	f5 = fW
	f6 = fX
	f7 = fY
	f8 = fZ
	goto ak
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d8 {
		goto am
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d9
	if d9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	ci = m.T0[ch].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	if ci != 0 {
		goto bn
	}
	t = 0
	N = af
bo:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto bp
	}
	ie = m.G22
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = Fn445(m, eF, ig)
	a = m.M
	if ih == 0 {
		f9 = i
		ga = cg
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eG {
		goto an
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eH
	if eH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	eI = 6001
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[26])))
	aA = Fn398(m, d, ij, 1, cr)
	a = m.M
	if aA != 0 {
		goto bq
	}
	j = cr
	x = t
	u = b
	y = 0
	z = eI
	A = d
	B = N
	C = g
	D = c
	goto a
b:
	if r != 0 {
		goto br
	}
	cC = 0
	goto z
bs:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dQ != 0 {
		goto bt
	}
	dV = dU
bu:
	hR = m.Env.PyLong_FromLong(m, dV+-1)
	a = m.M
	r = hR
	goto b
bv:
	dS = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = dS
	h = 0
	dT = 5994
	if dS != 0 {
		aG = h
		aH = h
		aI = b
		aJ = bo
		aK = dT
		aL = d
		aM = h
		aN = h
		aO = h
		aP = h
		aQ = h
		goto i
	}
	fQ = h
	fR = bn
	fS = bo
	fT = h
	fU = h
	fV = h
	fW = h
	fX = dT
	fY = h
	fZ = h
	goto al
ao:
	if 1073741823 < b6 {
		E = bp
		goto B
	}
	du = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du != 0 {
		E = bp
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	E = bp
	goto B
bg:
	dt = m.Env.PyNumber_Long(m, l)
	a = m.M
	if dt == 0 {
		goto U
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = ht
	bp = dt
	goto ao
bh:
	ds = dq + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ds
	b6 = ds
	bp = l
	goto ao
af:
	dr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dr <= 1073741823 {
		goto bv
	}
	ad = 0
	aG = 0
	aH = ad
	aI = b
	aJ = bo
	aK = 5994
	aL = d
	aM = ad
	aN = ad
	aO = ad
	aP = ad
	aQ = ad
	goto i
ac:
	bn = dl
	bo = 0
	goto af
j:
	if au != 0 {
		J = au
		goto ae
	}
	dl = I
	goto ac
be:
	ho = m.G35
	if dg != ho {
		goto bw
	}
	iS = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hp = m.Env.PyFloat_FromDouble(m, base.F64_mul(iS, float64(3)))
	a = m.M
	au = hp
	goto j
bf:
	if b5&-8 != 8 {
		goto bx
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b5&2 != 0 {
		goto by
	}
	dk = dj
bz:
	hj = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(dk)*3)
	a = m.M
	au = hj
	goto j
bx:
	hk = m.G36
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+48))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+8))
	hn = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, dh, f)
	a = m.M
	au = hn
	goto j
by:
	dk = 0 - dj
	goto bz
bw:
	hq = m.Env.PyNumber_Multiply(m, dh, f)
	a = m.M
	au = hq
	goto j
bi:
	dw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dw {
		goto ap
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dx
	if dx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	hu = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	hv = m.G36
	if hu == hv {
		c = bq
		goto bA
	}
	dy = 0
	hw = Fn712(m, b+108)
	a = m.M
	if hw < dy {
		gi = dy
		goto V
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = hx
bA:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	dA = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[2])))
	b8 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[27])))
	hz = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hy, b8, hz)
	a = m.M
	if av == dz {
		goto bB
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		v = av
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dB + 1
	v = av
aq:
	hD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hE = m.G43
	if hD == hE {
		goto bC
	}
	ae = 0
	aw = v
	dI = b + 84
	dJ = -2147483646
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	hF = Fn404(m, aw, dI, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hF
	if ae == 0 {
		goto C
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dL
	if dL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	dM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dM {
		goto ar
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dN
	if dN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ar:
	cb = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == cb {
		gh = cb
		goto W
	}
	g = m.Env.PyNumber_Lshift(m, q, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if g != 0 {
		goto bE
	}
	cc = 0
	j = cb
	x = cc
	u = b
	y = cc
	z = 5996
	A = d
	B = af
	C = cc
	D = c
	goto a
bB:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto bF
	}
	hA = m.G11
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dC, hB)
	a = m.M
	if hC == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dD = Fn415(m, b8)
	a = m.M
	if dD == 0 {
		goto X
	}
	v = dD
	goto aq
bC:
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dE {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dE + 1
bG:
	dF = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dF {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dF + 1
bH:
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dG {
		goto as
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dH
	if dH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	ae = ca
	aw = b9
	dI = b + 80
	dJ = 3
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hG = m.G36
	hH = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[26])))
	if dO != hG {
		goto bI
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cd&1 == 0 {
		goto bJ
	}
	hI = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	r = hI
	goto b
bI:
	hO = m.G35
	if dO != hO {
		goto bK
	}
	iT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hP = m.Env.PyFloat_FromDouble(m, base.F64_add(iT, float64(-1)))
	a = m.M
	r = hP
	goto b
bJ:
	dQ = cd & 2
	dR = int32(uint32(cd) >> 3)
	if dR == 1 {
		goto bs
	}
	if dR != 2 {
		goto bL
	}
	iN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	iO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	gT = iN<<30 | iO
	if dQ != 0 {
		goto bM
	}
	gU = gT
bN:
	hJ = m.Env.PyLong_FromLongLong(m, gU+-1)
	a = m.M
	r = hJ
	goto b
bL:
	hK = m.G36
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+48))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	hN = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	r = hN
	goto b
bM:
	gU = 0 - gT
	goto bN
bK:
	hQ = m.Env.PyNumber_Subtract(m, c, dP)
	a = m.M
	r = hQ
	goto b
bt:
	dV = 0 - dU
	goto bu
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dW = m.G1
	iP = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iP
	dX = b + 80 | 4
	hS = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[29])))
	hT = m.G53
	ce = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	if hS != ce {
		goto bO
	}
	dY = 24
bP:
	hW = m.G53
	dZ = *(*int32)(unsafe.Add(a, uint32(hW+dY)))
	if dZ == 0 {
		goto at
	}
	hX = m.G53
	hY = m.T0[dZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, hX, dX, -2147483645, 0)
	a = m.M
	K = hY
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto au
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d1
	if d1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	cf = 0
	if K == cf {
		cC = cf
		goto z
	}
	i = m.Env.PyObject_GetIter(m, K)
	a = m.M
	if i == 0 {
		cC = cf
		goto z
	}
	cg = 5997
	h1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(h1)+112))
	if ch != 0 {
		goto bm
	}
	d2 = 0
	d3 = i
	d4 = cg
	d5 = c
	d6 = af
	d7 = g
	goto bj
at:
	hZ = m.G53
	h0 = m.Env.PyObject_VectorcallDict(m, hZ, dX, int32(-2147483645), int32(0))
	a = m.M
	K = h0
	goto bQ
bO:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+85)))
	if hU&8 == 0 {
		goto at
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ce)+28))
	dY = hV
	goto bP
d:
	fO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fO {
		f0 = Q
		f1 = S
		f2 = T
		f3 = U
		f4 = V
		f5 = W
		f6 = X
		f7 = c
		f8 = Y
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fP
	if fP != 0 {
		aG = Q
		aH = Y
		aI = b
		aJ = S
		aK = X
		aL = d
		aM = T
		aN = c
		aO = U
		aP = W
		aQ = V
		goto i
	}
	fQ = Q
	fR = R
	fS = S
	fT = T
	fU = U
	fV = V
	fW = W
	fX = X
	fY = c
	fZ = Y
	goto al
bn:
	br = ci
	ag = 0
	F = af
bR:
	ea = m.G5
	if br == ea {
		L = ea
		goto D
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	h3 = m.G36
	if h2 == h3 {
		L = br
		goto D
	}
	eb = 0
	h4 = Fn712(m, b+108)
	a = m.M
	if eb <= h4 {
		goto bS
	}
	aR = ag
	aS = i
	aT = cg
	aU = d
	aV = c
	aW = F
	aX = g
	aY = eb
	goto h
bT:
	aR = L
	aS = i
	aT = 5998
	aU = d
	aV = c
	aW = F
	aX = g
	aY = 0
	goto h
D:
	if ag == 0 {
		goto E
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ec {
		goto E
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ed
	if ed != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ee
	ef = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[2])))
	cj = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[27])))
	h7 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, h6, cj, h7)
	a = m.M
	if ax == ee {
		goto bU
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eg {
		s = ax
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eg + 1
	s = ax
av:
	ej = 0
	ah = Fn595(m, g, F, ej)
	a = m.M
	if ah != 0 {
		goto bV
	}
	ek = 0
	ck = ek
	cl = ek
	cm = ej
aw:
	Q = ck
	R = s
	S = i
	T = cl
	U = F
	V = cm
	W = g
	X = 5998
	Y = L
	goto d
bS:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = h5
	goto D
F:
	goto bT
bU:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto bW
	}
	h8 = m.G11
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, eh, h9)
	a = m.M
	if ia == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ei = Fn415(m, cj)
	a = m.M
	if ei == 0 {
		goto F
	}
	s = ei
	goto av
bX:
	ib = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ic = m.G43
	if ib == ic {
		goto bY
	}
	az = s
	aj = 0
	et = b + 84
	eu = -2147483646
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	id = Fn404(m, az, et, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = id
	if aj == 0 {
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ev {
		goto G
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ew
	if ew != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	ex = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	ez = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ez {
		goto ay
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eA
	if eA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	eB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eB {
		goto az
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eC
	if eC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
az:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cp == 0 {
		goto F
	}
	eD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eD {
		goto aA
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eE
	if eE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	cq = m.T0[ch].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	if cq == 0 {
		t = L
		N = cp
		goto bo
	}
	br = cq
	ag = L
	F = cp
	goto bR
bV:
	el = 0
	ai = Fn577(m, bY, ah, el)
	a = m.M
	if ai == 0 {
		ck = 0
		cl = ah
		cm = el
		goto aw
	}
	em = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < em {
		goto aB
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = en
	if en != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	ay = Fn672(m, g, L)
	a = m.M
	if ay != 0 {
		goto bX
	}
	eo = 0
	ck = ai
	cl = eo
	cm = eo
	goto aw
bY:
	cn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	co = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ep {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ep + 1
b0:
	eq = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eq {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eq + 1
b1:
	er = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aC:
	az = cn
	aj = co
	et = b + 80
	eu = 3
	goto bZ
bq:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cs
	ik = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	il = m.G53
	O = Fn404(m, il, b+80|4, -2147483645)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	eK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eK {
		goto aD
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eL
	if eL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	if O == 0 {
		j = cs
		x = t
		u = b
		y = 0
		z = eI
		A = d
		B = N
		C = g
		D = c
		goto a
	}
	n = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if n == 0 {
		f9 = O
		ga = 6001
		goto aj
	}
	im = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(im)+112))
	if ct != 0 {
		goto b2
	}
	fz = O
	fA = 0
	fB = N
	fC = g
b3:
	fD = fz
	fE = fB
	fF = fA
	fG = 6001
	fH = fC
b4:
	fI = fD
	fJ = fE
	fK = fF
	fL = fH
	fM = fG
b5:
	fN = 0
	Q = fN
	R = n
	S = fI
	T = fN
	U = fJ
	V = fK
	W = fL
	X = fM
	Y = t
	goto d
b2:
	eM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aE:
	eO = m.T0[ct].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if eO != 0 {
		goto b6
	}
	bt = 0
	aF = N
	bu = g
b7:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto aF
	}
	iF = m.G22
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = Fn445(m, fu, iG)
	a = m.M
	if iH != 0 {
		goto b8
	}
	fz = 0
	fA = bt
	fB = aF
	fC = bu
	goto b3
b6:
	cu = eO
	cv = 0
	cw = N
	cx = g
	e = cu
	aB = cv
	o = cw
	ak = cx
b9:
	if aB == 0 {
		goto H
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eP {
		goto H
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eQ
	if eQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
H:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	in = m.G36
	io = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[31])))
	if eR != in {
		goto ca
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cy&1 == 0 {
		goto cb
	}
	eS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eS {
		P = al
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eS + 1
	P = al
aG:
	w = m.Env.PyNumber_Lshift(m, q, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w != 0 {
		goto cc
	}
	eX = 0
	Q = eX
	R = n
	S = P
	T = eX
	U = o
	V = e
	W = ak
	X = 6002
	Y = t
	goto d
aH:
	fD = 0
	fE = o
	fF = e
	fG = 6003
	fH = w
	goto b4
cd:
	Q = 0
	R = n
	S = fs
	T = ft
	U = o
	V = e
	W = w
	X = 6003
	Y = t
	goto d
e:
	if am != 0 {
		P = am
		goto aG
	}
	fI = 0
	fJ = o
	fK = e
	fL = ak
	fM = 6002
	goto b5
ce:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eT != 0 {
		goto cf
	}
	eW = eV
cg:
	ix = m.Env.PyLong_FromLong(m, eW+2)
	a = m.M
	am = ix
	goto e
ca:
	iu = m.G35
	if eR != iu {
		goto ch
	}
	iU = *(*float64)(unsafe.Add(a, uint32(e)+8))
	iv = m.Env.PyFloat_FromDouble(m, base.F64_add(iU, float64(2)))
	a = m.M
	am = iv
	goto e
cb:
	eT = cy & 2
	eU = int32(uint32(cy) >> 3)
	if eU == 1 {
		goto ce
	}
	if eU != 2 {
		goto ci
	}
	iQ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	iR = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	gV = iQ<<30 | iR
	if eT != 0 {
		goto cj
	}
	gW = gV
ck:
	ip = m.Env.PyLong_FromLongLong(m, gW+2)
	a = m.M
	am = ip
	goto e
ci:
	iq = m.G36
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+48))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.T0[is].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	am = it
	goto e
cj:
	gW = 0 - gV
	goto ck
ch:
	iw = m.Env.PyNumber_Add(m, e, al)
	a = m.M
	am = iw
	goto e
cf:
	eW = 0 - eV
	goto cg
cc:
	eY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e0 {
		goto aJ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e1
	if e1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aJ:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e2
	e3 = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[2])))
	cz = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[27])))
	iz = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iy, cz, iz)
	a = m.M
	if aC == e2 {
		goto cl
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e4 {
		p = aC
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = e4 + 1
	p = aC
aK:
	e7 = 0
	an = Fn595(m, o, w, e7)
	a = m.M
	if an != 0 {
		goto cm
	}
	fs = e7
	ft = p
cn:
	goto cd
cl:
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		goto co
	}
	iA = m.G11
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, e5, iB)
	a = m.M
	if iC == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	e6 = Fn415(m, cz)
	a = m.M
	if e6 == 0 {
		goto aH
	}
	p = e6
	goto aK
cm:
	e8 = 0
	aD = Fn577(m, o, an, e8)
	a = m.M
	if aD == 0 {
		Q = an
		R = n
		S = e8
		T = p
		U = o
		V = e
		W = w
		X = 6003
		Y = t
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e9 {
		goto aL
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fa
	if fa != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aL:
	iD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iE = m.G43
	if iD == iE {
		goto cp
	}
	ao = 0
	ff = -2147483646
	aE = p
	fg = b + 84
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	bs = Fn404(m, aE, fg, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	if ao == 0 {
		goto I
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fh {
		goto I
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fi
	if fi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	fj = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fj {
		goto aM
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fk
	if fk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	fl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fl {
		goto aN
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fm
	if fm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	if bs != 0 {
		goto cr
	}
	fn = 0
	fs = fn
	ft = fn
	goto cn
cp:
	cA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fb {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fb + 1
cs:
	fc = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fc {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fc + 1
ct:
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fd {
		goto aO
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fe
	if fe != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	ao = cB
	ff = 3
	aE = cA
	fg = b + 80
	goto cq
cr:
	fo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fo {
		goto aP
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fp
	if fp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fq
	fr = m.T0[ct].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if fr == fq {
		bt = e
		aF = bs
		bu = w
		goto b7
	}
	cu = fr
	cv = e
	cw = bs
	cx = w
	e = cu
	aB = cv
	o = cw
	ak = cx
	goto b9
aF:
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto aQ
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aQ:
	fx = 0
	fy = Fn595(m, q, aF, fx)
	a = m.M
	if fy != 0 {
		ba = fy
		bb = t
		G = b
		bc = bt
		bd = d
		be = aF
		bf = bu
		bg = c
		goto aZ
	}
	j = fx
	x = t
	u = b
	y = bt
	z = 6005
	A = d
	B = aF
	C = bu
	D = c
	goto a
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
}
func Fn2439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, eZ, b, c, e0, e1, e2, bG, bH, e3, e4, bI, e5, e6, e7, R int32
	var bJ, e8, e9, fa, aB, bK, bL, fb, bM, bN, ab, fc, fd, fe, ff, fg int32
	var bO, bP, fh, fi, a1, fj, fk, bQ, bR, bS, fl, fm, bT, fn, bU, bV int32
	var fo, bW, a2, bX, fp, j, a3, a4, k, fq, a5, bY, fr, ac, a6, bZ int32
	var a7, b0, b1, b2, b3, ad, b4, a8, a9, ba, fs, ft, bb, b5, fu, fv int32
	var fw, fx, bc, fy, bd, b6, fz, fA, fB, fC, ae, b7, aC, af, b8, b9 int32
	var ca, fD, cb, cc, s, be, cd, ag, C, ce, fE, fF, cf, fG, bf, cg int32
	var fH, fI, ch, ci, fJ, bg, fK, ah, cj, ck, fL, fM, fN, fO, fP, cl int32
	var t, fQ, fR, bh, bi, cm, cn, co, cp, ai, cq, cr, S, fS, cs, ct int32
	var cu, cv, cw, cx, fT, bj, cy, aD, aj, fU, fV, fW, fX, cz, cA, cB int32
	var bk, cC, fY, p, cD, fZ, f0, q, cE, cF, cG, f1, cH, cI, aE, bl int32
	var cJ, D, cK, cL, ak, bm, cM, cN, f2, cO, f3, f4, cP, cQ, bn, cR int32
	var cS, bo, f5, G, cT, bp, cU, f6, l, f7, f8, f9, cV, cW, cX, cY int32
	var ga, al, bq, cZ, c0, T, gb, aF, c1, c2, aG, c3, c4, c5, aH, c6 int32
	var c7, H, c8, gc, c9, br, gd, da, ge, gf, U, bs, gg, gh, gi, gj int32
	var am, db, dc, dd, de, bt, df, dg, dh, di, gk, aI, dj, dk, gl, an int32
	var gm, gn, gp, gq, dl, dm, dn, do, bu, dp, E, dq, bv, dr, gr, n int32
	var gs, gt, gu, ds, dt, du, dv, gv, ao, bw, dw, dx, V, gw, aJ, dy int32
	var dz, dA, dB, gx, ap, gy, gz, aK, dC, dD, dE, dF, dG, dH, W, dI int32
	var aL, gA, gB, aq, dJ, dK, dL, dM, dN, dO, dP, bx, dQ, dR, gC, gD int32
	var dS, aM, dT, dU, by, dV, dW, u, v, dX, dY, gE, bz, I, dZ, gF int32
	var d0, d1, gG, d2, d3, gH, gI, gJ, J, d4, gK, gL, d5, ar, gM, gN int32
	var aN, d6, d7, gO, d8, d9, aO, ea, eb, ec, gP, as, ed, ee, ef, eg int32
	var gQ, bA, eh, ei, aP, gR, bB, ej, ek, gS, gT, bC, bD, bE, w, r int32
	var x, y, z, A, gU, el, gV, gW, em, gX, gY, gZ, g0, at, en, eo int32
	var g1, g2, ep, au, g3, g4, aQ, eq, er, es, et, aR, eu, av, g5, g6 int32
	var aw, ev, ew, ex, ey, bF, ez, eA, g7, g8, g9, ha, eB, ax, o, ay int32
	var eC, eD, az, eE, eF, aS, eG, eH, eI, eJ, eK, eL, X, aT, aU, hb int32
	var hc, aV, eM, eN, eO, eP, eQ, eR, Y, hd, he, hf, hg, hh, hi, hj int32
	var K, F, i, L, N, hk, hl, hm, hn, O, ho, hp, aW, aX, aY, P int32
	var aZ, Q, eS, eT, hq, hr, eU, eV, hs, ht, a0, d, f, e, g, h int32
	var hu, hv, Z, aA, aa, hw, eW, eX int32
	var eY int64
	_ = hc
	B = 0
	eZ = m.G0
	b = eZ - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch e0 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	default:
		eW = b
		eX = B
	}
aC:
	m.G0 = eW + 48
	return eX
f:
	hw = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	eW = aa
	eX = hw
	goto aC
g:
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = -1
	Fn1986(m, Z)
	a = m.M
	aa = aA
	goto f
a:
	hu = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if hu == 0 {
		Z = d
		aA = e
		goto g
	}
	hv = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, hv+49679, g, h)
	a = m.M
	Z = d
	aA = e
	goto g
j:
	if P == 0 {
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eS {
		goto q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eT
	if eT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	hq = m.G1
	if Q != 0 {
		goto aD
	}
	a0 = hq + 1003
r:
	d = aW
	f = aX
	e = aY
	g = aZ
	h = a0
	goto a
d:
	hk = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hl = *(*int32)(unsafe.Add(a, uint32(i)+24))
	hm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn1960(m, F, hk, hl, hm)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(i)+40))
	Fn1910(m, hn)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = O
	ho = *(*int32)(unsafe.Add(a, uint32(i)+36))
	Fn1910(m, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = O
	hp = *(*int32)(unsafe.Add(a, uint32(i)+32))
	Fn1910(m, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = O
	aW = K
	aX = F
	aY = i
	P = L
	aZ = N
	Q = O
	goto j
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r
	hd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hi
	hj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hj + 1003
	Fn1996(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aa = b
	goto f
K:
	eF = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE
	if aS == 0 {
		goto s
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eG {
		goto s
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eH
	if eH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
s:
	if ay == 0 {
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eI {
		goto t
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eJ
	if eJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	eK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eK {
		goto u
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eL
	if eL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	X = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if aU == 0 {
		goto L
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if hb == X {
		goto L
	}
	hc = m.Env.PyException_SetTraceback(m, aU, X)
	a = m.M
L:
	aV = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	*(*int32)(unsafe.Add(a, uint32(ax)+88)) = aU
	if aV == 0 {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eM {
		goto v
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eN
	if eN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
v:
	if aT == 0 {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eO {
		goto w
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eP
	if eP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
w:
	if X == 0 {
		goto x
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eQ {
		goto x
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eR
	if eR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = Y
	d = eB
	f = ax
	e = o
	g = eC
	h = eD
	goto a
b:
	z = 0
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	Fn1910(m, w)
	a = m.M
	Fn1910(m, x)
	a = m.M
	Fn1910(m, y)
	a = m.M
	Fn2327(m, A, b+28, b+24, b+20)
	a = m.M
	Fn1959(m, A, b+40, b+36, b+32)
	a = m.M
	gU = m.G1
	el = 1322
	gV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gW = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[32])))
	em = Fn2279(m, gV, gW)
	a = m.M
	if em < z {
		K = l0
		F = A
		i = b
		L = z
		N = el
		goto d
	}
	if em == 0 {
		goto h
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[33])))
	g0 = m.Env.PyObject_HasAttrWithError(m, gY, gZ)
	a = m.M
	switch g0 + 1 {
	case 0:
		K = l0
		F = A
		i = b
		L = z
		N = el
		goto d
	case 1:
		goto h
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	en = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < en {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = en + 1
aF:
	eo = 1323
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ep = 0
	au = Fn2378(m, g1, g2, ep)
	a = m.M
	if au == ep {
		K = l0
		F = A
		i = b
		L = at
		N = eo
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	aQ = m.Env.PyObject_VectorcallMethod(m, g4, b, int32(-2147483646), int32(0))
	a = m.M
	Fn1910(m, at)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eq {
		goto M
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = er
	if er != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	if aQ != 0 {
		goto aG
	}
	K = l0
	F = A
	i = b
	L = 0
	N = eo
	goto d
y:
	w = bC
	r = bD
	x = 0
	y = bE
	goto b
aH:
	gR = m.G1
	bB = 1323
	ej = *(*int32)(unsafe.Add(a, uint32(J)))
	if ej <= 1073741823 {
		goto aI
	}
	d = l0
	f = l1
	e = b
	g = bB
	h = gR + 1003
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	Z = l0
	aA = b
	goto g
z:
	Fn1910(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	dZ = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[32])))
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d0
	d1 = 1322
	gG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d2 = Fn2279(m, gG, gF)
	a = m.M
	if d0 <= d2 {
		goto aJ
	}
	d = l0
	f = l1
	e = b
	g = d1
	h = dZ + 1003
	goto a
N:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bz = dY
	I = gE
	goto z
c:
	dX = 0
	w = dX
	r = u
	x = dX
	y = v
	goto b
A:
	cy = l2
	aD = bj
B:
	switch aD {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dS = Fn2378(m, gC, gD, 1)
	a = m.M
	if dS != 0 {
		goto aM
	}
	u = 1320
	v = 0
	goto c
O:
	if bW == 0 {
		goto aN
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bX {
		j = a2
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bX + 1
	fp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = fp
aO:
	a3 = 0
	a4 = 1304
	k = m.Env.PyLong_FromLong(m, int32(16384))
	a = m.M
	if k == a3 {
		aW = l0
		aX = l1
		aY = b
		P = j
		aZ = a4
		Q = a3
		goto j
	}
	fq = m.G5
	if k == fq {
		goto P
	}
	a5 = 0
	if k == j {
		af = a5
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fr = m.G36
	if bY != fr {
		goto aP
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ac != a6 {
		goto aQ
	}
	ad = int32(uint32(ac) >> 3)
aR:
	if ad == 0 {
		af = a5
		goto l
	}
	if ad == 1 {
		goto aS
	}
	b4 = ad<<2 + 8
	a8 = ad
	a9 = j + b4
	ba = k + b4
aT:
	fs = *(*int32)(unsafe.Add(a, uint32(ba)))
	ft = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = fs - ft
	if uint32(a8) < 2 {
		ae = bb
		goto Q
	}
	b5 = -4
	if bb == 0 {
		a8 = a8 + -1
		a9 = a9 + b5
		ba = ba + b5
		goto aT
	}
	ae = bb
Q:
	if ae == 0 {
		af = a5
		goto l
	}
	if ac&2 != 0 {
		goto aU
	}
	b7 = ae
aV:
	aC = b7
C:
	af = int32(uint32(aC) >> 31)
l:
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
	if af == 0 {
		goto aW
	}
	ca = m.Env.PyLong_FromLong(m, int32(16384))
	a = m.M
	if ca == 0 {
		aW = l0
		aX = l1
		aY = b
		P = j
		aZ = a4
		Q = a3
		goto j
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)))
	s = ca
	be = fD
aX:
	if 1073741823 < be {
		goto S
	}
	cd = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cd
	if cd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		C = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	if ag == 1073741823 {
		C = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		C = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	C = s
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	fE = m.G1
	fF = m.G38
	cf = Fn1968(m, fF, b+4, -2147483647, ce)
	a = m.M
	if cf != 0 {
		goto aY
	}
	d = l0
	f = l1
	e = b
	g = 1305
	h = fE + 1003
	goto a
aZ:
	bj = 2
	goto A
a0:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		Z = l0
		aA = b
		goto g
	}
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(fo))) = bV + 1
	Z = l0
	aA = b
	goto g
aB:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT
	fn = m.G1
	if l2 != 0 {
		aP = bT
		goto k
	}
	d = l0
	f = l1
	e = b
	g = 1324
	h = fn + 1003
	goto a
aA:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a1
	fj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = eY
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = eY
	bS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bQ
	fl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS
	if l2 != 0 {
		eB = l0
		ax = l1
		o = b
		ay = bR
		eC = fm
		eD = fl
		az = bS
		eE = bQ
		goto K
	}
	K = l0
	F = l1
	i = b
	L = a1
	N = 1324
	goto d
az:
	fh = m.G1
	if l2 != 0 {
		goto a0
	}
	d = l0
	f = l1
	e = b
	g = 1324
	h = fh + 1003
	goto a
ay:
	if l2 != 0 {
		goto aZ
	}
	u = 1319
	v = 0
	goto c
ax:
	if l2 != 0 {
		goto a1
	}
	u = 1315
	v = 0
	goto c
aw:
	e1 = m.G5
	if l2 == e1 {
		goto a2
	}
	e2 = m.G1
	bG = 1301
	if l2 != 0 {
		goto a3
	}
	d = l0
	f = l1
	e = b
	g = bG
	h = e2 + 1003
	goto a
a2:
	bI = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[33])))
	e7 = m.Env.PyObject_HasAttrWithError(m, e5, e6)
	a = m.M
	switch e7 + 1 {
	case 0:
		d = l0
		f = l1
		e = b
		g = 1302
		h = bI + 1003
		goto a
	case 1:
		goto m
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ + 1
a4:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e8
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	aB = m.Env.PyObject_VectorcallMethod(m, fa, b, int32(-2147483646), int32(0))
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	fb = m.G1
	if aB != 0 {
		goto a5
	}
	d = l0
	f = l1
	e = b
	g = 1303
	h = fb + 1003
	goto a
a3:
	bH = m.G1
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	m.Env.PyErr_SetString(m, e4, bH+64609)
	a = m.M
	d = l0
	f = l1
	e = b
	g = bG
	h = bH + 1003
	goto a
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fc = m.G31
	if ab == fc {
		goto U
	}
	fd = m.G30
	if ab == fd {
		goto U
	}
	fe = m.G5
	if ab != fe {
		goto a6
	}
U:
	ff = m.G31
	bW = base.B2i32(ab == ff)
	goto O
a5:
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto m
a6:
	fg = m.G1
	bO = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if 0 <= bO {
		bW = bO
		goto O
	}
	d = l0
	f = l1
	e = b
	g = 1304
	h = fg + 1003
	goto a
a1:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP + 1
a7:
	bj = 1
	goto A
aS:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ae = fB - fC
	goto Q
aN:
	fy = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[34])))
	b6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b6 {
		C = bd
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b6 + 1
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[34])))
	C = fA
	goto e
V:
	if 0 <= bc {
		af = bc
		goto l
	}
	aW = l0
	aX = l1
	aY = b
	P = j
	aZ = a4
	Q = k
	goto j
P:
	fw = m.Env.PyObject_RichCompare(m, k, j, int32(0))
	a = m.M
	fx = Fn2269(m, fw)
	a = m.M
	bc = fx
	goto V
aP:
	fu = m.G35
	if bY != fu {
		goto P
	}
	fv = Fn2410(m, k, j)
	a = m.M
	bc = fv
	goto V
aQ:
	bZ = 3
	a7 = ac & bZ
	b0 = a6 & bZ
	if !(uint32(a7) <= uint32(b0)) {
		aC = -1
		goto C
	}
	if !(uint32(b0) <= uint32(a7)) {
		aC = 1
		goto C
	}
	b1 = 3
	b2 = int32(uint32(ac) >> (uint(b1) % 32))
	b3 = (b2 - int32(uint32(a6)>>(uint(b1)%32))) * (1 - a7)
	if b3 != 0 {
		aC = b3
		goto C
	}
	ad = b2
	goto aR
aU:
	b7 = 0 - ae
	goto aV
aW:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(cb <= 1073741823) {
		C = j
		goto e
	}
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	s = j
	be = cc
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf
	fG = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[32])))
	cg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cg {
		ch = bf
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cg + 1
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[32])))
	ch = fI
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ch
	ci = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[35])))
	bg = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[36])))
	fK = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, bg, fK)
	a = m.M
	if ah == 0 {
		goto a9
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cj {
		t = ah
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj + 1
	t = ah
W:
	fQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fR = m.G43
	if fQ == fR {
		goto ba
	}
	ai = t
	cq = b + 4
	cr = -2147483647
	S = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	fS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fS
	cs = 0
	ct = Fn1968(m, ai, cq, cr, cs)
	a = m.M
	if S == cs {
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cu {
		goto D
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cv
	if cv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	fT = m.G1
	if ct != 0 {
		goto bc
	}
	d = l0
	f = l1
	e = b
	g = 1307
	h = fT + 1003
	goto a
a9:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto Y
	}
	fL = m.G1
	fM = m.G11
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, ck, fN)
	a = m.M
	if fO != 0 {
		goto bd
	}
	d = l0
	f = l1
	e = b
	g = 1307
	h = fL + 1003
	goto a
Y:
	fP = m.G1
	cl = Fn1978(m, bg)
	a = m.M
	if cl != 0 {
		t = cl
		goto W
	}
	d = l0
	f = l1
	e = b
	g = 1307
	h = fP + 1003
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
ba:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cm {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cm + 1
be:
	cn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cn {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cn + 1
bf:
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	ai = bh
	cq = b
	cr = 2
	S = bi
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ct
	bj = 0
	goto A
bg:
	cy = gk
	aD = 1
	goto B
aM:
	by = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dS
	dV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dV {
		goto aa
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = dW
	if dW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aa:
	aD = 0
	goto B
bh:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aM == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dT {
		goto E
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dU
	if dU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aa = b
	goto f
aL:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cy
	Fn1910(m, gl)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gm = m.G31
	if an == gm {
		goto ab
	}
	gn = m.G30
	if an == gn {
		goto ab
	}
	gp = m.G5
	if an != gp {
		goto bi
	}
ab:
	gq = m.G31
	dn = base.B2i32(an == gq)
bj:
	if dn != 0 {
		goto bk
	}
	do = 0
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dp {
		bz = do
		I = bu
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dp + 1
	dY = do
	goto N
aK:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fU = m.G31
	if aj == fU {
		goto ac
	}
	fV = m.G30
	if aj == fV {
		goto ac
	}
	fW = m.G5
	if aj != fW {
		goto bl
	}
ac:
	fX = m.G31
	cB = base.B2i32(aj == fX)
bm:
	if cB == 0 {
		goto ad
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cC {
		p = bk
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cC + 1
	fY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = fY
bn:
	cD = 1311
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = Fn2389(m, fZ, f0)
	a = m.M
	if q != 0 {
		goto bo
	}
	bC = p
	bD = cD
	bE = 0
	goto y
ad:
	cS = 0
	bo = 1314
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = m.Env.PyMemoryView_FromObject(m, f5)
	a = m.M
	if G != 0 {
		goto bp
	}
	cT = 0
	w = cT
	r = bo
	x = cS
	y = cT
	goto b
bo:
	cE = 0
	cF = Fn2407(m, p, q)
	a = m.M
	if cF < cE {
		w = p
		r = cD
		x = q
		y = cE
		goto b
	}
	if cF == 0 {
		goto bq
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cG + 1
br:
	f1 = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = p
	bl = f1
bs:
	if 1073741823 < bl {
		D = aE
		goto F
	}
	cJ = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ
	if cJ != 0 {
		D = aE
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	D = aE
F:
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto ae
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ak + 1
	if ak == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	if ak != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	cM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
af:
	f2 = m.G1
	cO = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[32])))
	cP = Fn2408(m, f3, f4)
	a = m.M
	if cO <= cP {
		goto bt
	}
	u = 1312
	v = cO
	goto c
bu:
	u = 1310
	v = cz
	goto c
bl:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if cA < cz {
		goto bu
	}
	cB = cA
	goto bm
bq:
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(cH <= 1073741823) {
		D = q
		goto F
	}
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	aE = q
	bl = cI
	goto bs
bt:
	if cP == 0 {
		goto ad
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cR {
		bz = cQ
		I = bn
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cR + 1
	dY = cQ
	goto N
bp:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cU {
		l = bp
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cU + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = f6
bv:
	f7 = m.G5
	if l == f7 {
		aF = 2147483647
		goto H
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+87)))
	if f9&1 == 0 {
		goto bw
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cW = int32(uint32(cV) >> 3)
	switch cW {
	case 0:
		aF = cW
		goto H
	case 1:
		goto bx
	default:
	}
	ga = m.Env.PyLong_AsSsize_t(m, l)
	a = m.M
	T = ga
n:
	if T != -1 {
		aF = T
		goto H
	}
by:
	gb = m.Env.PyErr_Occurred(m)
	a = m.M
	if gb != 0 {
		w = G
		r = bo
		x = cS
		y = l
		goto b
	}
	aF = -1
H:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto ag
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	aG = 0
	c3 = m.Env.PySequence_GetSlice(m, G, aG, aF)
	a = m.M
	if c3 == aG {
		bC = G
		bD = bo
		bE = aG
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c4 {
		goto ah
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c5
	if c5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c3
	if aH == 0 {
		goto I
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c6 {
		goto I
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c7
	if c7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c8 + 1
bz:
	gc = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[37])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(br)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if da == 0 {
		goto bA
	}
	ge = m.T0[da].(func(*base.Module, int32, int32) int32)(m, br, c9)
	a = m.M
	U = ge
bB:
	bs = 1315
	if U == 0 {
		bC = H
		bD = bs
		bE = aG
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gh
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	am = m.Env.PyObject_VectorcallMethod(m, gj, b, int32(-2147483644), int32(0))
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ai:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		goto aj
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = de
	if de != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	bt = 0
	if am == bt {
		u = bs
		v = bt
		goto c
	}
	df = Fn2298(m, l0, am, b+44)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ak:
	if df == 1 {
		goto bC
	}
	di = 0
	if df != 0 {
		w = di
		r = bs
		x = di
		y = bt
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto bg
bw:
	al = m.Env.PyNumber_Index(m, l)
	a = m.M
	if al == 0 {
		goto by
	}
	bq = Fn2289(m, al)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		T = bq
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		T = bq
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	T = bq
	goto n
bx:
	cX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cV&2 != 0 {
		goto bD
	}
	cY = cX
bE:
	T = cY
	goto n
bD:
	cY = 0 - cX
	goto bE
bA:
	gf = m.Env.PyObject_GetAttr(m, br, c9)
	a = m.M
	U = gf
	goto bB
bC:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aI == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dj {
		goto J
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dk
	if dk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aa = b
	goto f
bk:
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dq {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dq + 1
bF:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dr {
		n = bv
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dr + 1
	gr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = gr
bG:
	gs = m.G5
	if n == gs {
		aJ = 2147483647
		goto o
	}
	gt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+87)))
	if gu&1 == 0 {
		goto bH
	}
	ds = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dt = int32(uint32(ds) >> 3)
	switch dt {
	case 0:
		aJ = dt
		goto o
	case 1:
		goto bI
	default:
	}
	gv = m.Env.PyLong_AsSsize_t(m, n)
	a = m.M
	V = gv
p:
	if V != -1 {
		aJ = V
		goto o
	}
bJ:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		aJ = -1
		goto o
	}
	w = n
	r = 1318
	x = E
	y = 0
	goto b
bK:
	u = 1316
	v = dl
	goto c
bi:
	dl = 0
	dm = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if dm < dl {
		goto bK
	}
	dn = dm
	goto bj
o:
	dy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dy {
		goto al
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dz
	if dz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	dA = 0
	dB = 1318
	gx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = m.Env.PySequence_GetSlice(m, gx, dA, aJ)
	a = m.M
	if ap != 0 {
		goto bL
	}
	w = 0
	r = dB
	x = E
	y = dA
	goto b
bH:
	ao = m.Env.PyNumber_Index(m, n)
	a = m.M
	if ao == 0 {
		goto bJ
	}
	bw = Fn2289(m, ao)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		V = bw
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		V = bw
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	V = bw
	goto p
bI:
	du = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ds&2 != 0 {
		goto bM
	}
	dv = du
bN:
	V = dv
	goto p
bM:
	dv = 0 - du
	goto bN
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	aK = m.Env.PyObject_VectorcallMethod(m, gz, b, int32(-2147483646), int32(0))
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dC {
		goto am
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	if dD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	dE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	if aK == 0 {
		u = dB
		v = 0
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dG {
		goto ao
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dH
	if dH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ao:
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dI {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dI + 1
bO:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	aq = m.Env.PyObject_VectorcallMethod(m, gB, b, int32(-2147483647), aL)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dJ {
		goto ap
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dK
	if dK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ap:
	dL = 1319
	if aq == 0 {
		u = dL
		v = aL
		goto c
	}
	dM = Fn2298(m, l0, aq, b+44)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	if dM == 1 {
		goto bh
	}
	dP = 0
	if dM != 0 {
		w = dP
		r = dL
		x = dP
		y = aL
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aD = 2
	goto B
aJ:
	if d2 == 0 {
		goto i
	}
	d3 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[33])))
	gJ = m.Env.PyObject_HasAttrWithError(m, gH, gI)
	a = m.M
	switch gJ + 1 {
	case 0:
		d = l0
		f = l1
		e = b
		g = d1
		h = d3 + 1003
		goto a
	case 1:
		goto i
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d4 + 1
bP:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d5 = 0
	ar = Fn2378(m, gK, gL, d5)
	a = m.M
	if ar == d5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	aN = m.Env.PyObject_VectorcallMethod(m, gN, b, int32(-2147483646), int32(0))
	a = m.M
	Fn1910(m, J)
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
	gO = m.G1
	if aN != 0 {
		goto bQ
	}
	d = l0
	f = l1
	e = b
	g = 1323
	h = gO + 1003
	goto a
i:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ea {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ea + 1
bR:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	ec = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[41])))
	as = m.Env.PyObject_VectorcallMethod(m, gP, b, int32(-2147483647), eb)
	a = m.M
	Fn1910(m, aO)
	a = m.M
	ed = 1324
	if as != 0 {
		goto bS
	}
	d = l0
	f = l1
	e = b
	g = ed
	h = ec + 1003
	goto a
bQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d8 {
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d9
	if d9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto i
bS:
	ee = Fn2298(m, l0, as, b+44)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		goto at
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eg
	if eg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	gQ = m.G1
	if ee == 1 {
		goto bT
	}
	if ee != 0 {
		d = l0
		f = l1
		e = b
		g = ed
		h = gQ + 1003
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eh {
		aP = I
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ei
	if ei != 0 {
		aP = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aP = I
	goto k
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = I
	Fn1996(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aa = b
	goto f
aI:
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ek
	gS = m.G1
	if ek != 0 {
		d = l0
		f = l1
		e = b
		g = bB
		h = gS + 1003
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	gT = m.G1
	d = l0
	f = l1
	e = b
	g = bB
	h = gT + 1003
	goto a
h:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eu {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eu + 1
bU:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[41])))
	aw = m.Env.PyObject_VectorcallMethod(m, g6, b, int32(-2147483647), av)
	a = m.M
	Fn1910(m, aR)
	a = m.M
	ev = 1324
	if aw == av {
		K = l0
		F = A
		i = b
		L = av
		N = ev
		goto d
	}
	ew = Fn2298(m, l0, aw, b+44)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ex {
		goto au
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ey
	if ey != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
au:
	if ew == 1 {
		goto aE
	}
	if ew != 0 {
		K = l0
		F = A
		i = b
		L = av
		N = ev
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ez = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ez {
		goto av
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eA
	if eA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eB = l0
	ax = A
	o = b
	ay = g9
	eC = r
	eD = g7 + 1003
	az = ha
	eE = g8
	goto K
aG:
	es = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < es {
		goto h
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = et
	if et != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto h
aD:
	hr = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if !(eU <= 1073741823) {
		a0 = hr + 1003
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV
	hs = m.G1
	if eV != 0 {
		a0 = hs + 1003
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ht = m.G1
	a0 = ht + 1003
	goto r
}
func Fn2933(m *base.Module, l0 int32) int32 {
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
	bt = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[42])))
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
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[42]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[43]))) = aC
	aU = 0
	if aC != 0 {
		goto ap
	}
	b = aU
	c = 1
a:
	hU = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[42])))
	if eW == 0 {
		goto aq
	}
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[43])))
	if b^1|base.B2i32(hW == 0) != 0 {
		aT = eW
		goto ar
	}
	br = m.G1
	Fn2946(m, br+20236, c, br+1275)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[42])))
	if eX == 0 {
		goto e
	}
	aT = eX
ar:
	hX = m.G1
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[42]))) = 0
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
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[42])))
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
	m.Env.PyErr_SetString(m, e5, e3+94790)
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
	by = m.Env.PyImport_AddModuleRef(m, bx+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[44]))) = by
	if by == 0 {
		b = aU
		c = 1
		goto a
	}
	bz = m.G1
	bA = m.Env.PyImport_AddModuleRef(m, bz+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[45]))) = bA
	if bA == 0 {
		b = aU
		c = 1
		goto a
	}
	bB = 0
	aV = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[42])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[44])))
	e8 = m.Env.PyObject_SetAttrString(m, e6, aV+83040, e7)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aX + 20241
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aX + 50801
	bD = e + 48
	fa = m.Env.PyOS_snprintf(m, bD, int32(200), aX+74492, e+bC)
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
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[46]))) = bG
	if bG == 0 {
		b = bF
		c = 1
		goto a
	}
	bH = 0
	bI = m.G1
	bJ = m.Env.PyBytes_FromStringAndSize(m, bI+98896, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[47]))) = bJ
	if bJ == 0 {
		b = bH
		c = 1
		goto a
	}
	bK = 0
	bL = m.G1
	bM = m.Env.PyUnicode_FromStringAndSize(m, bL+98896, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[48]))) = bM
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
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+301024+a0))))
	ae = bO
	aD = fe | 65280
	Y = a0 + 1
ax:
	if aD&1 == 0 {
		goto ay
	}
	ff = m.G1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff+301024+Y))))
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
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(fk+300800+aH))))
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
	bR = fh + 301024 + Y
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
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi+301024+Y+2))))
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
	m.Env.PyErr_SetString(m, hT, hR+73750)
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
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[49]))) = bZ
	if bZ == 0 {
		goto f
	}
	fo = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, aK+20, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[50]))) = b0
	if b0 == 0 {
		goto f
	}
	fp = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, aK+43, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[51]))) = b1
	if b1 == 0 {
		goto f
	}
	fq = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, aK+62, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[52]))) = b2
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr+797092+a8)))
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
	b8 = Fn2934(m, 0, b7+658320, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[53]))) = b8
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
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(fm+797092+aH+104))) = aJ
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[54])))
	if fB == 0 {
		goto aL
	}
	a9 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[42])))
	fD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[55])))
	fE = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[56])))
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
	fH = m.Env.PyDict_GetItemString(m, ba, fG+20241)
	a = m.M
	if fH != 0 {
		goto aM
	}
	cc = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[42])))
	fJ = m.Env.PyDict_SetItemString(m, ba, cc+20241, fI)
	a = m.M
	if fJ < 0 {
		goto d
	}
aM:
	fK = Fn2935(m)
	a = m.M
	if fK < 0 {
		goto d
	}
	fL = Fn2936(m)
	a = m.M
	if fL < 0 {
		goto d
	}
	fM = Fn2937(m)
	a = m.M
	if fM < 0 {
		goto d
	}
	fN = Fn2938(m)
	a = m.M
	if fN < 0 {
		goto d
	}
	bb = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[43])))
	fP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[57])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[58])))
	fR = m.Env.PyDict_SetItem(m, fO, fP, fQ)
	a = m.M
	if !(0 <= fR) {
		b = 1
		c = 4
		goto a
	}
	fS = m.G71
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
	D = Fn2939(m, p)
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
	J = Fn2940(m, D)
	a = m.M
	if J == bc {
		eu = p
		ev = aL
		ew = D
		ex = bc
		goto t
	}
	bd = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[59])))
	fU = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[60])))
	fV = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[61])))
	O = Fn2941(m, J, D, cg, cg, fU, fV)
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
	fX = m.Env.PyDict_SetItemString(m, O, fW+83216, p)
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
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[59])))
	aa = Fn2942(m, J, fZ, D, O)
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
	f1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[43])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[59])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[62])))
	af = Fn2943(m, f5)
	a = m.M
	if af == 0 {
		b = Z
		c = 14
		goto a
	}
	cu = 0
	cv = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[43])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[62])))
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
	E = Fn2939(m, q)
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
	K = Fn2940(m, E)
	a = m.M
	if K == 0 {
		ah = 17
		ai = E
		aj = q
		ak = 0
		goto j
	}
	be = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[63])))
	gb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[60])))
	gc = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[64])))
	P = Fn2941(m, K, E, cB, cB, gb, gc)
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
	ge = m.Env.PyDict_SetItemString(m, P, gd+83216, q)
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
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[63])))
	ab = Fn2942(m, K, gg, E, P)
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
	gi = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[43])))
	gj = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[63])))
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
	F = Fn2939(m, r)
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
	N = Fn2940(m, G)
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
	L = Fn2940(m, F)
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
	cW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[65])))
	gn = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[60])))
	gp = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[66])))
	Q = Fn2941(m, L, F, cW, cW, gn, gp)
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
	gr = m.Env.PyDict_SetItemString(m, Q, gq+83216, r)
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
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[65])))
	ac = Fn2942(m, L, gt, F, Q)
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
	gv = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[43])))
	gw = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[65])))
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
	gy = m.G75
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
	n = Fn2939(m, s)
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
	A = Fn2940(m, n)
	a = m.M
	if A == bg {
		eu = s
		ev = aM
		ew = n
		ex = bg
		goto t
	}
	bh = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[67])))
	gA = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[60])))
	gB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[68])))
	k = Fn2941(m, A, n, dd, dd, gA, gB)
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
	gD = m.Env.PyDict_SetItemString(m, k, gC+83216, s)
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
	gE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[69])))
	gF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[60])))
	gG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[43])))
	gH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[70])))
	R = Fn2944(m, ap+658256, gE, gF, gG, gH)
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
	dj = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[71])))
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
	gP = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[72])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[60])))
	gR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[43])))
	gS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[73])))
	U = Fn2944(m, aq+658272, gP, gQ, gR, gS)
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
	do = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[74])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[67])))
	V = Fn2942(m, A, g0, n, k)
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
	Fn2945(m, H, V)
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
	g2 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[43])))
	g3 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[67])))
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
	o = Fn2939(m, t)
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
	B = Fn2940(m, o)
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
	dG = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[75])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[60])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[76])))
	l = Fn2941(m, B, o, dG, dG, g7, g8)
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
	ha = m.Env.PyDict_SetItemString(m, l, g9+83216, t)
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
	hb = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	hc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[60])))
	hd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[43])))
	he = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[78])))
	S = Fn2944(m, ar+658288, hb, hc, hd, he)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[71])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[79])))
	hn = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	ho = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[43])))
	hp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[80])))
	W = Fn2944(m, as+658304, hm, hn, ho, hp)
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
	dN = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[74])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[75])))
	X = Fn2942(m, B, hx, o, l)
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
	Fn2945(m, I, X)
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
	hz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[43])))
	hA = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[75])))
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
	G = Fn2939(m, u)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[81])))
	hE = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[60])))
	hF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[82])))
	T = Fn2941(m, N, G, d9, d9, hE, hF)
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
	hH = m.Env.PyDict_SetItemString(m, T, hG+83216, u)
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
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[81])))
	ad = Fn2942(m, N, hJ, G, T)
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
	hL = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[43])))
	hM = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[81])))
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
	hO = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[43])))
	hP = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[83])))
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
	m.Env.PyErr_SetString(m, h1, hZ+20236)
	a = m.M
	goto e
as:
	e0 = 0
	goto at
}
func Fn3990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, e4, b, c, e5, e6, bx, e7, e8, e9, fa, ah, fb, by, bz, fc int32
	var ai, fd, fe, aO, C, ff, bA, aP, bB, aQ, bC, fg, o, p, q, bD int32
	var aR, bE, fh, r, fi, fj, O, P, bF, bG, aS, bH, bI, D, aj, w int32
	var ak, bJ, aT, bK, bL, bM, bN, aU, bO, bP, E, bQ, bR, fk, fl, aV int32
	var bS, bT, X, fm, fn, fo, fp, bU, bV, bW, bX, aW, bY, bZ, b0, e int32
	var b1, fq, fr, fs, ft, fu, fv, fw, fx, fy, x, b2, fz, fA, aX, b3 int32
	var b4, b5, b6, aY, b7, b8, b9, fB, fC, fD, fE, fF, fG, y, fH, ca int32
	var fI, fJ, aZ, cb, cc, cd, ce, a0, cf, cg, ch, fK, a1, z, fL, ci int32
	var Y, cj, al, ck, fM, am, an, a2, fN, cl, a3, cm, cn, Z, aa, ab int32
	var ac, co, cp, cq, ao, cr, cs, ct, ap, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, aq, cD, cE, cF, cG, cH, cI, cJ, cK, Q, fO, fP, fQ, cL int32
	var ar, cM, cN, fR, fS, as, cO, cP, fT, cQ, fU, a4, fV, cR, cS, fW int32
	var fX, fY, fZ, a5, a6, i, F, f, g, at, cT, cU, cV, au, cW, cX int32
	var cY, av, cZ, c0, a7, c1, f0, d, f1, G, f2, j, f3, f4, f5, ad int32
	var a8, a9, c2, c3, ba, bb, c4, bc, f6, bd, c5, f7, c6, be, c7, bf int32
	var bg, c8, c9, bh, da, f8, h, aw, f9, ga, db, dc, dd, R, ax, ay int32
	var gb, gc, az, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, gd, H, A, ge, dt, gf, gg, gh, gi, gj, bi, du, bj, dv int32
	var gk, dw, bk, dx, gl, gm, bl, dy, S, dz, gn, dA, bm, gp, dB, gq int32
	var gr, k, dC, gs, gt, gu, gv, dD, dE, dF, dG, bn, T, dH, gw, gx int32
	var gy, gz, gA, gB, gC, bo, dI, dJ, dK, gD, gE, dL, gF, gG, gH, dM int32
	var gI, gJ, dN, gK, gL, gM, aA, dO, gN, dP, gO, gP, aB, dQ, dR, bp int32
	var dS, dT, dU, aC, dV, dW, dX, dY, dZ, aD, d0, d1, d2, aE, d3, d4 int32
	var d5, d6, d7, d8, d9, l, n, s, aF, ea, eb, ec, t, bq, gQ, ed int32
	var ee, br, ef, ae, eg, bs, eh, af, ei, ag, bt, ej, ek, el, em, aG int32
	var en, eo, ep, eq, er, es, U, aH, aI, gR, gS, aJ, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, I, J int32
	var K, L, N, bu, u, B, eL, aK, eM, eN, eO, eP, eQ, eR, V, W int32
	var aL, eS, eT, aM, eU, eV, aN, eW, eX, gT, eY, eZ, e0, e1, gU, bv int32
	var gV, e2, e3 int32
	var bw, gW int64
	_, _ = gc, gS
	v = 0
	e4 = m.G0
	b = e4 - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch e5 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
		e2 = b
		e3 = v
	}
ay:
	m.G0 = e2 + 80
	return e3
R:
	gV = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	e2 = bv
	e3 = gV
	goto ay
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3821(m, l0)
	a = m.M
	bv = b
	goto R
b:
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		goto h
	}
	gU = m.G5
	*(*int32)(unsafe.Add(a, uint32(gU))) = e1 + 1
	goto h
S:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	goto b
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eU {
		goto m
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eV
	if eV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aN == 0 {
		goto n
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eW {
		goto n
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eX
	if eX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	gT = *(*int32)(unsafe.Add(a, uint32(V)+88))
	if gT == 0 {
		goto h
	}
	eY = m.G1
	Fn3993(m)
	a = m.M
	Fn3792(m, eY+91460, W, eY+969)
	a = m.M
	goto h
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == cV {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cW {
		goto p
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cX
	if cX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == cY {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c1 == a7 {
		d = a7
		goto az
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	d = f0
az:
	f1 = m.G64
	G = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = m.G65
	if d == G {
		goto r
	}
	j = *(*int32)(unsafe.Add(a, uint32(f2)))
	if d == j {
		goto r
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+84))
	if -1 < f4 {
		goto T
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if f5&64 == 0 {
		goto T
	}
	if G == 0 {
		goto aA
	}
	ad = 1
	if d == G {
		h = ad
		goto a
	}
	if d == j {
		h = ad
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a8 != 0 {
		goto aB
	}
	a9 = d
aC:
	if a9 == 0 {
		goto aD
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if c2 != G {
		a9 = c2
		goto aC
	}
	h = ad
a:
	aw = h
s:
	db = aw
aE:
	if db == 0 {
		goto aF
	}
r:
	dc = m.G1
	Fn3792(m, dc+91414, i, dc+969)
	a = m.M
	Fn3793(m, l1, b+68, b+64, b+72)
	a = m.M
	dd = m.Env.PyThreadState_Get(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto U
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if gb == R {
		goto U
	}
	gc = m.Env.PyException_SetTraceback(m, ay, R)
	a = m.M
U:
	az = *(*int32)(unsafe.Add(a, uint32(dd)+88))
	*(*int32)(unsafe.Add(a, uint32(dd)+88)) = ay
	if az == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	if ax == 0 {
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dg {
		goto u
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dh
	if dh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	di = 253
	dj = b + 72
	dk = b + 64
	dl = b + 68
	if R == 0 {
		I = l1
		J = dl
		K = dj
		L = di
		N = dk
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		I = l1
		J = dl
		K = dj
		L = di
		N = dk
		goto f
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	do = b + 72
	dp = b + 64
	dq = b + 68
	dr = 253
	if dn == 0 {
		eF = l1
		eG = dq
		eH = do
		eI = R
		eJ = dr
		eK = dp
		goto V
	}
	I = l1
	J = dq
	K = do
	L = dr
	N = dp
f:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	u = I
	B = L
i:
	eL = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = F
	if aK == 0 {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eM {
		goto v
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eN
	if eN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eO {
		goto w
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eP
	if eP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if g == 0 {
		V = u
		W = B
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		V = u
		W = B
		goto d
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		V = u
		W = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	V = u
	W = B
	goto d
W:
	Q = 0
	Fn3770(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn3770(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	Fn3770(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	fO = m.G71
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn3791(m, l1, fP)
	a = m.M
	if fQ != 0 {
		goto aG
	}
	a6 = 242
X:
	Fn3794(m, l1, cF, cK, cG)
	a = m.M
	i = a6
	F = cH
	f = cI
	g = cJ
	goto e
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cD {
		goto x
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cE
	if cE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bv = b
	goto R
Y:
	if Z == 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == cq {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
z:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == ct {
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cu {
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cv
	if cv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	if ab == cw {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	if aa == 0 {
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	if ac == 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cC
	if cC != 0 {
		goto b
	}
	eZ = ac
	goto S
Z:
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b0 == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b1 + 1
aJ:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fr = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gW = *(*int64)(unsafe.Add(a, uint32(c)+36))
	fw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fu
	fx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fx
	fy = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	if x == 0 {
		goto aK
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b2 + 1
aL:
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[85])))
	aX = m.Env.PyObject_VectorcallMethod(m, fA, b, int32(-2147483644), x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if aX != 0 {
		goto aM
	}
aK:
	i = 230
	F = o
	f = p
	g = q
	goto e
ax:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bw
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bw
	bY = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	if l2 != 0 {
		Z = aW
		aa = bV
		ab = bW
		ac = bX
		goto Y
	}
	cF = aW
	cG = bY
	cH = bV
	cI = bW
	cJ = bX
	cK = bZ
	goto W
aw:
	e6 = m.G5
	if l2 == e6 {
		goto aN
	}
	bx = 219
	if l2 == 0 {
		V = l1
		W = bx
		goto d
	}
	e7 = m.G1
	e8 = m.G10
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	m.Env.PyErr_SetString(m, e9, e7+64609)
	a = m.M
	V = l1
	W = bx
	goto d
aN:
	fa = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(fa)))
	if ah < 1073741824 {
		goto aO
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fb
	ai = c + 24
ac:
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aO = fe
aP:
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	if C == 0 {
		goto aQ
	}
	ff = m.G5
	if C != ff {
		goto aR
	}
aQ:
	bA = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bA != 0 {
		aO = bA
		goto aP
	}
	aP = 0
	o = aP
	p = aP
	q = aP
aS:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bE {
		r = aR
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bE + 1
	fh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = fh
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	fi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fj = m.G43
	if fi == fj {
		goto aU
	}
	D = r
	aj = b + 4
	w = bD
	ak = -2147483648
D:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	aT = Fn3797(m, D, aj, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	if w == bJ {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bM {
		goto ad
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bN
	if bN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if aT != 0 {
		goto aV
	}
	i = 227
	F = o
	f = p
	g = q
	goto e
aO:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(by))) = ah + 1
	bz = c + 24
	if ah == 1073741823 {
		ai = bz
		goto ac
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = ah + 2
	ai = bz
	goto ac
aR:
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bB + 1
aW:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bC + 1
aX:
	fg = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	o = C
	p = aQ
	q = fg
	goto aS
aU:
	O = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
aY:
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bG + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	aS = 1
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		D = P
		aj = b
		w = O
		ak = aS
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		D = P
		aj = b
		w = O
		ak = aS
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = P
	aj = b
	w = O
	ak = aS
	goto D
aV:
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aT
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto ae
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP
	if bP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ae:
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ + 1
a0:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	aV = m.Env.PyObject_VectorcallMethod(m, fl, b, int32(-2147483647), bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto af
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if aV == 0 {
		i = 228
		F = o
		f = p
		g = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fm = m.G31
	if X == fm {
		goto ag
	}
	fn = m.G30
	if X == fn {
		goto ag
	}
	fo = m.G5
	if X != fo {
		goto a1
	}
ag:
	fp = m.G31
	b0 = base.B2i32(X == fp)
	goto Z
a1:
	bU = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if 0 <= bU {
		b0 = bU
		goto Z
	}
	i = 229
	F = o
	f = p
	g = q
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a1 = fK
a2:
	z = *(*int32)(unsafe.Add(a, uint32(a1)))
	if z == 0 {
		goto a3
	}
	fL = m.G5
	if z != fL {
		goto a4
	}
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if ci != 0 {
		a1 = ci
		goto a2
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	am = Y
	an = Y
	a2 = Y
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	fN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cl = Fn3992(m, l0, fN, b+76)
	a = m.M
	if cl == 1 {
		goto aH
	}
	if cl != 0 {
		cF = am
		cG = an
		cH = o
		cI = p
		cJ = q
		cK = a2
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cm {
		goto ah
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cn
	if cn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Z = am
	aa = o
	ab = p
	ac = q
	goto Y
ai:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	goto g
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b9 + 1
a6:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	fF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fG = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fH
	if y == 0 {
		goto a7
	}
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ca + 1
a8:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[88])))
	aZ = m.Env.PyObject_VectorcallMethod(m, fJ, b, int32(-2147483645), y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto aj
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto ak
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if aZ != 0 {
		goto a9
	}
a7:
	i = 237
	F = o
	f = p
	g = q
	goto e
aM:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b7 {
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = b8
	if b8 == 0 {
		ch = aY
		goto ai
	}
	goto g
a9:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	cf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cf {
		goto g
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cg
	if cg != 0 {
		goto g
	}
	ch = a0
	goto ai
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cj + 1
ba:
	al = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ck {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ck + 1
bb:
	fM = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	am = al
	an = fM
	a2 = z
	goto a5
aG:
	cL = m.G1
	Fn3792(m, cL+91414, 242, cL+969)
	a = m.M
	Fn3793(m, l1, b+72, b+64, b+68)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM + 1
bc:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[89])))
	as = m.Env.PyObject_VectorcallMethod(m, fS, b, int32(-2147483647), cN)
	a = m.M
	Fn3770(m, ar)
	a = m.M
	if as == 0 {
		a6 = 244
		goto X
	}
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cO {
		goto al
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	fT = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < cQ {
		goto bd
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = cQ + 1
bd:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fV
	cR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cR {
		goto am
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cS
	if cS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
am:
	fW = m.Env.PyThreadState_Get(m)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3838(m, fW, fX, fY, fZ)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = 249
	goto X
V:
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	I = eF
	J = eG
	K = eH
	L = eJ
	N = eK
	goto f
aF:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gd = m.G71
	if ds == 0 {
		u = l1
		B = i
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	A = *(*int32)(unsafe.Add(a, uint32(gd)))
	if H == A {
		goto F
	}
	ge = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ge)+84))
	if dt&67108864 == 0 {
		goto be
	}
	gf = Fn3811(m, H, A)
	a = m.M
	bl = gf
an:
	if bl == 0 {
		u = l1
		B = i
		goto i
	}
F:
	dy = m.G1
	Fn3792(m, dy+91414, i, dy+969)
	a = m.M
	Fn3793(m, l1, b+72, b+64, b+68)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dz + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	gn = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[90])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gp = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dB == 0 {
		goto bg
	}
	gq = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, bm, dA)
	a = m.M
	k = gq
bh:
	dC = 255
	if k != 0 {
		goto bi
	}
	l = 0
	n = dC
c:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	if l == aF {
		goto G
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	ec = *(*int32)(unsafe.Add(a, uint32(s)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ec)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = bq
	if t == bq {
		goto bj
	}
	gQ = m.G5
	if t != gQ {
		goto bk
	}
bj:
	if t == 0 {
		goto H
	}
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto H
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	eh = 0
	af = eh
	ei = bq
	ag = eh
bl:
	Fn3793(m, s, b+52, b+56, b+60)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ej {
		goto ao
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ek
	if ek != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ao:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = el
	em = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = ei
	if aG == el {
		goto I
	}
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	if af == 0 {
		goto J
	}
	ep = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ep {
		goto J
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eq
	if eq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
J:
	if ag == 0 {
		goto K
	}
	er = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < er {
		goto K
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = es
	if es != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aI == 0 {
		goto ap
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if gR == U {
		goto ap
	}
	gS = m.Env.PyException_SetTraceback(m, aI, U)
	a = m.M
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = aI
	if aJ == 0 {
		goto L
	}
	et = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < et {
		goto L
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eu
	if eu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	if aH == 0 {
		goto M
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		goto M
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	ex = b + 60
	ey = b + 56
	ez = b + 52
	if U == 0 {
		I = s
		J = ez
		K = ex
		L = n
		N = ey
		goto f
	}
	eA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eA {
		I = s
		J = ez
		K = ex
		L = n
		N = ey
		goto f
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	eC = b + 60
	eD = b + 56
	eE = b + 52
	if eB != 0 {
		I = s
		J = eE
		K = eC
		L = n
		N = eD
		goto f
	}
	eF = s
	eG = eE
	eH = eC
	eI = U
	eJ = n
	eK = eD
	goto V
T:
	f9 = m.Env.PyErr_GivenExceptionMatches(m, d, G)
	a = m.M
	if f9 != 0 {
		goto r
	}
	ga = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	db = ga
	goto aE
aA:
	c6 = 1
	if d == j {
		h = c6
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if be == 0 {
		goto bm
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= c7 {
		goto bn
	}
	aw = 0
	goto s
aD:
	f6 = m.G14
	if G == f6 {
		h = ad
		goto a
	}
	bd = d
bo:
	if bd == 0 {
		goto bp
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bd)+128))
	if c5 != j {
		bd = c5
		goto bo
	}
	h = ad
	goto a
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if !(1 <= c3) {
		aw = 0
		goto s
	}
	ba = a8 + 16
	bb = c3 + -1
bq:
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = base.B2i32(c4 == G) | base.B2i32(c4 == j)
	if bc != 0 {
		h = bc
		goto a
	}
	if bb != 0 {
		ba = ba + 4
		bb = bb + -1
		goto bq
	}
	h = bc
	goto a
bp:
	f7 = m.G14
	aw = base.B2i32(j == f7)
	goto s
bm:
	bh = d
br:
	if bh == 0 {
		goto bs
	}
	da = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if da != j {
		bh = da
		goto br
	}
	h = c6
	goto a
bn:
	bf = be + 16
	bg = c7 + -1
bt:
	c8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	c9 = base.B2i32(c8 == j)
	if c8 == j {
		h = c9
		goto a
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto bt
	}
	h = c9
	goto a
bs:
	f8 = m.G14
	h = base.B2i32(j == f8)
	goto a
be:
	gg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+84))
	if -1 < gh {
		goto j
	}
	if -1 < dt {
		goto j
	}
	gi = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if gi&1073741824 == 0 {
		goto j
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if gj&64 == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if bi == 0 {
		goto bu
	}
	du = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if du < 1 {
		u = l1
		B = i
		goto i
	}
	bj = bi + 16
	dv = du
bv:
	gk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if gk == A {
		goto F
	}
	dw = dv + -1
	if dw == 0 {
		u = l1
		B = i
		goto i
	}
	bj = bj + 4
	dv = dw
	goto bv
j:
	gm = m.Env.PyErr_GivenExceptionMatches(m, H, A)
	a = m.M
	bl = gm
	goto an
bu:
	bk = H
bw:
	if bk == 0 {
		goto bx
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bk)+128))
	if dx != A {
		bk = dx
		goto bw
	}
	goto F
bx:
	gl = m.G14
	bl = base.B2i32(A == gl)
	goto an
bg:
	gr = m.Env.PyObject_GetAttr(m, bm, dA)
	a = m.M
	k = gr
	goto bh
bi:
	gs = m.G31
	if k == gs {
		goto aq
	}
	gt = m.G30
	if k == gt {
		goto aq
	}
	gu = m.G5
	if k != gu {
		goto by
	}
aq:
	gv = m.G31
	dE = base.B2i32(k == gv)
bz:
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	if dE == 0 {
		goto k
	}
	bn = 257
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto bA
	}
	l = 0
	n = bn
	goto c
by:
	dD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if dD < 0 {
		l = k
		n = dC
		goto c
	}
	dE = dD
	goto bz
k:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
as:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dU
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == dU {
		goto N
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		goto at
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dZ
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == dZ {
		goto O
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d0 {
		goto O
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d1
	if d1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = F
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	if aE == d3 {
		goto P
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d4 {
		goto P
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d5
	if d5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	if f == 0 {
		goto Q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto Q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	if d7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if g == 0 {
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		goto b
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 == 0 {
		eZ = g
		goto S
	}
	goto b
bA:
	dH = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[91])))
	gx = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[92])))
	gy = m.Env.PyDict_SetItem(m, T, gw, gx)
	a = m.M
	if gy < 0 {
		l = T
		n = bn
		goto c
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[93])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gC = m.Env.PyDict_SetItem(m, T, gA, gB)
	a = m.M
	if gC < 0 {
		l = T
		n = bn
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	dI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
au:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gD = m.G5
	if dK == gD {
		goto bB
	}
	gE = m.G1
	dL = 0
	gF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[94])))
	gH = m.Env.PyObject_SetItem(m, gF, gG, dK)
	a = m.M
	if !(dL <= gH) {
		l = dL
		n = 262
		goto c
	}
bB:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gI = m.G5
	if dM == gI {
		goto bC
	}
	gJ = m.G1
	dN = 0
	gK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[95])))
	gM = m.Env.PyObject_SetItem(m, gK, gL, dM)
	a = m.M
	if !(dN <= gM) {
		l = dN
		n = 264
		goto c
	}
bC:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dO + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	gN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gN
	dP = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[96])))
	aB = m.Env.PyObject_VectorcallMethod(m, gP, b, int32(-2147483646), dP)
	a = m.M
	Fn3770(m, aA)
	a = m.M
	if aB == 0 {
		l = dP
		n = 265
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto k
bk:
	br = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ef {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ef + 1
bE:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ae != 0 {
		goto bF
	}
	bs = 0
av:
	af = br
	ei = t
	ag = bs
	goto bl
bF:
	eg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eg {
		bs = ae
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eg + 1
	bs = ae
	goto av
}
func Fn4677(m *base.Module) int32 {
	a := m.M
	var bG, b, ar, c, S, bH, bI, bJ, bK, bL, as, j, bM, bN, bO, bP int32
	var at, bQ, bR, bS, bT, au, s, bU, bV, bW, bX, bY, bZ, b0, av, e int32
	var b1, b2, b3, b4, b5, b6, b7, b8, aw, b9, ca, cb, cc, cd, ce, cf int32
	var ax, T, cg, ch, ci, cj, ck, ay, k, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, az, U, cu, cv, cw, cx, cy, aA, t, cz, cA, cB, cC, cD int32
	var cE, cF, aB, aC, ao, cG, cH, cI, cJ, aD, l, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, aE, V, cT, cU, cV, cW, cX, aF, n, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, aG, W, c7, c8, c9, da, db, aH, E, dc int32
	var dd, de, df, dg, dh, aI, X, di, dj, dk, dl, dm, aJ, Y, dn, do int32
	var dp, dq, dr, aK, o, ds, dt, du, dv, dw, dx, dy, dz, aL, Z, dA int32
	var dB, dC, dD, dE, aM, u, dF, dG, dH, dI, dJ, dK, dL, aN, h, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, aO, F, dW, dX, dY, dZ, d0 int32
	var d1, aP, aa, d2, d3, d4, d5, d6, aQ, ab, d7, d8, d9, ea, eb, aR int32
	var ac, ec, ed, ee, ef, eg, aS, ad, eh, ei, ej, ek, el, aT, G, em int32
	var en, eo, ep, eq, er, aU, H, es, et, eu, ev, ew, ex, aV, I, ey int32
	var ez, eA, eB, eC, eD, aW, J, eE, eF, eG, eH, eI, eJ, aX, v, eK int32
	var eL, eM, eN, eO, eP, eQ, aY, K, eR, eS, eT, eU, eV, eW, aZ, ae int32
	var eX, eY, eZ, e0, e1, a0, af, e2, e3, e4, e5, e6, a1, w, e7, e8 int32
	var e9, fa, fb, fc, fd, a2, L, fe, ff, fg, fh, fi, fj, a3, i, fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, a4, x, fu, fv, fw, fx, fy int32
	var fz, fA, a5, y, fB, fC, fD, fE, fF, fG, fH, a6, N, fI, fJ, fK int32
	var fL, fM, fN, a7, g, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var a8, ag, fZ, f0, f1, f2, f3, a9, ah, f4, f5, f6, f7, f8, ba, ai int32
	var f9, ga, gb, gc, gd, bb, O, ge, gf, gg, gh, gi, gj, bc, P, gk int32
	var gl, gm, gn, gp, gq, bd, Q, gr, gs, gt, gu, gv, gw, be, p, gx int32
	var gy, gz, bf, gA, gB, gC, gD, bg, z, gE, gF, gG, gH, gI, gJ, gK int32
	var bh, q, gL, gM, gN, gO, gP, gQ, gR, gS, bi, A, gT, gU, gV, gW int32
	var gX, gY, gZ, bj, d, g0, g1, g2, g3, g4, bk, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, he, hf, bl, f, hg, hh, hi, hj, hk, bm, bn, bo int32
	var hl, hm, hn, ho, bp, r, hp, hq, hr, bq, hs, ht, hu, hv, br, R int32
	var hw, bs, hx, hy, hz, hA, bt, aj, hB, hC, hD, hE, hF, bu, ak, hG int32
	var hH, hI, hJ, hK, bv, B, hL, hM, hN, hO, hP, hQ, hR, bw, C, hS int32
	var hT, hU, hV, hW, hX, hY, bx, D, hZ, h0, h1, h2, h3, h4, h5, by int32
	var al, h6, h7, h8, h9, ia, bz, am, ib, ic, id, ie, ig, bA, bB, bC int32
	var ap, bD, aq, bE, bF, an int32
	bG = m.G0
	b = bG - 320
	m.G0 = b
	ar = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		an = ar
		goto b
	}
	S = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	bK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[100])))
	bL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[101])))
	as = Fn4710(m, b+252, b+256, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[102]))) = as
	if as == 0 {
		goto a
	}
	j = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bP
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = at
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	au = Fn4710(m, b+248, b+256, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110]))) = au
	if au == 0 {
		goto a
	}
	s = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	av = Fn4710(m, b+244, b+256, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b8
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aw
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	ax = Fn4710(m, b+240, b+256, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = ax
	if ax == 0 {
		goto a
	}
	T = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	cj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[121])))
	ck = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[128])))
	ay = Fn4710(m, b+236, b+256, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[129]))) = ay
	if ay == 0 {
		goto a
	}
	k = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	az = Fn4710(m, b+232, b+256, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133]))) = az
	if az == 0 {
		goto a
	}
	U = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[136])))
	cy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[137])))
	aA = Fn4710(m, b+228, b+256, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138]))) = aA
	if aA == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[141])))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[142])))
	aB = Fn4710(m, b+224, b+256, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143]))) = aB
	if aB == 0 {
		goto a
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aC
	ao = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[99])))
	cI = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[145])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[146])))
	aD = Fn4710(m, b+220, b+256, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[147]))) = aD
	if aD == aC {
		goto a
	}
	l = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	cR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	cS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	aE = Fn4710(m, b+216, b+256, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155]))) = aE
	if aE == 0 {
		goto a
	}
	V = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	cW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[158])))
	cX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[159])))
	aF = Fn4710(m, b+212, b+256, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[160]))) = aF
	if aF == 0 {
		goto a
	}
	n = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164])))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[165])))
	aG = Fn4710(m, b+208, b+256, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166]))) = aG
	if aG == 0 {
		goto a
	}
	W = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	da = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[169])))
	db = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[170])))
	aH = Fn4710(m, b+204, b+256, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[171]))) = aH
	if aH == 0 {
		goto a
	}
	E = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = de
	df = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[174])))
	aI = Fn4710(m, b+200, b+256, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[175]))) = aI
	if aI == 0 {
		goto a
	}
	X = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	dl = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[178])))
	dm = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[179])))
	aJ = Fn4710(m, b+196, b+256, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[180]))) = aJ
	if aJ == 0 {
		goto a
	}
	Y = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	dq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[182])))
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[183])))
	aK = Fn4710(m, b+192, b+256, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[184]))) = aK
	if aK == 0 {
		goto a
	}
	o = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	dy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189])))
	dz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[190])))
	aL = Fn4710(m, b+188, b+256, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191]))) = aL
	if aL == 0 {
		goto a
	}
	Z = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[193])))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[194])))
	aM = Fn4710(m, b+184, b+256, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[195]))) = aM
	if aM == 0 {
		goto a
	}
	u = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199])))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200])))
	aN = Fn4710(m, b+180, b+256, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[201]))) = aN
	if aN == 0 {
		goto a
	}
	h = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	dV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	aO = Fn4710(m, b+176, b+256, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207]))) = aO
	if aO == 0 {
		goto a
	}
	F = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	d0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[209])))
	d1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[210])))
	aP = Fn4710(m, b+172, b+256, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[211]))) = aP
	if aP == 0 {
		goto a
	}
	aa = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[99])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[213])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[214])))
	aQ = Fn4710(m, b+168, b+256, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[215]))) = aQ
	if aQ == 0 {
		goto a
	}
	ab = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	ea = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[217])))
	eb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[218])))
	aR = Fn4710(m, b+164, b+256, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[219]))) = aR
	if aR == 0 {
		goto a
	}
	ac = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[99])))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[221])))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[218])))
	aS = Fn4710(m, b+160, b+256, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[222]))) = aS
	if aS == 0 {
		goto a
	}
	ad = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[99])))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[224])))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[218])))
	aT = Fn4710(m, b+156, b+256, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[225]))) = aT
	if aT == 0 {
		goto a
	}
	G = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = em
	en = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	eq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[228])))
	er = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[229])))
	aU = Fn4710(m, b+152, b+256, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[230]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = es
	et = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[232])))
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[233])))
	aV = Fn4710(m, b+148, b+256, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[234]))) = aV
	if aV == 0 {
		goto a
	}
	I = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	eC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[237])))
	eD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[233])))
	aW = Fn4710(m, b+144, b+256, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[238]))) = aW
	if aW == 0 {
		goto a
	}
	J = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	eI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[241])))
	eJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[242])))
	aX = Fn4710(m, b+140, b+256, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[243]))) = aX
	if aX == 0 {
		goto a
	}
	v = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	eP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[246])))
	eQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[247])))
	aY = Fn4710(m, b+136, b+256, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[248]))) = aY
	if aY == 0 {
		goto a
	}
	K = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	eV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[251])))
	eW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[252])))
	aZ = Fn4710(m, b+132, b+256, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[253]))) = aZ
	if aZ == 0 {
		goto a
	}
	ae = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[99])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[255])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[256])))
	a0 = Fn4710(m, b+128, b+256, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[257]))) = a0
	if a0 == 0 {
		goto a
	}
	af = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[99])))
	e5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[259])))
	e6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[260])))
	a1 = Fn4710(m, b+124, b+256, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[261]))) = a1
	if a1 == 0 {
		goto a
	}
	w = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[265])))
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[266])))
	a2 = Fn4710(m, b+120, b+256, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[267]))) = a2
	if a2 == 0 {
		goto a
	}
	L = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	fi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[269])))
	fj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[270])))
	a3 = Fn4710(m, b+116, b+256, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[271]))) = a3
	if a3 == 0 {
		goto a
	}
	i = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	fs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	ft = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	a4 = Fn4710(m, b+112, b+256, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277]))) = a4
	if a4 == 0 {
		goto a
	}
	x = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	fz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[279])))
	fA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[280])))
	a5 = Fn4710(m, b+108, b+256, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[281]))) = a5
	if a5 == 0 {
		goto a
	}
	y = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[283])))
	fH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[284])))
	a6 = Fn4710(m, b+104, b+256, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[285]))) = a6
	if a6 == 0 {
		goto a
	}
	N = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	fM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[288])))
	fN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[289])))
	a7 = Fn4710(m, b+100, b+256, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[290]))) = a7
	if a7 == 0 {
		goto a
	}
	g = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fY
	a8 = Fn4710(m, b+96, b+256, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296]))) = a8
	if a8 == 0 {
		goto a
	}
	ag = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[298])))
	f3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[299])))
	a9 = Fn4710(m, b+92, b+256, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[300]))) = a9
	if a9 == 0 {
		goto a
	}
	ah = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[302])))
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[299])))
	ba = Fn4710(m, b+88, b+256, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[303]))) = ba
	if ba == 0 {
		goto a
	}
	ai = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[99])))
	gc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[305])))
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[306])))
	bb = Fn4710(m, b+84, b+256, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[307]))) = bb
	if bb == 0 {
		goto a
	}
	O = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	gi = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[309])))
	gj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[310])))
	bc = Fn4710(m, b+80, b+256, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[311]))) = bc
	if bc == 0 {
		goto a
	}
	P = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	gp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[313])))
	gq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[314])))
	bd = Fn4710(m, b+76, b+256, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[315]))) = bd
	if bd == 0 {
		goto a
	}
	Q = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	gv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[317])))
	gw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[318])))
	be = Fn4710(m, b+72, b+256, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[319]))) = be
	if be == 0 {
		goto a
	}
	p = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gz
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bf
	gA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	gC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[323])))
	gD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[324])))
	bg = Fn4710(m, b+68, b+256, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[325]))) = bg
	if bg == 0 {
		goto a
	}
	z = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205])))
	gK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[328])))
	bh = Fn4710(m, b+64, b+256, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[329]))) = bh
	if bh == 0 {
		goto a
	}
	q = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	gR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[251])))
	gS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[333])))
	bi = Fn4710(m, b+60, b+256, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[334]))) = bi
	if bi == 0 {
		goto a
	}
	A = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	gY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[336])))
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[337])))
	bj = Fn4710(m, b+56, b+256, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[338]))) = bj
	if bj == 0 {
		goto a
	}
	d = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g4
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bk
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	he = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[347])))
	hf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[348])))
	bl = Fn4710(m, b+52, b+256, hd, he, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[349]))) = bl
	if bl == 0 {
		goto a
	}
	f = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hk
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bo
	hl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	hn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[351])))
	ho = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[352])))
	bp = Fn4710(m, b+48, b+256, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[353]))) = bp
	if bp == 0 {
		goto a
	}
	r = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hr
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bq
	hs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	hu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[355])))
	hv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[356])))
	br = Fn4710(m, b+44, b+256, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[357]))) = br
	if br == 0 {
		goto a
	}
	R = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hw
	bs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bs
	hx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	hz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[360])))
	hA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[361])))
	bt = Fn4710(m, b+40, b+256, hy, hz, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[362]))) = bt
	if bt == 0 {
		goto a
	}
	aj = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[99])))
	hE = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[365])))
	hF = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[366])))
	bu = Fn4710(m, b+36, b+256, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[367]))) = bu
	if bu == 0 {
		goto a
	}
	ak = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[369])))
	hK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[370])))
	bv = Fn4710(m, b+32, b+256, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[371]))) = bv
	if bv == 0 {
		goto a
	}
	B = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	hQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[373])))
	hR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[374])))
	bw = Fn4710(m, b+28, b+256, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[375]))) = bw
	if bw == 0 {
		goto a
	}
	C = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	hX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[377])))
	hY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[378])))
	bx = Fn4710(m, b+24, b+256, hW, hX, hY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[379]))) = bx
	if bx == 0 {
		goto a
	}
	D = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	h4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[381])))
	h5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[382])))
	by = Fn4710(m, b+20, b+256, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[383]))) = by
	if by == 0 {
		goto a
	}
	al = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[99])))
	h9 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[385])))
	ia = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[386])))
	bz = Fn4710(m, b+16, b+256, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[387]))) = bz
	if bz == 0 {
		goto a
	}
	am = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	ie = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[389])))
	ig = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[390])))
	bA = Fn4710(m, b+12, b+256, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[391]))) = bA
	if bA == 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		an = 0
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	ap = 0
	if bC == ap {
		bF = ap
		goto c
	}
	an = ap
b:
	m.G0 = b + 320
	return an
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = bF
	goto b
a:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		an = ar
		goto b
	}
	aq = -1
	bE = bD + aq
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		an = aq
		goto b
	}
	bF = aq
	goto c
}
func Fn5634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, fK, b, d, fL, fM, bk, b7, fN, fO, fP, aQ, fQ, bl, P, fR int32
	var b8, bm, b9, bn, ca, fS, ai, aj, ak, cb, fT, bo, fU, av, cc, cd int32
	var fV, fW, fX, ce, n, fY, cf, fZ, cg, f0, f1, aw, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, f2, bp, Q, f3, cs, bq, ct, br, cu int32
	var f4, al, o, p, R, cv, cw, f5, f6, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, f7, bs, S, f8, cH, bt, cI, bu, cJ, f9, am, q, r int32
	var cK, cL, ga, bv, gb, ax, cM, cN, gc, gd, ge, bw, A, aR, cO, an int32
	var cP, ao, cQ, s, c, cR, gf, bx, gg, ay, cS, cT, gh, gi, gj, cU int32
	var t, gk, cV, gl, cW, gm, gn, e, cX, cY, gp, by, T, gq, gr, gs int32
	var az, bz, bA, cZ, c0, bB, bC, c1, bD, gt, bE, c2, gu, c3, bF, c4 int32
	var bG, bH, c5, c6, bI, c7, gv, f, aS, gw, gx, aA, c8, c9, da, gy int32
	var gz, aT, db, dc, dd, de, df, dg, U, aU, gA, bJ, gB, aB, dh, di int32
	var gC, gD, gE, dj, u, gF, dk, gG, dl, gH, gI, v, bK, dm, dn, gJ int32
	var gK, aC, aD, do, dp, bL, dq, dr, V, B, aV, aW, gL, gM, ds, gN int32
	var dt, du, dv, dw, aE, aX, dx, dy, dz, bM, bN, C, D, E, dA, aY int32
	var dB, dC, dD, dE, aF, dF, dG, W, gO, dH, gP, dI, gQ, gR, g, dJ int32
	var dK, gS, gT, ap, aq, dL, dM, bO, dN, dO, aZ, a0, F, X, gU, dP int32
	var G, dQ, dR, dS, dT, gV, dU, gW, dV, gX, gY, bP, dW, dX, bQ, dY int32
	var dZ, d0, d1, d2, d3, aG, gZ, g0, g1, g2, d4, d5, d6, bR, d7, d8 int32
	var bS, d9, ea, eb, ec, ed, bT, ar, g3, g4, g5, g6, ee, ef, eg, g7 int32
	var a1, bU, eh, g8, g9, ei, ej, ek, Y, el, bV, ha, hb, a2, em, en int32
	var Z, eo, hc, ep, hd, he, hf, hg, hh, eq, hi, hj, hk, er, aH, es int32
	var et, eu, ev, ew, hl, ex, ey, a3, ez, eA, hm, bW, eB, a4, eC, eD int32
	var eE, a5, eF, eG, H, a6, eH, eI, eJ, eK, hn, a7, aa, I, ho, eL int32
	var hp, hq, hr, hs, ht, bX, eM, bY, eN, hu, eO, bZ, eP, hv, hw, b0 int32
	var a8, hx, b1, hy, aI, eQ, eR, hz, hA, hB, eS, w, hC, eT, hD, eU int32
	var hE, hF, x, b2, eV, eW, hG, hH, aJ, aK, eX, eY, b3, eZ, e0, ab int32
	var J, a9, ba, hI, hJ, e1, hK, e2, e3, e4, e5, aL, bb, e6, e7, y int32
	var z, e8, bc, e9, fa, fb, fc, fd, fe, ff, fg, bd, hL, hM, hN, b4 int32
	var as, hO, K, hP, fh, hQ, fi, hR, hS, h, fj, fk, hT, hU, at, aM int32
	var fl, fm, b5, fn, fo, ac, be, bf, aN, hV, hW, aO, fp, fq, b6, au int32
	var fr, fs, ad, ae, af, ag, ft, i, j, k, l, bg, fu, fv, L, N int32
	var O, aP, bh, fw, fx, bi, fy, fz, fA, fB, fC, fD, fE, fF, bj, fG int32
	var fH, hX, fI, hY, fJ int32
	_ = gz
	ah = 0
	fK = m.G0
	b = fK - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fL {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
		fJ = ah
	}
aM:
	m.G0 = b + 64
	return fJ
Y:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fJ = hY
	goto aM
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5467(m, l0)
	a = m.M
	goto Y
g:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bh == 0 {
		goto l
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fw {
		goto l
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fx
	if fx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
l:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bi == 0 {
		goto m
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fy {
		goto m
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fz
	if fz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
m:
	if N == 0 {
		goto n
	}
	fA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fA {
		goto n
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fB
	if fB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if L == 0 {
		goto o
	}
	fC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fC {
		goto o
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fD
	if fD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	if O == 0 {
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fE {
		goto p
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fF
	if fF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bj == 0 {
		goto q
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fG {
		goto q
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fH
	if fH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
q:
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hX == 0 {
		goto c
	}
	fI = m.G1
	Fn5612(m)
	a = m.M
	Fn5456(m, fI+56815, aP, fI+939)
	a = m.M
	goto c
d:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bg == 0 {
		L = i
		N = j
		O = k
		aP = l
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fu {
		L = i
		N = j
		O = k
		aP = l
		goto g
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fv
	if fv != 0 {
		L = i
		N = j
		O = k
		aP = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	L = i
	N = j
	O = k
	aP = l
	goto g
e:
	ft = 0
	i = ft
	j = ft
	k = af
	l = ag
	goto d
Z:
	Fn5428(m, fg)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	Fn5428(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	hL = m.G4
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = Fn5584(m, l1, hM)
	a = m.M
	if hN != 0 {
		goto aN
	}
	ad = 0
	ae = 357
f:
	Fn5585(m, l1, aj, ai, ak)
	a = m.M
	i = bd
	j = 0
	k = ad
	l = ae
	goto d
aa:
	fg = 0
	goto Z
h:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eB
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a4 == eB {
		goto r
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eC {
		goto r
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eD
	if eD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eE
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a5 == eE {
		goto s
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eF {
		goto s
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eG
	if eG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
s:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a6 == H {
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eH {
		goto t
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eI
	if eI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	hn = m.G63
	a7 = 366
	if eK == eJ {
		y = H
		z = a7
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	I = *(*int32)(unsafe.Add(a, uint32(hn)))
	if aa == I {
		goto u
	}
	ho = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ho)+84))
	if eL&67108864 == 0 {
		goto aO
	}
	hp = Fn5582(m, aa, I)
	a = m.M
	b0 = hp
ab:
	if b0 == 0 {
		y = H
		z = a7
		goto b
	}
u:
	a8 = m.G1
	Fn5456(m, a8+56716, 366, a8+939)
	a = m.M
	Fn5593(m, l1, b+44, b+48, b+56)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[392])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[393])))
	hy = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, hx, b1, hy)
	a = m.M
	if aI == 0 {
		goto aP
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eQ {
		w = aI
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eQ + 1
	w = aI
ac:
	hC = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[394])))
	hD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if eU == 0 {
		goto aQ
	}
	hE = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, w, eT)
	a = m.M
	x = hE
aR:
	b2 = 368
	if x != 0 {
		goto aS
	}
	y = w
	z = b2
b:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = am
	if bc == 0 {
		goto v
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e9 {
		goto v
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fa
	if fa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fb {
		goto w
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fc
	if fc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	fd = 0
	if q == fd {
		goto x
	}
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fe {
		goto x
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ff
	if ff != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	i = 0
	j = y
	k = fd
	l = z
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	goto c
ad:
	gO = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[395])))
	gP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if dI == 0 {
		goto aT
	}
	gQ = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, W, dH)
	a = m.M
	g = gQ
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto h
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dJ {
		goto ae
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dK
	if dK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gT = m.G43
	if gS == gT {
		goto aV
	}
	aZ = -2147483647
	a0 = aQ
	F = 0
	X = g
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	gU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gU
	dP = 0
	G = Fn5445(m, X, a0, aZ, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	if F == dP {
		goto A
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto A
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	if dR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dS {
		goto af
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dT
	if dT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	if G == 0 {
		goto h
	}
	gV = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[396])))
	gW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dV == 0 {
		goto aW
	}
	gX = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, G, dU)
	a = m.M
	bP = gX
aX:
	if bP == 0 {
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dW {
		goto ag
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dX
	if dX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bP
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bQ
	if r == bQ {
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dZ
	if dZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if am == 0 {
		goto C
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d0 {
		goto C
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d1
	if d1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	if q == 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d2 {
		goto D
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d3
	if d3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gZ = m.G31
	if aG == gZ {
		goto ah
	}
	g0 = m.G30
	if aG == g0 {
		goto ah
	}
	g1 = m.G5
	if aG != g1 {
		goto aY
	}
ah:
	g2 = m.G31
	d6 = base.B2i32(aG == g2)
aZ:
	if d6 == 0 {
		goto a0
	}
	bR = d + 12
	d7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if d8 < 1073741824 {
		eb = d7
		ec = bR
		ed = d8
		goto ai
	}
	bT = bR
aj:
	ar = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	g3 = m.G31
	if ar == g3 {
		goto ak
	}
	g4 = m.G30
	if ar == g4 {
		goto ak
	}
	g5 = m.G5
	if ar != g5 {
		goto a1
	}
ak:
	g6 = m.G31
	eg = base.B2i32(ar == g6)
a2:
	if eg != 0 {
		goto a3
	}
	g7 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[397])))
	eh = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eh {
		ei = bU
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eh + 1
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[397])))
	ei = g9
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ei
	if a1 == 0 {
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ej {
		goto c
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ek
	if ek != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto c
i:
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = al
	if aY == 0 {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	aF = 0
	if p == aF {
		i = C
		j = D
		k = aF
		l = E
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		i = C
		j = D
		k = aF
		l = E
		goto d
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		i = C
		j = D
		k = aF
		l = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = C
	j = D
	k = aF
	l = E
	goto d
G:
	C = bM
	D = 0
	E = bN
	goto i
al:
	bM = 0
	bN = 363
	goto G
am:
	C = 0
	D = U
	E = 364
	goto i
aL:
	if l2 != 0 {
		goto a5
	}
	af = 0
	ag = 376
	goto e
aK:
	fM = m.G5
	if l2 == fM {
		goto a6
	}
	bk = 0
	b7 = 355
	if l2 == bk {
		af = bk
		ag = b7
		goto e
	}
	fN = m.G1
	fO = m.G10
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	m.Env.PyErr_SetString(m, fP, fN+64609)
	a = m.M
	af = bk
	ag = b7
	goto e
a6:
	aQ = b + 4
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bl = fQ
a7:
	P = *(*int32)(unsafe.Add(a, uint32(bl)))
	if P == 0 {
		goto a8
	}
	fR = m.G5
	if P != fR {
		goto a9
	}
a8:
	b8 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if b8 != 0 {
		bl = b8
		goto a7
	}
	bm = 0
	ai = bm
	aj = bm
	ak = bm
ba:
	cb = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[392])))
	bo = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[398])))
	fU = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bo, fU)
	a = m.M
	if av == 0 {
		goto bb
	}
	cc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cc {
		n = av
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cc + 1
	n = av
an:
	fY = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[399])))
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cg == 0 {
		goto bc
	}
	f0 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, n, cf)
	a = m.M
	aw = f0
bd:
	if aw == 0 {
		fg = n
		goto Z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto ao
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cj {
		goto ap
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ck
	if ck != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cl
	if aj == cl {
		goto H
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cm {
		goto H
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cn
	if cn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if ai == 0 {
		goto I
	}
	co = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < co {
		goto I
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cp
	if cp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if ak == 0 {
		goto J
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		goto J
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr
	if cr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bp = f2
be:
	Q = *(*int32)(unsafe.Add(a, uint32(bp)))
	if Q == 0 {
		goto bf
	}
	f3 = m.G5
	if Q != f3 {
		goto bg
	}
bf:
	cs = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cs != 0 {
		bp = cs
		goto be
	}
	bq = 0
	al = bq
	o = bq
	p = bq
bh:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cv {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cv + 1
bi:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	cx = m.Env.PyObject_VectorcallMethod(m, f6, b, int32(-2147483647), cw)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cy {
		goto aq
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cz
	if cz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	if cx == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cx
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	if o == cA {
		goto K
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto K
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if al == 0 {
		goto L
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		goto L
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cE
	if cE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	if p == 0 {
		goto M
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto M
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bs = f7
bk:
	S = *(*int32)(unsafe.Add(a, uint32(bs)))
	if S == 0 {
		goto bl
	}
	f8 = m.G5
	if S != f8 {
		goto bm
	}
bl:
	cH = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if cH != 0 {
		bs = cH
		goto bk
	}
	bt = 0
	am = bt
	q = bt
	r = bt
bn:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cK
	cL = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[392])))
	bv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[398])))
	gb = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bv, gb)
	a = m.M
	if ax == cK {
		goto bo
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cM {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cM + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	W = ax
	goto ad
a9:
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b9 + 1
bq:
	bn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ca {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ca + 1
br:
	fS = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	ai = P
	aj = bn
	ak = fS
	goto ba
bb:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto bs
	}
	fV = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, cd, fW)
	a = m.M
	if fX == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	ce = Fn5459(m, bo)
	a = m.M
	if ce == 0 {
		goto aa
	}
	n = ce
	goto an
bc:
	f1 = m.Env.PyObject_GetAttr(m, n, cf)
	a = m.M
	aw = f1
	goto bd
bg:
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ct {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct + 1
bt:
	br = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cu {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cu + 1
bu:
	f4 = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	al = Q
	o = br
	p = f4
	goto bh
bj:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if A != 0 {
		goto bv
	}
	cO = 0
	s = cO
	c = cO
N:
	cR = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[392])))
	bx = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[401])))
	gg = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bx, gg)
	a = m.M
	if ay == 0 {
		goto bw
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cS {
		t = ay
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS + 1
	t = ay
ar:
	gk = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[402])))
	gl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if cW == 0 {
		goto bx
	}
	gm = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, t, cV)
	a = m.M
	e = gm
by:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e != 0 {
		goto bz
	}
	C = 0
	D = t
	E = 363
	goto i
bm:
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cI + 1
bA:
	bu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cJ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cJ + 1
bB:
	f9 = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	am = S
	q = f9
	r = bu
	goto bn
bo:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto as
	}
	gc = m.G11
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cN, gd)
	a = m.M
	if ge != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto h
as:
	bw = Fn5459(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	if bw != 0 {
		W = bw
		goto ad
	}
	goto h
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bv:
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cP + 1
bD:
	ao = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	if ao == 0 {
		s = 0
		c = an
		goto N
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		s = ao
		c = an
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ + 1
	s = ao
	c = an
	goto N
bw:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bE
	}
	gh = m.G11
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, cT, gi)
	a = m.M
	if gj == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cU = Fn5459(m, bx)
	a = m.M
	if cU == 0 {
		goto al
	}
	t = cU
	goto ar
bx:
	gn = m.Env.PyObject_GetAttr(m, t, cV)
	a = m.M
	e = gn
	goto by
bz:
	cX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cX {
		goto at
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cY
	if cY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	gp = m.G4
	by = 0
	if c == e {
		aA = by
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(gp)))
	if c == T {
		aA = by
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+84))
	if -1 < gr {
		goto au
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if gs&64 == 0 {
		goto au
	}
	if T == 0 {
		goto bF
	}
	az = 1
	if c == T {
		f = az
		goto a
	}
	if c == e {
		f = az
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bz != 0 {
		goto bG
	}
	bA = c
bH:
	if bA == 0 {
		goto bI
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if cZ != T {
		bA = cZ
		goto bH
	}
	f = az
a:
	aS = f
O:
	aA = base.B2i32(aS == 0)
j:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c8 {
		goto av
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c9
	if c9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
av:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	if A == da {
		goto aw
	}
	gy = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if gy == s {
		goto aw
	}
	gz = m.Env.PyException_SetTraceback(m, A, s)
	a = m.M
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = A
	if aT == 0 {
		goto P
	}
	db = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	if c == 0 {
		goto Q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto Q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if s == 0 {
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	if aA == U {
		goto bJ
	}
	C = 0
	D = U
	E = 362
	goto i
au:
	gw = m.Env.PyErr_GivenExceptionMatches(m, c, T)
	a = m.M
	if gw != 0 {
		aA = by
		goto j
	}
	gx = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	aA = base.B2i32(gx == 0)
	goto j
bF:
	c3 = 1
	if c == e {
		f = c3
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bF == 0 {
		goto bK
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if 1 <= c4 {
		goto bL
	}
	aS = 0
	goto O
bI:
	gt = m.G14
	if T == gt {
		f = az
		goto a
	}
	bE = c
bM:
	if bE == 0 {
		goto bN
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bE)+128))
	if c2 != e {
		bE = c2
		goto bM
	}
	f = az
	goto a
bG:
	c0 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if !(1 <= c0) {
		aS = 0
		goto O
	}
	bB = bz + 16
	bC = c0 + -1
bO:
	c1 = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = base.B2i32(c1 == T) | base.B2i32(c1 == e)
	if bD != 0 {
		f = bD
		goto a
	}
	if bC != 0 {
		bB = bB + 4
		bC = bC + -1
		goto bO
	}
	f = bD
	goto a
bN:
	gu = m.G14
	aS = base.B2i32(e == gu)
	goto O
bK:
	bI = c
bP:
	if bI == 0 {
		goto bQ
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bI)+128))
	if c7 != e {
		bI = c7
		goto bP
	}
	f = c3
	goto a
bL:
	bG = bF + 16
	bH = c4 + -1
bR:
	c5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	c6 = base.B2i32(c5 == e)
	if c5 == e {
		f = c6
		goto a
	}
	if bH != 0 {
		bG = bG + 4
		bH = bH + -1
		goto bR
	}
	f = c6
	goto a
bQ:
	gv = m.G14
	f = base.B2i32(e == gv)
	goto a
bJ:
	aU = m.G1
	Fn5456(m, aU+56716, 362, aU+939)
	a = m.M
	Fn5593(m, l1, b+52, b+56, b+48)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[392])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[393])))
	gB = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bJ, gB)
	a = m.M
	if aB == 0 {
		goto bS
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dh {
		u = aB
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dh + 1
	u = aB
ax:
	gF = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[394])))
	gG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dl == 0 {
		goto bT
	}
	gH = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, u, dk)
	a = m.M
	v = gH
bU:
	bK = 364
	if v == 0 {
		C = u
		D = U
		E = bK
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dm {
		goto ay
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dn
	if dn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gK = m.G43
	if gJ == gK {
		goto bV
	}
	V = v
	B = 0
	aV = aQ
	aW = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gM
	ds = 0
	gN = Fn5445(m, V, aV, aW, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gN
	if B == ds {
		goto T
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dt {
		goto T
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = du
	if du != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	dv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dv {
		goto az
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dw
	if dw != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
az:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aE != 0 {
		goto bW
	}
	bM = 0
	bN = bK
	goto G
bS:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bX
	}
	gC = m.G11
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, di, gD)
	a = m.M
	if gE == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dj = Fn5459(m, bJ)
	a = m.M
	if dj == 0 {
		goto am
	}
	u = dj
	goto ax
bT:
	gI = m.Env.PyObject_GetAttr(m, u, dk)
	a = m.M
	v = gI
	goto bU
bV:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < do {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = do + 1
bY:
	dp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dp {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dp + 1
bZ:
	bL = 2
	dq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dq {
		V = aC
		B = aD
		aV = b
		aW = bL
		goto S
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dr
	if dr != 0 {
		V = aC
		B = aD
		aV = b
		aW = bL
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	V = aC
	B = aD
	aV = b
	aW = bL
	goto S
bW:
	aX = 0
	Fn5446(m, aE, aX, aX, aX)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dx {
		goto aA
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dy
	if dy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bM = aX
	bN = bK
	goto G
a5:
	dz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dz {
		bW = l2
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dz + 1
	bW = l2
	goto y
aT:
	gR = m.Env.PyObject_GetAttr(m, W, dH)
	a = m.M
	g = gR
	goto aU
aV:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dL {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dL + 1
b0:
	dM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dM {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	bO = 2
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dN {
		aZ = bO
		a0 = b
		F = ap
		X = aq
		goto z
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dO
	if dO != 0 {
		aZ = bO
		a0 = b
		F = ap
		X = aq
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aZ = bO
	a0 = b
	F = ap
	X = aq
	goto z
aW:
	gY = m.Env.PyObject_GetAttr(m, G, dU)
	a = m.M
	bP = gY
	goto aX
aY:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto aZ
	}
	af = d4
	ag = 369
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 1
	bT = ec
	goto aj
a0:
	bS = d + 24
	d9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ea {
		bT = bS
		goto aj
	}
	eb = d9
	ec = bS
	ed = ea
	goto ai
a1:
	ee = 0
	ef = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if ee <= ef {
		eg = ef
		goto a2
	}
	af = ee
	ag = 370
	goto e
a3:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	el = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < el {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = el + 1
b2:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	a2 = m.Env.PyObject_VectorcallMethod(m, hb, b, int32(-2147483647), bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	em = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < em {
		goto aB
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = en
	if en != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if a2 == 0 {
		af = bV
		ag = 373
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a2
	Z = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	eo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eo {
		ep = a2
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eo + 1
	hc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ep = hc
b3:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = he
	hg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ep
	eq = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hi
	hk = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	er = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hk, b, int32(-2147483639), er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	es = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < es {
		goto aC
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = et
	if et != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if aH == 0 {
		af = er
		ag = 374
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aD:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ew
	hl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ex = Fn5611(m, l0, hl, b+60)
	a = m.M
	if ex == 1 {
		goto b4
	}
	if ex != 0 {
		ey = 0
		L = ey
		N = ew
		O = ey
		aP = 376
		goto g
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bW = hm
	goto y
b4:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a3 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ez {
		goto U
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eA
	if eA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto Y
aO:
	hq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+84))
	if -1 < hr {
		goto k
	}
	if -1 < eL {
		goto k
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if hs&1073741824 == 0 {
		goto k
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if ht&64 == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if bX == 0 {
		goto b5
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if eM < 1 {
		y = H
		z = a7
		goto b
	}
	bY = bX + 16
	eN = eM
b6:
	hu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hu == I {
		goto u
	}
	eO = eN + -1
	if eO == 0 {
		y = H
		z = a7
		goto b
	}
	bY = bY + 4
	eN = eO
	goto b6
k:
	hw = m.Env.PyErr_GivenExceptionMatches(m, aa, I)
	a = m.M
	b0 = hw
	goto ab
b5:
	bZ = aa
b7:
	if bZ == 0 {
		goto b8
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if eP != I {
		bZ = eP
		goto b7
	}
	goto u
b8:
	hv = m.G14
	b0 = base.B2i32(I == hv)
	goto ab
aP:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto aE
	}
	hz = m.G11
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, eR, hA)
	a = m.M
	if hB != 0 {
		goto b9
	}
	y = H
	z = 368
	goto b
aE:
	eS = Fn5459(m, b1)
	a = m.M
	if eS != 0 {
		w = eS
		goto ac
	}
	y = H
	z = 368
	goto b
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
aQ:
	hF = m.Env.PyObject_GetAttr(m, w, eT)
	a = m.M
	x = hF
	goto aR
aS:
	eV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	hG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hH = m.G43
	if hG == hH {
		goto ca
	}
	ab = x
	J = 0
	a9 = aQ
	ba = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hJ
	e1 = 0
	hK = Fn5445(m, ab, a9, ba, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hK
	if J == e1 {
		goto W
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e2 {
		goto W
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e3
	if e3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	e4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e4 {
		goto aG
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e5
	if e5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aG:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL != 0 {
		goto cb
	}
	y = 0
	z = b2
	goto b
ca:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eX {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eX + 1
cc:
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eY + 1
cd:
	b3 = 2
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eZ {
		ab = aJ
		J = aK
		a9 = b
		ba = b3
		goto V
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e0
	if e0 != 0 {
		ab = aJ
		J = aK
		a9 = b
		ba = b3
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ab = aJ
	J = aK
	a9 = b
	ba = b3
	goto V
cb:
	bb = 0
	Fn5446(m, aL, bb, bb, bb)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	y = bb
	z = b2
	goto b
aN:
	b4 = m.G1
	Fn5456(m, b4+56716, 357, b4+939)
	a = m.M
	Fn5593(m, l1, b+52, b+56, b+48)
	a = m.M
	as = 359
	hO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[393])))
	K = Fn5443(m, hO)
	a = m.M
	if K == 0 {
		ad = 0
		ae = as
		goto f
	}
	hP = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[394])))
	hQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if fi == 0 {
		goto ce
	}
	hR = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, K, fh)
	a = m.M
	h = hR
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		ad = K
		ae = as
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fj {
		goto aI
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fk
	if fk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	hT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hU = m.G43
	if hT == hU {
		goto cg
	}
	ac = h
	be = aQ
	bf = -2147483647
	aN = 0
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hW
	aO = Fn5445(m, ac, be, bf, 0)
	a = m.M
	Fn5428(m, aN)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fp {
		goto aJ
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fq
	if fq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b6
	if aO == b6 {
		ad = b6
		ae = as
		goto f
	}
	au = 0
	Fn5446(m, aO, au, au, au)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fr {
		ad = au
		ae = as
		goto f
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fs
	if fs != 0 {
		ad = au
		ae = as
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ad = au
	ae = as
	goto f
ce:
	hS = m.Env.PyObject_GetAttr(m, K, fh)
	a = m.M
	h = hS
	goto cf
cg:
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fl {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fl + 1
ch:
	fm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fm {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fm + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	b5 = 2
	fn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fn {
		ac = at
		be = b
		bf = b5
		aN = aM
		goto X
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fo
	if fo != 0 {
		ac = at
		be = b
		bf = b5
		aN = aM
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ac = at
	be = b
	bf = b5
	aN = aM
	goto X
}
func Fn7281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gk, b, cA, gl, bK, bL, cB, bM, cC, bN, gm, gn, cD, gp, cE, gq int32
	var cF, bO, gr, a4, gs, gt, gu, a5, cG, cH, a6, cI, bP, bQ, cJ, gv int32
	var cK, gw, cL, q, e, cM, bR, cN, gx, w, cO, gy, bS, gz, av, cP int32
	var ag, gA, cQ, cR, cS, gB, gC, gD, a7, cT, cU, cV, cW, gE, gF, gG int32
	var cX, R, cY, cZ, ah, c0, c1, c2, ai, gH, gI, d, gJ, gK, c3, gL int32
	var c4, gM, c5, gN, c6, c7, c8, c9, da, db, gO, gP, gQ, gR, a8, bT int32
	var bU, c, dc, gS, bV, gT, aw, dd, de, gU, gV, gW, df, x, gX, dg int32
	var gY, dh, gZ, g0, y, di, dj, dk, g1, g2, bW, bX, dl, dm, dn, do int32
	var ax, dp, dq, aj, dr, r, ds, dt, du, dv, ay, g3, dw, g4, g5, az int32
	var aA, dx, dy, bY, bZ, dz, dA, O, a9, S, ba, dB, dC, dD, dE, dF int32
	var dG, b0, dH, g6, g7, g8, dI, dJ, g9, dK, dL, ha, hb, hc, hd, s int32
	var dM, he, dN, hf, dO, hg, hh, dP, hi, hj, aB, aC, dQ, dR, b1, b2 int32
	var dS, dT, T, bb, aD, bc, dU, dV, dW, b3, dX, hk, hl, hm, P, dY int32
	var hn, dZ, ho, d0, hp, hq, z, hr, bd, d1, d2, hs, ht, b4, b5, d3 int32
	var d4, d5, d6, aE, b6, d7, d8, o, d9, ea, hu, aF, eb, hv, hw, hx int32
	var hy, ec, ed, hz, ee, ef, hA, hB, aG, aH, eg, eh, b7, b8, ei, ej int32
	var U, aI, be, bf, ek, el, em, hC, en, hD, hE, hF, t, eo, ep, hG int32
	var eq, hH, hI, aJ, aK, er, es, b9, ca, et, eu, V, bg, bh, aL, hJ int32
	var hK, ev, ew, ex, hL, ey, hM, hN, ez, n, hO, eA, hP, eB, hQ, hR int32
	var hS, hT, hU, eC, eD, hV, eE, eF, hW, hX, aM, aN, eG, eH, cb, cc int32
	var eI, eJ, W, aO, bi, bj, eK, eL, eM, eN, hY, eO, hZ, h0, h1, cd int32
	var A, h2, h3, h4, aP, eP, eQ, eR, eS, eT, h5, h6, ce, cf, eU, eV int32
	var eW, eX, cg, eY, aQ, eZ, aR, e0, e1, e2, e3, h7, ch, e4, h8, e5 int32
	var e6, ci, e7, p, u, h9, ia, e8, ib, e9, ic, id, ie, ig, B, ih int32
	var cj, bk, C, fa, fb, fc, ii, ij, fd, ik, fe, X, il, ak, ff, fg int32
	var fh, fi, im, fj, bl, fk, fl, fm, in, fn, io, ip, D, v, E, F int32
	var iq, fo, ir, ck, is, aS, fp, fq, it, iu, iv, fr, G, iw, ix, cl int32
	var cm, fs, ft, fu, fv, aT, fw, fx, al, fy, bm, fz, fA, fB, fC, fD int32
	var fE, iy, bn, cn, aU, co, cp, cq, cr, cs, ct, fF, fG, fH, fI, fJ int32
	var bo, am, Y, an, ao, ap, aq, ar, as, at, au, fK, fL, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, fM, fN, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var by, bz, bA, bB, bC, bD, bE, bF, fO, fP, Z, aa, ab, ac, ad, ae int32
	var af, bG, fQ, fR, fS, fT, fU, fV, fW, fX, fY, cu, cv, cw, cx, cy int32
	var cz, fZ, f0, bH, f, g, h, i, j, k, l, f1, H, Q, I, J int32
	var K, L, N, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, bI, gg, gh, bJ, gi, gj, a3 int32
	var iz int64
	_, _, _ = gu, gA, gD
	gk = m.G0
	b = gk - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cA = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gl
	iz = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iz
	if l3 == 0 {
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK < 0 {
		goto i
	}
	if bK == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 630
	gA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ay
	}
	cQ = ag + 5792
az:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	if l2 < 1 {
		goto aA
	}
	cR = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cR
	if l2 < 1 {
		goto aC
	}
	cS = ag + 24710
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	gB = m.G10
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, ag+98279, b)
	a = m.M
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 == 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cT {
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cU
	if cU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
j:
	cV = m.G1
	Fn7225(m, cV+625, 110, cV+772)
	a = m.M
	a3 = 0
e:
	m.G0 = b + 80
	return a3
b:
	if w == 0 {
		goto k
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f2 {
		goto k
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f3
	if f3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if J == 0 {
		goto l
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f4 {
		goto l
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f5
	if f5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if I == 0 {
		goto m
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f6 {
		goto m
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f7
	if f7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	if K == 0 {
		goto n
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f8 {
		goto n
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f9
	if f9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	if N == 0 {
		goto o
	}
	ga = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ga {
		goto o
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gb
	if gb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if L == 0 {
		goto p
	}
	gc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gc {
		goto p
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gd
	if gd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	ge = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ge {
		goto I
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gf
	if gf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bI == 0 {
		goto q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gg {
		goto q
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gh
	if gh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bJ == 0 {
		a3 = H
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gi {
		a3 = H
		goto e
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gj
	if gj != 0 {
		a3 = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	a3 = H
	goto e
a:
	f1 = m.G1
	Fn7225(m, f1+625, i, f1+772)
	a = m.M
	H = 0
	Q = f
	I = g
	J = h
	K = j
	L = k
	N = l
	goto b
J:
	bH = 0
	f = q
	g = bH
	h = bH
	i = fZ
	j = bH
	k = f0
	l = bH
	goto a
K:
	fZ = 118
	f0 = 0
	goto J
r:
	cY = 0
	cZ = m.Env.PySequence_Contains(m, R, w)
	a = m.M
	if cY <= cZ {
		goto aE
	}
	ah = 0
	am = q
	Y = R
	an = ah
	ao = ah
	ap = cY
	aq = 118
	ar = ah
	as = ah
	at = ah
	au = ah
f:
	fK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fK {
		goto L
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fL
	if fL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
L:
	if as == 0 {
		aV = am
		aW = an
		aX = ao
		aY = ap
		aZ = aq
		a0 = ar
		a1 = at
		a2 = au
		goto s
	}
	bp = am
	bq = an
	br = ao
	bs = ap
	bt = aq
	bu = ar
	bv = as
	bw = at
	bx = au
aF:
	fM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fM {
		aV = bp
		aW = bq
		aX = br
		aY = bs
		aZ = bt
		a0 = bu
		a1 = bw
		a2 = bx
		goto s
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fN
	if fN != 0 {
		aV = bp
		aW = bq
		aX = br
		aY = bs
		aZ = bt
		a0 = bu
		a1 = bw
		a2 = bx
		goto s
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aV = bp
	aW = bq
	aX = br
	aY = bs
	aZ = bt
	a0 = bu
	a1 = bw
	a2 = bx
s:
	if a0 == 0 {
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		ad = aZ
		ae = a1
		af = a2
		goto t
	}
	by = aV
	bz = aW
	bA = aX
	bB = aY
	bC = aZ
	bD = a0
	bE = a1
	bF = a2
aG:
	fO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fO {
		Z = by
		aa = bz
		ab = bA
		ac = bB
		ad = bC
		ae = bE
		af = bF
		goto t
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fP
	if fP != 0 {
		Z = by
		aa = bz
		ab = bA
		ac = bB
		ad = bC
		ae = bE
		af = bF
		goto t
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	Z = by
	aa = bz
	ab = bA
	ac = bB
	ad = bC
	ae = bE
	af = bF
t:
	bG = 0
	if ac == bG {
		f = Z
		g = aa
		h = ab
		i = ad
		j = bG
		k = ae
		l = af
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fQ {
		f = Z
		g = aa
		h = ab
		i = ad
		j = bG
		k = ae
		l = af
		goto a
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fR
	if fR != 0 {
		f = Z
		g = aa
		h = ab
		i = ad
		j = bG
		k = ae
		l = af
		goto a
	}
	fS = Z
	fT = aa
	fU = ab
	fV = ac
	fW = ad
	fX = ae
	fY = af
aH:
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
	cu = fS
	cv = fT
	cw = fU
	cx = fW
	cy = fX
	cz = fY
M:
	f = cu
	g = cv
	h = cw
	i = cx
	j = 0
	k = cy
	l = cz
	goto a
aI:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto aJ
	}
	gE = m.G11
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cW, gF)
	a = m.M
	if gG == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	cX = Fn7228(m, bS)
	a = m.M
	if cX == 0 {
		goto K
	}
	R = cX
	goto r
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cM + 1
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		w = bR
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
	gx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = gx
aL:
	cO = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[409])))
	bS = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[410])))
	gz = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bS, gz)
	a = m.M
	if av == 0 {
		goto aI
	}
	cP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cP {
		R = av
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cP + 1
	R = av
	goto r
F:
	switch l2 + -1 {
	case 0:
		bP = 0
		goto N
	case 1:
		goto aM
	default:
		goto ax
	}
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5 == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cG {
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cH
	if cH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto d
G:
	bN = 0
	gm = m.G1
	gn = Fn7273(m, l3, l1+l2<<2, b+64, bN, b+56, l2, bK, gm+630, bN)
	a = m.M
	if gn < bN {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cD != 0 {
		bO = cD
		goto aN
	}
	gp = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < cE {
		goto aO
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = cE + 1
aO:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cF
	bO = cF
aN:
	if l2 != 0 {
		q = bO
		goto g
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gr != 0 {
		q = bO
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 98896
	gs = m.G10
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, a4+98279, b+32)
	a = m.M
	goto i
H:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cC + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	goto G
aw:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	goto H
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cJ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	if bP != 0 {
		q = bP
		goto g
	}
	gv = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < cK {
		goto aS
	}
	gw = m.G5
	*(*int32)(unsafe.Add(a, uint32(gw))) = cK + 1
aS:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	q = cL
	goto g
aM:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cI + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	bP = a6
	goto N
ay:
	cQ = ag + 6863
	goto az
aA:
	cR = 1
	goto aB
aC:
	cS = ag + 98896
	goto aD
aE:
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto O
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	if cZ != 1 {
		goto aU
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c2 + 1
aV:
	bo = 0
	H = e
	Q = q
	I = bo
	J = bo
	K = bo
	L = 0
	N = bo
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[411])))
	d = Fn7227(m, gI, b+68, -2147483647, ai)
	a = m.M
	if d == 0 {
		fZ = 121
		f0 = ai
		goto J
	}
	gJ = m.G5
	if q != gJ {
		goto aW
	}
	gK = m.G5
	c3 = m.Env.PyDict_New(m)
	a = m.M
	if c3 != 0 {
		goto aX
	}
	cr = gK
	cs = 123
	ct = ai
P:
	fF = cr
	fG = cs
	fH = ct
	fI = 0
aY:
	fJ = 0
	f = fF
	g = fJ
	h = d
	i = fG
	j = fJ
	k = fH
	l = fI
	goto a
Q:
	dc = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[409])))
	bV = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[412])))
	gT = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bV, gT)
	a = m.M
	if aw == 0 {
		goto aZ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dd {
		x = aw
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dd + 1
	x = aw
R:
	gX = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[413])))
	gY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if dh == 0 {
		goto a0
	}
	gZ = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, x, dg)
	a = m.M
	y = gZ
a1:
	if y != 0 {
		goto a2
	}
	di = 0
	eP = di
	eQ = 128
	eR = x
	eS = di
a3:
	eT = 0
	by = c
	bz = eP
	bA = d
	bB = eT
	bC = eQ
	bD = eR
	bE = eT
	bF = eS
	goto aG
aW:
	c6 = 0
	c7 = m.Env.PySequence_Contains(m, q, d)
	a = m.M
	if c6 <= c7 {
		goto a4
	}
	fF = q
	fG = 125
	fH = 0
	fI = c6
	goto aY
aX:
	gL = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < c4 {
		goto S
	}
	gM = m.G5
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = c5
	if c5 != 0 {
		goto S
	}
	gN = m.G5
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
S:
	c = c3
	goto Q
a4:
	if c7 != 1 {
		c = q
		goto Q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+52))
	da = *(*int32)(unsafe.Add(a, uint32(c8)+56))
	if da == 0 {
		goto T
	}
	db = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if db == 0 {
		goto T
	}
	gO = m.T0[db].(func(*base.Module, int32, int32) int32)(m, q, d)
	a = m.M
	a8 = gO
U:
	bT = 0
	if a8 == bT {
		goto a5
	}
	bU = 0
	H = a8
	Q = q
	I = bU
	J = d
	K = bU
	L = bT
	N = bU
	goto b
T:
	if c9 == 0 {
		goto a6
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	if gP != 0 {
		gQ = Fn7282(m, q, d)
		a = m.M
		a8 = gQ
		goto U
	}
a6:
	gR = Fn7283(m, q, d)
	a = m.M
	a8 = gR
	goto U
a5:
	cr = q
	cs = 126
	ct = bT
	goto P
u:
	cr = c
	cs = 128
	ct = cq
	goto P
aZ:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto a7
	}
	gU = m.G11
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, de, gV)
	a = m.M
	if gW == 0 {
		cq = ai
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	df = Fn7228(m, bV)
	a = m.M
	if df == 0 {
		cq = ai
		goto u
	}
	x = df
	goto R
a0:
	g0 = m.Env.PyObject_GetAttr(m, x, dg)
	a = m.M
	y = g0
	goto a1
v:
	if 1073741823 < bn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bn + 1
a8:
	H = aU
	Q = c
	I = cn
	J = d
	K = aU
	L = co
	N = cp
	goto b
c:
	if v == e {
		goto h
	}
	iq = m.Env.PyObject_SetItem(m, c, d, v)
	a = m.M
	if 0 <= iq {
		goto a9
	}
	f = c
	g = D
	h = d
	i = 160
	j = v
	k = E
	l = F
	goto a
w:
	h9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+87)))
	if ia&16 == 0 {
		goto ba
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	ib = m.G5
	if e8 <= 1073741823 {
		goto bb
	}
	H = e
	Q = c
	I = ib
	J = d
	K = e
	L = p
	N = u
	goto b
bc:
	h5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h6 = m.G43
	if h5 == h6 {
		goto bd
	}
	cg = 0
	eY = b + 68
	aQ = A
	eZ = -2147483647
be:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aR = Fn7227(m, aQ, eY, eZ, 0)
	a = m.M
	Fn7203(m, cg)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e0 {
		goto V
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e1
	if e1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
V:
	e2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e2 {
		goto W
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e3
	if e3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	h7 = m.G5
	ch = 0
	if aR == ch {
		cu = c
		cv = h7
		cw = d
		cx = cd
		cy = ch
		cz = n
		goto M
	}
	Fn7275(m, aR)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	h8 = m.G5
	if 1073741823 < e4 {
		cu = c
		cv = h8
		cw = d
		cx = cd
		cy = ch
		cz = n
		goto M
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e5
	e6 = m.G5
	ci = 0
	e7 = 151
	if e5 != 0 {
		f = c
		g = e6
		h = d
		i = e7
		j = ci
		k = ci
		l = n
		goto a
	}
	fS = c
	fT = e6
	fU = d
	fV = aR
	fW = e7
	fX = ci
	fY = n
	goto aH
a2:
	dj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dj {
		goto X
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dk
	if dk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	g1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g2 = m.G43
	if g1 == g2 {
		goto bf
	}
	ax = y
	dp = b + 68
	dq = -2147483647
	aj = 0
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	dr = 0
	r = Fn7227(m, ax, dp, dq, dr)
	a = m.M
	if aj == dr {
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ds {
		goto x
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt
	if dt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		goto Y
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
Y:
	ay = 0
	if r == ay {
		cq = ay
		goto u
	}
	g3 = m.G5
	if r == g3 {
		goto bh
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dw + 1
bi:
	g4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g5 = m.G43
	if g4 == g5 {
		goto bj
	}
	O = 0
	a9 = b + 68
	S = r
	ba = -2147483646
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	dB = 0
	dC = Fn7227(m, S, a9, ba, dB)
	a = m.M
	if O == dB {
		goto z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dD {
		goto z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dE
	if dE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	dF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dF {
		goto Z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dG
	if dG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	b0 = 0
	if dC == b0 {
		goto bk
	}
	D = r
	v = dC
	E = b0
	F = 0
	goto c
bf:
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dl + 1
bl:
	dm = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dm {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dm + 1
bm:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto aa
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	ax = bW
	dp = b + 64
	dq = 2
	aj = bX
	goto bg
bh:
	g6 = m.G8
	g7 = m.Env.PyObject_IsSubclass(m, w, g6)
	a = m.M
	g8 = m.G5
	dI = 0
	switch g7 + 1 {
	case 0:
		f = c
		g = g8
		h = d
		i = 132
		j = dI
		k = ay
		l = dI
		goto a
	case 1:
		goto bn
	default:
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	g9 = m.G5
	if dJ <= 1073741823 {
		goto bo
	}
	H = e
	Q = c
	I = g9
	J = d
	K = e
	L = 0
	N = 0
	goto b
bj:
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dx {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dx + 1
bp:
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dy + 1
bq:
	bY = 3
	bZ = b + 64
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dz {
		O = aA
		a9 = bZ
		S = az
		ba = bY
		goto y
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dA
	if dA != 0 {
		O = aA
		a9 = bZ
		S = az
		ba = bY
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	O = aA
	a9 = bZ
	S = az
	ba = bY
	goto y
bk:
	dH = 0
	f = c
	g = r
	h = d
	i = 130
	j = dH
	k = b0
	l = dH
	goto a
bn:
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[414])))
	hd = m.G5
	s = Fn7274(m, e, hc)
	a = m.M
	if s != 0 {
		goto br
	}
	dM = 0
	f = c
	g = hd
	h = d
	i = 135
	j = dM
	k = ay
	l = dM
	goto a
bo:
	dK = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	dL = 0
	ha = m.G5
	bn = dK
	cn = ha
	aU = e
	co = dL
	cp = dL
	goto v
br:
	he = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < dN {
		goto ab
	}
	hf = m.G5
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = dO
	if dO != 0 {
		goto ab
	}
	hg = m.G5
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
ab:
	hh = m.G5
	if s == hh {
		goto bs
	}
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dP + 1
bt:
	hi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hj = m.G43
	if hi == hj {
		goto bu
	}
	T = s
	bb = b + 68
	aD = 0
	bc = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	dU = Fn7227(m, T, bb, bc, 0)
	a = m.M
	Fn7203(m, aD)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dV {
		goto ac
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dW
	if dW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	b3 = 0
	if dU == b3 {
		goto bv
	}
	D = s
	v = dU
	E = b3
	F = 0
	goto c
bs:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[415])))
	hm = m.G5
	P = Fn7217(m, hl)
	a = m.M
	if P != 0 {
		goto bw
	}
	dY = 0
	f = c
	g = hm
	h = d
	i = 139
	j = dY
	k = ay
	l = dY
	goto a
bu:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dQ + 1
bx:
	dR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dR + 1
by:
	b1 = 2
	b2 = b + 64
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		T = aB
		bb = b2
		aD = aC
		bc = b1
		goto A
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT != 0 {
		T = aB
		bb = b2
		aD = aC
		bc = b1
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	T = aB
	bb = b2
	aD = aC
	bc = b1
	goto A
bv:
	dX = 0
	f = c
	g = s
	h = d
	i = 137
	j = dX
	k = b3
	l = dX
	goto a
bw:
	hn = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[413])))
	ho = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if d0 == 0 {
		goto bz
	}
	hp = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, P, dZ)
	a = m.M
	z = hp
bA:
	hr = m.G5
	if z != 0 {
		goto bB
	}
	bd = 0
	bp = c
	bq = hr
	br = d
	bs = bd
	bt = 139
	bu = bd
	bv = P
	bw = bd
	bx = bd
	goto aF
bz:
	hq = m.Env.PyObject_GetAttr(m, P, dZ)
	a = m.M
	z = hq
	goto bA
bB:
	d1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d1 {
		goto ad
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d2
	if d2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ad:
	hs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ht = m.G43
	if hs == ht {
		goto bC
	}
	aE = z
	b6 = 0
	d7 = -2147483647
	d8 = b + 68
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	o = Fn7227(m, aE, d8, d7, 0)
	a = m.M
	Fn7203(m, b6)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		goto ae
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ea
	if ea != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ae:
	hu = m.G5
	aF = 0
	if o != 0 {
		goto bE
	}
	eb = 0
	f = c
	g = hu
	h = d
	i = 139
	j = aF
	k = eb
	l = eb
	goto a
bC:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < d3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = d3 + 1
bF:
	d4 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d4 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d4 + 1
bG:
	d5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d5 {
		goto af
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d6
	if d6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	aE = b4
	b6 = b5
	d7 = 2
	d8 = b + 64
	goto bD
bE:
	hv = m.G31
	if o == hv {
		goto ag
	}
	hw = m.G30
	if o == hw {
		goto ag
	}
	hx = m.G5
	if o != hx {
		goto bH
	}
ag:
	hy = m.G31
	ee = base.B2i32(o == hy)
bI:
	if ee == 0 {
		goto bJ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ef {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ef + 1
bK:
	hA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hB = m.G43
	if hA == hB {
		goto bL
	}
	U = o
	aI = 0
	be = -2147483647
	bf = b + 68
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	ek = Fn7227(m, U, bf, be, 0)
	a = m.M
	Fn7203(m, aI)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < el {
		goto ah
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = em
	if em != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	hC = m.G5
	if ek != 0 {
		p = ek
		u = o
		goto w
	}
	en = 0
	f = c
	g = hC
	h = d
	i = 141
	j = en
	k = en
	l = o
	goto a
bH:
	ec = 0
	ed = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	hz = m.G5
	if ec <= ed {
		ee = ed
		goto bI
	}
	f = c
	g = hz
	h = d
	i = 140
	j = 0
	k = ec
	l = o
	goto a
bJ:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[416])))
	hF = m.G5
	t = Fn7274(m, e, hE)
	a = m.M
	if t != 0 {
		goto bM
	}
	f = c
	g = hF
	h = d
	i = 143
	j = aF
	k = 0
	l = o
	goto a
bL:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eg {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eg + 1
bN:
	eh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eh {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eh + 1
bO:
	b7 = 2
	b8 = b + 64
	ei = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ei {
		U = aG
		aI = aH
		be = b7
		bf = b8
		goto B
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ej
	if ej != 0 {
		U = aG
		aI = aH
		be = b7
		bf = b8
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	U = aG
	aI = aH
	be = b7
	bf = b8
	goto B
bM:
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		goto ai
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ep
	if ep != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	hG = m.G5
	if t == hG {
		goto bP
	}
	eq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eq {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eq + 1
bQ:
	hH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hI = m.G43
	if hH == hI {
		goto bR
	}
	V = t
	bg = -2147483647
	bh = b + 68
	aL = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hK
	ev = Fn7227(m, V, bh, bg, 0)
	a = m.M
	Fn7203(m, aL)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ew {
		goto aj
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ex
	if ex != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aj:
	hL = m.G5
	if ev == 0 {
		goto bS
	}
	p = ev
	u = t
	goto w
bP:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[418])))
	ez = m.G5
	n = Fn7274(m, e, hN)
	a = m.M
	if n != 0 {
		goto bT
	}
	f = c
	g = ez
	h = d
	i = 147
	j = aF
	k = 0
	l = ez
	goto a
bR:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	er = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < er {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = er + 1
bU:
	es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < es {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = es + 1
bV:
	b9 = 2
	ca = b + 64
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		V = aJ
		bg = b9
		bh = ca
		aL = aK
		goto C
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		V = aJ
		bg = b9
		bh = ca
		aL = aK
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	V = aJ
	bg = b9
	bh = ca
	aL = aK
	goto C
bS:
	ey = 0
	f = c
	g = hL
	h = d
	i = 145
	j = ey
	k = ey
	l = t
	goto a
bT:
	hO = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < eA {
		goto ak
	}
	hP = m.G5
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = eB
	if eB != 0 {
		goto ak
	}
	hQ = m.G5
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
ak:
	hR = m.G31
	if n == hR {
		goto al
	}
	hS = m.G30
	if n == hS {
		goto al
	}
	hT = m.G5
	if n != hT {
		goto bW
	}
al:
	hU = m.G31
	eE = base.B2i32(n == hU)
bX:
	if eE == 0 {
		goto bY
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eF {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eF + 1
bZ:
	hW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hX = m.G43
	if hW == hX {
		goto b0
	}
	W = n
	aO = 0
	bi = -2147483648
	bj = b + 68
D:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	eL = Fn7227(m, W, bj, bi, eK)
	a = m.M
	Fn7203(m, aO)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eM {
		goto am
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eN
	if eN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	hY = m.G5
	if eL != 0 {
		p = eL
		u = n
		goto w
	}
	eO = 0
	f = c
	g = hY
	h = d
	i = 149
	j = eO
	k = eO
	l = n
	goto a
bW:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	hV = m.G5
	if eC <= eD {
		eE = eD
		goto bX
	}
	f = c
	g = hV
	h = d
	i = 148
	j = 0
	k = eC
	l = n
	goto a
bY:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[419])))
	h1 = m.G5
	cd = 151
	A = Fn7217(m, h0)
	a = m.M
	if A != 0 {
		goto b1
	}
	f = c
	g = h1
	h = d
	i = cd
	j = aF
	k = 0
	l = n
	goto a
b0:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eG {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eG + 1
b2:
	eH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eH {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eH + 1
b3:
	cb = 1
	cc = b + 64
	eI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eI {
		W = aM
		aO = aN
		bi = cb
		bj = cc
		goto D
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eJ
	if eJ != 0 {
		W = aM
		aO = aN
		bi = cb
		bj = cc
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	W = aM
	aO = aN
	bi = cb
	bj = cc
	goto D
b1:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[420])))
	h4 = m.G5
	aP = m.Env.PyUnicode_Format(m, h3, w)
	a = m.M
	if aP != 0 {
		goto bc
	}
	eP = h4
	eQ = 152
	eR = A
	eS = n
	goto a3
bd:
	ce = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eU {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eU + 1
b4:
	eV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eV {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eV + 1
b5:
	eW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eW {
		goto an
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eX
	if eX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	cg = cf
	eY = b + 64
	aQ = ce
	eZ = 2
	goto be
ba:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[421])))
	ig = m.G5
	B = Fn7217(m, ie)
	a = m.M
	if B != 0 {
		goto b6
	}
	f = c
	g = ig
	h = d
	i = 156
	j = aF
	k = p
	l = u
	goto a
bb:
	e9 = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = e9
	ic = m.G5
	bn = e9
	cn = ic
	aU = e
	co = p
	cp = u
	goto v
b6:
	ih = m.G5
	cj = 0
	bk = 156
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C == 0 {
		fa = 0
		am = c
		Y = B
		an = ih
		ao = d
		ap = cj
		aq = bk
		ar = fa
		as = fa
		at = p
		au = u
		goto f
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fb {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fb + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = e
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fc + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = c
	ii = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ij = m.G21
	if ii != ij {
		goto b9
	}
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fd {
		X = p
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fd + 1
	X = p
ao:
	il = m.G5
	ak = m.Env.PyNumber_Add(m, C, X)
	a = m.M
	if ak == 0 {
		am = c
		Y = B
		an = il
		ao = d
		ap = cj
		aq = bk
		ar = C
		as = X
		at = p
		au = u
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ff {
		goto ap
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	fh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fh {
		goto aq
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fi
	if fi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aq:
	im = m.G5
	fj = 0
	bl = Fn7253(m, B, ak, fj)
	a = m.M
	if bl != 0 {
		goto ca
	}
	am = c
	Y = B
	an = im
	ao = d
	ap = ak
	aq = bk
	ar = fj
	as = 0
	at = p
	au = u
	goto f
b9:
	ik = m.G5
	fe = m.Env.PySequence_Tuple(m, p)
	a = m.M
	if fe != 0 {
		X = fe
		goto ao
	}
	am = c
	Y = B
	an = ik
	ao = d
	ap = cj
	aq = bk
	ar = C
	as = 0
	at = p
	au = u
	goto f
ca:
	fk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fk {
		goto ar
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fl
	if fl != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	fm = *(*int32)(unsafe.Add(a, uint32(ak)))
	in = m.G5
	if 1073741823 < fm {
		D = in
		v = bl
		E = p
		F = u
		goto c
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fn
	io = m.G5
	if fn != 0 {
		D = io
		v = bl
		E = p
		F = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ip = m.G5
	D = ip
	v = bl
	E = p
	F = u
	goto c
h:
	iy = *(*int32)(unsafe.Add(a, uint32(v)))
	bn = iy
	cn = D
	aU = v
	co = E
	cp = F
	goto v
a9:
	fo = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[409])))
	ck = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[422])))
	is = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ir, ck, is)
	a = m.M
	if aS == 0 {
		goto cb
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fp {
		G = aS
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fp + 1
	G = aS
as:
	iw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ix = m.G43
	if iw == ix {
		goto cc
	}
	aT = G
	fw = b + 68
	fx = -2147483646
	al = 0
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	fy = 0
	bm = Fn7227(m, aT, fw, fx, fy)
	a = m.M
	if al == fy {
		goto E
	}
	fz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fz {
		goto E
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fA
	if fA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	fB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fB {
		goto at
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fC
	if fC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
at:
	if bm != 0 {
		goto ce
	}
	f = c
	g = D
	h = d
	i = 161
	j = v
	k = E
	l = F
	goto a
cb:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto au
	}
	it = m.G11
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, fq, iu)
	a = m.M
	if iv != 0 {
		goto cf
	}
	f = c
	g = D
	h = d
	i = 161
	j = v
	k = E
	l = F
	goto a
au:
	fr = Fn7228(m, ck)
	a = m.M
	if fr != 0 {
		G = fr
		goto as
	}
	f = c
	g = D
	h = d
	i = 161
	j = v
	k = E
	l = F
	goto a
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cc:
	cl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fs {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fs + 1
cg:
	ft = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ft {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ft + 1
ch:
	fu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	aT = cl
	fw = b + 64
	fx = 3
	al = cm
	goto cd
ce:
	fD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fD {
		goto h
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fE
	if fE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto h
}
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, eS, c, eT, aR, aS, ba, eU, eV, L, aw, eW, eX, eY, ax, bb int32
	var b, eZ, bc, e0, bd, e1, ay, e2, e3, e4, be, bf, e5, t, e6, bg int32
	var e7, bh, e8, e9, A, bi, bj, bk, bl, bm, bn, fa, fb, fc, fd, e int32
	var bo, bp, bq, br, bs, fe, bt, ff, fg, fh, fi, ai, aT, bu, bv, fj int32
	var bw, fk, fl, fm, fn, fo, bx, fp, by, fq, aj, bz, fr, bA, az, bB int32
	var bC, bD, bE, bF, fs, bG, ft, bH, fu, fv, j, bI, fw, fx, ab, aU int32
	var bJ, bK, bL, fy, fz, fA, fB, fC, fD, fE, fF, bM, bN, fG, ac, F int32
	var bO, bP, fH, bQ, fI, bR, fJ, fK, bS, bT, bU, bV, bW, bX, fL, fM int32
	var aA, bY, bZ, b0, b1, fN, aV, b2, fO, fP, d, aB, fQ, b3, fR, b4 int32
	var fS, fT, y, fU, b5, fV, b6, fW, fX, N, aC, aW, b7, b8, b9, ad int32
	var ca, cb, cc, cd, ce, cf, cg, fY, fZ, aD, ch, ci, cj, f0, ck, f1 int32
	var cl, f2, f3, u, f4, cm, f5, cn, f6, f7, B, co, cp, cq, cr, f8 int32
	var f9, ga, gb, f, cs, ct, cu, cv, cw, gc, cx, gd, ge, gf, gg, ak int32
	var aX, cy, cz, gh, cA, gi, gj, gk, gl, gm, cB, gn, cC, gp, al, cD int32
	var gq, cE, cF, cG, aE, cH, cI, gr, aF, gs, cJ, gt, gu, O, gv, gw int32
	var cK, P, cL, cM, gx, cN, gy, cO, gz, gA, cP, cQ, cR, cS, gB, cT int32
	var gC, gD, v, gE, cU, gF, cV, gG, gH, C, cW, cX, cY, cZ, gI, gJ int32
	var gK, gL, g, c0, c1, c2, c3, c4, gM, c5, gN, gO, gP, gQ, am, aY int32
	var c6, c7, gR, c8, gS, gT, gU, gV, gW, c9, gX, da, gY, an, gZ, db int32
	var aG, dc, dd, g0, aH, g1, de, g2, g3, k, df, g4, g5, ae, aZ, dg int32
	var dh, di, g6, g7, g8, g9, ha, hb, hc, hd, he, dj, hf, hg, w, hh int32
	var dk, hi, dl, hj, hk, D, dm, dn, do, dp, dq, dr, hl, hm, hn, ho int32
	var h, ds, dt, du, dv, dw, hp, dx, hq, hr, hs, ht, ao, a0, dy, dz int32
	var hu, dA, hv, hw, hx, hy, hz, dB, hA, dC, hB, ap, dD, hC, dE, dF int32
	var dG, hD, aI, dH, dI, hE, dJ, hF, dK, hG, hH, l, dL, hI, hJ, af int32
	var a1, dM, dN, dO, hK, hL, hM, hN, hO, hP, hQ, hR, dP, dQ, hS, hT int32
	var Q, dR, dS, dT, dU, hU, dV, hV, dW, hW, hX, R, dX, hY, hZ, dY int32
	var S, dZ, d0, h0, d1, h1, d2, h2, h3, d3, d4, d5, d6, d7, d8, z int32
	var d9, ea, eb, ec, h4, ag, G, ed, ee, h5, ef, h6, eg, h7, h8, eh int32
	var ei, ej, a2, ah, H, ek, el, h9, em, ia, en, ib, ic, eo, ep, eq int32
	var er, es, a3, a4, E, et, eu, id, ie, aJ, ev, ew, ex, ey, aK, aL int32
	var aM, aN, T, U, V, W, X, ez, eA, aq, ar, as, at, o, p, q int32
	var r, eB, eC, Y, Z, aa, I, J, K, eD, eE, n, i, eF, eG, a5 int32
	var ig, a6, aO, aP, a7, eH, a8, eI, x, s, aQ, eJ, eK, eL, au, av int32
	var ih, ii, ij, eM, eN, ik, il, eO, eP, im, in, eQ, eR int64
	var io, ip, iq float64
	_, _ = eY, e4
	a9 = 0
	eS = m.G0
	c = eS - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a9
	eT = m.G1
	ih = *(*int64)(unsafe.Add(a, uint32(eT)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ih
	if l3 == a9 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto e
	}
	if aR == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 36136
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay + 98896
	e2 = m.G10
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, ay+98279, c)
	a = m.M
e:
	eL = m.G1
	Fn8378(m, eL+36105, 333, eL+1789)
	a = m.M
	au = 0
	av = c
l:
	m.G0 = av + 64
	return au
E:
	if t != 0 {
		goto az
	}
	a8 = 338
F:
	eI = m.G1
	Fn8378(m, eI+36105, a8, eI+1789)
	a = m.M
	x = 0
	s = c
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if aQ == 0 {
		au = x
		av = s
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		au = x
		av = s
		goto l
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		au = x
		av = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	au = x
	av = s
	goto l
aA:
	e5 = m.Env.PyObject_GetAttr(m, b, bc)
	a = m.M
	t = e5
	goto E
aB:
	if L == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
t:
	eZ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[424])))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if bd == 0 {
		goto aA
	}
	e1 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, b, bc)
	a = m.M
	t = e1
	goto E
C:
	if l2 != 1 {
		goto ay
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bb + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax
	b = ax
	goto t
D:
	eU = m.G1
	eV = Fn8419(m, l3, l1+l2<<2, c+56, c+52, l2, aR, eU+36136)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if eV < 0 {
		goto aB
	}
	if l2 != 0 {
		b = L
		goto t
	}
	if L != 0 {
		b = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw + 36136
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aw + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aw + 98896
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, aw+98279, c+32)
	a = m.M
	goto e
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ba {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ba + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS
	goto D
az:
	e6 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[425])))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if bh == 0 {
		goto aE
	}
	e8 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, b, bg)
	a = m.M
	A = e8
aF:
	bi = 338
	bj = 0
	if A != 0 {
		goto aG
	}
	aK = 0
	aL = t
	aM = bi
	aN = bj
u:
	T = 0
	U = aK
	V = aL
	W = aM
	X = aN
m:
	ez = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ez {
		aq = T
		ar = U
		as = W
		at = X
		goto v
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eA
	if eA != 0 {
		aq = T
		ar = U
		as = W
		at = X
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aq = T
	ar = U
	as = W
	at = X
v:
	if aq == 0 {
		Y = ar
		Z = as
		aa = at
		goto g
	}
	o = aq
	p = ar
	q = as
	r = at
b:
	eB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eB {
		Y = p
		Z = q
		aa = r
		goto g
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eC
	if eC != 0 {
		Y = p
		Z = q
		aa = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Y = p
	Z = q
	aa = r
g:
	if Y == 0 {
		n = Z
		i = aa
		goto a
	}
	I = Y
	J = Z
	K = aa
h:
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eD {
		n = J
		i = K
		goto a
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eE
	if eE != 0 {
		n = J
		i = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	n = J
	i = K
a:
	eF = m.G1
	Fn8378(m, eF+36105, n, eF+1789)
	a = m.M
	if i != 0 {
		eG = c
		a5 = i
		goto G
	}
	x = 0
	s = c
	goto c
aE:
	e9 = m.Env.PyObject_GetAttr(m, b, bg)
	a = m.M
	A = e9
	goto aF
H:
	if 1073741823 < a6 {
		x = aO
		s = aP
		goto c
	}
	eH = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eH
	if eH != 0 {
		x = aO
		s = aP
		goto c
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	x = aO
	s = aP
	goto c
G:
	ig = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = ig
	aO = 0
	aP = eG
	a7 = a5
	goto H
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	if bm == 0 {
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if bn == 0 {
		goto I
	}
	fa = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, t, A)
	a = m.M
	e = fa
J:
	if e != 0 {
		goto aH
	}
	T = A
	U = 0
	V = t
	W = bi
	X = bj
	goto m
I:
	if bl == 0 {
		goto aI
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if fb != 0 {
		fc = Fn8460(m, t, A)
		a = m.M
		e = fc
		goto J
	}
aI:
	fd = Fn8461(m, t, A)
	a = m.M
	e = fd
	goto J
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	bs = 0
	fe = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[426])))
	if e == bt {
		az = bs
		goto w
	}
	ff = m.G5
	if e == ff {
		goto M
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fh = m.G17
	if fg != fh {
		goto aJ
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fi != 1 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = ai & 32
	bu = int32(uint32(ai)>>2) & 7
	if bu == 1 {
		goto aK
	}
	if bu != 2 {
		goto aL
	}
	if aT == 0 {
		goto aM
	}
	if ai&64 != 0 {
		goto aN
	}
	bv = 28
aO:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(e+bv))))
	aj = fj
n:
	if aj == 60 {
		az = bs
		goto w
	}
M:
	az = 1
w:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if az == 0 {
		goto aP
	}
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		x = bD
		s = c
		goto c
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	x = bF
	s = c
	goto c
aJ:
	bz = 0
	fr = m.Env.PyObject_RichCompare(m, e, bt, int32(3))
	a = m.M
	bA = Fn8437(m, fr)
	a = m.M
	if bz <= bA {
		az = bA
		goto w
	}
	Y = e
	Z = 338
	aa = bz
	goto g
aL:
	if aT == 0 {
		goto aQ
	}
	if ai&64 != 0 {
		goto aR
	}
	bx = 28
aS:
	by = e + bx
aT:
	fq = *(*int32)(unsafe.Add(a, uint32(by)))
	aj = fq
	goto n
aM:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(fn))))
	aj = fo
	goto n
aK:
	if aT == 0 {
		goto aU
	}
	if ai&64 != 0 {
		goto aV
	}
	bw = 28
aW:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(e+bw))))
	aj = fk
	goto n
aN:
	bv = 20
	goto aO
aU:
	fl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	aj = fm
	goto n
aV:
	bw = 20
	goto aW
aQ:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	by = fp
	goto aT
aR:
	bx = 20
	goto aS
aP:
	fs = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[425])))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if bH == 0 {
		goto aX
	}
	fu = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, b, bG)
	a = m.M
	j = fu
aY:
	if j != 0 {
		goto aZ
	}
	a8 = 342
	goto F
aX:
	fv = m.Env.PyObject_GetAttr(m, b, bG)
	a = m.M
	j = fv
	goto aY
aZ:
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fw = m.G36
	fx = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[427])))
	if bI != fw {
		goto a0
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aU&1 == 0 {
		goto a1
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bJ {
		F = ab
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bJ + 1
	F = ab
O:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	fH = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[425])))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fI)+76))
	if bR == 0 {
		goto a2
	}
	fJ = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, b, bQ, F)
	a = m.M
	bS = fJ
a3:
	bT = 0
	if bT <= bS {
		goto a4
	}
	o = F
	p = bT
	q = 342
	r = 0
	goto b
i:
	if ac != 0 {
		F = ac
		goto O
	}
	I = j
	J = 342
	K = 0
	goto h
a5:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bK != 0 {
		goto a6
	}
	bN = bM
a7:
	fG = m.Env.PyLong_FromLong(m, bN+1)
	a = m.M
	ac = fG
	goto i
a0:
	fD = m.G35
	if bI != fD {
		goto a8
	}
	io = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fE = m.Env.PyFloat_FromDouble(m, base.F64_add(io, float64(1)))
	a = m.M
	ac = fE
	goto i
a1:
	bK = aU & 2
	bL = int32(uint32(aU) >> 3)
	if bL == 1 {
		goto a5
	}
	if bL != 2 {
		goto a9
	}
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	ij = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	eM = ii<<30 | ij
	if bK != 0 {
		goto ba
	}
	eN = eM
bb:
	fy = m.Env.PyLong_FromLongLong(m, eN+1)
	a = m.M
	ac = fy
	goto i
a9:
	fz = m.G36
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+48))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, j, ab)
	a = m.M
	ac = fC
	goto i
ba:
	eN = 0 - eM
	goto bb
a8:
	fF = m.Env.PyNumber_InPlaceAdd(m, j, ab)
	a = m.M
	ac = fF
	goto i
a6:
	bN = 0 - bM
	goto a7
a2:
	fK = m.Env.PyObject_SetAttr(m, b, bQ, F)
	a = m.M
	bS = fK
	goto a3
a4:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bW + 1
bc:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bX
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aA = m.Env.PyObject_VectorcallMethod(m, fM, c+56, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
R:
	if aA == 0 {
		a8 = 343
		goto F
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
S:
	fN = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[429])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b2 {
		d = aV
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2 + 1
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[429])))
	d = fP
bd:
	aB = 0
x:
	fQ = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[425])))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if b4 == 0 {
		goto be
	}
	fS = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, b, b3)
	a = m.M
	y = fS
bf:
	if y != 0 {
		goto bg
	}
	n = 345
	i = d
	goto a
be:
	fT = m.Env.PyObject_GetAttr(m, b, b3)
	a = m.M
	y = fT
	goto bf
bg:
	fU = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[424])))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if b6 == 0 {
		goto bh
	}
	fW = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	N = fW
bi:
	aC = 345
	aW = 0
	if N == aW {
		o = y
		p = aW
		q = aC
		r = d
		goto b
	}
	b7 = m.Env.PyObject_Size(m, N)
	a = m.M
	if b7 != -1 {
		goto bj
	}
	o = y
	p = N
	q = aC
	r = d
	goto b
bh:
	fX = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	N = fX
	goto bi
bj:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto T
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	ad = m.Env.PyLong_FromSsize_t(m, b7)
	a = m.M
	if ad == 0 {
		o = y
		p = aW
		q = aC
		r = d
		goto b
	}
	ca = Fn8448(m, y, ad)
	a = m.M
	if !(0 <= ca) {
		o = y
		p = ad
		q = aC
		r = d
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	if ca == 0 {
		z = d
		goto f
	}
	if aB == 0 {
		goto bk
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cf {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cf + 1
bl:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cg
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aD = m.Env.PyObject_VectorcallMethod(m, fZ, c+56, int32(-2147483647), cg)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	if aD != 0 {
		goto bm
	}
	n = 347
	i = d
	goto a
d:
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < et {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = et + 1
bn:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eu
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aJ = m.Env.PyObject_VectorcallMethod(m, ie, c+56, int32(-2147483647), eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ev {
		goto X
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	if ew != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
X:
	if aJ != 0 {
		goto bo
	}
	n = 361
	i = d
	goto a
y:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	E = a4
	goto d
z:
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ek {
		goto Y
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = el
	if el != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	h9 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[425])))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ia)+76))
	if en == 0 {
		goto bp
	}
	ib = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, b, em, H)
	a = m.M
	eo = ib
bq:
	ep = 0
	if ep <= eo {
		goto br
	}
	aK = ep
	aL = H
	aM = 353
	aN = d
	goto u
j:
	if ah != 0 {
		H = ah
		goto z
	}
	I = k
	J = 353
	K = d
	goto h
A:
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ed {
		goto Z
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ee
	if ee != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	h5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[425])))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(h6)+76))
	if eg == 0 {
		goto bs
	}
	h7 = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, b, ef, G)
	a = m.M
	eh = h7
bt:
	if 0 <= eh {
		goto bu
	}
	I = G
	J = 356
	K = d
	goto h
k:
	if ag != 0 {
		G = ag
		goto A
	}
	o = l
	p = 0
	q = 356
	r = d
	goto b
bv:
	eb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dN != 0 {
		goto bw
	}
	ec = eb
bx:
	h4 = m.Env.PyLong_FromLong(m, ec+1)
	a = m.M
	ag = h4
	goto k
f:
	d9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d9 <= 1073741823 {
		goto by
	}
	x = z
	s = c
	goto c
o:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if aE == 0 {
		goto bz
	}
	gs = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[425])))
	if aF == 0 {
		goto bA
	}
	gt = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, b, cJ)
	a = m.M
	O = gt
bB:
	if O != 0 {
		goto bC
	}
	n = 350
	i = d
	goto a
bD:
	cF = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cF
	cG = 0
	if cF != 0 {
		E = cG
		goto d
	}
	a3 = aD
	a4 = cG
	goto y
bk:
	f0 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[424])))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cl == 0 {
		goto bE
	}
	f2 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, b, ck)
	a = m.M
	u = f2
bF:
	if u != 0 {
		goto bG
	}
	n = 349
	i = d
	goto a
bm:
	cj = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cj <= 1073741823 {
		goto bD
	}
	E = 0
	goto d
bE:
	f3 = m.Env.PyObject_GetAttr(m, b, ck)
	a = m.M
	u = f3
	goto bF
bG:
	f4 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[425])))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cn == 0 {
		goto bH
	}
	f6 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, b, cm)
	a = m.M
	B = f6
bI:
	if B != 0 {
		goto bJ
	}
	I = u
	J = 349
	K = d
	goto h
bH:
	f7 = m.Env.PyObject_GetAttr(m, b, cm)
	a = m.M
	B = f7
	goto bI
bJ:
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+52))
	cq = *(*int32)(unsafe.Add(a, uint32(co)+56))
	if cq == 0 {
		goto ab
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto ab
	}
	f8 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, u, B)
	a = m.M
	f = f8
ac:
	if f != 0 {
		goto bK
	}
	o = B
	p = u
	q = 349
	r = d
	goto b
ab:
	if cp == 0 {
		goto bL
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if f9 != 0 {
		ga = Fn8460(m, u, B)
		a = m.M
		f = ga
		goto ac
	}
bL:
	gb = Fn8461(m, u, B)
	a = m.M
	f = gb
	goto ac
bK:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	cw = 1
	gc = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[431])))
	if f == cx {
		aE = cw
		goto o
	}
	gd = m.G5
	if f == gd {
		goto af
	}
	ge = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G17
	if ge != gf {
		goto bM
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gg != 1 {
		goto af
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = ak & 32
	cy = int32(uint32(ak)>>2) & 7
	if cy == 1 {
		goto bN
	}
	if cy != 2 {
		goto bO
	}
	if aX == 0 {
		goto bP
	}
	if ak&64 != 0 {
		goto bQ
	}
	cz = 28
bR:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(f+cz))))
	al = gh
p:
	if al == 62 {
		aE = cw
		goto o
	}
af:
	aE = 0
	goto o
bM:
	cD = 0
	gq = m.Env.PyObject_RichCompare(m, f, cx, int32(2))
	a = m.M
	cE = Fn8437(m, gq)
	a = m.M
	if cD <= cE {
		aE = cE
		goto o
	}
	aK = cD
	aL = f
	aM = 349
	aN = d
	goto u
bO:
	if aX == 0 {
		goto bS
	}
	if ak&64 != 0 {
		goto bT
	}
	cB = 28
bU:
	cC = f + cB
bV:
	gp = *(*int32)(unsafe.Add(a, uint32(cC)))
	al = gp
	goto p
bP:
	gl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(gl))))
	al = gm
	goto p
bN:
	if aX == 0 {
		goto bW
	}
	if ak&64 != 0 {
		goto bX
	}
	cA = 28
bY:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(f+cA))))
	al = gi
	goto p
bQ:
	cz = 20
	goto bR
bW:
	gj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	al = gk
	goto p
bX:
	cA = 20
	goto bY
bS:
	gn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cC = gn
	goto bV
bT:
	cB = 20
	goto bU
ag:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	z = d8
	goto f
bz:
	gB = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[424])))
	if aF == 0 {
		goto bZ
	}
	gC = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, b, cT)
	a = m.M
	v = gC
b0:
	if v != 0 {
		goto b1
	}
	n = 352
	i = d
	goto a
bA:
	gu = m.Env.PyObject_GetAttr(m, b, cJ)
	a = m.M
	O = gu
	goto bB
bC:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[427])))
	cK = 1
	P = Fn8444(m, O, gw, cK, cK)
	a = m.M
	if P == 0 {
		aK = 0
		aL = O
		aM = 350
		aN = d
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto ah
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cM
	if cM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ah:
	gx = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[425])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gy)+76))
	if cO == 0 {
		goto b2
	}
	gz = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, b, cN, P)
	a = m.M
	cP = gz
b3:
	cQ = 0
	if cQ <= cP {
		goto b4
	}
	o = P
	p = cQ
	q = 350
	r = d
	goto b
b2:
	gA = m.Env.PyObject_SetAttr(m, b, cN, P)
	a = m.M
	cP = gA
	goto b3
b4:
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		z = d
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS == 0 {
		d7 = P
		d8 = d
		goto ag
	}
	z = d
	goto f
bZ:
	gD = m.Env.PyObject_GetAttr(m, b, cT)
	a = m.M
	v = gD
	goto b0
b1:
	gE = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[425])))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cV == 0 {
		goto b5
	}
	gG = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, b, cU)
	a = m.M
	C = gG
b6:
	if C != 0 {
		goto b7
	}
	o = v
	p = 0
	q = 352
	r = d
	goto b
b5:
	gH = m.Env.PyObject_GetAttr(m, b, cU)
	a = m.M
	C = gH
	goto b6
b7:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+56))
	if cY == 0 {
		goto ai
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ == 0 {
		goto ai
	}
	gI = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, v, C)
	a = m.M
	g = gI
aj:
	if g != 0 {
		goto b8
	}
	T = v
	U = 0
	V = C
	W = 352
	X = d
	goto m
ai:
	if cX == 0 {
		goto b9
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if gJ != 0 {
		gK = Fn8460(m, v, C)
		a = m.M
		g = gK
		goto aj
	}
b9:
	gL = Fn8461(m, v, C)
	a = m.M
	g = gL
	goto aj
b8:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto ak
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	c4 = 1
	gM = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[432])))
	if g == c5 {
		aG = c4
		goto B
	}
	gN = m.G5
	if g == gN {
		goto am
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gP = m.G17
	if gO != gP {
		goto ca
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gQ != 1 {
		goto am
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = am & 32
	c6 = int32(uint32(am)>>2) & 7
	if c6 == 1 {
		goto cb
	}
	if c6 != 2 {
		goto cc
	}
	if aY == 0 {
		goto cd
	}
	if am&64 != 0 {
		goto ce
	}
	c7 = 28
cf:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(g+c7))))
	an = gR
q:
	if an == 64 {
		aG = c4
		goto B
	}
am:
	aG = 0
B:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if aG == 0 {
		goto cg
	}
	g1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[425])))
	if aH == 0 {
		goto ch
	}
	g2 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, de)
	a = m.M
	k = g2
ci:
	if k != 0 {
		goto cj
	}
	n = 353
	i = d
	goto a
ca:
	gZ = m.Env.PyObject_RichCompare(m, g, c5, int32(2))
	a = m.M
	db = Fn8437(m, gZ)
	a = m.M
	if 0 <= db {
		aG = db
		goto B
	}
	Y = g
	Z = 352
	aa = d
	goto g
cc:
	if aY == 0 {
		goto ck
	}
	if am&64 != 0 {
		goto cl
	}
	c9 = 28
cm:
	da = g + c9
cn:
	gY = *(*int32)(unsafe.Add(a, uint32(da)))
	an = gY
	goto q
cd:
	gV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(gV))))
	an = gW
	goto q
cb:
	if aY == 0 {
		goto co
	}
	if am&64 != 0 {
		goto cp
	}
	c8 = 28
cq:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(g+c8))))
	an = gS
	goto q
ce:
	c7 = 20
	goto cf
co:
	gT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	an = gU
	goto q
cp:
	c8 = 20
	goto cq
ck:
	gX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	da = gX
	goto cn
cl:
	c9 = 20
	goto cm
r:
	dH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dH {
		goto ao
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dI
	if dI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	if aI == 0 {
		goto cr
	}
	hE = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[425])))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if dK == 0 {
		goto cs
	}
	hG = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, b, dJ)
	a = m.M
	l = hG
ct:
	if l != 0 {
		goto cu
	}
	n = 356
	i = d
	goto a
cv:
	dF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dh != 0 {
		goto cw
	}
	dG = dF
cx:
	hD = m.Env.PyLong_FromLong(m, dG+1)
	a = m.M
	ah = hD
	goto j
cg:
	he = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[424])))
	if aH == 0 {
		goto cy
	}
	hf = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, dj)
	a = m.M
	w = hf
cz:
	if w != 0 {
		goto cA
	}
	n = 355
	i = d
	goto a
ch:
	g3 = m.Env.PyObject_GetAttr(m, b, de)
	a = m.M
	k = g3
	goto ci
cj:
	df = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g4 = m.G36
	g5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[427])))
	if df != g4 {
		goto cB
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aZ&1 == 0 {
		goto cC
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dg {
		H = ae
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dg + 1
	H = ae
	goto z
cB:
	hb = m.G35
	if df != hb {
		goto cD
	}
	ip = *(*float64)(unsafe.Add(a, uint32(k)+8))
	hc = m.Env.PyFloat_FromDouble(m, base.F64_add(ip, float64(1)))
	a = m.M
	ah = hc
	goto j
cC:
	dh = aZ & 2
	di = int32(uint32(aZ) >> 3)
	if di == 1 {
		goto cv
	}
	if di != 2 {
		goto cE
	}
	ik = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	il = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	eO = ik<<30 | il
	if dh != 0 {
		goto cF
	}
	eP = eO
cG:
	g6 = m.Env.PyLong_FromLongLong(m, eP+1)
	a = m.M
	ah = g6
	goto j
cE:
	g7 = m.G36
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+48))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	ah = ha
	goto j
cF:
	eP = 0 - eO
	goto cG
cD:
	hd = m.Env.PyNumber_InPlaceAdd(m, k, ae)
	a = m.M
	ah = hd
	goto j
cy:
	hg = m.Env.PyObject_GetAttr(m, b, dj)
	a = m.M
	w = hg
	goto cz
cA:
	hh = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[425])))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if dl == 0 {
		goto cH
	}
	hj = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, b, dk)
	a = m.M
	D = hj
cI:
	dm = 0
	dn = 355
	if D != 0 {
		goto cJ
	}
	T = dm
	U = 0
	V = w
	W = dn
	X = d
	goto m
cH:
	hk = m.Env.PyObject_GetAttr(m, b, dk)
	a = m.M
	D = hk
	goto cI
cJ:
	do = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+52))
	dq = *(*int32)(unsafe.Add(a, uint32(do)+56))
	if dq == 0 {
		goto ap
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if dr == 0 {
		goto ap
	}
	hl = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, w, D)
	a = m.M
	h = hl
aq:
	if h == 0 {
		T = dm
		U = D
		V = w
		W = dn
		X = d
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto ar
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	dw = 1
	hp = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[433])))
	if h == dx {
		aI = dw
		goto r
	}
	hq = m.G5
	if h == hq {
		goto at
	}
	hr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hs = m.G17
	if hr != hs {
		goto cK
	}
	ht = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ht != 1 {
		goto at
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a0 = ao & 32
	dy = int32(uint32(ao)>>2) & 7
	if dy == 1 {
		goto cL
	}
	if dy != 2 {
		goto cM
	}
	if a0 == 0 {
		goto cN
	}
	if ao&64 != 0 {
		goto cO
	}
	dz = 28
cP:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(h+dz))))
	ap = hu
s:
	if ap == 58 {
		aI = dw
		goto r
	}
at:
	aI = 0
	goto r
ap:
	if dp == 0 {
		goto cQ
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	if hm != 0 {
		hn = Fn8460(m, w, D)
		a = m.M
		h = hn
		goto aq
	}
cQ:
	ho = Fn8461(m, w, D)
	a = m.M
	h = ho
	goto aq
cK:
	dD = 0
	hC = m.Env.PyObject_RichCompare(m, h, dx, int32(2))
	a = m.M
	dE = Fn8437(m, hC)
	a = m.M
	if dD <= dE {
		aI = dE
		goto r
	}
	aq = h
	ar = dD
	as = 355
	at = d
	goto v
cM:
	if a0 == 0 {
		goto cR
	}
	if ao&64 != 0 {
		goto cS
	}
	dB = 28
cT:
	dC = h + dB
cU:
	hB = *(*int32)(unsafe.Add(a, uint32(dC)))
	ap = hB
	goto s
cN:
	hy = *(*int32)(unsafe.Add(a, uint32(h)+28))
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(hy))))
	ap = hz
	goto s
cL:
	if a0 == 0 {
		goto cV
	}
	if ao&64 != 0 {
		goto cW
	}
	dA = 28
cX:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(h+dA))))
	ap = hv
	goto s
cO:
	dz = 20
	goto cP
cV:
	hw = *(*int32)(unsafe.Add(a, uint32(h)+28))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	ap = hx
	goto s
cW:
	dA = 20
	goto cX
cR:
	hA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dC = hA
	goto cU
cS:
	dB = 20
	goto cT
cw:
	dG = 0 - dF
	goto cx
cr:
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dP {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dP + 1
cY:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dQ
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Q = m.Env.PyObject_VectorcallMethod(m, hT, c+56, int32(-2147483647), dQ)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dR {
		goto au
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	if dS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
au:
	if Q != 0 {
		goto cZ
	}
	n = 358
	i = d
	goto a
cs:
	hH = m.Env.PyObject_GetAttr(m, b, dJ)
	a = m.M
	l = hH
	goto ct
cu:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hI = m.G36
	hJ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[427])))
	if dL != hI {
		goto c0
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a1&1 == 0 {
		goto c1
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		G = af
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	G = af
	goto A
c0:
	hP = m.G35
	if dL != hP {
		goto c2
	}
	iq = *(*float64)(unsafe.Add(a, uint32(l)+8))
	hQ = m.Env.PyFloat_FromDouble(m, base.F64_add(iq, float64(1)))
	a = m.M
	ag = hQ
	goto k
c1:
	dN = a1 & 2
	dO = int32(uint32(a1) >> 3)
	if dO == 1 {
		goto bv
	}
	if dO != 2 {
		goto c3
	}
	im = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	in = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	eQ = im<<30 | in
	if dN != 0 {
		goto c4
	}
	eR = eQ
c5:
	hK = m.Env.PyLong_FromLongLong(m, eR+1)
	a = m.M
	ag = hK
	goto k
c3:
	hL = m.G36
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+48))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, l, af)
	a = m.M
	ag = hO
	goto k
c4:
	eR = 0 - eQ
	goto c5
c2:
	hR = m.Env.PyNumber_InPlaceAdd(m, l, af)
	a = m.M
	ag = hR
	goto k
cZ:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	hU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[425])))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if dW == 0 {
		goto c6
	}
	hW = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, b, dV)
	a = m.M
	R = hW
c7:
	if R != 0 {
		goto c8
	}
	dX = m.G1
	Fn8378(m, dX+36105, 359, dX+1789)
	a = m.M
	eG = c
	a5 = Q
	goto G
c6:
	hX = m.Env.PyObject_GetAttr(m, b, dV)
	a = m.M
	R = hX
	goto c7
c8:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[427])))
	dY = 1
	S = Fn8444(m, R, hZ, dY, dY)
	a = m.M
	if S == 0 {
		I = R
		J = 359
		K = Q
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dZ {
		goto aw
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d0
	if d0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	h0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[425])))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(h1)+76))
	if d2 == 0 {
		goto c9
	}
	h2 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, b, d1, S)
	a = m.M
	d3 = h2
da:
	d4 = 0
	if d4 <= d3 {
		goto db
	}
	o = S
	p = d4
	q = 359
	r = Q
	goto b
c9:
	h3 = m.Env.PyObject_SetAttr(m, b, d1, S)
	a = m.M
	d3 = h3
	goto da
db:
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if !(d5 <= 1073741823) {
		z = Q
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d6
	if d6 != 0 {
		z = Q
		goto f
	}
	d7 = S
	d8 = Q
	goto ag
by:
	ea = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ea
	a6 = ea
	aO = z
	aP = c
	a7 = z
	goto H
bw:
	ec = 0 - eb
	goto bx
bs:
	h8 = m.Env.PyObject_SetAttr(m, b, ef, G)
	a = m.M
	eh = h8
	goto bt
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(G)))
	if !(ei <= 1073741823) {
		E = 0
		goto d
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	a2 = 0
	if ej == a2 {
		a3 = G
		a4 = a2
		goto y
	}
	E = a2
	goto d
bp:
	ic = m.Env.PyObject_SetAttr(m, b, em, H)
	a = m.M
	eo = ic
	goto bq
br:
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(eq <= 1073741823) {
		E = 1
		goto d
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = er
	es = 1
	if er != 0 {
		E = es
		goto d
	}
	a3 = H
	a4 = es
	goto y
bo:
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ex {
		aB = E
		goto x
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ey
	if ey != 0 {
		aB = E
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aB = E
	goto x
}
