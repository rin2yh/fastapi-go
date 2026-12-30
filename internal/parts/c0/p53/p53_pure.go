//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p52"
	"unsafe"
)

func Fn286(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+644160)
	return b
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 113681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 30434
	fL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aM
	}
	b8 = ae + 6331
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
	fO = m.Env.PyErr_Format(m, fN, ae+123345, b)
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
	Fn388(m, fB+113662, 1473, fB+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd + 113681
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd + 30434
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, bd+123345, b+80)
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
	d = Fn399(m, ag, ck, cl)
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
	fE = Fn524(m, l3, l1+l2<<2, b+128, bm, b+112, l2, bi, fD+113681, bm)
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
	b8 = ae + 7301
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
	Fn388(m, fc+113662, o, fc+2422)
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
	cf = Fn410(m, br)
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
	cF = Fn399(m, ai, cC, cD)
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
	cx = Fn410(m, bu)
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
	e = Fn642(m, F, L)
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
	at = Fn382(m, hj)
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
	ao = Fn382(m, g7)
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
	g2 = Fn553(m)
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
	d4 = 30434
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3 + d4
	g3 = m.G25
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, d3+59554, b+64)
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
	gT = m.Env.PyErr_Format(m, gS, gQ+123429, b+32)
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
	dC = 30434
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB + dC
	gU = m.G25
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, dB+59554, b+48)
	a = m.M
	bE = dA
	bF = bA
	goto z
b2:
	dC = 123923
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
	gZ = Fn556(m, gY)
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
	d4 = 123923
	goto bW
bK:
	if 1073741823 < aX {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
b6:
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[13])))
	ap = Fn382(m, hb)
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
	ar = Fn382(m, hf)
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
	T = Fn382(m, hn)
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
	au = Fn536(m, T, e)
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
	av = Fn382(m, hp)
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
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 42133
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 30434
	g4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aT
	}
	cN = aq + 6331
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
	g7 = m.Env.PyErr_Format(m, g6, aq+123345, b)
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
	Fn388(m, gS+42122, 5970, gS+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK + 42133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK + 30434
	iI = m.G10
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, bK+123345, b+32)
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
	Fn388(m, gs+42122, z, gs+2422)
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
	gZ = Fn524(m, l3, l1+l2<<2, b+80, bT, b+64, l2, bP, gY+42133, bT)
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
	cN = aq + 7301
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
	cT = Fn410(m, bZ)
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
	d = Fn399(m, at, c2, c3)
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
	ih = Fn440(m, eF, ig)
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
	aA = Fn393(m, d, ij, 1, cr)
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
	hw = Fn707(m, b+108)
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
	hF = Fn399(m, aw, dI, dJ)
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
	dD = Fn410(m, b8)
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
	h4 = Fn707(m, b+108)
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
	ah = Fn590(m, g, F, ej)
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
	ei = Fn410(m, cj)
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
	id = Fn399(m, az, et, eu)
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
	ai = Fn572(m, bY, ah, el)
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
	ay = Fn667(m, g, L)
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
	O = Fn399(m, il, b+80|4, -2147483645)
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
	iH = Fn440(m, fu, iG)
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
	an = Fn590(m, o, w, e7)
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
	e6 = Fn410(m, cz)
	a = m.M
	if e6 == 0 {
		goto aH
	}
	p = e6
	goto aK
cm:
	e8 = 0
	aD = Fn572(m, o, an, e8)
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
	bs = Fn399(m, aE, fg, ff)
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
	fy = Fn590(m, q, aF, fx)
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
func Fn4705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, fg, b, c, fh, fi, a3, bv, fj, fk, fl, fm, bw, a4, fn, bx int32
	var fo, fp, s, fq, fr, fs, ft, by, bz, a5, a6, a7, a8, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, fu, bP, fv, a9 int32
	var fw, ak, bQ, bR, fx, fy, fz, bS, ba, A, fA, fB, aE, bb, bT, bU int32
	var bV, bW, bX, al, R, bY, bZ, S, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var aF, b8, b9, bc, ca, cb, cc, cd, fC, bd, fD, am, ce, cf, fE, fF int32
	var fG, cg, x, fH, fI, aG, be, ch, ci, cj, ck, cl, T, cm, cn, fJ int32
	var fK, an, co, fL, aH, cp, cq, bf, cr, cs, ct, cu, B, cv, fM, cw int32
	var cx, I, fN, cy, cz, fO, fP, cA, k, cB, fQ, cC, cD, J, cE, cF int32
	var cG, aI, fR, K, cH, fS, aJ, aK, cI, cJ, cK, cL, ao, U, cM, cN int32
	var cO, aL, cP, cQ, cR, cS, cT, cU, cV, cW, cX, fT, bg, L, fU, cY int32
	var bh, cZ, bi, c0, fV, p, q, r, fW, c1, bj, fX, c2, fY, fZ, f0 int32
	var f1, c3, f2, c4, bk, f3, c5, f4, f5, u, c6, c7, f6, f7, bl, c8 int32
	var c9, aM, da, db, f8, f9, ap, dc, dd, ga, gb, C, gc, de, gd, df int32
	var ge, gf, v, dg, dh, di, dj, aq, gg, gh, gi, gj, V, gk, gl, W int32
	var ar, dk, dl, bm, bn, dm, dn, aN, N, as, aO, X, do, dp, dq, dr int32
	var gm, ds, dt, du, dv, D, E, F, G, H, gn, dw, bo, gp, dx, gq int32
	var gr, dy, dz, dA, O, dB, Y, dC, dD, gs, gt, Z, dE, dF, gu, gv int32
	var aa, dG, dH, dI, dJ, dK, dL, dM, aP, dN, dO, bp, dP, dQ, at, au int32
	var av, aw, P, dR, gw, gx, gy, ab, dS, dT, dU, dV, dW, aQ, dX, dY int32
	var bq, dZ, d0, ac, ad, y, ae, Q, d1, d2, gz, gA, ax, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, gB, ee, gC, ef, gD, gE, gF, eg int32
	var gG, gH, gI, gJ, af, eh, ei, ej, ek, gK, gL, br, bs, el, em, ay int32
	var az, aA, aB, aC, aR, en, eo, d, e, f, g, h, aS, ep, eq, l int32
	var w, o, n, z, aT, er, es, et, gM, gN, gO, ag, gP, eu, gQ, gR int32
	var gS, ev, gT, gU, gV, gW, t, ew, ex, ey, ez, gX, gY, gZ, g0, g1 int32
	var bt, eA, eB, g2, g3, g4, g5, bu, aU, eC, eD, eE, aV, eF, eG, eH int32
	var aW, eI, eJ, eK, aX, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, g6 int32
	var eV, aY, eW, eX, eY, eZ, aD, aZ, e0, e1, i, j, a0, e2, e3, e4 int32
	var e5, ah, a1, e6, e7, a2, e8, e9, g7, fa, ai, g8, fb, fc int32
	var fd, fe, ff int64
	aj = 0
	fg = m.G0
	b = fg - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fh {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	case 4:
		goto aI
	default:
		fb = b
		fc = aj
	}
aJ:
	m.G0 = fb + 32
	return fc
g:
	g8 = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	fb = ai
	fc = g8
	goto aJ
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	ai = b
	goto g
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a1 == 0 {
		goto j
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e6 {
		goto j
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e7
	if e7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a2 == 0 {
		goto k
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e8 {
		goto k
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e9
	if e9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
k:
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if g7 == 0 {
		goto e
	}
	fa = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, fa+36177, ah, fa+2647)
	a = m.M
	goto e
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a0 == 0 {
		goto l
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e2 {
		goto l
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e3
	if e3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
l:
	if i == 0 {
		ah = j
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		ah = j
		goto f
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		ah = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ah = j
	goto f
h:
	i = 0
	j = 327
	goto b
i:
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = w
	if aY == 0 {
		goto m
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eW {
		goto m
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eX
	if eX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eY {
		goto n
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eZ
	if eZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aD = 0
	aZ = 327
	if n == aD {
		i = aD
		j = aZ
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e0 {
		i = aD
		j = aZ
		goto b
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e1
	if e1 != 0 {
		i = aD
		j = aZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = aD
	j = aZ
	goto b
d:
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < eU {
		goto e
	}
	g6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g6))) = eU + 1
	goto e
G:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	goto d
c:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aT == 0 {
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto o
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
o:
	et = m.G1
	Fn4407(m, et+36134, z, et+2647)
	a = m.M
	Fn4680(m, l1, b+24, b+20, b+16)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gO
	ag = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if ag == 0 {
		goto i
	}
	gP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(gP)+64))
	if eu != 0 {
		goto aK
	}
	gQ = m.Env.PyObject_Call(m, o, ag, int32(0))
	a = m.M
	t = gQ
H:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto I
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	ey = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ey {
		goto J
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ez
	if ez != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
J:
	if t == 0 {
		goto i
	}
	gX = m.G31
	if t == gX {
		goto K
	}
	gY = m.G30
	if t == gY {
		goto K
	}
	gZ = m.G5
	if t != gZ {
		goto aL
	}
K:
	g0 = m.G31
	bt = base.B2i32(t == g0)
aM:
	eA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eA {
		goto L
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	if eB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if bt < 0 {
		goto i
	}
	if bt != 0 {
		goto aN
	}
	g2 = m.Env.PyThreadState_Get(m)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4437(m, g2, g3, g4, g5)
	a = m.M
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	goto i
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aS == 0 {
		l = d
		w = e
		o = f
		n = g
		z = h
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ep {
		l = d
		w = e
		o = f
		n = g
		z = h
		goto c
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eq
	if eq != 0 {
		l = d
		w = e
		o = f
		n = g
		z = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	l = d
	w = e
	o = f
	n = g
	z = h
	goto c
M:
	aR = 332
	if ay == 0 {
		d = az
		e = aA
		f = aB
		g = aC
		h = aR
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < en {
		d = az
		e = aA
		f = aB
		g = aC
		h = aR
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eo
	if eo != 0 {
		d = az
		e = aA
		f = aB
		g = aC
		h = aR
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	e = aA
	f = aB
	g = aC
	h = aR
	goto a
p:
	br = 0
	bs = 327
	el = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < el {
		i = br
		j = bs
		goto b
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = em
	if em != 0 {
		i = br
		j = bs
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = br
	j = bs
	goto b
aO:
	gK = m.G4
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.Env.PyErr_SetObject(m, gL, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto p
N:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	d1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = d1 + 1
aP:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d2
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	ax = m.Env.PyObject_VectorcallMethod(m, gA, b+4, int32(-2147483647), d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d3 {
		goto O
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d4
	if d4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if ax != 0 {
		goto aQ
	}
	l = ac
	w = ad
	o = y
	n = ae
	z = 337
	goto c
P:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dR + 1
aR:
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gw
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	ab = m.Env.PyObject_VectorcallMethod(m, gy, b+4, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if ab != 0 {
		goto aS
	}
	l = at
	w = au
	o = av
	n = aw
	z = 336
	goto c
q:
	gn = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[34])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gp)+76))
	if dx == 0 {
		goto aT
	}
	gq = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, bo, dw, D)
	a = m.M
	dy = gq
aU:
	if dy < 0 {
		ay = D
		az = E
		aA = F
		aB = G
		aC = H
		goto M
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto R
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	dB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dB + 1
aV:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dC {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC + 1
aW:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dD
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	Z = m.Env.PyObject_VectorcallMethod(m, gt, b+4, int32(-2147483647), dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dE {
		goto S
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF
	if dF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
S:
	if Z != 0 {
		goto aX
	}
	d = E
	e = F
	f = G
	g = H
	h = 335
	goto a
T:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc
	cd = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[36])))
	bd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[37])))
	fD = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bd, fD)
	a = m.M
	if am == cc {
		goto aY
	}
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ce {
		x = am
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ce + 1
	x = am
U:
	fH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fI = m.G43
	if fH == fI {
		goto aZ
	}
	cl = b + 8
	T = x
	cm = 0
	cn = -2147483648
a0:
	fJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	fK = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	if an == 0 {
		cv = T
		goto a1
	}
	co = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = co + 1
a2:
	fL = m.Env.PyObject_Vectorcall(m, T, cl, cn, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fL
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aH == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B != 0 {
		goto a3
	}
	cv = 0
a1:
	i = cv
	j = 327
	goto b
X:
	fA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fB = m.G43
	if fA == fB {
		goto a4
	}
	bX = b + 8
	al = A
	R = 0
	bY = -2147483648
a5:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	S = Fn4403(m, al, bX, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	if R == bZ {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		goto s
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b1
	if b1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b2 {
		goto Y
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b3
	if b3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Y:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4
	if S != 0 {
		goto a6
	}
	i = b4
	j = 326
	goto b
Z:
	i = 0
	j = 326
	goto b
aa:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto ab
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bM
	if bJ == bM {
		goto a7
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		goto e
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = bO + 1
	goto e
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ff
	bH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ff
	if l2 != 0 {
		ac = bF
		ad = bI
		y = bG
		ae = bH
		goto N
	}
	d = bF
	e = bI
	f = bG
	g = bH
	h = 336
	goto a
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = fe
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = fe
	if l2 != 0 {
		at = bB
		au = bE
		av = bC
		aw = bD
		goto P
	}
	d = bB
	e = bE
	f = bC
	g = bD
	h = 335
	goto a
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = fd
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = fd
	if l2 != 0 {
		goto a8
	}
	d = a5
	e = a8
	f = a6
	g = a7
	h = 332
	goto a
aF:
	if l2 == 0 {
		goto Z
	}
	goto T
aE:
	fi = m.G5
	if l2 == fi {
		goto a9
	}
	a3 = 0
	bv = 322
	if l2 == a3 {
		i = a3
		j = bv
		goto b
	}
	fj = m.G1
	fk = m.G10
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	m.Env.PyErr_SetString(m, fl, fj+78268)
	a = m.M
	i = a3
	j = bv
	goto b
a9:
	fm = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[39])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if bx == 0 {
		goto ba
	}
	fo = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, a4, bw)
	a = m.M
	s = fo
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s != 0 {
		goto bc
	}
	ah = 323
	goto f
ba:
	fp = m.Env.PyObject_GetAttr(m, a4, bw)
	a = m.M
	s = fp
	goto bb
bc:
	fq = m.G31
	if s == fq {
		goto ac
	}
	fr = m.G30
	if s == fr {
		goto ac
	}
	fs = m.G5
	if s != fs {
		goto bd
	}
ac:
	ft = m.G31
	bJ = base.B2i32(s == ft)
	goto aa
bd:
	by = 0
	bz = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if by <= bz {
		bJ = bz
		goto aa
	}
	i = by
	j = 323
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bA {
		D = l2
		E = a5
		F = a8
		G = a6
		H = a7
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bA + 1
	D = l2
	E = a5
	F = a8
	G = a6
	H = a7
	goto q
a7:
	bP = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[36])))
	a9 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[40])))
	fw = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fv, a9, fw)
	a = m.M
	if ak == 0 {
		goto be
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	A = ak
	goto X
be:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto ad
	}
	fx = m.G11
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, bR, fy)
	a = m.M
	if fz != 0 {
		goto bg
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS
	i = bS
	j = 326
	goto b
ad:
	ba = Fn4410(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	if ba != 0 {
		A = ba
		goto X
	}
	goto Z
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
a4:
	aE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bT {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bT + 1
bh:
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bU + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto ae
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	bX = b + 4
	al = aE
	R = bb
	bY = 1
	goto a5
a6:
	b5 = Fn4677(m, l0, S, b+28)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto af
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if b5 == 1 {
		goto bj
	}
	if b5 != 0 {
		ah = 326
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ca {
		goto ag
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cb
	if cb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto T
bj:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ai = b
	goto g
aY:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bk
	}
	fE = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, cf, fF)
	a = m.M
	if fG == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cg = Fn4410(m, bd)
	a = m.M
	if cg == 0 {
		goto h
	}
	x = cg
	goto U
aZ:
	aG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	be = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ch {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ch + 1
bl:
	ci = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ci {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ci + 1
bm:
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		goto ah
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	if ck != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	cl = b + 4
	T = be
	cm = aG
	cn = 1
	goto a0
a3:
	fM = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[41])))
	I = m.Env.X_PyType_Lookup(m, cw, cx)
	a = m.M
	if I == 0 {
		goto bn
	}
	fN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fN)+136))
	if cy != 0 {
		goto bo
	}
	cz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cz {
		k = I
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cz + 1
	k = I
ai:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	fQ = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[42])))
	J = m.Env.X_PyType_Lookup(m, cC, cD)
	a = m.M
	if J == cB {
		goto aO
	}
	cE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+136))
	if cF != 0 {
		goto bp
	}
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cG + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = J
	cH = cE
br:
	fS = m.G43
	if cH == fS {
		goto bs
	}
	ao = K
	U = 0
	cM = b + 8
	cN = -2147483648
bt:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	aL = Fn4403(m, ao, cM, cN)
	a = m.M
	if U == cO {
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cQ
	if cQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cR {
		goto aj
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cS
	if cS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aj:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cT
	if aL == cT {
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ak:
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bg = fT
bu:
	L = *(*int32)(unsafe.Add(a, uint32(bg)))
	if L == 0 {
		goto bv
	}
	fU = m.G5
	if L != fU {
		goto bw
	}
bv:
	cY = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if cY != 0 {
		bg = cY
		goto bu
	}
	bh = 0
	p = bh
	q = bh
	r = bh
bx:
	fW = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[39])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fX)+76))
	if c2 == 0 {
		goto by
	}
	fY = m.G31
	fZ = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, bj, c1, fY)
	a = m.M
	c3 = fZ
bz:
	if 0 <= c3 {
		goto bA
	}
	d = p
	e = q
	f = k
	g = r
	h = 328
	goto a
bo:
	cA = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, I, B, cw)
	a = m.M
	if cA == 0 {
		goto h
	}
	k = cA
	goto ai
bn:
	fO = m.G4
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	m.Env.PyErr_SetObject(m, fP, cx)
	a = m.M
	goto h
bp:
	aI = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, J, B, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	if aI == 0 {
		goto p
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	K = aI
	cH = fR
	goto br
bs:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cI + 1
bB:
	cJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cJ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cJ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	cK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cK {
		goto am
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cL
	if cL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	ao = aK
	U = aJ
	cM = b + 4
	cN = 1
	goto bt
bw:
	cZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cZ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ + 1
bD:
	bi = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c0 + 1
bE:
	fV = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	p = bi
	q = L
	r = fV
	goto bx
by:
	f0 = m.G31
	f1 = m.Env.PyObject_SetAttr(m, bj, c1, f0)
	a = m.M
	c3 = f1
	goto bz
bA:
	f2 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[34])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if c5 == 0 {
		goto bF
	}
	f4 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, bk, c4)
	a = m.M
	u = f4
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u != 0 {
		goto bH
	}
	d = p
	e = q
	f = k
	g = r
	h = 329
	goto a
bF:
	f5 = m.Env.PyObject_GetAttr(m, bk, c4)
	a = m.M
	u = f5
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c6 + 1
bI:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c7
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	bl = m.Env.PyObject_VectorcallMethod(m, f7, b+4, int32(-2147483647), c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c8 {
		goto an
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	if c9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	if bl == 0 {
		d = p
		e = q
		f = k
		g = r
		h = 330
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < da {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = da + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	db = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[33])))
	ap = m.Env.PyObject_VectorcallMethod(m, f9, b+4, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn4354(m, aM)
	a = m.M
	if ap == 0 {
		d = p
		e = q
		f = k
		g = r
		h = 331
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[45])))
	C = Fn4397(m, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if C == 0 {
		l = p
		w = q
		o = k
		n = r
		z = 332
		goto c
	}
	gc = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[46])))
	gd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if df == 0 {
		goto bK
	}
	ge = m.T0[df].(func(*base.Module, int32, int32) int32)(m, C, de)
	a = m.M
	v = ge
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	dg = 332
	if v == 0 {
		d = p
		e = q
		f = k
		g = r
		h = dg
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dh {
		goto ap
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = di
	if di != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	dj = 0
	aq = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[47])))
	gh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[48])))
	gi = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[36])))
	gj = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[49])))
	V = Fn4402(m, aq+730972, dj, gg, c, gh, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	if V != 0 {
		goto bM
	}
	l = p
	w = q
	o = k
	n = r
	z = 333
	goto c
bK:
	gf = m.Env.PyObject_GetAttr(m, C, de)
	a = m.M
	v = gf
	goto bL
bM:
	gk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gl = m.G43
	if gk == gl {
		goto bN
	}
	aN = b + 8
	N = v
	as = dj
	aO = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	X = Fn4403(m, N, aN, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	Fn4354(m, as)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < do {
		goto aq
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dp
	if dp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dq {
		goto ar
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dr
	if dr != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if X != 0 {
		goto bO
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = gm
	az = p
	aA = q
	aB = k
	aC = r
	goto M
bN:
	W = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dk {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dk + 1
bP:
	dl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dl {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dl + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	bm = 2
	bn = b + 4
	dm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dm {
		aN = bn
		N = W
		as = ar
		aO = bm
		goto v
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dn
	if dn != 0 {
		aN = bn
		N = W
		as = ar
		aO = bm
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aN = bn
	N = W
	as = ar
	aO = bm
	goto v
bO:
	ds = Fn4677(m, l0, X, b+28)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		goto as
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = du
	if du != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
as:
	if ds == 1 {
		goto bR
	}
	if ds != 0 {
		d = p
		e = q
		f = k
		g = r
		h = dg
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = dv
	E = p
	F = q
	G = k
	H = r
	goto q
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	Fn4430(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ai = b
	goto g
aT:
	gr = m.Env.PyObject_SetAttr(m, bo, dw, D)
	a = m.M
	dy = gr
	goto aU
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	aa = m.Env.PyObject_VectorcallMethod(m, gv, b+4, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dG {
		goto at
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if aa == 0 {
		l = E
		w = F
		o = G
		n = H
		z = 335
		goto c
	}
	dK = Fn4677(m, l0, aa, b+28)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dL {
		goto av
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dM
	if dM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if dK == 1 {
		goto bS
	}
	if dK != 0 {
		d = E
		e = F
		f = G
		g = H
		h = 335
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dP {
		goto aw
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dQ
	if dQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	at = E
	au = F
	av = G
	aw = H
	goto P
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dN {
		goto w
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dO
	if dO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ai = b
	goto g
aS:
	dU = Fn4677(m, l0, ab, b+28)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dV {
		goto ax
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dW
	if dW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if dU == 1 {
		goto bT
	}
	if dU != 0 {
		d = at
		e = au
		f = av
		g = aw
		h = 336
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dZ {
		goto ay
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = d0
	if d0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ac = at
	ad = au
	y = av
	ae = aw
	goto N
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dX {
		goto x
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dY
	if dY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ai = b
	goto g
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d5 {
		goto az
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d6
	if d6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
az:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d7
	if ac == d7 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d8 {
		goto y
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d9
	if d9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if ad == 0 {
		goto z
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ea {
		goto z
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eb
	if eb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	if ae == 0 {
		goto A
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ec {
		goto A
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ed
	if ed != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	if y == 0 {
		goto d
	}
	gB = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[51])))
	gC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(gC)+64))
	if ef != 0 {
		goto bU
	}
	gD = m.Env.PyObject_Call(m, y, ee, int32(0))
	a = m.M
	af = gD
aA:
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eh {
		goto aB
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ei
	if ei != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aB:
	if af == 0 {
		goto h
	}
	ej = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ej {
		goto d
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ek
	if ek != 0 {
		goto d
	}
	eS = af
	goto G
bU:
	gE = m.G1
	gF = m.Env.Py_EnterRecursiveCall(m, gE+19374)
	a = m.M
	if gF != 0 {
		goto aC
	}
	eg = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, y, ee, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eg != 0 {
		af = eg
		goto aA
	}
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG != 0 {
		goto aC
	}
	gH = m.G1
	gI = m.G12
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	m.Env.PyErr_SetString(m, gJ, gH+55649)
	a = m.M
aC:
	af = 0
	goto aA
aK:
	gR = m.G1
	gS = m.Env.Py_EnterRecursiveCall(m, gR+19374)
	a = m.M
	if gS != 0 {
		goto aD
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, o, ag, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		t = ev
		goto H
	}
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT != 0 {
		goto aD
	}
	gU = m.G1
	gV = m.G12
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	m.Env.PyErr_SetString(m, gW, gU+55649)
	a = m.M
aD:
	t = 0
	goto H
aL:
	g1 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bt = g1
	goto aM
aN:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aU == 0 {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eC {
		goto B
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eD
	if eD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
B:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eE
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aV == eE {
		goto C
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eF {
		goto C
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eG
	if eG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
C:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eH
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aW == eH {
		goto D
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eI {
		goto D
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eJ
	if eJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
D:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = w
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eL
	if aX == eL {
		goto E
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eM {
		goto E
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eN
	if eN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
E:
	if l == 0 {
		goto F
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eO {
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eP
	if eP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if n == 0 {
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		goto d
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	if eR != 0 {
		goto d
	}
	eS = n
	goto G
}
func Fn7102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, fx, b, c, fy, fz, bK, fA, fB, fC, fD, bL, a5, fE, bM, fF int32
	var fG, u, fH, fI, fJ, fK, bN, a6, fL, bO, bP, a7, a8, a9, ba, bQ int32
	var bR, fM, bb, fN, bc, bd, fO, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, fP, b2, fQ, fR, fS, b3, be, fT, b4, fU, fV, G, fW, b5, b6 int32
	var Q, fX, b7, b8, b9, H, fY, ca, cb, R, cc, cd, ce, az, fZ, S int32
	var cf, f0, aA, bf, cg, ch, ci, cj, ao, ag, ck, cl, cm, ap, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, f1, aB, cw, cx, bg, bh, aC, cy, e int32
	var bi, cz, cA, f2, bj, T, f3, cB, bk, cC, bl, cD, f4, q, r, s int32
	var f5, cE, bm, f6, cF, f7, f8, v, f9, ga, gb, gc, cG, cH, gd, ge int32
	var U, bn, cI, cJ, gf, gg, cK, cL, cM, cN, gh, cO, gi, gj, cP, gk int32
	var bo, gl, aq, cQ, cR, gm, gn, gp, bp, cS, cT, cU, cV, I, gq, cW int32
	var bq, gr, cX, gs, gt, J, br, cY, gu, bs, gv, ar, cZ, c0, gw, gx int32
	var gy, bt, as, gz, c1, bu, gA, gB, gC, c2, c3, gD, gE, V, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, aD, df, dg, dh, W, f, g int32
	var h, i, gF, di, bv, gG, dj, gH, gI, dk, dl, dm, dn, gJ, do, bw int32
	var gK, dp, gL, gM, X, dq, gN, bx, gO, at, dr, ds, gP, gQ, gR, by int32
	var ah, dt, du, dv, dw, dx, dy, gS, bz, gT, au, dz, dA, gU, gV, gW int32
	var bA, K, gX, gY, aE, aF, dB, dC, dD, dE, av, ai, dF, dG, dH, Y int32
	var dI, dJ, dK, dL, dM, dN, dO, gZ, dP, bB, g0, dQ, g1, g2, dR, dS int32
	var dT, dU, g3, dV, bC, g4, dW, g5, g6, g7, g8, dX, dY, g9, aG, dZ int32
	var ha, hb, d0, d1, aH, aI, aJ, aK, aL, aM, aN, j, k, l, n, o int32
	var p, aO, d2, d3, w, x, t, y, A, Z, d4, aP, d5, d6, d7, d8 int32
	var d9, aQ, ea, eb, ec, hc, hd, he, aj, hf, ed, hg, hh, hi, ee, hj int32
	var hk, hl, hm, aa, ef, eg, eh, ei, ej, ek, el, hn, em, en, ho, hp int32
	var hq, B, aw, L, C, N, hr, hs, ht, hu, hv, bD, eo, ep, hw, hx int32
	var hy, hz, bE, ak, D, E, eq, aR, er, es, et, eu, aS, ev, ew, aT int32
	var ex, ey, ez, aU, eA, eB, eC, aV, eD, eE, eF, aW, eG, eH, eI, eJ int32
	var eK, eL, eM, hA, eN, hB, eO, hC, hD, hE, eP, hF, hG, hH, hI, ab int32
	var eQ, eR, eS, eT, eU, eV, eW, hJ, aX, eX, eY, bF, bG, eZ, e0, e1 int32
	var hK, ax, O, z, P, e2, aY, e3, e4, e5, e6, e7, e8, bH, e9, hL int32
	var fa, hM, fb, hN, hO, hP, fc, hQ, hR, hS, hT, ac, fd, fe, ff, fg int32
	var fh, fi, fj, hU, aZ, fk, fl, bI, bJ, a0, fm, ay, d, a1, fn, fo int32
	var ad, F, al, a2, fp, fq, a3, fr, fs, hV, ft, ae, am, af, hW, fu int32
	var fv int32
	var fw, a4 int64
	an = 0
	fx = m.G0
	b = fx - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fy {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5:
		goto aM
	default:
		fu = b
		fv = an
	}
aN:
	m.G0 = fu + 32
	return fv
d:
	hW = *(*int32)(unsafe.Add(a, uint32(af)+28))
	fu = af
	fv = hW
	goto aN
e:
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = -1
	Fn6845(m, ae)
	a = m.M
	af = am
	goto d
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if a2 == 0 {
		goto o
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fp {
		goto o
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fq
	if fq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if a3 == 0 {
		goto p
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fr {
		goto p
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fs
	if fs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
p:
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hV == 0 {
		ae = ad
		am = F
		goto e
	}
	Fn7095(m, 0)
	a = m.M
	ft = m.G1
	Fn6832(m, ft+54399, al, ft+1506)
	a = m.M
	ae = ad
	am = F
	goto e
a:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a1 == 0 {
		ad = l0
		F = b
		al = d
		goto f
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fn {
		ad = l0
		F = b
		al = d
		goto f
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fo
	if fo != 0 {
		ad = l0
		F = b
		al = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	ad = l0
	F = b
	al = d
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	ae = l0
	am = b
	goto e
M:
	if 1073741823 < bJ {
		ay = a0
		goto h
	}
	fm = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fm
	if fm != 0 {
		ay = a0
		goto h
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	ay = a0
	goto h
i:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = ax
	if aY == 0 {
		goto q
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e3 {
		goto q
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e4
	if e4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
q:
	if O == 0 {
		goto r
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e5 {
		goto r
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e6
	if e6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	if P == 0 {
		goto s
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e7 {
		goto s
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e8
	if e8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e9
	if z == e9 {
		ay = bH
		goto h
	}
	hL = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[52])))
	hM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(hM)+64))
	if fb != 0 {
		goto aO
	}
	hN = m.Env.PyObject_Call(m, z, fa, int32(0))
	a = m.M
	ac = hN
N:
	fd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fd {
		goto O
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fe
	if fe != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	ff = 95
	if ac == 0 {
		d = ff
		goto a
	}
	fg = Fn7091(m, l0, ac, b+28)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fh {
		goto P
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fi
	if fi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	if fg == 1 {
		goto aP
	}
	if fg != 0 {
		d = ff
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(fj)))
	bI = fj
	bJ = hU
	a0 = bH
	goto M
j:
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		ae = l0
		am = b
		goto e
	}
	hK = m.G5
	*(*int32)(unsafe.Add(a, uint32(hK))) = e1 + 1
	ae = l0
	am = b
	goto e
Q:
	if 1073741823 < bG {
		goto j
	}
	eZ = bG + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eZ
	if eZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto j
aQ:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aT == 0 {
		goto t
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ex {
		goto t
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ey
	if ey != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
t:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ez
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aU == ez {
		goto u
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eA {
		goto u
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eB
	if eB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eC
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aV == eC {
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eD {
		goto v
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eE
	if eE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
v:
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aw
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG
	if aW == eG {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eH {
		goto w
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eI
	if eI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
w:
	if L == 0 {
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eJ {
		goto x
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eK
	if eK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if N == 0 {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eL {
		goto y
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eM
	if eM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if C == 0 {
		goto j
	}
	hA = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[52])))
	hB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(hB)+64))
	if eO != 0 {
		goto aR
	}
	hC = m.Env.PyObject_Call(m, C, eN, int32(0))
	a = m.M
	ab = hC
R:
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		goto S
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	eS = 95
	if ab == 0 {
		d = eS
		goto a
	}
	eT = Fn7091(m, l0, ab, b+28)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eU {
		goto T
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eV
	if eV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
T:
	if eT == 1 {
		goto aS
	}
	if eT != 0 {
		d = eS
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(eW)))
	bF = eW
	bG = hJ
	goto Q
g:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = ak
	if aR == 0 {
		goto z
	}
	er = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < er {
		goto z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = es
	if es != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto A
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	aS = 95
	if E == 0 {
		d = aS
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ev {
		d = aS
		goto a
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ew
	if ew != 0 {
		d = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = aS
	goto a
B:
	hr = m.G31
	if B == hr {
		goto U
	}
	hs = m.G30
	if B == hs {
		goto U
	}
	ht = m.G5
	if B != ht {
		goto aT
	}
U:
	hu = m.G31
	bD = base.B2i32(B == hu)
aU:
	eo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eo {
		goto V
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ep
	if ep != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if bD < 0 {
		ak = aw
		D = L
		E = N
		goto g
	}
	if bD != 0 {
		goto aQ
	}
	hw = m.Env.PyThreadState_Get(m)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn6863(m, hw, hx, hy, hz)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE
	ak = aw
	D = L
	E = N
	goto g
c:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d4
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aP == d4 {
		goto C
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		goto C
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d6
	if d6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d7
	if A == d7 {
		goto D
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d8 {
		goto D
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d9
	if d9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aQ == 0 {
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ea {
		goto E
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eb
	if eb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	ec = m.G1
	Fn6832(m, ec+54373, Z, ec+1506)
	a = m.M
	Fn7094(m, l1, b+20, b+16, b+24)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = he
	aj = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if aj == 0 {
		ak = w
		D = x
		E = y
		goto g
	}
	hf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hf)+64))
	if ed != 0 {
		goto aV
	}
	hg = m.Env.PyObject_Call(m, t, aj, int32(0))
	a = m.M
	aa = hg
W:
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ef {
		goto X
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eg
	if eg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	eh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eh {
		goto Y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ei
	if ei != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	if aa == 0 {
		ak = w
		D = x
		E = y
		goto g
	}
	ej = Fn7091(m, l0, aa, b+28)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ek {
		goto Z
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = el
	if el != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Z:
	if ej == 1 {
		goto aW
	}
	if ej != 0 {
		ak = w
		D = x
		E = y
		goto g
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = em
	B = hn
	aw = w
	L = x
	C = em
	N = y
	goto B
b:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aO == 0 {
		w = j
		x = k
		t = l
		y = n
		A = o
		Z = p
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d2 {
		w = j
		x = k
		t = l
		y = n
		A = o
		Z = p
		goto c
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d3
	if d3 != 0 {
		w = j
		x = k
		t = l
		y = n
		A = o
		Z = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	w = j
	x = k
	t = l
	y = n
	A = o
	Z = p
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	j = aI
	k = aJ
	l = aK
	n = aL
	o = aM
	p = aN
	goto b
F:
	gF = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[53])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gG)+76))
	if dj == 0 {
		goto aX
	}
	gH = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, bv, di, W)
	a = m.M
	dk = gH
aY:
	dl = 0
	if dl <= dk {
		goto aZ
	}
	j = f
	k = g
	l = h
	n = i
	o = dl
	p = 99
	goto b
aa:
	gq = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[54])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if cX == 0 {
		goto a0
	}
	gs = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, bq, cW)
	a = m.M
	J = gs
a1:
	br = 99
	if J != 0 {
		goto a2
	}
	j = q
	k = r
	l = e
	n = s
	o = 0
	p = br
	goto b
ab:
	j = cS
	k = cT
	l = cU
	n = cV
	o = 0
	p = 99
	goto b
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	if cK == cN {
		goto a3
	}
	gh = m.G31
	cO = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < cO {
		goto a4
	}
	gi = m.G31
	*(*int32)(unsafe.Add(a, uint32(gi))) = cO + 1
a4:
	gj = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gj
	ax = q
	O = r
	z = e
	P = s
	goto i
m:
	d = 95
	goto a
a5:
	gf = m.G4
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetObject(m, gg, b6)
	a = m.M
	goto m
k:
	bn = 95
	cI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cI {
		d = bn
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cJ
	if cJ != 0 {
		d = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = bn
	goto a
a6:
	gd = m.G4
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	m.Env.PyErr_SetObject(m, ge, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	U = H
	goto k
n:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ae:
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bj = f2
a7:
	T = *(*int32)(unsafe.Add(a, uint32(bj)))
	if T == 0 {
		goto a8
	}
	f3 = m.G5
	if T != f3 {
		goto a9
	}
a8:
	cB = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cB != 0 {
		bj = cB
		goto a7
	}
	bk = 0
	q = bk
	r = bk
	s = bk
ba:
	f5 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[55])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cF == 0 {
		goto bb
	}
	f7 = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, bm, cE)
	a = m.M
	v = f7
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if v != 0 {
		goto bd
	}
	w = q
	x = r
	t = e
	y = s
	A = 0
	Z = 96
	goto c
af:
	if 1073741823 < bh {
		e = aC
		goto n
	}
	cy = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cy
	if cy != 0 {
		e = aC
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	e = aC
	goto n
ag:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto ah
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	if bZ == 0 {
		goto be
	}
	fP = m.G30
	b2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < b2 {
		goto bf
	}
	fQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(fQ))) = b2 + 1
bf:
	fR = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fR
	ae = l0
	am = b
	goto e
aM:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bW
	if l2 == bW {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bX {
		ay = bV
		goto h
	}
	bY = bX + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bY
	bI = l2
	bJ = bY
	a0 = bV
	goto M
aL:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if l2 == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bU
	bF = l2
	bG = bU
	goto Q
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a4
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a4
	bc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a4
	fO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fO
	if l2 == 0 {
		ak = bd
		D = bb
		E = bc
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bS {
		B = l2
		aw = bd
		L = bb
		C = bR
		N = bc
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bS + 1
	B = l2
	aw = bd
	L = bb
	C = bR
	N = bc
	goto B
aJ:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fw
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fw
	if l2 == 0 {
		cS = ba
		cT = a7
		cU = a8
		cV = a9
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bQ {
		W = l2
		f = ba
		g = a7
		h = a8
		i = a9
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bQ + 1
	W = l2
	f = ba
	g = a7
	h = a8
	i = a9
	goto F
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fL
	if l2 == 0 {
		U = a6
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bO {
		e = a6
		goto n
	}
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP
	bg = l2
	bh = bP
	aC = a6
	goto af
aH:
	fz = m.G5
	if l2 == fz {
		goto bg
	}
	bK = 91
	if l2 == 0 {
		d = bK
		goto a
	}
	fA = m.G1
	fB = m.G10
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	m.Env.PyErr_SetString(m, fC, fA+78268)
	a = m.M
	d = bK
	goto a
bg:
	fD = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[55])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if bM == 0 {
		goto bh
	}
	fF = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, a5, bL)
	a = m.M
	u = fF
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u != 0 {
		goto bj
	}
	ad = l0
	F = b
	al = 92
	goto f
bh:
	fG = m.Env.PyObject_GetAttr(m, a5, bL)
	a = m.M
	u = fG
	goto bi
bj:
	fH = m.G31
	if u == fH {
		goto ai
	}
	fI = m.G30
	if u == fI {
		goto ai
	}
	fJ = m.G5
	if u != fJ {
		goto bk
	}
ai:
	fK = m.G31
	bZ = base.B2i32(u == fK)
	goto ag
bk:
	bN = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= bN {
		bZ = bN
		goto ag
	}
	d = 92
	goto a
be:
	fS = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[56])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(be)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if b4 == 0 {
		goto bl
	}
	fU = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, be, b3)
	a = m.M
	G = fU
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	if G != 0 {
		goto bn
	}
	ad = l0
	F = b
	al = 95
	goto f
bl:
	fV = m.Env.PyObject_GetAttr(m, be, b3)
	a = m.M
	G = fV
	goto bm
bn:
	fW = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[57])))
	Q = m.Env.X_PyType_Lookup(m, b5, b6)
	a = m.M
	if Q == 0 {
		goto a5
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fX)+136))
	if b7 != 0 {
		goto bo
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b8 {
		H = Q
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8 + 1
	H = Q
aj:
	fY = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[58])))
	R = m.Env.X_PyType_Lookup(m, ca, cb)
	a = m.M
	if R == 0 {
		goto a6
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+136))
	if cd != 0 {
		goto bp
	}
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ce + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = R
	cf = cc
br:
	f0 = m.G43
	if cf == f0 {
		goto bs
	}
	ao = S
	ag = 0
	ck = b + 8
	cl = -2147483648
bt:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ap = Fn6824(m, ao, ck, cl)
	a = m.M
	if ag == cm {
		goto G
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		goto G
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = co
	if co != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	cp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cp {
		goto ak
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cq
	if cq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ak:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cr
	if ap == cr {
		U = H
		goto k
	}
	cs = Fn7091(m, l0, ap, b+28)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ct {
		goto al
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cu
	if cu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
al:
	if cs == 1 {
		goto bu
	}
	if cs != 0 {
		U = H
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	bg = cv
	bh = f1
	aC = H
	goto af
bo:
	b9 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, Q, G, b5)
	a = m.M
	if b9 == 0 {
		goto m
	}
	H = b9
	goto aj
bp:
	az = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, R, G, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	if az == 0 {
		U = H
		goto k
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	S = az
	cf = fZ
	goto br
bs:
	aA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cg {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cg + 1
bv:
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ch {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ch + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ci {
		goto am
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cj
	if cj != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
am:
	ao = aA
	ag = bf
	ck = b + 4
	cl = 1
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cw {
		goto H
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cx
	if cx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	af = b
	goto d
a9:
	cC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cC + 1
bx:
	bl = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cD {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cD + 1
by:
	f4 = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	q = T
	r = bl
	s = f4
	goto ba
bb:
	f8 = m.Env.PyObject_GetAttr(m, bm, cE)
	a = m.M
	v = f8
	goto bc
bd:
	f9 = m.G31
	if v == f9 {
		goto an
	}
	ga = m.G30
	if v == ga {
		goto an
	}
	gb = m.G5
	if v != gb {
		goto bz
	}
an:
	gc = m.G31
	cK = base.B2i32(v == gc)
	goto ac
bz:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cG <= cH {
		cK = cH
		goto ac
	}
	j = q
	k = r
	l = e
	n = s
	o = cG
	p = 96
	goto b
a3:
	cP = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[59])))
	bo = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[60])))
	gl = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bo, gl)
	a = m.M
	if aq == 0 {
		goto bA
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cQ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cQ + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	I = aq
	goto aa
bA:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto ao
	}
	gm = m.G11
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, cR, gn)
	a = m.M
	if gp != 0 {
		goto bC
	}
	aH = b + 20
	aI = q
	aJ = r
	aK = e
	aL = s
	aM = 0
	aN = 99
	goto l
ao:
	bp = Fn6835(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	if bp != 0 {
		I = bp
		goto aa
	}
	cS = q
	cT = r
	cU = e
	cV = s
	goto ab
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
a0:
	gt = m.Env.PyObject_GetAttr(m, bq, cW)
	a = m.M
	J = gt
	goto a1
a2:
	cY = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[59])))
	bs = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[61])))
	gv = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bs, gv)
	a = m.M
	if ar == 0 {
		goto bD
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cZ + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	as = ar
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	gz = m.G1
	c1 = b + 8
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[62])))
	if bu != gA {
		goto bG
	}
	c2 = 24
bH:
	c3 = *(*int32)(unsafe.Add(a, uint32(I+c2)))
	if c3 == 0 {
		goto ap
	}
	gD = m.T0[c3].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, c1, -2147483646, 0)
	a = m.M
	V = gD
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	c4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	c6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c6 {
		goto ar
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c7
	if c7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ar:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c9 {
		goto as
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = da
	if da != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = db
	if V == db {
		j = q
		k = r
		l = e
		n = s
		o = c8
		p = br
		goto b
	}
	dc = Fn7091(m, l0, V, b+28)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto at
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
at:
	if dc == 1 {
		goto bJ
	}
	if dc == 0 {
		goto bK
	}
	w = q
	x = r
	t = e
	y = s
	A = 0
	Z = 99
	goto c
bD:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto au
	}
	gw = m.G11
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, c0, gx)
	a = m.M
	if gy != 0 {
		goto bL
	}
	aH = b + 16
	aI = q
	aJ = r
	aK = e
	aL = s
	aM = J
	aN = 99
	goto l
au:
	bt = Fn6835(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bt
	if bt == 0 {
		j = q
		k = r
		l = e
		n = s
		o = J
		p = br
		goto b
	}
	as = bt
	goto bF
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
ap:
	gE = m.Env.PyObject_VectorcallDict(m, I, c1, int32(-2147483646), int32(0))
	a = m.M
	V = gE
	goto bI
bG:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+85)))
	if gB&8 == 0 {
		goto ap
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bu)+28))
	c2 = gC
	goto bH
bK:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = dh
	f = q
	g = r
	h = e
	i = s
	goto F
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aD == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < df {
		goto I
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dg
	if dg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	af = b
	goto d
aX:
	gI = m.Env.PyObject_SetAttr(m, bv, di, W)
	a = m.M
	dk = gI
	goto aY
aZ:
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dm {
		goto av
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dn
	if dn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
av:
	gJ = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[53])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dp == 0 {
		goto bM
	}
	gL = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, bw, do)
	a = m.M
	X = gL
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	if X != 0 {
		goto bO
	}
	w = f
	x = g
	t = h
	y = i
	A = 0
	Z = 100
	goto c
bM:
	gM = m.Env.PyObject_GetAttr(m, bw, do)
	a = m.M
	X = gM
	goto bN
bO:
	dq = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[59])))
	bx = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[61])))
	gO = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gN, bx, gO)
	a = m.M
	if at == 0 {
		goto bP
	}
	dr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dr {
		ah = at
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dr + 1
	ah = at
aw:
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		goto ax
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = du
	if du != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto ay
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if X == ah {
		goto bQ
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dx
	dy = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[59])))
	bz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[63])))
	gT = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bz, gT)
	a = m.M
	if au == dx {
		goto bR
	}
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dz {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dz + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	K = au
bT:
	gX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gY = m.G43
	if gX == gY {
		goto bU
	}
	av = K
	ai = 0
	dF = b + 8
	dG = -2147483648
bV:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	Y = Fn6824(m, av, dF, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	if ai == dH {
		goto J
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dI {
		goto J
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dJ
	if dJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dL {
		goto az
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dM
	if dM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dN
	dO = 101
	if Y == dN {
		j = f
		k = g
		l = h
		n = i
		o = dK
		p = dO
		goto b
	}
	gZ = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[64])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(g0)+76))
	if dQ == 0 {
		goto bW
	}
	g1 = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, bB, dP, Y)
	a = m.M
	dR = g1
bX:
	dS = 0
	if dR < dS {
		j = f
		k = g
		l = h
		n = i
		o = dS
		p = dO
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dT {
		goto aA
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dU
	if dU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
bQ:
	g3 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[55])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g4)+76))
	if dW == 0 {
		goto bY
	}
	g5 = m.G31
	g6 = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, bC, dV, g5)
	a = m.M
	dX = g6
bZ:
	dY = 0
	if dY <= dX {
		goto b0
	}
	j = f
	k = g
	l = h
	n = i
	o = dY
	p = 103
	goto b
bP:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto aB
	}
	gP = m.G11
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_GivenExceptionMatches(m, ds, gQ)
	a = m.M
	if gR != 0 {
		goto b1
	}
	aH = b + 20
	aI = f
	aJ = g
	aK = h
	aL = i
	aM = 0
	aN = 100
	goto l
aB:
	by = Fn6835(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	if by != 0 {
		ah = by
		goto aw
	}
	j = f
	k = g
	l = h
	n = i
	o = 0
	p = 100
	goto b
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bR:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto aC
	}
	gU = m.G11
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dA, gV)
	a = m.M
	if gW != 0 {
		goto b2
	}
	aH = b + 16
	aI = f
	aJ = g
	aK = h
	aL = i
	aM = 0
	aN = 101
	goto l
aC:
	bA = Fn6835(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bA
	if bA != 0 {
		K = bA
		goto bT
	}
	j = f
	k = g
	l = h
	n = i
	o = 0
	p = 101
	goto b
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
bU:
	aE = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dB {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dB + 1
b3:
	dC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dC {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dC + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		goto aD
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dE
	if dE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aD:
	av = aF
	ai = aE
	dF = b + 4
	dG = 1
	goto bV
bW:
	g2 = m.Env.PyObject_SetAttr(m, bB, dP, Y)
	a = m.M
	dR = g2
	goto bX
bY:
	g7 = m.G31
	g8 = m.Env.PyObject_SetAttr(m, bC, dV, g7)
	a = m.M
	dX = g8
	goto bZ
b0:
	g9 = m.G31
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < dZ {
		goto b5
	}
	ha = m.G31
	*(*int32)(unsafe.Add(a, uint32(ha))) = dZ + 1
b5:
	hb = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hb
	if aG == 0 {
		ax = f
		O = g
		z = h
		P = i
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d0 {
		ax = f
		O = g
		z = h
		P = i
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d1
	if d1 != 0 {
		ax = f
		O = g
		z = h
		P = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ax = f
	O = g
	z = h
	P = i
	goto i
aV:
	hh = m.G1
	hi = m.Env.Py_EnterRecursiveCall(m, hh+19374)
	a = m.M
	if hi != 0 {
		goto aE
	}
	ee = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, t, aj, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ee != 0 {
		aa = ee
		goto W
	}
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj != 0 {
		goto aE
	}
	hk = m.G1
	hl = m.G12
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	m.Env.PyErr_SetString(m, hm, hk+55649)
	a = m.M
aE:
	aa = 0
	goto W
aW:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = en
	ho = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ho
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	hp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hp
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = en
	hq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hq
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	af = b
	goto d
aT:
	hv = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bD = hv
	goto aU
aR:
	hD = m.G1
	hE = m.Env.Py_EnterRecursiveCall(m, hD+19374)
	a = m.M
	if hE != 0 {
		goto aF
	}
	eP = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, C, eN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eP != 0 {
		ab = eP
		goto R
	}
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF != 0 {
		goto aF
	}
	hG = m.G1
	hH = m.G12
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	m.Env.PyErr_SetString(m, hI, hG+55649)
	a = m.M
aF:
	ab = 0
	goto R
aS:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aX == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eX {
		goto K
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eY
	if eY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	af = b
	goto d
aO:
	hO = m.G1
	hP = m.Env.Py_EnterRecursiveCall(m, hO+19374)
	a = m.M
	if hP != 0 {
		goto aG
	}
	fc = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, z, fa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fc != 0 {
		ac = fc
		goto N
	}
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ != 0 {
		goto aG
	}
	hR = m.G1
	hS = m.G12
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+55649)
	a = m.M
aG:
	ac = 0
	goto N
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fk {
		goto L
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fl
	if fl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	af = b
	goto d
}
func Fn9428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8975(m, Z)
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
	Fn9279(m)
	a = m.M
	Fn8947(m, hv+59812, g, h)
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
	a0 = hq + 967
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
	Fn8949(m, F, hk, hl, hm)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(i)+40))
	Fn8899(m, hn)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = O
	ho = *(*int32)(unsafe.Add(a, uint32(i)+36))
	Fn8899(m, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = O
	hp = *(*int32)(unsafe.Add(a, uint32(i)+32))
	Fn8899(m, hp)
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
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hj + 967
	Fn8985(m, l0+16)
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
	Fn8899(m, w)
	a = m.M
	Fn8899(m, x)
	a = m.M
	Fn8899(m, y)
	a = m.M
	Fn9316(m, A, b+28, b+24, b+20)
	a = m.M
	Fn8948(m, A, b+40, b+36, b+32)
	a = m.M
	gU = m.G1
	el = 1322
	gV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gW = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[65])))
	em = Fn9268(m, gV, gW)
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
	gZ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[66])))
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
	au = Fn9367(m, g1, g2, ep)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	aQ = m.Env.PyObject_VectorcallMethod(m, g4, b, int32(-2147483646), int32(0))
	a = m.M
	Fn8899(m, at)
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
	h = gR + 967
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	Z = l0
	aA = b
	goto g
z:
	Fn8899(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	dZ = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[65])))
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d0
	d1 = 1322
	gG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d2 = Fn9268(m, gG, gF)
	a = m.M
	if d0 <= d2 {
		goto aJ
	}
	d = l0
	f = l1
	e = b
	g = d1
	h = dZ + 967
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
	dS = Fn9367(m, gC, gD, 1)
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
	cf = Fn8957(m, fF, b+4, -2147483647, ce)
	a = m.M
	if cf != 0 {
		goto aY
	}
	d = l0
	f = l1
	e = b
	g = 1305
	h = fE + 967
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
	h = fn + 967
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
	h = fh + 967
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
	h = e2 + 967
	goto a
a2:
	bI = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[66])))
	e7 = m.Env.PyObject_HasAttrWithError(m, e5, e6)
	a = m.M
	switch e7 + 1 {
	case 0:
		d = l0
		f = l1
		e = b
		g = 1302
		h = bI + 967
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[66])))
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
	h = fb + 967
	goto a
a3:
	bH = m.G1
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	m.Env.PyErr_SetString(m, e4, bH+78268)
	a = m.M
	d = l0
	f = l1
	e = b
	g = bG
	h = bH + 967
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
	h = fg + 967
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
	bd = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[67])))
	b6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b6 {
		C = bd
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b6 + 1
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[67])))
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
	fx = Fn9258(m, fw)
	a = m.M
	bc = fx
	goto V
aP:
	fu = m.G35
	if bY != fu {
		goto P
	}
	fv = Fn9399(m, k, j)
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
	bf = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[65])))
	cg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cg {
		ch = bf
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cg + 1
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[65])))
	ch = fI
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ch
	ci = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[68])))
	bg = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[69])))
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
	ct = Fn8957(m, ai, cq, cr, cs)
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
	h = fT + 967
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
	h = fL + 967
	goto a
Y:
	fP = m.G1
	cl = Fn8967(m, bg)
	a = m.M
	if cl != 0 {
		t = cl
		goto W
	}
	d = l0
	f = l1
	e = b
	g = 1307
	h = fP + 967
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
	Fn8899(m, gl)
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
	q = Fn9378(m, fZ, f0)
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
	cF = Fn9396(m, p, q)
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[65])))
	cP = Fn9397(m, f3, f4)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[70])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[71])))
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
	df = Fn9287(m, l0, am, b+44)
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
	bq = Fn9278(m, al)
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
	bw = Fn9278(m, ao)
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
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[72])))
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
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[73])))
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
	dM = Fn9287(m, l0, aq, b+44)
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
	gI = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[66])))
	gJ = m.Env.PyObject_HasAttrWithError(m, gH, gI)
	a = m.M
	switch gJ + 1 {
	case 0:
		d = l0
		f = l1
		e = b
		g = d1
		h = d3 + 967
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
	ar = Fn9367(m, gK, gL, d5)
	a = m.M
	if ar == d5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	aN = m.Env.PyObject_VectorcallMethod(m, gN, b, int32(-2147483646), int32(0))
	a = m.M
	Fn8899(m, J)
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
	h = gO + 967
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
	gP = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[74])))
	as = m.Env.PyObject_VectorcallMethod(m, gP, b, int32(-2147483647), eb)
	a = m.M
	Fn8899(m, aO)
	a = m.M
	ed = 1324
	if as != 0 {
		goto bS
	}
	d = l0
	f = l1
	e = b
	g = ed
	h = ec + 967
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
	ee = Fn9287(m, l0, as, b+44)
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
		h = gQ + 967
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
	Fn8985(m, l0+16)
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
		h = gS + 967
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	gT = m.G1
	d = l0
	f = l1
	e = b
	g = bB
	h = gT + 967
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
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[74])))
	aw = m.Env.PyObject_VectorcallMethod(m, g6, b, int32(-2147483647), av)
	a = m.M
	Fn8899(m, aR)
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
	ew = Fn9287(m, l0, aw, b+44)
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
	eD = g7 + 967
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
		a0 = hr + 967
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV
	hs = m.G1
	if eV != 0 {
		a0 = hs + 967
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ht = m.G1
	a0 = ht + 967
	goto r
}
func Fn11272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, e9, b, fa, aV, aW, bz, fb, fc, N, as, fd, fe, ff, at, bA int32
	var d, F, fg, aX, O, fh, bB, aY, au, fi, fj, fk, bC, bD, bE, aZ int32
	var bF, fl, P, u, x, a0, y, k, v, fm, bG, fn, bH, fo, fp, A int32
	var fq, fr, fs, ft, bI, bJ, bK, bL, fu, bM, fv, bN, fw, fx, Q, bO int32
	var e, bP, bQ, bR, bS, bT, fy, bU, fz, bV, fA, fB, B, bW, bX, fC int32
	var fD, f, bY, a1, bZ, b0, b1, b2, b3, b4, b5, av, fE, fF, b6, fG int32
	var fH, c, b7, b8, b9, ca, cb, a2, fI, cc, cd, aa, fJ, w, ce, cf int32
	var fK, cg, fL, ch, fM, fN, i, ab, S, fO, fP, ci, cj, a3, ck, cl int32
	var fQ, fR, fS, fT, cm, ac, a4, cn, co, fU, cp, cq, cr, cs, ad, a5 int32
	var ct, cu, cv, cw, fV, cx, cy, fW, cz, ae, a6, cA, cB, C, cC, cD int32
	var cE, cF, fX, cG, fY, cH, fZ, f0, G, R, cI, cJ, cK, f1, cL, f2 int32
	var cM, f3, f4, cN, cO, cP, f5, cQ, f6, cR, f7, f8, z, a7, aw, f9 int32
	var cS, cT, cU, cV, af, a8, cW, cX, cY, cZ, c0, ga, c1, c2, gb, gc int32
	var gd, T, c3, c4, ge, c5, gf, c6, gg, gh, g, c7, c8, gi, gj, c9 int32
	var gk, da, a9, gl, gm, gn, gp, db, dc, gq, gr, dd, gs, de, gt, df int32
	var gu, gv, dg, gw, gx, dh, di, gy, dj, ba, gz, bb, gA, dk, dl, gB int32
	var gC, dm, dn, gD, do, gE, dp, gF, dq, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, H, gS, dr, ds, dt, du, dv, dw, gT, gU, gV int32
	var gW, gX, ax, bc, dx, ay, bd, be, dy, gY, dz, gZ, dA, g0, g1, dB int32
	var dC, bf, dD, dE, az, bg, dF, dG, bh, bi, bj, dH, dI, dJ, l, n int32
	var o, p, q, dK, aA, aB, aC, aD, aE, aF, dL, dM, ag, ah, ai, aj int32
	var ak, dN, aG, aH, aI, aJ, aK, dO, dP, r, s, t, D, I, dQ, dR int32
	var U, dS, al, dT, h, E, dU, g2, bk, g3, am, dV, dW, g4, g5, g6 int32
	var dX, j, g7, g8, g9, ha, dY, hb, dZ, bl, d0, bm, bn, d1, d2, bo int32
	var d3, hc, an, d4, bp, bq, d5, hd, d6, br, V, he, hf, hg, aL, bs int32
	var d7, bt, d8, hh, d9, bu, ea, hi, eb, ao, bv, hj, aM, ec, ed, hk int32
	var hl, aN, ee, ef, eg, eh, ei, ej, aO, aP, ek, el, em, en, aQ, eo int32
	var ep, eq, er, es, et, eu, ev, ew, J, K, L, ex, bw, hm, hn, aR int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, ap, eH, aS, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, aq, eQ, eR, eS, eT, aT, eU, eV, eW, eX, eY, W int32
	var X, Y, Z, eZ, e0, e1, e2, e3, e4, aU, e5, e6, e7, ar int32
	var ho int64
	var e8, bx, hp float64
	_, _, _, _, _ = ff, fk, gO, gX, hl
	by = 0
	e9 = m.G0
	b = e9 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	fa = m.G1
	ho = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ho
	if l3 == by {
		goto X
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto d
	}
	if aV == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 69983
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 123923
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, au+123345, b+32)
	a = m.M
d:
	e7 = m.G1
	Fn11106(m, e7+69954, 710, e7+2272)
	a = m.M
	ar = 0
k:
	m.G0 = b + 112
	return ar
Z:
	a0 = 0
	y = a0
	k = a0
	v = a0
q:
	fm = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[76])))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if bH == 0 {
		goto aG
	}
	fo = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, bG)
	a = m.M
	A = fo
aH:
	if A != 0 {
		goto aI
	}
	bh = 712
aa:
	bi = v
	bj = bh
ab:
	dH = 0
	dI = bi
	dJ = bj
aJ:
	l = dH
	n = k
	o = dI
	p = y
	q = dJ
a:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dK == 0 {
		ag = l
		ah = n
		ai = o
		aj = p
		ak = q
		goto r
	}
	aA = l
	aB = n
	aC = o
	aD = p
	aE = q
	aF = dK
aK:
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dL {
		ag = aA
		ah = aB
		ai = aC
		aj = aD
		ak = aE
		goto r
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dM
	if dM != 0 {
		ag = aA
		ah = aB
		ai = aC
		aj = aD
		ak = aE
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ag = aA
	ah = aB
	ai = aC
	aj = aD
	ak = aE
r:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	if ag == dN {
		r = ah
		s = ai
		t = aj
		D = ak
		goto c
	}
	aG = ag
	aH = ah
	aI = ai
	aJ = aj
	aK = ak
aL:
	dO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dO {
		r = aH
		s = aI
		t = aJ
		D = aK
		goto c
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dP
	if dP != 0 {
		r = aH
		s = aI
		t = aJ
		D = aK
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	r = aH
	s = aI
	t = aJ
	D = aK
c:
	I = *(*int32)(unsafe.Add(a, uint32(F)+88))
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dQ
	if I != 0 {
		goto aM
	}
	dR = 0
	h = dR
	E = dR
s:
	dU = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[77])))
	bk = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[78])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bk, g3)
	a = m.M
	if am == 0 {
		goto aN
	}
	dV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dV {
		j = am
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dV + 1
	j = am
ac:
	if h == j {
		aM = 1
		goto t
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+84))
	if -1 < g8 {
		goto u
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if g9&64 == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(ha)+84))
	if -1 < dY {
		goto ad
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if hb&64 == 0 {
		goto ad
	}
	dZ = 1
	if h == j {
		an = dZ
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bl == 0 {
		goto aO
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if 1 <= d0 {
		goto aP
	}
	d4 = 0
aQ:
	aM = d4
t:
	ec = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ec {
		goto ae
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ed
	if ed != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if I == 0 {
		goto af
	}
	hk = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if hk == E {
		goto af
	}
	hl = m.Env.PyException_SetTraceback(m, I, E)
	a = m.M
af:
	aN = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = I
	if aN == 0 {
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		goto v
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef
	if ef != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	if h == 0 {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto w
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	if eh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if E == 0 {
		goto x
	}
	ei = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ei {
		goto x
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ej
	if ej != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	if aM == aO {
		eF = aO
		eG = D
		ap = aO
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)+88))
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = ek
	if aP == ek {
		goto y
	}
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < el {
		goto y
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = em
	if em != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	en = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = P
	if aQ == 0 {
		goto z
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eo {
		goto z
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ep
	if ep != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	if u == 0 {
		goto A
	}
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto A
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = er
	if er != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if x == 0 {
		goto ah
	}
	es = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < es {
		goto ah
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = et
	if et != 0 {
		J = t
		K = r
		L = s
		goto g
	}
	eu = t
	ev = r
	ew = s
aR:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	J = eu
	K = ev
	L = ew
g:
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ex {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ex + 1
aS:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	aR = m.Env.PyObject_VectorcallMethod(m, hn, b+96, int32(-2147483647), bw)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto ai
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if aR != 0 {
		goto aT
	}
	aq = bw
	eQ = 724
	eR = J
	eS = K
	eT = L
aU:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto B
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eU {
		goto B
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV
	if eV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
B:
	if aq == 0 {
		goto C
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eW {
		goto C
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eX
	if eX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	eY = m.G1
	Fn11106(m, eY+69954, eQ, eY+2272)
	a = m.M
	W = 0
	X = eR
	Y = eS
	Z = eT
aj:
	if Z == 0 {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if X == 0 {
		goto E
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e1 {
		goto E
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e2
	if e2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	if Y == 0 {
		goto F
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto F
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e4
	if e4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aU == 0 {
		ar = W
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e5 {
		ar = W
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e6
	if e6 != 0 {
		ar = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ar = W
	goto k
aV:
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bE + 1
aW:
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
aX:
	fl = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	u = aZ
	x = fl
	goto Z
aY:
	if N == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aX = fg
aZ:
	O = *(*int32)(unsafe.Add(a, uint32(aX)))
	if O == 0 {
		goto a0
	}
	fh = m.G5
	if O != fh {
		goto aV
	}
a0:
	bB = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bB != 0 {
		aX = bB
		goto aZ
	}
	aY = 0
	P = aY
	u = aY
	x = aY
	goto Z
X:
	if l2 != 1 {
		goto aF
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bA {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bA + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	d = at
	goto G
Y:
	fb = m.G1
	fc = Fn11177(m, l3, l1+l2<<2, b+96, b+92, l2, aV, fb+69983)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fc < 0 {
		goto aY
	}
	if l2 != 0 {
		d = N
		goto G
	}
	if N != 0 {
		d = N
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as + 69983
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as + 123923
	fd = m.G10
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, as+123345, b+64)
	a = m.M
	goto d
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bz + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	goto Y
ag:
	eH = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = P
	if aS == 0 {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eI {
		goto H
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ
	if eJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	if u == 0 {
		goto I
	}
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eK {
		goto I
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eL
	if eL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	if x == 0 {
		goto J
	}
	eM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eM {
		goto J
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eN
	if eN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	if ap == 0 {
		goto K
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eO {
		goto K
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eP
	if eP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	aq = eF
	eQ = eG
	eR = t
	eS = r
	eT = s
	goto aU
ah:
	J = t
	K = r
	L = s
	goto g
ak:
	dH = 0
	dI = v
	dJ = bg
	goto aJ
a3:
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	bh = bg
	goto aa
aG:
	fp = m.Env.PyObject_GetAttr(m, d, bG)
	a = m.M
	A = fp
	goto aH
aI:
	fq = m.G31
	if A == fq {
		goto al
	}
	fr = m.G30
	if A == fr {
		goto al
	}
	fs = m.G5
	if A != fs {
		goto a4
	}
al:
	ft = m.G31
	bJ = base.B2i32(A == ft)
a5:
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto am
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	if bJ == 0 {
		goto a6
	}
	fu = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[76])))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if bN == 0 {
		goto a7
	}
	fw = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	Q = fw
a8:
	if Q != 0 {
		goto a9
	}
	bh = 713
	goto aa
an:
	goto a3
a4:
	bI = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= bI {
		bJ = bI
		goto a5
	}
	az = A
	bg = 712
	goto an
ao:
	y = f
	k = c
	v = e
	goto q
ap:
	if 1073741823 < bd {
		goto aq
	}
	dy = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dy
	if dy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	gY = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[80])))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(gZ)+76))
	if dA == 0 {
		goto ba
	}
	g0 = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, d, dz, be)
	a = m.M
	dB = g0
bb:
	dC = 0
	if dB < dC {
		l = dC
		n = c
		o = e
		p = f
		q = c7
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dD {
		goto ar
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dE
	if dE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto ao
l:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	bd = ay
	be = g
	goto ap
L:
	dx = bc + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dx
	ay = dx
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aG = g
	aH = ax
	aI = e
	aJ = f
	aK = 721
	goto aL
as:
	gT = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gT
	gU = m.G1
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, gU+81690, b+16)
	a = m.M
	r = c
	s = e
	t = f
	D = 717
	goto c
a6:
	if u == 0 {
		goto M
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		goto M
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	if ds != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if P == 0 {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	if x == 0 {
		J = y
		K = k
		L = v
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		J = y
		K = k
		L = v
		goto g
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw == 0 {
		eu = y
		ev = k
		ew = v
		goto aR
	}
	J = y
	K = k
	L = v
	goto g
a7:
	fx = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	Q = fx
	goto a8
a9:
	bO = 0
	e = Fn11251(m, Q, bO, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if e == 0 {
		az = Q
		bg = 713
		goto an
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto at
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	if v == 0 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	fy = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[81])))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if bV == bT {
		goto bc
	}
	fA = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	B = fA
bd:
	bW = 714
	if B == 0 {
		bi = e
		bj = bW
		goto ab
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bX + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	f = m.Env.PyObject_VectorcallMethod(m, fD, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bY {
		goto P
	}
	a1 = bY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		b0 = a1
		goto bf
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ
bf:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if f == 0 {
		bi = e
		bj = bW
		goto ab
	}
	if y == 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	b4 = 715
	b5 = m.Env.PyObject_Size(m, e)
	a = m.M
	if b5 != -1 {
		goto bg
	}
	r = k
	s = e
	t = f
	D = b4
	goto c
bc:
	fB = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	B = fB
	goto bd
bg:
	av = m.Env.PyLong_FromSsize_t(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	if av == 0 {
		r = k
		s = e
		t = f
		D = b4
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fF = m.G36
	if fE == fF {
		c = av
		goto au
	}
	b6 = 0
	fG = Fn11273(m, b+108)
	a = m.M
	if b6 <= fG {
		goto bh
	}
	l = b6
	n = k
	o = e
	p = f
	q = 715
	goto a
au:
	if k == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	ca = Fn11274(m, f, c)
	a = m.M
	if b9 <= ca {
		goto bi
	}
	r = c
	s = e
	t = f
	D = 716
	goto c
bh:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = fH
	goto au
bi:
	if ca == 0 {
		goto bj
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cb)+56))
	if a2 == 0 {
		goto as
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if fI == 0 {
		goto as
	}
	cc = 717
	cd = m.G5
	aa = m.Env.PySlice_New(m, f, cd, cd)
	a = m.M
	if aa == 0 {
		r = c
		s = e
		t = f
		D = cc
		goto c
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	w = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, e, aa)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		goto av
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	if cf != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w == 0 {
		r = c
		s = e
		t = f
		D = cc
		goto c
	}
	fK = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[76])))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if ch == 0 {
		goto bk
	}
	fM = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, d, cg)
	a = m.M
	i = fM
bl:
	ab = 717
	if i != 0 {
		goto bm
	}
	l = 0
	n = c
	o = e
	p = f
	q = ab
	goto a
bj:
	f5 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[76])))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cR == 0 {
		goto bn
	}
	f7 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, d, cQ)
	a = m.M
	z = f7
bo:
	a7 = 720
	if z != 0 {
		goto bp
	}
	l = 0
	n = c
	o = e
	p = f
	q = a7
	goto a
bk:
	fN = m.Env.PyObject_GetAttr(m, d, cg)
	a = m.M
	i = fN
	goto bl
bm:
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fO = m.G20
	if S != fO {
		goto bq
	}
	fP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fP == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ci + 1
br:
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = w
	ck = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
S:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto aw
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto ax
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	fX = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[80])))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cH == 0 {
		goto bs
	}
	fZ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, d, cG)
	a = m.M
	G = fZ
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	if G != 0 {
		goto bu
	}
	r = c
	s = e
	t = f
	D = 718
	goto c
b:
	if C < 0 {
		l = i
		n = c
		o = e
		p = f
		q = ab
		goto a
	}
	goto S
n:
	cz = 0
	ae = m.Env.PyLong_FromSsize_t(m, cz)
	a = m.M
	if ae == cz {
		l = i
		n = c
		o = e
		p = f
		q = ab
		goto a
	}
	a6 = m.Env.PyObject_SetItem(m, i, ae, w)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cA {
		C = a6
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB
	if cB != 0 {
		C = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	C = a6
	goto b
bq:
	fQ = m.G9
	if S != fQ {
		goto bv
	}
	fR = m.G9
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+56))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	cm = 0
	ac = m.Env.PyLong_FromSsize_t(m, cm)
	a = m.M
	if ac == cm {
		l = i
		n = c
		o = e
		p = f
		q = ab
		goto a
	}
	a4 = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, i, ac, w)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		C = a4
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		C = a4
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	C = a4
	goto b
bv:
	fU = *(*int32)(unsafe.Add(a, uint32(S)+84))
	cp = fU & 96
	if cp == 32 {
		goto T
	}
	cq = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if cq == 0 {
		goto T
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if cr == 0 {
		goto T
	}
	cs = 0
	ad = m.Env.PyLong_FromSsize_t(m, cs)
	a = m.M
	if ad == cs {
		l = i
		n = c
		o = e
		p = f
		q = ab
		goto a
	}
	a5 = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, i, ad, w)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ct {
		C = a5
		goto b
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu
	if cu != 0 {
		C = a5
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	C = a5
	goto b
T:
	cv = *(*int32)(unsafe.Add(a, uint32(S)+52))
	if cv == 0 {
		goto bw
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if cw != 0 {
		fV = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, i, 0, w)
		a = m.M
		C = fV
		goto b
	}
bw:
	if cp != 32 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if cx == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if cy == 0 {
		goto n
	}
	fW = Fn11275(m, i, cy, 0, w)
	a = m.M
	C = fW
	goto b
bs:
	f0 = m.Env.PyObject_GetAttr(m, d, cG)
	a = m.M
	G = f0
	goto bt
bu:
	R = Fn11261(m, G, f, 1)
	a = m.M
	if R == 0 {
		aA = 0
		aB = c
		aC = e
		aD = f
		aE = 718
		aF = G
		goto aK
	}
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		goto ay
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cK
	f1 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[80])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f2)+76))
	if cM == cK {
		goto bx
	}
	f3 = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, d, cL, R)
	a = m.M
	cN = f3
by:
	if 0 <= cN {
		goto bz
	}
	l = R
	n = c
	o = e
	p = f
	q = 718
	goto a
bx:
	f4 = m.Env.PyObject_SetAttr(m, d, cL, R)
	a = m.M
	cN = f4
	goto by
bz:
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		y = f
		k = c
		v = e
		goto q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		y = f
		k = c
		v = e
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto ao
bn:
	f8 = m.Env.PyObject_GetAttr(m, d, cQ)
	a = m.M
	z = f8
	goto bo
bp:
	aw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	cS = f9 & 96
	if cS == 32 {
		goto U
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	if cT == 0 {
		goto U
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if cU == 0 {
		goto U
	}
	cV = 0
	af = m.Env.PyLong_FromSsize_t(m, cV)
	a = m.M
	if af == cV {
		l = z
		n = c
		o = e
		p = f
		q = a7
		goto a
	}
	a8 = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, z, af, 0)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		T = a8
		goto h
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cX
	if cX != 0 {
		T = a8
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	T = a8
h:
	if T < 0 {
		l = z
		n = c
		o = e
		p = f
		q = a7
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto az
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
az:
	ge = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[80])))
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c6 == 0 {
		goto bA
	}
	gg = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	g = gg
bB:
	c7 = 721
	if g != 0 {
		goto bC
	}
	l = 0
	n = c
	o = e
	p = f
	q = c7
	goto a
U:
	cY = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	if cY == 0 {
		goto bD
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	if cZ != 0 {
		c0 = 0
		ga = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, z, c0, c0)
		a = m.M
		T = ga
		goto h
	}
bD:
	if cS != 32 {
		goto aA
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	if c1 == 0 {
		goto aA
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if c2 != 0 {
		gb = Fn11276(m, z, c2, 0)
		a = m.M
		T = gb
		goto h
	}
aA:
	gc = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	gd = Fn11277(m, z, gc)
	a = m.M
	T = gd
	goto h
bA:
	gh = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	g = gh
	goto bB
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gi = m.G35
	if c8 != gi {
		goto bE
	}
	gj = m.G5
	if c == gj {
		goto bF
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(c9) {
		goto bG
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	da = gk * (1 - c9&3)
	if da != 0 {
		goto bH
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 < 1073741824 {
		bc = a9
		goto L
	}
	ay = a9
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	if H == 0 {
		ax = c
		goto m
	}
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = gS
	be = H
	goto ap
bE:
	gw = m.G36
	if c8 != gw {
		goto bI
	}
	gx = m.G5
	if c == gx {
		goto V
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dh) {
		goto bJ
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(di) {
		goto aB
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = gy * (1 - di&3)
	if dj != 0 {
		goto bK
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= ba {
		ay = ba
		goto l
	}
	bc = ba
	goto L
bF:
	gn = m.G5
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gp)+48))
	if db == 0 {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if dc == 0 {
		goto o
	}
	gq = m.G41
	gr = m.G5
	dd = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, g, gr)
	a = m.M
	if gq != dd {
		H = dd
		goto e
	}
	gs = m.G41
	de = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < de {
		goto o
	}
	gt = m.G41
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = df
	if df != 0 {
		goto o
	}
	gu = m.G41
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
o:
	gv = m.G1
	dg = m.G5
	Fn11218(m, g, dg, gv+123300, 1)
	a = m.M
	ax = dg
	goto m
W:
	hp = *(*float64)(unsafe.Add(a, uint32(g)+8))
	gm = m.Env.PyFloat_FromDouble(m, base.F64_sub(hp, bx))
	a = m.M
	H = gm
	goto e
bH:
	bx = base.F64_convert_i32_s(da)
	goto W
bG:
	e8 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(e8, float64(-1)) != 0 {
		bx = e8
		goto W
	}
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		bx = float64(-1)
		goto W
	}
	ax = c
	goto m
bK:
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gR = m.Env.PyLong_FromSsize_t(m, gQ*(1-dh&3)-dj)
	a = m.M
	H = gR
	goto e
bI:
	gP = m.Env.PyNumber_InPlaceSubtract(m, g, c)
	a = m.M
	H = gP
	goto e
V:
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gC)+48))
	if dm == 0 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn == 0 {
		goto p
	}
	gD = m.G41
	do = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	if gD != do {
		H = do
		goto e
	}
	gE = m.G41
	dp = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < dp {
		goto p
	}
	gF = m.G41
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = dq
	if dq != 0 {
		goto p
	}
	gG = m.G41
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 15661
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gI
	gL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	gM = m.G10
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, gL+123706, b)
	a = m.M
	ax = c
	goto m
aB:
	gA = m.G36
	dk = *(*int32)(unsafe.Add(a, uint32(gA)+48))
	if dk == 0 {
		goto V
	}
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if dl == 0 {
		goto V
	}
	gB = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	H = gB
	goto e
bJ:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gz&1 == 0 {
		goto aB
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if bb < 1073741824 {
		bc = bb
		goto L
	}
	ay = bb
	goto l
ba:
	g1 = m.Env.PyObject_SetAttr(m, d, dz, be)
	a = m.M
	dB = g1
	goto bb
aM:
	U = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dS + 1
bL:
	al = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if al == 0 {
		h = U
		E = 0
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dT {
		h = U
		E = al
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dT + 1
	h = U
	E = al
	goto s
aN:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bM
	}
	g4 = m.G11
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, dW, g5)
	a = m.M
	if g6 == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dX = Fn11122(m, bk)
	a = m.M
	if dX != 0 {
		j = dX
		goto ac
	}
bN:
	eF = I
	eG = 722
	ap = E
	goto ag
u:
	hj = m.Env.PyErr_GivenExceptionMatches(m, h, j)
	a = m.M
	aM = hj
	goto t
ad:
	if dY&67108864 == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= bp {
		goto bO
	}
	bv = 0
aC:
	aM = bv
	goto t
f:
	d4 = an
	goto aQ
aO:
	bo = h
bP:
	if bo == 0 {
		goto bQ
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if d3 != j {
		bo = d3
		goto bP
	}
	an = dZ
	goto f
aP:
	bm = bl + 16
	bn = d0 + -1
bR:
	d1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	d2 = base.B2i32(d1 == j)
	if d1 == j {
		an = d2
		goto f
	}
	if bn != 0 {
		bm = bm + 4
		bn = bn + -1
		goto bR
	}
	an = d2
	goto f
bQ:
	hc = m.G14
	an = base.B2i32(j == hc)
	goto f
bO:
	bq = j + 16
	d5 = bp
bS:
	hd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if h == hd {
		goto bT
	}
	d6 = d5 + -1
	if d6 != 0 {
		bq = bq + 4
		d5 = d6
		goto bS
	}
	br = 0
bU:
	V = *(*int32)(unsafe.Add(a, uint32(j+16+br<<2)))
	he = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+84))
	if -1 < hf {
		goto i
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if hg&64 == 0 {
		goto i
	}
	aL = 1
	if h == V {
		ao = aL
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bs == 0 {
		goto bV
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if d7 < 1 {
		goto i
	}
	bt = bs + 16
	d8 = d7
bW:
	hh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if hh == V {
		ao = aL
		goto j
	}
	d9 = d8 + -1
	if d9 == 0 {
		goto i
	}
	bt = bt + 4
	d8 = d9
	goto bW
bT:
	bv = 1
	goto aC
j:
	bv = ao
	goto aC
bX:
	ao = 0
	goto j
i:
	eb = br + 1
	if eb != bp {
		br = eb
		goto bU
	}
	goto bX
bV:
	bu = h
bY:
	if bu == 0 {
		goto bZ
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if ea != V {
		bu = ea
		goto bY
	}
	ao = aL
	goto j
bZ:
	hi = m.G14
	if V == hi {
		ao = aL
		goto j
	}
	goto i
aT:
	eA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eA {
		goto aD
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eB
	if eB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aD:
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < eD {
		W = eC
		X = J
		Y = K
		Z = L
		goto aj
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = eD + 1
	W = eE
	X = J
	Y = K
	Z = L
	goto aj
}
func Fn11666(m *base.Module) int32 {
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
	bH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[85])))
	bK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86])))
	bL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[87])))
	as = Fn11699(m, b+252, b+256, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88]))) = as
	if as == 0 {
		goto a
	}
	j = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bP
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = at
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	au = Fn11699(m, b+248, b+256, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96]))) = au
	if au == 0 {
		goto a
	}
	s = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	av = Fn11699(m, b+244, b+256, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b8
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aw
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	ax = Fn11699(m, b+240, b+256, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))) = ax
	if ax == 0 {
		goto a
	}
	T = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[85])))
	cj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[107])))
	ck = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	ay = Fn11699(m, b+236, b+256, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[115]))) = ay
	if ay == 0 {
		goto a
	}
	k = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	az = Fn11699(m, b+232, b+256, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119]))) = az
	if az == 0 {
		goto a
	}
	U = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[85])))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[122])))
	cy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[123])))
	aA = Fn11699(m, b+228, b+256, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[124]))) = aA
	if aA == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[85])))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127])))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	aB = Fn11699(m, b+224, b+256, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129]))) = aB
	if aB == 0 {
		goto a
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aC
	ao = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[85])))
	cI = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[131])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[132])))
	aD = Fn11699(m, b+220, b+256, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[133]))) = aD
	if aD == aC {
		goto a
	}
	l = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	cR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	cS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	aE = Fn11699(m, b+216, b+256, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141]))) = aE
	if aE == 0 {
		goto a
	}
	V = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[85])))
	cW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[144])))
	cX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[145])))
	aF = Fn11699(m, b+212, b+256, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[146]))) = aF
	if aF == 0 {
		goto a
	}
	n = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	aG = Fn11699(m, b+208, b+256, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152]))) = aG
	if aG == 0 {
		goto a
	}
	W = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[85])))
	da = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[155])))
	db = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[156])))
	aH = Fn11699(m, b+204, b+256, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[157]))) = aH
	if aH == 0 {
		goto a
	}
	E = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = de
	df = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[85])))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[159])))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[160])))
	aI = Fn11699(m, b+200, b+256, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[161]))) = aI
	if aI == 0 {
		goto a
	}
	X = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[85])))
	dl = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[164])))
	dm = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[165])))
	aJ = Fn11699(m, b+196, b+256, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[166]))) = aJ
	if aJ == 0 {
		goto a
	}
	Y = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[85])))
	dq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[168])))
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[169])))
	aK = Fn11699(m, b+192, b+256, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[170]))) = aK
	if aK == 0 {
		goto a
	}
	o = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	dy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	dz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	aL = Fn11699(m, b+188, b+256, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177]))) = aL
	if aL == 0 {
		goto a
	}
	Z = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[85])))
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[179])))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[180])))
	aM = Fn11699(m, b+184, b+256, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[181]))) = aM
	if aM == 0 {
		goto a
	}
	u = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[186])))
	aN = Fn11699(m, b+180, b+256, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[187]))) = aN
	if aN == 0 {
		goto a
	}
	h = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	dV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	aO = Fn11699(m, b+176, b+256, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193]))) = aO
	if aO == 0 {
		goto a
	}
	F = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
	d0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195])))
	d1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[196])))
	aP = Fn11699(m, b+172, b+256, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[197]))) = aP
	if aP == 0 {
		goto a
	}
	aa = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[85])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[199])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[200])))
	aQ = Fn11699(m, b+168, b+256, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[201]))) = aQ
	if aQ == 0 {
		goto a
	}
	ab = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[85])))
	ea = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[203])))
	eb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[204])))
	aR = Fn11699(m, b+164, b+256, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[205]))) = aR
	if aR == 0 {
		goto a
	}
	ac = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[85])))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[207])))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[204])))
	aS = Fn11699(m, b+160, b+256, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[208]))) = aS
	if aS == 0 {
		goto a
	}
	ad = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[85])))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[210])))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[204])))
	aT = Fn11699(m, b+156, b+256, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[211]))) = aT
	if aT == 0 {
		goto a
	}
	G = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = em
	en = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[85])))
	eq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[214])))
	er = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[215])))
	aU = Fn11699(m, b+152, b+256, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[216]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = es
	et = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[85])))
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[218])))
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[219])))
	aV = Fn11699(m, b+148, b+256, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[220]))) = aV
	if aV == 0 {
		goto a
	}
	I = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	eC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
	eD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[219])))
	aW = Fn11699(m, b+144, b+256, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[224]))) = aW
	if aW == 0 {
		goto a
	}
	J = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[85])))
	eI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[227])))
	eJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[228])))
	aX = Fn11699(m, b+140, b+256, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[229]))) = aX
	if aX == 0 {
		goto a
	}
	v = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[85])))
	eP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	eQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233])))
	aY = Fn11699(m, b+136, b+256, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234]))) = aY
	if aY == 0 {
		goto a
	}
	K = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[85])))
	eV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[237])))
	eW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[238])))
	aZ = Fn11699(m, b+132, b+256, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[239]))) = aZ
	if aZ == 0 {
		goto a
	}
	ae = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[85])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[241])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[242])))
	a0 = Fn11699(m, b+128, b+256, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[243]))) = a0
	if a0 == 0 {
		goto a
	}
	af = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[85])))
	e5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[245])))
	e6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[246])))
	a1 = Fn11699(m, b+124, b+256, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[247]))) = a1
	if a1 == 0 {
		goto a
	}
	w = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[251])))
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[252])))
	a2 = Fn11699(m, b+120, b+256, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[253]))) = a2
	if a2 == 0 {
		goto a
	}
	L = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85])))
	fi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[255])))
	fj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	a3 = Fn11699(m, b+116, b+256, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[257]))) = a3
	if a3 == 0 {
		goto a
	}
	i = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	fs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	ft = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	a4 = Fn11699(m, b+112, b+256, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263]))) = a4
	if a4 == 0 {
		goto a
	}
	x = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[85])))
	fz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[265])))
	fA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[266])))
	a5 = Fn11699(m, b+108, b+256, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[267]))) = a5
	if a5 == 0 {
		goto a
	}
	y = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[269])))
	fH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[270])))
	a6 = Fn11699(m, b+104, b+256, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[271]))) = a6
	if a6 == 0 {
		goto a
	}
	N = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[85])))
	fM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[274])))
	fN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[275])))
	a7 = Fn11699(m, b+100, b+256, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[276]))) = a7
	if a7 == 0 {
		goto a
	}
	g = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[280])))
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fY
	a8 = Fn11699(m, b+96, b+256, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282]))) = a8
	if a8 == 0 {
		goto a
	}
	ag = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[85])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[284])))
	f3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[285])))
	a9 = Fn11699(m, b+92, b+256, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[286]))) = a9
	if a9 == 0 {
		goto a
	}
	ah = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[85])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[288])))
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[285])))
	ba = Fn11699(m, b+88, b+256, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[289]))) = ba
	if ba == 0 {
		goto a
	}
	ai = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85])))
	gc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[291])))
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[292])))
	bb = Fn11699(m, b+84, b+256, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[293]))) = bb
	if bb == 0 {
		goto a
	}
	O = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[85])))
	gi = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[295])))
	gj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[296])))
	bc = Fn11699(m, b+80, b+256, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[297]))) = bc
	if bc == 0 {
		goto a
	}
	P = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	gp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[299])))
	gq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[300])))
	bd = Fn11699(m, b+76, b+256, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[301]))) = bd
	if bd == 0 {
		goto a
	}
	Q = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[85])))
	gv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[303])))
	gw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[304])))
	be = Fn11699(m, b+72, b+256, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[305]))) = be
	if be == 0 {
		goto a
	}
	p = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gz
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bf
	gA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	gC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[309])))
	gD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[310])))
	bg = Fn11699(m, b+68, b+256, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[311]))) = bg
	if bg == 0 {
		goto a
	}
	z = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191])))
	gK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[314])))
	bh = Fn11699(m, b+64, b+256, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[315]))) = bh
	if bh == 0 {
		goto a
	}
	q = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	gR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237])))
	gS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[319])))
	bi = Fn11699(m, b+60, b+256, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[320]))) = bi
	if bi == 0 {
		goto a
	}
	A = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	gY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[322])))
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[323])))
	bj = Fn11699(m, b+56, b+256, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[324]))) = bj
	if bj == 0 {
		goto a
	}
	d = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g4
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bk
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	he = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[333])))
	hf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[334])))
	bl = Fn11699(m, b+52, b+256, hd, he, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335]))) = bl
	if bl == 0 {
		goto a
	}
	f = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hk
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bo
	hl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	hn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[337])))
	ho = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[338])))
	bp = Fn11699(m, b+48, b+256, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[339]))) = bp
	if bp == 0 {
		goto a
	}
	r = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hr
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bq
	hs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	hu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[341])))
	hv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[342])))
	br = Fn11699(m, b+44, b+256, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[343]))) = br
	if br == 0 {
		goto a
	}
	R = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hw
	bs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bs
	hx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[85])))
	hz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[346])))
	hA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[347])))
	bt = Fn11699(m, b+40, b+256, hy, hz, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[348]))) = bt
	if bt == 0 {
		goto a
	}
	aj = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[85])))
	hE = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[351])))
	hF = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[352])))
	bu = Fn11699(m, b+36, b+256, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[353]))) = bu
	if bu == 0 {
		goto a
	}
	ak = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[85])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[355])))
	hK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[356])))
	bv = Fn11699(m, b+32, b+256, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[357]))) = bv
	if bv == 0 {
		goto a
	}
	B = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
	hQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[359])))
	hR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[360])))
	bw = Fn11699(m, b+28, b+256, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[361]))) = bw
	if bw == 0 {
		goto a
	}
	C = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[85])))
	hX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[363])))
	hY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[364])))
	bx = Fn11699(m, b+24, b+256, hW, hX, hY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[365]))) = bx
	if bx == 0 {
		goto a
	}
	D = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	h4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[367])))
	h5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[368])))
	by = Fn11699(m, b+20, b+256, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[369]))) = by
	if by == 0 {
		goto a
	}
	al = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[85])))
	h9 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[371])))
	ia = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[372])))
	bz = Fn11699(m, b+16, b+256, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[373]))) = bz
	if bz == 0 {
		goto a
	}
	am = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[85])))
	ie = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[375])))
	ig = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[376])))
	bA = Fn11699(m, b+12, b+256, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[377]))) = bA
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
func Fn12623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12456(m, l0)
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
	Fn12601(m)
	a = m.M
	Fn12445(m, fI+68340, aP, fI+903)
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
	Fn12417(m, fg)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	Fn12417(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	hL = m.G4
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = Fn12573(m, l1, hM)
	a = m.M
	if hN != 0 {
		goto aN
	}
	ad = 0
	ae = 357
f:
	Fn12574(m, l1, aj, ai, ak)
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
	hn = m.G67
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
	hp = Fn12571(m, aa, I)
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
	Fn12445(m, a8+68241, 366, a8+903)
	a = m.M
	Fn12582(m, l1, b+44, b+48, b+56)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[378])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[379])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[380])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[381])))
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
	G = Fn12434(m, X, a0, aZ, dP)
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
	dU = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[382])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[383])))
	eh = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eh {
		ei = bU
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eh + 1
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[383])))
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
	m.Env.PyErr_SetString(m, fP, fN+78268)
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
	fT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[378])))
	bo = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[384])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[385])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[386])))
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
	ga = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[378])))
	bv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[384])))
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
	ce = Fn12448(m, bo)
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
	gf = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[378])))
	bx = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[387])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[388])))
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
	bw = Fn12448(m, bv)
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
	cU = Fn12448(m, bx)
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
	Fn12445(m, aU+68241, 362, aU+903)
	a = m.M
	Fn12582(m, l1, b+52, b+56, b+48)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[378])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[379])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[380])))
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
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gM
	ds = 0
	gN = Fn12434(m, V, aV, aW, ds)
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
	dj = Fn12448(m, bJ)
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
	Fn12435(m, aE, aX, aX, aX)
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
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[390])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hi
	hk = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[391])))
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
	ex = Fn12600(m, l0, hl, b+60)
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
	eS = Fn12448(m, b1)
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
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hJ
	e1 = 0
	hK = Fn12434(m, ab, a9, ba, e1)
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
	Fn12435(m, aL, bb, bb, bb)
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
	Fn12445(m, b4+68241, 357, b4+903)
	a = m.M
	Fn12582(m, l1, b+52, b+56, b+48)
	a = m.M
	as = 359
	hO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[379])))
	K = Fn12432(m, hO)
	a = m.M
	if K == 0 {
		ad = 0
		ae = as
		goto f
	}
	hP = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[380])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hW
	aO = Fn12434(m, ac, be, bf, 0)
	a = m.M
	Fn12417(m, aN)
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
	Fn12435(m, aO, au, au, au)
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
func Fn14270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gl = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gl
	iz = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[394])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 541
	gA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ay
	}
	cQ = ag + 6331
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
	cS = ag + 30434
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	gB = m.G10
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, ag+123345, b)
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
	Fn14214(m, cV+536, 110, cV+760)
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
	Fn14214(m, f1+536, i, f1+760)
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
	cX = Fn14217(m, bS)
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
	gy = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[395])))
	bS = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[396])))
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
	gn = Fn14262(m, l3, l1+l2<<2, b+64, bN, b+56, l2, bK, gm+541, bN)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 541
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 123923
	gs = m.G10
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, a4+123345, b+32)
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
	cQ = ag + 7301
	goto az
aA:
	cR = 1
	goto aB
aC:
	cS = ag + 123923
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
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[397])))
	d = Fn14216(m, gI, b+68, -2147483647, ai)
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
	gS = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[395])))
	bV = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[398])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[399])))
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
		gQ = Fn14271(m, q, d)
		a = m.M
		a8 = gQ
		goto U
	}
a6:
	gR = Fn14272(m, q, d)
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
	df = Fn14217(m, bV)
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
	aR = Fn14216(m, aQ, eY, eZ, 0)
	a = m.M
	Fn14192(m, cg)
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
	Fn14264(m, aR)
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
	r = Fn14216(m, ax, dp, dq, dr)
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
	dC = Fn14216(m, S, a9, ba, dB)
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
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[400])))
	hd = m.G5
	s = Fn14263(m, e, hc)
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
	dU = Fn14216(m, T, bb, bc, 0)
	a = m.M
	Fn14192(m, aD)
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
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[401])))
	hm = m.G5
	P = Fn14206(m, hl)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[399])))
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
	o = Fn14216(m, aE, d8, d7, 0)
	a = m.M
	Fn14192(m, b6)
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
	ek = Fn14216(m, U, bf, be, 0)
	a = m.M
	Fn14192(m, aI)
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
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[402])))
	hF = m.G5
	t = Fn14263(m, e, hE)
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
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hK
	ev = Fn14216(m, V, bh, bg, 0)
	a = m.M
	Fn14192(m, aL)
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
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[404])))
	ez = m.G5
	n = Fn14263(m, e, hN)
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
	eL = Fn14216(m, W, bj, bi, eK)
	a = m.M
	Fn14192(m, aO)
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[405])))
	h1 = m.G5
	cd = 151
	A = Fn14206(m, h0)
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
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[406])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[407])))
	ig = m.G5
	B = Fn14206(m, ie)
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
	bl = Fn14242(m, B, ak, fj)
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
	ir = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[395])))
	ck = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[408])))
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
	bm = Fn14216(m, aT, fw, fx, fy)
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
	fr = Fn14217(m, ck)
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
