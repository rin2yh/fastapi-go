//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p62"
	"unsafe"
)

func Fn3680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, fA, b, fB, bc, bd, bI, fC, fD, U, be, bJ, bf, bK, V, fE int32
	var bL, bM, fF, fG, fH, bN, bO, bg, bP, aK, bh, an, p, aL, bQ, fI int32
	var fJ, bR, l, aM, fK, fL, g, bS, bT, fM, z, bU, fN, fO, c, bV int32
	var bW, bX, bY, bZ, b0, W, b1, aN, fP, fQ, fR, E, b2, fS, fT, ao int32
	var b3, b4, b5, b6, b7, b8, b9, fU, fV, bi, r, ca, cb, cc, cd, ap int32
	var ce, cf, fW, cg, fX, ch, fY, fZ, n, ci, cj, f0, f1, ck, cl, cm int32
	var aO, f2, cn, f3, bj, aP, aQ, aR, co, aS, h, aq, ar, bk, s, t int32
	var i, d, f4, f5, cp, f6, bl, cq, bm, cr, bn, cs, aT, bo, ct, f7 int32
	var f8, f9, cu, cv, cw, cx, cy, cz, cA, e, aU, cB, cC, ga, cD, gb int32
	var gc, gd, ge, as, bp, cE, cF, gf, cG, gg, gh, gi, gj, gk, cH, gl int32
	var cI, gm, at, cJ, gn, cK, cL, cM, gp, bq, gq, au, cN, cO, gr, gs int32
	var gt, cP, br, A, cQ, gu, bs, gv, av, cR, cS, gw, gx, gy, cT, u int32
	var gz, cU, gA, cV, gB, gC, v, cW, cX, gD, cY, gE, cZ, gF, gG, X int32
	var c0, c1, gH, gI, aV, aW, c2, c3, c4, c5, c6, Y, aw, c7, bt, c8 int32
	var c9, da, db, dc, dd, de, df, dg, bu, gJ, aX, bv, gK, gL, gM, dh int32
	var di, gN, gO, q, ax, gP, dj, dk, F, gQ, dl, dm, gR, gS, dn, f int32
	var gT, do, dp, G, dq, dr, ds, aY, gU, H, dt, gV, aZ, bw, du, dv int32
	var dw, dx, ay, Z, dy, dz, dA, B, dB, dC, dD, dE, dF, dG, dH, a0 int32
	var gW, bx, I, gX, dI, by, dJ, bz, dK, gY, J, j, k, dL, dM, bA int32
	var dN, gZ, bB, g0, az, dO, dP, g1, g2, g3, bC, C, g4, g5, a1, a2 int32
	var dQ, dR, dS, dT, dU, aA, dV, aa, a3, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, g6, ea, g7, eb, g8, a4, ec, ed, a5 int32
	var ee, ef, eg, ab, ac, ad, ae, g9, eh, ha, hb, hc, ei, hd, he, hf int32
	var hg, o, ej, ek, el, em, hh, hi, hj, hk, hl, bD, en, eo, hm, bE int32
	var ep, a6, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, a7 int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, hn, ho, eM, hp, hq, hr, hs int32
	var af, eN, eO, eP, eQ, eR, ht, hu, eS, eT, D, K, eU, eV, hv, hw int32
	var hx, bF, hy, hz, aB, eW, eX, eY, eZ, e0, L, N, O, P, Q, R int32
	var S, e1, e2, e3, bG, e4, e5, T, ag, w, ah, ai, aj, x, ak, y int32
	var al, am, a8, e6, e7, e8, e9, a9, fa, fb, ba, fc, fd, fe, ff, fg int32
	var fh, fi, aC, aD, aE, aF, aG, aH, aI, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, bb, fx, fy, fz, aJ int32
	var hA int64
	_, _ = fH, hx
	bH = 0
	fA = m.G0
	b = fA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	fB = m.G1
	hA = *(*int64)(unsafe.Add(a, uint32(fB)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hA
	if l3 == bH {
		goto Z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc <= -1 {
		goto d
	}
	if bc == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 48879
	fE = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fE
	if -1 < l2 {
		goto aR
	}
	bL = V + 6849
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	if -1 < l2 {
		goto aT
	}
	bM = V + 27185
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	fF = m.G10
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, V+122245, b)
	a = m.M
d:
	fz = m.G1
	Fn3370(m, fz+48872, 1935, fz+3301)
	a = m.M
	aJ = 0
f:
	m.G0 = b + 80
	return aJ
ab:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ + 1
aV:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[1])))
	bR = 0
	l = Fn3363(m, fJ, bR, bR)
	a = m.M
	if l != 0 {
		goto aW
	}
	e4 = aL
	e5 = 1936
aX:
	T = 0
	ag = p
	w = e4
	ah = T
	ai = T
	aj = e5
	x = T
	ak = T
	y = T
	al = T
	am = T
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a8 == 0 {
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e6 {
		goto n
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e7
	if e7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e8 {
		goto o
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e9
	if e9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 == 0 {
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fa {
		goto p
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fb
	if fb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ba == 0 {
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fc {
		goto q
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fd
	if fd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fe {
		goto r
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ff
	if ff != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	fi = m.G1
	Fn3370(m, fi+48872, aj, fi+3301)
	a = m.M
	aC = ag
	aD = 0
	aE = ah
	aF = ai
	aG = ak
	aH = al
	aI = am
aY:
	if l == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fj {
		goto t
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fk
	if fk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if aE == 0 {
		goto u
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fl {
		goto u
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fm
	if fm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	if aG == 0 {
		goto v
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fn {
		goto v
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fo
	if fo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	if aF == 0 {
		goto w
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fp {
		goto w
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fq
	if fq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	if aI == 0 {
		goto x
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fr {
		goto x
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fs
	if fs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
x:
	if aH == 0 {
		goto y
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ft {
		goto y
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fu
	if fu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	if aC == 0 {
		goto z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fv {
		goto z
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fw
	if fw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bb == 0 {
		aJ = aD
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fx {
		aJ = aD
		goto f
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fy
	if fy != 0 {
		aJ = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aJ = aD
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	p = an
	goto ab
A:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bh + 1
	an = aK
	goto g
aZ:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= bP {
		an = bg
		goto g
	}
	aK = bg
	bh = bP
	goto A
a0:
	if U == 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
Z:
	switch l2 {
	case 0:
		goto a1
	case 1:
		goto aZ
	default:
		goto aQ
	}
aa:
	fC = m.G1
	fD = Fn3462(m, l3, l1+l2<<2, b+48, b+44, l2, bc, fC+48879)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fD < 0 {
		goto a0
	}
	if U != 0 {
		p = U
		goto ab
	}
	be = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(be)))
	if bJ < 1073741824 {
		aK = be
		bh = bJ
		goto A
	}
	an = be
	goto g
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bI {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bI + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	goto aa
a1:
	bf = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bK < 1073741824 {
		aK = bf
		bh = bK
		goto A
	}
	an = bf
	goto g
aR:
	bL = V + 6388
	goto aS
aT:
	bM = V + 122704
	goto aU
aW:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[2])))
	g = Fn3363(m, fL, aM, aM)
	a = m.M
	if g == 0 {
		e4 = aM
		e5 = 1937
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bS + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	bT = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	z = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if z == 0 {
		b0 = l
		goto a4
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bU + 1
a5:
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[5])))
	c = m.Env.PyObject_VectorcallMethod(m, fO, b+48, int32(-2147483647), z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto ac
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bX {
		goto ad
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bY
	if bY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	if c != 0 {
		goto a6
	}
	b0 = bZ
a4:
	W = 0
	ag = p
	w = W
	ah = g
	ai = W
	aj = 1938
	x = b0
	ak = W
	y = W
	al = W
	am = W
	goto e
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b1 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	aN = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fR
	E = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[9])))
	if E == 0 {
		goto a8
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b2 + 1
a9:
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[10])))
	ao = m.Env.PyObject_VectorcallMethod(m, fT, b+48, int32(-2147483646), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto ae
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto af
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	if ao != 0 {
		goto ba
	}
a8:
	cc = 0
	cd = 1941
bb:
	ap = 0
	ag = p
	w = cc
	ah = g
	ai = ap
	aj = cd
	x = ap
	ak = c
	y = ap
	al = ap
	am = ap
	goto e
bc:
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto ag
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	fW = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[6])))
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if ch == 0 {
		goto bd
	}
	fY = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, r, cg)
	a = m.M
	n = fY
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	ci = 1945
	if n == 0 {
		goto ah
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f0 = m.G28
	if cj == f0 {
		goto bf
	}
	f1 = m.G29
	if cj != f1 {
		goto bg
	}
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if ck <= 1073741823 {
		goto bh
	}
	aS = 0
	h = n
	aq = 0
B:
	ar = b + 52
	bk = 0
	s = bk
	t = aS
	i = bk
	d = bk
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if aq != 0 {
		goto bi
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f5 = m.G28
	cp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if f4 != f5 {
		goto bj
	}
	if cp <= t {
		goto h
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f6+t<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cq < 1073741824 {
		bn = bl
		cs = cq
		goto ai
	}
	aT = bl
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	e = aT
	aU = t + 1
bk:
	if s == 0 {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ga = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[11])))
	if e == cD {
		goto ak
	}
	gb = m.G5
	if e == gb {
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = m.G26
	if gc != gd {
		goto bl
	}
	ge = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ge != 1 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bp = as & 32
	cE = int32(uint32(as)>>2) & 7
	if cE == 1 {
		goto bm
	}
	if cE != 2 {
		goto bn
	}
	if bp == 0 {
		goto bo
	}
	if as&64 != 0 {
		goto bp
	}
	cF = 28
bq:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(e+cF))))
	at = gf
j:
	if at != 45 {
		goto i
	}
ak:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[12])))
	bq = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[13])))
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gp, bq, gq)
	a = m.M
	if au == cL {
		goto br
	}
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cN + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	A = au
bt:
	cQ = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[12])))
	bs = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[14])))
	gv = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bs, gv)
	a = m.M
	if av == 0 {
		goto bu
	}
	cR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cR {
		u = av
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cR + 1
	u = av
al:
	gz = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[15])))
	gA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cV == 0 {
		goto bv
	}
	gB = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, u, cU)
	a = m.M
	v = gB
bw:
	if v != 0 {
		goto bx
	}
	O = 0
	P = 1947
	Q = u
	R = i
	S = d
b:
	ag = r
	w = O
	ah = g
	ai = e
	aj = P
	x = h
	ak = c
	y = Q
	al = R
	am = S
	goto e
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b7 {
		goto am
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b8
	if b8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	bi = 0
	r = m.Env.PyObject_VectorcallMethod(m, fV, b+48, int32(-2147483646), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto an
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if r != 0 {
		goto bc
	}
	cc = bi
	cd = 1944
	goto bb
bd:
	fZ = m.Env.PyObject_GetAttr(m, r, cg)
	a = m.M
	n = fZ
	goto be
ao:
	bG = 0
	ag = r
	w = bi
	ah = g
	ai = bG
	aj = ci
	x = e2
	ak = c
	y = e3
	al = bG
	am = bG
	goto e
ah:
	e1 = 0
	e2 = e1
	e3 = e1
	goto ao
ap:
	if 1073741823 < bj {
		aS = aP
		h = aQ
		aq = aR
		goto B
	}
	co = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		aS = aP
		h = aQ
		aq = aR
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = aP
	h = aQ
	aq = aR
	goto B
bg:
	aO = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aO == 0 {
		goto ah
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(f2)+112))
	if cn != 0 {
		goto bz
	}
	e2 = aO
	e3 = 0
	goto ao
bh:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	cm = 0
	bj = cl
	aP = cm
	aQ = n
	aR = cm
	goto ap
bz:
	f3 = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = f3
	aP = -1
	aQ = aO
	aR = cn
	goto ap
bA:
	O = L
	P = N
	Q = 0
	R = i
	S = d
	goto b
h:
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		goto aq
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	if cw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		cA = cx
		goto bB
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	cA = cz
bB:
	aC = r
	aD = cA
	aE = g
	aF = s
	aG = c
	aH = i
	aI = d
	goto aY
bi:
	bo = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	if bo != 0 {
		e = bo
		aU = t
		goto bk
	}
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto h
	}
	f7 = m.G18
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = Fn3408(m, ct, f8)
	a = m.M
	if f9 != 0 {
		goto bC
	}
	cu = 0
	ag = r
	w = cu
	ah = g
	ai = s
	aj = ci
	x = h
	ak = c
	y = cu
	al = i
	am = d
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cs + 1
	aT = bn
	goto aj
bj:
	if cp <= t {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h+16+t<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cr {
		aT = bm
		goto aj
	}
	bn = bm
	cs = cr
	goto ai
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
a:
	goto bA
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eU {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eU + 1
bD:
	if D != 0 {
		goto bE
	}
	eV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eV + 52693
	hv = m.G41
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, eV+8717, b+32)
	a = m.M
	bF = 0
	O = bF
	P = 1951
	Q = bF
	R = K
	S = bF
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bu = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gJ
	aX = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[18])))
	bv = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[19])))
	if bv != gK {
		goto bF
	}
	dh = 24
bG:
	di = *(*int32)(unsafe.Add(a, uint32(aX+dh)))
	if di == 0 {
		goto ar
	}
	gN = m.T0[di].(func(*base.Module, int32, int32, int32, int32) int32)(m, aX, ar, -2147483646, 0)
	a = m.M
	q = gN
bH:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	if q == ax {
		goto k
	}
	gP = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[20])))
	F = m.Env.X_PyType_Lookup(m, dj, dk)
	a = m.M
	if F == 0 {
		goto bI
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gQ)+136))
	if dl != 0 {
		goto bJ
	}
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dm {
		f = F
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dm + 1
	f = F
as:
	gT = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[21])))
	G = m.Env.X_PyType_Lookup(m, do, dp)
	a = m.M
	if G == 0 {
		goto bK
	}
	dq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+136))
	if dr != 0 {
		goto bL
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ds + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = G
	dt = dq
bN:
	gV = m.G27
	if dt == gV {
		goto bO
	}
	ay = H
	Z = 0
	dy = -2147483648
	dz = ar
bP:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	B = Fn3379(m, ay, dz, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	if Z == dA {
		goto F
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dB {
		goto F
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC
	if dC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	dD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dD {
		goto at
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dE
	if dE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dF
	if B == dF {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto au
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	bx = gW
bQ:
	I = *(*int32)(unsafe.Add(a, uint32(bx)))
	if I == 0 {
		goto bR
	}
	gX = m.G5
	if I != gX {
		goto bS
	}
bR:
	dI = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if dI != 0 {
		bx = dI
		goto bQ
	}
	by = 0
	J = by
	j = by
	k = by
bT:
	if i == 0 {
		goto H
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		goto H
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	dN = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[12])))
	bB = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[13])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bB, g0)
	a = m.M
	if az == bA {
		goto bU
	}
	dO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dO {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dO + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	C = az
bW:
	g4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g5 = m.G27
	if g4 == g5 {
		goto bX
	}
	dU = -2147483647
	aA = C
	dV = ar
	aa = 0
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	a3 = Fn3379(m, aA, dV, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	if aa == 0 {
		goto I
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	if a3 == d0 {
		goto bZ
	}
	if d == 0 {
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d1 {
		goto J
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d2
	if d2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d3
	if j == d3 {
		goto K
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d4 {
		goto K
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d5
	if d5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	if J == 0 {
		goto L
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d6 {
		goto L
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto M
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	g6 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[22])))
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(g7)+64))
	if eb != 0 {
		goto b0
	}
	g8 = m.Env.PyObject_Call(m, f, ea, int32(0))
	a = m.M
	af = g8
aw:
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if af != 0 {
		goto b1
	}
	eP = 0
	O = eP
	P = 1949
	Q = eP
	R = B
	S = a3
	goto b
bl:
	cJ = 0
	gn = m.Env.PyObject_RichCompare(m, e, cD, int32(2))
	a = m.M
	cK = Fn3472(m, gn)
	a = m.M
	if cJ <= cK {
		goto b2
	}
	L = cJ
	N = 1946
	goto a
bn:
	if bp == 0 {
		goto b3
	}
	if as&64 != 0 {
		goto b4
	}
	cH = 28
b5:
	cI = e + cH
b6:
	gm = *(*int32)(unsafe.Add(a, uint32(cI)))
	at = gm
	goto j
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(gj))))
	at = gk
	goto j
bm:
	if bp == 0 {
		goto b7
	}
	if as&64 != 0 {
		goto b8
	}
	cG = 28
b9:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(e+cG))))
	at = gg
	goto j
bp:
	cF = 20
	goto bq
b7:
	gh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	at = gi
	goto j
b8:
	cG = 20
	goto b9
b3:
	gl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cI = gl
	goto b6
b4:
	cH = 20
	goto b5
b2:
	if cK == 0 {
		goto i
	}
	goto ak
N:
	L = 0
	N = 1947
	goto a
br:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ay
	}
	gr = m.G13
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_GivenExceptionMatches(m, cO, gs)
	a = m.M
	if gt != 0 {
		goto ca
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	L = cP
	N = 1947
	goto a
ay:
	br = Fn3383(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	if br == 0 {
		goto N
	}
	A = br
	goto bt
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bu:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto cb
	}
	gw = m.G13
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, cS, gx)
	a = m.M
	if gy == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	cT = Fn3383(m, bs)
	a = m.M
	if cT == 0 {
		goto N
	}
	u = cT
	goto al
bv:
	gC = m.Env.PyObject_GetAttr(m, u, cU)
	a = m.M
	v = gC
	goto bw
bx:
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cW {
		goto az
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cX
	if cX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	gD = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[23])))
	gE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cZ == 0 {
		goto cc
	}
	gF = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, v, cY)
	a = m.M
	X = gF
cd:
	if X != 0 {
		goto ce
	}
	O = v
	P = 1947
	Q = 0
	R = i
	S = d
	goto b
cc:
	gG = m.Env.PyObject_GetAttr(m, v, cY)
	a = m.M
	X = gG
	goto cd
ce:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto aA
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	gH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gI = m.G27
	if gH == gI {
		goto cf
	}
	c6 = -2147483647
	Y = 0
	aw = A
	c7 = ar
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	bt = Fn3379(m, aw, c7, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if Y == 0 {
		goto O
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c8 {
		goto O
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c9
	if c9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < da {
		goto aB
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = db
	if db != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	dc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dc {
		goto aC
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dd
	if dd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	if bt != 0 {
		goto ch
	}
	L = de
	N = 1947
	goto a
cf:
	aV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c2 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = c2 + 1
ci:
	c3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c3 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto aD
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	c6 = 2
	Y = aV
	aw = aW
	c7 = b + 48
	goto cg
ch:
	if d == 0 {
		goto P
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	D = bt
	K = i
	goto E
ar:
	gO = m.Env.PyObject_VectorcallDict(m, aX, ar, int32(-2147483646), int32(0))
	a = m.M
	q = gO
	goto bH
bF:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+85)))
	if gL&8 == 0 {
		goto ar
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bv)+28))
	dh = gM
	goto bG
k:
	L = ax
	N = 1949
	goto a
bJ:
	dn = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, F, q, dj)
	a = m.M
	if dn == 0 {
		goto k
	}
	f = dn
	goto as
bI:
	gR = m.G4
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetObject(m, gS, dk)
	a = m.M
	L = ax
	N = 1949
	goto a
l:
	O = 0
	P = 1949
	Q = 0
	R = B
	S = d
	goto b
m:
	D = d
	K = B
	goto E
G:
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eS {
		goto k
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eT
	if eT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	L = ax
	N = 1949
	goto a
bK:
	ht = m.G4
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetObject(m, hu, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto G
bL:
	aY = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, G, q, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	if aY == 0 {
		goto G
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	H = aY
	dt = gU
	goto bN
bO:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < du {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = du + 1
ck:
	dv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dv {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dv + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		goto aE
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	ay = aZ
	Z = bw
	dy = 1
	dz = b + 48
	goto bP
bS:
	dJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dJ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dJ + 1
cm:
	bz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dK {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dK + 1
cn:
	gY = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = I
	j = bz
	k = gY
	goto bT
b0:
	hn = m.G1
	ho = m.Env.Py_EnterRecursiveCall(m, hn+12537)
	a = m.M
	if ho != 0 {
		goto aF
	}
	eM = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, f, ea, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eM != 0 {
		af = eM
		goto aw
	}
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp != 0 {
		goto aF
	}
	hq = m.G1
	hr = m.G16
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetString(m, hs, hq+50997)
	a = m.M
aF:
	af = 0
	goto aw
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5 == 0 {
		goto Q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ee {
		goto Q
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ef
	if ef != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Q:
	eg = m.G1
	Fn3370(m, eg+48872, 1950, eg+3301)
	a = m.M
	Fn3371(m, a0, b+72, b+68, b+76)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if ae == 0 {
		goto R
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(g9)+64))
	if eh != 0 {
		goto co
	}
	ha = m.Env.PyObject_Call(m, f, ae, int32(0))
	a = m.M
	o = ha
aG:
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	el = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < el {
		goto aI
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = em
	if em != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aI:
	if o == 0 {
		goto R
	}
	hh = m.G22
	if o == hh {
		goto aJ
	}
	hi = m.G21
	if o == hi {
		goto aJ
	}
	hj = m.G5
	if o != hj {
		goto cp
	}
aJ:
	hk = m.G22
	bD = base.B2i32(o == hk)
cq:
	en = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < en {
		goto aK
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eo
	if eo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aK:
	if bD < 0 {
		goto R
	}
	if bD != 0 {
		goto cr
	}
	hm = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3409(m, hm, ab, ac, ad)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
R:
	ep = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = J
	if a6 == 0 {
		goto S
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eq {
		goto S
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = er
	if er != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
S:
	if j == 0 {
		goto T
	}
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if k != 0 {
		goto cs
	}
	goto l
bU:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto ct
	}
	g1 = m.G13
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dP, g2)
	a = m.M
	if g3 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	bC = Fn3383(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	if bC == 0 {
		goto c
	}
	C = bC
	goto bW
bX:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dQ {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dQ + 1
cu:
	dR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dR {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dR + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		goto aL
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aL:
	dU = 2
	aA = a2
	dV = b + 48
	aa = a1
	goto bY
bZ:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ec {
		goto c
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ed
	if ed != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto c
cs:
	eK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eK {
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eL
	if eL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto l
cr:
	if ab == 0 {
		goto U
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eu {
		goto U
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ev
	if ev != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ew
	if ac == ew {
		goto V
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ex {
		goto V
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ey
	if ey != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ez
	if ad == ez {
		goto W
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
W:
	eC = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = J
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	if a7 == eD {
		goto X
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eE {
		goto X
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eF
	if eF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
X:
	if j == 0 {
		goto Y
	}
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	if k == 0 {
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eI {
		goto m
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eJ
	if eJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto m
co:
	hb = m.G1
	hc = m.Env.Py_EnterRecursiveCall(m, hb+12537)
	a = m.M
	if hc != 0 {
		goto aM
	}
	ei = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, f, ae, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ei != 0 {
		o = ei
		goto aG
	}
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd != 0 {
		goto aM
	}
	he = m.G1
	hf = m.G16
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+50997)
	a = m.M
aM:
	o = 0
	goto aG
cp:
	hl = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bD = hl
	goto cq
b1:
	eQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eQ {
		goto aN
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eR
	if eR != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aN:
	D = a3
	K = B
	goto E
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	aB = m.Env.PyObject_VectorcallMethod(m, hz, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eW {
		goto aO
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eX
	if eX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	if aB == 0 {
		O = eY
		P = 1951
		Q = 0
		R = K
		S = D
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eZ {
		s = e
		t = aU
		i = K
		d = D
		goto C
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e0
	if e0 != 0 {
		s = e
		t = aU
		i = K
		d = D
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	s = e
	t = aU
	i = K
	d = D
	goto C
}
func Fn5328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gO, b, cx, gP, a9, cy, bA, cz, bB, cA, gQ, gR, bC, cB, bD, cC int32
	var ba, gS, gT, gU, gV, gW, cD, bE, bF, cE, gX, cF, cG, bG, aq, ar int32
	var gY, gZ, g0, g1, cH, bH, cI, as, g2, g3, cJ, g4, at, cK, g5, g6 int32
	var j, bb, aK, cL, cM, cN, g7, g8, cO, N, cP, cQ, cR, g9, bI, ha int32
	var aL, cS, cT, hb, hc, hd, cU, o, he, cV, hf, cW, hg, hh, p, cX int32
	var cY, cZ, hi, hj, bJ, bK, c0, c1, c2, c3, au, aM, c4, c5, c, c6 int32
	var c7, c8, c9, da, db, hk, bL, hl, aN, dc, dd, hm, hn, ho, de, q int32
	var hp, hq, bM, bN, df, dg, dh, di, av, aO, dj, dk, d, dl, dm, dn int32
	var do, dp, dq, hr, bO, hs, aP, dr, ds, ht, hu, hv, dt, r, hw, du int32
	var hx, dv, hy, hz, h, aQ, dw, dx, dy, hA, bP, hB, aR, dz, dA, hC int32
	var hD, hE, dB, s, hF, dC, hG, dD, hH, hI, O, dE, bQ, dF, dG, hJ int32
	var hK, bR, bS, dH, dI, dJ, dK, aw, dL, k, dM, dN, hL, P, dO, e int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, bT, dX, hM, bU, hN, aS, dY, dZ int32
	var hO, hP, hQ, d0, t, hR, d1, hS, d2, hT, hU, u, bc, d3, d4, hV int32
	var hW, bV, bW, d5, d6, d7, d8, d9, ax, aT, ea, l, eb, ec, ed, ee int32
	var hX, hY, hZ, h0, ef, eg, eh, ei, ej, ek, el, em, bX, h1, en, h2 int32
	var eo, h3, ay, h4, h5, f, aU, ep, eq, h6, h7, A, h8, er, h9, es int32
	var ia, ib, g, et, eu, ev, bY, ic, id, B, ew, ie, ex, ig, ey, ih int32
	var ii, v, ez, eA, ij, ik, bZ, b0, eB, eC, eD, eE, eF, b1, aV, eG int32
	var b2, eH, eI, b3, az, eJ, eK, il, im, b4, b5, eL, eM, eN, eO, b6 int32
	var aW, eP, eQ, eR, eS, eT, eU, eV, eW, eX, i, n, eY, in, b7, io int32
	var aX, eZ, e0, ip, iq, ir, e1, w, is, e2, it, e3, iu, iv, x, e4 int32
	var e5, iw, ix, b8, b9, e6, e7, e8, e9, Q, aA, fa, fb, iy, iz, R int32
	var fc, S, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, iA, ca, iB, aY int32
	var fn, fo, iC, iD, iE, fp, y, iF, fq, iG, fr, iH, iI, z, fs, ft int32
	var iJ, iK, cb, cc, fu, fv, fw, fx, aB, fy, T, fz, iL, U, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, bd, be, bf, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, fZ, f0, bg, bh, bi, bj, bk, bl, bm, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, C, D, E, F, G, H, I, J, K, f1, f2, V int32
	var W, X, Y, Z, aa, ab, ac, f3, f4, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ad, ae, af, ag, ah, ai, ge, gf, cm, cn, co, bn, bo, bp int32
	var bq, gg, aj, ak, al, am, an, ao, gh, gi, gj, gk, gl, gm, aZ, br int32
	var cp, bs, bt, bu, gn, gp, gq, ap, cq, cr, cs, ct, cu, cv, cw, gr int32
	var gs, a0, a1, a2, a3, a4, a5, a6, gt, gu, gv, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, L, bv, gF, gG, bw, gH, gI, a7, bx, iM, iN, iO int32
	var by, gJ, gK, bz, gL, gM, gN, a8 int32
	var iP int64
	_, _ = gU, iO
	gO = m.G0
	b = gO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cx = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gP
	iP = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iP
	if l3 == 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto e
	}
	if a9 == 0 {
		goto F
	}
	cy = l1 + l2<<2
	switch l2 {
	case 0:
		goto aL
	case 1:
		goto G
	case 2:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 82801
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba + 27185
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, ba+122245, b)
	a = m.M
f:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bz == 0 {
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gL {
		goto j
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gM
	if gM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
j:
	gN = m.G1
	Fn4944(m, gN+82750, 1898, gN+3579)
	a = m.M
	a8 = 0
g:
	m.G0 = b + 80
	return a8
e:
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if by == 0 {
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gJ {
		goto f
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gK
	if gK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bx + 82801
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx + 27185
	iM = m.G10
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, bx+122245, b+32)
	a = m.M
	goto e
aO:
	a7 = aq + 2
	goto c
aP:
	a7 = aq + 3
	goto c
h:
	bH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g2 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[27])))
	cJ = 1
	g4 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[28])))
	at = Fn4923(m, g3, b+64, cJ, g4, cJ)
	a = m.M
	if at != 0 {
		goto aQ
	}
	cK = m.G1
	Fn4944(m, cK+82750, 1900, cK+3579)
	a = m.M
	L = 0
i:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bv == 0 {
		goto k
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gF {
		goto k
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gG
	if gG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
k:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw == 0 {
		a8 = L
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gH {
		a8 = L
		goto g
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gI
	if gI != 0 {
		a8 = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	a8 = L
	goto g
H:
	cD = (2 - l2) & 3
	if cD == 0 {
		bG = l2
		goto aR
	}
	bE = l2
	bF = b + 56 + l2<<2
	cE = cD
aS:
	gX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gX == 0 {
		a7 = bE
		goto c
	}
	cF = bE + 1
	cG = cE + -1
	if cG != 0 {
		bE = cF
		bF = bF + 4
		cE = cG
		goto aS
	}
	bG = cF
aR:
	if uint32(l2+1) < 3 {
		goto h
	}
	aq = bG
	ar = b + 56 + bG<<2
aT:
	gY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if gY == 0 {
		a7 = aq
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if gZ != 0 {
		goto aU
	}
	a7 = aq + 1
	goto c
aL:
	gV = m.G1
	gW = Fn5146(m, l3, cy, b+64, b+56, l2, a9, gV+82801)
	a = m.M
	if gW < 0 {
		goto e
	}
	goto H
F:
	if l2 != 2 {
		goto aN
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cB + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cC {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cC + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	goto h
G:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cA {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cA + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB
	gQ = m.G1
	gR = Fn5146(m, l3, cy, b+64, b+56, l2, a9, gQ+82801)
	a = m.M
	if gR < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto H
aM:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cz {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cz + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	goto G
aU:
	g0 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if g0 == 0 {
		goto aO
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if g1 == 0 {
		goto aP
	}
	cH = aq + 4
	if cH != 2 {
		aq = cH
		ar = ar + 16
		goto aT
	}
	goto h
aQ:
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[26])))
	j = Fn4924(m, at, g6)
	a = m.M
	if j != 0 {
		goto aZ
	}
	bb = 0
	aZ = at
	br = bb
	cp = 1900
	bs = bb
	bt = bb
	bu = bb
I:
	gn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gn {
		goto J
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gp
	if gp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
J:
	gq = m.G1
	Fn4944(m, gq+82750, cp, gq+3579)
	a = m.M
	ap = 0
	if j == ap {
		a0 = ap
		a1 = br
		a2 = ap
		a3 = bs
		a4 = bt
		a5 = bu
		a6 = ap
		goto a0
	}
	cq = br
	cr = bs
	cs = bt
	ct = bu
	cu = ap
	cv = ap
	cw = ap
K:
	gr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gr {
		goto L
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gs
	if gs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	a0 = cv
	a1 = cq
	a2 = cw
	a3 = cr
	a4 = cs
	a5 = ct
	a6 = cu
a0:
	if a1 == 0 {
		goto l
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gt {
		goto l
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu
	if gu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
l:
	if a3 == 0 {
		goto m
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gv {
		goto m
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gw
	if gw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	if a4 == 0 {
		goto n
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gx {
		goto n
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gy
	if gy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	if a5 == 0 {
		goto o
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gz {
		goto o
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gA
	if gA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	if a6 == 0 {
		goto p
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gB {
		goto p
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gC
	if gC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	if a0 == 0 {
		L = a2
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gD {
		L = a2
		goto i
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gE
	if gE != 0 {
		L = a2
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	L = a2
	goto i
aZ:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 1
	if aK == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	cL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cL {
		goto M
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cM
	if cM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cN + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	cO = 0
	N = m.Env.PyObject_VectorcallMethod(m, g8, b+64, int32(-2147483646), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	if N != 0 {
		goto a2
	}
	gf = 1902
a3:
	cm = gf
	cn = cO
	co = 0
O:
	bn = cm
	bo = cn
	bp = co
	bq = 0
r:
	gg = 0
	aj = bn
	ak = bo
	al = bp
	am = bq
	an = gg
	ao = gg
a:
	gh = m.G1
	Fn4944(m, gh+82750, aj, gh+3579)
	a = m.M
	gi = ak
	gj = al
	gk = am
	gl = an
	gm = ao
a4:
	cq = N
	cr = gi
	cs = gj
	ct = gk
	cu = gl
	cv = gm
	cw = 0
	goto K
a2:
	cR = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[30])))
	bI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[31])))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bI, ha)
	a = m.M
	if aL == 0 {
		goto a5
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cS {
		o = aL
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cS + 1
	o = aL
P:
	he = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[32])))
	hf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if cW == 0 {
		goto a6
	}
	hg = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, o, cV)
	a = m.M
	p = hg
a7:
	if p != 0 {
		goto a8
	}
	cX = 0
	fN = o
	fO = cX
	fP = cX
	fQ = 1903
a9:
	fR = 0
	fS = fN
	fT = fO
	fU = fP
	fV = fR
	fW = fR
	fX = fQ
ba:
	fY = 0
	aC = fS
	aD = fY
	aE = fT
	aF = fU
	aG = fV
	aH = fW
	aI = fX
	aJ = fY
s:
	fZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fZ {
		bg = aD
		bh = aE
		bi = aF
		bj = aG
		bk = aH
		bl = aI
		bm = aJ
		goto t
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f0
	if f0 != 0 {
		bg = aD
		bh = aE
		bi = aF
		bj = aG
		bk = aH
		bl = aI
		bm = aJ
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	bg = aD
	bh = aE
	bi = aF
	bj = aG
	bk = aH
	bl = aI
	bm = aJ
t:
	cd = bg
	ce = bh
	cf = bi
	cg = bj
	ch = bk
	ci = bl
	cj = bm
	ck = 0
bb:
	cl = 0
	if cd == cl {
		V = cl
		W = ce
		X = cf
		Y = cg
		Z = ch
		aa = ci
		ab = cj
		ac = ck
		goto u
	}
	C = cl
	D = cd
	E = ce
	F = cf
	G = cg
	H = ch
	I = ci
	J = cj
	K = ck
d:
	f1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f1 {
		V = C
		W = E
		X = F
		Y = G
		Z = H
		aa = I
		ab = J
		ac = K
		goto u
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f2
	if f2 != 0 {
		V = C
		W = E
		X = F
		Y = G
		Z = H
		aa = I
		ab = J
		ac = K
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	V = C
	W = E
	X = F
	Y = G
	Z = H
	aa = I
	ab = J
	ac = K
u:
	if ab == 0 {
		goto v
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f3 {
		goto v
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f4
	if f4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if V == 0 {
		ad = W
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ac
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f5 {
		ad = W
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ac
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f6
	if f6 != 0 {
		ad = W
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ac
		goto b
	}
	f7 = V
	f8 = W
	f9 = X
	ga = Y
	gb = Z
	gc = aa
	gd = ac
bc:
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
	ad = f8
	ae = f9
	af = ga
	ag = gb
	ah = gc
	ai = gd
b:
	ge = m.G1
	Fn4944(m, ge+82750, ah, ge+3579)
	a = m.M
	gi = ad
	gj = ae
	gk = af
	gl = ag
	gm = ai
	goto a4
Q:
	gf = 1903
	goto a3
a5:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bd
	}
	hb = m.G13
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cT, hc)
	a = m.M
	if hd == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cU = Fn4947(m, bI)
	a = m.M
	if cU == 0 {
		goto Q
	}
	o = cU
	goto P
a6:
	hh = m.Env.PyObject_GetAttr(m, o, cV)
	a = m.M
	p = hh
	goto a7
R:
	cm = 1905
	cn = c
	co = da
	goto O
S:
	bn = 1906
	bo = c
	bp = d
	bq = dp
	goto r
a8:
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cY {
		goto T
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cZ
	if cZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	hi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hj = m.G27
	if hi == hj {
		goto be
	}
	au = 0
	aM = p
	c4 = b + 68
	c5 = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	c = Fn4931(m, aM, c4, c5)
	a = m.M
	if au == 0 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto w
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c8 {
		goto U
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = c9
	if c9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	da = 0
	if c != 0 {
		goto bg
	}
	cm = 1903
	cn = 0
	co = da
	goto O
be:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c0 + 1
bh:
	c1 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c1 + 1
bi:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto V
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	au = bK
	aM = bJ
	c4 = b + 64
	c5 = 2
	goto bf
bg:
	db = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[30])))
	bL = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[33])))
	hl = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bL, hl)
	a = m.M
	if aN == 0 {
		goto bj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dc {
		q = aN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dc + 1
	q = aN
W:
	hp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hq = m.G27
	if hp == hq {
		goto bk
	}
	av = 0
	aO = q
	dj = b + 68
	dk = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	d = Fn4931(m, aO, dj, dk)
	a = m.M
	if av == 0 {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dl {
		goto x
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dm
	if dm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	dn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dn {
		goto X
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = do
	if do != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
X:
	dp = 0
	if d != 0 {
		goto bm
	}
	bn = 1905
	bo = c
	bp = 0
	bq = dp
	goto r
bj:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bn
	}
	hm = m.G13
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, dd, hn)
	a = m.M
	if ho == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	de = Fn4947(m, bL)
	a = m.M
	if de == 0 {
		goto R
	}
	q = de
	goto W
bk:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < df {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = df + 1
bo:
	dg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dg {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dg + 1
bp:
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	av = bN
	aO = bM
	dj = b + 64
	dk = 2
	goto bl
bm:
	dq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	bO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[31])))
	hs = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bO, hs)
	a = m.M
	if aP == 0 {
		goto bq
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dr {
		r = aP
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dr + 1
	r = aP
Z:
	hw = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[34])))
	hx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dv == 0 {
		goto br
	}
	hy = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, r, du)
	a = m.M
	h = hy
bs:
	if h != 0 {
		goto bt
	}
	aQ = 0
	C = aQ
	D = r
	E = c
	F = d
	G = aQ
	H = aQ
	I = 1906
	J = aQ
	K = aQ
	goto d
bq:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bu
	}
	ht = m.G13
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, ds, hu)
	a = m.M
	if hv == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dt = Fn4947(m, bO)
	a = m.M
	if dt == 0 {
		goto S
	}
	r = dt
	goto Z
br:
	hz = m.Env.PyObject_GetAttr(m, r, du)
	a = m.M
	h = hz
	goto bs
bt:
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	dy = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[30])))
	bP = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[35])))
	hB = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bP, hB)
	a = m.M
	if aR == 0 {
		goto bv
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dz {
		s = aR
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dz + 1
	s = aR
ab:
	hF = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[36])))
	hG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dD == 0 {
		goto bw
	}
	hH = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, s, dC)
	a = m.M
	O = hH
bx:
	dE = 1906
	if O != 0 {
		goto by
	}
	bQ = 0
	aC = h
	aD = s
	aE = c
	aF = d
	aG = bQ
	aH = bQ
	aI = dE
	aJ = bQ
	goto s
ac:
	fN = h
	fO = c
	fP = d
	fQ = 1906
	goto a9
bv:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bz
	}
	hC = m.G13
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, dA, hD)
	a = m.M
	if hE == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dB = Fn4947(m, bP)
	a = m.M
	if dB == 0 {
		goto ac
	}
	s = dB
	goto ab
bw:
	hI = m.Env.PyObject_GetAttr(m, s, dC)
	a = m.M
	O = hI
	goto bx
by:
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dF {
		goto ad
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dG
	if dG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	hJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hK = m.G27
	if hJ == hK {
		goto bA
	}
	aw = h
	dL = b + 68
	k = 0
	dM = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	dN = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hL
	P = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[37])))
	if P == 0 {
		goto bC
	}
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dO {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dO + 1
bD:
	e = m.Env.PyObject_Vectorcall(m, aw, dL, dM, P)
	a = m.M
	if k == 0 {
		goto y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dP {
		goto y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dQ
	if dQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dS
	if dS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	dV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dV {
		goto ag
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dW
	if dW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ag:
	if e != 0 {
		goto bE
	}
	bT = 0
	ad = c
	ae = d
	af = bT
	ag = bT
	ah = 1906
	ai = bT
	goto b
bA:
	bR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dH {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dH + 1
bF:
	dI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dI {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dI + 1
bG:
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dJ {
		goto ah
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dK
	if dK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	aw = bR
	dL = b + 64
	k = bS
	dM = 2
	goto bB
z:
	bn = 1907
	bo = c
	bp = d
	bq = e
	goto r
ai:
	el = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < el {
		goto aj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = em
	if em != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	if ek != 0 {
		i = e
		n = 0
		goto ak
	}
	bX = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h1
	en = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[39])))
	eo = 1
	h3 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[40])))
	ay = Fn4923(m, h2, b+64, eo, h3, eo)
	a = m.M
	if ay != 0 {
		goto bH
	}
	aj = 1908
	ak = c
	al = d
	am = e
	an = 0
	ao = en
	goto a
bC:
	eg = 0
	if k == eg {
		goto A
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto A
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	ej = 0
	aC = aw
	aD = ej
	aE = c
	aF = d
	aG = eg
	aH = ej
	aI = dE
	aJ = O
	goto s
bE:
	dX = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[30])))
	bU = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[41])))
	hN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bU, hN)
	a = m.M
	if aS == 0 {
		goto bI
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dY {
		t = aS
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dY + 1
	t = aS
al:
	hR = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[42])))
	hS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if d2 == 0 {
		goto bJ
	}
	hT = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, t, d1)
	a = m.M
	u = hT
bK:
	if u != 0 {
		goto bL
	}
	bc = 0
	C = bc
	D = t
	E = c
	F = d
	G = e
	H = bc
	I = 1907
	J = bc
	K = bc
	goto d
bI:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bM
	}
	hO = m.G13
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dZ, hP)
	a = m.M
	if hQ == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	d0 = Fn4947(m, bU)
	a = m.M
	if d0 == 0 {
		goto z
	}
	t = d0
	goto al
bJ:
	hU = m.Env.PyObject_GetAttr(m, t, d1)
	a = m.M
	u = hU
	goto bK
bL:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto am
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	hV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hW = m.G27
	if hV == hW {
		goto bN
	}
	d9 = b + 68
	ax = 0
	aT = u
	ea = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	l = Fn4931(m, aT, d9, ea)
	a = m.M
	if ax == 0 {
		goto B
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eb {
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ec
	if ec != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	ed = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
an:
	if l == 0 {
		goto z
	}
	hX = m.G22
	if l == hX {
		goto ao
	}
	hY = m.G21
	if l == hY {
		goto ao
	}
	hZ = m.G5
	if l != hZ {
		goto bP
	}
ao:
	h0 = m.G22
	ek = base.B2i32(l == h0)
	goto ai
bN:
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d5 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d5 + 1
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d6 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d6 + 1
bR:
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	d9 = b + 64
	ax = bW
	aT = bV
	ea = 2
	goto bO
bP:
	ef = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= ef {
		ek = ef
		goto ai
	}
	aZ = l
	br = N
	cp = 1907
	bs = c
	bt = d
	bu = e
	goto I
ak:
	eY = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[30])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[31])))
	io = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, in, b7, io)
	a = m.M
	if aX == 0 {
		goto bS
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		w = aX
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eZ + 1
	w = aX
aq:
	is = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[43])))
	it = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if e3 == 0 {
		goto bT
	}
	iu = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, w, e2)
	a = m.M
	x = iu
bU:
	if x != 0 {
		goto bV
	}
	bd = w
	be = 1914
	bf = 0
bW:
	fL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fL {
		ad = c
		ae = d
		af = i
		ag = n
		ah = be
		ai = bf
		goto b
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fM
	if fM == 0 {
		f7 = bd
		f8 = c
		f9 = d
		ga = i
		gb = n
		gc = be
		gd = bf
		goto bc
	}
	ad = c
	ae = d
	af = i
	ag = n
	ah = be
	ai = bf
	goto b
bH:
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[38])))
	f = Fn4924(m, ay, h5)
	a = m.M
	if f == 0 {
		aZ = ay
		br = N
		cp = 1908
		bs = c
		bt = d
		bu = e
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
	if aU == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ep = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ep {
		goto ar
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eq
	if eq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ar:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[31])))
	A = Fn4925(m, h7)
	a = m.M
	if A == 0 {
		aj = 1910
		ak = c
		al = d
		am = e
		an = f
		ao = en
		goto a
	}
	h8 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[44])))
	h9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	es = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if es == 0 {
		goto bX
	}
	ia = m.T0[es].(func(*base.Module, int32, int32) int32)(m, A, er)
	a = m.M
	g = ia
bY:
	if g != 0 {
		goto bZ
	}
	fS = A
	fT = c
	fU = d
	fV = e
	fW = f
	fX = 1910
	goto ba
bX:
	ib = m.Env.PyObject_GetAttr(m, A, er)
	a = m.M
	g = ib
	goto bY
bZ:
	et = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < et {
		goto as
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eu
	if eu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	ev = 0
	bY = 1911
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[31])))
	B = Fn4925(m, id)
	a = m.M
	if B == 0 {
		ew = 0
		C = ew
		D = g
		E = c
		F = d
		G = e
		H = f
		I = bY
		J = ev
		K = ew
		goto d
	}
	ie = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[45])))
	ig = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if ey == 0 {
		goto b0
	}
	ih = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, B, ex)
	a = m.M
	v = ih
b1:
	if v != 0 {
		goto b2
	}
	C = B
	D = g
	E = c
	F = d
	G = e
	H = f
	I = bY
	J = ev
	K = 0
	goto d
b0:
	ii = m.Env.PyObject_GetAttr(m, B, ex)
	a = m.M
	v = ii
	goto b1
b2:
	ez = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
at:
	ij = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ik = m.G27
	if ij == ik {
		goto b3
	}
	eF = b + 68
	b1 = 0
	aV = v
	eG = -2147483646
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	b2 = Fn4931(m, aV, eF, eG)
	a = m.M
	Fn4894(m, b1)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eH {
		goto au
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eI
	if eI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
au:
	if b2 != 0 {
		goto b5
	}
	b3 = 0
	C = b3
	D = g
	E = c
	F = d
	G = e
	H = f
	I = bY
	J = b3
	K = b3
	goto d
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eB {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eB + 1
b6:
	eC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eC {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eC + 1
b7:
	eD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eD {
		goto av
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eE
	if eE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	eF = b + 64
	b1 = b0
	aV = bZ
	eG = 3
	goto b4
b5:
	az = m.Env.PyList_New(m, int32(2))
	a = m.M
	if az == 0 {
		aC = b2
		aD = g
		aE = c
		aF = d
		aG = e
		aH = f
		aI = 1911
		aJ = 0
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eJ {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ + 1
b8:
	eK = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(eK))) = e
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	im = m.G27
	if il == im {
		goto b9
	}
	b6 = 0
	aW = g
	eP = b + 68
	eQ = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	eR = Fn4931(m, aW, eP, eQ)
	a = m.M
	Fn4894(m, b6)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eS {
		goto aw
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eT
	if eT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aw:
	eU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eU {
		goto ax
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eV
	if eV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ax:
	if eR != 0 {
		goto cb
	}
	aj = 1910
	ak = c
	al = d
	am = e
	an = f
	ao = 0
	goto a
b9:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eL {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eL + 1
cc:
	eM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eM {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eM + 1
cd:
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eN {
		goto ay
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eO
	if eO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	b6 = b5
	aW = b4
	eP = b + 64
	eQ = 2
	goto ca
cb:
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eW {
		goto az
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eX
	if eX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	i = eR
	n = f
	goto ak
aA:
	aj = 1914
	ak = c
	al = d
	am = i
	an = n
	ao = 0
	goto a
bS:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto ce
	}
	ip = m.G13
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, e0, iq)
	a = m.M
	if ir == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	e1 = Fn4947(m, b7)
	a = m.M
	if e1 == 0 {
		goto aA
	}
	w = e1
	goto aq
bT:
	iv = m.Env.PyObject_GetAttr(m, w, e2)
	a = m.M
	x = iv
	goto bU
bV:
	e4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e4 {
		goto aB
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e5
	if e5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	iw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ix = m.G27
	if iw == ix {
		goto cf
	}
	Q = 0
	aA = x
	fa = b + 64 | 4
	fb = -2147483647
cg:
	iy = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	iz = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[46])))
	if R == 0 {
		fk = Q
		fl = aA
		goto ch
	}
	fc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fc {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fc + 1
ci:
	S = m.Env.PyObject_Vectorcall(m, aA, fa, fb, R)
	a = m.M
	if Q == 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fd {
		goto D
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fe
	if fe != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	ff = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ff {
		goto aC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fg
	if fg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	fh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fh {
		goto aD
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi
	if fi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	if S != 0 {
		goto cj
	}
	fj = 0
	fk = fj
	fl = fj
ch:
	bg = fk
	bh = c
	bi = d
	bj = i
	bk = n
	bl = 1914
	bm = fl
	goto t
cf:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e6 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = e6 + 1
ck:
	e7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e7 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e7 + 1
cl:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e8 {
		goto aE
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e9
	if e9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	Q = b9
	aA = b8
	fa = b + 64
	fb = 2
	goto cg
cj:
	fm = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[30])))
	ca = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[31])))
	iB = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, iA, ca, iB)
	a = m.M
	if aY == 0 {
		goto cm
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fn {
		y = aY
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fn + 1
	y = aY
aF:
	iF = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[47])))
	iG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if fr == 0 {
		goto cn
	}
	iH = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, y, fq)
	a = m.M
	z = iH
co:
	if z != 0 {
		goto cp
	}
	bd = y
	be = 1917
	bf = S
	goto bW
cm:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto aG
	}
	iC = m.G13
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, fo, iD)
	a = m.M
	if iE != 0 {
		goto cq
	}
	aj = 1917
	ak = c
	al = d
	am = i
	an = n
	ao = S
	goto a
aG:
	fp = Fn4947(m, ca)
	a = m.M
	if fp != 0 {
		y = fp
		goto aF
	}
	aj = 1917
	ak = c
	al = d
	am = i
	an = n
	ao = S
	goto a
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
cn:
	iI = m.Env.PyObject_GetAttr(m, y, fq)
	a = m.M
	z = iI
	goto co
cp:
	fs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	iJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iK = m.G27
	if iJ == iK {
		goto cr
	}
	aB = z
	fy = -2147483648
	T = 0
	fz = b + 64 | 4
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	iL = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[48])))
	if U == 0 {
		fJ = aB
		fK = T
		goto ct
	}
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fA {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fA + 1
cu:
	fB = m.Env.PyObject_Vectorcall(m, aB, fz, fy, U)
	a = m.M
	if T == 0 {
		goto E
	}
	fC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto aI
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	if fF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	fG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fG {
		goto aJ
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fH
	if fH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	if fB != 0 {
		cq = N
		cr = c
		cs = d
		ct = i
		cu = n
		cv = S
		cw = fB
		goto K
	}
	fI = 0
	fJ = fI
	fK = fI
ct:
	cd = fJ
	ce = c
	cf = d
	cg = i
	ch = n
	ci = 1917
	cj = fK
	ck = S
	goto bb
cr:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fu {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fu + 1
cv:
	fv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fv {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fv + 1
cw:
	fw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fw {
		goto aK
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fx
	if fx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aK:
	aB = cb
	fy = 1
	T = cc
	fz = b + 64
	goto cs
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bp, b, bq, Y, Z, ao, aa, br, bs, o, F, bt, bu, bv, G int32
	var ap, d, ab, bw, aq, ar, as, H, bx, by, bz, at, au, e, av, bA int32
	var bB, aw, bC, ax, ay, az, aA, p, aB, aC, bD, bE, ac, ad, aD, aE int32
	var bF, I, J, z, ae, af, aF, i, aG, aH, ag, f, g, bG, u, aI int32
	var aJ, aK, c, aL, aM, aN, bH, ah, bI, A, aO, aP, bJ, bK, bL, ai int32
	var aQ, aR, aS, aT, B, aU, aV, aW, aX, aY, bM, bN, v, C, aZ, a0 int32
	var aj, ak, a1, a2, q, j, K, L, al, w, a3, a4, a5, a6, a7, a8 int32
	var a9, bO, bP, N, O, P, Q, R, ba, bb, r, s, t, S, bc, bd int32
	var x, y, D, T, be, bf, bg, bQ, U, V, W, am, bh, k, l, n int32
	var bi, bj, bk, bl, h, X, bm, bn, bo, E int32
	var bR int64
	_, _ = bv, bz
	an = 0
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	bq = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == an {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto a
	}
	if Y == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 11777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 122704
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, H+122245, b)
	a = m.M
a:
	bo = m.G1
	Fn5788(m, bo+11738, 800, bo+2753)
	a = m.M
	E = 0
c:
	m.G0 = b + 80
	return E
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		E = h
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		E = h
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	if bn != 0 {
		E = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	E = h
	goto c
E:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto F
	}
	r = 0
	s = ab
	t = 805
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		x = r
		y = s
		D = t
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bc {
		x = r
		y = s
		D = t
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bd
	if bd != 0 {
		x = r
		y = s
		D = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	x = r
	y = s
	D = t
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	bg = m.G1
	Fn5788(m, bg+11738, D, bg+2753)
	a = m.M
	if e != 0 {
		goto G
	}
	k = x
	l = y
	n = 0
e:
	if l == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if k == 0 {
		h = n
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		h = n
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = n
	goto b
H:
	if o == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
j:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bw = m.G5
	if d != bw {
		goto E
	}
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		h = aq
		goto b
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	h = as
	goto b
r:
	if l2 != 1 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	d = G
	goto j
s:
	aa = 0
	br = m.G1
	bs = Fn5889(m, l3, l1+l2<<2, b+56, aa, b+52, l2, Y, br+11777, aa)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs < aa {
		goto H
	}
	if l2 != 0 {
		d = o
		goto j
	}
	if o != 0 {
		d = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 11777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 122704
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, F+122245, b+32)
	a = m.M
	goto a
C:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto s
t:
	if 1073741823 < am {
		k = U
		l = V
		n = W
		goto e
	}
	bh = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		k = U
		l = V
		n = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = U
	l = V
	n = W
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G9
	bB = m.G1
	if av == bA {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[50])))
	bC = m.G33
	if av != bC {
		goto L
	}
K:
	ax = m.Env.PyDict_Size(m, d)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		z = d
		ae = 1
		af = ax
		goto u
	}
	az = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + az
	z = d
	ae = az
	af = ax
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if z != 0 {
		i = z
		aG = ae
		aH = af
		goto v
	}
	aF = 0
M:
	x = aF
	y = 0
	D = 806
	goto d
v:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	f = ag
	g = ag
k:
	bG = Fn5906(m, i, aH, b+76, b+72, b+68, aG)
	a = m.M
	switch bG + 1 {
	case 0:
		P = f
		Q = g
		R = 806
		goto N
	case 1:
		goto O
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f == aK {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aN = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[51])))
	ah = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[52])))
	bI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bH, ah, bI)
	a = m.M
	if A == 0 {
		goto P
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = A
R:
	aU = m.Env.PyObject_IsInstance(m, c, B)
	a = m.M
	if aU == -1 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	if aU == aX {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
T:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G27
	if bM == bN {
		goto U
	}
	q = c
	j = 0
	K = -2147483648
	L = b + 60
o:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	w = Fn5779(m, q, L, K, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	if j == al {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if w != 0 {
		goto V
	}
	N = c
	O = 808
q:
	P = N
	Q = u
	R = O
N:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		r = P
		s = Q
		t = R
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		r = P
		s = Q
		t = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = P
	s = Q
	t = R
	goto g
y:
	i = p
	aG = aA
	aH = 0
	goto v
L:
	if aw == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aA = 0
	p = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483647), aA)
	a = m.M
	if p != 0 {
		goto X
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	aF = aB
	goto M
f:
	z = I
	ae = 0
	af = J
	goto u
W:
	bF = m.Env.PyObject_GetIter(m, d)
	a = m.M
	I = bF
	J = 0
	goto f
X:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = m.G29
	if aC == bD {
		goto y
	}
	bE = m.G28
	if aC == bE {
		goto y
	}
	ac = m.Env.PyObject_GetIter(m, p)
	a = m.M
	ad = 0
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		I = ac
		J = ad
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		I = ac
		J = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = ac
	J = ad
	goto f
Y:
	N = c
	O = 812
	goto q
S:
	bP = m.Env.PyDict_SetItem(m, e, u, c)
	a = m.M
	if 0 <= bP {
		f = c
		g = u
		goto k
	}
	goto Y
U:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + 1
aa:
	aj = 1
	ak = b + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		q = C
		j = v
		K = aj
		L = ak
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		q = C
		j = v
		K = aj
		L = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = C
	j = v
	K = aj
	L = ak
	goto o
n:
	N = c
	O = 807
	goto q
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS <= 1073741823 {
		goto ab
	}
	k = f
	l = g
	n = e
	goto e
P:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto A
	}
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aP, bK)
	a = m.M
	if bL != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto n
A:
	ai = Fn5791(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	if ai != 0 {
		B = ai
		goto R
	}
	goto n
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ab:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	U = f
	V = g
	W = e
	am = aT
	goto t
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	a9 = m.G5
	if w == a9 {
		f = a9
		g = u
		goto k
	}
	bO = m.Env.PyDict_SetItem(m, e, u, w)
	a = m.M
	if 0 <= bO {
		f = w
		g = u
		goto k
	}
	N = w
	O = 810
	goto q
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	U = x
	V = y
	W = 0
	am = bQ
	goto t
}
func Fn7711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, gl, b, y, b7, gm, a4, b8, bt, b9, bu, ca, gn, gp, bv, cb int32
	var bw, cc, a5, gq, gr, gs, gt, gu, cd, bx, by, ce, gv, cf, cg, bz int32
	var am, an, gw, gx, gy, gz, ch, aH, bA, ci, l, cj, n, ck, gA, gB int32
	var cl, cm, a6, gC, cn, aI, co, d, bB, a7, a8, bC, bD, f, e, g int32
	var cp, cq, ae, j, gD, gE, cr, gF, bE, cs, bF, ct, cu, bG, bH, cv int32
	var cw, gG, gH, gI, cx, cy, a9, cz, cA, B, gJ, cB, gK, cC, bI, bJ int32
	var gL, gM, cD, gN, gO, gP, gQ, cE, O, cF, cG, gR, cH, gS, cI, gT int32
	var gU, cJ, cK, cL, ao, c, cM, cN, cO, gV, bK, gW, aJ, cP, cQ, gX int32
	var gY, gZ, cR, ag, cS, cT, cU, g0, cV, g1, cW, g2, g3, ah, cX, aK int32
	var g4, cY, cZ, g5, c0, g6, c1, c2, g7, c3, g8, c4, g9, ha, h, hb int32
	var c5, c6, c7, aL, hc, hd, c8, he, hf, hg, ba, hh, hi, hj, aM, hk int32
	var hl, c9, da, hm, hn, i, ho, db, dc, bL, hp, dd, hq, hr, hs, ht int32
	var hu, de, hv, hw, df, bM, hx, dg, hy, ap, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, dh, di, dj, hM, hN, dk, hO, dl, hP int32
	var dm, hQ, dn, hR, bN, hS, aN, do, dp, hT, hU, hV, dq, P, hW, hX int32
	var bO, bP, dr, ds, dt, du, aO, dv, aq, dw, hY, hZ, h0, h1, dx, bb int32
	var dy, dz, dA, dB, dC, dD, h2, h3, h4, h5, h6, dE, h7, bQ, h8, aP int32
	var dF, dG, h9, ia, ib, ic, id, dH, Q, ie, ig, bR, bS, dI, dJ, dK int32
	var dL, aQ, dM, ar, dN, ih, ii, ij, ik, dO, bc, dP, dQ, dR, dS, il int32
	var dT, im, dU, dV, bT, bU, af, dW, in, bV, io, aR, dX, dY, ip, iq int32
	var ir, dZ, R, is, d0, it, d1, iu, iv, S, bW, d2, d3, iw, ix, bX int32
	var bY, d4, d5, d6, d7, aS, as, d8, d9, ea, C, eb, ec, ed, ee, ef int32
	var iy, iz, iA, iB, eg, eh, ei, ej, ek, el, iC, iD, iE, em, bd, en int32
	var iF, iG, eo, z, o, iH, ep, iI, eq, iJ, iK, A, er, iL, iM, iN int32
	var iO, es, et, eu, ev, ew, aT, D, ex, iP, bZ, iQ, aU, ey, ez, iR int32
	var iS, iT, eA, p, eB, iU, iV, eC, eD, eE, be, iW, eF, iX, b0, bf int32
	var bg, bh, eG, bi, k, aV, T, q, iY, iZ, eH, i0, b1, eI, b2, eJ int32
	var eK, b3, b4, eL, eM, i1, i2, i3, eN, eO, eP, eQ, bj, b5, eR, eS int32
	var eT, eU, E, bk, eV, eW, i4, i5, i6, eX, i7, i8, ai, i9, eY, eZ int32
	var aW, aX, e0, e1, ja, e2, jb, e3, jc, jd, aj, e4, bl, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, je, jf, jg, aY, aZ, fd, fe, ff, b6, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, r, s, t, u, v, w, x, U, V, W, X, Y, Z, aa int32
	var ab, F, G, H, ac, I, J, K, L, N, fA, fB, fC, fD, fE, fF int32
	var fG, fH, at, au, av, aw, ax, fI, fJ, fK, bm, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, ay, az, aA, aB, aC, aD, a0, aE, aF, aG, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, ad, ak, al, bn int32
	var f8, f9, bo, ga, gb, gc, gd, a1, bp, jh, ji, jj, bq, ge, gf, br int32
	var gg, gh, gi, gj, gk, a2, a3 int32
	var jk int64
	_, _, _ = gs, hJ, jj
	bs = 0
	gl = m.G0
	b = gl - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == bs {
		a2 = b
		a3 = bs
		goto j
	}
	b7 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gm
	jk = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jk
	if l3 == 0 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto k
	}
	if a4 == 0 {
		goto O
	}
	b8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aW
	case 1:
		goto P
	case 2:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5 + 11581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5 + 27185
	gq = m.G10
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, a5+122245, b+32)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if br == 0 {
		goto r
	}
	gg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gg {
		goto r
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gh
	if gh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
r:
	gi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= gi {
		goto Q
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gj
	if gj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	gk = m.G1
	Fn7562(m, gk+11555, 651, gk+2283)
	a = m.M
	a2 = b
	a3 = bs
j:
	m.G0 = a2 + 112
	return a3
k:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bq == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp + 11581
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp + 27185
	jh = m.G10
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, bp+122245, b+64)
	a = m.M
	goto k
aZ:
	a1 = am + 2
	goto e
a0:
	a1 = am + 3
	goto e
m:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ci = 0
	l = m.Env.PyList_New(m, ci)
	a = m.M
	if l != 0 {
		goto a1
	}
	cj = m.G1
	Fn7562(m, cj+11555, 679, cj+2283)
	a = m.M
	ad = b
	ak = ci
	al = y
n:
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	if bn == 0 {
		goto s
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f8 {
		goto s
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = f9
	if f9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	if bo == 0 {
		goto t
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ga {
		goto t
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gb
	if gb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
t:
	gc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= gc {
		a2 = ad
		a3 = ak
		goto j
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gd
	if gd != 0 {
		a2 = ad
		a3 = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	a2 = ad
	a3 = ak
	goto j
R:
	cd = (2 - l2) & 3
	if cd == 0 {
		bz = l2
		goto a2
	}
	bx = l2
	by = b + 88 + l2<<2
	ce = cd
a3:
	gv = *(*int32)(unsafe.Add(a, uint32(by)))
	if gv == 0 {
		a1 = bx
		goto e
	}
	cf = bx + 1
	cg = ce + -1
	if cg != 0 {
		bx = cf
		by = by + 4
		ce = cg
		goto a3
	}
	bz = cf
a2:
	if uint32(l2+1) < 3 {
		goto m
	}
	am = bz
	an = b + 88 + bz<<2
a4:
	gw = *(*int32)(unsafe.Add(a, uint32(an)))
	if gw == 0 {
		a1 = am
		goto e
	}
	gx = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if gx != 0 {
		goto a5
	}
	a1 = am + 1
	goto e
aW:
	gt = m.G1
	gu = Fn7687(m, l3, b8, b+96, y, b+88, l2, a4, gt+11581, 1)
	a = m.M
	if gu < 0 {
		goto k
	}
	goto R
O:
	if l2 != 2 {
		goto aY
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cb {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cb + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	goto m
P:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ca {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ca + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	gn = m.G1
	gp = Fn7687(m, l3, b8, b+96, y, b+88, l2, a4, gn+11581, 1)
	a = m.M
	if gp < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto R
aX:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b9 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	goto P
a5:
	gy = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if gy == 0 {
		goto aZ
	}
	gz = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if gz == 0 {
		goto a0
	}
	ch = am + 4
	if ch != 2 {
		am = ch
		an = an + 16
		goto a4
	}
	goto m
a1:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto ba
	}
	fJ = 680
bb:
	fK = m.G1
	Fn7562(m, fK+11555, fJ, fK+2283)
	a = m.M
	bm = 0
	fL = b
	fM = y
	fN = bm
	fO = bm
	fP = l
	fQ = n
	fR = bm
	fS = bm
bc:
	fT = 0
	ay = fT
	az = fL
	aA = fT
	aB = fM
	aC = fN
	aD = fO
	a0 = fP
	aE = fQ
	aF = fR
	aG = fS
S:
	fU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fU {
		goto T
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV
	if fV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	if aE == 0 {
		goto u
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fW {
		goto u
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fX
	if fX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	if aC == 0 {
		goto v
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fY {
		goto v
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fZ
	if fZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if aD == 0 {
		goto w
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f0 {
		goto w
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f1
	if f1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f2 {
		goto x
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f3
	if f3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	if aG == 0 {
		goto y
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f4 {
		goto y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f5
	if f5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
y:
	if ay == 0 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f6 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f7
	if f7 != 0 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ad = az
	ak = aA
	al = aB
	goto n
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gA = m.G28
	if ck == gA {
		goto bd
	}
	gB = m.G29
	if ck != gB {
		goto be
	}
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cl {
		cm = 0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cl + 1
	cm = 0
bf:
	co = 0
	d = aH
	bB = cm
bg:
	a7 = b + 100
	a8 = 0
	bC = co
	bD = a8
	f = a8
	e = a8
	g = a8
U:
	cp = bC
	cq = bD
bh:
	ae = cp
	j = cq
V:
	if bB != 0 {
		goto bi
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gE = m.G28
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gD != gE {
		goto bj
	}
	if cr <= ae {
		goto o
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(gF+ae<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cs < 1073741824 {
		cu = cs
		bG = bE
		goto W
	}
	bH = bE
X:
	ao = ae + 1
	c = bH
bk:
	if j == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	cO = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[55])))
	bK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[56])))
	gW = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bK, gW)
	a = m.M
	if aJ == 0 {
		goto bl
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cP {
		ag = aJ
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cP + 1
	ag = aJ
Y:
	cS = m.Env.PyObject_IsInstance(m, c, ag)
	a = m.M
	if cS != -1 {
		goto bm
	}
	U = ag
	V = 0
	W = d
	X = c
	Y = f
	Z = 683
	aa = g
	ab = e
b:
	F = U
	G = V
	H = 0
	ac = W
	I = X
	J = Y
	K = Z
	L = aa
	N = ab
d:
	fA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fA {
		goto Z
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fB
	if fB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Z:
	if F == 0 {
		goto A
	}
	fC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fC {
		goto A
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fD
	if fD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	if G == 0 {
		goto B
	}
	fE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fE {
		goto B
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fF
	if fF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if H == 0 {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fG {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	if fH != 0 {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	at = I
	au = J
	av = K
	aw = L
	ax = N
f:
	fI = m.G1
	Fn7562(m, fI+11555, av, fI+2283)
	a = m.M
	fL = b
	fM = y
	fN = at
	fO = au
	fP = l
	fQ = n
	fR = aw
	fS = ax
	goto bc
a:
	U = r
	V = 0
	W = s
	X = t
	Y = u
	Z = v
	aa = w
	ab = x
	goto b
be:
	a6 = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	if a6 == 0 {
		fJ = 682
		goto bb
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gC)+112))
	if cn != 0 {
		co = -1
		d = a6
		bB = cn
		goto bg
	}
	aI = 0
	r = aI
	s = a6
	t = aI
	u = aI
	v = 682
	w = aI
	x = aI
	goto a
aa:
	r = 0
	s = d
	t = c
	u = f
	v = 683
	w = g
	x = e
	goto a
ab:
	fz = 0
	F = fz
	G = fz
	H = aK
	ac = d
	I = c
	J = fv
	K = fw
	L = fx
	N = fy
	goto d
ac:
	fv = ft
	fw = fu
	fx = g
	fy = e
	goto ab
ad:
	U = 0
	V = aL
	W = d
	X = c
	Y = fr
	Z = fs
	aa = h
	ab = e
	goto b
ae:
	U = 0
	V = aL
	W = d
	X = c
	Y = fp
	Z = fq
	aa = h
	ab = i
	goto b
af:
	fp = fn
	fq = fo
	goto ae
ag:
	r = fk
	s = d
	t = c
	u = fl
	v = fm
	w = h
	x = i
	goto a
ah:
	fk = fh
	fl = fi
	fm = fj
	goto ag
ai:
	U = ap
	V = aL
	W = d
	X = c
	Y = fg
	Z = 695
	aa = h
	ab = i
	goto b
aj:
	fp = i
	fq = 702
	goto ae
C:
	fv = o
	fw = b6
	fx = h
	fy = z
	goto ab
ak:
	U = fd
	V = fe
	W = d
	X = c
	Y = o
	Z = ff
	aa = h
	ab = z
	goto b
al:
	F = D
	G = 0
	H = aK
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
g:
	F = D
	G = aY
	H = aZ
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
bn:
	r = fc
	s = d
	t = c
	u = o
	v = 736
	w = h
	x = z
	goto a
p:
	iH = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[57])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if eq == 0 {
		goto bo
	}
	iJ = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	A = iJ
bp:
	er = 730
	if A == 0 {
		b6 = er
		goto C
	}
	iL = m.G22
	if A == iL {
		goto am
	}
	iM = m.G21
	if A == iM {
		goto am
	}
	iN = m.G5
	if A != iN {
		goto bq
	}
am:
	iO = m.G22
	eu = base.B2i32(A == iO)
br:
	ev = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ev {
		goto an
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ew
	if ew != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	if eu == 0 {
		goto bs
	}
	aT = 731
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		b6 = aT
		goto C
	}
	ex = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[55])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[58])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bZ, iQ)
	a = m.M
	if aU == 0 {
		goto bt
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ey {
		p = aU
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ey + 1
	p = aU
ao:
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iU = m.G28
	if eB == iU {
		goto bu
	}
	iV = m.G29
	if eB != iV {
		goto bv
	}
bu:
	eC = *(*int32)(unsafe.Add(a, uint32(p)))
	if eC <= 1073741823 {
		goto bw
	}
	bi = 0
	k = p
	aV = 0
D:
	T = bi
	q = 0
E:
	if aV != 0 {
		goto bx
	}
	iY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iZ = m.G28
	eH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iY != iZ {
		goto by
	}
	if eH <= T {
		goto q
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(i0+T<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eI < 1073741824 {
		eK = eI
		b3 = b1
		goto ap
	}
	b4 = b1
aq:
	E = b4
	bk = T + 1
bz:
	if q == 0 {
		goto F
	}
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto F
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	i4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+87)))
	if i5&16 == 0 {
		goto ar
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eX == 0 {
		goto ar
	}
	i7 = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	ai = i7
bA:
	if ai != 0 {
		goto bB
	}
	aW = 0
	aX = E
as:
	e0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e0 {
		aY = aW
		aZ = k
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e1
	if e1 != 0 {
		aY = aW
		aZ = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aY = aW
	aZ = k
	goto g
at:
	z = i
	o = i
	goto p
au:
	fn = eo
	fo = 709
	goto af
av:
	r = 0
	s = d
	t = c
	u = f
	v = 737
	w = g
	x = e
	goto a
bC:
	r = ef
	s = d
	t = c
	u = f
	v = 740
	w = g
	x = e
	goto a
o:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto aw
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	a9 = Fn7694(m, n, y)
	a = m.M
	if a9 != 0 {
		goto bD
	}
	at = j
	au = f
	av = 742
	aw = g
	ax = e
	goto f
bi:
	cv = m.T0[bB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cv != 0 {
		ao = ae
		c = cv
		goto bk
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto o
	}
	gG = m.G18
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = Fn7585(m, cw, gH)
	a = m.M
	if gI != 0 {
		goto bE
	}
	r = 0
	s = d
	t = j
	u = f
	v = 682
	w = g
	x = e
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
	bH = bG
	goto X
bj:
	if cr <= ae {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+16+ae<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ct {
		bH = bF
		goto X
	}
	cu = ct
	bG = bF
	goto W
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bD:
	cz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cz {
		goto ax
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA
	if cA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ax:
	B = m.Env.PyDict_Copy(m, n)
	a = m.M
	if B == 0 {
		at = j
		au = f
		av = 743
		aw = g
		ax = e
		goto f
	}
	gJ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[59])))
	gK = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if cC == 0 {
		goto bF
	}
	bI = 743
	bJ = 0
	gL = m.G1
	gM = m.Env.Py_EnterRecursiveCall(m, gL+12537)
	a = m.M
	if gM != 0 {
		r = bJ
		s = B
		t = j
		u = f
		v = bI
		w = g
		x = e
		goto a
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, bA, cB, B)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		O = cD
		goto ay
	}
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN != 0 {
		r = bJ
		s = B
		t = j
		u = f
		v = bI
		w = g
		x = e
		goto a
	}
	gO = m.G1
	gP = m.G16
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetString(m, gQ, gO+50997)
	a = m.M
	r = bJ
	s = B
	t = j
	u = f
	v = bI
	w = g
	x = e
	goto a
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto az
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	gR = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[60])))
	gS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cI == 0 {
		goto bG
	}
	gT = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, O, cH, l)
	a = m.M
	cJ = gT
bH:
	if -1 < cJ {
		goto bI
	}
	cK = m.G1
	Fn7562(m, cK+11555, 744, cK+2283)
	a = m.M
	ay = O
	az = b
	aA = 0
	aB = y
	aC = j
	aD = f
	a0 = l
	aE = n
	aF = g
	aG = e
	goto S
bF:
	cE = m.Env.PyObject_Call(m, bA, cB, B)
	a = m.M
	if cE != 0 {
		O = cE
		goto ay
	}
	r = 0
	s = B
	t = j
	u = f
	v = 743
	w = g
	x = e
	goto a
bG:
	gU = m.Env.PyObject_SetAttr(m, O, cH, l)
	a = m.M
	cJ = gU
	goto bH
bI:
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cL + 1
bJ:
	ay = O
	az = b
	aA = O
	aB = y
	aC = j
	aD = f
	a0 = l
	aE = n
	aF = g
	aG = e
	goto S
bl:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bK
	}
	gX = m.G13
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cQ, gY)
	a = m.M
	if gZ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	cR = Fn7565(m, bK)
	a = m.M
	if cR == 0 {
		goto aa
	}
	ag = cR
	goto Y
bm:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto aA
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU
	if cU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aA:
	if cS == 0 {
		goto bL
	}
	g0 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[60])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cW == 0 {
		goto bM
	}
	g2 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	ah = g2
bN:
	cX = 684
	aK = 0
	if ah == aK {
		ft = f
		fu = cX
		goto ac
	}
	g4 = m.Env.PyList_Extend(m, l, ah)
	a = m.M
	if g4 != -1 {
		goto bO
	}
	F = ah
	G = 0
	H = aK
	ac = d
	I = c
	J = f
	K = cX
	L = g
	N = e
	goto d
bL:
	dW = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[55])))
	bV = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[61])))
	io = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, in, bV, io)
	a = m.M
	if aR == 0 {
		goto bP
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dX {
		R = aR
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dX + 1
	R = aR
aB:
	is = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[62])))
	it = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if d1 == 0 {
		goto bQ
	}
	iu = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, R, d0)
	a = m.M
	S = iu
bR:
	bW = 737
	if S != 0 {
		goto bS
	}
	U = 0
	V = R
	W = d
	X = c
	Y = f
	Z = bW
	aa = g
	ab = e
	goto b
bM:
	g3 = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	ah = g3
	goto bN
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cY {
		goto aC
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cZ
	if cZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	g5 = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < c0 {
		goto bT
	}
	g6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g6))) = c0 + 1
bT:
	if f == 0 {
		goto G
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	g7 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[63])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if c4 == 0 {
		goto bU
	}
	g9 = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	h = g9
bV:
	hb = m.G5
	if h != 0 {
		goto bW
	}
	ft = hb
	fu = 687
	goto ac
bU:
	ha = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	h = ha
	goto bV
bW:
	if g == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	c7 = m.G5
	if h == c7 {
		z = e
		o = c7
		goto p
	}
	aL = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[63])))
	c8 = m.Env.PyDict_Contains(m, n, hd)
	a = m.M
	he = m.G5
	if !(aL <= c8) {
		fr = he
		fs = 688
		goto ad
	}
	hf = m.G5
	if c8 != 1 {
		z = e
		o = hf
		goto p
	}
	hg = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[63])))
	hh = m.Env.PyDict_GetItemRef(m, n, ba, b+96)
	a = m.M
	if hh != 0 {
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+87)))
	if hj&4 == 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	aM = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	if aM == 0 {
		goto h
	}
	hk = m.G39
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.Env.PyErr_SetObject(m, hl, aM)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c9 {
		goto h
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = da
	if da != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ho = m.G5
	if i != 0 {
		goto bY
	}
	fr = ho
	fs = 690
	goto ad
bX:
	hm = m.G39
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetObject(m, hn, ba)
	a = m.M
	goto h
bY:
	if e == 0 {
		goto I
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto I
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+87)))
	if hp&32 == 0 {
		goto bZ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+87)))
	if hq&32 == 0 {
		goto b0
	}
	hr = m.G5
	if i != hr {
		goto b1
	}
	hs = m.G1
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+61584)
	a = m.M
	de = m.G5
	U = 0
	V = aL
	W = d
	X = c
	Y = de
	Z = 694
	aa = h
	ab = de
	goto b
c:
	z = i
	o = af
	goto p
J:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	af = bU
	goto c
bZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	h3 = m.G5
	if h2 == 0 {
		af = h3
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+87)))
	h6 = m.G5
	if h5&32 == 0 {
		af = h6
		goto c
	}
	dE = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[55])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[64])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bQ, h8)
	a = m.M
	if aP == 0 {
		goto b2
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dF {
		Q = aP
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF + 1
	Q = aP
aD:
	ie = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ig = m.G27
	if ie == ig {
		goto b3
	}
	aQ = Q
	dM = -2147483646
	ar = 0
	dN = a7
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	ih = m.G60
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ii
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ik
	dO = 0
	bc = Fn7547(m, aQ, dN, dM, dO)
	a = m.M
	if ar == dO {
		goto K
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dP {
		goto K
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dQ
	if dQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	dR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dR {
		goto aE
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dS
	if dS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aE:
	il = m.G5
	if bc != 0 {
		goto b5
	}
	fh = 0
	fi = il
	fj = 709
	goto ah
b0:
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+64))
	hN = m.G5
	if hM == 0 {
		af = hN
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dk + 1
b6:
	hO = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < dl {
		goto aF
	}
	hP = m.G5
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = dm
	if dm != 0 {
		goto aF
	}
	hQ = m.G5
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
aF:
	dn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[55])))
	bN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[64])))
	hS = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bN, hS)
	a = m.M
	if aN == 0 {
		goto b7
	}
	do = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < do {
		P = aN
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = do + 1
	P = aN
aG:
	hW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hX = m.G27
	if hW == hX {
		goto b8
	}
	aO = P
	dv = -2147483646
	aq = 0
	dw = a7
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	hY = m.G60
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hZ
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h1
	dx = 0
	bb = Fn7547(m, aO, dw, dv, dx)
	a = m.M
	if aq == dx {
		goto L
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	dA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dA {
		goto aH
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dB
	if dB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aH:
	if bb != 0 {
		goto ca
	}
	fk = 0
	fl = i
	fm = 702
	goto ag
b1:
	hv = m.G9
	if bL != hv {
		goto cb
	}
	hw = m.G5
	df = m.Env.PyDict_Copy(m, i)
	a = m.M
	if df != 0 {
		ap = df
		goto aI
	}
	fn = hw
	fo = 694
	goto af
aI:
	hz = m.Env.PyDict_Update(m, ap, h)
	a = m.M
	if -1 < hz {
		goto cc
	}
	hA = m.G4
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.G5
	hD = m.Env.PyErr_ExceptionMatches(m, hB)
	a = m.M
	if hD == 0 {
		fg = hC
		goto ai
	}
	hE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hF
	hG = m.G1
	hH = m.G10
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, hG+54983, b)
	a = m.M
	hK = m.G5
	fg = hK
	goto ai
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	hx = m.G9
	dg = Fn7547(m, hx, a7, -2147483647, bM)
	a = m.M
	hy = m.G5
	if dg != 0 {
		ap = dg
		goto aI
	}
	fh = bM
	fi = hy
	fj = 693
	goto ah
cc:
	hL = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < dh {
		af = ap
		goto c
	}
	di = m.G5
	dj = dh + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	if dj == 0 {
		bT = di
		bU = ap
		goto J
	}
	af = ap
	goto c
b7:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto cd
	}
	hT = m.G13
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dp, hU)
	a = m.M
	if hV == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	dq = Fn7565(m, bN)
	a = m.M
	if dq == 0 {
		goto aj
	}
	P = dq
	goto aG
b8:
	bO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dr {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dr + 1
ce:
	ds = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ds {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ds + 1
cf:
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		goto aJ
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	aO = bO
	dv = 3
	aq = bP
	dw = b + 96
	goto b9
ca:
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dD
	if dD != 0 {
		goto at
	}
	bT = bb
	bU = i
	goto J
b2:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto cg
	}
	h9 = m.G13
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.G5
	ic = m.Env.PyErr_GivenExceptionMatches(m, dG, ia)
	a = m.M
	if ic == 0 {
		eo = ib
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	id = m.G5
	dH = Fn7565(m, bQ)
	a = m.M
	if dH == 0 {
		eo = id
		goto au
	}
	Q = dH
	goto aD
b3:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dI {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dI + 1
ch:
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dJ + 1
ci:
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dK {
		goto aK
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dL
	if dL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	aQ = bR
	dM = 3
	ar = bS
	dN = b + 96
	goto b4
b5:
	dT = *(*int32)(unsafe.Add(a, uint32(bc)))
	im = m.G5
	if 1073741823 < dT {
		af = im
		goto c
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dU
	dV = m.G5
	if dU != 0 {
		af = dV
		goto c
	}
	bT = bc
	bU = dV
	goto J
bP:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto cj
	}
	ip = m.G13
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, dY, iq)
	a = m.M
	if ir == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	dZ = Fn7565(m, bV)
	a = m.M
	if dZ == 0 {
		goto av
	}
	R = dZ
	goto aB
bQ:
	iv = m.Env.PyObject_GetAttr(m, R, d0)
	a = m.M
	S = iv
	goto bR
bS:
	d2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d2 {
		goto aL
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d3
	if d3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	iw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ix = m.G27
	if iw == ix {
		goto ck
	}
	aS = S
	as = 0
	d8 = -2147483647
	d9 = a7
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	ea = 0
	C = Fn7547(m, aS, d9, d8, ea)
	a = m.M
	if as == ea {
		goto M
	}
	eb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eb {
		goto M
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ec
	if ec != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
M:
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		goto aM
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ee
	if ee != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aM:
	ef = 0
	if C != 0 {
		goto cm
	}
	r = ef
	s = d
	t = c
	u = f
	v = bW
	w = g
	x = e
	goto a
ck:
	bX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < d4 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = d4 + 1
cn:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d5 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d5 + 1
co:
	d6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aN:
	aS = bX
	as = bY
	d8 = 2
	d9 = b + 96
	goto cl
cm:
	iy = m.G22
	if C == iy {
		goto aO
	}
	iz = m.G21
	if C == iz {
		goto aO
	}
	iA = m.G5
	if C != iA {
		goto cp
	}
aO:
	iB = m.G22
	ei = base.B2i32(C == iB)
cq:
	ej = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	if ei == 0 {
		goto cr
	}
	el = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[66])))
	iE = m.Env.PyDict_SetItem(m, n, iD, c)
	a = m.M
	if el <= iE {
		ae = ao
		j = c
		goto V
	}
	r = el
	s = d
	t = c
	u = f
	v = 738
	w = g
	x = e
	goto a
cp:
	eg = 0
	eh = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if eg <= eh {
		ei = eh
		goto cq
	}
	U = C
	V = eg
	W = d
	X = c
	Y = f
	Z = bW
	aa = g
	ab = e
	goto b
cr:
	em = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if em <= bd {
		goto aQ
	}
	if bd <= em>>1 {
		goto aQ
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bd + 1
	iF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(iF+bd<<2))) = c
	cp = ao
	cq = c
	goto bh
aQ:
	iG = m.Env.PyList_Append(m, l, c)
	a = m.M
	if iG != -1 {
		ae = ao
		j = c
		goto V
	}
	goto bC
bo:
	iK = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	A = iK
	goto bp
bq:
	es = 0
	et = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if et < es {
		fd = A
		fe = es
		ff = er
		goto ak
	}
	eu = et
	goto br
i:
	fb = m.G5
	if o == fb {
		bC = ao
		bD = c
		f = fb
		e = z
		g = h
		goto U
	}
	fc = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[63])))
	jg = m.Env.PyDict_SetItem(m, n, jf, o)
	a = m.M
	if fc <= jg {
		bC = ao
		bD = c
		f = o
		e = z
		g = h
		goto U
	}
	goto bn
aR:
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	goto i
bs:
	ja = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[67])))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if e3 == 0 {
		goto ct
	}
	jc = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	aj = jc
cu:
	e4 = 733
	if aj == 0 {
		b6 = e4
		goto C
	}
	bl = Fn7694(m, n, aj)
	a = m.M
	if bl != 0 {
		goto cv
	}
	e5 = 0
	F = e5
	G = e5
	H = aj
	ac = d
	I = c
	J = o
	K = e4
	L = h
	N = z
	goto d
bt:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto cw
	}
	iR = m.G13
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, ez, iS)
	a = m.M
	if iT == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	eA = Fn7565(m, bZ)
	a = m.M
	if eA == 0 {
		goto al
	}
	p = eA
	goto ao
aS:
	if 1073741823 < b0 {
		bi = bf
		k = bg
		aV = bh
		goto D
	}
	eG = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eG
	if eG != 0 {
		bi = bf
		k = bg
		aV = bh
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bi = bf
	k = bg
	aV = bh
	goto D
bv:
	be = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if be != 0 {
		goto cx
	}
	F = D
	G = p
	H = aK
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
bw:
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eD
	eE = 0
	b0 = eD
	bf = eE
	bg = p
	bh = eE
	goto aS
cx:
	iW = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(iW)+112))
	if eF == 0 {
		aY = p
		aZ = be
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(p)))
	b0 = iX
	bf = -1
	bg = be
	bh = eF
	goto aS
cy:
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eR {
		goto aT
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	if eS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aT:
	eT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eT {
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU
	if eU == 0 {
		fa = bj
		goto aR
	}
	goto i
cz:
	b5 = 0
	if q == b5 {
		aY = b5
		aZ = k
		goto g
	}
	aW = b5
	aX = q
	goto as
q:
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto aU
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	if q == 0 {
		goto N
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eP {
		goto N
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eQ
	if eQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bj = Fn7694(m, n, D)
	a = m.M
	if bj != 0 {
		goto cy
	}
	fd = D
	fe = 0
	ff = aT
	goto ak
bx:
	eL = m.T0[aV].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if eL != 0 {
		E = eL
		bk = T
		goto bz
	}
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto q
	}
	i1 = m.G18
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = Fn7585(m, eM, i2)
	a = m.M
	if i3 == 0 {
		goto cz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ap:
	*(*int32)(unsafe.Add(a, uint32(b3))) = eK + 1
	b4 = b3
	goto aq
by:
	if eH <= T {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k+16+T<<2)))
	eJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eJ {
		b4 = b2
		goto aq
	}
	eK = eJ
	b3 = b2
	goto ap
ar:
	i8 = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	ai = i8
	goto bA
bB:
	i9 = m.Env.PyDict_SetItem(m, D, E, ai)
	a = m.M
	if i9 != 0 {
		aW = ai
		aX = E
		goto as
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eY {
		T = bk
		q = E
		goto E
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eZ
	if eZ != 0 {
		T = bk
		q = E
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = bk
	q = E
	goto E
ct:
	jd = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	aj = jd
	goto cu
cv:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto aV
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	e8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e8 {
		goto i
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e9
	if e9 != 0 {
		goto i
	}
	fa = bl
	goto aR
}
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, gc, b, cj, bD, bE, ck, bF, cl, bG, cm, gd, ge, cn, gf, bi int32
	var co, bj, gg, bH, gh, bk, cp, bI, bJ, cq, bK, cr, gi, bl, cs, an int32
	var gj, ct, cu, gk, gl, gm, N, gn, cv, gp, c, gq, cw, gr, gs, cx int32
	var cy, gt, cz, gu, cA, gv, gw, u, gx, gy, gz, gA, cB, cC, ao, cD int32
	var cE, cF, bm, gB, gC, v, gD, cG, bL, gE, cH, gF, gG, j, cI, bM int32
	var O, bN, gH, cJ, cK, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var bn, ap, gT, bO, bo, cL, A, cM, gU, gV, gW, cN, P, aq, cO, cP int32
	var gX, gY, bP, bQ, cQ, cR, cS, cT, cU, cV, bp, Q, cW, gZ, C, cX int32
	var ar, cY, cZ, c0, c1, c2, c3, bR, c4, c5, c6, R, bS, c7, c8, c9 int32
	var g0, g1, e, da, db, dc, g2, g3, bT, f, dd, de, df, g4, bU, g5 int32
	var as, dg, dh, g6, g7, g8, di, w, dj, g9, bV, ha, at, dk, dl, hb int32
	var hc, hd, dm, D, dn, do, he, hf, dp, au, dq, dr, ds, hg, hh, bW int32
	var bX, dt, du, dv, dw, S, dx, dy, av, d, dz, dA, dB, dC, dD, dE int32
	var dF, dG, hi, dH, hj, hk, bq, g, dI, dJ, dK, dL, dM, dN, hl, hm int32
	var hn, ho, n, dO, hp, dP, dQ, hq, hr, hs, dR, ht, dS, hu, aw, dT int32
	var dU, hv, hw, dV, bY, hx, hy, k, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, hz, hA, hB, hC, i, bZ, d5, d6, hD, hE, d7, b0, hF, d8, d9 int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, ea, eb, hO, x, ec, ed, ee, hP int32
	var ef, eg, eh, ei, ej, hQ, b1, hR, ax, ek, el, hS, hT, hU, em, y int32
	var en, hV, b2, hW, ay, eo, ep, hX, hY, hZ, eq, E, er, es, h0, h1 int32
	var et, az, eu, ev, h2, h3, b3, b4, ew, ex, ey, ez, T, eA, eB, aA int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, U, V, h4, eN, h5 int32
	var eO, eP, h, o, eQ, h6, h7, eR, br, eS, eT, h8, eU, eV, eW, b5 int32
	var h9, ia, l, eX, eY, ib, ic, eZ, id, e0, ie, ig, z, ih, ii, ij int32
	var ik, il, e1, e2, im, e3, e4, e5, in, e6, io, e7, ip, iq, F, ir int32
	var e8, is, it, iu, iv, e9, fa, fb, iw, ix, bs, fc, fd, iy, fe, ff int32
	var iz, fg, iA, fh, iB, iC, iD, iE, fi, iF, fj, iG, iH, fk, fl, fm int32
	var fn, fo, fp, W, X, Y, Z, aa, ab, ac, ad, fq, bt, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, b6, b7, b8, fA, p, q, r, s, t, fB int32
	var G, fC, b9, ca, cb, cc, cd, ce, aB, cf, cg, ch, fD, fE, ae, af int32
	var ag, ah, ai, aj, ak, al, am, fF, fG, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, fH, fI, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, fJ, fK, a6, a7, a8, bu, a9 int32
	var ba, fL, ci, bb, bc, bd, be, bf, bg, fM, fN, H, I, J, K, L int32
	var fO, fP, fQ, fR, fS, fT, fU, fV, B, bv, fW, fX, bw, fY, fZ, bx int32
	var f0, f1, f2, by, iI, iJ, iK, bz, f3, f4, bA, f5, f6, bB, f7, f8 int32
	var f9, bh int32
	var iL, iM, iN, iO, ga, gb int64
	var iP, iQ float64
	_, _, _ = gj, gm, iK
	bC = 0
	gc = m.G0
	b = gc - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cj = m.G1
	iL = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iM
	if l3 == bC {
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD < 0 {
		goto p
	}
	if bD == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 59286
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 27185
	gj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	ct = an + 6388
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	if l2 < 2 {
		goto aR
	}
	cu = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	gk = m.G10
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, an+122245, b)
	a = m.M
f:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bA == 0 {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f5 {
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = f6
	if f6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f7 {
		goto r
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = f8
	if f8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
r:
	f9 = m.G1
	Fn8000(m, f9+59246, 403, f9+3548)
	a = m.M
	bh = 0
g:
	m.G0 = b + 112
	return bh
p:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bz == 0 {
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		goto f
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 59286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 27185
	iI = m.G10
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, by+122245, b+32)
	a = m.M
	goto p
d:
	gn = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[71])))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gq)+76))
	if cw == 0 {
		goto aT
	}
	gr = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, c, cv, N)
	a = m.M
	cx = gr
aU:
	cy = 0
	if cy <= cx {
		goto aV
	}
	G = 416
b:
	fC = m.G1
	Fn8000(m, fC+59246, G, fC+3548)
	a = m.M
	B = cy
h:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bv == 0 {
		goto s
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fW {
		goto s
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fX
	if fX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bw == 0 {
		goto t
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fY {
		goto t
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fZ
	if fZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bx == 0 {
		bh = B
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f0 {
		bh = B
		goto g
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f1
	if f1 != 0 {
		bh = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	bh = B
	goto g
I:
	switch l2 + -2 {
	case 0:
		bI = bC
		goto N
	case 1:
		goto aW
	default:
		goto aO
	}
J:
	gd = m.G1
	ge = Fn8137(m, l3, l1+l2<<2, b+64, b+88, l2, bD, gd+59286)
	a = m.M
	if ge < 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cn != 0 {
		bj = cn
		goto aX
	}
	gf = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[70])))
	co = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < co {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = co + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = bi
aX:
	if 1 < uint32(l2) {
		N = bj
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if gg == 0 {
		f2 = l2
		goto M
	}
	bH = l2 + 1
	if bH == 2 {
		N = bj
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b+88+bH<<2)))
	if gh == 0 {
		f2 = bH
		goto M
	}
	N = bj
	goto d
K:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cm + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	goto J
L:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cl + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	goto K
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ck + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	goto L
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cq + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cr + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	if bI != 0 {
		N = bI
		goto d
	}
	gi = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[70])))
	cs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cs {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cs + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	N = bl
	goto d
aW:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cp + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bI = bk
	goto N
aP:
	ct = an + 6849
	goto aQ
aR:
	cu = 2
	goto aS
aT:
	gs = m.Env.PyObject_SetAttr(m, c, cv, N)
	a = m.M
	cx = gs
	goto aU
i:
	if J == 0 {
		goto u
	}
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto u
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fQ {
		goto v
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fR
	if fR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fS {
		goto w
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fT
	if fT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	if L == 0 {
		B = H
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fU {
		B = H
		goto h
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fV
	if fV != 0 {
		B = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = H
	goto h
x:
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fM {
		H = bc
		I = bd
		J = be
		K = bf
		L = bg
		goto i
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fN
	if fN != 0 {
		H = bc
		I = bd
		J = be
		K = bf
		L = bg
		goto i
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	H = bc
	I = bd
	J = be
	K = bf
	L = bg
	goto i
j:
	fL = m.G1
	Fn8000(m, fL+59246, bu, fL+3548)
	a = m.M
	ci = 0
	if a6 == ci {
		H = ci
		I = a7
		J = a8
		K = a9
		L = ba
		goto i
	}
	bb = a6
	bc = ci
	bd = a7
	be = a8
	bf = a9
	bg = ba
	goto x
y:
	fJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fJ {
		a6 = aZ
		a7 = a0
		a8 = a1
		bu = a2
		a9 = a3
		ba = a4
		goto j
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fK
	if fK != 0 {
		a6 = aZ
		a7 = a0
		a8 = a1
		bu = a2
		a9 = a3
		ba = a4
		goto j
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	a6 = aZ
	a7 = a0
	a8 = a1
	bu = a2
	a9 = a3
	ba = a4
	goto j
k:
	if aY == 0 {
		a6 = aS
		a7 = aT
		a8 = aU
		bu = aV
		a9 = aW
		ba = aX
		goto j
	}
	aZ = aS
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	goto y
z:
	fH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fH {
		aS = aK
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aQ
		aY = aR
		goto k
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fI
	if fI != 0 {
		aS = aK
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aQ
		aY = aR
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aS = aK
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aQ
	aY = aR
	goto k
l:
	if aH == 0 {
		aS = aC
		aT = aD
		aU = aE
		aV = aF
		aW = aG
		aX = aI
		aY = aJ
		goto k
	}
	aK = aC
	aL = aD
	aM = aE
	aN = aF
	aO = aG
	aP = aH
	aQ = aI
	aR = aJ
	goto z
m:
	fF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fF {
		aC = ae
		aD = af
		aE = ag
		aF = ah
		aG = ai
		aH = aj
		aI = al
		aJ = am
		goto l
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fG
	if fG != 0 {
		aC = ae
		aD = af
		aE = ag
		aF = ah
		aG = ai
		aH = aj
		aI = al
		aJ = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aC = ae
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	aI = al
	aJ = am
	goto l
O:
	if aB == 0 {
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fD {
		goto A
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fE
	if fE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if cf == 0 {
		aC = b9
		aD = ca
		aE = cb
		aF = cc
		aG = cd
		aH = ce
		aI = cg
		aJ = ch
		goto l
	}
	ae = b9
	af = ca
	ag = cb
	ah = cc
	ai = cd
	aj = ce
	ak = cf
	al = cg
	am = ch
	goto m
aV:
	gt = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[72])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cA == 0 {
		goto a6
	}
	gv = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	u = gv
a7:
	if u != 0 {
		goto a8
	}
	G = 417
	goto b
a6:
	gw = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	u = gw
	goto a7
a8:
	gx = m.G22
	if u == gx {
		goto P
	}
	gy = m.G21
	if u == gy {
		goto P
	}
	gz = m.G5
	if u != gz {
		goto a9
	}
P:
	gA = m.G22
	cD = base.B2i32(u == gA)
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if cD == 0 {
		goto bb
	}
	bm = 418
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[78])))
	v = Fn7987(m, gC)
	a = m.M
	if v == 0 {
		G = bm
		goto b
	}
	gD = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[79])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cH == 0 {
		goto bc
	}
	gF = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, bL, cG)
	a = m.M
	j = gF
bd:
	cI = 420
	bM = 0
	if j != 0 {
		goto be
	}
	O = 0
	ae = bM
	af = O
	ag = O
	ah = cI
	ai = O
	aj = O
	ak = v
	al = O
	am = O
	goto m
a:
	fB = m.G1
	Fn8000(m, fB+59246, q, fB+3548)
	a = m.M
	bb = p
	bc = 0
	bd = r
	be = f
	bf = s
	bg = t
	goto x
B:
	fA = 0
	p = e
	q = b7
	r = b8
	s = fA
	t = fA
	goto a
R:
	b7 = 427
	b8 = bT
	goto B
S:
	b6 = 0
	aZ = e
	a0 = b6
	a1 = f
	a2 = 427
	a3 = b6
	a4 = b6
	a5 = w
	goto y
C:
	p = k
	q = 434
	r = d
	s = g
	t = 0
	goto a
T:
	aZ = k
	a0 = d
	a1 = f
	a2 = 434
	a3 = g
	a4 = 0
	a5 = y
	goto y
U:
	fy = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
V:
	b9 = fq
	ca = fr
	cb = fs
	cc = ft
	cd = fu
	ce = 0
	aB = fw
	cf = 0
	cg = fv
	ch = fx
	goto O
c:
	fq = W
	bt = X
	fr = Y
	fs = Z
	ft = aa
	fu = ab
	fv = ac
	fw = ad
	fx = 0
	goto U
a9:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cB <= cC {
		cD = cC
		goto ba
	}
	ao = 0
	W = cB
	X = u
	Y = ao
	Z = ao
	aa = 417
	ab = ao
	ac = ao
	ad = ao
	goto c
bb:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gp
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, g1, b+64, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto W
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if e != 0 {
		goto bg
	}
	G = 424
	goto b
bc:
	gG = m.Env.PyObject_GetAttr(m, bL, cG)
	a = m.M
	j = gG
	goto bd
be:
	bN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gH = m.G26
	if bN != gH {
		goto bh
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if cJ <= 1073741823 {
		goto bi
	}
	A = j
D:
	cM = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	gW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	P = Fn8172(m, b+64, 3, gW+141, cN<<25>>31+int32(uint32(cN)>>2)&7)
	a = m.M
	if P != 0 {
		goto bj
	}
	aq = 0
	ae = bM
	af = aq
	ag = aq
	ah = 419
	ai = aq
	aj = aq
	ak = v
	al = aq
	am = A
	goto m
X:
	if 1073741823 < bO {
		A = bo
		goto D
	}
	cL = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		A = bo
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = bo
	goto D
bh:
	gI = m.G24
	if bN != gI {
		goto bk
	}
	gJ = m.G24
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
	gL = m.T0[gK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bn = gL
Y:
	if bn != 0 {
		goto bl
	}
	ap = 0
	ae = bM
	af = ap
	ag = ap
	ah = cI
	ai = ap
	aj = j
	ak = v
	al = ap
	am = ap
	goto m
bi:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	bO = cK
	bo = j
	goto X
bk:
	gM = m.G25
	if bN == gM {
		gN = m.G25
		gO = *(*int32)(unsafe.Add(a, uint32(gN)+44))
		gP = m.T0[gO].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		bn = gP
		goto Y
	}
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[82])))
	gS = m.Env.PyObject_Format(m, j, gR)
	a = m.M
	bn = gS
	goto Y
bl:
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	bO = gT
	bo = bn
	goto X
bj:
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto Z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	gX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gY = m.G27
	if gX == gY {
		goto bm
	}
	cU = b + 104
	cV = -2147483647
	bp = 0
	Q = v
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	cW = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gZ
	C = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[84])))
	if C == 0 {
		c4 = P
		c5 = bp
		c6 = Q
		goto bo
	}
	cX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cX + 1
bp:
	ar = m.Env.PyObject_Vectorcall(m, Q, cU, cV, C)
	a = m.M
	Fn7968(m, bp)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	if ar != 0 {
		goto bq
	}
	bR = 0
	c4 = bR
	c5 = bR
	c6 = bR
bo:
	R = 0
	b9 = R
	ca = R
	cb = R
	cc = 418
	cd = R
	ce = c4
	aB = c5
	cf = c6
	cg = R
	ch = R
	goto O
bm:
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cQ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cQ + 1
br:
	cR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cR + 1
bs:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	cU = b + 100
	cV = 2
	bp = bQ
	Q = bP
	goto bn
bq:
	bS = 0
	Fn8035(m, ar, bS, bS, bS)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c7 {
		G = bm
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c8
	if c8 != 0 {
		G = bm
		goto b
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	G = bm
	goto b
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bT = 0
	f = m.Env.PyObject_VectorcallMethod(m, g3, b+64, int32(-2147483646), bT)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	if f == 0 {
		b7 = 425
		b8 = bT
		goto B
	}
	df = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[75])))
	bU = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[76])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bU, g5)
	a = m.M
	if as == 0 {
		goto bu
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		w = as
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
	w = as
af:
	dj = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[75])))
	bV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[77])))
	ha = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bV, ha)
	a = m.M
	if at == 0 {
		goto bv
	}
	dk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dk {
		D = at
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dk + 1
	D = at
ag:
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dn + 1
bw:
	do = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dp = 0
	au = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if au != 0 {
		goto bx
	}
	ds = 0
	aK = e
	aL = ds
	aM = f
	aN = 427
	aO = ds
	aP = D
	aQ = dp
	aR = w
	goto z
bu:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto by
	}
	g6 = m.G13
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, dh, g7)
	a = m.M
	if g8 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	di = Fn8003(m, bU)
	a = m.M
	if di == 0 {
		goto R
	}
	w = di
	goto af
bv:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bz
	}
	hb = m.G13
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, dl, hc)
	a = m.M
	if hd == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dm = Fn8003(m, bV)
	a = m.M
	if dm == 0 {
		goto S
	}
	D = dm
	goto ag
bx:
	hg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hh = m.G27
	if hg == hh {
		goto bA
	}
	S = 0
	dx = b + 68
	dy = -2147483646
	av = w
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	d = Fn7993(m, av, dx, dy)
	a = m.M
	if S == 0 {
		goto E
	}
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto E
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	dD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ak:
	if d != 0 {
		goto bC
	}
	b7 = 427
	b8 = 0
	goto B
bA:
	bW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dt {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dt + 1
bD:
	du = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < du {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = du + 1
bE:
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	S = bX
	dx = b + 64
	dy = 3
	av = bW
	goto bB
bC:
	hi = m.G5
	if d != hi {
		goto bF
	}
	h = e
	o = 0
F:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eR = 0
	br = m.Env.PyObject_VectorcallMethod(m, h7, b+64, int32(-2147483646), eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto am
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	h8 = m.G5
	if br != 0 {
		goto bH
	}
	p = h
	q = 437
	r = h8
	s = o
	t = eR
	goto a
bF:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bq = 0
	g = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483646), bq)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto an
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if g == 0 {
		p = e
		q = 429
		r = d
		s = 0
		t = bq
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+52))
	dM = *(*int32)(unsafe.Add(a, uint32(dK)+56))
	if dM == 0 {
		goto ao
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if dN == 0 {
		goto ao
	}
	hl = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	n = hl
ap:
	dO = 430
	if n == 0 {
		p = e
		q = dO
		r = d
		s = g
		t = bq
		goto a
	}
	hp = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[89])))
	if n != dP {
		goto bJ
	}
	aw = 1
n:
	dT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	if aw == 0 {
		U = e
		V = d
		goto G
	}
	hv = m.G5
	if g == hv {
		U = e
		V = d
		goto G
	}
	hw = m.Env.PyObject_Size(m, e)
	a = m.M
	switch hw + 1 {
	case 0:
		p = e
		q = dO
		r = d
		s = g
		t = bq
		goto a
	default:
		U = e
		V = d
	case 2:
		goto bK
	}
G:
	h4 = m.G5
	eN = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < eN {
		goto bL
	}
	h5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h5))) = eN + 1
bL:
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eO {
		h = U
		o = g
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eP
	if eP != 0 {
		h = U
		o = g
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	h = U
	o = g
	goto F
ao:
	if dL == 0 {
		goto bM
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	if hm != 0 {
		hn = Fn8004(m, f, d)
		a = m.M
		n = hn
		goto ap
	}
bM:
	ho = Fn8005(m, f, d)
	a = m.M
	n = ho
	goto ap
bJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hq = m.G24
	if dQ != hq {
		goto bN
	}
	hr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hr&-6 != 8 {
		aw = 0
		goto n
	}
	hu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aw = base.B2i32(hu == 1)
	goto n
bN:
	hs = m.G25
	if dQ == hs {
		iP = *(*float64)(unsafe.Add(a, uint32(n)+8))
		aw = base.F64_eq(iP, float64(1))
		goto n
	}
	dR = 0
	ht = m.Env.PyObject_RichCompare(m, n, dP, int32(2))
	a = m.M
	dS = Fn8153(m, ht)
	a = m.M
	if dR <= dS {
		aw = dS
		goto n
	}
	W = e
	X = n
	Y = d
	Z = f
	aa = 430
	ab = g
	ac = dR
	ad = 0
	goto c
bK:
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dV + 1
bO:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	k = m.Env.PyObject_VectorcallMethod(m, hy, b+64, int32(-2147483647), bY)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	if k == 0 {
		p = e
		q = 432
		r = d
		s = g
		t = bY
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d0 + 1
bP:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+52))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	if d3 == 0 {
		goto at
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if d4 == 0 {
		goto at
	}
	hz = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	i = hz
au:
	bZ = 433
	d5 = 0
	if i != 0 {
		goto bQ
	}
	W = k
	X = d
	Y = d
	Z = f
	aa = bZ
	ab = g
	ac = d5
	ad = 0
	goto c
at:
	if d2 == 0 {
		goto bR
	}
	hA = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if hA != 0 {
		hB = Fn8004(m, f, d)
		a = m.M
		i = hB
		goto au
	}
bR:
	hC = Fn8005(m, f, d)
	a = m.M
	i = hC
	goto au
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G24
	hE = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[89])))
	if d6 != hD {
		goto bS
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b0&1 == 0 {
		goto bT
	}
	hF = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = hF
e:
	if x != 0 {
		goto bU
	}
	fq = k
	bt = d
	fr = d
	fs = f
	ft = bZ
	fu = g
	fv = d5
	fw = 0
	fx = i
	goto U
bV:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d8 != 0 {
		goto bW
	}
	eb = ea
bX:
	hO = m.Env.PyLong_FromLong(m, eb+-1)
	a = m.M
	x = hO
	goto e
bS:
	hL = m.G25
	if d6 != hL {
		goto bY
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(i)+8))
	hM = m.Env.PyFloat_FromDouble(m, base.F64_add(iQ, float64(-1)))
	a = m.M
	x = hM
	goto e
bT:
	d8 = b0 & 2
	d9 = int32(uint32(b0) >> 3)
	if d9 == 1 {
		goto bV
	}
	if d9 != 2 {
		goto bZ
	}
	iN = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	iO = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ga = iN<<30 | iO
	if d8 != 0 {
		goto b0
	}
	gb = ga
b1:
	hG = m.Env.PyLong_FromLongLong(m, gb+-1)
	a = m.M
	x = hG
	goto e
bZ:
	hH = m.G24
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+48))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	hK = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, i, d7)
	a = m.M
	x = hK
	goto e
b0:
	gb = 0 - ga
	goto b1
bY:
	hN = m.Env.PyNumber_InPlaceSubtract(m, i, d7)
	a = m.M
	x = hN
	goto e
bW:
	eb = 0 - ea
	goto bX
bU:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto av
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ed
	if ed != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	ee = 0
	hP = m.Env.PyObject_SetItem(m, f, d, x)
	a = m.M
	if !(ee <= hP) {
		W = k
		X = d
		Y = d
		Z = f
		aa = bZ
		ab = g
		ac = ee
		ad = x
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto aw
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eg
	if eg != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto ax
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	if ei != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	ej = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[75])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[76])))
	hR = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, b1, hR)
	a = m.M
	if ax == 0 {
		goto b2
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ek {
		y = ax
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ek + 1
	y = ax
ay:
	en = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[75])))
	b2 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[77])))
	hW = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b2, hW)
	a = m.M
	if ay == 0 {
		goto b3
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eo {
		E = ay
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eo + 1
	E = ay
az:
	er = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < er {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = er + 1
b4:
	es = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	et = 0
	az = m.Env.PyObject_VectorcallMethod(m, h1, b+64, int32(-2147483646), et)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eu {
		goto aA
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	if ev != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	if az != 0 {
		goto b5
	}
	aK = k
	aL = d
	aM = f
	aN = 434
	aO = g
	aP = E
	aQ = et
	aR = y
	goto z
b2:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto b6
	}
	hS = m.G13
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, el, hT)
	a = m.M
	if hU == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	em = Fn8003(m, b1)
	a = m.M
	if em == 0 {
		goto C
	}
	y = em
	goto ay
b3:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto b7
	}
	hX = m.G13
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, ep, hY)
	a = m.M
	if hZ == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	eq = Fn8003(m, b2)
	a = m.M
	if eq == 0 {
		goto T
	}
	E = eq
	goto az
b5:
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h3 = m.G27
	if h2 == h3 {
		goto b8
	}
	T = 0
	eA = -2147483646
	eB = b + 68
	aA = y
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	eC = Fn7993(m, aA, eB, eA)
	a = m.M
	if T == 0 {
		goto H
	}
	eD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eD {
		goto H
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eE
	if eE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	eF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto aD
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	if eC == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto aE
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eM
	if eM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	U = k
	V = eC
	goto G
b8:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ew {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ew + 1
ca:
	ex = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ex {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ex + 1
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto aF
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aF:
	T = b4
	eA = 3
	eB = b + 64
	aA = b3
	goto b9
bH:
	eU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eU {
		goto aG
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eV
	if eV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eW + 1
cc:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, ia, b+64, int32(-2147483647), b5)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aH
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	ib = m.G5
	if l == 0 {
		p = h
		q = 438
		r = ib
		s = o
		t = b5
		goto a
	}
	ic = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[92])))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if e0 == 0 {
		goto cd
	}
	ie = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	z = ie
ce:
	ih = m.G5
	if z != 0 {
		goto cf
	}
	p = h
	q = 440
	r = ih
	s = o
	t = l
	goto a
cd:
	ig = m.Env.PyObject_GetAttr(m, c, eZ)
	a = m.M
	z = ig
	goto ce
cf:
	ii = m.G22
	if z == ii {
		goto aI
	}
	ij = m.G21
	if z == ij {
		goto aI
	}
	ik = m.G5
	if z != ik {
		goto cg
	}
aI:
	il = m.G22
	e3 = base.B2i32(z == il)
ch:
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e4 {
		goto aJ
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e5
	if e5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	if e3 == 0 {
		goto o
	}
	in = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[92])))
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if e7 == 0 {
		goto ci
	}
	ip = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, e6)
	a = m.M
	F = ip
cj:
	ir = m.G5
	if F != 0 {
		goto ck
	}
	p = h
	q = 441
	r = ir
	s = o
	t = l
	goto a
cg:
	e1 = 0
	e2 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	im = m.G5
	if e1 <= e2 {
		e3 = e2
		goto ch
	}
	W = h
	X = z
	Y = im
	Z = f
	aa = 440
	ab = o
	ac = l
	ad = e1
	goto c
o:
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fb {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fb + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bs = m.Env.PyObject_VectorcallMethod(m, ix, b+64, int32(-2147483646), int32(0))
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fc {
		goto aK
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	if fd != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	iy = m.G5
	if bs != 0 {
		goto cm
	}
	p = h
	q = 443
	r = iy
	s = o
	t = l
	goto a
ci:
	iq = m.Env.PyObject_GetAttr(m, c, e6)
	a = m.M
	F = iq
	goto cj
ck:
	e8 = 0
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[94])))
	iu = m.Env.PyObject_SetItem(m, h, it, F)
	a = m.M
	iv = m.G5
	if !(e8 <= iu) {
		W = h
		X = F
		Y = iv
		Z = f
		aa = 441
		ab = o
		ac = l
		ad = e8
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto o
cm:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		goto aL
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aL:
	iz = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[72])))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iA)+76))
	if fh == 0 {
		goto cn
	}
	iB = m.G22
	iC = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, iB)
	a = m.M
	fi = iC
co:
	iF = m.G5
	if 0 <= fi {
		goto cp
	}
	fo = 449
	fp = iF
cq:
	p = bs
	q = fo
	r = fp
	s = o
	t = l
	goto a
cn:
	iD = m.G22
	iE = m.Env.PyObject_SetAttr(m, c, fg, iD)
	a = m.M
	fi = iE
	goto co
cp:
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fj + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fk = m.Env.PyObject_VectorcallMethod(m, iH, b+64, int32(-2147483646), int32(0))
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aM
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	fn = m.G5
	if fk != 0 {
		bb = bs
		bc = fk
		bd = fn
		be = f
		bf = o
		bg = l
		goto x
	}
	fo = 450
	fp = fn
	goto cq
}
func Fn8263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, gt, b, cH, a3, cI, bN, cJ, bO, cK, bP, cL, gu, gv, bQ, cM int32
	var bR, cN, bS, cO, a4, gw, gx, gy, gz, gA, cP, cQ, bT, bU, gB, bV int32
	var bW, ab, ac, gC, gD, gE, gF, cR, ad, c, h, ae, gG, cS, gH, cT int32
	var gI, gJ, cU, gK, gL, gM, af, gN, cV, gO, gP, cW, cX, cY, gQ, gR int32
	var cZ, gS, a5, gT, gU, bX, gV, c0, gW, gX, ag, gY, gZ, g0, c1, c2 int32
	var g1, aH, c3, g2, g3, c4, g4, g5, g6, G, g7, g8, c5, c6, c7, c8 int32
	var g9, ha, c9, hb, hc, hd, H, he, hf, bY, aI, da, db, hg, hh, dc int32
	var dd, de, hi, hj, df, hk, hl, hm, I, hn, ho, bZ, a6, b0, b1, dg int32
	var dh, di, hp, hq, dj, hr, hs, ht, l, hu, dk, hv, hw, dl, dm, dn int32
	var hx, do, dp, a7, b2, b3, b4, b5, a8, hy, hz, dq, b6, hA, b7, a9 int32
	var ba, bb, dr, bc, e, aJ, ah, aK, j, aL, p, q, bd, be, w, J int32
	var hB, hC, ds, hD, b8, dt, b9, du, ca, dv, cb, dw, dx, hE, hF, hG int32
	var hH, dy, hI, dz, dA, i, ai, dB, dC, hJ, hK, hL, hM, hN, dD, k int32
	var dE, dF, hO, hP, dG, hQ, hR, dH, dI, dJ, hS, bf, hT, hU, dK, hV int32
	var cc, cd, ce, f, bg, cf, K, r, aj, ak, L, hW, hX, dL, hY, cg int32
	var dM, ch, dN, dO, ci, bh, cj, dP, hZ, h0, h1, h2, dQ, dR, dS, h3 int32
	var dT, h4, dU, h5, dV, x, dW, dX, aM, h6, ck, N, h7, dY, cl, dZ int32
	var cm, d0, h8, O, n, o, d1, h9, ia, B, d2, d3, d4, ib, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ic, ef, id, eg, C, D, P, E int32
	var ie, eh, ig, ih, ii, ij, ik, cn, il, ei, co, ej, im, ek, cp, el int32
	var in, io, cq, ip, g, em, en, iq, ir, eo, ep, al, eq, is, it, bi int32
	var er, es, et, eu, iu, ev, ew, aN, iv, ex, ey, ez, eA, bj, eB, eC int32
	var eD, eE, eF, bk, eG, eH, eI, bl, eJ, eK, eL, eM, eN, eO, eP, cr int32
	var cs, eQ, eR, y, aO, eS, z, ct, iw, eT, eU, cu, eV, aP, eW, cv int32
	var eX, eY, aQ, aR, eZ, e0, e1, bm, e2, e3, e4, e5, e6, e7, am, bn int32
	var bo, ix, iy, bp, e8, e9, fa, fb, fc, fd, cw, iz, aS, aT, fe, bq int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, d, s, t, fo, an, iA, fp int32
	var fq, iB, iC, A, fr, fs, ft, fu, iD, fv, fw, fx, iE, iF, iG, fy int32
	var fz, fA, br, bs, bt, bu, fB, fC, fD, fE, fF, fG, fH, u, Q, R int32
	var S, T, U, fI, fJ, fK, fL, fM, fN, cx, cy, cz, cA, cB, ao, ap int32
	var aq, ar, as, at, au, av, V, fO, fP, aw, ax, ay, az, aA, aB, aC int32
	var aD, fQ, fR, bv, bw, cC, fS, aE, aF, aG, cD, aU, F, aV, aW, aX int32
	var aY, aZ, bx, fT, fU, by, fV, fW, bz, fX, fY, iH, fZ, f0, f1, f2 int32
	var f3, f4, f5, iI, cE, bA, bB, bC, cF, bD, bE, bF, f6, W, X, v int32
	var Y, Z, aa, f7, f8, f9, ga, gb, gc, gd, ge, bG, gf, gg, bH, gh int32
	var gi, bI, gj, gk, a0, bJ, iJ, iK, iL, bK, gl, gm, bL, gn, gp, bM int32
	var gq, gr, gs, a1, a2 int32
	var iM, iN int64
	_, _, _ = gy, iy, iL
	cG = 0
	gt = m.G0
	b = gt - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cH = m.G1
	iM = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iN
	if l3 == cG {
		goto ad
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto f
	}
	if a3 == 0 {
		goto ad
	}
	cI = l1 + l2<<2
	switch l2 {
	case 0:
		goto aQ
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 36443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4 + 27185
	gw = m.G10
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, a4+122245, b)
	a = m.M
g:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bL == 0 {
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
u:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bM == 0 {
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gq {
		goto v
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gr
	if gr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
v:
	gs = m.G1
	Fn8000(m, gs+36403, 1510, gs+3548)
	a = m.M
	a1 = 0
	a2 = b
h:
	m.G0 = a2 + 128
	return a1
f:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bK == 0 {
		goto g
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gl {
		goto g
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gm
	if gm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 36443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 27185
	iJ = m.G10
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bJ+122245, b+32)
	a = m.M
	goto f
aT:
	a0 = ac + 2
	goto c
aU:
	a0 = ac + 3
	goto c
aV:
	a0 = l2 + bU
	goto c
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	gG = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < cS {
		goto aW
	}
	gH = m.G5
	*(*int32)(unsafe.Add(a, uint32(gH))) = cS + 1
aW:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = m.G9
	gJ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[98])))
	if cT == gI {
		goto aX
	}
	gK = m.G33
	if cT != gK {
		goto aY
	}
aX:
	gL = Fn8158(m, c, cU)
	a = m.M
	af = gL
aZ:
	gN = m.G1
	cV = 0
	if af != 0 {
		goto a0
	}
	aE = cV
	aF = gN + 3548
	aG = 1517
d:
	cD = 0
	aU = cD
	F = b
	aV = cD
	aW = cD
	aX = aE
	aY = aF
	aZ = aG
j:
	bx = *(*int32)(unsafe.Add(a, uint32(F)+124))
	if bx == 0 {
		goto w
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fT {
		goto w
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fU
	if fU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(F)+120))
	if by == 0 {
		goto x
	}
	fV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fV {
		goto x
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fW
	if fW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
x:
	bz = *(*int32)(unsafe.Add(a, uint32(F)+116))
	if bz == 0 {
		goto y
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fX {
		goto y
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fY
	if fY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
y:
	iH = m.G1
	Fn8000(m, iH+36403, aZ, aY)
	a = m.M
	fZ = 0
	f0 = aU
	f1 = F
	f2 = aV
	f3 = aW
	f4 = aX
a1:
	f5 = m.G5
	iI = *(*int32)(unsafe.Add(a, uint32(f5)))
	cE = iI
	bA = fZ
	bB = f0
	bC = f1
	cF = f5
	bD = f2
	bE = f3
	bF = f4
a2:
	if 1073741823 < cE {
		W = bA
		X = bB
		v = bC
		Y = bD
		Z = bE
		aa = bF
		goto z
	}
	f6 = cE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = f6
	if f6 != 0 {
		W = bA
		X = bB
		v = bC
		Y = bD
		Z = bE
		aa = bF
		goto z
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	W = bA
	X = bB
	v = bC
	Y = bD
	Z = bE
	aa = bF
z:
	if X == 0 {
		goto A
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f7 {
		goto A
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f8
	if f8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	if Y == 0 {
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f9 {
		goto B
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ga
	if ga != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if Z == 0 {
		goto C
	}
	gb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gb {
		goto C
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gc
	if gc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if aa == 0 {
		goto D
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gd {
		goto D
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ge
	if ge != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if bG == 0 {
		goto E
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gf {
		goto E
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gg
	if gg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
E:
	bH = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if bH == 0 {
		goto F
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gh {
		goto F
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gi
	if gi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
F:
	bI = *(*int32)(unsafe.Add(a, uint32(v)+96))
	if bI == 0 {
		a1 = W
		a2 = v
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gj {
		a1 = W
		a2 = v
		goto h
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gk
	if gk != 0 {
		a1 = W
		a2 = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	a1 = W
	a2 = v
	goto h
ag:
	cP = 3
	cQ = l2 & cP
	if cQ == cP {
		bW = l2
		goto a3
	}
	bT = b + 88 + l2<<2
	bU = 0
a4:
	gB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if gB == 0 {
		goto aV
	}
	bV = bU + 1
	if cQ^bV != 3 {
		bT = bT + 4
		bU = bV
		goto a4
	}
	bW = l2 + bV
a3:
	if uint32(l2) < 3 {
		goto i
	}
	ab = b + 88 + bW<<2
	ac = bW
a5:
	gC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gC == 0 {
		a0 = ac
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if gD != 0 {
		goto a6
	}
	a0 = ac + 1
	goto c
aQ:
	gz = m.G1
	gA = Fn8137(m, l3, cI, b+64, b+88, l2, a3, gz+36443)
	a = m.M
	if gA < 0 {
		goto f
	}
	goto ag
ad:
	if l2 != 3 {
		goto aS
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cM {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cM + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cO {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cO + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	goto i
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cL + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	gu = m.G1
	gv = Fn8137(m, l3, cI, b+64, b+88, l2, a3, gu+36443)
	a = m.M
	if gv < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto ag
af:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cK + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	goto ae
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cJ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cJ + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	goto af
a6:
	gE = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if gE == 0 {
		goto aT
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if gF == 0 {
		goto aU
	}
	cR = ac + 4
	if cR != 3 {
		ab = ab + 16
		ac = cR
		goto a5
	}
	goto i
aY:
	gM = m.Env.PyObject_GetItem(m, c, cU)
	a = m.M
	af = gM
	goto aZ
a0:
	gO = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+84))
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gQ = m.G33
	gR = m.G9
	cZ = base.B2i32(cY == gR) | base.B2i32(cY == gQ)
	gS = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[98])))
	if gP&268435456 == 0 {
		goto bd
	}
	if cZ == 0 {
		goto be
	}
	gT = Fn8158(m, c, a5)
	a = m.M
	bX = gT
bf:
	gV = m.G1
	c0 = 0
	if bX != 0 {
		bv = bX
		bw = c0
		goto k
	}
	aE = c0
	aF = gV + 3548
	aG = 1518
	goto d
ai:
	aE = 0
	aF = fS
	aG = 1522
	goto d
k:
	cC = 0
	fZ = bv
	f0 = cC
	f1 = b
	f2 = cC
	f3 = cC
	f4 = bw
	goto a1
bd:
	if cZ == 0 {
		goto bg
	}
	gW = Fn8158(m, c, a5)
	a = m.M
	ag = gW
bh:
	gY = m.G1
	if ag != 0 {
		goto bi
	}
	aE = cV
	aF = gY + 3548
	aG = 1520
	goto d
be:
	gU = m.Env.PyObject_GetItem(m, c, a5)
	a = m.M
	bX = gU
	goto bf
bg:
	gX = m.Env.PyObject_GetItem(m, c, a5)
	a = m.M
	ag = gX
	goto bh
bi:
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+84))
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aj:
	g1 = m.G5
	aH = 0
	if g0&33554432 == aH {
		u = g1
		Q = aH
		R = b
		S = aH
		T = aH
		U = aH
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = m.G9
	g3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[98])))
	if c3 == g2 {
		goto bj
	}
	g4 = m.G33
	if c3 != g4 {
		goto bk
	}
bj:
	g5 = Fn8158(m, c, c4)
	a = m.M
	G = g5
bl:
	g7 = m.G1
	if G != 0 {
		goto bm
	}
	fS = g7 + 3548
	goto ai
l:
	fQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fQ {
		aU = aw
		F = ax
		aV = az
		aW = aA
		aX = aB
		aY = aC
		aZ = aD
		goto j
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fR
	if fR != 0 {
		aU = aw
		F = ax
		aV = az
		aW = aA
		aX = aB
		aY = aC
		aZ = aD
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aU = aw
	F = ax
	aV = az
	aW = aA
	aX = aB
	aY = aC
	aZ = aD
	goto j
e:
	fO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fO {
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fP
	if fP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	if aq == 0 {
		aU = ao
		F = ap
		aV = ar
		aW = as
		aX = at
		aY = au
		aZ = av
		goto j
	}
	aw = ao
	ax = ap
	ay = aq
	az = ar
	aA = as
	aB = at
	aC = au
	aD = av
	goto l
G:
	ao = i
	ap = b
	aq = e
	ar = k
	as = cx
	at = cy
	au = cz
	av = cA
	V = cB
	goto e
al:
	cx = fK
	cy = fL
	cz = fM
	cA = 1537
	cB = fN
	goto G
a:
	fI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fI {
		W = u
		X = Q
		v = R
		Y = S
		Z = T
		aa = U
		goto z
	}
	fJ = fI + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = fJ
	cE = fJ
	bA = u
	bB = Q
	bC = R
	cF = u
	bD = S
	bE = T
	bF = U
	goto a2
bk:
	g6 = m.Env.PyObject_GetItem(m, c, c4)
	a = m.M
	G = g6
	goto bl
bm:
	g8 = m.G1
	c5 = m.Env.PyObject_Size(m, G)
	a = m.M
	if c5 != -1 {
		goto bn
	}
	b2 = 0
	b3 = g8 + 3548
	b4 = 1522
	b5 = G
am:
	a8 = 0
	ao = b2
	ap = b
	aq = a8
	ar = a8
	as = a8
	at = a8
	au = b3
	av = b4
	V = b5
	goto e
m:
	ah = 0
	aK = ah
	j = ah
	aL = bc
	p = ah
	q = ah
	bd = ah
	be = ah
n:
	w = aK
	J = aL
bo:
	if aJ != 0 {
		goto bp
	}
	hB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hC = m.G28
	ds = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hB != hC {
		goto bq
	}
	if ds <= J {
		goto o
	}
	hD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(hD+J<<2)))
	dt = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dt < 1073741824 {
		ca = b8
		dv = dt
		goto an
	}
	cb = b8
ao:
	i = cb
	ai = J + 1
br:
	if w == 0 {
		goto H
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dB {
		goto H
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dC
	if dC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(hJ)+87)))
	hL = m.G5
	if hK&2 == 0 {
		br = hL
		bs = j
		bt = p
		bu = q
		goto ap
	}
	hM = m.Env.PyObject_Size(m, i)
	a = m.M
	switch hM + 1 {
	case 0:
		goto bs
	default:
		w = i
		J = ai
		goto bo
	case 2:
		goto bt
	}
aq:
	if 1073741823 < b7 {
		bc = a9
		e = ba
		aJ = bb
		goto m
	}
	dr = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dr
	if dr != 0 {
		bc = a9
		e = ba
		aJ = bb
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bc = a9
	e = ba
	aJ = bb
	goto m
bu:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hz)+112))
	if dq != 0 {
		goto bv
	}
	b6 = 0
	ao = dp
	ap = b
	aq = a7
	ar = b6
	as = b6
	at = b6
	au = hy + 3548
	av = do
	V = l
	goto e
bn:
	c6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c6 {
		goto ar
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c7
	if c7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	if c5 != 1 {
		goto as
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g9 = m.G9
	ha = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[98])))
	if c8 == g9 {
		goto bw
	}
	hb = m.G33
	if c8 != hb {
		goto bx
	}
bw:
	hc = Fn8158(m, c, c9)
	a = m.M
	H = hc
by:
	he = m.G1
	if H != 0 {
		goto bz
	}
	fS = he + 3548
	goto ai
as:
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = m.G9
	hq = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[98])))
	if di == hp {
		goto bA
	}
	hr = m.G33
	if di != hr {
		goto bB
	}
bA:
	hs = Fn8158(m, c, dj)
	a = m.M
	l = hs
bC:
	hu = m.G1
	if l != 0 {
		goto bD
	}
	aE = 0
	aF = hu + 3548
	aG = 1528
	goto d
bx:
	hd = m.Env.PyObject_GetItem(m, c, c9)
	a = m.M
	H = hd
	goto by
bz:
	hf = m.G1
	bY = 0
	aI = Fn8131(m, H, bY, bY)
	a = m.M
	if aI == 0 {
		b2 = bY
		b3 = hf + 3548
		b4 = 1522
		b5 = H
		goto am
	}
	da = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < da {
		goto at
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = db
	if db != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	hg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+84))
	dc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dc {
		goto au
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dd
	if dd != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
au:
	if hh&268435456 == 0 {
		goto as
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = m.G9
	hj = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[98])))
	if de == hi {
		goto bE
	}
	hk = m.G33
	if de != hk {
		goto bF
	}
bE:
	hl = Fn8158(m, c, df)
	a = m.M
	I = hl
bG:
	hn = m.G1
	if I != 0 {
		goto bH
	}
	aE = 0
	aF = hn + 3548
	aG = 1523
	goto d
bF:
	hm = m.Env.PyObject_GetItem(m, c, df)
	a = m.M
	I = hm
	goto bG
bH:
	ho = m.G1
	bZ = 0
	a6 = Fn8131(m, I, bZ, bZ)
	a = m.M
	if a6 == 0 {
		b0 = 0
		aw = b0
		ax = b
		ay = I
		az = b0
		aA = b0
		aB = bZ
		aC = ho + 3548
		aD = 1523
		goto l
	}
	b1 = 0
	dg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dg {
		bv = a6
		bw = b1
		goto k
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dh
	if dh != 0 {
		bv = a6
		bw = b1
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bv = a6
	bw = b1
	goto k
bB:
	ht = m.Env.PyObject_GetItem(m, c, dj)
	a = m.M
	l = ht
	goto bC
bD:
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hv = m.G28
	if dk == hv {
		goto bI
	}
	hw = m.G29
	if dk != hw {
		goto bJ
	}
bI:
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if dl <= 1073741823 {
		goto bK
	}
	bc = 0
	e = l
	aJ = 0
	goto m
bJ:
	hx = m.G1
	do = 1528
	dp = 0
	a7 = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if a7 != 0 {
		goto bu
	}
	b2 = dp
	b3 = hx + 3548
	b4 = do
	b5 = l
	goto am
bK:
	dm = dl + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	dn = 0
	b7 = dm
	a9 = dn
	ba = l
	bb = dn
	goto aq
bv:
	hA = *(*int32)(unsafe.Add(a, uint32(l)))
	b7 = hA
	a9 = -1
	ba = a7
	bb = dq
	goto aq
av:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = fD
	Q = fE
	R = b
	S = fF
	T = fG
	U = fH
	goto a
bL:
	fB = *(*int32)(unsafe.Add(a, uint32(e)))
	if fB <= 1073741823 {
		goto bM
	}
	u = br
	Q = i
	R = b
	S = bs
	T = bt
	U = bu
	goto a
ap:
	goto bL
I:
	K = p
	r = q
	aj = bd
	ak = be
	L = cf
bN:
	if bg != 0 {
		goto bO
	}
	hW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hX = m.G28
	dL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hW != hX {
		goto bP
	}
	if dL <= L {
		goto p
	}
	hY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(hY+L<<2)))
	dM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dM < 1073741824 {
		dO = dM
		ci = cg
		goto aw
	}
	bh = cg
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	dV = L + 1
	x = bh
bQ:
	if K == 0 {
		goto J
	}
	dW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dW {
		goto J
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dX
	if dX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	ck = h6
bR:
	N = *(*int32)(unsafe.Add(a, uint32(ck)))
	if N == 0 {
		goto bS
	}
	h7 = m.G5
	if N != h7 {
		goto bT
	}
bS:
	dY = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if dY != 0 {
		ck = dY
		goto bR
	}
	cl = 0
	O = cl
	n = cl
	o = cl
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	d1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d1 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d1 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	B = m.Env.PyObject_VectorcallMethod(m, ia, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto ay
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d4
	ib = m.G1
	if B == d4 {
		goto bW
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d5 {
		goto az
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d6
	if d6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d7
	if n == d7 {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d8 {
		goto K
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d9
	if d9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	if O == 0 {
		goto L
	}
	ea = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ea {
		goto L
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eb
	if eb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	if o == 0 {
		d = B
		s = aj
		t = ak
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ec {
		d = B
		s = aj
		t = ak
		goto b
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ed
	if ed != 0 {
		d = B
		s = aj
		t = ak
		goto b
	}
	fl = B
	fm = aj
	fn = ak
bX:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = fl
	s = fm
	t = fn
b:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fo + 1
bY:
	an = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	iA = m.G1
	fp = 1546
	if an != 0 {
		goto bZ
	}
	cx = d
	cy = r
	cz = iA + 3548
	cA = fp
	cB = f
	goto G
M:
	aw = i
	ax = b
	ay = e
	az = cc
	aA = p
	aB = q
	aC = cd
	aD = ce
	goto l
bs:
	hV = m.G1
	cc = j
	cd = hV + 3548
	ce = 1531
	goto M
bt:
	hN = m.G1
	dD = 0
	k = Fn8131(m, i, dD, dD)
	a = m.M
	if k != 0 {
		goto b0
	}
	cc = j
	cd = hN + 3548
	ce = 1533
	goto M
o:
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	hI = m.G5
	if 1073741823 < dy {
		u = hI
		Q = w
		R = b
		S = j
		T = p
		U = q
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dz
	dA = m.G5
	if dz == 0 {
		fD = dA
		fE = w
		fF = j
		fG = p
		fH = q
		goto av
	}
	u = dA
	Q = w
	R = b
	S = j
	T = p
	U = q
	goto a
bp:
	dw = m.T0[aJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dw != 0 {
		i = dw
		ai = J
		goto br
	}
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto o
	}
	hE = m.G1
	hF = m.G18
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = Fn8024(m, dx, hG)
	a = m.M
	if hH != 0 {
		goto b1
	}
	aw = w
	ax = b
	ay = e
	az = j
	aA = p
	aB = q
	aC = hE + 3548
	aD = 1528
	goto l
an:
	*(*int32)(unsafe.Add(a, uint32(ca))) = dv + 1
	cb = ca
	goto ao
bq:
	if ds <= J {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+16+J<<2)))
	du = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < du {
		cb = b9
		goto ao
	}
	ca = b9
	dv = du
	goto an
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
b0:
	if j == 0 {
		goto N
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto N
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	hO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+87)))
	if hP&16 == 0 {
		aK = i
		j = k
		aL = ai
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hQ = m.G28
	if dG == hQ {
		goto b2
	}
	hR = m.G29
	if dG != hR {
		goto b3
	}
b2:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dI {
		f = ad
		bg = dH
		cf = dH
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dI + 1
	dJ = 0
	f = ad
	bg = dJ
	cf = dJ
	goto I
b3:
	hS = m.G1
	bf = m.Env.PyObject_GetIter(m, ad)
	a = m.M
	if bf == 0 {
		cc = k
		cd = hS + 3548
		ce = 1537
		goto M
	}
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hU)+112))
	if dK != 0 {
		f = bf
		bg = dK
		cf = -1
		goto I
	}
	fK = p
	fL = q
	fM = hT + 3548
	fN = bf
	goto al
b4:
	fz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fz {
		aK = i
		j = k
		aL = ai
		p = d
		q = A
		bd = s
		be = t
		goto n
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fA
	if fA != 0 {
		aK = i
		j = k
		aL = ai
		p = d
		q = A
		bd = s
		be = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aK = i
	j = k
	aL = ai
	p = d
	q = A
	bd = s
	be = t
	goto n
p:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		goto aA
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dR
	if dR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dS + 1
b5:
	h3 = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < dT {
		goto aB
	}
	h4 = m.G5
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = dU
	if dU != 0 {
		goto aB
	}
	h5 = m.G5
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
aB:
	br = k
	bs = k
	bt = K
	bu = r
	goto ap
bO:
	cj = m.T0[bg].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	if cj != 0 {
		dV = L
		x = cj
		goto bQ
	}
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto p
	}
	hZ = m.G1
	h0 = m.G18
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = Fn8024(m, dP, h1)
	a = m.M
	if h2 != 0 {
		goto b6
	}
	fK = K
	fL = r
	fM = hZ + 3548
	fN = f
	goto al
aw:
	*(*int32)(unsafe.Add(a, uint32(ci))) = dO + 1
	bh = ci
	goto ax
bP:
	if dL <= L {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f+16+L<<2)))
	dN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dN {
		bh = ch
		goto ax
	}
	dO = dN
	ci = ch
	goto aw
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dZ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dZ + 1
b7:
	cm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < d0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = d0 + 1
b8:
	h8 = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	n = cm
	o = h8
	goto bU
bW:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ee
	ic = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	id = m.G6
	eg = 1539
	if ef != 0 {
		goto b9
	}
	aS = ic + 3548
	aT = eg
q:
	fe = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = O
	if bq == 0 {
		goto O
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ff {
		goto O
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fg
	if fg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fh {
		goto P
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fi
	if fi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if o == 0 {
		goto Q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fj {
		goto Q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fk
	if fk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	ao = i
	ap = b
	aq = e
	ar = k
	as = x
	at = r
	au = aS
	av = aT
	V = f
	goto e
b9:
	if B != 0 {
		goto ca
	}
	C = 1539
cb:
	if B != 0 {
		goto cc
	}
	D = ib + 3548
cd:
	P = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	E = *(*int32)(unsafe.Add(a, uint32(id)))
	if P == E {
		goto r
	}
	ie = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ie)+84))
	if eh&67108864 == 0 {
		goto ce
	}
	ig = Fn8176(m, P, E)
	a = m.M
	cq = ig
aC:
	if cq != 0 {
		goto r
	}
	aS = D
	aT = C
	goto q
ca:
	C = ak
	goto cb
cc:
	D = aj
	goto cd
r:
	ip = m.G1
	Fn8000(m, ip+36403, C, D)
	a = m.M
	Fn8152(m, aM, b+124, b+120, b+116)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < em {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = em + 1
cf:
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < en {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = en + 1
cg:
	iq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ir = m.G26
	if iq != ir {
		goto ch
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eo {
		al = g
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eo + 1
	al = g
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	eq = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = is
	it = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bi = m.Env.PyObject_VectorcallMethod(m, it, b+64, int32(-2147483645), int32(0))
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < er {
		goto aE
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = es
	if es != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	et = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < et {
		goto aF
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eu
	if eu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aF:
	if bi != 0 {
		goto ci
	}
	iu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	y = iu
	aO = 1544
s:
	eS = *(*int32)(unsafe.Add(a, uint32(y)+92))
	z = *(*int32)(unsafe.Add(a, uint32(eS)))
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(eS))) = ct
	if z == ct {
		goto cj
	}
	iw = m.G5
	if z != iw {
		goto ck
	}
cj:
	if z == 0 {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eT {
		goto R
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if eU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	eX = 0
	eY = ct
	aQ = eX
	aR = eX
cl:
	Fn8152(m, y, b+112, b+108, b+104)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eZ {
		goto aG
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e0
	if e0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aG:
	e1 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = eY
	if bm == 0 {
		goto S
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e2 {
		goto S
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e3
	if e3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
S:
	if aQ == 0 {
		goto T
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e4 {
		goto T
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e5
	if e5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
T:
	if aR == 0 {
		goto U
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bo == 0 {
		goto aH
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if ix == am {
		goto aH
	}
	iy = m.Env.PyException_SetTraceback(m, bo, am)
	a = m.M
aH:
	bp = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = bo
	if bp == 0 {
		goto V
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < e8 {
		goto V
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = e9
	if e9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
V:
	if bn == 0 {
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fa {
		goto W
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fb
	if fb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
W:
	if am == 0 {
		goto X
	}
	fc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fc {
		goto X
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fd
	if fd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	iz = m.G1
	aS = iz + 3548
	aT = aO
	goto q
ce:
	ih = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+84))
	if -1 < ii {
		goto t
	}
	if -1 < eh {
		goto t
	}
	ij = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if ij&1073741824 == 0 {
		goto t
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if ik&64 == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if cn == 0 {
		goto cm
	}
	il = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if 1 <= ei {
		goto cn
	}
	aS = il + 3548
	aT = eg
	goto q
t:
	io = m.Env.PyErr_GivenExceptionMatches(m, P, E)
	a = m.M
	cq = io
	goto aC
cm:
	cp = P
co:
	if cp == 0 {
		goto cp
	}
	el = *(*int32)(unsafe.Add(a, uint32(cp)+128))
	if el == E {
		goto r
	}
	cp = el
	goto co
cn:
	co = cn + 16
	ej = ei
cq:
	im = *(*int32)(unsafe.Add(a, uint32(co)))
	if im == E {
		goto r
	}
	ek = ej + -1
	if ek != 0 {
		co = co + 4
		ej = ek
		goto cq
	}
	aS = D
	aT = C
	goto q
cp:
	in = m.G15
	cq = base.B2i32(E == in)
	goto aC
cr:
	cr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cs = 1544
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		y = cr
		aO = cs
		goto s
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eR
	if eR != 0 {
		y = cr
		aO = cs
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = cr
	aO = cs
	goto s
ch:
	ep = m.Env.PyObject_Str(m, g)
	a = m.M
	if ep == 0 {
		goto cr
	}
	al = ep
	goto aD
ci:
	ev = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ev {
		goto aI
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ew
	if ew != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aI:
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		iv = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		y = iv
		aO = 1545
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ex {
		goto aJ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ey
	if ey != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bj == 0 {
		goto Y
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eB {
		goto Y
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eC
	if eC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eD {
		goto aL
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eE
	if eE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eF
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk == eF {
		goto Z
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eG {
		goto Z
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eH
	if eH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Z:
	eI = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = O
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eJ
	if bl == eJ {
		goto aa
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eK {
		goto aa
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eL
	if eL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	if n == 0 {
		goto ab
	}
	eM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eM {
		goto ab
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eN
	if eN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	if o == 0 {
		d = aN
		s = D
		t = C
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eO {
		d = aN
		s = D
		t = C
		goto b
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP == 0 {
		fl = aN
		fm = D
		fn = C
		goto bX
	}
	d = aN
	s = D
	t = C
	goto b
ck:
	cu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eV {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eV + 1
cs:
	aP = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aP != 0 {
		goto ct
	}
	cv = 0
aM:
	eY = z
	aQ = cu
	aR = cv
	goto cl
ct:
	eW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eW {
		cv = aP
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eW + 1
	cv = aP
	goto aM
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	fq = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	A = m.Env.PyObject_VectorcallMethod(m, iC, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fr {
		goto aN
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fs
	if fs != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ft {
		goto aO
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fu
	if fu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	iD = m.G1
	if A == 0 {
		cx = d
		cy = r
		cz = iD + 3548
		cA = fp
		cB = f
		goto G
	}
	if r == 0 {
		goto ac
	}
	fv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fv {
		goto ac
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fw
	if fw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fx
	iE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+87)))
	if iF&32 == fx {
		goto aP
	}
	iG = m.G1
	fy = m.Env.PySequence_Contains(m, A, k)
	a = m.M
	if 0 <= fy {
		goto cu
	}
	ao = i
	ap = b
	aq = e
	ar = k
	as = d
	at = A
	au = iG + 3548
	av = 1547
	V = f
	goto e
aP:
	goto b4
cu:
	if fy != 0 {
		K = d
		r = A
		aj = s
		ak = t
		L = dV
		goto bN
	}
	goto aP
bM:
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fC
	if fC != 0 {
		u = br
		Q = i
		R = b
		S = bs
		T = bt
		U = bu
		goto a
	}
	fD = br
	fE = i
	fF = bs
	fG = bt
	fH = bu
	goto av
}
func Fn10110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	id = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[103])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM + 62501
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM + 122704
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aM+122245, b+16)
	a = m.M
b:
	cg = m.G1
	Fn10019(m, cg+62474, 175, cg+3224)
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
	Fn10019(m, fj+62474, D, fj+3224)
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
	fM = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[104])))
	bp = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[105])))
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
	fS = m.G27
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
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	fV = Fn10014(m, aj, cy, cz)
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
	fJ = m.G13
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
	fE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[104])))
	bn = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[106])))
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
	fA = Fn10066(m, l3, l1+l2<<2, b+72, b+68, l2, bl, fz+62501)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 62501
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 122704
	fB = m.G10
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aK+122245, b+48)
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
	bo = Fn10021(m, bn)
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
	fO = m.G13
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, cr, fP)
	a = m.M
	if fQ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	cs = Fn10021(m, bp)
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
	fX = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[104])))
	br = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[107])))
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
	ib = m.G27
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
	bT = Fn10014(m, aF, eX, eY)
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
	f7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[104])))
	bv = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[108])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[109])))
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
	fZ = m.G13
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
	bs = Fn10021(m, br)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[110])))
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
	f9 = m.G13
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
	cS = Fn10021(m, bv)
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
	gk = m.G27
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
	e = Fn10014(m, an, c2, c3)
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
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[111])))
	r = Fn10012(m, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	gq = m.G5
	if r == c9 {
		a4 = bw
		aE = gq
		goto y
	}
	gr = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[112])))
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
	gx = m.G27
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
	gy = Fn10014(m, ao, dj, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10004(m, gz)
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[113])))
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
	Fn10072(m, ap)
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
	gF = m.G9
	gG = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[114])))
	if du == gF {
		goto bs
	}
	gH = m.G33
	if du != gH {
		goto bt
	}
bs:
	gI = Fn10109(m, d, dv)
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
	gL = m.G22
	if f == gL {
		goto ag
	}
	gM = m.G21
	if f == gM {
		goto ag
	}
	gN = m.G5
	if f != gN {
		goto bv
	}
ag:
	gO = m.G22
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
	gQ = m.G9
	gR = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[114])))
	if dD == gQ {
		goto by
	}
	gS = m.G33
	if dD != gS {
		goto bz
	}
by:
	gT = Fn10109(m, d, dE)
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
	dF = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[115])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[116])))
	U = Fn10016(m, J, g2, bz)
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
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[114])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[104])))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[117])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[119])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[111])))
	hk = m.G5
	t = Fn10012(m, hj)
	a = m.M
	if t == 0 {
		eP = hk
		goto am
	}
	hl = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[112])))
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
	hr = m.G27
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
	W = Fn10014(m, ar, d6, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	Fn10004(m, bF)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ee + 19817
	hu = m.G4
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, ee+122409, b)
	a = m.M
	ay = 0
	az = bH
h:
	Fn10004(m, ay)
	a = m.M
	Fn10004(m, az)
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
	ha = m.G13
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
	bB = Fn10021(m, bA)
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
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[120])))
	N = Fn10104(m, d, hy, b+104, b+100)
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
	hB = Fn10103(m, N, hA, b+108, b+112, b+120, hz)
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
	hE = m.G24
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
	Fn10004(m, u)
	a = m.M
	Fn10004(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[118])))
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
	Fn10078(m, as, b+96, b+92, b+88)
	a = m.M
	aZ = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[106])))
	X = Fn10012(m, hM)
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
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[121])))
	bJ = Fn10016(m, X, hO, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	if bJ != 0 {
		goto bU
	}
	bK = Y
ay:
	Fn10004(m, X)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	hP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10004(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn10004(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10004(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	hR = m.G17
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	er = Fn10070(m, as, hS)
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
	Fn10073(m, as, h5, h6, h7)
	a = m.M
	h8 = m.G5
	eL = h8
	eM = aw
	eN = ax
	goto bT
bV:
	bL = m.G1
	Fn10019(m, bL+62474, 208, bL+3224)
	a = m.M
	Fn10071(m, as, b+120, b+116, b+124)
	a = m.M
	a1 = 210
	hX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[111])))
	x = Fn10012(m, hX)
	a = m.M
	if x == 0 {
		aw = aZ
		ax = a1
		goto i
	}
	hY = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[112])))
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
	Fn10073(m, as, hT, hU, hV)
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
	h3 = m.G27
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
	eF = Fn10014(m, O, a3, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eF
	Fn10004(m, av)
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
	Fn10072(m, Z)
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
func Fn10395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fw, b, bU, fx, aO, bV, bk, bW, bl, bX, bm, fy, fz, bn, bY, bo int32
	var bZ, aP, fA, fB, fC, bp, fD, fE, b0, bq, br, b1, fF, b2, b3, bs int32
	var aa, ab, fG, fH, fI, fJ, b4, n, o, b5, fK, b6, fL, b7, fM, fN int32
	var ac, aQ, fO, fP, c, b8, b9, ca, cb, bt, cc, cd, fQ, fR, l, ce int32
	var cf, fS, fT, fU, fV, cg, ch, ci, J, cj, fW, ck, fX, cl, fY, fZ int32
	var z, f0, cm, f1, cn, f2, f3, q, bu, co, cp, cq, cr, f4, f5, cs int32
	var E, ct, bv, cu, cv, cw, am, bw, d, f6, f7, cx, f8, cy, f9, ga int32
	var r, gb, gc, gd, ge, gf, cz, cA, bx, gg, cB, aR, cC, gh, gi, gj int32
	var gk, cD, gl, gm, gn, cE, cF, gp, gq, F, gr, gs, by, bz, cG, cH int32
	var cI, cJ, an, bA, cK, cL, v, cM, cN, ao, gt, gu, gv, gw, cO, cP int32
	var cQ, cR, cS, cT, gx, cU, aS, gy, gz, gA, cV, s, aT, gB, gC, ad int32
	var cW, aU, p, cX, cY, bB, gD, cZ, c0, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, aV, c1, gP, bC, aW, c2, w, bD, gQ, gR, gS, c3 int32
	var gT, gU, c4, c5, c6, c7, c8, ap, c9, da, db, dc, dd, gV, gW, aq int32
	var de, df, dg, aX, dh, di, dj, bE, dk, dl, dm, dn, gX, bF, gY, ar int32
	var do, dp, gZ, g0, g1, g2, g3, dq, A, g4, dr, g5, ds, g6, g7, B int32
	var g8, dt, du, g9, ha, bG, bH, dv, dw, dx, dy, as, ae, dz, dA, hb int32
	var hc, hd, he, aY, dB, dC, dD, dE, hf, dF, dG, hg, dH, hh, dI, hi int32
	var hj, e, hk, hl, dJ, hm, dK, hn, ho, f, af, ag, dL, hp, aZ, hq int32
	var hr, hs, dM, ht, dN, dO, hu, hv, hw, hx, dP, dQ, hy, dR, dS, hz int32
	var dT, hA, dU, hB, dV, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, bI int32
	var hM, dW, hN, dX, dY, dZ, hO, d0, d1, hP, hQ, d2, hR, d3, d4, hS int32
	var hT, d5, hU, d6, d7, d8, hV, hW, d9, ea, hX, eb, hY, ec, hZ, ed int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, x, a0, ia, a1, bJ, a2 int32
	var ee, t, ef, eg, ib, eh, ah, ei, ic, id, ej, ek, g, ie, el, ig int32
	var em, ih, ii, u, ij, ik, il, im, en, eo, ep, eq, er, es, a3, et int32
	var in, eu, ev, K, io, ip, ew, ex, ey, ez, L, eA, iq, at, ir, is int32
	var it, iu, iv, au, eB, eC, iw, ix, a4, eD, eE, eF, eG, av, a5, eH int32
	var bK, eI, eJ, eK, eL, C, iy, eM, iz, eN, iA, iB, D, iC, eO, iD int32
	var eP, iE, iF, N, eQ, eR, eS, iG, iH, iI, eT, eU, eV, eW, eX, G int32
	var y, H, I, eY, eZ, a6, a7, a8, O, P, Q, R, S, T, e0, e1 int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, bL, bM, bN, bO, bP int32
	var bQ, a9, e2, e3, U, V, W, X, Y, Z, e4, e5, aH, aI, aJ, aK int32
	var aL, ba, bb, bc, bd, be, e6, e7, e8, e9, fa, fb, fc, fd, h, i int32
	var j, k, fe, ai, aj, ak, al, ff, fg, fh, fi, fj, fk, bf, fl, fm int32
	var bg, fn, fo, aM, bh, iJ, iK, iL, bi, fp, fq, bj, fr, fs, ft, aN int32
	var iM, bR int64
	var iN, iO, fu, bS, iP, fv, bT, iQ float64
	_, _, _, _, _ = fC, hK, h8, io, iL
	fw = m.G0
	b = fw - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bU = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fx
	iM = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iM
	if l3 == 0 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto j
	}
	if aO == 0 {
		goto L
	}
	bV = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto M
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 69079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 27185
	fA = m.G10
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, aP+122245, b+32)
	a = m.M
k:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj == 0 {
		goto s
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fr {
		goto s
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fs
	if fs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
s:
	ft = m.G1
	Fn10279(m, ft+69047, 93, ft+1946)
	a = m.M
	aN = 0
l:
	m.G0 = b + 144
	return aN
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bi == 0 {
		goto k
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fp {
		goto k
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fq
	if fq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh + 69079
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh + 27185
	iJ = m.G10
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bh+122245, b+64)
	a = m.M
	goto j
aI:
	aM = aa + 2
	goto f
aJ:
	aM = aa + 3
	goto f
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b5 + 1
aK:
	fK = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[124])))
	fL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if b7 == 0 {
		goto aL
	}
	fM = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, n, b6)
	a = m.M
	ac = fM
aM:
	if ac != 0 {
		goto aN
	}
	aQ = 0
	O = aQ
	P = o
	Q = aQ
	R = 96
	S = aQ
	T = aQ
n:
	e0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e0 {
		aw = O
		ax = Q
		ay = R
		az = S
		aA = T
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e1
	if e1 != 0 {
		aw = O
		ax = Q
		ay = R
		az = S
		aA = T
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aw = O
	ax = Q
	ay = R
	az = S
	aA = T
t:
	if az != 0 {
		goto aO
	}
	h = aw
	i = aA
	j = ax
	k = ay
a:
	fe = m.G1
	Fn10279(m, fe+69047, k, fe+1946)
	a = m.M
	ai = h
	aj = i
	ak = 0
	al = j
N:
	if al == 0 {
		goto u
	}
	ff = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ff {
		goto u
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fg
	if fg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	if ai == 0 {
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fh {
		goto v
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fi
	if fi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if aj == 0 {
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fj {
		goto w
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fk
	if fk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bf == 0 {
		goto x
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		goto x
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bg == 0 {
		aN = ak
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fn {
		aN = ak
		goto l
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fo
	if fo != 0 {
		aN = ak
		goto l
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aN = ak
	goto l
O:
	b0 = (2 - l2) & 3
	if b0 == 0 {
		bs = l2
		goto aP
	}
	bq = l2
	br = b + 96 + l2<<2
	b1 = b0
aQ:
	fF = *(*int32)(unsafe.Add(a, uint32(br)))
	if fF == 0 {
		aM = bq
		goto f
	}
	b2 = bq + 1
	b3 = b1 + -1
	if b3 != 0 {
		bq = b2
		br = br + 4
		b1 = b3
		goto aQ
	}
	bs = b2
aP:
	if uint32(l2+1) < 3 {
		goto m
	}
	aa = bs
	ab = b + 96 + bs<<2
aR:
	fG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fG == 0 {
		aM = aa
		goto f
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if fH != 0 {
		goto aS
	}
	aM = aa + 1
	goto f
aF:
	bp = 0
	fD = m.G1
	fE = Fn10384(m, l3, bV, b+112, bp, b+96, l2, aO, fD+69079, bp)
	a = m.M
	if fE < bp {
		goto j
	}
	goto O
L:
	if l2 != 2 {
		goto aH
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bY {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bY + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bZ + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	goto m
M:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bX + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = 0
	fy = m.G1
	fz = Fn10384(m, l3, bV, b+112, bm, b+96, l2, aO, fy+69079, bm)
	a = m.M
	if fz < bm {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto O
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bW + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto M
aS:
	fI = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if fI == 0 {
		goto aI
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if fJ == 0 {
		goto aJ
	}
	b4 = aa + 4
	if b4 != 2 {
		aa = b4
		ab = ab + 16
		goto aR
	}
	goto m
aL:
	fN = m.Env.PyObject_GetAttr(m, n, b6)
	a = m.M
	ac = fN
	goto aM
P:
	fd = 0
	h = c
	i = fd
	j = fd
	k = 98
	goto a
Q:
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	h = e8
	i = e9
	j = fa
	k = fc
	goto a
R:
	e6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e6 {
		h = ba
		i = bb
		j = bc
		k = be
		goto a
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e7
	if e7 != 0 {
		h = ba
		i = bb
		j = bc
		k = be
		goto a
	}
	e8 = ba
	e9 = bb
	fa = bc
	fb = bd
	fc = be
	goto Q
o:
	if aK == 0 {
		h = aH
		i = aI
		j = aJ
		k = aL
		goto a
	}
	ba = aH
	bb = aI
	bc = aJ
	bd = aK
	be = aL
	goto R
g:
	e4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e4 {
		aH = U
		aI = V
		aJ = W
		aK = Y
		aL = Z
		goto o
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e5
	if e5 != 0 {
		aH = U
		aI = V
		aJ = W
		aK = Y
		aL = Z
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aH = U
	aI = V
	aJ = W
	aK = Y
	aL = Z
	goto o
S:
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e2 {
		goto T
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e3
	if e3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
T:
	if bO == 0 {
		aH = bL
		aI = bM
		aJ = bN
		aK = bP
		aL = bQ
		goto o
	}
	U = bL
	V = bM
	W = bN
	X = bO
	Y = bP
	Z = bQ
	goto g
h:
	bL = aB
	bM = aC
	bN = aD
	bO = 0
	bP = aE
	bQ = aF
	a9 = aG
	goto S
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	c = m.Env.PyObject_VectorcallMethod(m, fP, b+112, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	ca = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	if c == 0 {
		bt = 0
		h = bt
		i = bt
		j = bt
		k = 96
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
aX:
	cd = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	l = m.Env.PyObject_VectorcallMethod(m, fR, b+112, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if l == 0 {
		goto P
	}
	fS = m.G22
	if l == fS {
		goto X
	}
	fT = m.G21
	if l == fT {
		goto X
	}
	fU = m.G5
	if l != fU {
		goto aY
	}
X:
	fV = m.G22
	ci = base.B2i32(l == fV)
aZ:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if ci != 0 {
		goto a0
	}
	if 1073741823 < J {
		goto Y
	}
	cj = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	fW = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[128])))
	fX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if cl == 0 {
		goto a1
	}
	fY = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, n, ck)
	a = m.M
	z = fY
a2:
	if z == 0 {
		goto P
	}
	f0 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[129])))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cn == 0 {
		goto a3
	}
	f2 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, z, cm)
	a = m.M
	q = f2
a4:
	if q != 0 {
		goto a5
	}
	bu = 0
	U = c
	V = bu
	W = bu
	X = z
	Y = bu
	Z = 98
	goto g
aY:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cg <= ch {
		ci = ch
		goto aZ
	}
	aw = c
	ax = 0
	ay = 98
	az = l
	aA = cg
	goto t
d:
	f6 = m.G5
	if d != f6 {
		goto a6
	}
	f7 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[130])))
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if cy == 0 {
		goto a7
	}
	f9 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, n, cx)
	a = m.M
	r = f9
a8:
	gb = m.G5
	if r != 0 {
		goto a9
	}
	h = c
	i = gb
	j = 0
	k = 100
	goto a
Z:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	d = bw
	goto d
a3:
	f3 = m.Env.PyObject_GetAttr(m, z, cm)
	a = m.M
	q = f3
	goto a4
a0:
	if 1073741823 < J {
		d = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	if J == 1073741823 {
		d = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J == 0 {
		bw = l
		goto Z
	}
	d = l
	goto d
a1:
	fZ = m.Env.PyObject_GetAttr(m, n, ck)
	a = m.M
	z = fZ
	goto a2
a5:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto aa
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cq + 1
ba:
	cr = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	cs = 0
	E = m.Env.PyObject_VectorcallMethod(m, f5, b+112, int32(-2147483646), cs)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ct {
		goto y
	}
	bv = ct + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		cv = bv
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto y
	}
	cv = cu
bb:
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if E == 0 {
		h = c
		i = 0
		j = cs
		k = 98
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		d = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
	if am == 1073741823 {
		d = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	if am != 0 {
		d = E
		goto d
	}
	bw = E
	goto Z
z:
	if a7 != 0 {
		goto bc
	}
	h = c
	i = d
	j = a6
	k = a8
	goto a
b:
	eY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eY {
		goto ab
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eZ
	if eZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	a6 = G
	a7 = H
	a8 = I
	goto z
e:
	ie = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[131])))
	ig = *(*int32)(unsafe.Add(a, uint32(o)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if em == 0 {
		goto bd
	}
	ih = m.T0[em].(func(*base.Module, int32, int32) int32)(m, o, el)
	a = m.M
	u = ih
be:
	if u != 0 {
		goto bf
	}
	h = c
	i = d
	j = g
	k = 117
	goto a
ac:
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dl {
		goto ad
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dm
	if dm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if dk == 0 {
		goto p
	}
	dn = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[132])))
	bF = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[133])))
	gY = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bF, gY)
	a = m.M
	if ar == 0 {
		goto bg
	}
	do = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < do {
		A = ar
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = do + 1
	A = ar
ae:
	g4 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[134])))
	g5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if ds == 0 {
		goto bh
	}
	g6 = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, A, dr)
	a = m.M
	B = g6
bi:
	g8 = m.G5
	if B != 0 {
		goto bj
	}
	ba = c
	bb = g8
	bc = 0
	bd = A
	be = 101
	goto R
a6:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+87)))
	if gg&16 == 0 {
		goto bk
	}
	cB = 0
	aR = m.Env.PySet_New(m, cB)
	a = m.M
	if aR != 0 {
		goto bl
	}
	h = c
	i = d
	j = cB
	k = 109
	goto a
a7:
	ga = m.Env.PyObject_GetAttr(m, n, cx)
	a = m.M
	r = ga
	goto a8
a9:
	gc = m.G22
	if r == gc {
		goto af
	}
	gd = m.G21
	if r == gd {
		goto af
	}
	ge = m.G5
	if r != ge {
		goto bm
	}
af:
	gf = m.G22
	dk = base.B2i32(r == gf)
	goto ac
bm:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cz <= cA {
		dk = cA
		goto ac
	}
	G = cz
	y = r
	H = 0
	I = 100
	goto b
bk:
	gi = m.G53
	if bx == gi {
		goto A
	}
	gj = m.G53
	gk = m.Env.PyType_IsSubtype(m, bx, gj)
	a = m.M
	if gk != 0 {
		goto A
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = m.G40
	if cD == gl {
		goto A
	}
	gm = m.G40
	gn = m.Env.PyType_IsSubtype(m, cD, gm)
	a = m.M
	if gn == 0 {
		goto bn
	}
A:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
	g = d
	goto e
bl:
	cC = 0
	gh = m.Env.PySet_Add(m, aR, d)
	a = m.M
	if cC <= gh {
		g = aR
		goto e
	}
	O = c
	P = aR
	Q = 0
	R = 109
	S = cC
	T = d
	goto n
bn:
	cF = 112
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[135])))
	F = Fn10268(m, gq)
	a = m.M
	if F == 0 {
		h = c
		i = d
		j = 0
		k = cF
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gs = m.G27
	if gr == gs {
		goto bo
	}
	an = F
	bA = 0
	cK = b + 116
	cL = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA
	v = Fn10267(m, an, cK, cL)
	a = m.M
	Fn10253(m, bA)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ag:
	ao = 0
	if v == ao {
		h = c
		i = d
		j = ao
		k = cF
		goto a
	}
	gt = m.G22
	if v == gt {
		goto ah
	}
	gu = m.G21
	if v == gu {
		goto ah
	}
	gv = m.G5
	if v != gv {
		goto bq
	}
ah:
	gw = m.G22
	cQ = base.B2i32(v == gw)
br:
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto ai
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cS
	if cS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	if cQ == 0 {
		goto bs
	}
	cT = m.Env.PySequence_List(m, d)
	a = m.M
	if cT != 0 {
		g = cT
		goto e
	}
	h = c
	i = d
	j = ao
	k = 113
	goto a
bo:
	by = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cG {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cG + 1
bt:
	cH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cH {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cH + 1
bu:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	an = by
	bA = bz
	cK = b + 112
	cL = 2
	goto bp
bq:
	cO = 0
	cP = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cO <= cP {
		cQ = cP
		goto br
	}
	a6 = cO
	a7 = v
	a8 = 112
	goto z
bs:
	gx = m.G1
	cU = 115
	aS = m.Env.PyObject_Repr(m, d)
	a = m.M
	if aS == 0 {
		h = c
		i = d
		j = ao
		k = cU
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[136])))
	gz = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gA = m.G26
	if gz == gA {
		s = aS
		goto bv
	}
	cV = Fn10396(m, aS, gy)
	a = m.M
	if cV == 0 {
		h = c
		i = d
		j = ao
		k = cU
		goto a
	}
	s = cV
bv:
	aT = 115
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[137])))
	ad = Fn10268(m, gC)
	a = m.M
	if ad == 0 {
		cW = 0
		aB = c
		aC = d
		aD = cW
		aE = cW
		aF = aT
		aG = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	p = Fn10267(m, ad, b+116, -2147483647)
	a = m.M
	if p == aU {
		aB = c
		aC = d
		aD = aU
		aE = ad
		aF = aT
		aG = s
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		goto ak
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY
	if cY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gD = m.G26
	if bB != gD {
		goto bw
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if cZ <= 1073741823 {
		goto bx
	}
	w = p
B:
	bD = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	gT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c5 = 25
	c6 = 31
	c7 = 2
	c8 = 7
	ap = Fn10397(m, b+112, 5, gT+gU+53, c4<<(uint(c5)%32)>>(uint(c6)%32)+int32(uint32(c4)>>(uint(c7)%32))&c8|(c3<<(uint(c5)%32)>>(uint(c6)%32)+int32(uint32(c3)>>(uint(c7)%32))&c8))
	a = m.M
	if ap == 0 {
		aB = c
		aC = d
		aD = aU
		aE = w
		aF = aT
		aG = s
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto al
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	aq = Fn10267(m, gW, b+108, -2147483647)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = df
	if df != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	dg = 115
	if aq == 0 {
		h = c
		i = d
		j = dd
		k = dg
		goto a
	}
	aX = 0
	Fn10314(m, aq, aX, aX, aX)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dh {
		h = c
		i = d
		j = aX
		k = dg
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = di
	dj = 115
	bE = 0
	if di == bE {
		e8 = c
		e9 = d
		fa = bE
		fb = aq
		fc = dj
		goto Q
	}
	h = c
	i = d
	j = bE
	k = dj
	goto a
ao:
	if 1073741823 < bC {
		w = aW
		goto B
	}
	c2 = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		w = aW
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = aW
	goto B
bw:
	gE = m.G24
	if bB != gE {
		goto by
	}
	gF = m.G24
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+44))
	gH = m.T0[gG].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aV = gH
ap:
	if aV != 0 {
		goto bz
	}
	c1 = 0
	bL = c
	bM = d
	bN = c1
	bO = p
	bP = c1
	bQ = aT
	a9 = s
	goto S
bx:
	c0 = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	bC = c0
	aW = p
	goto ao
by:
	gI = m.G25
	if bB == gI {
		gJ = m.G25
		gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
		gL = m.T0[gK].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		aV = gL
		goto ap
	}
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[136])))
	gO = m.Env.PyObject_Format(m, p, gN)
	a = m.M
	aV = gO
	goto ap
bz:
	gP = *(*int32)(unsafe.Add(a, uint32(p)))
	bC = gP
	aW = aV
	goto ao
p:
	hg = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[141])))
	hh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dI == 0 {
		goto bA
	}
	hi = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, o, dH)
	a = m.M
	e = hi
bB:
	hk = m.G5
	if e != 0 {
		goto bC
	}
	h = c
	i = hk
	j = 0
	k = 107
	goto a
bg:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto aq
	}
	gZ = m.G13
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.G5
	g2 = m.Env.PyErr_GivenExceptionMatches(m, dp, g0)
	a = m.M
	if g2 != 0 {
		goto bD
	}
	h = c
	i = g1
	j = 0
	k = 101
	goto a
aq:
	g3 = m.G5
	dq = Fn10282(m, bF)
	a = m.M
	if dq != 0 {
		A = dq
		goto ae
	}
	h = c
	i = g3
	j = 0
	k = 101
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bh:
	g7 = m.Env.PyObject_GetAttr(m, A, dr)
	a = m.M
	B = g7
	goto bi
bj:
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ha = m.G27
	if g9 == ha {
		goto bE
	}
	as = B
	ae = 0
	dz = b + 116
	dA = -2147483646
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	hb = m.G72
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hc
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = he
	aY = Fn10267(m, as, dz, dA)
	a = m.M
	if ae == 0 {
		goto C
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dB {
		goto C
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dC
	if dC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	dD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	hf = m.G5
	if aY != 0 {
		goto bG
	}
	h = c
	i = hf
	j = 0
	k = 101
	goto a
bE:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dv {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dv + 1
bH:
	dw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dw {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dw + 1
bI:
	dx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
at:
	as = bG
	ae = bH
	dz = b + 112
	dA = 3
	goto bF
bG:
	dF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto p
bA:
	hj = m.Env.PyObject_GetAttr(m, o, dH)
	a = m.M
	e = hj
	goto bB
bC:
	hl = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[124])))
	hm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dK == 0 {
		goto bJ
	}
	hn = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, n, dJ)
	a = m.M
	f = hn
bK:
	af = 107
	ag = 0
	if f != 0 {
		goto bL
	}
	G = ag
	y = e
	H = 0
	I = af
	goto b
bJ:
	ho = m.Env.PyObject_GetAttr(m, n, dJ)
	a = m.M
	f = ho
	goto bK
bL:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hp = m.G25
	if dL != hp {
		goto bM
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hq = m.G25
	if aZ != hq {
		goto bN
	}
	iN = *(*float64)(unsafe.Add(a, uint32(f)+8))
	iO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hr = m.Env.PyFloat_FromDouble(m, base.F64_add(iN, iO))
	a = m.M
	x = hr
c:
	if x == 0 {
		G = ag
		y = e
		H = f
		I = af
		goto b
	}
	a0 = x
D:
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = ia
	a2 = a0
bO:
	if 1073741823 < bJ {
		t = a2
		goto i
	}
	ee = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		t = a2
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = a2
i:
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ef {
		goto au
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eg
	if eg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	ib = m.G5
	eh = 0
	ah = m.Env.PySet_New(m, eh)
	a = m.M
	if ah != 0 {
		goto bP
	}
	aB = c
	aC = ib
	aD = eh
	aE = 0
	aF = 107
	aG = t
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	bJ = a1
	a2 = e
	goto bO
bM:
	hL = m.G24
	if dL != hL {
		goto bQ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hM = m.G24
	if bI != hM {
		goto bR
	}
	dW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dW) {
		goto bS
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dX = hN * (1 - dW&3)
	if dX != 0 {
		goto bT
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	if dY < 1073741824 {
		d8 = dY
		goto av
	}
	a0 = f
	goto D
bN:
	hs = m.G24
	if aZ != hs {
		goto bU
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dM) {
		goto bV
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dN = ht * (1 - dM&3)
	if dN != 0 {
		goto bW
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	if dO <= 1073741823 {
		goto bX
	}
	t = e
	goto i
bU:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+87)))
	if hw&1 == 0 {
		goto F
	}
	hx = m.G25
	dP = *(*int32)(unsafe.Add(a, uint32(hx)+48))
	if dP == 0 {
		goto F
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if dQ == 0 {
		goto F
	}
	hy = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	x = hy
	goto c
G:
	iP = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hv = m.Env.PyFloat_FromDouble(m, base.F64_add(bS, iP))
	a = m.M
	x = hv
	goto c
bW:
	bS = base.F64_convert_i32_s(dN)
	goto G
bV:
	fu = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(fu, float64(-1)) != 0 {
		bS = fu
		goto G
	}
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		bS = float64(-1)
		goto G
	}
	G = ag
	y = e
	H = f
	I = af
	goto b
bX:
	a1 = dO + 1
	goto E
F:
	dR = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	if dR == 0 {
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if dS == 0 {
		goto q
	}
	hz = m.G32
	dT = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hz != dT {
		x = dT
		goto c
	}
	hA = m.G32
	dU = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < dU {
		goto q
	}
	hB = m.G32
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = dV
	if dV != 0 {
		goto q
	}
	hC = m.G32
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	hD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hE
	hH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	hI = m.G10
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, hH+122549, b)
	a = m.M
	G = ag
	y = e
	H = f
	I = af
	goto b
bQ:
	h9 = m.Env.PyNumber_Add(m, e, f)
	a = m.M
	x = h9
	goto c
H:
	d9 = *(*int32)(unsafe.Add(a, uint32(bI)+48))
	if d9 == 0 {
		goto r
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ea == 0 {
		goto r
	}
	hX = m.G32
	eb = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hX != eb {
		x = eb
		goto c
	}
	hY = m.G32
	ec = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < ec {
		goto r
	}
	hZ = m.G32
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ed
	if ed != 0 {
		goto r
	}
	h0 = m.G32
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h2
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 112
	h6 = m.G10
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, h5+122549, b+16)
	a = m.M
	G = ag
	y = e
	H = f
	I = af
	goto b
I:
	iQ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hW = m.Env.PyFloat_FromDouble(m, base.F64_add(bT, iQ))
	a = m.M
	x = hW
	goto c
bY:
	bT = base.F64_convert_i32_s(d6)
	goto I
bZ:
	fv = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(fv, float64(-1)) != 0 {
		bT = fv
		goto I
	}
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		bT = float64(-1)
		goto I
	}
	G = ag
	y = e
	H = f
	I = af
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(f))) = d8 + 1
	a0 = f
	goto D
bR:
	hT = m.G25
	if bI != hT {
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(d5) {
		goto bZ
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d6 = hU * (1 - d5&3)
	if d6 != 0 {
		goto bY
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= d7 {
		a0 = f
		goto D
	}
	d8 = d7
	goto av
aw:
	hR = m.G24
	d3 = *(*int32)(unsafe.Add(a, uint32(hR)+48))
	if d3 == 0 {
		goto H
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d4 == 0 {
		goto H
	}
	hS = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	x = hS
	goto c
bS:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if hQ&1 == 0 {
		goto aw
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d2 <= 1073741823 {
		goto b0
	}
	t = e
	goto i
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dZ) {
		goto aw
	}
	hO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = hO * (1 - dZ&3)
	if d0 != 0 {
		goto b1
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d1 <= 1073741823 {
		goto b2
	}
	t = e
	goto i
b1:
	hP = m.Env.PyLong_FromSsize_t(m, d0+dX)
	a = m.M
	x = hP
	goto c
b2:
	a1 = d1 + 1
	goto E
b0:
	a1 = d2 + 1
	goto E
bP:
	ei = 0
	ic = m.Env.PySet_Add(m, ah, t)
	a = m.M
	id = m.G5
	if !(ei <= ic) {
		O = c
		P = ah
		Q = ei
		R = 107
		S = t
		T = id
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		g = ah
		goto e
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		g = ah
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = ah
	goto e
bd:
	ii = m.Env.PyObject_GetAttr(m, o, el)
	a = m.M
	u = ii
	goto be
bf:
	ij = m.G22
	if u == ij {
		goto ax
	}
	ik = m.G21
	if u == ik {
		goto ax
	}
	il = m.G5
	if u != il {
		goto b3
	}
ax:
	im = m.G22
	eo = base.B2i32(u == im)
b4:
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto ay
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	if eo == 0 {
		goto b5
	}
	C = g
J:
	iy = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[128])))
	iz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if eN == 0 {
		goto b6
	}
	iA = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, n, eM)
	a = m.M
	D = iA
b7:
	if D != 0 {
		goto b8
	}
	h = c
	i = d
	j = C
	k = 119
	goto a
b3:
	en = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= en {
		eo = en
		goto b4
	}
	a6 = g
	a7 = u
	a8 = 117
	goto z
b5:
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < er {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = er + 1
b9:
	es = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[143])))
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[144])))
	if et < 1 {
		goto az
	}
	in = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if in != 28 {
		goto az
	}
	eu = m.G1
	ev = et + -1
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[144]))) = ev
	K = *(*int32)(unsafe.Add(a, uint32(eu+999316+ev<<2)+1360))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 0
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = bR
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(K))) = bR
	io = m.Env.PyObject_Init(m, K, a3)
	a = m.M
	m.Env.PyObject_GC_Track(m, K)
	a = m.M
	L = K
ca:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	eA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eA {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eA + 1
cb:
	iq = m.G2
	at = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[145])))
	is = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[146])))
	it = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[147])))
	iu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[148])))
	iv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[149])))
	au = Fn10399(m, ir, iq+5650, is, L, it, iu, iv)
	a = m.M
	if au == 0 {
		av = L
		goto K
	}
	eB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eB {
		goto aA
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eC
	if eC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	a4 = m.Env.PyObject_VectorcallMethod(m, ix, b+112, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eD {
		goto aB
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eE
	if eE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	if a4 == 0 {
		h = c
		i = d
		j = g
		k = 118
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eK {
		C = a4
		goto J
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eL
	if eL != 0 {
		C = a4
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	C = a4
	goto J
K:
	a5 = 118
	eH = m.G1
	Fn10279(m, eH+34079, a5, eH+1946)
	a = m.M
	bK = 0
	eI = *(*int32)(unsafe.Add(a, uint32(av)))
	if eI <= 1073741823 {
		goto cc
	}
	U = c
	V = d
	W = g
	X = g
	Y = bK
	Z = a5
	goto g
az:
	ip = *(*int32)(unsafe.Add(a, uint32(a3)+152))
	ew = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, a3, 0)
	a = m.M
	if ew != 0 {
		L = ew
		goto ca
	}
	ex = m.G5
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < ey {
		av = ex
		goto K
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey + 1
	av = ez
	goto K
cc:
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eJ
	if eJ != 0 {
		U = c
		V = d
		W = g
		X = g
		Y = bK
		Z = a5
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	U = c
	V = d
	W = g
	X = g
	Y = bK
	Z = a5
	goto g
b6:
	iB = m.Env.PyObject_GetAttr(m, n, eM)
	a = m.M
	D = iB
	goto b7
b8:
	iC = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[129])))
	iD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if eP == 0 {
		goto cd
	}
	iE = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, D, eO)
	a = m.M
	N = iE
ce:
	if N != 0 {
		goto cf
	}
	O = c
	P = D
	Q = C
	R = 119
	S = 0
	T = d
	goto n
cd:
	iF = m.Env.PyObject_GetAttr(m, D, eO)
	a = m.M
	N = iF
	goto ce
cf:
	eQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eQ {
		goto aD
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eR
	if eR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	eS = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[151])))
	iI = m.Env.PyObject_SetItem(m, N, iH, C)
	a = m.M
	if !(eS <= iI) {
		G = C
		y = N
		H = eS
		I = 119
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto aE
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aE:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		ai = c
		aj = d
		ak = eV
		al = C
		goto N
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	ai = c
	aj = d
	ak = eX
	al = C
	goto N
bc:
	O = c
	P = a7
	Q = a6
	R = a8
	S = 0
	T = d
	goto n
aO:
	aB = aw
	aC = aA
	aD = ax
	aE = 0
	aF = ay
	aG = az
	goto h
}
func Fn11335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fe, b, bN, ff, ay, bO, a4, bP, a5, bQ, a6, fg, fh, a7, bR, a8 int32
	var bS, az, fi, fj, fk, a9, fl, fm, bT, ba, bb, bU, fn, bV, bW, bc int32
	var R, S, fo, fp, fq, fr, bX, e, d, o, bY, bd, fs, ft, bZ, fu int32
	var b0, fv, fw, v, fx, b1, fy, b2, fz, fA, c, b3, b4, b5, fB, b6 int32
	var fC, b7, fD, ad, fE, fF, be, fG, fH, fI, fJ, b8, fK, fL, b9, g int32
	var ca, cb, cc, cd, ce, cf, fM, fN, fO, fP, fQ, cg, fR, fS, bf, bg int32
	var fT, bh, ch, T, fU, ci, fV, cj, fW, fX, ck, fY, fZ, f0, f1, cl int32
	var bi, cm, cn, co, cp, f2, cq, f3, cr, f4, f5, w, f6, cs, f7, ct int32
	var f8, f9, p, cu, cv, ga, gb, gc, gd, cw, cx, cy, cz, cA, cB, ge int32
	var gf, cC, bj, cD, cE, ae, gg, bk, G, gh, cF, bl, cG, bm, cH, gi int32
	var H, I, J, U, gj, aA, cI, cJ, cK, cL, cM, cN, V, bn, cO, gk int32
	var cP, gl, gm, gn, gp, gq, cQ, W, cR, gr, gs, E, gt, gu, af, ag int32
	var cS, cT, bo, bp, cU, cV, K, aB, aC, ah, cW, ai, cX, cY, cZ, c0 int32
	var c1, aD, c2, c3, gv, gw, gx, gy, gz, gA, X, gB, gC, bq, c4, c5 int32
	var c6, c7, aE, aF, aG, c8, c9, br, da, gD, x, gE, gF, gG, gH, gI int32
	var bs, db, dc, dd, gJ, de, gK, aj, gL, gM, bt, gN, gO, gP, gQ, df int32
	var gR, y, gS, gT, gU, gV, gW, bu, dg, dh, di, gX, dj, gY, ak, gZ int32
	var g0, bv, g1, g2, g3, dk, g4, z, g5, g6, g7, g8, g9, bw, dl, dm int32
	var dn, ha, hb, al, do, dp, dq, hc, dr, ds, hd, bx, he, am, dt, du int32
	var hf, hg, hh, by, hi, bz, hj, L, hk, dv, hl, dw, hm, hn, A, ho int32
	var dx, dy, hp, hq, bA, bB, dz, dA, dB, dC, dD, Y, an, dE, hr, hs int32
	var ht, hu, dF, hv, dG, dH, dI, dJ, aH, hw, dK, dL, dM, hx, hy, hz int32
	var hA, dN, dO, hB, dP, hC, hD, dQ, hE, hF, dR, hG, bC, hH, dS, hI int32
	var hJ, hK, dT, dU, dV, hL, f, Z, hM, ao, hN, hO, bD, hP, hQ, hR int32
	var hS, dW, B, hT, hU, hV, hW, hX, bE, dX, dY, dZ, d0, hY, ap, hZ int32
	var h0, bF, h1, h2, h3, h4, d1, C, h5, h6, h7, h8, h9, bG, d2, d3 int32
	var d4, d5, d6, ia, ib, d7, ic, d8, id, d9, ie, ea, eb, ig, ec, ih int32
	var ed, ii, ee, ef, eg, q, eh, ij, ei, ik, ej, il, im, N, in, ek int32
	var io, el, ip, iq, O, ir, F, em, is, it, bH, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, aI, ex, ey, ez, eA, eB, r, s, t, u, eC int32
	var h, i, j, k, l, n, aJ, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, aq, eO, eP, aK, eQ, eR, eS, eT, aL, eU, eV, eW, bI, bJ int32
	var bK, bL, bM, aM, aN, aO, aP, aQ, aR, eX, eY, ar, as, at, au, P int32
	var eZ, e0, aS, aT, aU, aV, e1, e2, aa, ab, ac, aW, aX, aY, e3, e4 int32
	var D, Q, aZ, e5, e6, a0, e7, e8, av, a1, iu, iv, iw, a2, e9, fa int32
	var a3, fb, fc, fd, aw, ax int32
	var ix int64
	_, _ = fk, iw
	fe = m.G0
	b = fe - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bN = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ff
	ix = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto K
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto g
	}
	if ay == 0 {
		goto K
	}
	bO = l1 + l2<<2
	switch l2 {
	case 0:
		goto aG
	case 1:
		goto L
	case 2:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 60077
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 27185
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, az+122245, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a3 == 0 {
		goto t
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fb {
		goto t
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fc
	if fc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	fd = m.G1
	Fn11121(m, fd+60011, 705, fd+2982)
	a = m.M
	aw = b
	ax = 0
i:
	m.G0 = aw + 128
	return ax
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a2 == 0 {
		goto h
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e9 {
		goto h
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fa
	if fa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 60077
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 27185
	iu = m.G10
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, a1+122245, b+32)
	a = m.M
	goto g
aJ:
	av = R + 2
	goto e
aK:
	av = R + 3
	goto e
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
aL:
	bd = 0
	fs = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	switch fs + 1 {
	case 0:
		h = d
		i = bd
		j = o
		k = bd
		l = bd
		n = 707
		goto a
	case 1:
		goto aM
	default:
	}
	ft = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[154])))
	fu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if b0 == 0 {
		goto aN
	}
	fv = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, e, bZ)
	a = m.M
	v = fv
aO:
	if v != 0 {
		goto aP
	}
	r = d
	s = 0
	t = o
	u = 708
b:
	eC = 0
	h = r
	i = s
	j = t
	k = eC
	l = eC
	n = u
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
u:
	eF = h
	eG = j
	eH = k
	eI = l
	eJ = n
	eK = i
aQ:
	eL = eF
	eM = eG
	eN = eH
	aq = eI
	eO = eJ
	eP = eK
aR:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto v
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eQ {
		goto v
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eR
	if eR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if aq == 0 {
		goto w
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eS {
		goto w
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eT
	if eT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto x
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eU {
		goto x
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eV
	if eV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
x:
	eW = m.G1
	Fn11121(m, eW+60011, eO, eW+2982)
	a = m.M
	bI = eL
	bJ = eM
	bK = eN
	bL = 0
	bM = eP
aS:
	if bJ == 0 {
		ar = bI
		as = b
		at = bK
		au = bL
		P = bM
		goto y
	}
	aM = bI
	aN = bJ
	aO = b
	aP = bK
	aQ = bL
	aR = bM
aT:
	eX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eX {
		ar = aM
		as = aO
		at = aP
		au = aQ
		P = aR
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY
	if eY != 0 {
		ar = aM
		as = aO
		at = aP
		au = aQ
		P = aR
		goto y
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ar = aM
	as = aO
	at = aP
	au = aQ
	P = aR
y:
	if P == 0 {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	if at == 0 {
		aa = ar
		ab = as
		ac = au
		goto k
	}
	aS = ar
	aT = as
	aU = at
	aV = au
aU:
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e1 {
		aa = aS
		ab = aT
		ac = aV
		goto k
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e2
	if e2 != 0 {
		aa = aS
		ab = aT
		ac = aV
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aa = aS
	ab = aT
	ac = aV
k:
	if aa == 0 {
		D = ab
		Q = ac
		goto A
	}
	aW = aa
	aX = ab
	aY = ac
aV:
	e3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e3 {
		D = aX
		Q = aY
		goto A
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e4
	if e4 != 0 {
		D = aX
		Q = aY
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	D = aX
	Q = aY
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+56))
	if aZ == 0 {
		goto B
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e5 {
		goto B
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e6
	if e6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+60))
	if a0 == 0 {
		aw = D
		ax = Q
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e7 {
		aw = D
		ax = Q
		goto i
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e8
	if e8 != 0 {
		aw = D
		ax = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aw = D
	ax = Q
	goto i
M:
	bT = (2 - l2) & 3
	if bT == 0 {
		bc = l2
		goto aW
	}
	ba = l2
	bb = b + 56 + l2<<2
	bU = bT
aX:
	fn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fn == 0 {
		av = ba
		goto e
	}
	bV = ba + 1
	bW = bU + -1
	if bW != 0 {
		ba = bV
		bb = bb + 4
		bU = bW
		goto aX
	}
	bc = bV
aW:
	if uint32(l2+1) < 3 {
		goto j
	}
	R = bc
	S = b + 56 + bc<<2
aY:
	fo = *(*int32)(unsafe.Add(a, uint32(S)))
	if fo == 0 {
		av = R
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if fp != 0 {
		goto aZ
	}
	av = R + 1
	goto e
aG:
	a9 = 0
	fl = m.G1
	fm = Fn11252(m, l3, bO, b+64, a9, b+56, l2, ay, fl+60077, a9)
	a = m.M
	if fm < a9 {
		goto g
	}
	goto M
K:
	if l2 != 2 {
		goto aI
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bR {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bR + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bS {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bS + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	goto j
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bQ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bQ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = 0
	fg = m.G1
	fh = Fn11252(m, l3, bO, b+64, a6, b+56, l2, ay, fg+60077, a6)
	a = m.M
	if fh < a6 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto M
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bP + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	goto L
aZ:
	fq = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if fq == 0 {
		goto aJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if fr == 0 {
		goto aK
	}
	bX = R + 4
	if bX != 2 {
		R = bX
		S = S + 16
		goto aY
	}
	goto j
N:
	eA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eA {
		goto O
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eB
	if eB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
O:
	h = d
	i = ez
	j = c
	k = 0
	l = ex
	n = ey
	goto a
d:
	hM = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[155])))
	hN = m.G5
	if ao != hN {
		goto a4
	}
	hO = m.G5
	if c != hO {
		goto l
	}
C:
	ig = m.G21
	ec = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < ec {
		goto a5
	}
	ih = m.G21
	*(*int32)(unsafe.Add(a, uint32(ih))) = ec + 1
a5:
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	ii = m.G21
	if 1073741823 < ed {
		q = ii
		goto f
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ee
	ef = m.G21
	if ee != 0 {
		q = ef
		goto f
	}
	eg = ef
a6:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = eg
f:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
a7:
	ij = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[156])))
	ik = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if ej == 0 {
		goto a8
	}
	il = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, d, ei)
	a = m.M
	N = il
a9:
	if N != 0 {
		goto ba
	}
	h = d
	i = q
	j = c
	k = 0
	l = d
	n = 729
	goto a
c:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto P
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hL = m.G5
	f = hL
	Z = 1
	goto d
Q:
	if de == 0 {
		goto c
	}
	gK = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[155])))
	gL = m.G5
	if aj != gL {
		goto bb
	}
	gM = m.G5
	if c == gM {
		goto c
	}
D:
	df = 711
	gR = m.G5
	y = m.Env.PyObject_RichCompare(m, c, aj, int32(3))
	a = m.M
	if y == 0 {
		r = d
		s = gR
		t = c
		u = df
		goto b
	}
	gS = m.G22
	if y == gS {
		goto R
	}
	gT = m.G21
	if y == gT {
		goto R
	}
	gU = m.G5
	if y != gU {
		goto bc
	}
R:
	gV = m.G22
	bu = base.B2i32(y == gV)
bd:
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dg {
		goto S
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	if dh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	di = 0
	gX = m.G5
	if di <= bu {
		dj = bu
		goto T
	}
	h = d
	i = gX
	j = c
	k = di
	l = 0
	n = df
	goto a
m:
	da = 711
	gD = m.G5
	x = m.Env.PyObject_RichCompare(m, c, ad, int32(3))
	a = m.M
	if x == 0 {
		r = d
		s = gD
		t = c
		u = da
		goto b
	}
	gE = m.G22
	if x == gE {
		goto U
	}
	gF = m.G21
	if x == gF {
		goto U
	}
	gG = m.G5
	if x != gG {
		goto be
	}
U:
	gH = m.G22
	bs = base.B2i32(x == gH)
bf:
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < db {
		goto V
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dc
	if dc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	dd = 0
	gJ = m.G5
	if dd <= bs {
		de = bs
		goto Q
	}
	h = d
	i = gJ
	j = c
	k = dd
	l = 0
	n = da
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	b9 = 0
	g = m.Env.PyObject_VectorcallMethod(m, fL, b+64, int32(-2147483646), b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if g != 0 {
		goto bh
	}
	r = d
	s = 0
	t = b9
	u = 731
	goto b
aN:
	fw = m.Env.PyObject_GetAttr(m, e, bZ)
	a = m.M
	v = fw
	goto aO
aP:
	fx = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[158])))
	fy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if b2 == 0 {
		goto bi
	}
	fz = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, v, b1)
	a = m.M
	c = fz
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto bk
	}
	b3 = 0
	aI = v
	ex = b3
	ey = 708
	ez = b3
	goto N
bi:
	fA = m.Env.PyObject_GetAttr(m, v, b1)
	a = m.M
	c = fA
	goto bj
bk:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	fB = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < b6 {
		goto bl
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = b6 + 1
bl:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	fD = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[159])))
	fE = m.G5
	if ad != fE {
		goto bn
	}
	fF = m.G5
	if c != fF {
		goto m
	}
	goto c
bn:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = m.G25
	if be == fG {
		goto m
	}
	fH = m.G24
	if be != fH {
		goto bo
	}
	if c == ad {
		goto c
	}
	goto m
bo:
	fI = m.G26
	if be != fI {
		goto m
	}
	if c == ad {
		goto c
	}
	fJ = m.Env.PyUnicode_Equal(m, c, ad)
	a = m.M
	de = base.B2i32(fJ == 0)
	goto Q
bh:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto Y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+87)))
	if fM&32 == ce {
		goto bp
	}
	fN = m.G5
	if g != fN {
		goto bq
	}
	fO = m.G1
	fP = m.G10
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	m.Env.PyErr_SetString(m, fQ, fO+61584)
	a = m.M
	cg = 0
	fR = m.G5
	r = fR
	s = cg
	t = cg
	u = 734
	goto b
Z:
	br = 0
	eL = g
	eM = br
	eN = br
	aq = c8
	eO = c9
	eP = br
	goto aR
n:
	r = g
	s = 0
	t = aF
	u = aG
	goto b
o:
	aF = 0
	aG = aE
	goto n
bp:
	f2 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[154])))
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cr == 0 {
		goto br
	}
	f4 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, e, cq)
	a = m.M
	w = f4
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	if w != 0 {
		goto bt
	}
	aE = 735
	goto o
bq:
	fS = m.G9
	if cf != fS {
		goto bu
	}
	bf = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	if bf != 0 {
		T = bf
		goto aa
	}
	ch = 0
bv:
	c8 = ch
	c9 = 734
	goto Z
aa:
	fU = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[160])))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fV)+64))
	if cj == 0 {
		goto bw
	}
	fW = m.G1
	fX = m.Env.Py_EnterRecursiveCall(m, fW+12537)
	a = m.M
	if fX != 0 {
		goto ab
	}
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, e, ci, T)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		cm = ck
		goto ac
	}
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY != 0 {
		goto ab
	}
	fZ = m.G1
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetString(m, f1, fZ+50997)
	a = m.M
ab:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	aF = cl
	aG = 734
	goto n
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	fT = m.G9
	bh = Fn11107(m, fT, b+68, -2147483647, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	if bh != 0 {
		T = bh
		goto aa
	}
	ch = bg
	goto bv
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	aa = g
	ab = b
	ac = cm
	goto k
bw:
	bi = m.Env.PyObject_Call(m, e, ci, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	if bi != 0 {
		cm = bi
		goto ac
	}
	aE = 734
	goto o
br:
	f5 = m.Env.PyObject_GetAttr(m, e, cq)
	a = m.M
	w = f5
	goto bs
bt:
	f6 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[161])))
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if ct == 0 {
		goto bx
	}
	f8 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, w, cs)
	a = m.M
	p = f8
by:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	if p != 0 {
		goto bz
	}
	c8 = 0
	c9 = 735
	goto Z
bx:
	f9 = m.Env.PyObject_GetAttr(m, w, cs)
	a = m.M
	p = f9
	goto by
bz:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ga = m.G22
	if p == ga {
		goto af
	}
	gb = m.G21
	if p == gb {
		goto af
	}
	gc = m.G5
	if p != gc {
		goto bA
	}
af:
	gd = m.G22
	cy = base.B2i32(p == gd)
bB:
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto ag
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	if cy == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cB + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	cC = 0
	bj = m.Env.PyObject_VectorcallMethod(m, gf, b+64, int32(-2147483646), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto ah
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bj != 0 {
		goto bE
	}
	aF = cC
	aG = 736
	goto n
bA:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cw <= cx {
		cy = cx
		goto bB
	}
	aF = cw
	aG = 735
	goto n
bC:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bk = gg
bF:
	G = *(*int32)(unsafe.Add(a, uint32(bk)))
	if G == 0 {
		goto bG
	}
	gh = m.G5
	if G != gh {
		goto bH
	}
bG:
	cF = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if cF != 0 {
		bk = cF
		goto bF
	}
	bl = 0
	H = bl
	I = bl
	J = bl
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	gj = m.G9
	aA = Fn11107(m, gj, b+68, -2147483647, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	if aA == U {
		goto bJ
	}
	if I == 0 {
		goto E
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if H == 0 {
		goto F
	}
	cK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cK {
		goto F
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cL
	if cL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	if J == 0 {
		goto G
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	V = m.Env.PyDict_Copy(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	if V != 0 {
		goto bK
	}
bL:
	c7 = 0
	h = g
	i = c7
	j = 0
	k = aA
	l = c7
	n = 742
	goto a
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aW = g
	aX = b
	aY = bj
	goto aV
bH:
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cG {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cG + 1
bM:
	bm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cH {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cH + 1
bN:
	gi = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	I = bm
	J = gi
	goto bI
bK:
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[160])))
	bq = Fn11157(m, e, gC, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	if bq == 0 {
		goto bL
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c4 {
		goto ai
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c5
	if c5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c6
	aS = g
	aT = b
	aU = aA
	aV = bq
	goto aU
bJ:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if cO == bn {
		cP = U
		goto bO
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = gk
bO:
	gl = m.G17
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.G10
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = Fn11158(m, cP, gp, gm)
	a = m.M
	if gq == 0 {
		Fn11307(m, ae, I, H, J)
		a = m.M
		aE = 739
		goto o
	}
	cQ = m.G1
	Fn11121(m, cQ+60011, 739, cQ+2982)
	a = m.M
	Fn11293(m, ae, b+124, b+116, b+120)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cR {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cR + 1
bP:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[163])))
	E = Fn11106(m, gs)
	a = m.M
	if E == 0 {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gu = m.G27
	if gt == gu {
		goto bQ
	}
	K = E
	aB = b + 68
	aC = -2147483648
	ah = 0
H:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = Fn11107(m, K, aB, aC, cW)
	a = m.M
	Fn11087(m, ah)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	if ai == 0 {
		goto p
	}
	cZ = 0
	Fn11156(m, ai, cZ, cZ, W)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c0 {
		goto p
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn11306(m, aD, b+100, b+96, b+92)
	a = m.M
	Fn11293(m, aD, b+112, b+108, b+104)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11307(m, aD, gv, gw, gx)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11146(m, aD, gy, gz, gA)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	Fn11307(m, ae, I, H, J)
	a = m.M
	aE = 741
	goto o
bQ:
	af = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS + 1
bR:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cT + 1
bS:
	bo = 1
	bp = b + 64
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cU {
		K = af
		aB = bp
		aC = bo
		ah = ag
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cV
	if cV != 0 {
		K = af
		aB = bp
		aC = bo
		ah = ag
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	K = af
	aB = bp
	aC = bo
	ah = ag
	goto H
be:
	gI = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bs = gI
	goto bf
T:
	if dj == 0 {
		goto c
	}
	gY = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[164])))
	gZ = m.G5
	if ak != gZ {
		goto bT
	}
	g0 = m.G5
	if c != g0 {
		goto q
	}
	al = 0
r:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto al
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dq
	hc = m.G5
	dr = 1
	if al == dq {
		f = hc
		Z = dr
		goto d
	}
	ds = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[165])))
	bx = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[166])))
	he = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hd, bx, he)
	a = m.M
	if am == 0 {
		goto bU
	}
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dt {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dt + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	L = am
bW:
	hk = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[167])))
	hl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dw == 0 {
		goto bX
	}
	hm = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, L, dv)
	a = m.M
	A = hm
bY:
	ho = m.G5
	if A == 0 {
		dT = ho
		goto am
	}
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dx {
		goto an
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	if dy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hq = m.G27
	if hp == hq {
		goto bZ
	}
	dD = b + 68
	Y = 0
	an = A
	dE = -2147483646
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	hr = m.G65
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hs
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hu
	dF = 0
	hv = Fn11107(m, an, dD, dE, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hv
	if Y == dF {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	dI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dI {
		goto ao
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dJ
	if dJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ao:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hw = m.G5
	if aH != 0 {
		goto b1
	}
	dK = 0
	eF = d
	eG = c
	eH = dK
	eI = dK
	eJ = 713
	eK = hw
	goto aQ
bb:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G25
	if bt == gN {
		goto D
	}
	gO = m.G24
	if bt != gO {
		goto b2
	}
	if c == aj {
		goto c
	}
	goto D
b2:
	gP = m.G26
	if bt != gP {
		goto D
	}
	if c == aj {
		goto c
	}
	gQ = m.Env.PyUnicode_Equal(m, c, aj)
	a = m.M
	dj = base.B2i32(gQ == 0)
	goto T
bc:
	gW = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	bu = gW
	goto bd
b3:
	hb = m.Env.PyUnicode_Equal(m, c, ak)
	a = m.M
	al = base.B2i32(hb == 0)
	goto r
q:
	dk = 711
	g4 = m.G5
	z = m.Env.PyObject_RichCompare(m, c, ak, int32(3))
	a = m.M
	if z == 0 {
		r = d
		s = g4
		t = c
		u = dk
		goto b
	}
	g5 = m.G22
	if z == g5 {
		goto ap
	}
	g6 = m.G21
	if z == g6 {
		goto ap
	}
	g7 = m.G5
	if z != g7 {
		goto b4
	}
ap:
	g8 = m.G22
	bw = base.B2i32(z == g8)
b5:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dn = 0
	ha = m.G5
	if dn <= bw {
		al = bw
		goto r
	}
	h = d
	i = ha
	j = c
	k = dn
	l = 0
	n = dk
	goto a
bT:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g1 = m.G25
	if bv == g1 {
		goto q
	}
	g2 = m.G24
	if bv != g2 {
		goto b6
	}
	if c != ak {
		goto q
	}
	al = 0
	goto r
b6:
	g3 = m.G26
	if bv != g3 {
		goto q
	}
	if c != ak {
		goto b3
	}
	al = 0
	goto r
b4:
	g9 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bw = g9
	goto b5
am:
	r = d
	s = dT
	t = c
	u = 713
	goto b
bU:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto ar
	}
	hf = m.G13
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_GivenExceptionMatches(m, du, hg)
	a = m.M
	if hh != 0 {
		goto b7
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	hi = m.G5
	h = d
	i = hi
	j = c
	k = by
	l = by
	n = 713
	goto a
ar:
	bz = Fn11124(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	hj = m.G5
	if bz == 0 {
		dT = hj
		goto am
	}
	L = bz
	goto bW
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bX:
	hn = m.Env.PyObject_GetAttr(m, L, dv)
	a = m.M
	A = hn
	goto bY
bZ:
	bA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dz {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dz + 1
b8:
	dA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dA {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dA + 1
b9:
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto as
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	dD = b + 64
	Y = bB
	an = bA
	dE = 3
	goto b0
b1:
	dL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dL {
		goto at
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dM
	if dM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hx = m.G22
	if c == hx {
		goto au
	}
	hy = m.G21
	if c == hy {
		goto au
	}
	hz = m.G5
	if c != hz {
		goto ca
	}
au:
	hA = m.G22
	dP = base.B2i32(c == hA)
cb:
	hC = m.G5
	if dP == 0 {
		f = hC
		Z = dr
		goto d
	}
	hD = m.G21
	dQ = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < dQ {
		goto cc
	}
	hE = m.G21
	*(*int32)(unsafe.Add(a, uint32(hE))) = dQ + 1
cc:
	hF = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = m.G21
	bC = 0
	if 1073741823 < dR {
		f = hG
		Z = bC
		goto d
	}
	hH = m.G5
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = dS
	hI = m.G21
	if dS != 0 {
		f = hI
		Z = bC
		goto d
	}
	hJ = m.G5
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
	hK = m.G21
	f = hK
	Z = bC
	goto d
ca:
	dN = 0
	dO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	hB = m.G5
	if dN <= dO {
		dP = dO
		goto cb
	}
	h = d
	i = hB
	j = c
	k = dN
	l = 0
	n = 716
	goto a
av:
	if d0 != 0 {
		goto C
	}
	hY = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[159])))
	hZ = m.G5
	if ap != hZ {
		goto cd
	}
	h0 = m.G5
	if c != h0 {
		goto s
	}
J:
	ic = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < d8 {
		goto ce
	}
	id = m.G22
	*(*int32)(unsafe.Add(a, uint32(id))) = d8 + 1
ce:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ie = m.G22
	if 1073741823 < d9 {
		q = ie
		goto f
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	eb = m.G22
	if ea != 0 {
		q = eb
		goto f
	}
	eg = eb
	goto a6
l:
	dW = 719
	B = m.Env.PyObject_RichCompare(m, c, ao, int32(2))
	a = m.M
	if B == 0 {
		r = d
		s = f
		t = c
		u = dW
		goto b
	}
	hT = m.G22
	if B == hT {
		goto aw
	}
	hU = m.G21
	if B == hU {
		goto aw
	}
	hV = m.G5
	if B != hV {
		goto cf
	}
aw:
	hW = m.G22
	bE = base.B2i32(B == hW)
cg:
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	dZ = 0
	if dZ <= bE {
		d0 = bE
		goto av
	}
	h = d
	i = f
	j = c
	k = dZ
	l = 0
	n = dW
	goto a
a4:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hP = m.G25
	if bD == hP {
		goto l
	}
	hQ = m.G24
	if bD != hQ {
		goto ch
	}
	if c == ao {
		goto C
	}
	goto l
ch:
	hR = m.G26
	if bD != hR {
		goto l
	}
	if c == ao {
		goto C
	}
	hS = m.Env.PyUnicode_Equal(m, c, ao)
	a = m.M
	d0 = base.B2i32(hS != 0)
	goto av
cf:
	hX = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bE = hX
	goto cg
ay:
	if d5 != 0 {
		goto J
	}
	if Z == 0 {
		q = f
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ia = m.G5
	if 1073741823 < d6 {
		d7 = ia
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d6 + 1
	ib = m.G5
	d7 = ib
ci:
	aM = d
	aN = c
	aO = b
	aP = 0
	aQ = d
	aR = d7
	goto aT
s:
	d1 = 722
	C = m.Env.PyObject_RichCompare(m, c, ap, int32(2))
	a = m.M
	if C == 0 {
		r = d
		s = f
		t = c
		u = d1
		goto b
	}
	h5 = m.G22
	if C == h5 {
		goto az
	}
	h6 = m.G21
	if C == h6 {
		goto az
	}
	h7 = m.G5
	if C != h7 {
		goto cj
	}
az:
	h8 = m.G22
	bG = base.B2i32(C == h8)
ck:
	d2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d2 {
		goto aA
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d3
	if d3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aA:
	d4 = 0
	if d4 <= bG {
		d5 = bG
		goto ay
	}
	h = d
	i = f
	j = c
	k = d4
	l = 0
	n = d1
	goto a
cd:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h1 = m.G25
	if bF == h1 {
		goto s
	}
	h2 = m.G24
	if bF != h2 {
		goto cl
	}
	if c == ap {
		goto J
	}
	goto s
cl:
	h3 = m.G26
	if bF != h3 {
		goto s
	}
	if c == ap {
		goto J
	}
	h4 = m.Env.PyUnicode_Equal(m, c, ap)
	a = m.M
	d5 = base.B2i32(h4 != 0)
	goto ay
cj:
	h9 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bG = h9
	goto ck
a8:
	im = m.Env.PyObject_GetAttr(m, d, ei)
	a = m.M
	N = im
	goto a9
ba:
	in = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[169])))
	io = *(*int32)(unsafe.Add(a, uint32(d)+4))
	el = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if el == 0 {
		goto cm
	}
	ip = m.T0[el].(func(*base.Module, int32, int32) int32)(m, d, ek)
	a = m.M
	O = ip
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	if O == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ir = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	if F == 0 {
		goto aB
	}
	em = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < em {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = em + 1
co:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[171])))
	bH = m.Env.PyObject_VectorcallMethod(m, it, b+64, int32(-2147483645), F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < en {
		goto aC
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eo
	if eo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ep {
		goto aD
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	er = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < er {
		goto aE
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = es
	if es != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aE:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eu {
		goto aF
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ev
	if ev != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bH != 0 {
		goto cp
	}
	h = d
	i = q
	j = c
	k = et
	l = 0
	n = 729
	goto a
cm:
	iq = m.Env.PyObject_GetAttr(m, d, ek)
	a = m.M
	O = iq
	goto cn
aB:
	aI = N
	ex = d
	ey = 729
	ez = q
	goto N
cp:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ew
	bI = d
	bJ = c
	bK = ew
	bL = bH
	bM = q
	goto aS
}
