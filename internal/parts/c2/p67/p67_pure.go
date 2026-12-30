//go:build !arm64 && !amd64

package p67

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p66"
	"unsafe"
)

func Fn2837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, fr, b, q, fs, a9, ba, bI, ft, fu, N, az, fv, fw, fx, aA int32
	var bJ, r, bb, B, fy, fz, fA, aB, fB, fC, fD, bK, bL, bM, bN, bO int32
	var aC, bc, fE, fF, fG, bP, bQ, fH, fI, s, bR, bS, t, O, fJ, bT int32
	var fK, bU, fL, fM, u, bV, bW, P, fN, bX, fO, bY, fP, fQ, bZ, fR int32
	var fS, fT, fU, C, b0, aD, b1, b2, b3, b4, b5, b6, b7, bd, fV, fW int32
	var j, af, b8, b9, fX, fY, h, ca, be, cb, cc, cd, aE, fZ, f0, f1 int32
	var ce, cf, bf, bg, f2, bh, v, cg, ag, g, aF, f3, ch, aG, e, Q int32
	var R, bi, f4, c, ci, cj, f5, f6, ck, cl, aH, cm, f7, cn, bj, co int32
	var cp, ah, f8, f9, ga, gb, bk, cq, cr, gc, gd, ge, ai, cs, bl, ct int32
	var bm, cu, cv, i, cw, cx, bn, gf, bo, X, cy, cz, cA, cB, bp, gg int32
	var cC, gh, gi, cD, cE, cF, w, cG, cH, aj, cI, cJ, cK, Y, gj, bq int32
	var S, gk, cL, br, cM, bs, cN, gl, D, d, f, cO, cP, gm, bt, gn int32
	var ak, cQ, cR, gp, gq, gr, bu, cS, cT, gs, gt, gu, E, gv, gw, aI int32
	var aJ, cU, cV, cW, cX, Z, al, cY, cZ, o, c0, c1, c2, c3, gx, gy int32
	var gz, gA, c4, c5, c6, c7, c8, c9, da, gB, bv, gC, am, db, dc, gD int32
	var gE, gF, bw, dd, aK, de, df, dg, dh, di, dj, F, gG, gH, aL, aM int32
	var dk, dl, dm, dn, do, an, aa, dp, x, dq, dr, ds, dt, du, dv, dw int32
	var gI, gJ, dx, dy, dz, dA, dB, dC, ab, ac, aN, dD, dE, k, l, dF int32
	var aO, dG, dH, dI, aP, dJ, dK, aQ, dL, gK, T, G, gL, dM, gM, gN int32
	var gO, gP, gQ, bx, dN, by, dO, gR, dP, bz, dQ, gS, gT, bA, aR, gU int32
	var bB, gV, ao, dR, dS, gW, gX, gY, dT, y, gZ, dU, g0, dV, g1, g2 int32
	var p, aS, dW, dX, g3, dY, g4, dZ, g5, g6, U, g7, g8, bC, bD, d0 int32
	var d1, d2, d3, ad, V, d4, d5, g9, d6, ha, W, d7, aT, d8, d9, ea int32
	var eb, ec, ed, ee, ef, bE, eg, eh, aU, ei, ej, ek, aV, el, em, en int32
	var aW, eo, ep, eq, aX, er, es, et, eu, ev, ew, ex, bF, n, hb, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, ap, eH, eI, aY, aZ, a0, a1, eJ int32
	var a2, eK, eL, eM, eN, eO, eP, eQ, ae, bG, z, A, a3, eR, eS, eT int32
	var eU, eV, eW, bH, aq, ar, H, I, J, K, as, at, L, a4, eX, eY int32
	var eZ, e0, a5, e1, e2, a6, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, au, av, a7, aw, fe, ff, fg, fh, fi, fj, a8, fk, fl, fm, fn int32
	var fo, fp, fq, ax int32
	var hc int64
	_, _, _, _, _ = fx, fD, gb, ge, gu
	ay = 0
	fr = m.G0
	b = fr - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == ay {
		ax = ay
		goto h
	}
	fs = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(fs)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hc
	if l3 == 0 {
		goto X
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto c
	}
	if a9 == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 95599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB + 125320
	fB = m.G15
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aB+124861, b+48)
	a = m.M
c:
	fo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fo {
		goto Z
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fp
	if fp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	fq = m.G1
	Fn2724(m, fq+95553, 127, fq+1481)
	a = m.M
	ax = ay
h:
	m.G0 = b + 144
	return ax
aa:
	if au == 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fe {
		goto k
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ff
	if ff != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	if av == 0 {
		goto l
	}
	fg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fg {
		goto l
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fh
	if fh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	if aw == 0 {
		goto m
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fi {
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fj
	if fj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == 0 {
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fk {
		goto n
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fl
	if fl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
n:
	fm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fm {
		ax = a7
		goto h
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fn
	if fn != 0 {
		ax = a7
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ax = a7
	goto h
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a4 == 0 {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a5 == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a6 == 0 {
		goto r
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e3 {
		goto r
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e4
	if e4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e5 {
		goto s
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e6
	if e6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	if K == 0 {
		goto t
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e7 {
		goto t
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e8
	if e8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if I == 0 {
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e9 {
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fa
	if fa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if H == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	fd = m.G1
	Fn2724(m, fd+95553, at, fd+1481)
	a = m.M
	au = aq
	av = ar
	a7 = 0
	aw = as
	goto aa
ab:
	bH = 0
	aq = bH
	ar = bH
	H = eR
	I = eS
	J = eT
	K = eU
	as = bH
	at = eV
	L = eW
	goto f
b:
	a3 = 0
	eR = z
	eS = a3
	eT = a3
	eU = a3
	eV = A
	eW = a3
	goto ab
aP:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bM + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	bN = b + 116
	bO = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	bc = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[2])))
	if bc != fE {
		goto aR
	}
	bP = 24
aS:
	bQ = *(*int32)(unsafe.Add(a, uint32(aC+bP)))
	if bQ == 0 {
		goto ac
	}
	fH = m.T0[bQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, aC, bN, -2147483646, 0)
	a = m.M
	s = fH
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bR {
		goto ad
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	O = 128
	if s == t {
		z = t
		A = O
		goto b
	}
	fJ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[3])))
	fK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if bU == 0 {
		goto aU
	}
	fL = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, s, bT)
	a = m.M
	u = fL
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		z = t
		A = O
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto ae
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	P = m.Env.PyDict_Copy(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	if P == 0 {
		z = t
		A = O
		goto b
	}
	fN = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[4])))
	fO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fO)+64))
	if bY == 0 {
		goto aW
	}
	fP = m.G1
	fQ = m.Env.Py_EnterRecursiveCall(m, fP+12782)
	a = m.M
	if fQ != 0 {
		z = t
		A = O
		goto b
	}
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, u, bX, P)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bZ != 0 {
		aD = bZ
		goto af
	}
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR != 0 {
		z = t
		A = O
		goto b
	}
	fS = m.G1
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	m.Env.PyErr_SetString(m, fU, fS+51519)
	a = m.M
	z = t
	A = O
	goto b
aX:
	if N == 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
w:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	if B != 0 {
		goto aP
	}
	fy = m.G1
	fz = m.G6
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.Env.PyErr_SetString(m, fA, fy+51400)
	a = m.M
	z = bb
	A = 128
	goto b
X:
	if l2 != 1 {
		goto aO
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bJ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	r = aA
	goto w
Y:
	ft = m.G1
	fu = Fn2813(m, l3, l1+l2<<2, b+112, q, b+108, l2, a9, ft+95599, 1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fu < 0 {
		goto aX
	}
	if l2 != 0 {
		r = N
		goto w
	}
	if N != 0 {
		r = N
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az + 95599
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az + 125320
	fv = m.G15
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, az+124861, b+80)
	a = m.M
	goto c
aN:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bI + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	goto Y
ac:
	fI = m.Env.PyObject_VectorcallDict(m, aC, bN, int32(-2147483646), int32(0))
	a = m.M
	s = fI
	goto aT
aR:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+85)))
	if fF&8 == 0 {
		goto ac
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bc)+28))
	bP = fG
	goto aS
aU:
	fM = m.Env.PyObject_GetAttr(m, s, bT)
	a = m.M
	u = fM
	goto aV
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto ag
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto ah
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b6 {
		goto ai
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b7
	if b7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[5])))
	j = Fn2715(m, fW, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	af = 130
	if j == bd {
		z = b5
		A = af
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b8 + 1
a0:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	h = m.Env.PyObject_VectorcallMethod(m, fY, b+112, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if ca < 1073741824 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
x:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	if h == aE {
		z = aE
		A = af
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f0 = m.G14
	if fZ != f0 {
		goto aj
	}
	f1 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if f1 == 0 {
		goto aj
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if ce <= 1073741823 {
		goto a2
	}
	g = h
i:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f3 < 1 {
		ey = aF
		ez = aF
		eA = aF
		goto ak
	}
	ch = b + 112 | 4
	aG = 0
	e = aG
	Q = aG
	R = aG
	bi = aG
a3:
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f4+bi<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f5 = m.G13
	if cj == f5 {
		goto a5
	}
	f6 = m.G14
	if cj != f6 {
		goto a6
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ck != 2 {
		ah = ck
		goto al
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cm {
		cn = cl
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cm + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cn = f7
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aH
	bj = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < co {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = co + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	bm = aH
am:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto an
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	w = bm
y:
	if Q == 0 {
		goto z
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		goto z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if R == 0 {
		goto A
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	cK = bi + 1
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	bq = gj
a9:
	S = *(*int32)(unsafe.Add(a, uint32(bq)))
	if S == 0 {
		goto ba
	}
	gk = m.G5
	if S != gk {
		goto bb
	}
ba:
	cL = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if cL != 0 {
		bq = cL
		goto a9
	}
	br = 0
	D = br
	d = br
	f = br
bc:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cO
	cP = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[7])))
	bt = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[8])))
	gn = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bt, gn)
	a = m.M
	if ak == cO {
		goto bd
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	E = ak
bf:
	gv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gw = m.G12
	if gv == gw {
		goto bg
	}
	Z = 0
	al = E
	cY = -2147483645
	cZ = ch
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	o = Fn2715(m, al, cZ, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	if Z == 0 {
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto B
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c2 {
		goto ao
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c3
	if c3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if o != 0 {
		goto bi
	}
	k = e
	l = 132
d:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dF
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == dF {
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dG {
		goto C
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH
	if dH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dI
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == dI {
		goto D
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	dL = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	gK = m.G22
	if dL == aQ {
		ap = l
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	G = *(*int32)(unsafe.Add(a, uint32(gK)))
	if T == G {
		goto E
	}
	gL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gL)+84))
	if dM&67108864 == 0 {
		goto bj
	}
	gM = Fn2838(m, T, G)
	a = m.M
	bA = gM
ap:
	if bA == 0 {
		ap = l
		goto g
	}
E:
	aR = m.G1
	Fn2724(m, aR+95553, l, aR+1481)
	a = m.M
	Fn2833(m, Y, b+136, b+132, b+140)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[7])))
	bB = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[9])))
	gV = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bB, gV)
	a = m.M
	if ao == 0 {
		goto bk
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dR {
		y = ao
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dR + 1
	y = ao
aq:
	gZ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[10])))
	g0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dV == 0 {
		goto bl
	}
	g1 = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, y, dU)
	a = m.M
	p = g1
bm:
	aS = 139
	if p != 0 {
		goto bn
	}
	aY = 0
	aZ = y
	a0 = aQ
	a1 = aS
F:
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = D
	if a2 == 0 {
		goto G
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eK {
		goto G
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eL
	if eL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
G:
	if d == 0 {
		goto H
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto H
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	if eN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	eO = 0
	if f == eO {
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eP {
		goto I
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ
	if eQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	aq = w
	ar = aj
	H = aY
	I = aZ
	J = g
	K = a0
	as = k
	at = a1
	L = eO
	goto f
aW:
	C = 0
	b0 = m.Env.PyObject_Call(m, u, bX, P)
	a = m.M
	if b0 == C {
		aq = C
		ar = C
		H = t
		I = C
		J = C
		K = C
		as = C
		at = O
		L = C
		goto f
	}
	aD = b0
	goto af
a1:
	be = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cc = be
bp:
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto x
bo:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto x
	}
	cc = cb
	goto bp
ar:
	if 1073741823 < bh {
		goto as
	}
	cg = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		g = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	if ag == 1073741823 {
		g = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		g = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = v
	goto i
aj:
	bf = m.Env.PySequence_List(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	if bf != 0 {
		goto bq
	}
	bg = 0
	eR = aE
	eS = bg
	eT = h
	eU = bg
	eV = af
	eW = bg
	goto ab
a2:
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	bh = cf
	v = h
	goto ar
bq:
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = f2
	v = bf
	goto ar
e:
	bG = 0
	aq = Q
	ar = R
	H = ae
	I = bG
	J = g
	K = bG
	as = e
	at = af
	L = bG
	goto f
at:
	aY = eH
	aZ = 0
	a0 = aQ
	a1 = eI
	goto F
g:
	eH = 0
	eI = ap
	goto at
au:
	ap = 139
	goto g
ak:
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		goto av
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eC
	if eC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	eD = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < eE {
		eG = eD
		goto br
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	eG = eF
br:
	au = ez
	av = eA
	a7 = eG
	aw = ey
	goto aa
bs:
	ey = n
	ez = w
	eA = aj
	goto ak
a:
	hb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cK < hb {
		e = n
		Q = w
		R = aj
		bi = cK
		goto a3
	}
	goto bs
J:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = bF
	goto a
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
	cS = m.G1
	if X != 0 {
		goto bu
	}
	cT = 27635
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cS + cT
	gs = m.G9
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, cS+53039, b+32)
	a = m.M
	ae = bp
	goto e
a6:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i != 0 {
		goto bw
	}
	ae = 0
	goto e
bx:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ai
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs + 1
by:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	ct = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ct {
		bm = ai
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ct + 1
	bm = ai
	goto am
al:
	if ah < 3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f8 = m.G1
	f9 = m.G9
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, f8+124945, b)
	a = m.M
	ae = 0
	goto e
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cp == 2 {
		goto bx
	}
	ah = cp
	goto al
bz:
	bk = 0
	if ah < bk {
		ae = bk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	cq = m.G1
	if ah == 1 {
		goto bA
	}
	cr = 27635
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq + cr
	gc = m.G9
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, cq+53039, b+16)
	a = m.M
	ae = bk
	goto e
bA:
	cr = 125320
	goto bB
bw:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto aw
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	gf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(gf)+112))
	X = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	if X == bn {
		cz = bn
		goto bC
	}
	cy = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	if cy != 0 {
		goto bD
	}
	cz = 1
bC:
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto ax
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	bp = 0
	gg = Fn2829(m)
	a = m.M
	if gg == bp {
		goto bt
	}
	ae = bp
	goto e
bD:
	cC = 0
	gh = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gi = Fn2834(m, gh)
	a = m.M
	if !(cC <= gi) {
		cD = 0
		aq = Q
		ar = R
		H = cC
		I = cD
		J = g
		K = cD
		as = e
		at = af
		L = i
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		w = X
		goto y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		w = X
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	w = X
	goto y
bb:
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cM {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cM + 1
bE:
	bs = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cN {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cN + 1
bF:
	gl = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	D = S
	d = bs
	f = gl
	goto bc
bd:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto ay
	}
	gp = m.G22
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cR, gq)
	a = m.M
	if gr != 0 {
		goto bG
	}
	k = e
	l = 132
	goto d
ay:
	bu = Fn2727(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	if bu != 0 {
		E = bu
		goto bf
	}
	k = e
	l = 132
	goto d
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bu:
	cT = 125320
	goto bv
bg:
	aI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cU {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cU + 1
bH:
	cV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cV {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cV + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		goto az
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	if cX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
az:
	Z = aI
	al = aJ
	cY = 4
	cZ = b + 112
	goto bh
bi:
	gx = m.G18
	if o == gx {
		goto aA
	}
	gy = m.G17
	if o == gy {
		goto aA
	}
	gz = m.G5
	if o != gz {
		goto bJ
	}
aA:
	gA = m.G18
	c5 = base.B2i32(o == gA)
bK:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto aB
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c8
	if c5 == c8 {
		goto bL
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	da = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[7])))
	bv = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[11])))
	gC = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bv, gC)
	a = m.M
	if am == c9 {
		goto bM
	}
	db = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < db {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = db + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	F = am
bO:
	gG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gH = m.G12
	if gG == gH {
		goto bP
	}
	do = -2147483647
	an = F
	aa = 0
	dp = b + 116
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	x = Fn2715(m, an, dp, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	if aa == 0 {
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		goto aC
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dt
	if dt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = du
	if x == du {
		goto L
	}
	if e == 0 {
		goto M
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto M
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gI = m.G5
	if x == gI {
		goto aD
	}
	gJ = m.Env.PyObject_SetAttr(m, r, w, x)
	a = m.M
	if gJ != -1 {
		goto aD
	}
	ab = x
	ac = 136
aE:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		k = ab
		l = ac
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dD {
		k = ab
		l = ac
		goto d
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dE
	if dE != 0 {
		k = ab
		l = ac
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	k = ab
	l = ac
	goto d
bJ:
	c4 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto bK
	}
	ab = e
	ac = 132
	goto aE
L:
	ab = e
	ac = 134
	goto aE
bL:
	dd = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = D
	if aK == 0 {
		goto N
	}
	de = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	if d == 0 {
		goto O
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto O
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if f == 0 {
		n = e
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		n = e
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		n = e
		goto a
	}
	bF = e
	goto J
bM:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto aF
	}
	gD = m.G22
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, dc, gE)
	a = m.M
	if gF != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto L
aF:
	bw = Fn2727(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	if bw != 0 {
		F = bw
		goto bO
	}
	goto L
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bP:
	aL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dk {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dk + 1
bS:
	dl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dl {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dl + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dm {
		goto aG
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dn
	if dn != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	do = 2
	an = aM
	aa = aL
	dp = b + 112
	goto bQ
aD:
	if d == 0 {
		goto P
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if D == 0 {
		goto Q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto Q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if f == 0 {
		n = x
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(dB <= 1073741823) {
		n = x
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC == 0 {
		bF = x
		goto J
	}
	n = x
	goto a
bj:
	gN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+84))
	if -1 < gO {
		goto j
	}
	if -1 < dM {
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if gP&1073741824 == 0 {
		goto j
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if gQ&64 == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if bx == 0 {
		goto bU
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if dN < 1 {
		ap = l
		goto g
	}
	by = bx + 16
	dO = dN
bV:
	gR = *(*int32)(unsafe.Add(a, uint32(by)))
	if gR == G {
		goto E
	}
	dP = dO + -1
	if dP == 0 {
		ap = l
		goto g
	}
	by = by + 4
	dO = dP
	goto bV
j:
	gT = m.Env.PyErr_GivenExceptionMatches(m, T, G)
	a = m.M
	bA = gT
	goto ap
bU:
	bz = T
bW:
	if bz == 0 {
		goto bX
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if dQ != G {
		bz = dQ
		goto bW
	}
	goto E
bX:
	gS = m.G24
	bA = base.B2i32(G == gS)
	goto ap
bk:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bY
	}
	gW = m.G22
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dS, gX)
	a = m.M
	if gY == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	dT = Fn2727(m, bB)
	a = m.M
	if dT == 0 {
		goto au
	}
	y = dT
	goto aq
bl:
	g2 = m.Env.PyObject_GetAttr(m, y, dU)
	a = m.M
	p = g2
	goto bm
bn:
	dW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dW {
		goto aH
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dX
	if dX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	g3 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[12])))
	g4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dZ == 0 {
		goto bZ
	}
	g5 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, r, dY)
	a = m.M
	U = g5
b0:
	if U == 0 {
		eH = p
		eI = aS
		goto at
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g8 = m.G12
	if g7 == g8 {
		goto b1
	}
	ad = p
	V = 0
	d4 = -2147483645
	d5 = ch
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	g9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	d6 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ha
	W = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[14])))
	if W == 0 {
		aY = ad
		aZ = U
		a0 = V
		a1 = aS
		goto F
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d7 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d7 + 1
b3:
	aT = m.Env.PyObject_Vectorcall(m, ad, d5, d4, W)
	a = m.M
	if V == 0 {
		goto R
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d8 {
		goto R
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d9
	if d9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
R:
	ea = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ea {
		goto aI
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eb
	if eb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto aJ
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aJ:
	ee = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ee {
		goto aK
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ef
	if ef != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	if aT != 0 {
		goto b4
	}
	bE = 0
	aY = bE
	aZ = bE
	a0 = bE
	a1 = aS
	goto F
bZ:
	g6 = m.Env.PyObject_GetAttr(m, r, dY)
	a = m.M
	U = g6
	goto b0
b1:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = d0 + 1
b5:
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d1 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d1 + 1
b6:
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d2 {
		goto aL
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d3
	if d3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	ad = bC
	V = bD
	d4 = 4
	d5 = b + 112
	goto b2
b4:
	eg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eg {
		goto aM
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eh
	if eh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aM:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aU == 0 {
		goto S
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
S:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ek
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aV == ek {
		goto T
	}
	el = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < el {
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = em
	if em != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = en
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW == en {
		goto U
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eo {
		goto U
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ep
	if ep != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
U:
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = D
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = er
	if aX == er {
		goto V
	}
	es = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < es {
		goto V
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = et
	if et != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if f == 0 {
		n = k
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		n = k
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	if ex != 0 {
		n = k
		goto a
	}
	bF = k
	goto J
}
func Fn2911(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn3159(m *base.Module, l0 int32) int32 {
	a := m.M
	var e7, c, e8, bP, e9, fa, fb, bQ, bR, aS, aT, bS, bT, bU, bV, bW int32
	var bX, bg, fc, fd, fe, ff, bh, bY, bi, bZ, fg, b0, bj, fh, bk, fi int32
	var b1, bl, b2, b3, bm, b4, b5, bn, aU, bo, bp, b6, fj, b7, b8, aV int32
	var fk, aW, fl, b9, f, g, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, gj, bq, gk, gl, gm, gn, V, br, gp, gq, ca, gr, gs, cb, gt int32
	var p, cc, cd, aX, ce, W, cf, gu, gv, gw, cg, ch, X, ci, gx, gy int32
	var gz, cj, ck, cl, cm, cn, gA, gB, L, co, gC, cp, Y, cq, gD, gE int32
	var gF, cr, cs, ct, cu, gG, gH, Z, gI, aa, cv, cw, gJ, ab, cx, cy int32
	var gK, x, cz, cA, gL, gM, y, cB, gN, gO, cC, gP, gQ, gR, N, aY int32
	var aZ, a0, a1, cD, cE, q, cF, cG, cH, cI, a2, gS, gT, O, gU, gV int32
	var gW, ac, ad, cJ, cK, cL, cM, ae, cN, cO, cP, cQ, gX, af, cR, cS int32
	var cT, gY, gZ, g0, cU, cV, g1, g2, ag, cW, g3, g4, g5, cX, cY, g6 int32
	var g7, z, g8, g9, ah, ha, ai, cZ, c0, aj, c1, c2, c3, c4, c5, hb int32
	var ak, c6, c7, bs, c8, hc, hd, he, c9, da, hf, hg, al, hh, am, db int32
	var dc, hi, r, dd, de, aH, a3, hj, hk, an, hl, ao, df, dg, hm, ap int32
	var dh, di, A, dj, dk, dl, dm, hn, ho, aq, hp, ar, dn, do, hq, as int32
	var dp, dq, dr, s, ds, dt, du, dv, aI, a4, hr, hs, at, ht, au, dw int32
	var dx, hu, av, dy, dz, B, dA, dB, dC, dD, hv, hw, aw, hx, ax, dE int32
	var dF, hy, ay, dG, dH, dI, az, dJ, dK, dL, dM, hz, aA, dN, dO, hA int32
	var aB, dP, dQ, hB, aC, dR, dS, hC, aD, dT, dU, dV, dW, hD, hE, hF int32
	var dX, dY, aE, dZ, d0, hG, hH, hI, d1, d2, C, d3, d4, bt, bu, bv int32
	var d5, bw, aJ, aK, d6, d7, a5, a6, t, u, v, d8, i, j, h, k int32
	var l, d9, ea, D, E, F, G, eb, ec, aL, aM, P, ed, ee, H, I int32
	var ef, eg, eh, d, b, hJ, hK, hL, hM, hN, aN, aO, hO, a7, ei, hP int32
	var a8, bx, aP, by, bz, bA, hQ, hR, hS, hT, hU, ej, ek, bB, el, hV int32
	var a9, em, w, bC, Q, en, o, eo, ep, bD, eq, er, es, et, eu, ev int32
	var hW, hX, ew, ex, ey, aF, e, aG, ba, ez, eA, eB, eC, eD, eE, hY int32
	var R, bb, eF, eG, hZ, J, eH, h0, bc, bE, aQ, bF, bG, bH, h1, eI int32
	var eJ, aR, bI, h2, bJ, eK, eL, eM, S, h3, h4, eN, bK, bL, h5, K int32
	var bd, bM, be, eO, eP, bN, T, eQ, eR, eS, eT, eU, h6, h7, eV, h8 int32
	var eW, eX, n, h9, ia, eY, U, ib, eZ, e0, e1, e2, e3, ic, bf, id int32
	var e4, e5, ie, ig, e6, bO int32
	var ih, ii, ij, ik, il, im int64
	_, _, _ = fg, hX, ib
	e7 = m.G0
	c = e7 - 240
	m.G0 = c
	e8 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[15])))
	if bP == 0 {
		goto aD
	}
	if bP != l0 {
		goto aE
	}
	bO = 0
x:
	m.G0 = c + 240
	return bO
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bQ + 1
aF:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[15]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[16]))) = aS
	aT = 0
	if aS == aT {
		C = aT
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bS + 1
aG:
	bT = m.G1
	bU = m.Env.PyImport_AddModuleRef(m, bT+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[17]))) = bU
	if bU == 0 {
		C = aT
		goto e
	}
	bV = m.G1
	bW = m.Env.PyImport_AddModuleRef(m, bV+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[18]))) = bW
	if bW == 0 {
		C = aT
		goto e
	}
	bX = 0
	bg = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[15])))
	fd = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[17])))
	fe = m.Env.PyObject_SetAttrString(m, fc, bg+95811, fd)
	a = m.M
	if fe < bX {
		C = bX
		goto e
	}
	ff = m.G7
	bh = *(*int32)(unsafe.Add(a, uint32(ff)))
	if bh&-65536 == 51314688 {
		goto aH
	}
	bY = 16
	*(*int32)(unsafe.Add(a, uint32(c+bY))) = int32(uint32(bh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+20))) = int32(uint32(bh)>>(uint(bY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c))) = 64424509443
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi + 24948
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi + 54375
	bZ = c + 32
	fg = m.Env.PyOS_snprintf(m, bZ, int32(200), bi+72655, c)
	a = m.M
	b0 = 1
	bj = 0
	fh = m.Env.PyErr_WarnEx(m, bj, bZ, b0)
	a = m.M
	if fh < bj {
		d = bj
		b = b0
		goto a
	}
aH:
	bk = 0
	fi = m.G1
	b1 = m.Env.PyTuple_New(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[19]))) = b1
	if b1 == bk {
		C = bk
		goto e
	}
	bl = 0
	b2 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+125320, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[20]))) = b3
	if b3 == bl {
		C = bl
		goto e
	}
	bm = 0
	b4 = m.G1
	b5 = m.Env.PyUnicode_FromStringAndSize(m, b4+125320, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[21]))) = b5
	if b5 == bm {
		d = bm
		b = 1
		goto a
	}
	bn = 0
	aU = bn
	bo = bn
	bp = bn
aI:
	b6 = m.G1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b6+271136+aU))))
	b7 = fj & 31
	b8 = 0
	aV = m.Env.PyUnicode_DecodeUTF8(m, b6+271216+bo, b7, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aV
	if aV == b8 {
		aW = aV
		goto y
	}
	if uint32(bp) < 2 {
		aW = aV
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, c+32)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = fk
y:
	if aW == 0 {
		goto aJ
	}
	fl = m.G1
	*(*int32)(unsafe.Add(a, uint32(fl+975396+aU+24))) = aW
	b9 = bp + 1
	if b9 != 19 {
		aU = aU + 4
		bo = bo + b7
		bp = b9
		goto aI
	}
	f = 0
	g = 1
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[22])))
	fo = m.Env.PyObject_Hash(m, fn)
	a = m.M
	if fo == -1 {
		d = f
		b = g
		goto a
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[23])))
	fr = m.Env.PyObject_Hash(m, fq)
	a = m.M
	if fr == -1 {
		d = f
		b = g
		goto a
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[24])))
	fu = m.Env.PyObject_Hash(m, ft)
	a = m.M
	if fu == -1 {
		d = f
		b = g
		goto a
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[25])))
	fx = m.Env.PyObject_Hash(m, fw)
	a = m.M
	if fx == -1 {
		d = f
		b = g
		goto a
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[26])))
	fA = m.Env.PyObject_Hash(m, fz)
	a = m.M
	if fA == -1 {
		d = f
		b = g
		goto a
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[27])))
	fD = m.Env.PyObject_Hash(m, fC)
	a = m.M
	if fD == -1 {
		d = f
		b = g
		goto a
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[28])))
	fG = m.Env.PyObject_Hash(m, fF)
	a = m.M
	if fG == -1 {
		d = f
		b = g
		goto a
	}
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[29])))
	fJ = m.Env.PyObject_Hash(m, fI)
	a = m.M
	if fJ == -1 {
		d = f
		b = g
		goto a
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[30])))
	fM = m.Env.PyObject_Hash(m, fL)
	a = m.M
	if fM == -1 {
		d = f
		b = g
		goto a
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[31])))
	fP = m.Env.PyObject_Hash(m, fO)
	a = m.M
	if fP == -1 {
		d = f
		b = g
		goto a
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[32])))
	fS = m.Env.PyObject_Hash(m, fR)
	a = m.M
	if fS == -1 {
		d = f
		b = g
		goto a
	}
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[33])))
	fV = m.Env.PyObject_Hash(m, fU)
	a = m.M
	if fV == -1 {
		d = f
		b = g
		goto a
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[34])))
	fY = m.Env.PyObject_Hash(m, fX)
	a = m.M
	if fY == -1 {
		d = f
		b = g
		goto a
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[35])))
	f1 = m.Env.PyObject_Hash(m, f0)
	a = m.M
	if f1 == -1 {
		d = f
		b = g
		goto a
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[36])))
	f4 = m.Env.PyObject_Hash(m, f3)
	a = m.M
	if f4 == -1 {
		d = f
		b = g
		goto a
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[37])))
	f7 = m.Env.PyObject_Hash(m, f6)
	a = m.M
	if f7 == -1 {
		d = f
		b = g
		goto a
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[38])))
	ga = m.Env.PyObject_Hash(m, f9)
	a = m.M
	if ga == -1 {
		d = f
		b = g
		goto a
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[39])))
	gd = m.Env.PyObject_Hash(m, gc)
	a = m.M
	if gd == -1 {
		d = f
		b = g
		goto a
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[40])))
	gg = m.Env.PyObject_Hash(m, gf)
	a = m.M
	if gg == -1 {
		d = f
		b = g
		goto a
	}
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh != 0 {
		goto k
	}
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[41])))
	if gj == 0 {
		goto aK
	}
	bq = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[15])))
	gl = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[34])))
	gm = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[32])))
	gn = m.Env.PyObject_SetAttr(m, gk, gl, gm)
	a = m.M
	if gn < 0 {
		goto k
	}
aK:
	V = 1
	br = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if br == 0 {
		C = V
		goto e
	}
	gp = m.G1
	gq = m.Env.PyDict_GetItemString(m, br, gp+24948)
	a = m.M
	if gq != 0 {
		goto aL
	}
	ca = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[15])))
	gs = m.Env.PyDict_SetItemString(m, br, ca+24948, gr)
	a = m.M
	if gs < 0 {
		goto k
	}
aL:
	cb = m.G1
	ih = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ih
	gt = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[38])))
	p = Fn3160(m, gt, c+32, 2)
	a = m.M
	if p != 0 {
		goto aM
	}
	d = V
	b = 4
a:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[15])))
	if hK == 0 {
		goto aN
	}
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[16])))
	if d^1|base.B2i32(hM == 0) != 0 {
		goto f
	}
	hN = m.G1
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[42])))
	if aO == 0 {
		goto l
	}
	hO = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[43])))
	if a7 < 1 {
		goto z
	}
	ei = a7 + -1
	hP = *(*int32)(unsafe.Add(a, uint32(aO+ei<<3)+4))
	if hP < b {
		goto l
	}
	if a7 == 1 {
		goto z
	}
	a8 = 0
	bx = ei
aO:
	aP = int32(uint32(bx-a8)>>1) + a8
	by = *(*int32)(unsafe.Add(a, uint32(aO+aP<<3)+4))
	if b < by {
		bz = a8
		bA = aP
		goto aP
	}
	if b <= by {
		bB = aP
		goto aQ
	}
	bz = aP + 1
	bA = bx
aP:
	if bz < bA {
		a8 = bz
		bx = bA
		goto aO
	}
	ej = aP
	ek = by
aR:
	bB = ej + base.B2i32(ek < b)
aQ:
	if a7 <= bB {
		goto l
	}
	el = aO + bB<<3
	hV = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if hV != b {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < em {
		n = a9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = em + 1
	n = a9
c:
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[16])))
	eY = 0
	U = m.Env.PyFrame_New(m, aN, n, ia, eY)
	a = m.M
	if U == eY {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = b
	ib = m.Env.PyTraceBack_Here(m, U)
	a = m.M
aS:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eZ {
		goto A
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e0
	if e0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if U == 0 {
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto f
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto f
	}
	e3 = U
aT:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
f:
	ic = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[15])))
	if bf == 0 {
		goto g
	}
	id = m.G1
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[15]))) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e4 {
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e5
	if e5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
g:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[15])))
	if ig != 0 {
		goto aU
	}
	e6 = -1
aV:
	bO = e6
	goto x
aE:
	e9 = m.G1
	fa = m.G6
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+120909)
	a = m.M
	bO = -1
	goto x
k:
	eh = 1
	d = eh
	b = eh
	goto a
h:
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		d = V
		b = H
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		d = V
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = V
	b = H
	goto a
m:
	if P == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if aM == 0 {
		d = V
		b = aL
		goto a
	}
	H = aL
	I = aM
	goto h
i:
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		aL = D
		aM = F
		P = G
		goto m
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ec
	if ec != 0 {
		aL = D
		aM = F
		P = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aL = D
	aM = F
	P = G
	goto m
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d9 {
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ea
	if ea != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if j == 0 {
		aL = i
		aM = k
		P = l
		goto m
	}
	D = i
	E = j
	F = k
	G = l
	goto i
d:
	d8 = 0
	i = t
	j = d8
	h = u
	k = v
	l = d8
	goto b
n:
	t = a5
	u = a6
	v = 0
	goto d
C:
	t = 10
	u = d7
	v = 0
	goto d
j:
	d6 = 0
	D = aJ
	E = aK
	F = d6
	G = d6
	goto i
q:
	aJ = 10
	aK = bw
	goto j
r:
	d5 = 0
	i = bt
	j = d5
	h = bu
	k = d5
	l = bv
	goto b
D:
	D = 23
	E = d4
	F = A
	G = 0
	goto i
E:
	D = 25
	E = d3
	F = B
	G = 0
	goto i
e:
	d = C
	b = 1
	goto a
aJ:
	C = 0
	goto e
aM:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[29])))
	aX = 4
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[28])))
	W = Fn3161(m, p, ce)
	a = m.M
	if W == 0 {
		a5 = aX
		a6 = p
		goto n
	}
	cf = 0
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[16])))
	gw = m.Env.PyDict_SetItem(m, gv, ce, W)
	a = m.M
	if gw < cf {
		aY = aX
		aZ = W
		a0 = p
		a1 = cf
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cg {
		goto F
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ch
	if ch != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	X = Fn3161(m, p, cd)
	a = m.M
	if X == 0 {
		a5 = aX
		a6 = p
		goto n
	}
	ci = 0
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[16])))
	gz = m.Env.PyDict_SetItem(m, gy, cd, X)
	a = m.M
	if gz < ci {
		aY = aX
		aZ = X
		a0 = p
		a1 = ci
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto G
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		goto H
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	cn = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[40])))
	L = Fn3160(m, gB, c+32, 1)
	a = m.M
	if L != 0 {
		goto aW
	}
	d = 1
	b = 5
	goto a
aX:
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cD {
		goto I
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	q = Fn3164(m, x, N)
	a = m.M
	if q != 0 {
		goto aY
	}
	D = 10
	E = x
	F = 0
	G = N
	goto i
o:
	i = aY
	j = aZ
	h = a0
	k = a1
	l = 0
	goto b
aW:
	co = 5
	gC = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[30])))
	Y = Fn3161(m, L, cp)
	a = m.M
	if Y == 0 {
		a5 = co
		a6 = L
		goto n
	}
	cq = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[16])))
	gF = m.Env.PyDict_SetItem(m, gE, cp, Y)
	a = m.M
	if gF < cq {
		aY = co
		aZ = Y
		a0 = L
		a1 = cq
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto J
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	gG = m.G47
	gH = m.G27
	Z = m.Env.PyNumber_Or(m, gH, gG)
	a = m.M
	if Z == 0 {
		d = 1
		b = 10
		goto a
	}
	gI = m.G26
	aa = m.Env.PyNumber_Or(m, Z, gI)
	a = m.M
	if aa == 0 {
		d7 = Z
		goto C
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	gJ = m.G10
	ab = m.Env.PyNumber_Or(m, aa, gJ)
	a = m.M
	if ab == 0 {
		bw = aa
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto M
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	gK = m.G31
	x = m.Env.PyNumber_Or(m, ab, gK)
	a = m.M
	if x == 0 {
		d7 = ab
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[29])))
	y = Fn3162(m, gM)
	a = m.M
	if y == 0 {
		bw = x
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gN = m.G16
	gO = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[24])))
	if cB == gN {
		goto aZ
	}
	gP = m.G35
	if cB != gP {
		goto a0
	}
aZ:
	gQ = Fn3163(m, y, cC)
	a = m.M
	N = gQ
a1:
	if N != 0 {
		goto aX
	}
	aY = 10
	aZ = x
	a0 = y
	a1 = 0
	goto o
a0:
	gR = m.Env.PyObject_GetItem(m, y, cC)
	a = m.M
	N = gR
	goto a1
aY:
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cF {
		goto O
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cG
	if cG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cH {
		goto P
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cI
	if cI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	a2 = 10
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[28])))
	O = Fn3162(m, gT)
	a = m.M
	if O == 0 {
		a5 = a2
		a6 = q
		goto n
	}
	gU = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gU
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gW
	ac = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ac == 0 {
		bt = a2
		bu = q
		bv = O
		goto r
	}
	ad = Fn3165(m, O, ac)
	a = m.M
	if ad == 0 {
		i = a2
		j = ac
		h = q
		k = 0
		l = O
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cJ {
		goto Q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cK
	if cK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	cL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cL {
		goto R
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cM
	if cM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	ae = Fn3164(m, q, ad)
	a = m.M
	if ae == 0 {
		t = a2
		u = q
		v = ad
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cN {
		goto S
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cO
	if cO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	gX = m.G5
	af = Fn3164(m, ae, gX)
	a = m.M
	if af == 0 {
		bw = ae
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto U
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	cT = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[16])))
	gZ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[24])))
	g0 = m.Env.PyDict_SetItem(m, gY, gZ, af)
	a = m.M
	if !(0 <= g0) {
		H = 10
		I = af
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto V
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[24])))
	ag = Fn3162(m, g2)
	a = m.M
	if ag == 0 {
		d = 1
		b = 11
		goto a
	}
	cW = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[16])))
	g4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[25])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, ag)
	a = m.M
	if !(0 <= g5) {
		H = 11
		I = ag
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto W
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[28])))
	z = Fn3162(m, g7)
	a = m.M
	if z == 0 {
		d = 1
		b = 12
		goto a
	}
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[24])))
	ah = Fn3162(m, g9)
	a = m.M
	if ah == 0 {
		H = 12
		I = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	ha = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ha
	ai = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ai == 0 {
		D = 12
		E = ah
		F = z
		G = 0
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cZ {
		goto X
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c0
	if c0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	aj = Fn3165(m, z, ai)
	a = m.M
	if aj == 0 {
		c1 = 0
		i = 12
		j = c1
		h = ai
		k = z
		l = c1
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto Y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c4 {
		goto Z
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c5
	if c5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	hb = m.G5
	ak = Fn3164(m, aj, hb)
	a = m.M
	if ak == 0 {
		aJ = 12
		aK = aj
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto aa
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	bs = 0
	c8 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[16])))
	hd = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[26])))
	he = m.Env.PyDict_SetItem(m, hc, hd, ak)
	a = m.M
	if !(bs <= he) {
		t = 12
		u = ak
		v = bs
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	hf = m.G47
	hg = m.G27
	al = m.Env.PyNumber_Or(m, hg, hf)
	a = m.M
	if al == 0 {
		d = 1
		b = 19
		goto a
	}
	hh = m.G26
	am = m.Env.PyNumber_Or(m, al, hh)
	a = m.M
	if am == 0 {
		t = 20
		u = al
		v = bs
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < db {
		goto ac
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dc
	if dc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	hi = m.G10
	r = m.Env.PyNumber_Or(m, am, hi)
	a = m.M
	if r == 0 {
		aJ = 21
		aK = am
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	aH = 0
	a3 = 22
	hj = m.G5
	hk = m.G27
	an = m.Env.PyNumber_Or(m, hk, hj)
	a = m.M
	if an == aH {
		bt = a3
		bu = r
		bv = aH
		goto r
	}
	hl = m.G52
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hl
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	ao = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ao == 0 {
		i = a3
		j = an
		h = r
		k = 0
		l = aH
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	hm = m.G13
	ap = Fn3165(m, hm, ao)
	a = m.M
	if ap == 0 {
		i = a3
		j = 0
		h = r
		k = ao
		l = aH
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto af
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	A = Fn3164(m, r, ap)
	a = m.M
	if A == 0 {
		i = a3
		j = ap
		h = r
		k = 0
		l = aH
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ah:
	hn = m.G5
	ho = m.G47
	aq = m.Env.PyNumber_Or(m, ho, hn)
	a = m.M
	if aq == 0 {
		H = 23
		I = A
		goto h
	}
	hp = m.G52
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hp
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	ar = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ar == 0 {
		d4 = aq
		goto D
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ai:
	hq = m.G13
	as = Fn3165(m, hq, ar)
	a = m.M
	if as == 0 {
		dp = 0
		i = 23
		j = dp
		h = ar
		k = A
		l = dp
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dq {
		goto aj
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dr
	if dr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	s = Fn3164(m, A, as)
	a = m.M
	if s == 0 {
		d4 = as
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	du = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	aI = 0
	a4 = 24
	hr = m.G5
	hs = m.G26
	at = m.Env.PyNumber_Or(m, hs, hr)
	a = m.M
	if at == aI {
		bt = a4
		bu = s
		bv = aI
		goto r
	}
	ht = m.G52
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ht
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at
	au = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if au == 0 {
		i = a4
		j = at
		h = s
		k = 0
		l = aI
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dw {
		goto am
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dx
	if dx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	hu = m.G13
	av = Fn3165(m, hu, au)
	a = m.M
	if av == 0 {
		i = a4
		j = 0
		h = s
		k = au
		l = aI
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
an:
	B = Fn3164(m, s, av)
	a = m.M
	if B == 0 {
		i = a4
		j = av
		h = s
		k = 0
		l = aI
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	dC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	hv = m.G5
	hw = m.G10
	aw = m.Env.PyNumber_Or(m, hw, hv)
	a = m.M
	if aw == 0 {
		H = 25
		I = B
		goto h
	}
	hx = m.G52
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hx
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	ax = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ax == 0 {
		d3 = aw
		goto E
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	hy = m.G13
	ay = Fn3165(m, hy, ax)
	a = m.M
	if ay == 0 {
		dG = 0
		i = 25
		j = dG
		h = ax
		k = B
		l = dG
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ar:
	az = Fn3164(m, B, ay)
	a = m.M
	if az == 0 {
		d3 = ay
		goto E
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto as
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dK
	if dK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	dL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dL {
		goto at
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dM
	if dM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	hz = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hz
	aA = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if aA == 0 {
		t = 16
		u = az
		v = 0
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
au:
	hA = m.G13
	aB = Fn3165(m, hA, aA)
	a = m.M
	if aB == 0 {
		aJ = 16
		aK = aA
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dP {
		goto av
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dQ
	if dQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	hB = m.G52
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aB
	aC = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if aC == 0 {
		t = 15
		u = aB
		v = 0
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dR {
		goto aw
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dS
	if dS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aw:
	hC = m.G13
	aD = Fn3165(m, hC, aC)
	a = m.M
	if aD == 0 {
		aJ = 15
		aK = aC
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dT {
		goto ax
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU
	if dU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	dV = 0
	dW = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[16])))
	hE = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[27])))
	hF = m.Env.PyDict_SetItem(m, hD, hE, aD)
	a = m.M
	if !(dV <= hF) {
		t = 15
		u = aD
		v = dV
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ay:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		goto k
	}
	dZ = 0
	d0 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[16])))
	hH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[36])))
	hI = m.Env.PyDict_SetItem(m, hG, hH, aE)
	a = m.M
	if !(dZ <= hI) {
		t = 1
		u = aE
		v = dZ
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d1 {
		goto g
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d2
	if d2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto g
l:
	w = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = bC
	if w == bC {
		goto a2
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	en = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < en {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = en + 1
a3:
	o = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if o == 0 {
		goto az
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eo + 1
az:
	ep = m.G1
	bD = m.Env.PyCode_NewEmpty(m, ep+2394, ep+24943, b)
	a = m.M
	if bD != 0 {
		goto a4
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		goto aA
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	es = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < es {
		goto aB
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = et
	if et != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	if o == 0 {
		goto f
	}
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eu {
		goto f
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ev
	if ev == 0 {
		e3 = o
		goto aT
	}
	goto f
z:
	hU = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ej = 0
	ek = hU
	goto aR
aN:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ != 0 {
		goto g
	}
	hR = m.G1
	hS = m.G3
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+24943)
	a = m.M
	goto g
s:
	ba = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = w
	if ba == 0 {
		goto t
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ez {
		goto t
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eA
	if eA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
t:
	if aG == 0 {
		goto u
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eB {
		goto u
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC
	if eC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	if aF == 0 {
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eD {
		goto v
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eE
	if eE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	hY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[42])))
	if R != 0 {
		goto a5
	}
	bb = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if bb == 0 {
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(bb))) = e
	eF = m.G1
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[42]))) = bb
	*(*int64)(unsafe.Add(a, uint32(eF)+uint32(_consts[43]))) = 274877906945
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eG {
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eG + 1
	n = e
	goto c
a2:
	ew = 0
	ex = m.G1
	ey = m.Env.PyCode_NewEmpty(m, ex+2394, ex+24943, b)
	a = m.M
	if ey == ew {
		goto f
	}
	aF = ew
	e = ey
	aG = bC
	goto s
a4:
	hW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if hW == o {
		aF = o
		e = bD
		aG = Q
		goto s
	}
	hX = m.Env.PyException_SetTraceback(m, w, o)
	a = m.M
	aF = o
	e = bD
	aG = Q
	goto s
a5:
	hZ = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[43])))
	if J < 1 {
		goto aC
	}
	eH = J + -1
	h0 = *(*int32)(unsafe.Add(a, uint32(R+eH<<3)+4))
	if h0 < b {
		S = J
		goto w
	}
	if J == 1 {
		goto aC
	}
	bc = 0
	bE = eH
a6:
	aQ = int32(uint32(bE-bc)>>1) + bc
	bF = *(*int32)(unsafe.Add(a, uint32(R+aQ<<3)+4))
	if b < bF {
		bG = bc
		bH = aQ
		goto a7
	}
	if b <= bF {
		aR = aQ
		goto a8
	}
	bG = aQ + 1
	bH = bE
a7:
	if bG < bH {
		bc = bG
		bE = bH
		goto a6
	}
	eI = aQ
	eJ = bF
a9:
	aR = eI + base.B2i32(eJ < b)
a8:
	if J <= aR {
		S = aR
		goto w
	}
	bI = R + aR<<3
	h2 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if h2 != b {
		S = aR
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = e
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eK {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eK + 1
ba:
	eL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eL {
		n = e
		goto c
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eM
	if eM != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	n = e
	goto c
w:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[44])))
	if J != h4 {
		K = J
		bd = R
		goto bb
	}
	eN = J + 64
	bK = m.Env.PyMem_Realloc(m, R, eN<<3)
	a = m.M
	if bK == 0 {
		n = e
		goto c
	}
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[44]))) = eN
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[42]))) = bK
	h5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[43])))
	K = h5
	bd = bK
bb:
	if K <= S {
		eV = K
		goto bc
	}
	bM = (K - S) & 3
	if bM == 0 {
		bN = K
		goto bd
	}
	be = K<<3 + bd + -8
	eO = bM
be:
	ii = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(be+8))) = ii
	eP = eO + -1
	if eP != 0 {
		be = be + -8
		eO = eP
		goto be
	}
	bN = K - bM
bd:
	if 4294967292 < uint32(S-K) {
		goto bf
	}
	T = bN<<3 + bd + -32
	eQ = bN
bg:
	eR = T + 24
	ij = *(*int64)(unsafe.Add(a, uint32(eR)))
	*(*int64)(unsafe.Add(a, uint32(T+32))) = ij
	eS = T + 16
	ik = *(*int64)(unsafe.Add(a, uint32(eS)))
	eT = T + 8
	il = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(eS))) = il
	*(*int64)(unsafe.Add(a, uint32(eR))) = ik
	im = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(eT))) = im
	eU = eQ + -4
	if S < eU {
		T = T + -32
		eQ = eU
		goto bg
	}
bf:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[43])))
	eV = h7
bc:
	h8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[43]))) = eV + 1
	eW = bd + S<<3
	*(*int32)(unsafe.Add(a, uint32(eW))) = e
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = b
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eX {
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eX + 1
	n = e
	goto c
aC:
	h1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eI = 0
	eJ = h1
	goto a9
aU:
	e6 = 0
	goto aV
}
func Fn3733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fo, b, a2, fp, a3, a4, bE, a5, bF, a6, fq, fr, bG, fs, bH, ft int32
	var bI, ay, bJ, fu, bK, fv, bL, az, fw, a7, fx, a8, bM, a9, bN, fy int32
	var bO, fz, fA, fB, bP, fC, bQ, fD, aA, fE, fF, fG, t, C, bR, c int32
	var bS, bT, fH, ba, fI, V, bU, bV, fJ, fK, fL, bW, w, fM, bX, fN int32
	var bY, fO, fP, x, W, bZ, b0, fQ, fR, bb, bc, b1, b2, b3, b4, X int32
	var I, b5, b6, fS, fT, b7, aB, b8, b9, ca, cb, cc, cd, fU, fV, ce int32
	var fW, cf, fX, fY, y, fZ, cg, f0, bd, f1, Y, ch, ci, f2, f3, f4 int32
	var cj, J, ck, cl, cm, cn, f5, f6, K, co, f7, cp, f8, cq, f9, z int32
	var cr, ga, gb, q, cs, ct, gc, gd, ge, gf, cu, cv, cw, cx, cy, gg int32
	var cz, be, cA, cB, gh, bf, gi, aC, cC, cD, gj, gk, gl, cE, cF, aD int32
	var cG, bg, g, cH, gm, bh, gn, Z, cI, cJ, gp, gq, gr, cK, u, gs int32
	var cL, gt, cM, gu, gv, A, gw, cN, gx, cO, gy, gz, L, cP, cQ, cR int32
	var cS, gA, gB, gC, F, cT, gD, gE, bi, bj, cU, cV, cW, cX, aa, cY int32
	var N, cZ, c0, f, c1, c2, c3, c4, c5, c6, c7, c8, c9, gF, bk, da int32
	var db, dc, dd, gG, gH, gI, gJ, G, bl, gK, gL, d, de, df, dg, dh int32
	var di, dj, gM, gN, dk, dl, e, dm, gO, dn, gP, do, gQ, gR, r, dp int32
	var dq, dr, gS, gT, ds, ab, dt, bm, du, dv, dw, gU, gV, ac, ad, dx int32
	var dy, bn, bo, dz, dA, D, aE, H, aF, dB, v, dC, dD, dE, dF, dG int32
	var dH, gW, gX, gY, gZ, ae, bp, dI, dJ, g0, dK, g1, g2, g3, g4, g5 int32
	var dL, g6, dM, g7, af, g8, dN, g9, dO, ha, hb, O, dP, dQ, dR, aG int32
	var bq, hc, hd, he, dS, dT, hf, hg, ag, dU, dV, dW, dX, h, p, hh int32
	var ah, hi, hj, br, hk, hl, hm, dY, B, hn, ho, hp, hq, hr, bs, dZ int32
	var d0, hs, ai, d1, d2, ht, d3, hu, d4, hv, hw, P, d5, d6, d7, aH int32
	var bt, hx, hy, hz, d8, d9, hA, hB, aj, ea, eb, ec, ed, Q, hC, hD int32
	var ee, ak, bu, ef, eg, eh, ei, ej, ek, hE, hF, aI, el, em, en, eo int32
	var ep, s, hG, eq, hH, er, hI, hJ, R, es, et, eu, aJ, bv, hK, hL int32
	var hM, ev, ew, hN, hO, E, ex, ey, ez, eA, eB, S, al, am, an, ao int32
	var ap, eC, eD, aK, i, j, k, l, n, o, eE, eF, eG, eH, eI, eJ int32
	var bw, aL, bx, by, bz, bA, eK, bB, eL, eM, eN, aq, aM, aN, aO, T int32
	var aP, aQ, aR, aS, eO, eP, ar, eQ, as, at, au, eR, av, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, bC, bD, e2, U, aw, e3, e4, aT, e5 int32
	var e6, aU, e7, e8, aV, e9, fa, aW, fb, fc, fd, aX, hP, hQ, hR, aY int32
	var fe, ff, aZ, fg, fh, a0, fi, fj, a1, fk, fl, fm, ax int32
	var fn, hS, hT int64
	_, _ = fG, hR
	fo = m.G0
	b = fo - 112
	m.G0 = b
	fn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fn
	a2 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fp
	hS = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hT
	if l3 == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto l
	}
	if a3 == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 74105
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 27635
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aA+124861, b)
	a = m.M
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aZ == 0 {
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fg {
		goto m
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fh
	if fh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 == 0 {
		goto n
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fi {
		goto n
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fj
	if fj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a1 == 0 {
		goto o
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fk {
		goto o
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fl
	if fl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	fm = m.G1
	Fn3457(m, fm+74092, 1042, fm+4472)
	a = m.M
	ax = 0
e:
	m.G0 = b + 112
	return ax
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aY == 0 {
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fe {
		goto d
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ff
	if ff != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 74105
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 27635
	hP = m.G15
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, aX+124861, b+32)
	a = m.M
	goto l
f:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bS + 1
aL:
	bT = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[48])))
	ba = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[49])))
	fI = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fH, ba, fI)
	a = m.M
	if V == 0 {
		goto aM
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		w = V
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bU + 1
	w = V
M:
	fM = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[50])))
	fN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if bY == 0 {
		goto aN
	}
	fO = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, w, bX)
	a = m.M
	x = fO
aO:
	if x != 0 {
		goto aP
	}
	W = 0
	bw = W
	aL = w
	bx = W
	by = W
	bz = W
	bA = W
	eK = 1046
	bB = t
aQ:
	eL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eL {
		goto N
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eM
	if eM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
N:
	eN = m.G1
	Fn3457(m, eN+74092, eK, eN+4472)
	a = m.M
	aq = 0
	if by == aq {
		ar = bw
		eQ = aq
		as = bx
		at = bz
		au = bA
		eR = bB
		av = aq
		goto aR
	}
	aM = bw
	aN = bx
	aO = aq
	T = by
	aP = bz
	aQ = bA
	aR = bB
	aS = aq
p:
	eO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eO {
		goto O
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eP
	if eP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	ar = aM
	eQ = aO
	as = aN
	at = aP
	au = aQ
	eR = aR
	av = aS
aR:
	if au == 0 {
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eS {
		goto q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eT
	if eT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
q:
	if as == 0 {
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eV
	if eV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
r:
	if ar == 0 {
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if at == 0 {
		goto t
	}
	eY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eY {
		goto t
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eZ
	if eZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	if av == 0 {
		goto u
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e0 {
		goto u
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e1
	if e1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	U = eQ
	aw = eR
P:
	e3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e3 {
		goto Q
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e4
	if e4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT == 0 {
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e5 {
		goto v
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e6
	if e6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aU == 0 {
		goto w
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e7 {
		goto w
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e8
	if e8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aV == 0 {
		goto x
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e9 {
		goto x
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fa
	if fa != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aW == 0 {
		ax = U
		goto e
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fb {
		ax = U
		goto e
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fc
	if fc != 0 {
		ax = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ax = U
	goto e
I:
	if l2 != 2 {
		goto aK
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bM + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bN + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	fy = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bO {
		goto aU
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = bO + 1
aU:
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fA
	fB = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < bP {
		goto aV
	}
	fC = m.G17
	*(*int32)(unsafe.Add(a, uint32(fC))) = bP + 1
aV:
	bQ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	fD = m.G5
	t = fD
	C = bQ
	goto f
J:
	a6 = 0
	fq = m.G1
	fr = Fn3584(m, l3, l1+l2<<2, b+80, a6, b+64, l2, a3, fq+74105, a6)
	a = m.M
	if fr < a6 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bG != 0 {
		ay = bG
		goto aW
	}
	fs = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < bH {
		goto aX
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = bH + 1
aX:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	ay = bI
aW:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bJ != 0 {
		az = bJ
		goto aY
	}
	fu = m.G17
	bK = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < bK {
		goto aZ
	}
	fv = m.G17
	*(*int32)(unsafe.Add(a, uint32(fv))) = bK + 1
aZ:
	bL = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	az = bL
aY:
	if 1 < uint32(l2) {
		t = ay
		C = az
		goto f
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if fw == 0 {
		fd = l2
		goto L
	}
	a7 = l2 + 1
	if a7 == 2 {
		t = ay
		C = az
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b+64+a7<<2)))
	if fx == 0 {
		fd = a7
		goto L
	}
	t = ay
	C = az
	goto f
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bF {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bF + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	goto J
aJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bE {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bE + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	goto K
y:
	e2 = m.G1
	Fn3457(m, e2+74092, bC, e2+4472)
	a = m.M
	U = 0
	aw = bD
	goto P
z:
	bC = 1046
	bD = t
	goto y
aM:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto a2
	}
	fJ = m.G22
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, bV, fK)
	a = m.M
	if fL == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bW = Fn3476(m, ba)
	a = m.M
	if bW == 0 {
		goto z
	}
	w = bW
	goto M
aN:
	fP = m.Env.PyObject_GetAttr(m, w, bX)
	a = m.M
	x = fP
	goto aO
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	fQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fR = m.G12
	if fQ == fR {
		goto a3
	}
	X = x
	I = 0
	b5 = b + 80 | 4
	b6 = -2147483645
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fT
	b7 = 0
	aB = Fn3468(m, X, b5, b6, b7)
	a = m.M
	if I == b7 {
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	if aB == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	fU = m.G5
	if t != fU {
		z = t
		goto g
	}
	fV = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[52])))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cf == 0 {
		goto a5
	}
	fX = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	y = fX
a6:
	fZ = m.G5
	if y != 0 {
		goto a7
	}
	bC = 1048
	bD = fZ
	goto y
a3:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b1 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b1 + 1
a8:
	b2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b2 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b2 + 1
a9:
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	X = bb
	I = bc
	b5 = b + 80
	b6 = 4
	goto a4
V:
	aM = eF
	aN = eG
	aO = 0
	T = q
	aP = eH
	aQ = eI
	aR = z
	aS = eJ
	goto p
a:
	eE = m.G1
	Fn3457(m, eE+74092, n, eE+4472)
	a = m.M
	eF = i
	eG = j
	eH = k
	eI = l
	eJ = o
	goto V
h:
	cH = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[48])))
	bh = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[53])))
	gn = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bh, gn)
	a = m.M
	if Z == 0 {
		goto ba
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		u = Z
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI + 1
	u = Z
W:
	gs = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[52])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if cM == 0 {
		goto bb
	}
	gu = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	A = gu
bc:
	if A != 0 {
		goto bd
	}
	cP = 0
be:
	cQ = 0
	S = u
	al = cP
	am = cQ
	an = cQ
	ao = 0
	ap = 1057
B:
	eC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	if al == 0 {
		goto bf
	}
	bw = an
	aL = al
	bx = am
	by = q
	bz = ao
	bA = g
	eK = ap
	bB = z
	goto aQ
Y:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cG + 1
	g = bg
	goto h
Z:
	aD = 0
	i = aD
	j = aD
	k = aD
	l = aD
	n = 1056
	o = cF
	goto a
aa:
	if cz == 0 {
		goto bg
	}
	be = m.G18
	cA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= cA {
		g = be
		goto h
	}
	cG = cA
	bg = be
	goto Y
ab:
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	cy = m.G1
	Fn3457(m, cy+74092, 1048, cy+4472)
	a = m.M
	gg = m.G5
	U = 0
	aw = gg
	goto P
g:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	q = m.Env.PyObject_VectorcallMethod(m, gb, b+80, int32(-2147483646), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if q != 0 {
		goto bi
	}
	bC = 1055
	bD = z
	goto y
a5:
	fY = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	y = fY
	goto a6
a7:
	cg = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[48])))
	bd = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[55])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bd, f1)
	a = m.M
	if Y == 0 {
		goto bj
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		J = Y
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch + 1
	J = Y
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	f5 = m.G17
	f6 = m.G18
	if y == J {
		goto bk
	}
	K = f5
bl:
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < co {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = co + 1
bm:
	f7 = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < cp {
		z = K
		goto g
	}
	f8 = m.G5
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = cq
	if cq != 0 {
		z = K
		goto g
	}
	f9 = m.G5
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	z = K
	goto g
bj:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto bn
	}
	f2 = m.G22
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, ci, f3)
	a = m.M
	if f4 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cj = Fn3476(m, bd)
	a = m.M
	if cj == 0 {
		goto ab
	}
	J = cj
	goto ae
bk:
	K = f6
	goto bl
bi:
	gc = m.G18
	if C == gc {
		goto ah
	}
	gd = m.G17
	if C == gd {
		goto ah
	}
	ge = m.G5
	if C != ge {
		goto bo
	}
ah:
	gf = m.G18
	cz = base.B2i32(C == gf)
	goto aa
bo:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if cu <= cv {
		cz = cv
		goto aa
	}
	cF = cu
	goto Z
bg:
	cB = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[48])))
	bf = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[56])))
	gi = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bf, gi)
	a = m.M
	if aC == 0 {
		goto bp
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cC < 1073741824 {
		cG = cC
		bg = aC
		goto Y
	}
	g = aC
	goto h
bp:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bq
	}
	gj = m.G22
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cD, gk)
	a = m.M
	if gl == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cE = Fn3476(m, bf)
	a = m.M
	if cE != 0 {
		g = cE
		goto h
	}
br:
	cF = 0
	goto Z
C:
	aK = 0
	i = aK
	j = aK
	k = aK
	l = g
	n = 1057
	o = aK
	goto a
ba:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bs
	}
	gp = m.G22
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cJ, gq)
	a = m.M
	if gr == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cK = Fn3476(m, bh)
	a = m.M
	if cK == 0 {
		goto C
	}
	u = cK
	goto W
bb:
	gv = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	A = gv
	goto bc
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cR {
		goto ai
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cS
	if cS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	gA = m.G5
	gB = m.G18
	gC = m.G17
	if t == gA {
		goto bu
	}
	F = gB
bv:
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cT + 1
bw:
	gD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gE = m.G12
	if gD == gE {
		goto bx
	}
	aa = u
	cY = b + 80 | 4
	N = 0
	cZ = -2147483644
by:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	c0 = 0
	f = Fn3468(m, aa, cY, cZ, c0)
	a = m.M
	if N == c0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	c3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	c5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
al:
	if f == 0 {
		goto C
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c9 + 1
bz:
	gF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[57])))
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+52))
	dc = *(*int32)(unsafe.Add(a, uint32(da)+56))
	if dc == 0 {
		goto am
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if dd == 0 {
		goto am
	}
	gG = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, q, bk)
	a = m.M
	G = gG
an:
	if G != 0 {
		goto bA
	}
	bl = 0
	S = f
	al = bl
	am = f
	an = bl
	ao = bl
	ap = 1058
	goto B
bd:
	gw = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[58])))
	gx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if cO == 0 {
		goto bB
	}
	gy = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, A, cN)
	a = m.M
	L = gy
bC:
	if L != 0 {
		goto bt
	}
	cP = A
	goto be
bB:
	gz = m.Env.PyObject_GetAttr(m, A, cN)
	a = m.M
	L = gz
	goto bC
bu:
	F = gC
	goto bv
bx:
	bi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cU {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cU + 1
bD:
	cV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cV {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cV + 1
bE:
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	aa = bi
	cY = b + 80
	N = bj
	cZ = 5
	goto by
am:
	if db == 0 {
		goto bF
	}
	gH = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if gH != 0 {
		gI = Fn3597(m, q, bk)
		a = m.M
		G = gI
		goto an
	}
bF:
	gJ = Fn3598(m, q, bk)
	a = m.M
	G = gJ
	goto an
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	d = m.Env.PyObject_VectorcallMethod(m, gL, b+80, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	di = 0
	if d == 0 {
		dj = 0
		i = dj
		j = f
		k = dj
		l = g
		n = 1058
		o = di
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G27
	if gM != gN {
		goto bG
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		e = c
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
	e = c
ar:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bH:
	gO = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[52])))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if do == 0 {
		goto bI
	}
	gQ = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	r = gQ
bJ:
	dp = 1060
	if r != 0 {
		goto bK
	}
	S = d
	al = 0
	am = f
	an = d
	ao = e
	ap = dp
	goto B
bG:
	dl = m.Env.PyObject_Str(m, c)
	a = m.M
	if dl != 0 {
		e = dl
		goto ar
	}
	i = d
	j = f
	k = 0
	l = g
	n = 1059
	o = di
	goto a
bI:
	gR = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	r = gR
	goto bJ
bK:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dq + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dr = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	ds = 0
	ab = m.Env.PyObject_VectorcallMethod(m, gT, b+80, int32(-2147483645), ds)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		goto E
	}
	bm = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		dv = bm
		goto bM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < du {
		goto E
	}
	dv = du
bM:
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dw
	if dw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if ab == 0 {
		S = d
		al = ds
		am = f
		an = d
		ao = e
		ap = dp
		goto B
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gV = m.G12
	if gU == gV {
		goto bN
	}
	D = 0
	aE = b + 84
	H = d
	aF = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	dB = 0
	v = Fn3468(m, H, aE, aF, dB)
	a = m.M
	if D == dB {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		goto as
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dF
	if dF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dG {
		goto at
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dH
	if dH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	if v != 0 {
		goto bO
	}
	i = d
	j = f
	k = e
	l = g
	n = 1060
	o = 0
	goto a
bN:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dx {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dx + 1
bP:
	dy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dy {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dy + 1
bQ:
	bn = 2
	bo = b + 80
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		D = ad
		aE = bo
		H = ac
		aF = bn
		goto F
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		D = ad
		aE = bo
		H = ac
		aF = bn
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = ad
	aE = bo
	H = ac
	aF = bn
	goto F
bO:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[62])))
	if e == gX {
		goto au
	}
	gY = m.G5
	if e != gY {
		goto bR
	}
	h = v
b:
	p = Fn3601(m, q, -1, 1)
	a = m.M
	if p != 0 {
		goto bS
	}
	i = d
	j = f
	k = e
	l = g
	n = 1065
	o = h
	goto a
au:
	g8 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[63])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dO == 0 {
		goto bT
	}
	ha = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, c, dN)
	a = m.M
	O = ha
bU:
	dP = 1064
	if O != 0 {
		goto bV
	}
	i = d
	j = f
	k = e
	l = g
	n = dP
	o = v
	goto a
bR:
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gZ != 1 {
		h = v
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bp = ae & 32
	dI = int32(uint32(ae)>>2) & 7
	if dI == 1 {
		goto bW
	}
	if dI != 2 {
		goto bX
	}
	if bp == 0 {
		goto bY
	}
	if ae&64 != 0 {
		goto bZ
	}
	dJ = 28
b0:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(e+dJ))))
	af = g0
i:
	if af == 46 {
		goto au
	}
	h = v
	goto b
bX:
	if bp == 0 {
		goto b1
	}
	if ae&64 != 0 {
		goto b2
	}
	dL = 28
b3:
	dM = e + dL
b4:
	g7 = *(*int32)(unsafe.Add(a, uint32(dM)))
	af = g7
	goto i
bY:
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(g4))))
	af = g5
	goto i
bW:
	if bp == 0 {
		goto b5
	}
	if ae&64 != 0 {
		goto b6
	}
	dK = 28
b7:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+dK))))
	af = g1
	goto i
bZ:
	dJ = 20
	goto b0
b5:
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2))))
	af = g3
	goto i
b6:
	dK = 20
	goto b7
b1:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dM = g6
	goto b4
b2:
	dL = 20
	goto b3
bT:
	hb = m.Env.PyObject_GetAttr(m, c, dN)
	a = m.M
	O = hb
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dQ = b + 84
	dR = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[64])))
	bq = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[65])))
	if bq != hc {
		goto b8
	}
	dS = 24
b9:
	dT = *(*int32)(unsafe.Add(a, uint32(aG+dS)))
	if dT == 0 {
		goto av
	}
	hf = m.T0[dT].(func(*base.Module, int32, int32, int32, int32) int32)(m, aG, dQ, -2147483646, 0)
	a = m.M
	ag = hf
ca:
	dU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dU {
		goto aw
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dV
	if dV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aw:
	if ag != 0 {
		goto cb
	}
	i = d
	j = f
	k = e
	l = g
	n = dP
	o = v
	goto a
av:
	hg = m.Env.PyObject_VectorcallDict(m, aG, dQ, int32(-2147483646), int32(0))
	a = m.M
	ag = hg
	goto ca
b8:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+85)))
	if hd&8 == 0 {
		goto av
	}
	he = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	dS = he
	goto b9
cb:
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		h = ag
		goto b
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		h = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = ag
	goto b
bS:
	hh = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[60])))
	hi = m.G5
	if ah != hi {
		goto cc
	}
	hj = m.G5
	if p != hj {
		goto j
	}
	ai = 1
k:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto ax
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	if ai == 0 {
		goto cd
	}
	ht = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[66])))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if d4 == 0 {
		goto ce
	}
	hv = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, c, d3)
	a = m.M
	P = hv
cf:
	d5 = 1066
	if P == 0 {
		i = d
		j = f
		k = e
		l = g
		n = d5
		o = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	d6 = b + 84
	d7 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[64])))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[65])))
	if bt != hx {
		goto cg
	}
	d8 = 24
ch:
	d9 = *(*int32)(unsafe.Add(a, uint32(aH+d8)))
	if d9 == 0 {
		goto ay
	}
	hA = m.T0[d9].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, d6, -2147483646, 0)
	a = m.M
	aj = hA
ci:
	ea = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eb
	if eb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	if aj == 0 {
		i = d
		j = f
		k = e
		l = g
		n = d5
		o = h
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		s = aj
		goto c
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	if ed == 0 {
		ep = aj
		goto aA
	}
	s = aj
c:
	hG = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[67])))
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(hH)+72))
	if er == 0 {
		goto cj
	}
	hI = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	R = hI
ck:
	es = 1069
	if R != 0 {
		goto cl
	}
	i = d
	j = f
	k = e
	l = g
	n = es
	o = s
	goto a
aA:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = ep
	goto c
cm:
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto aB
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	if ee != 0 {
		goto cn
	}
	s = h
	goto c
H:
	ef = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ef {
		goto aC
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eg
	if eg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aC:
	eh = m.G1
	Fn3457(m, eh+74092, bu, eh+4472)
	a = m.M
	eF = d
	eG = f
	eH = e
	eI = g
	eJ = h
	goto V
co:
	hs = m.Env.PyUnicode_Equal(m, p, ah)
	a = m.M
	ai = base.B2i32(hs != 0)
	goto k
j:
	dY = 1065
	B = m.Env.PyObject_RichCompare(m, p, ah, int32(2))
	a = m.M
	if B == 0 {
		ak = p
		bu = dY
		goto H
	}
	hn = m.G18
	if B == hn {
		goto aD
	}
	ho = m.G17
	if B == ho {
		goto aD
	}
	hp = m.G5
	if B != hp {
		goto cp
	}
aD:
	hq = m.G18
	bs = base.B2i32(B == hq)
cq:
	dZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dZ {
		goto aE
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d0
	if d0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	if 0 <= bs {
		ai = bs
		goto k
	}
	ak = p
	bu = dY
	goto H
cc:
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hk = m.G10
	if br == hk {
		goto j
	}
	hl = m.G26
	if br != hl {
		goto cr
	}
	if p != ah {
		goto j
	}
	ai = 1
	goto k
cr:
	hm = m.G27
	if br != hm {
		goto j
	}
	if p != ah {
		goto co
	}
	ai = 1
	goto k
cp:
	hr = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bs = hr
	goto cq
cd:
	Q = Fn3601(m, q, -1, 1)
	a = m.M
	if Q != 0 {
		goto cs
	}
	i = d
	j = f
	k = e
	l = g
	n = 1067
	o = h
	goto a
ce:
	hw = m.Env.PyObject_GetAttr(m, c, d3)
	a = m.M
	P = hw
	goto cf
ay:
	hB = m.Env.PyObject_VectorcallDict(m, aH, d6, int32(-2147483646), int32(0))
	a = m.M
	aj = hB
	goto ci
cg:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+85)))
	if hy&8 == 0 {
		goto ay
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	d8 = hz
	goto ch
cs:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[68])))
	ee = Fn3470(m, Q, hD)
	a = m.M
	if 0 <= ee {
		goto cm
	}
	ak = Q
	bu = 1067
	goto H
cn:
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ek + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, hF, b+80, int32(-2147483646), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto aF
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	if aI == 0 {
		i = d
		j = f
		k = e
		l = g
		n = 1068
		o = h
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < en {
		s = aI
		goto c
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eo
	if eo != 0 {
		s = aI
		goto c
	}
	ep = aI
	goto aA
cj:
	hJ = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	R = hJ
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	et = b + 84
	eu = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[64])))
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[65])))
	if bv != hK {
		goto cu
	}
	ev = 24
cv:
	ew = *(*int32)(unsafe.Add(a, uint32(aJ+ev)))
	if ew == 0 {
		goto aG
	}
	hN = m.T0[ew].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, et, -2147483646, 0)
	a = m.M
	E = hN
cw:
	ex = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ex {
		goto aH
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ey
	if ey != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aH:
	if E != 0 {
		goto cx
	}
	i = d
	j = f
	k = e
	l = g
	n = es
	o = s
	goto a
aG:
	hO = m.Env.PyObject_VectorcallDict(m, aJ, et, int32(-2147483646), int32(0))
	a = m.M
	E = hO
	goto cw
cu:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+85)))
	if hL&8 == 0 {
		goto aG
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bv)+28))
	ev = hM
	goto cv
cx:
	ez = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ez {
		goto aI
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eA
	if eA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	eB = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(eB <= 1073741823) {
		aM = d
		aN = f
		aO = E
		T = q
		aP = e
		aQ = g
		aR = z
		aS = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eB + 1
	aM = d
	aN = f
	aO = E
	T = q
	aP = e
	aQ = g
	aR = z
	aS = E
	goto p
bf:
	i = an
	j = am
	k = ao
	l = g
	n = ap
	o = 0
	goto a
}
func Fn4332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, fB, b, fC, bc, bd, bU, fD, fE, C, ay, fF, fG, fH, az, bV int32
	var c, d, fI, fJ, fK, aA, fL, fM, fN, bW, bX, bY, fO, fP, i, be int32
	var fQ, bZ, fR, b0, fS, fT, p, bf, bg, fU, b1, fV, b2, fW, fX, D int32
	var b3, b4, fY, aj, b5, fZ, f0, f1, bh, b6, b7, b8, f2, bi, f3, ak int32
	var b9, ca, f4, f5, f6, cb, h, f7, cc, f8, cd, f9, ga, aB, bj, gb int32
	var ce, gc, cf, gd, ge, aC, cg, gf, gg, bk, bl, ch, ci, cj, ck, S int32
	var al, cl, cm, gh, cn, co, bm, cp, cq, bn, cr, cs, ct, cu, E, gi int32
	var cv, gj, cw, gk, gl, cx, aD, cy, cz, gm, cA, gn, cB, gp, gq, j int32
	var cC, gr, cD, gs, cE, gt, gu, u, cF, cG, cH, gv, cI, gw, cJ, gx int32
	var gy, cK, cL, cM, cN, gz, cO, gA, cP, gB, gC, q, cQ, bo, gD, cR int32
	var gE, cS, gF, gG, r, cT, cU, gH, cV, gI, cW, gJ, gK, cX, cY, cZ int32
	var c0, gL, c1, gM, c2, gN, gO, k, c3, gP, c4, gQ, c5, gR, gS, v int32
	var c6, c7, c8, gT, c9, gU, da, gV, gW, db, dc, dd, de, df, bp, F int32
	var gX, dg, gY, dh, gZ, g0, di, dj, dk, dl, dm, bq, G, g1, dn, g2 int32
	var do, g3, g4, dp, dq, dr, ds, g5, dt, g6, du, g7, g8, s, dv, br int32
	var g9, dw, ha, dx, hb, hc, t, dy, dz, hd, dA, he, dB, hf, hg, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, hh, dK, hi, hj, dL, bs, hk, dM, hl int32
	var dN, hm, hn, e, ho, dO, hp, dP, hq, hr, l, dQ, dR, H, hs, w int32
	var n, dS, ht, hu, am, an, dT, dU, bt, bu, dV, dW, aE, I, x, aF int32
	var hv, hw, f, dX, dY, dZ, d0, d1, d2, d3, hx, hy, hz, hA, d4, d5 int32
	var d6, T, hB, hC, hD, hE, d7, hF, hG, U, d8, d9, ea, V, hH, hI int32
	var bv, aG, y, eb, ec, ed, ee, hJ, hK, hL, hM, o, ef, eg, eh, hN int32
	var hO, bw, bx, ei, ej, ek, el, ao, W, em, en, aH, eo, ep, eq, er int32
	var es, by, et, eu, ap, aq, ar, ev, ew, bz, bA, bB, aI, bC, aJ, ex int32
	var bD, ey, X, hP, hQ, as, ez, Y, eA, Z, eB, aa, aK, hR, hS, at int32
	var hT, eC, eD, au, eE, g, eF, hU, eG, hV, eH, hW, hX, bE, aL, eI int32
	var eJ, hY, hZ, h0, h1, h2, h3, ab, h4, aM, aN, h5, h6, h7, bF, eK int32
	var eL, eM, eN, bG, eO, eP, eQ, eR, h8, h9, ia, eS, J, K, L, bH int32
	var aO, aP, bI, bJ, bK, bL, bM, eT, aQ, aR, aS, aT, aU, eU, eV, N int32
	var eW, eX, eY, ib, ic, bN, id, eZ, av, e0, e1, ie, ig, aV, bO, e2 int32
	var e3, e4, e5, e6, bP, aw, e7, ac, e8, e9, fa, fb, fc, fd, aW, fe int32
	var ff, fg, z, A, B, fh, bQ, fi, ad, ae, af, ag, ah, aX, aY, O int32
	var aZ, a0, a1, a2, fj, fk, fl, fm, a3, ai, a4, bR, a5, a6, fn, fo int32
	var fp, fq, fr, bS, a7, a8, a9, ba, fs, ft, P, Q, R, fu, fv, fw int32
	var fx, bb, fy, fz, fA, ax int32
	var ih int64
	_, _ = fH, fN
	bT = 0
	fB = m.G0
	b = fB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	fC = m.G1
	ih = *(*int64)(unsafe.Add(a, uint32(fC)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ih
	if l3 == bT {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto b
	}
	if bc == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 72512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 125320
	fL = m.G15
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, aA+124861, b)
	a = m.M
b:
	fA = m.G1
	Fn4121(m, fA+72494, 1320, fA+3506)
	a = m.M
	ax = 0
f:
	m.G0 = b + 128
	return ax
g:
	if R == 0 {
		goto j
	}
	fu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fu {
		goto j
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fv
	if fv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	if Q == 0 {
		goto k
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto k
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fx
	if fx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb == 0 {
		ax = P
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fy {
		ax = P
		goto f
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fz
	if fz != 0 {
		ax = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	ax = P
	goto f
D:
	fs = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fs {
		P = a8
		Q = a9
		R = ba
		goto g
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ft
	if ft != 0 {
		P = a8
		Q = a9
		R = ba
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	P = a8
	Q = a9
	R = ba
	goto g
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fn {
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fo
	if fo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
m:
	if ai == 0 {
		goto n
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fp {
		goto n
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fq
	if fq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	fr = m.G1
	Fn4121(m, fr+72494, bR, fr+3506)
	a = m.M
	bS = 0
	if a3 == bS {
		P = bS
		Q = a4
		R = a5
		goto g
	}
	a7 = a3
	a8 = bS
	a9 = a4
	ba = a5
	goto D
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a2 == 0 {
		goto o
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fj {
		goto o
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fk
	if fk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
o:
	if O == 0 {
		goto p
	}
	fl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fl {
		goto p
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fm
	if fm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	a3 = aX
	ai = aY
	a4 = aZ
	bR = a0
	a5 = a1
	goto l
c:
	aX = ad
	aY = 0
	O = ae
	aZ = af
	a0 = ag
	a1 = ah
	goto h
q:
	fi = 0
	ad = bg
	ae = i
	af = fi
	ag = bQ
	ah = fi
	goto c
a:
	fh = 0
	ad = z
	ae = fh
	af = fh
	ag = A
	ah = B
	goto c
az:
	aW = 0
	Fn4169(m, ac, aW, aW, aW)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fe {
		goto E
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ff
	if ff != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fg
	z = aW
	A = bN
	B = fg
	goto a
F:
	fd = 0
	z = fd
	A = fc
	B = fd
	goto a
G:
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		goto H
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	eY = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	bN = 1328
	id = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	av = Fn4261(m, b+104, 3, id+50, eZ<<25>>31+int32(uint32(eZ)>>2)&7)
	a = m.M
	if av == 0 {
		bQ = bN
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e0 {
		goto I
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e1
	if e1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ig = m.G12
	if ie == ig {
		goto aA
	}
	e6 = b + 64
	bP = 0
	aw = i
	e7 = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	ac = Fn4130(m, aw, e6, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	Fn4106(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e8 {
		goto J
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e9
	if e9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
J:
	fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fa {
		goto K
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fb
	if fb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
K:
	if ac != 0 {
		goto az
	}
	fc = bN
	goto F
aC:
	b8 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[73])))
	bi = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[74])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bi, f3)
	a = m.M
	if ak == 0 {
		goto aD
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b9 {
		h = ak
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b9 + 1
	h = ak
L:
	f7 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[75])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if cd == 0 {
		goto aE
	}
	f9 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	aB = f9
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	if aB != 0 {
		goto aG
	}
	bj = 0
	a3 = bj
	ai = h
	a4 = bj
	bR = 1330
	a5 = bj
	goto l
aH:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[76])))
	i = Fn4118(m, fP)
	a = m.M
	if i != 0 {
		goto aI
	}
	be = 0
	a3 = bY
	ai = be
	a4 = be
	bR = 1328
	a5 = be
	goto l
aJ:
	if C == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
r:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[75])))
	fK = m.Env.PyObject_HasAttrWithError(m, c, fJ)
	a = m.M
	switch fK + 1 {
	case 0:
		aX = d
		aY = d
		O = d
		aZ = d
		a0 = 1327
		a1 = d
		goto h
	case 1:
		goto aH
	default:
		goto aC
	}
B:
	if l2 != 1 {
		goto ay
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bV + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	c = az
	goto r
C:
	fD = m.G1
	fE = Fn4214(m, l3, l1+l2<<2, b+104, b+56, l2, bc, fD+72512)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fE < 0 {
		goto aJ
	}
	if l2 != 0 {
		c = C
		goto r
	}
	if C != 0 {
		c = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 72512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 125320
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, ay+124861, b+32)
	a = m.M
	goto b
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bU + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	goto C
aI:
	fQ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[77])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if b0 == 0 {
		goto aM
	}
	fS = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	p = fS
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	bf = 1329
	bg = 0
	if p == bg {
		bQ = bf
		goto q
	}
	fU = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[78])))
	fV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if b2 == 0 {
		goto aO
	}
	fW = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, p, b1)
	a = m.M
	D = fW
aP:
	if D == 0 {
		bQ = bf
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	fY = m.G1
	aj = m.Env.PyObject_Str(m, D)
	a = m.M
	if aj != 0 {
		goto aQ
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	b6 = b5
aR:
	b7 = 0
	aX = b6
	aY = D
	O = i
	aZ = b7
	a0 = bf
	a1 = b7
	goto h
aM:
	fT = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	p = fT
	goto aN
aO:
	fX = m.Env.PyObject_GetAttr(m, p, b1)
	a = m.M
	D = fX
	goto aP
aQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[79])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	f1 = m.G27
	if f0 == f1 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
		N = aj
		goto G
	}
	bh = Fn4257(m, aj, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	if bh != 0 {
		N = bh
		goto G
	}
	b6 = bg
	goto aR
N:
	z = d
	A = 1330
	B = 0
	goto a
aD:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aS
	}
	f4 = m.G22
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, ca, f5)
	a = m.M
	if f6 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cb = Fn4134(m, bi)
	a = m.M
	if cb == 0 {
		goto N
	}
	h = cb
	goto L
aE:
	ga = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	aB = ga
	goto aF
aG:
	gb = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[80])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cf == 0 {
		goto aT
	}
	gd = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	aC = gd
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	cg = 1330
	if aC != 0 {
		goto aV
	}
	J = 0
	K = h
	L = cg
d:
	bH = 0
	aX = J
	aY = K
	O = bH
	aZ = bH
	a0 = L
	a1 = bH
	goto h
aT:
	ge = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	aC = ge
	goto aU
O:
	eU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eU {
		ad = aQ
		ae = aD
		af = aR
		ag = aT
		ah = aU
		goto c
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eV
	if eV != 0 {
		ad = aQ
		ae = aD
		af = aR
		ag = aT
		ah = aU
		goto c
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ad = aQ
	ae = aD
	af = aR
	ag = aT
	ah = aU
	goto c
s:
	eT = 0
	aQ = bK
	aR = eT
	aS = bL
	aT = bM
	aU = eT
	goto O
t:
	bK = 0
	bL = bI
	bM = bJ
	goto s
i:
	z = aO
	A = aP
	B = 0
	goto a
aV:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gg = m.G12
	if gf == gg {
		goto aW
	}
	S = 0
	al = h
	cl = b + 108
	cm = -2147483646
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	gh = Fn4130(m, al, cl, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gh
	if S == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cp {
		goto P
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cq
	if cq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cr {
		goto Q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cs
	if cs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ct {
		goto R
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cu
	if cu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
R:
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if E == 0 {
		fc = cg
		goto F
	}
	gi = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[81])))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gj)+76))
	if cw == 0 {
		goto aY
	}
	gk = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, c, cv, E)
	a = m.M
	cx = gk
aZ:
	aD = 0
	if aD <= cx {
		goto a0
	}
	bI = E
	bJ = 1330
	goto t
aW:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ch + 1
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ci + 1
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	S = bl
	al = bk
	cl = b + 104
	cm = 3
	goto aX
aY:
	gl = m.Env.PyObject_SetAttr(m, c, cv, E)
	a = m.M
	cx = gl
	goto aZ
a0:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto T
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	gm = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[81])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cB == 0 {
		goto a3
	}
	gp = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	j = gp
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	if j != 0 {
		goto a5
	}
	cC = 0
	z = cC
	A = 1331
	B = cC
	goto a
a3:
	gq = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	j = gq
	goto a4
a5:
	gr = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[82])))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cE == 0 {
		goto a6
	}
	gt = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, j, cD)
	a = m.M
	u = gt
a7:
	if u != 0 {
		goto a8
	}
	bI = j
	bJ = 1331
	goto t
a6:
	gu = m.Env.PyObject_GetAttr(m, j, cD)
	a = m.M
	u = gu
	goto a7
a8:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto U
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	gv = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[82])))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gw)+76))
	if cJ == cH {
		goto a9
	}
	gx = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, c, cI, u)
	a = m.M
	cK = gx
ba:
	cL = 0
	if cL <= cK {
		goto bb
	}
	J = cL
	K = u
	L = 1331
	goto d
a9:
	gy = m.Env.PyObject_SetAttr(m, c, cI, u)
	a = m.M
	cK = gy
	goto ba
bb:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto V
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	gz = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[81])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cP == 0 {
		goto bc
	}
	gB = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	q = gB
bd:
	cQ = 1332
	bo = 0
	if q == bo {
		aO = bo
		aP = cQ
		goto i
	}
	gD = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[83])))
	gE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cS == 0 {
		goto be
	}
	gF = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, q, cR)
	a = m.M
	r = gF
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	if r == 0 {
		J = bo
		K = q
		L = cQ
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	gH = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[83])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gI)+76))
	if cW == 0 {
		goto bg
	}
	gJ = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, c, cV, r)
	a = m.M
	cX = gJ
bh:
	cY = 0
	if cY <= cX {
		goto bi
	}
	bK = cY
	bL = r
	bM = 1332
	goto s
bc:
	gC = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	q = gC
	goto bd
be:
	gG = m.Env.PyObject_GetAttr(m, q, cR)
	a = m.M
	r = gG
	goto bf
bg:
	gK = m.Env.PyObject_SetAttr(m, c, cV, r)
	a = m.M
	cX = gK
	goto bh
bi:
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		goto X
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	gL = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[81])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if c2 == 0 {
		goto bj
	}
	gN = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	k = gN
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto bl
	}
	c3 = 0
	z = c3
	A = 1333
	B = c3
	goto a
bj:
	gO = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	k = gO
	goto bk
bl:
	gP = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[84])))
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c5 == 0 {
		goto bm
	}
	gR = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, k, c4)
	a = m.M
	v = gR
bn:
	if v != 0 {
		goto bo
	}
	bI = k
	bJ = 1333
	goto t
bm:
	gS = m.Env.PyObject_GetAttr(m, k, c4)
	a = m.M
	v = gS
	goto bn
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto Y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c8
	gT = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[84])))
	gU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gU)+76))
	if da == c8 {
		goto bp
	}
	gV = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, c, c9, v)
	a = m.M
	db = gV
bq:
	dc = 0
	if dc <= db {
		goto br
	}
	J = dc
	K = v
	L = 1333
	goto d
bp:
	gW = m.Env.PyObject_SetAttr(m, c, c9, v)
	a = m.M
	db = gW
	goto bq
br:
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	df = 1334
	bp = 0
	F = m.Env.PyList_New(m, bp)
	a = m.M
	if F == bp {
		aO = bp
		aP = df
		goto i
	}
	gX = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[85])))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gY)+76))
	if dh == 0 {
		goto bs
	}
	gZ = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, c, dg, F)
	a = m.M
	di = gZ
bt:
	dj = 0
	if di < dj {
		J = dj
		K = F
		L = df
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dk {
		goto aa
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dl
	if dl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	dm = 1335
	bq = 0
	G = m.Env.PyList_New(m, bq)
	a = m.M
	if G == bq {
		aO = bq
		aP = dm
		goto i
	}
	g1 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[86])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(g2)+76))
	if do == 0 {
		goto bu
	}
	g3 = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, c, dn, G)
	a = m.M
	dp = g3
bv:
	dq = 0
	if dp < dq {
		J = dq
		K = G
		L = dm
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dr {
		goto ab
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ds
	if ds != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	g5 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[86])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if du == 0 {
		goto bw
	}
	g7 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	s = g7
bx:
	dv = 1336
	br = 0
	if s == br {
		aO = br
		aP = dv
		goto i
	}
	g9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[87])))
	ha = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dx == 0 {
		goto by
	}
	hb = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, s, dw)
	a = m.M
	t = hb
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if t == 0 {
		J = br
		K = s
		L = dv
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto ac
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	hd = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[87])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(he)+76))
	if dB == 0 {
		goto bA
	}
	hf = m.T0[dB].(func(*base.Module, int32, int32, int32) int32)(m, c, dA, t)
	a = m.M
	dC = hf
bB:
	dD = 0
	if dD <= dC {
		goto bC
	}
	bK = dD
	bL = t
	bM = 1336
	goto s
bs:
	g0 = m.Env.PyObject_SetAttr(m, c, dg, F)
	a = m.M
	di = g0
	goto bt
bu:
	g4 = m.Env.PyObject_SetAttr(m, c, dn, G)
	a = m.M
	dp = g4
	goto bv
bw:
	g8 = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	s = g8
	goto bx
by:
	hc = m.Env.PyObject_GetAttr(m, s, dw)
	a = m.M
	t = hc
	goto bz
bA:
	hg = m.Env.PyObject_SetAttr(m, c, dA, t)
	a = m.M
	dC = hg
	goto bB
bC:
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto ad
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dG
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[88])))
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[89])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dK == dG {
		goto bD
	}
	hi = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, c, dJ, dI)
	a = m.M
	dL = hi
bE:
	bs = 0
	if bs <= dL {
		goto bF
	}
	eS = 1337
bG:
	z = 0
	A = eS
	B = bs
	goto a
bD:
	hj = m.Env.PyObject_SetAttr(m, c, dJ, dI)
	a = m.M
	dL = hj
	goto bE
bF:
	hk = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[82])))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dN == 0 {
		goto bH
	}
	hm = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	e = hm
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if e != 0 {
		goto bJ
	}
	eS = 1338
	goto bG
bH:
	hn = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	e = hn
	goto bI
bJ:
	ho = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[90])))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if dP == 0 {
		goto bK
	}
	hq = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	l = hq
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto bM
	}
	z = e
	A = 1339
	B = bs
	goto a
bK:
	hr = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	l = hr
	goto bL
bM:
	dQ = b + 108
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dR
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4117(m, H, b+100, b+96, b+92)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	w = dR
	n = hs
v:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dS + 1
bN:
	ht = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hu = m.G12
	if ht == hu {
		goto bO
	}
	aE = -2147483647
	I = e
	x = 0
	aF = dQ
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hw
	f = Fn4130(m, I, aF, aE)
	a = m.M
	if x == 0 {
		goto x
	}
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto x
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto ae
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	if f != 0 {
		goto bP
	}
	d1 = 0
	bz = w
	bA = d1
	bB = 1342
	aI = d1
	bC = n
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	aJ = bz
	ex = bA
	bD = bB
	ey = aI
bQ:
	Fn4106(m, ey)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	hP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4106(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4106(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	Fn4106(m, ex)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	if as != 0 {
		goto bR
	}
	ez = 0
	aa = ez
	aK = ez
y:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[92])))
	at = Fn4118(m, hS)
	a = m.M
	if at != 0 {
		goto bS
	}
	aM = aa
	aN = 1347
ag:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4123(m, H, h5, h6, h7)
	a = m.M
	if aM == 0 {
		goto bT
	}
	aQ = e
	aR = aJ
	aS = aM
	aT = aN
	aU = l
	goto O
ah:
	aJ = f
	ex = 0
	bD = ev
	ey = ew
	goto bQ
bU:
	bz = f
	bA = 0
	bB = ap
	aI = aq
	bC = ar
	goto af
bO:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dT {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dT + 1
bV:
	dU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dU {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dU + 1
bW:
	bt = 2
	bu = b + 104
	dV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dV {
		aE = bt
		I = am
		x = an
		aF = bu
		goto w
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dW
	if dW != 0 {
		aE = bt
		I = am
		x = an
		aF = bu
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aE = bt
	I = am
	x = an
	aF = bu
	goto w
bP:
	if w == 0 {
		goto z
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d2 {
		goto z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d3
	if d3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	hx = m.G18
	if f == hx {
		goto ai
	}
	hy = m.G17
	if f == hy {
		goto ai
	}
	hz = m.G5
	if f != hz {
		goto bX
	}
ai:
	hA = m.G18
	d6 = base.B2i32(f == hA)
bY:
	if d6 != 0 {
		goto bZ
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	hB = m.G56
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	Fn4169(m, hC, T, T, T)
	a = m.M
	ev = 1344
	ew = T
	goto ah
e:
	goto bU
bX:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto bY
	}
	ap = 1343
	aq = d4
	ar = n
	goto e
bZ:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[93])))
	if hE == 0 {
		goto aj
	}
	d7 = 1345
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[94])))
	U = Fn4118(m, hG)
	a = m.M
	if U != 0 {
		goto b0
	}
	ap = d7
	aq = 0
	ar = n
	goto e
aj:
	bv = 1346
	aG = 0
	y = Fn4131(m, f, aG, aG)
	a = m.M
	if y == aG {
		ap = bv
		aq = aG
		ar = n
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	if ed == 0 {
		goto ak
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee == 0 {
		goto ak
	}
	hJ = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, l, y)
	a = m.M
	o = hJ
al:
	if o != 0 {
		goto b1
	}
	ef = 0
	bz = f
	bA = y
	bB = bv
	aI = ef
	bC = ef
	goto af
b0:
	d8 = m.Env.PyObject_IsInstance(m, f, U)
	a = m.M
	if d8 == -1 {
		ap = d7
		aq = U
		ar = n
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d9 {
		goto am
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ea
	if ea != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	if d8 != 0 {
		goto aj
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	hH = m.G57
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	Fn4169(m, hI, V, V, V)
	a = m.M
	ev = 1345
	ew = V
	goto ah
ak:
	if ec == 0 {
		goto b2
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if hK != 0 {
		hL = Fn4259(m, l, y)
		a = m.M
		o = hL
		goto al
	}
b2:
	hM = Fn4260(m, l, y)
	a = m.M
	o = hM
	goto al
b1:
	eg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	hN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hO = m.G12
	if hN == hO {
		goto b3
	}
	ao = o
	W = 0
	em = -2147483647
	en = dQ
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	aH = Fn4130(m, ao, en, em)
	a = m.M
	if W == 0 {
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto A
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	eq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eq {
		goto ao
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = er
	if er != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ao:
	if aH != 0 {
		goto b5
	}
	es = 0
	ap = bv
	aq = es
	ar = es
	goto e
b3:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ei {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ei + 1
b6:
	ej = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ej {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ej + 1
b7:
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto ap
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	ao = bw
	W = bx
	em = 2
	en = b + 104
	goto b4
b5:
	by = 0
	et = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < et {
		w = f
		n = by
		goto v
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eu
	if eu != 0 {
		w = f
		n = by
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	w = f
	n = by
	goto v
bR:
	Y = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	eA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eA + 1
b8:
	Z = *(*int32)(unsafe.Add(a, uint32(as)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	if Z == 0 {
		aa = Y
		aK = 0
		goto y
	}
	eB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eB {
		aa = Y
		aK = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eB + 1
	aa = Y
	aK = Z
	goto y
bT:
	ad = e
	ae = 0
	af = aJ
	ag = aN
	ah = l
	goto c
b9:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eK {
		goto aq
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eL
	if eL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eM {
		goto ar
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eN
	if eN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eO {
		goto as
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = eP
	if eP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto at
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4123(m, H, h8, h9, ia)
	a = m.M
	a7 = e
	a8 = bE
	a9 = aJ
	ba = l
	goto D
bS:
	hT = Fn4159(m, aa, at)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eC {
		goto au
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eD
	if eD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	Fn4160(m, H, aa, as, aK)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	if hT == au {
		aM = au
		aN = bD
		goto ag
	}
	eE = m.G1
	Fn4121(m, eE+72494, bD, eE+3506)
	a = m.M
	Fn4122(m, H, b+116, b+120, b+124)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eF {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eF + 1
ca:
	hU = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[95])))
	hV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if eH == 0 {
		goto cb
	}
	hW = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, g, eG)
	a = m.M
	bE = hW
cc:
	if bE != 0 {
		goto b9
	}
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Fn4267(m, aL, b+76, b+72, b+68)
	a = m.M
	Fn4122(m, aL, b+88, b+84, b+80)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4123(m, aL, hY, hZ, h0)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn4160(m, aL, h1, h2, h3)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aM = h4
	aN = 1348
	goto ag
cb:
	hX = m.Env.PyObject_GetAttr(m, g, eG)
	a = m.M
	bE = hX
	goto cc
aA:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = e2 + 1
cd:
	e3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = e3 + 1
ce:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto aw
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	e6 = b + 60
	bP = aV
	aw = bO
	e7 = 2
	goto aB
}
func Fn4646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, fR, b, fS, bi, bj, bW, fT, fU, G, aN, fV, fW, fX, aO, bX int32
	var c, bY, bZ, fY, fZ, b0, R, b1, b2, aP, f0, f1, f2, b3, b4, b5 int32
	var b6, f3, b7, b8, f4, bk, f5, as, b9, ca, f6, f7, f8, cb, s, f9 int32
	var cc, ga, cd, gb, gc, o, ce, cf, cg, ch, gd, bl, ge, at, ci, cj int32
	var gf, gg, gh, ck, S, gi, gj, aQ, bm, cl, cm, cn, co, au, cp, cq int32
	var cr, gk, gl, gm, aR, cs, ct, cu, cv, cw, cx, aS, cy, cz, cA, gn int32
	var bn, gp, av, cB, cC, gq, gr, gs, bo, bp, aw, cD, T, gt, gu, U int32
	var cE, cF, cG, e, cH, cI, cJ, cK, cL, gv, bq, gw, ax, cM, cN, gx int32
	var gy, gz, br, bs, H, gA, cO, gB, cP, gC, gD, p, aT, cQ, cR, gE int32
	var gF, aU, bt, cS, cT, cU, cV, ay, V, cW, cX, cY, I, cZ, c0, c1 int32
	var c2, c3, c4, aV, gG, gH, W, c5, c6, f, c7, c8, c9, da, gI, gJ int32
	var gK, gL, db, dc, dd, gM, gN, gO, gP, de, df, dg, aW, aX, d, g int32
	var bu, bv, gQ, dh, di, dj, dk, dl, dm, gR, az, bw, bx, gS, t, dn int32
	var gT, do, dp, dq, dr, gU, by, gV, aA, ds, dt, gW, gX, gY, du, q int32
	var dv, dw, dx, dy, gZ, g0, g1, g2, v, dz, dA, g3, dB, dC, dD, dE int32
	var g4, aB, dF, dG, dH, dI, dJ, dK, h, bz, dL, g5, dM, dN, J, K int32
	var g6, g7, bA, dO, g8, aC, bB, dP, g9, X, dQ, dR, dS, dT, ha, aY int32
	var hb, hc, hd, dU, r, he, aZ, hf, hg, hh, dV, dW, w, dX, hi, hj int32
	var dY, hk, hl, dZ, d0, d1, d2, d3, L, d4, d5, d6, d7, hm, bC, hn int32
	var bD, d8, d9, a0, ea, a1, eb, ec, i, ed, bE, j, ee, ho, aD, ef int32
	var hp, bF, aE, bG, eg, bH, hq, Y, eh, ei, ej, hr, bI, a2, hs, ht int32
	var hu, ek, x, el, hv, hw, hx, em, en, N, eo, ep, hy, bJ, hz, hA int32
	var eq, er, a3, a4, es, et, hB, eu, ev, ew, ex, ey, a5, O, hC, bK int32
	var ez, hD, hE, eA, hF, Z, eB, eC, aa, eD, eE, eF, hG, hH, ab, eG int32
	var eH, hI, hJ, y, hK, eI, hL, eJ, hM, hN, u, eK, eL, eM, hO, hP int32
	var aF, aG, eN, eO, bL, bM, eP, eQ, P, a6, aH, a7, hQ, hR, a8, eR int32
	var eS, eT, eU, aI, aJ, aK, aL, eV, eW, eX, bN, hS, hT, hU, bO, eY int32
	var bP, eZ, a9, ba, bb, e0, e1, e2, e3, e4, e5, e6, e7, bQ, ac, ad int32
	var bR, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, bS, bT, bc, bd, fi int32
	var fj, fk, fl, fm, fn, be, ae, af, ag, ah, fo, fp, bU, fq, ai, aj int32
	var ak, Q, z, k, A, l, B, n, C, D, E, F, bf, fr, fs, bg int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, al, am, an, ao, ap, aq, ar int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, bh, fO, fP, fQ int32
	var aM int32
	var hV int64
	_, _ = fX, f2
	bV = 0
	fR = m.G0
	b = fR - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	fS = m.G1
	hV = *(*int64)(unsafe.Add(a, uint32(fS)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hV
	if l3 == bV {
		goto O
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto b
	}
	if bi == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 71120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP + 125320
	f0 = m.G15
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, aP+124861, b)
	a = m.M
b:
	fQ = m.G1
	Fn4518(m, fQ+71093, 389, fQ+3249)
	a = m.M
	aM = 0
e:
	m.G0 = b + 112
	return aM
h:
	if aq == 0 {
		goto i
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fC {
		goto i
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fD
	if fD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
i:
	if ar == 0 {
		goto j
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fE {
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fF
	if fF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	if ap == 0 {
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fG {
		goto k
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fH
	if fH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	if al == 0 {
		goto l
	}
	fI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fI {
		goto l
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fJ
	if fJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	if an == 0 {
		goto m
	}
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fK {
		goto m
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fL
	if fL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	if ao == 0 {
		goto n
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fM {
		goto n
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fN
	if fN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bh == 0 {
		aM = am
		goto e
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fO {
		aM = am
		goto e
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fP
	if fP != 0 {
		aM = am
		goto e
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aM = am
	goto e
a:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bf == 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fr {
		goto o
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fs
	if fs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto p
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ft {
		goto p
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fu
	if fu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
p:
	if l == 0 {
		goto q
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fv {
		goto q
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fw
	if fw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fx {
		goto r
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fy
	if fy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	fz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fz {
		goto s
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fA
	if fA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	fB = m.G1
	Fn4518(m, fB+71093, C, fB+3249)
	a = m.M
	al = z
	am = 0
	an = A
	ao = B
	ap = D
	aq = E
	ar = F
	goto h
c:
	Q = 0
	z = Q
	k = ai
	A = Q
	l = aj
	B = Q
	n = Q
	C = ak
	D = Q
	E = Q
	F = Q
	goto a
aV:
	b5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f3 = m.G5
	if R == f3 {
		goto t
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[97])))
	bk = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[98])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bk, f5)
	a = m.M
	if as == b7 {
		goto aW
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b9 {
		s = as
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b9 + 1
	s = as
R:
	f9 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[99])))
	ga = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cd == 0 {
		goto aX
	}
	gb = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, s, cc)
	a = m.M
	o = gb
aY:
	ce = 396
	if o == 0 {
		fo = s
		fp = ce
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	ch = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[97])))
	bl = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[100])))
	ge = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bl, ge)
	a = m.M
	if at == 0 {
		goto aZ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ci {
		S = at
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ci + 1
	S = at
U:
	gi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gj = m.G12
	if gi == gj {
		goto a0
	}
	au = o
	cp = 0
	cq = b + 84
	cr = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gl
	gm = Fn4517(m, au, cq, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gm
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cs {
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ct
	if ct != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cu {
		goto V
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cv
	if cv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	cw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
W:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aS == 0 {
		bU = ce
		goto v
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cy {
		goto t
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cz
	if cz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	cA = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[97])))
	bn = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[102])))
	gp = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gn, bn, gp)
	a = m.M
	if av == 0 {
		goto a2
	}
	cB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cB {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cB + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	aw = av
a4:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
a5:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	U = m.Env.PyObject_VectorcallMethod(m, gu, b+80, int32(-2147483647), T)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	cG = 401
	if U == 0 {
		fo = T
		fp = cG
		goto S
	}
	e = Fn4647(m, aw, U)
	a = m.M
	if e == 0 {
		ai = U
		aj = T
		ak = cG
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Y:
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto Z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	cL = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[97])))
	bq = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[104])))
	gw = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bq, gw)
	a = m.M
	if ax == 0 {
		goto a6
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cM {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cM + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	H = ax
a8:
	gA = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[103])))
	gB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if cP == 0 {
		goto a9
	}
	gC = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, H, cO)
	a = m.M
	p = gC
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	aT = 402
	if p != 0 {
		goto bb
	}
	ae = 0
	af = T
	ag = aT
d:
	ah = 0
	z = ah
	k = ae
	A = ah
	l = af
	B = ah
	n = ah
	C = ag
	D = ah
	E = e
	F = ah
	goto a
bc:
	if G == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
bd:
	bZ = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	b0 = 0
	R = m.Env.PyObject_VectorcallMethod(m, fZ, b+80, int32(-2147483646), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if R != 0 {
		goto aV
	}
	ai = 0
	aj = b0
	ak = 395
	goto c
O:
	if l2 != 1 {
		goto aU
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bX + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	c = aO
	goto w
P:
	fT = m.G1
	fU = Fn4602(m, l3, l1+l2<<2, b+80, b+52, l2, bi, fT+71120)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fU < 0 {
		goto bc
	}
	if l2 != 0 {
		c = G
		goto w
	}
	if G != 0 {
		c = G
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 71120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 125320
	fV = m.G15
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aN+124861, b+32)
	a = m.M
	goto b
aT:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bW {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bW + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	goto P
v:
	fq = 0
	ai = fq
	aj = fq
	ak = bU
	goto c
ab:
	bU = 396
	goto v
S:
	ai = 0
	aj = fo
	ak = fp
	goto c
ac:
	ai = o
	aj = 0
	ak = 398
	goto c
aW:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto bg
	}
	f6 = m.G22
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, ca, f7)
	a = m.M
	if f8 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cb = Fn4521(m, bk)
	a = m.M
	if cb == 0 {
		goto ab
	}
	s = cb
	goto R
aX:
	gc = m.Env.PyObject_GetAttr(m, s, cc)
	a = m.M
	o = gc
	goto aY
aZ:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto bh
	}
	gf = m.G22
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, cj, gg)
	a = m.M
	if gh == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ck = Fn4521(m, bl)
	a = m.M
	if ck == 0 {
		goto ac
	}
	S = ck
	goto U
a0:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cl {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cl + 1
bi:
	cm = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cm {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cm + 1
bj:
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	au = bm
	cp = aQ
	cq = b + 80
	cr = 3
	goto a1
a2:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto ae
	}
	gq = m.G22
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, cC, gr)
	a = m.M
	if gs != 0 {
		goto bk
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	ai = bo
	aj = bo
	ak = 401
	goto c
ae:
	bp = Fn4521(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if bp != 0 {
		aw = bp
		goto a4
	}
	bU = 401
	goto v
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
a6:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto af
	}
	gx = m.G22
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, cN, gy)
	a = m.M
	if gz != 0 {
		goto bl
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	ae = br
	af = br
	ag = 402
	goto d
af:
	bs = Fn4521(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	if bs != 0 {
		H = bs
		goto a8
	}
	ae = 0
	af = T
	ag = 402
	goto d
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a9:
	gD = m.Env.PyObject_GetAttr(m, H, cO)
	a = m.M
	p = gD
	goto ba
bb:
	cQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gF = m.G12
	if gE == gF {
		goto bm
	}
	ay = p
	V = 0
	cW = b + 84
	cX = -2147483648
bn:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	I = Fn4517(m, ay, cW, cX)
	a = m.M
	if V == cY {
		goto x
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cZ {
		goto x
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c0
	if c0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ah:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c3
	if I != 0 {
		goto bo
	}
	ae = c3
	af = 0
	ag = aT
	goto d
bm:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cS {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cS + 1
bp:
	cT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cT {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cT + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		goto ai
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	ay = aU
	V = bt
	cW = b + 80
	cX = 1
	goto bn
bo:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
br:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	W = m.Env.PyObject_VectorcallMethod(m, gH, b+80, int32(-2147483647), aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto aj
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if W == 0 {
		ae = aV
		af = I
		ag = aT
		goto d
	}
	f = Fn4647(m, I, W)
	a = m.M
	if f == 0 {
		ae = aV
		af = I
		ag = aT
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c7 {
		goto ak
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c8
	if c8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	c9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c9 {
		goto al
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = da
	if da != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gI = m.G18
	if e == gI {
		goto am
	}
	gJ = m.G17
	if e == gJ {
		goto am
	}
	gK = m.G5
	if e != gK {
		goto bs
	}
am:
	gL = m.G18
	dd = base.B2i32(e == gL)
bt:
	if dd != 0 {
		goto an
	}
	gM = m.G18
	if f == gM {
		goto ao
	}
	gN = m.G17
	if f == gN {
		goto ao
	}
	gO = m.G5
	if f != gO {
		goto bu
	}
ao:
	gP = m.G18
	dg = base.B2i32(f == gP)
bv:
	if dg != 0 {
		goto an
	}
	aW = 0
	aI = aW
	aJ = aW
	aK = aW
	aL = aW
y:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		al = aI
		am = eV
		an = aJ
		ao = aK
		ap = aL
		aq = e
		ar = f
		goto h
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	al = aI
	am = eX
	an = aJ
	ao = aK
	ap = aL
	aq = e
	ar = f
	goto h
ap:
	be = 0
	z = be
	k = fk
	A = be
	l = fl
	B = be
	n = fm
	C = fn
	D = be
	E = e
	F = f
	goto a
aq:
	fj = 0
	fk = fj
	fl = fi
	fm = fj
	fn = 403
	goto ap
bs:
	db = 0
	dc = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dc < db {
		fi = db
		goto aq
	}
	dd = dc
	goto bt
f:
	Fn4501(m, bc)
	a = m.M
	fk = d
	fl = bd
	fm = aX
	fn = 404
	goto ap
ar:
	bc = t
	bd = g
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	goto ar
as:
	fh = 0
	z = fh
	k = fd
	A = fh
	l = fe
	B = ff
	n = fg
	C = 405
	D = d
	E = e
	F = f
	goto a
A:
	if ad == 0 {
		goto B
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e8 {
		goto B
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e9
	if e9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	fa = 0
	if ac == fa {
		goto C
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fb {
		goto C
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fc
	if fc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	fd = h
	fe = d
	ff = fa
	fg = bR
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
	*(*int32)(unsafe.Add(a, uint32(e6))) = bQ
	ac = X
	ad = aC
	bR = bQ
	goto A
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e3
	ac = X
	ad = aC
	bR = e5
	goto A
av:
	e3 = e1
	e4 = e2
	e5 = 0
	goto au
g:
	Fn4501(m, ba)
	a = m.M
	e0 = 0
	z = h
	k = i
	A = e0
	l = a9
	B = e0
	n = bb
	C = 406
	D = d
	E = e
	F = f
	goto a
D:
	eZ = 0
	z = h
	k = bP
	A = i
	l = a5
	B = eZ
	n = eZ
	C = ey
	D = d
	E = e
	F = f
	goto a
E:
	eY = 0
	z = h
	k = eY
	A = i
	l = bO
	B = ab
	n = eY
	C = 408
	D = d
	E = e
	F = f
	goto a
bw:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	hS = m.G1
	hT = m.G6
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+48711)
	a = m.M
	ac = J
	ad = K
	bR = bN
	goto A
an:
	aX = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == aX {
		bc = aX
		bd = aX
		goto f
	}
	g = m.Env.PySequence_List(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	bu = 0
	if g == bu {
		bc = bu
		bd = bu
		goto f
	}
	bv = 0
	gQ = m.Env.PyList_Sort(m, g)
	a = m.M
	if gQ < bv {
		bc = bv
		bd = bv
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dh {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dh + 1
bx:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		goto aw
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dk
	if dk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gR <= dm {
		aB = di
		dF = dl
		goto ax
	}
	az = 0
	bw = dl
	bx = dm
by:
	gS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t = *(*int32)(unsafe.Add(a, uint32(gS+bx<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dn {
		do = bx
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dn + 1
	gT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	do = gT
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = do + 1
	if az == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	dr = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[97])))
	by = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[104])))
	gV = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gU, by, gV)
	a = m.M
	if aA == 0 {
		goto bA
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ds {
		q = aA
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ds + 1
	q = aA
ay:
	dv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+52))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+56))
	if dx == 0 {
		goto az
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if dy == 0 {
		goto az
	}
	gZ = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, q, t)
	a = m.M
	v = gZ
aA:
	if v != 0 {
		goto bB
	}
	bS = 0
	bT = q
	goto z
bu:
	de = 0
	df = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if df < de {
		fi = de
		goto aq
	}
	dg = df
	goto bv
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dG {
		goto aB
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	if dH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	if aB == 0 {
		goto G
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dI {
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dJ
	if dJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	dK = 0
	h = m.Env.PyList_New(m, dK)
	a = m.M
	if h != 0 {
		goto bC
	}
	bz = 0
	fd = bz
	fe = dK
	ff = bz
	fg = bz
	goto as
bD:
	aB = t
	dF = dD
	goto ax
bA:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto aC
	}
	gW = m.G22
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dt, gX)
	a = m.M
	if gY != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	goto ar
aC:
	du = Fn4521(m, by)
	a = m.M
	if du != 0 {
		q = du
		goto ay
	}
	bS = bw
	bT = 0
	goto z
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
az:
	if dw == 0 {
		goto bF
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if g0 != 0 {
		g1 = Fn4609(m, q, t)
		a = m.M
		v = g1
		goto aA
	}
bF:
	g2 = Fn4610(m, q, t)
	a = m.M
	v = g2
	goto aA
bB:
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dz {
		goto aD
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aD:
	g3 = m.Env.PyDict_SetItem(m, d, t, v)
	a = m.M
	if g3 != 0 {
		bS = v
		bT = 0
		goto z
	}
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto aE
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aE:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dE < g4 {
		az = t
		bw = dD
		bx = dE
		goto by
	}
	goto bD
bC:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dL
	g5 = m.Env.PyDict_Size(m, d)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dM + 1
bG:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	J = dL
	K = dN
bH:
	g6 = m.Env.PyDict_Size(m, d)
	a = m.M
	if g5 != g6 {
		goto bw
	}
	g7 = m.Env.PyDict_Next(m, d, b+100, b+68, b+56)
	a = m.M
	if g7 == 0 {
		goto bI
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dO {
		aC = bA
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dO + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aC = g8
bJ:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dP {
		X = bB
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dP + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = g9
bK:
	if K == 0 {
		goto H
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dQ {
		goto H
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dR
	if dR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if J == 0 {
		goto I
	}
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto I
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	ha = m.G1
	aY = m.Env.PyObject_Repr(m, aC)
	a = m.M
	if aY != 0 {
		goto bL
	}
	e6 = b + 104
	e7 = X
	goto at
bI:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eb {
		goto aF
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ec
	if ec != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	Fn4501(m, K)
	a = m.M
	Fn4501(m, J)
	a = m.M
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i != 0 {
		goto bM
	}
	ed = 0
	a9 = a1
	ba = ed
	bb = ed
	goto g
bN:
	ea = 0
	e3 = ea
	e4 = ea
	e5 = L
	goto au
bL:
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[107])))
	hc = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hd = m.G27
	if hc == hd {
		r = aY
		goto aG
	}
	dU = Fn4616(m, aY, hb)
	a = m.M
	if dU != 0 {
		r = dU
		goto aG
	}
	dW = 0
bO:
	e1 = 0
	e2 = dW
	goto av
aH:
	dX = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	dY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	hk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d0 = 25
	d1 = 31
	d2 = 2
	d3 = 7
	L = Fn4631(m, b+80, 4, hk+hl+23, dZ<<(uint(d0)%32)>>(uint(d1)%32)+int32(uint32(dZ)>>(uint(d2)%32))&d3|(dY<<(uint(d0)%32)>>(uint(d1)%32)+int32(uint32(dY)>>(uint(d2)%32))&d3))
	a = m.M
	if L == 0 {
		e1 = w
		e2 = r
		goto av
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d4 {
		goto aI
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d5
	if d5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aI:
	d6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d6 {
		goto aJ
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d7
	if d7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aJ:
	hm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hm <= bC {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bC + 1
	hn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(hn+bC<<2))) = L
	a0 = 0
J:
	if a0 == 0 {
		J = X
		K = aC
		goto bH
	}
	goto bN
aG:
	he = m.G1
	aZ = m.Env.PyObject_Repr(m, X)
	a = m.M
	if aZ == 0 {
		e6 = b + 108
		e7 = r
		goto at
	}
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[107])))
	hg = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	hh = m.G27
	if hg == hh {
		w = aZ
		goto aH
	}
	dV = Fn4616(m, aZ, hf)
	a = m.M
	if dV != 0 {
		w = dV
		goto aH
	}
	dW = r
	goto bO
bP:
	bD = m.Env.PyList_Append(m, h, L)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		a0 = bD
		goto J
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		a0 = bD
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	a0 = bD
	goto J
bM:
	bE = 0
	j = m.Env.PySequence_List(m, e)
	a = m.M
	if j == bE {
		a9 = a1
		ba = bE
		bb = bE
		goto g
	}
	ee = 0
	ho = m.Env.PyList_Sort(m, j)
	a = m.M
	if !(ee <= ho) {
		a9 = j
		ba = 0
		bb = ee
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + 1
	if aD == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= hp {
		goto bQ
	}
	eu = 0
	ev = ef
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto aK
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	Fn4501(m, eu)
	a = m.M
	ey = 407
	a5 = 0
	O = m.Env.PyList_New(m, int32(1))
	a = m.M
	if O != 0 {
		goto bS
	}
	bP = 0
	goto D
bQ:
	bF = 0
	aE = bF
	bG = ef
	eg = bF
	bH = bF
bT:
	hq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(hq+bH)))
	eh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eh {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh + 1
bU:
	if aE == 0 {
		goto L
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ei {
		goto L
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ej
	if ej != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
L:
	hr = m.G1
	bI = 0
	a2 = m.Env.PyObject_Repr(m, Y)
	a = m.M
	if a2 == bI {
		a3 = bI
		a4 = bG
		goto M
	}
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[107])))
	ht = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	hu = m.G27
	if ht == hu {
		x = a2
		goto bV
	}
	ek = Fn4616(m, a2, hs)
	a = m.M
	if ek == 0 {
		a3 = bI
		a4 = bG
		goto M
	}
	x = ek
bV:
	el = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	hx = *(*int32)(unsafe.Add(a, uint32(x)+8))
	em = hx + 19
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = em
	en = *(*int32)(unsafe.Add(a, uint32(x)+16))
	N = Fn4631(m, b+68, 3, em, en<<25>>31+int32(uint32(en)>>2)&7)
	a = m.M
	if N != 0 {
		goto bW
	}
	a3 = x
	a4 = 0
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	a9 = a3
	ba = Y
	bb = j
	goto g
bX:
	eu = Y
	ev = es
	goto bR
aL:
	es = 0
	et = eg + 1
	hB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if et < hB {
		aE = Y
		bG = es
		eg = et
		bH = bH + 4
		goto bT
	}
	goto bX
bW:
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto aM
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ep
	if ep != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	hy = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if !(hy <= bJ) {
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = bJ + 1
		hz = *(*int32)(unsafe.Add(a, uint32(i)+12))
		*(*int32)(unsafe.Add(a, uint32(hz+bJ<<2))) = N
		goto aL
	}
	hA = m.Env.PyList_Append(m, i, N)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eq {
		goto aN
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = er
	if er != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	if hA == 0 {
		goto aL
	}
	a3 = 0
	a4 = N
	goto M
bS:
	hC = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[111])))
	ez = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ez {
		eA = bK
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ez + 1
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[111])))
	eA = hE
bY:
	hF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(hF))) = eA
	Z = m.Env.PyNumber_Add(m, O, h)
	a = m.M
	if Z == 0 {
		bP = O
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eB {
		goto aO
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eC
	if eC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	aa = m.Env.PyNumber_Add(m, Z, i)
	a = m.M
	if aa == 0 {
		eD = 0
		z = h
		k = eD
		A = i
		l = a5
		B = eD
		n = Z
		C = ey
		D = d
		E = e
		F = f
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eE {
		goto aP
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eF
	if eF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[112])))
	ab = m.Env.PyUnicode_Join(m, hH, aa)
	a = m.M
	if ab == 0 {
		bP = aa
		goto D
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		goto aQ
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[98])))
	y = Fn4512(m, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if y == 0 {
		bO = a5
		goto E
	}
	hK = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[99])))
	hL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if eJ == 0 {
		goto bZ
	}
	hM = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, y, eI)
	a = m.M
	u = hM
b0:
	if u == 0 {
		bO = a5
		goto E
	}
	eK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eK {
		goto aR
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eL
	if eL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eM
	hO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hP = m.G12
	if hO == hP {
		goto b1
	}
	P = u
	a6 = -2147483646
	aH = eM
	a7 = b + 60
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	hQ = m.G61
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hR
	a8 = Fn4517(m, P, a7, a6)
	a = m.M
	Fn4501(m, aH)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eR {
		goto aS
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eS
	if eS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aS:
	if a8 != 0 {
		goto b2
	}
	bO = 0
	goto E
bZ:
	hN = m.Env.PyObject_GetAttr(m, y, eI)
	a = m.M
	u = hN
	goto b0
b1:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eN {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eN + 1
b3:
	eO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eO {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eO + 1
b4:
	bL = 3
	bM = b + 56
	eP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eP {
		P = aF
		a6 = bL
		aH = aG
		a7 = bM
		goto N
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eQ
	if eQ != 0 {
		P = aF
		a6 = bL
		aH = aG
		a7 = bM
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	P = aF
	a6 = bL
	aH = aG
	a7 = bM
	goto N
b2:
	eT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eT {
		aI = h
		aJ = i
		aK = ab
		aL = d
		goto y
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eU
	if eU != 0 {
		aI = h
		aJ = i
		aK = ab
		aL = d
		goto y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aI = h
	aJ = i
	aK = ab
	aL = d
	goto y
}
func Fn6064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, b, a5, dB, al, a6, aC, a7, aD, a8, dC, dD, aE, a9, aF, ba int32
	var am, dE, dF, dG, dH, dI, bb, aG, aH, bc, dJ, bd, be, aI, C, D int32
	var dK, dL, dM, dN, bf, bg, k, aJ, dO, aK, dP, L, bh, bi, dQ, dR int32
	var dS, bj, l, dT, dU, aL, aM, bk, bl, bm, bn, u, E, bo, bp, dV int32
	var bq, dW, v, br, e, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, dX int32
	var dY, dZ, bC, bD, bE, bF, d0, aN, an, bG, d, d1, d2, d3, aO, d4 int32
	var bH, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, ao, bI, eg, aP int32
	var eh, N, bJ, bK, ei, ej, ek, bL, n, el, bM, em, bN, en, eo, o int32
	var bO, bP, ep, eq, aQ, aR, bQ, bR, bS, bT, F, O, bU, bV, c, bW int32
	var bX, bY, bZ, er, b0, es, b1, et, eu, p, ev, b2, ew, b3, ex, ey int32
	var f, b4, b5, ez, eA, eB, eC, b6, b7, b8, b9, ca, cb, cc, ap, cd int32
	var eD, ce, cf, P, eE, eF, cg, ch, ci, cj, w, ck, eG, Q, eH, eI int32
	var eJ, eK, eL, q, cl, cm, eM, eN, aS, eO, eP, eQ, R, cn, co, cp int32
	var cq, cr, eR, eS, aT, i, cs, ct, eT, eU, eV, eW, cu, cv, cw, cx int32
	var cy, eX, aU, eY, S, cz, cA, eZ, e0, e1, cB, r, e2, cC, e3, cD int32
	var e4, e5, j, cE, cF, aV, T, e6, e7, e8, e9, U, fa, fb, aW, aX int32
	var cG, cH, cI, cJ, V, cK, G, cL, aq, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, s, cU, cV, ar, cW, cX, cY, cZ, c0, x, fc, fd, W, c1, c2 int32
	var aY, fe, ff, c3, c4, c5, c6, c7, c8, c9, g, h, da, X, Y, Z int32
	var aa, db, dc, aZ, a0, a1, a2, a3, as, at, au, av, aw, dd, de, ab int32
	var ac, ad, ae, af, ag, ah, ai, df, dg, dh, di, dj, dk, y, z, H int32
	var dl, a4, I, J, K, dm, dn, A, B, do, dp, t, ax, dq, dr, ay int32
	var ds, dt, aj, az, fg, fh, fi, aA, du, dv, aB, dw, dx, dy, ak int32
	var fj, dz int64
	_, _, _, _ = dG, eE, eS, fi
	dA = m.G0
	b = dA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a5 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dB
	fj = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fj
	if l3 == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto d
	}
	if al == 0 {
		goto w
	}
	a6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto x
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 81201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 27635
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, am+124861, b)
	a = m.M
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB == 0 {
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto j
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
j:
	dy = m.G1
	Fn5700(m, dy+81150, 1477, dy+3818)
	a = m.M
	ak = 0
f:
	m.G0 = b + 80
	return ak
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == 0 {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < du {
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dv
	if dv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 81201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 27635
	fg = m.G15
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, az+124861, b+32)
	a = m.M
	goto d
ak:
	aj = C + 2
	goto b
al:
	aj = C + 3
	goto b
g:
	bg = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[115])))
	aK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[116])))
	dP = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aK, dP)
	a = m.M
	if L == 0 {
		goto am
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		l = L
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bh + 1
	l = L
y:
	dT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dU = m.G12
	if dT == dU {
		goto an
	}
	u = 0
	E = l
	bo = b + 64 | 4
	bp = -2147483647
ao:
	dV = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bq = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dW
	v = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[118])))
	if v != 0 {
		goto ap
	}
	bz = u
	bA = E
aq:
	bB = 0
	aZ = bz
	a0 = bB
	a1 = bA
	a2 = bB
	a3 = 1479
ar:
	if aZ == 0 {
		ab = a0
		ac = a1
		ad = a2
		ae = a3
		goto k
	}
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
as:
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dd {
		ab = at
		ac = au
		ad = av
		ae = aw
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	if de != 0 {
		ab = at
		ac = au
		ad = av
		ae = aw
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ab = at
	ac = au
	ad = av
	ae = aw
k:
	if ac == 0 {
		y = ab
		z = ad
		H = ae
		goto c
	}
	af = ab
	ag = ac
	ah = ad
	ai = ae
z:
	df = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < df {
		y = af
		z = ah
		H = ai
		goto c
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg
	if dg != 0 {
		y = af
		z = ah
		H = ai
		goto c
	}
	dh = af
	di = ag
	dj = ah
	dk = ai
at:
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	y = dh
	z = dj
	H = dk
c:
	dl = m.G1
	Fn5700(m, dl+81150, H, dl+3818)
	a = m.M
	a4 = 0
	if y == a4 {
		A = a4
		B = z
		goto l
	}
	I = y
	J = a4
	K = z
m:
	dm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dm {
		A = J
		B = K
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dn
	if dn != 0 {
		A = J
		B = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = J
	B = K
l:
	if B == 0 {
		t = A
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		t = A
		goto h
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		t = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = A
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ax == 0 {
		goto n
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dq {
		goto n
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dr
	if dr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		ak = t
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		ak = t
		goto f
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		ak = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ak = t
	goto f
A:
	bb = (2 - l2) & 3
	if bb == 0 {
		aI = l2
		goto au
	}
	aG = l2
	aH = b + 56 + l2<<2
	bc = bb
av:
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dJ == 0 {
		aj = aG
		goto b
	}
	bd = aG + 1
	be = bc + -1
	if be != 0 {
		aG = bd
		aH = aH + 4
		bc = be
		goto av
	}
	aI = bd
au:
	if uint32(l2+1) < 3 {
		goto g
	}
	C = aI
	D = b + 56 + aI<<2
aw:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if dK == 0 {
		aj = C
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dL != 0 {
		goto ax
	}
	aj = C + 1
	goto b
ah:
	dH = m.G1
	dI = Fn5903(m, l3, a6, b+64, b+56, l2, al, dH+81201)
	a = m.M
	if dI < 0 {
		goto d
	}
	goto A
w:
	if l2 != 2 {
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	goto g
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	dC = m.G1
	dD = Fn5903(m, l3, a6, b+64, b+56, l2, al, dC+81201)
	a = m.M
	if dD < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto A
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	goto x
ax:
	dM = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dM == 0 {
		goto ak
	}
	dN = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dN == 0 {
		goto al
	}
	bf = C + 4
	if bf != 2 {
		C = bf
		D = D + 16
		goto aw
	}
	goto g
o:
	db = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < db {
		y = X
		z = Z
		H = aa
		goto c
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dc
	if dc != 0 {
		y = X
		z = Z
		H = aa
		goto c
	}
	dh = X
	di = Y
	dj = Z
	dk = aa
	goto at
a:
	da = m.G1
	Fn5700(m, da+81150, g, da+3818)
	a = m.M
	I = d
	J = 0
	K = h
	goto m
B:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	g = c7
	h = c9
	goto a
p:
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[119])))
	W = m.Env.PyUnicode_Concat(m, fd, x)
	a = m.M
	if W != 0 {
		goto aC
	}
	af = d
	ag = x
	ah = 0
	ai = 1480
	goto z
q:
	g = 1481
	h = 0
	goto a
C:
	cY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cY {
		goto D
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cZ
	if cZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	c0 = m.G1
	Fn5700(m, c0+81150, cW, c0+3818)
	a = m.M
	I = d
	J = 0
	K = cX
	goto m
E:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto F
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if b9 != 0 {
		goto aD
	}
	s = c
i:
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cU + 1
aE:
	I = d
	J = s
	K = s
	goto m
G:
	b8 = m.G1
	Fn5700(m, b8+81150, 1479, b8+3818)
	a = m.M
	t = 0
	goto h
am:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aF
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bi, dR)
	a = m.M
	if dS == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bj = Fn5703(m, aK)
	a = m.M
	if bj == 0 {
		goto G
	}
	l = bj
	goto y
an:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bk {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk + 1
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bl {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bl + 1
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	u = aM
	E = aL
	bo = b + 64
	bp = 2
	goto ao
aI:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dY = m.G14
	if dX != dY {
		goto I
	}
	dZ = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if dZ == 0 {
		goto I
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if bC <= 1073741823 {
		goto aJ
	}
	d = e
r:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[120])))
	if d2 == 0 {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d3 != 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d4 = m.G27
	if aO != d4 {
		goto aK
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		x = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bH + 1
	x = k
	goto p
ap:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = br + 1
aL:
	e = m.Env.PyObject_Vectorcall(m, E, bo, bp, v)
	a = m.M
	if u == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bs {
		goto s
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if e != 0 {
		goto aI
	}
	by = 0
	bz = by
	bA = by
	goto aq
M:
	if 1073741823 < aN {
		d = an
		goto r
	}
	bG = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		d = an
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = an
	goto r
I:
	bE = m.Env.PySequence_List(m, e)
	a = m.M
	if bE != 0 {
		goto aM
	}
	bF = 0
	X = bF
	Y = e
	Z = bF
	aa = 1479
	goto o
aJ:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	aN = bD
	an = e
	goto M
aM:
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = d0
	an = bE
	goto M
J:
	bI = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[115])))
	aP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[121])))
	eh = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aP, eh)
	a = m.M
	if N == 0 {
		goto aN
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		n = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ + 1
	n = N
N:
	el = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[122])))
	em = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bN == 0 {
		goto aO
	}
	en = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, n, bM)
	a = m.M
	o = en
aP:
	if o != 0 {
		goto aQ
	}
	ar = n
	cW = 1481
	cX = 0
	goto C
aK:
	d5 = m.G26
	if aO != d5 {
		goto aR
	}
	d6 = m.G26
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+44))
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ao = d8
O:
	if ao != 0 {
		x = ao
		goto p
	}
	g = 1480
	h = 0
	goto a
aR:
	d9 = m.G10
	if aO == d9 {
		ea = m.G10
		eb = *(*int32)(unsafe.Add(a, uint32(ea)+44))
		ec = m.T0[eb].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ao = ec
		goto O
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[123])))
	ef = m.Env.PyObject_Format(m, k, ee)
	a = m.M
	ao = ef
	goto O
aN:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aS
	}
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bK, ej)
	a = m.M
	if ek == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bL = Fn5703(m, aP)
	a = m.M
	if bL == 0 {
		goto q
	}
	n = bL
	goto N
aO:
	eo = m.Env.PyObject_GetAttr(m, n, bM)
	a = m.M
	o = eo
	goto aP
aQ:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	ep = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eq = m.G12
	if ep == eq {
		goto aT
	}
	F = 0
	O = o
	bU = b + 68
	bV = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	c = Fn5687(m, O, bU, bV)
	a = m.M
	if F == 0 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	if c == 0 {
		goto q
	}
	er = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[124])))
	es = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b1 == 0 {
		goto aV
	}
	et = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, aJ, b0)
	a = m.M
	p = et
aW:
	if p != 0 {
		goto aX
	}
	g = 1483
	h = c
	goto a
aT:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bQ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bQ + 1
aY:
	bR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bR {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bR + 1
aZ:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	F = aR
	O = aQ
	bU = b + 64
	bV = 2
	goto aU
aV:
	eu = m.Env.PyObject_GetAttr(m, aJ, b0)
	a = m.M
	p = eu
	goto aW
aX:
	ev = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[125])))
	ew = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if b3 == 0 {
		goto a0
	}
	ex = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, p, b2)
	a = m.M
	f = ex
a1:
	if f != 0 {
		goto a2
	}
	X = d
	Y = p
	Z = c
	aa = 1483
	goto o
a0:
	ey = m.Env.PyObject_GetAttr(m, p, b2)
	a = m.M
	f = ey
	goto a1
a2:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto S
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	ez = m.G18
	if f == ez {
		goto T
	}
	eA = m.G17
	if f == eA {
		goto T
	}
	eB = m.G5
	if f != eB {
		goto a3
	}
T:
	eC = m.G18
	b9 = base.B2i32(f == eC)
	goto E
a3:
	b6 = 0
	b7 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if b6 <= b7 {
		b9 = b7
		goto E
	}
	aZ = f
	a0 = d
	a1 = b6
	a2 = c
	a3 = 1483
	goto ar
U:
	as = q
	at = d
	au = cV
	av = c
	aw = 1483
	goto as
aD:
	cc = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[126])))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[127])))
	if cd < 1 {
		goto V
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if eD != 16 {
		goto V
	}
	ce = m.G1
	cf = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[127]))) = cf
	P = *(*int32)(unsafe.Add(a, uint32(ce+1000052+cf<<2)+uint32(_consts[128])))
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = dz
	*(*int64)(unsafe.Add(a, uint32(P))) = dz
	eE = m.Env.PyObject_Init(m, P, ap)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	w = P
a4:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
a5:
	eG = m.G2
	Q = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[129])))
	eI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[130])))
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[131])))
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	eL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	q = Fn6046(m, eH, eG+3039, eI, w, eJ, eK, eL)
	a = m.M
	if q == 0 {
		R = w
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+60)))
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(eN)
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	if eM != aS {
		eO = m.G1
		eP = m.G9
		eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
		m.Env.PyErr_SetString(m, eQ, eO+54900)
		a = m.M
		cV = aS
		goto U
	}
	eR = m.G5
	eS = Fn5718(m, q, eR, b+64)
	a = m.M
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+60)) = uint8(aT)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == aT {
		cV = aT
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	eT = m.G18
	if i == eT {
		goto Y
	}
	eU = m.G17
	if i == eU {
		goto Y
	}
	eV = m.G5
	if i != eV {
		goto a6
	}
Y:
	eW = m.G18
	cv = base.B2i32(i == eW)
a7:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if cv != 0 {
		goto a8
	}
	s = c
	goto i
u:
	cn = 1483
	co = m.G1
	Fn5700(m, co+35090, cn, co+3818)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		g = cn
		h = c
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	cr = 1483
	if cq == 0 {
		c7 = cr
		c8 = R
		c9 = c
		goto B
	}
	g = cr
	h = c
	goto a
V:
	eF = *(*int32)(unsafe.Add(a, uint32(ap)+152))
	cg = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, ap, 0)
	a = m.M
	if cg != 0 {
		w = cg
		goto a4
	}
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ci {
		R = ch
		goto u
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci + 1
	R = cj
	goto u
a6:
	cu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cu {
		cv = cu
		goto a7
	}
	X = d
	Y = i
	Z = c
	aa = 1483
	goto o
a8:
	cy = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[115])))
	aU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[121])))
	eY = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aU, eY)
	a = m.M
	if S == 0 {
		goto a9
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		r = S
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cz + 1
	r = S
aa:
	e2 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[134])))
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cD == 0 {
		goto ba
	}
	e4 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, r, cC)
	a = m.M
	j = e4
bb:
	if j != 0 {
		goto bc
	}
	af = d
	ag = r
	ah = c
	ai = 1484
	goto z
a9:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ab
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cA, e0)
	a = m.M
	if e1 != 0 {
		goto bd
	}
	g = 1484
	h = c
	goto a
ab:
	cB = Fn5703(m, aU)
	a = m.M
	if cB != 0 {
		r = cB
		goto aa
	}
	g = 1484
	h = c
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
ba:
	e5 = m.Env.PyObject_GetAttr(m, r, cC)
	a = m.M
	j = e5
	goto bb
bc:
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto ac
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	aV = 0
	T = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[135])))
	e7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[115])))
	e9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[136])))
	U = Fn5688(m, T+858120, aV, e6, aV, e7, e8, e9)
	a = m.M
	if U == 0 {
		ar = j
		cW = 1485
		cX = c
		goto C
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fb = m.G12
	if fa == fb {
		goto be
	}
	V = j
	cK = b + 68
	G = aV
	cL = -2147483646
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	aq = Fn5687(m, V, cK, cL)
	a = m.M
	if G == 0 {
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		goto v
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cO {
		goto ad
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cP
	if cP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	if aq != 0 {
		goto bg
	}
	g = 1484
	h = c
	goto a
be:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cG {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cG + 1
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cH + 1
bi:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	V = aW
	cK = b + 64
	G = aX
	cL = 3
	goto bf
bg:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		s = aq
		goto i
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	if cT != 0 {
		s = aq
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = aq
	goto i
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		goto ag
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	if c2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	aY = 0
	fe = m.G57
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	Fn5735(m, ff, W, aY, aY)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if !(c3 <= 1073741823) {
		g = 1480
		h = aY
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c4
	c5 = 0
	c6 = 1480
	if c4 != 0 {
		g = c6
		h = c5
		goto a
	}
	c7 = c6
	c8 = W
	c9 = c5
	goto B
}
func Fn7169(m *base.Module, l0 int32) int32 {
	a := m.M
	var eW, d, eX, bm, eY, eZ, e0, bn, bo, az, aM, bp, bq, br, bs, bt int32
	var bu, aN, e1, e2, e3, e4, aO, bv, aP, bw, e5, bx, aQ, e6, by, e7 int32
	var bz, bA, bB, bC, bD, bE, bF, aR, q, af, bG, bH, aS, e8, e9, Q int32
	var aA, G, fa, fb, bI, bJ, fc, bK, bL, aT, ag, fd, fe, aU, aB, aV int32
	var aW, aC, aD, aX, aE, aY, aZ, ff, fg, bM, bN, aF, fh, aG, bO, bP int32
	var fi, bQ, bR, fj, ah, bS, fk, bT, fl, bU, fm, bV, fn, bW, bX, bY int32
	var a0, bZ, fo, fp, fq, b0, b1, fr, b2, fs, ft, b3, ai, b4, b5, b6 int32
	var b7, fu, fv, b8, fw, fx, fy, fz, a1, fA, fB, fC, fD, a2, fE, fF int32
	var b9, fG, fH, y, a3, fI, fJ, fK, aj, fL, fM, aH, R, ca, cb, fN int32
	var fO, fP, cc, cd, ce, fQ, a4, fR, H, cf, fS, cg, S, ch, fT, fU int32
	var fV, ci, cj, ck, cl, a5, fW, fX, a6, fY, v, cm, cn, aI, co, T int32
	var cp, fZ, f0, f1, cq, cr, U, cs, f2, f3, f4, ct, cu, cv, cw, a7 int32
	var f5, f6, a8, f7, w, cx, cy, aJ, cz, V, cA, f8, f9, ga, cB, cC int32
	var W, cD, gb, gc, gd, cE, cF, cG, cH, cI, ge, a9, gf, I, cJ, gg int32
	var cK, X, cL, gh, gi, gj, cM, cN, cO, cP, ba, gk, gl, cQ, gm, J int32
	var cR, gn, cS, Y, cT, gp, gq, gr, cU, cV, cW, cX, bb, gs, gt, cY int32
	var gu, K, cZ, gv, c0, Z, c1, gw, gx, gy, c2, c3, c4, c5, gz, gA int32
	var x, gB, gC, gD, gE, c6, c7, c8, c9, da, bc, gF, gG, gH, L, db int32
	var gI, dc, aa, dd, gJ, gK, gL, de, df, dg, dh, bd, gM, gN, gO, N int32
	var di, gP, dj, ab, dk, gQ, gR, gS, dl, dm, dn, do, dp, gT, gU, s int32
	var dq, ak, gV, gW, gX, gY, A, gZ, g0, g1, g2, dr, g3, g4, ds, dt int32
	var du, dv, dw, dx, g5, g6, O, g7, dy, dz, g8, g9, ha, dA, dB, dC int32
	var dD, dE, hb, hc, al, ac, dF, dG, dH, dI, hd, he, hf, dJ, dK, p int32
	var dL, am, dM, hg, hh, hi, dN, dO, hj, hk, hl, dP, dQ, hm, hn, ho int32
	var be, dR, hp, hq, hr, an, hs, ht, hu, hv, B, hw, ao, dS, hx, hy int32
	var hz, dT, dU, r, aK, dV, hA, hB, hC, dW, hD, hE, hF, dX, hG, hH int32
	var hI, ap, hJ, hK, hL, hM, C, hN, aq, dY, dZ, hO, hP, hQ, d0, d1 int32
	var n, d2, ad, d3, hR, hS, hT, d4, d5, hU, hV, hW, d6, d7, hX, hY int32
	var hZ, d8, d9, h0, h1, h2, bf, ea, h3, h4, h5, ar, h6, h7, h8, h9 int32
	var D, ia, as, eb, ib, ic, id, ec, ed, o, ee, ie, ig, ih, ii, i int32
	var ef, P, eg, ij, ik, il, eh, ei, im, in, io, ej, ek, ip, iq, ir int32
	var el, em, is, it, iu, en, eo, iv, iw, ix, ep, iy, iz, iA, at, iB int32
	var iC, iD, iE, z, iF, eq, er, es, et, eu, ev, ew, ex, iG, iH, iI int32
	var ey, ez, ae, eA, eB, iJ, iK, iL, eC, eD, E, F, j, k, l, f int32
	var e, g, h, eE, eF, au, av, aw, eG, eH, ax, ay, t, u, eI, eJ int32
	var eK, bg, bh, eL, eM, iM, iN, iO, bi, bj, eN, eO, eP, eQ, b, c int32
	var iP, eR, iQ, iR, bk, eS, aL, iS, eT, eU, iT, iU, iV, iW, iX, iY int32
	var eV, bl int32
	_, _, _, _, _, _, _ = e5, gZ, g7, hw, hN, ia, iF
	eW = m.G0
	d = eW - 256
	m.G0 = d
	eX = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[137])))
	if bm == 0 {
		goto ab
	}
	if bm != l0 {
		goto ac
	}
	bl = 0
n:
	m.G0 = d + 256
	return bl
ab:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bn {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn + 1
ad:
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[137]))) = l0
	az = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[138]))) = az
	aM = 0
	if az != 0 {
		goto ae
	}
	b = 1
	c = aM
a:
	iP = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[137])))
	if eR == 0 {
		goto af
	}
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[138])))
	if c^1|base.B2i32(iR == 0) != 0 {
		aL = eR
		goto ag
	}
	bk = m.G1
	Fn7181(m, bk+61387, b, bk+3466)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[137])))
	if eS == 0 {
		goto e
	}
	aL = eS
ag:
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[137]))) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eT {
		goto e
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eU
	if eU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
e:
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[137])))
	if iY != 0 {
		goto ah
	}
	eV = -1
ai:
	bl = eV
	goto n
ac:
	eY = m.G1
	eZ = m.G6
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+123480)
	a = m.M
	bl = -1
	goto n
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bp {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bp + 1
aj:
	bq = m.G1
	br = m.Env.PyImport_AddModuleRef(m, bq+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[139]))) = br
	if br == 0 {
		b = 1
		c = aM
		goto a
	}
	bs = m.G1
	bt = m.Env.PyImport_AddModuleRef(m, bs+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[140]))) = bt
	if bt == 0 {
		b = 1
		c = aM
		goto a
	}
	bu = 0
	aN = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[137])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[139])))
	e3 = m.Env.PyObject_SetAttrString(m, e1, aN+95811, e2)
	a = m.M
	if !(bu <= e3) {
		b = 1
		c = bu
		goto a
	}
	e4 = m.G7
	aO = *(*int32)(unsafe.Add(a, uint32(e4)))
	if aO&-65536 == 51314688 {
		goto ak
	}
	bv = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aO) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aO)>>(uint(bv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP + 61392
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aP + 54375
	bw = d + 48
	e5 = m.Env.PyOS_snprintf(m, bw, int32(200), aP+72655, d+bv)
	a = m.M
	bx = 1
	aQ = 0
	e6 = m.Env.PyErr_WarnEx(m, aQ, bw, bx)
	a = m.M
	if e6 < aQ {
		b = bx
		c = aQ
		goto a
	}
ak:
	by = 0
	e7 = m.G1
	bz = m.Env.PyTuple_New(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[141]))) = bz
	if bz == 0 {
		b = 1
		c = by
		goto a
	}
	bA = 0
	bB = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, bB+125320, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[142]))) = bC
	if bC == 0 {
		b = 1
		c = bA
		goto a
	}
	bD = 0
	bE = m.G1
	bF = m.Env.PyUnicode_FromStringAndSize(m, bE+125320, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[143]))) = bF
	if bF == 0 {
		b = 1
		c = bD
		goto a
	}
	aR = 0
	q = m.Env.PyBytes_FromStringAndSize(m, aR, int32(2052))
	a = m.M
	if q == aR {
		b = 1
		c = aR
		goto a
	}
	af = q + 16
	bG = 0
	bH = bG
	aS = bG
al:
	e8 = m.G1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8+477920+aS))))
	Q = bH
	aA = e9 | 65280
	G = aS + 1
am:
	if aA&1 == 0 {
		goto an
	}
	fa = m.G1
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa+477920+G))))
	*(*uint8)(unsafe.Add(a, uint32(af+Q))) = uint8(fb)
	bI = 1
	aC = Q + bI
	aD = G + bI
ao:
	if 2052 <= uint32(aC) {
		goto ap
	}
	if aA&512 == 0 {
		bH = aC
		aS = aD
		goto al
	}
	Q = aC
	aA = int32(uint32(aA) >> 1)
	G = aD
	goto am
ap:
	if aD != 1585 {
		goto aq
	}
	aX = 0
	aE = aX
	aY = aX
	aZ = aX
ar:
	ff = m.G1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff+477488+aE))))
	bM = fg & 63
	bN = 0
	aF = m.Env.PyUnicode_DecodeUTF8(m, af+aY, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aF
	if aF == bN {
		aG = aF
		goto o
	}
	if uint32(aZ) < 12 {
		aG = aF
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aG = fh
o:
	if aG != 0 {
		goto as
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	b = 1
	c = 0
	goto a
an:
	bJ = G + 2
	fc = m.G1
	bK = fc + 477920 + G
	bL = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	aT = bL & 255
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bK+1))))
	if bL <= -1 {
		goto at
	}
	aU = bJ
	aB = ag
	aV = aT
q:
	aW = aB + 3
	if aW == 0 {
		goto au
	}
	base.MemoryCopy(m, af+Q, af+(Q-(aV+aB))+-3, aW)
au:
	aC = aW + Q
	aD = aU
	goto ao
at:
	if !(base.I32_extend8_s(ag) < 0) {
		aU = bJ
		aB = ag & 31
		aV = ag<<2&384 + aT
		goto q
	}
	fd = m.G1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+477920+G+2))))
	aU = G + 3
	aB = fe
	aV = ag<<7&16256 + aT
	goto q
r:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	b = eP
	c = eQ
	goto a
aq:
	iM = m.G1
	iN = m.G6
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	m.Env.PyErr_SetString(m, iO, iM+71636)
	a = m.M
	bi = 1
	bj = 0
	eN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eN {
		b = bi
		c = bj
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eO
	if eO != 0 {
		b = bi
		c = bj
		goto a
	}
	eP = bi
	eQ = bj
	goto r
av:
	fj = m.G1
	ah = af + bQ
	bS = m.Env.PyBytes_FromStringAndSize(m, ah, int32(469))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[144]))) = bS
	if bS == 0 {
		goto h
	}
	fk = m.G1
	bT = m.Env.PyBytes_FromStringAndSize(m, ah+469, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[145]))) = bT
	if bT == 0 {
		goto h
	}
	fl = m.G1
	bU = m.Env.PyBytes_FromStringAndSize(m, ah+572, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[146]))) = bU
	if bU == 0 {
		goto h
	}
	fm = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, ah+579, int32(146))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[147]))) = bV
	if bV == 0 {
		goto h
	}
	fn = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, ah+725, int32(92))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[148]))) = bW
	if bW == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	a0 = 124
aw:
	bZ = 0
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo+1016356+a0)))
	fq = m.Env.PyObject_Hash(m, fp)
	a = m.M
	if fq == -1 {
		goto ax
	}
	b0 = a0 + 4
	if b0 == 564 {
		goto ay
	}
	a0 = b0
	goto aw
as:
	fi = m.G1
	*(*int32)(unsafe.Add(a, uint32(fi+1016356+aE+124))) = aG
	bQ = aY + bM
	bR = aZ + 1
	if bR != 105 {
		aE = aE + 4
		aY = bQ
		aZ = bR
		goto ar
	}
	goto av
h:
	bg = 1
	bh = 0
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		b = bg
		c = bh
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM == 0 {
		eP = bg
		eQ = bh
		goto r
	}
	b = bg
	c = bh
	goto a
ay:
	b1 = 1
	fr = m.G1
	b2 = m.Env.PyLong_FromLong(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[149]))) = b2
	if b2 == 0 {
		b = b1
		c = bZ
		goto a
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs != 0 {
		goto d
	}
	ft = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ft
	b3 = 1
	ai = m.Env.PyTuple_Pack(m, b3, d)
	a = m.M
	if ai == 0 {
		goto az
	}
	b4 = m.G1
	b5 = Fn7170(m, 0, b4+873584, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[150]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b6 {
		b8 = b5
		goto aA
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b7
	if b7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[150])))
	b8 = fv
aA:
	if b8 != 0 {
		goto t
	}
az:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto t
	}
	b = 1
	c = b3
	goto a
ax:
	b = 1
	c = bZ
	goto a
d:
	eK = 1
	b = eK
	c = eK
	goto a
t:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx != 0 {
		goto d
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[151])))
	if fz == 0 {
		goto aC
	}
	a1 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[137])))
	fB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[152])))
	fC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[153])))
	fD = m.Env.PyObject_SetAttr(m, fA, fB, fC)
	a = m.M
	if fD < 0 {
		goto d
	}
aC:
	a2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a2 == 0 {
		goto d
	}
	fE = m.G1
	fF = m.Env.PyDict_GetItemString(m, a2, fE+61392)
	a = m.M
	if fF != 0 {
		goto aD
	}
	b9 = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[137])))
	fH = m.Env.PyDict_SetItemString(m, a2, b9+61392, fG)
	a = m.M
	if fH < 0 {
		goto d
	}
aD:
	y = m.G1
	a3 = m.G16
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154]))) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155]))) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156]))) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[157]))) = y + 1016888
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158]))) = y + 1016820
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159]))) = y + 1016776
	fI = Fn7171(m)
	a = m.M
	if fI < 0 {
		goto d
	}
	fJ = Fn7172(m)
	a = m.M
	if fJ < 0 {
		goto d
	}
	fK = Fn7173(m)
	a = m.M
	if fK < 0 {
		goto d
	}
	aj = 1
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[160])))
	aH = 0
	R = Fn7174(m, fM, aH, aH, aH, aH)
	a = m.M
	if R == 0 {
		b = 3
		c = aj
		goto a
	}
	ca = 0
	cb = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[138])))
	fO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[160])))
	fP = m.Env.PyDict_SetItem(m, fN, fO, R)
	a = m.M
	if ca <= fP {
		goto aE
	}
	j = 3
	k = R
	l = ca
c:
	f = j
	e = k
	g = 0
	h = l
b:
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto u
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	if eF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if g == 0 {
		ax = f
		ay = h
		goto j
	}
	au = f
	av = g
	aw = h
v:
	eG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eG {
		ax = au
		ay = aw
		goto j
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eH
	if eH != 0 {
		ax = au
		ay = aw
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ax = au
	ay = aw
j:
	if ay == 0 {
		b = ax
		c = aj
		goto a
	}
	t = ax
	u = ay
f:
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		b = t
		c = aj
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		b = t
		c = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = t
	c = aj
	goto a
aE:
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	ce = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fQ
	a4 = 0
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[162])))
	H = Fn7174(m, fR, d+48, 1, a4, a4)
	a = m.M
	if H == 0 {
		b = 4
		c = 1
		goto a
	}
	cf = 4
	fS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[161])))
	S = Fn7175(m, H, cg)
	a = m.M
	if S == 0 {
		j = cf
		k = H
		l = a4
		goto c
	}
	ch = 0
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[138])))
	fV = m.Env.PyDict_SetItem(m, fU, cg, S)
	a = m.M
	if fV < ch {
		f = cf
		e = H
		g = S
		h = ch
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ci {
		goto x
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cj
	if cj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	a5 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fX
	a6 = 0
	fY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[165])))
	v = Fn7174(m, fY, d+48, 2, a6, a6)
	a = m.M
	if v == 0 {
		b = 5
		c = 1
		goto a
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[164])))
	aI = 5
	co = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[163])))
	T = Fn7175(m, v, co)
	a = m.M
	if T == 0 {
		j = aI
		k = v
		l = a6
		goto c
	}
	cp = 0
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[138])))
	f1 = m.Env.PyDict_SetItem(m, f0, co, T)
	a = m.M
	if f1 < cp {
		f = aI
		e = v
		g = T
		h = cp
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	U = Fn7175(m, v, cn)
	a = m.M
	if U == 0 {
		E = aI
		F = v
		goto g
	}
	cs = 0
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[138])))
	f4 = m.Env.PyDict_SetItem(m, f3, cn, U)
	a = m.M
	if f4 < cs {
		f = aI
		e = v
		g = U
		h = cs
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	a7 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f6
	a8 = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[168])))
	w = Fn7174(m, f7, d+48, 2, a8, a8)
	a = m.M
	if w != 0 {
		goto aF
	}
	b = 6
	c = 1
	goto a
g:
	j = E
	k = F
	l = 0
	goto c
aF:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[167])))
	aJ = 6
	cz = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[166])))
	V = Fn7175(m, w, cz)
	a = m.M
	if V == 0 {
		j = aJ
		k = w
		l = a8
		goto c
	}
	cA = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[138])))
	ga = m.Env.PyDict_SetItem(m, f9, cz, V)
	a = m.M
	if ga < cA {
		f = aJ
		e = w
		g = V
		h = cA
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cB {
		goto C
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cC
	if cC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	W = Fn7175(m, w, cy)
	a = m.M
	if W == 0 {
		E = aJ
		F = w
		goto g
	}
	cD = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[138])))
	gd = m.Env.PyDict_SetItem(m, gc, cy, W)
	a = m.M
	if gd < cD {
		f = aJ
		e = w
		g = W
		h = cD
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	cI = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ge
	a9 = 0
	gf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[170])))
	I = Fn7174(m, gf, d+48, 1, a9, a9)
	a = m.M
	if I == 0 {
		b = 8
		c = 1
		goto a
	}
	cJ = 8
	gg = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[169])))
	X = Fn7175(m, I, cK)
	a = m.M
	if X == 0 {
		j = cJ
		k = I
		l = a9
		goto c
	}
	cL = 0
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[138])))
	gj = m.Env.PyDict_SetItem(m, gi, cK, X)
	a = m.M
	if gj < cL {
		f = cJ
		e = I
		g = X
		h = cL
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		goto G
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	ba = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[172])))
	cQ = 1
	gm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[173])))
	J = Fn7174(m, gl, d+48, cQ, gm, cQ)
	a = m.M
	if J == 0 {
		b = 10
		c = 1
		goto a
	}
	cR = 10
	gn = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[171])))
	Y = Fn7175(m, J, cS)
	a = m.M
	if Y == 0 {
		E = cR
		F = J
		goto g
	}
	cT = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[138])))
	gr = m.Env.PyDict_SetItem(m, gq, cS, Y)
	a = m.M
	if gr < cT {
		f = cR
		e = J
		g = Y
		h = cT
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	bb = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[175])))
	cY = 1
	gu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[176])))
	K = Fn7174(m, gt, d+48, cY, gu, cY)
	a = m.M
	if K == 0 {
		b = 11
		c = 1
		goto a
	}
	cZ = 11
	gv = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[174])))
	Z = Fn7175(m, K, c0)
	a = m.M
	if Z == 0 {
		E = cZ
		F = K
		goto g
	}
	c1 = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[138])))
	gy = m.Env.PyDict_SetItem(m, gx, c0, Z)
	a = m.M
	if gy < c1 {
		f = cZ
		e = K
		g = Z
		h = c1
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto J
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	c4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c4 {
		goto K
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c5
	if c5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[166])))
	x = Fn7176(m, gA)
	a = m.M
	if x == 0 {
		b = 13
		c = 1
		goto a
	}
	gB = m.G18
	if x == gB {
		goto L
	}
	gC = m.G17
	if x == gC {
		goto L
	}
	gD = m.G5
	if x != gD {
		goto aG
	}
L:
	gE = m.G18
	c8 = base.B2i32(x == gE)
aH:
	c9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c9 {
		goto M
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = da
	if da != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if c8 == 0 {
		goto i
	}
	bc = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[178])))
	gH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[179])))
	L = Fn7174(m, gG, d+48, 1, gH, 2)
	a = m.M
	if L != 0 {
		goto aI
	}
	b = 14
	c = 1
	goto a
aG:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto aH
	}
	j = 13
	k = x
	l = c6
	goto c
i:
	dp = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[180])))
	gU = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[181])))
	s = Fn7177(m, gT, gU)
	a = m.M
	if s != 0 {
		goto aJ
	}
	b = 19
	c = 1
	goto a
aI:
	db = 14
	gI = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[177])))
	aa = Fn7175(m, L, dc)
	a = m.M
	if aa == 0 {
		E = db
		F = L
		goto g
	}
	dd = 0
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[138])))
	gL = m.Env.PyDict_SetItem(m, gK, dc, aa)
	a = m.M
	if gL < dd {
		f = db
		e = L
		g = aa
		h = dd
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dg {
		goto O
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dh
	if dh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	bd = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[183])))
	gO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[184])))
	N = Fn7174(m, gN, d+48, 1, gO, 2)
	a = m.M
	if N == 0 {
		b = 15
		c = 1
		goto a
	}
	di = 15
	gP = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[182])))
	ab = Fn7175(m, N, dj)
	a = m.M
	if ab == 0 {
		E = di
		F = N
		goto g
	}
	dk = 0
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[138])))
	gS = m.Env.PyDict_SetItem(m, gR, dj, ab)
	a = m.M
	if gS < dk {
		f = di
		e = N
		g = ab
		h = dk
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dl {
		goto P
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm
	if dm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto i
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto i
aJ:
	dq = 20
	ak = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[185])))
	gW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[181])))
	gX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[138])))
	gY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[186])))
	A = Fn7178(m, ak+873504, gV, gW, gX, gY)
	a = m.M
	if A == 0 {
		E = dq
		F = s
		goto g
	}
	gZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g1 = m.G16
	g2 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[187])))
	if g0 != g1 {
		goto aK
	}
	g3 = m.Env.PyDict_SetItem(m, s, dr, A)
	a = m.M
	ds = g3
aL:
	dt = 0
	if ds < dt {
		f = dq
		e = s
		g = A
		h = dt
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto Q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	dw = 19
	dx = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[180])))
	g6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[141])))
	O = Fn7179(m, g5, g6, s)
	a = m.M
	if O == 0 {
		E = dw
		F = s
		goto g
	}
	g7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	dy = 0
	dz = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[138])))
	g9 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[180])))
	ha = m.Env.PyDict_SetItem(m, g8, g9, O)
	a = m.M
	if ha < dy {
		f = dw
		e = s
		g = O
		h = dy
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dA {
		goto R
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dB
	if dB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dC {
		goto S
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dD
	if dD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	dE = 24
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[180])))
	al = Fn7176(m, hc)
	a = m.M
	if al != 0 {
		goto aM
	}
	b = dE
	c = 1
	goto a
aK:
	g4 = m.Env.PyObject_SetItem(m, s, dr, A)
	a = m.M
	ds = g4
	goto aL
aM:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	ac = Fn7180(m, al, d+52, -2147483648)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dF {
		goto T
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dG
	if dG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	if ac == 0 {
		b = dE
		c = 1
		goto a
	}
	dH = 0
	dI = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[138])))
	he = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[188])))
	hf = m.Env.PyDict_SetItem(m, hd, he, ac)
	a = m.M
	if !(dH <= hf) {
		j = 24
		k = ac
		l = dH
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 27
		c = 1
		goto a
	}
	dL = 0
	am = 27
	dM = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[189])))
	hh = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[190])))
	hi = m.Env.PyDict_SetItem(m, p, hg, hh)
	a = m.M
	if hi < dL {
		j = am
		k = p
		l = dL
		goto c
	}
	dN = 0
	dO = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[191])))
	hk = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[182])))
	hl = m.Env.PyDict_SetItem(m, p, hj, hk)
	a = m.M
	if hl < dN {
		j = am
		k = p
		l = dN
		goto c
	}
	dP = 0
	dQ = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[192])))
	hn = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[193])))
	ho = m.Env.PyDict_SetItem(m, p, hm, hn)
	a = m.M
	if ho < dP {
		j = am
		k = p
		l = dP
		goto c
	}
	be = 0
	dR = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[194])))
	hq = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[190])))
	hr = m.Env.PyDict_SetItem(m, p, hp, hq)
	a = m.M
	if !(be <= hr) {
		f = am
		e = p
		g = be
		h = 0
		goto b
	}
	an = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[195])))
	ht = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[181])))
	hu = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[138])))
	hv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[196])))
	B = Fn7178(m, an+873520, hs, ht, hu, hv)
	a = m.M
	if B == 0 {
		f = am
		e = p
		g = be
		h = 0
		goto b
	}
	hw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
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
	dS = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[138])))
	hy = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[195])))
	hz = m.Env.PyDict_SetItem(m, hx, hy, B)
	a = m.M
	if !(0 <= hz) {
		t = 27
		u = B
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dT {
		goto V
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dU
	if dU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		b = 50
		c = 1
		goto a
	}
	aK = 50
	dV = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[197])))
	hB = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[163])))
	hC = m.Env.PyDict_SetItem(m, r, hA, hB)
	a = m.M
	if hC < 0 {
		t = aK
		u = r
		goto f
	}
	dW = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[192])))
	hE = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[193])))
	hF = m.Env.PyDict_SetItem(m, r, hD, hE)
	a = m.M
	if hF < 0 {
		t = aK
		u = r
		goto f
	}
	dX = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[194])))
	hH = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[163])))
	hI = m.Env.PyDict_SetItem(m, r, hG, hH)
	a = m.M
	if hI < 0 {
		t = aK
		u = r
		goto f
	}
	ap = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[198])))
	hK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[181])))
	hL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[138])))
	hM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[199])))
	C = Fn7178(m, ap+873536, hJ, hK, hL, hM)
	a = m.M
	if C == 0 {
		t = aK
		u = r
		goto f
	}
	hN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = r
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	if aq == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	dY = 0
	dZ = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[138])))
	hP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[198])))
	hQ = m.Env.PyDict_SetItem(m, hO, hP, C)
	a = m.M
	if !(dY <= hQ) {
		j = 50
		k = C
		l = dY
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d0 {
		goto W
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d1
	if d1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 87
		c = 1
		goto a
	}
	d2 = 0
	ad = 87
	d3 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[200])))
	hS = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[201])))
	hT = m.Env.PyDict_SetItem(m, n, hR, hS)
	a = m.M
	if hT < d2 {
		j = ad
		k = n
		l = d2
		goto c
	}
	d4 = 0
	d5 = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[183])))
	hV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[202])))
	hW = m.Env.PyDict_SetItem(m, n, hU, hV)
	a = m.M
	if hW < d4 {
		j = ad
		k = n
		l = d4
		goto c
	}
	d6 = 0
	d7 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[203])))
	hY = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[204])))
	hZ = m.Env.PyDict_SetItem(m, n, hX, hY)
	a = m.M
	if hZ < d6 {
		j = ad
		k = n
		l = d6
		goto c
	}
	d8 = 0
	d9 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[192])))
	h1 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[193])))
	h2 = m.Env.PyDict_SetItem(m, n, h0, h1)
	a = m.M
	if h2 < d8 {
		j = ad
		k = n
		l = d8
		goto c
	}
	bf = 0
	ea = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[194])))
	h4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[205])))
	h5 = m.Env.PyDict_SetItem(m, n, h3, h4)
	a = m.M
	if !(bf <= h5) {
		f = ad
		e = n
		g = bf
		h = 0
		goto b
	}
	ar = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[206])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[181])))
	h8 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[138])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[207])))
	D = Fn7178(m, ar+873552, h6, h7, h8, h9)
	a = m.M
	if D == 0 {
		f = ad
		e = n
		g = bf
		h = 0
		goto b
	}
	ia = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = n
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
	if as == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	eb = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[138])))
	ic = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[206])))
	id = m.Env.PyDict_SetItem(m, ib, ic, D)
	a = m.M
	if !(0 <= id) {
		t = 87
		u = D
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 168
		c = 1
		goto a
	}
	ee = 168
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[208])))
	ih = m.G17
	ii = m.Env.PyDict_SetItem(m, o, ig, ih)
	a = m.M
	if ii < 0 {
		t = ee
		u = o
		goto f
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		t = ee
		u = o
		goto f
	}
	ef = 0
	P = 168
	eg = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[200])))
	ik = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[201])))
	il = m.Env.PyDict_SetItem(m, i, ij, ik)
	a = m.M
	if il < ef {
		f = P
		e = i
		g = ef
		h = o
		goto b
	}
	eh = 0
	ei = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[183])))
	in = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[202])))
	io = m.Env.PyDict_SetItem(m, i, im, in)
	a = m.M
	if io < eh {
		f = P
		e = i
		g = eh
		h = o
		goto b
	}
	ej = 0
	ek = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[192])))
	iq = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[193])))
	ir = m.Env.PyDict_SetItem(m, i, ip, iq)
	a = m.M
	if ir < ej {
		f = P
		e = i
		g = ej
		h = o
		goto b
	}
	el = 0
	em = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[203])))
	it = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[204])))
	iu = m.Env.PyDict_SetItem(m, i, is, it)
	a = m.M
	if iu < el {
		f = P
		e = i
		g = el
		h = o
		goto b
	}
	en = 0
	eo = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[208])))
	iw = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[193])))
	ix = m.Env.PyDict_SetItem(m, i, iv, iw)
	a = m.M
	if ix < en {
		f = P
		e = i
		g = en
		h = o
		goto b
	}
	ep = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[194])))
	iz = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[164])))
	iA = m.Env.PyDict_SetItem(m, i, iy, iz)
	a = m.M
	if iA < 0 {
		j = P
		k = i
		l = o
		goto c
	}
	at = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[209])))
	iC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[181])))
	iD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[138])))
	iE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[210])))
	z = Fn7178(m, at+873568, iB, iC, iD, iE)
	a = m.M
	if z == 0 {
		j = P
		k = i
		l = o
		goto c
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = o
	eq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eq + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = i
	er = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < er {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = er + 1
aO:
	es = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < es {
		goto Y
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = et
	if et != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto Z
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	ew = 0
	ex = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[138])))
	iH = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[209])))
	iI = m.Env.PyDict_SetItem(m, iG, iH, z)
	a = m.M
	if !(ew <= iI) {
		au = 168
		av = z
		aw = ew
		goto v
	}
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto aa
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	if ez != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		goto d
	}
	eA = 0
	eB = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[138])))
	iK = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[211])))
	iL = m.Env.PyDict_SetItem(m, iJ, iK, ae)
	a = m.M
	if !(eA <= iL) {
		au = 1
		av = ae
		aw = eA
		goto v
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eC {
		goto e
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eD
	if eD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
af:
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT != 0 {
		goto e
	}
	iU = m.G1
	iV = m.G3
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetString(m, iW, iU+61387)
	a = m.M
	goto e
ah:
	eV = 0
	goto ai
}
func Fn8922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fm, b, bR, fn, aG, bS, a5, bT, a6, bU, fo, fp, a7, bV, a8, bW int32
	var aH, fq, fr, fs, ft, fu, bX, a9, ba, bY, fv, bZ, b0, bb, K, L int32
	var fw, fx, fy, fz, b1, c, d, aI, bc, bd, b2, b3, fA, be, fB, ac int32
	var b4, b5, fC, fD, fE, b6, n, fF, fG, bf, bg, b7, b8, b9, ca, N int32
	var ad, cb, cc, fH, cd, ce, cf, cg, ch, ae, af, fI, fJ, ci, cj, ck int32
	var cl, cm, cn, ag, co, j, cp, fK, fL, cq, cr, aJ, cs, bh, fM, ct int32
	var O, bi, h, fN, fO, cu, P, fP, bj, cv, bk, cw, bl, cx, fQ, bm int32
	var bn, cy, cz, cA, fR, fS, fT, bo, cB, cC, cD, cE, cF, ah, cG, cH int32
	var cI, fU, fV, H, cJ, cK, fW, bp, fX, fY, cL, cM, bq, cN, fZ, cO int32
	var f0, f1, f2, f3, f4, cP, f5, cQ, cR, cS, cT, I, cU, cV, f6, f7 int32
	var br, bs, cW, cX, f8, aK, aL, ai, bt, bu, k, cY, cZ, c0, i, o int32
	var p, f9, e, c1, c2, c3, q, c4, c5, ga, aj, gb, gc, bv, gd, ge int32
	var gf, gg, c6, c7, c8, r, gh, gi, gj, gk, gl, bw, c9, da, db, dc int32
	var gm, gn, dd, de, gp, bx, gq, ak, df, gr, al, gs, gt, dg, gu, gv int32
	var gw, dh, by, bz, gx, gy, gz, gA, di, s, gB, gC, gD, gE, gF, bA int32
	var dj, dk, dl, dm, dn, do, gG, gH, dp, gI, gJ, gK, f, aM, gL, dq int32
	var gM, gN, gO, dr, gP, gQ, ds, gR, dt, du, dv, J, dw, dx, gS, gT int32
	var bB, bC, dy, dz, gU, aN, aO, am, bD, bE, dA, gV, gW, Q, dB, dC int32
	var dD, dE, gX, dF, dG, R, dH, dI, dJ, dK, S, t, u, gY, an, dL int32
	var dM, ao, dN, dO, dP, dQ, gZ, bF, g0, ap, dR, dS, g1, g2, g3, dT int32
	var v, g4, g5, bG, bH, dU, dV, dW, dX, aq, dY, T, dZ, ar, d0, d1 int32
	var d2, d3, d4, as, g6, g7, d5, U, d6, d7, d8, d9, ea, g8, g9, V int32
	var eb, ec, ed, ha, hb, ee, ef, eg, eh, ei, ej, ek, hc, hd, aP, he int32
	var el, em, bI, bJ, at, au, en, eo, ep, eq, er, es, w, x, y, hf int32
	var hg, aQ, bK, et, eu, ev, ew, av, ex, W, ey, aw, ez, eA, eB, eC int32
	var aR, bL, hh, hi, X, eD, eE, eF, eG, eH, hj, hk, hl, eI, eJ, bM int32
	var aS, aT, eK, Y, Z, aU, bN, bO, eL, eM, aa, ab, eN, eO, eP, eQ int32
	var eR, eS, z, A, B, C, D, E, eT, eU, bP, aV, aW, bQ, ax, ay int32
	var F, G, az, aX, eV, eW, aY, eX, eY, eZ, e0, e1, e2, aZ, e3, e4 int32
	var e5, aA, aB, aC, e6, e7, e8, e9, fa, fb, fc, l, g, a0, fd, fe int32
	var a1, ff, fg, aD, a2, hm, hn, ho, a3, fh, fi, a4, fj, fk, fl, aE int32
	var aF int32
	var hp int64
	_, _, _, _ = fs, f2, gO, ho
	fm = m.G0
	b = fm - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bR = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fn
	hp = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hp
	if l3 == 0 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto h
	}
	if aG == 0 {
		goto S
	}
	bS = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto T
	case 2:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 79597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 27635
	fq = m.G15
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aH+124861, b+32)
	a = m.M
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a4 == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fj {
		goto t
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fk
	if fk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	fl = m.G1
	Fn8765(m, fl+79554, 200, fl+3787)
	a = m.M
	aE = 0
	aF = b
j:
	m.G0 = aF + 144
	return aE
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a3 == 0 {
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fh {
		goto i
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fi
	if fi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2 + 79597
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2 + 27635
	hm = m.G15
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, a2+124861, b+64)
	a = m.M
	goto h
aR:
	aD = K + 2
	goto g
aS:
	aD = K + 3
	goto g
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+84))
	if bd&268435456 == aI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 + 1
aU:
	b3 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[214])))
	be = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[215])))
	fB = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fA, be, fB)
	a = m.M
	if ac == 0 {
		goto aV
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		n = ac
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b4 + 1
	n = ac
U:
	fF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fG = m.G12
	if fF == fG {
		goto aW
	}
	N = 0
	ad = n
	cb = b + 100
	cc = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	fH = Fn8758(m, ad, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fH
	if N == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	ch = 206
	ae = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ae == 0 {
		bP = ch
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[216])))
	ci = 0
	cj = m.Env.PyObject_VectorcallMethod(m, fJ, b+96, int32(-2147483646), ci)
	a = m.M
	if af == ci {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	if cj != 0 {
		l = cj
		g = b
		goto b
	}
	ax = ag
	ay = ag
	F = ag
	G = ag
	az = ch
l:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aX == 0 {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eV {
		goto x
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eW
	if eW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aY == 0 {
		goto y
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eX {
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eY
	if eY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
y:
	if G == 0 {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	if F == 0 {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ == 0 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto B
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	e5 = m.G1
	Fn8765(m, e5+79554, az, e5+3787)
	a = m.M
	aA = 0
	aB = ax
	aC = ay
aY:
	if aB == 0 {
		goto C
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e6 {
		goto C
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e7
	if e7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	if aC == 0 {
		l = aA
		g = b
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e8 {
		l = aA
		g = b
		goto b
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e9
	if e9 != 0 {
		l = aA
		g = b
		goto b
	}
	fa = aA
	fb = b
	fc = aC
aZ:
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
	l = fa
	g = fb
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if a0 == 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto D
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+116))
	if a1 == 0 {
		aE = l
		aF = g
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ff {
		aE = l
		aF = g
		goto j
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fg
	if fg != 0 {
		aE = l
		aF = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aE = l
	aF = g
	goto j
X:
	bX = (2 - l2) & 3
	if bX == 0 {
		bb = l2
		goto a0
	}
	a9 = l2
	ba = b + 112 + l2<<2
	bY = bX
a1:
	fv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fv == 0 {
		aD = a9
		goto g
	}
	bZ = a9 + 1
	b0 = bY + -1
	if b0 != 0 {
		a9 = bZ
		ba = ba + 4
		bY = b0
		goto a1
	}
	bb = bZ
a0:
	if uint32(l2+1) < 3 {
		goto k
	}
	K = bb
	L = b + 112 + bb<<2
a2:
	fw = *(*int32)(unsafe.Add(a, uint32(L)))
	if fw == 0 {
		aD = K
		goto g
	}
	fx = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if fx != 0 {
		goto a3
	}
	aD = K + 1
	goto g
aO:
	ft = m.G1
	fu = Fn8903(m, l3, bS, b+96, b+112, l2, aG, ft+79597)
	a = m.M
	if fu < 0 {
		goto h
	}
	goto X
S:
	if l2 != 2 {
		goto aQ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	goto k
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	fo = m.G1
	fp = Fn8903(m, l3, bS, b+96, b+112, l2, aG, fo+79597)
	a = m.M
	if fp < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto X
aP:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	goto T
a3:
	fy = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if fy == 0 {
		goto aR
	}
	fz = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if fz == 0 {
		goto aS
	}
	b1 = K + 4
	if b1 != 2 {
		K = b1
		L = L + 16
		goto a2
	}
	goto k
m:
	bQ = 0
	ax = aV
	ay = bQ
	F = bQ
	G = bQ
	az = aW
	goto l
v:
	aV = 0
	aW = bP
	goto m
Y:
	bP = 206
	goto v
aT:
	if bd&33554432 == 0 {
		goto a8
	}
	co = 0
	j = m.Env.PyList_New(m, co)
	a = m.M
	if j != 0 {
		goto a9
	}
	aV = co
	aW = 208
	goto m
aV:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ba
	}
	fC = m.G22
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, b5, fD)
	a = m.M
	if fE == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b6 = Fn8768(m, be)
	a = m.M
	if b6 == 0 {
		goto Y
	}
	n = b6
	goto U
aW:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b7 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b8 + 1
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	N = bg
	ad = bf
	cb = b + 96
	cc = 2
	goto aX
c:
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eT {
		ax = A
		ay = B
		F = C
		G = D
		az = E
		goto l
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if eU != 0 {
		ax = A
		ay = B
		F = C
		G = D
		az = E
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ax = A
	ay = B
	F = C
	G = D
	az = E
	goto l
aa:
	z = eO
	A = eP
	B = eQ
	C = 0
	D = eR
	E = eS
	goto c
d:
	eN = 0
	eO = j
	eP = aa
	eQ = eN
	eR = eN
	eS = ab
	goto aa
ab:
	bN = 208
	bO = 0
	eL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eL {
		aa = bO
		ab = bN
		goto d
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eM
	if eM != 0 {
		aa = bO
		ab = bN
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aa = bO
	ab = bN
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	aU = ah
	goto ab
a8:
	bq = 0
	if bd&536870912 == bq {
		aS = bq
		aT = bq
		goto n
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	fZ = m.G5
	if d != fZ {
		goto bd
	}
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cO + 20102
	f0 = m.G4
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, cO+125025, b)
	a = m.M
	aV = cN
	aW = 210
	goto m
a9:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = m.G14
	if cp == fK {
		goto be
	}
	fL = m.G13
	if cp != fL {
		goto bf
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + 1
bg:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	O = d
	bi = cr
bh:
	h = 0
ad:
	if bi != 0 {
		goto bi
	}
	fN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fO = m.G14
	cu = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if fN != fO {
		goto bj
	}
	if cu <= P {
		goto ae
	}
	fP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(fP+P<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cv < 1073741824 {
		bl = bj
		cx = cv
		goto af
	}
	bm = P
	bn = bj
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm + 1
	ah = bn
bk:
	if h == 0 {
		goto E
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	H = m.Env.PyObject_VectorcallMethod(m, fV, b+96, int32(-2147483646), int32(0))
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if H == 0 {
		goto ac
	}
	fW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fW <= bp {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bp + 1
	fX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fX+bp<<2))) = H
	h = ah
	goto ad
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = -1
	aJ = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	cs = 208
	bh = 0
	if aJ == bh {
		aa = bh
		ab = cs
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+112))
	if ct == 0 {
		aa = bh
		ab = cs
		goto d
	}
	O = aJ
	bi = ct
	goto bh
bn:
	if h != 0 {
		aU = h
		goto ab
	}
	aa = 0
	ab = 208
	goto d
F:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cB {
		goto ai
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = cC
	if cC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ai:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cD
	if h == cD {
		l = j
		g = b
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		l = j
		g = b
		goto b
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF == 0 {
		fa = j
		fb = b
		fc = h
		goto aZ
	}
	l = j
	g = b
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto F
bi:
	cy = m.T0[bi].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if cy != 0 {
		ah = cy
		goto bk
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == cz {
		goto F
	}
	fR = m.G25
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = Fn8789(m, cA, fS)
	a = m.M
	if fT == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
af:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cx + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bm = fQ
	bn = bl
	goto ag
bj:
	if cu <= P {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O+16+P<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cw {
		bm = P
		bn = bk
		goto ag
	}
	bl = bk
	cx = cw
	goto af
bm:
	fY = m.Env.PyList_Append(m, j, H)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cL {
		goto aj
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cM
	if cM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if fY == 0 {
		h = ah
		goto ad
	}
	goto ac
e:
	z = k
	A = e
	B = q
	C = Y
	D = 0
	E = Z
	goto c
n:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eK + 1
bo:
	aA = d
	aB = aS
	aC = aT
	goto aY
bd:
	f3 = m.G16
	f4 = m.G1
	if bc == f3 {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[218])))
	f5 = m.G35
	if bc != f5 {
		goto bq
	}
bp:
	cQ = m.Env.PyDict_Size(m, d)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if cR <= 1073741823 {
		goto br
	}
	ai = d
	bt = cQ
	bu = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	if ai != 0 {
		k = ai
		cY = bt
		cZ = bu
		goto al
	}
	bP = 210
	goto v
al:
	c0 = b + 100
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	o = i
	p = i
bs:
	f9 = Fn8923(m, k, cY, b+132, b+136, b+140, cZ)
	a = m.M
	switch f9 + 1 {
	case 0:
		z = k
		A = o
		B = p
		C = 0
		D = i
		E = 210
		goto c
	case 1:
		goto bt
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o == 0 {
		goto G
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c3
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if p == c3 {
		goto H
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto H
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ga = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[219])))
	gb = m.G5
	if aj != gb {
		goto bu
	}
	gc = m.G5
	if e != gc {
		goto o
	}
I:
	gm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+87)))
	if gn&16 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
bv:
	de = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[214])))
	bx = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[215])))
	gq = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gp, bx, gq)
	a = m.M
	if ak == 0 {
		goto bw
	}
	df = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < df {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = df + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	y = ak
by:
	hf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hg = m.G12
	if hf == hg {
		goto bz
	}
	av = y
	ex = -2147483647
	W = 0
	ey = c0
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	aw = Fn8758(m, av, ey, ex)
	a = m.M
	if W == 0 {
		goto J
	}
	ez = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ez {
		goto J
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eA
	if eA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	eB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eB {
		goto an
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eC
	if eC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
an:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	bL = 212
	if aw == aR {
		Y = aR
		Z = bL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	X = m.Env.PyObject_VectorcallMethod(m, hi, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto ao
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eE
	if eE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		goto ap
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eG
	if eG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	if X == 0 {
		Y = aR
		Z = bL
		goto e
	}
	eH = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[219])))
	hl = m.Env.PyObject_SetItem(m, d, hk, X)
	a = m.M
	if hl < eH {
		Y = eH
		Z = bL
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eI {
		goto f
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eJ
	if eJ != 0 {
		goto f
	}
	bM = X
aq:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	o = e
	p = q
	goto bs
ar:
	k = I
	cY = 0
	cZ = cT
	goto al
bq:
	if cP == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	cT = 0
	I = m.Env.PyObject_VectorcallMethod(m, cP, b+96, int32(-2147483647), cT)
	a = m.M
	if I != 0 {
		goto bC
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cU
	aV = cU
	aW = 210
	goto m
br:
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + cS
	ai = d
	bt = cQ
	bu = cS
	goto ak
p:
	ai = aK
	bt = aL
	bu = 0
	goto ak
bB:
	f8 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	aK = f8
	aL = 0
	goto p
bC:
	cV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f6 = m.G13
	if cV == f6 {
		goto ar
	}
	f7 = m.G14
	if cV == f7 {
		goto ar
	}
	br = m.Env.PyObject_GetIter(m, I)
	a = m.M
	bs = 0
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		aK = br
		aL = bs
		goto p
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		aK = br
		aL = bs
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aK = br
	aL = bs
	goto p
a:
	eO = k
	eP = e
	eQ = q
	eR = w
	eS = x
	goto aa
as:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	t = S
	u = S
K:
	gY = Fn8923(m, R, dH, b+124, b+128, b+136, dI)
	a = m.M
	switch gY + 1 {
	case 0:
		at = t
		au = u
		en = 216
		eo = S
		goto bD
	case 1:
		goto bE
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u == 0 {
		goto L
	}
	dL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dL {
		goto L
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dM
	if dM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto M
	}
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dN {
		goto M
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dO
	if dO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
bF:
	dQ = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[214])))
	bF = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[220])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bF, g0)
	a = m.M
	if ap == 0 {
		goto bG
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		v = ap
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR + 1
	v = ap
au:
	g4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g5 = m.G12
	if g4 == g5 {
		goto bH
	}
	aq = v
	dY = -2147483647
	T = 0
	dZ = c0
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	ar = Fn8758(m, aq, dZ, dY)
	a = m.M
	if T == 0 {
		goto N
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d0 {
		goto N
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d1
	if d1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	d2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
av:
	d4 = 215
	if ar == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[221])))
	d5 = 0
	U = m.Env.PyObject_VectorcallMethod(m, g7, b+96, int32(-2147483646), d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	if as == d5 {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d6 {
		goto P
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d7
	if d7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aw:
	if U == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ea + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	V = m.Env.PyObject_VectorcallMethod(m, g9, b+96, int32(-2147483646), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		goto ax
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ec
	if ec != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ed
	if V == ed {
		goto O
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hb = m.Env.PyDict_SetItem(m, ha, U, V)
	a = m.M
	if hb == 0 {
		goto bK
	}
	bI = d4
	bJ = V
ay:
	at = ao
	au = an
	en = bI
	eo = bJ
bD:
	if au == 0 {
		goto Q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Q:
	if at == 0 {
		goto R
	}
	er = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	z = k
	A = e
	B = q
	C = R
	D = eo
	E = en
	goto c
az:
	R = J
	dH = 0
	dI = 0
	goto as
bL:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, gW, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto aA
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	dD = 219
	if Q == 0 {
		w = i
		x = dD
		goto a
	}
	dE = 0
	gX = m.Env.PyObject_SetItem(m, d, e, Q)
	a = m.M
	if gX < dE {
		Y = dE
		Z = dD
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dF {
		goto f
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dG
	if dG != 0 {
		goto f
	}
	bM = Q
	goto aq
q:
	dn = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dn
	if dn != 0 {
		goto bN
	}
	z = k
	A = e
	B = q
	C = 0
	D = i
	E = 214
	goto c
aB:
	if dm == 0 {
		goto bL
	}
	goto q
r:
	di = 213
	s = m.Env.PyObject_RichCompare(m, e, al, int32(2))
	a = m.M
	if s == 0 {
		w = i
		x = di
		goto a
	}
	gB = m.G18
	if s == gB {
		goto aC
	}
	gC = m.G17
	if s == gC {
		goto aC
	}
	gD = m.G5
	if s != gD {
		goto bO
	}
aC:
	gE = m.G18
	bA = base.B2i32(s == gE)
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dj {
		goto aD
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dk
	if dk != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	dl = 0
	if bA < dl {
		Y = dl
		Z = di
		goto e
	}
	dm = bA
	goto aB
bQ:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gx = m.G10
	if bz == gx {
		goto r
	}
	gy = m.G26
	if bz != gy {
		goto bR
	}
	if e == al {
		goto q
	}
	goto r
bw:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto aE
	}
	gu = m.G22
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, dg, gv)
	a = m.M
	if gw != 0 {
		goto bS
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	w = dh
	x = 212
	goto a
am:
	gr = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[222])))
	gs = m.G5
	if al != gs {
		goto bQ
	}
	gt = m.G5
	if e != gt {
		goto r
	}
	goto q
aF:
	if dc == 0 {
		goto am
	}
	goto I
o:
	c8 = 211
	r = m.Env.PyObject_RichCompare(m, e, aj, int32(2))
	a = m.M
	if r == 0 {
		w = i
		x = c8
		goto a
	}
	gh = m.G18
	if r == gh {
		goto aG
	}
	gi = m.G17
	if r == gi {
		goto aG
	}
	gj = m.G5
	if r != gj {
		goto bT
	}
aG:
	gk = m.G18
	bw = base.B2i32(r == gk)
bU:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		goto aH
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	db = 0
	if bw < db {
		Y = db
		Z = c8
		goto e
	}
	dc = bw
	goto aF
bt:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		aS = o
		aT = p
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		aS = o
		aT = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aS = o
	aT = p
	goto n
bu:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = m.G10
	if bv == gd {
		goto o
	}
	ge = m.G26
	if bv != ge {
		goto bV
	}
	if e == aj {
		goto I
	}
	goto o
bV:
	gf = m.G27
	if bv != gf {
		goto o
	}
	if e == aj {
		goto I
	}
	gg = m.Env.PyUnicode_Equal(m, e, aj)
	a = m.M
	dc = base.B2i32(gg != 0)
	goto aF
bT:
	gl = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bw = gl
	goto bU
aE:
	by = Fn8768(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	if by != 0 {
		y = by
		goto by
	}
	w = i
	x = 212
	goto a
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bR:
	gz = m.G27
	if bz != gz {
		goto r
	}
	if e == al {
		goto q
	}
	gA = m.Env.PyUnicode_Equal(m, e, al)
	a = m.M
	dm = base.B2i32(gA != 0)
	goto aB
bO:
	gF = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bA = gF
	goto bP
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = m.G16
	gH = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[222])))
	if do == gG {
		goto bW
	}
	gI = m.G35
	if do != gI {
		goto bX
	}
bW:
	gJ = Fn8924(m, d, dp)
	a = m.M
	f = gJ
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aM = 216
	if f == 0 {
		w = i
		x = aM
		goto a
	}
	gL = m.G5
	if f != gL {
		goto bZ
	}
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq + 20102
	gM = m.G4
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, dq+125025, b+16)
	a = m.M
	w = i
	x = aM
	goto a
bX:
	gK = m.Env.PyObject_GetItem(m, d, dp)
	a = m.M
	f = gK
	goto bY
bZ:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gP = m.G16
	gQ = m.G1
	if dr == gP {
		goto b0
	}
	ds = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[218])))
	gR = m.G35
	if dr != gR {
		goto b1
	}
b0:
	dt = m.Env.PyDict_Size(m, f)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if du <= 1073741823 {
		goto b2
	}
	am = f
	bD = dt
	bE = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	if am == 0 {
		w = i
		x = aM
		goto a
	}
	R = am
	dH = bD
	dI = bE
	goto as
b1:
	if ds == 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	J = m.Env.PyObject_VectorcallMethod(m, ds, b+96, int32(-2147483647), int32(0))
	a = m.M
	if J != 0 {
		goto b4
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dw
	w = dw
	x = aM
	goto a
b2:
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = du + dv
	am = f
	bD = dt
	bE = dv
	goto aI
s:
	am = aN
	bD = 0
	bE = aO
	goto aI
b3:
	gU = m.Env.PyObject_GetIter(m, f)
	a = m.M
	aN = gU
	aO = 0
	goto s
b4:
	dx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gS = m.G13
	if dx == gS {
		goto az
	}
	gT = m.G14
	if dx == gT {
		goto az
	}
	bB = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bC = 0
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		aN = bB
		aO = bC
		goto s
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dz
	if dz != 0 {
		aN = bB
		aO = bC
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aN = bB
	aO = bC
	goto s
aJ:
	bI = 215
	bJ = S
	goto ay
O:
	bI = d4
	bJ = 0
	goto ay
bE:
	ei = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ei {
		goto aK
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ej
	if ej != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	Fn8733(m, u)
	a = m.M
	Fn8733(m, t)
	a = m.M
	ek = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[222])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	he = m.Env.PyObject_SetItem(m, d, hd, aP)
	a = m.M
	if ek <= he {
		goto b5
	}
	z = k
	A = e
	B = q
	C = ek
	D = 0
	E = 214
	goto c
bG:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto b6
	}
	g1 = m.G22
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dS, g2)
	a = m.M
	if g3 == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	dT = Fn8768(m, bF)
	a = m.M
	if dT == 0 {
		goto aJ
	}
	v = dT
	goto au
bH:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dU {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dU + 1
b7:
	dV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dV {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dV + 1
b8:
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto aL
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	aq = bG
	dY = 2
	T = bH
	dZ = b + 96
	goto bI
bK:
	ee = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ee {
		goto aM
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ef
	if ef != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eg {
		t = ao
		u = an
		goto K
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eh
	if eh != 0 {
		t = ao
		u = an
		goto K
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	t = ao
	u = an
	goto K
b5:
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < el {
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = em
	if em == 0 {
		bM = aP
		goto aq
	}
	goto f
bz:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	et = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < et {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = et + 1
b9:
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ev {
		goto aN
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ew
	if ew != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aN:
	av = aQ
	ex = 2
	W = bK
	ey = b + 96
	goto bA
}
func Fn10218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, gc, b, gd, bx, by, co, ge, gf, X, aZ, gg, gh, gi, a0, cp int32
	var r, bz, cq, gj, gk, ai, bA, a1, gl, gm, gn, cr, cs, ct, gp, gq int32
	var U, V, bB, gr, cu, bC, a2, cv, e, cw, cx, cy, g, cz, cA, h int32
	var cB, gs, cC, gt, gu, gv, cD, gw, gx, cE, gy, cF, cG, cH, cI, Y int32
	var cJ, cK, cL, gz, gA, bD, bE, cM, cN, gB, a3, a4, ap, bF, bG, j int32
	var cO, cP, cQ, aj, s, t, p, l, k, Z, gC, f, cR, cS, cT, n int32
	var cU, cV, cW, gD, bH, gE, aq, cX, cY, gF, gG, gH, cZ, bI, ar, gI int32
	var gJ, c0, gK, c1, bJ, c, c2, c3, c4, c5, c6, gL, gM, gN, gO, c7 int32
	var c8, c9, da, gP, db, gQ, dc, gR, gS, ak, dd, de, gT, gU, al, as int32
	var df, dg, bK, bL, dh, di, aa, a5, a6, a7, gV, a8, dj, dk, dl, dm int32
	var dn, do, am, d, dp, dq, dr, gW, ds, gX, dt, gY, gZ, u, du, dv int32
	var g0, g1, q, dw, bM, dx, dy, dz, g2, g3, g4, dA, dB, dC, g5, bN int32
	var a9, dD, i, dE, dF, dG, g6, g7, ba, dH, bO, dI, o, g8, at, g9 int32
	var ha, bP, hb, hc, hd, dJ, R, he, hf, hg, hh, hi, bQ, dK, dL, dM int32
	var hj, au, dN, dO, av, aw, hk, hl, y, bR, hm, dP, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, hw, hx, ax, dQ, W, hy, hz, v, bS, hA, dR int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, ay, hM, dS, hN, dT int32
	var hO, hP, w, dU, hQ, hR, hS, hT, dV, dW, dX, dY, dZ, hU, bb, hV int32
	var d0, hW, hX, z, d1, d2, bc, d3, hY, hZ, d4, d5, h0, d6, h1, h2 int32
	var az, bd, h3, d7, h4, d8, h5, h6, be, x, d9, bf, ea, h7, h8, eb int32
	var ec, ed, ee, bg, ef, eg, an, ab, bT, h9, eh, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, bh, S, bU, im, in, io, ei, ip, iq, ej int32
	var ek, el, em, en, ao, eo, ep, eq, er, es, ir, is, aA, aB, et, eu int32
	var bV, bW, ev, ew, ac, bi, bj, aC, aD, ex, ey, ez, eA, eB, aE, eC int32
	var eD, ad, bX, it, eE, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int32
	var bk, T, bY, iF, iG, iH, eF, iI, iJ, eG, eH, eI, eJ, eK, aF, eL int32
	var eM, eN, eO, iK, iL, iM, bZ, b0, eP, eQ, eR, eS, eT, b1, eU, aG int32
	var aH, eV, eW, eX, eY, aI, eZ, e0, e1, e2, e3, e4, e5, b2, b3, b4 int32
	var A, B, e6, e7, e8, e9, b5, b6, fa, b7, b8, b9, fb, fc, fd, fe int32
	var ff, fg, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, fu, fv, aJ, aK, aL, aM, aN int32
	var aO, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, cm, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, ae, af, ag, ah, bu, fG, fH, bv, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, bw, f9, ga, gb, aY int32
	var iN int64
	_, _, _ = gi, gn, gv
	cn = 0
	gc = m.G0
	b = gc - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	gd = m.G1
	iN = *(*int64)(unsafe.Add(a, uint32(gd)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iN
	if l3 == cn {
		goto R
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto c
	}
	if bx == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1 + 17125
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1 + 125320
	gl = m.G15
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, a1+124861, b+16)
	a = m.M
c:
	gb = m.G1
	Fn10060(m, gb+17096, 209, gb+1596)
	a = m.M
	aY = 0
f:
	m.G0 = b + 112
	return aY
T:
	if aT == 0 {
		goto l
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto l
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
l:
	if aV == 0 {
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fV {
		goto m
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fW
	if fW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
m:
	if aU == 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fX {
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fY
	if fY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	if aQ == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	if aP == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	if aS == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	if aW == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	if aX == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bw == 0 {
		aY = aR
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f9 {
		aY = aR
		goto f
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ga
	if ga != 0 {
		aY = aR
		goto f
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aY = aR
	goto f
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bu == 0 {
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fG {
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fH
	if fH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
t:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if ag == 0 {
		goto w
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	fO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fO {
		goto x
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fP
	if fP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fQ {
		goto y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fR
	if fR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	fS = m.G1
	Fn10060(m, fS+17096, bq, fS+1596)
	a = m.M
	aP = bl
	aQ = bm
	aR = 0
	aS = bn
	aT = bo
	aU = bp
	aV = br
	aW = bs
	aX = bt
	goto T
U:
	cm = 0
	bl = fw
	bm = fx
	bn = fy
	bo = fz
	bp = fA
	bq = fB
	br = fC
	bs = fD
	bt = fE
	ae = fF
	af = cm
	ag = cm
	ah = cm
	goto g
e:
	aO = 0
	fw = aO
	fx = aJ
	fy = aO
	fz = aK
	fA = aL
	fB = aM
	fC = aN
	fD = aO
	fE = aO
	fF = aO
	goto U
aO:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[224])))
	U = Fn10052(m, ai, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	if U != 0 {
		goto aP
	}
	V = 0
	cb = V
	cc = V
	cd = ai
	ce = V
	cf = ct
	cg = V
	ch = 210
	ci = V
	cj = V
	ck = V
	cl = V
V:
	fh = cb
	fi = cc
	fj = cd
	fk = ce
	fl = cf
	fm = cg
	fn = ch
	fo = ci
	fp = cj
	fq = ck
	fr = cl
	fs = 0
aQ:
	ft = 0
	C = fh
	D = fi
	E = fj
	F = fk
	G = fl
	H = fm
	I = fn
	J = fo
	K = fp
	L = fq
	N = fr
	O = fs
	P = ft
	Q = ft
b:
	fu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fu {
		bl = C
		bm = D
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		ae = N
		af = O
		ag = P
		ah = Q
		goto g
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fv
	if fv != 0 {
		bl = C
		bm = D
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		ae = N
		af = O
		ag = P
		ah = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bl = C
	bm = D
	bn = F
	bo = G
	bp = H
	bq = I
	br = J
	bs = K
	bt = L
	ae = N
	af = O
	ag = P
	ah = Q
	goto g
aR:
	if X == 0 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto c
z:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	cq = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[225])))
	ai = Fn10051(m, gk, b+80, 1)
	a = m.M
	if ai != 0 {
		goto aO
	}
	bA = 0
	aJ = bA
	aK = bz
	aL = bA
	aM = 210
	aN = bA
	goto e
R:
	if l2 != 1 {
		goto aN
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cp + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	r = a0
	goto z
S:
	ge = m.G1
	gf = Fn10181(m, l3, l1+l2<<2, b+80, b+68, l2, bx, ge+17125)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if gf < 0 {
		goto aR
	}
	if l2 != 0 {
		r = X
		goto z
	}
	if X != 0 {
		r = X
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ + 17125
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ + 125320
	gg = m.G15
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, aZ+124861, b+48)
	a = m.M
	goto c
aM:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < co {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = co + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	goto S
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gr != 0 {
		bC = bB
		a2 = 0
		goto W
	}
	if bB <= 1073741823 {
		goto aU
	}
	e = U
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto aV
	}
	cz = 0
	aJ = cz
	aK = e
	aL = cw
	aM = 212
	aN = cz
	goto e
W:
	if 1073741823 < bC {
		e = a2
		goto A
	}
	cv = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cv
	if cv != 0 {
		e = a2
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = a2
	goto A
aU:
	cu = bB + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	bC = cu
	a2 = U
	goto W
aV:
	cA = 0
	h = m.Env.PyList_New(m, cA)
	a = m.M
	if h == 0 {
		aJ = cA
		aK = e
		aL = 0
		aM = 213
		aN = g
		goto e
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	gs = m.G5
	if r != gs {
		goto aW
	}
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cC + 20102
	gt = m.G4
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, cC+125025, b)
	a = m.M
	cK = cB
aX:
	aJ = cK
	aK = e
	aL = h
	aM = 214
	aN = g
	goto e
Y:
	cQ = b + 76
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	s = aj
	t = aj
	p = aj
	l = aj
	k = aj
h:
	Z = 0
	gC = Fn10213(m, j, cO, b+108, b+104, b+100, cP)
	a = m.M
	switch gC + 1 {
	case 0:
		C = s
		D = t
		E = j
		F = p
		G = e
		H = h
		I = 214
		J = g
		K = l
		L = k
		N = Z
		O = Z
		P = Z
		Q = Z
		goto b
	case 1:
		goto aY
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto B
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == cT {
		goto C
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto C
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cW = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[226])))
	bH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[227])))
	gE = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gD, bH, gE)
	a = m.M
	if aq == 0 {
		goto aZ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cX + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = aq
a1:
	gI = m.Env.PyObject_GetOptionalAttr(m, n, ar, b+80)
	a = m.M
	if gI != 0 {
		goto a2
	}
	gJ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < c0 {
		goto a3
	}
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(gK))) = c0 + 1
a3:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c1
	c = c1
a4:
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Z:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c4
	if p == c4 {
		goto D
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto D
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gL = m.G18
	if c == gL {
		goto aa
	}
	gM = m.G17
	if c == gM {
		goto aa
	}
	gN = m.G5
	if c != gN {
		goto a5
	}
aa:
	gO = m.G18
	c9 = base.B2i32(c == gO)
a6:
	if c9 == 0 {
		s = n
		t = f
		p = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
a7:
	gP = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[228])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dc == 0 {
		goto a8
	}
	gR = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, c, db)
	a = m.M
	ak = gR
a9:
	dd = 217
	if ak != 0 {
		goto ba
	}
	de = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = dd
	J = g
	K = l
	L = k
	N = Z
	O = de
	P = de
	Q = e
	goto b
ab:
	j = Y
	cO = 0
	cP = cI
	goto Y
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	if ap != 0 {
		j = ap
		cO = bF
		cP = bG
		goto Y
	}
	aJ = 0
	aK = e
	aL = h
	aM = 214
	aN = g
	goto e
i:
	ap = a3
	bF = a4
	bG = 0
	goto E
bb:
	gB = m.Env.PyObject_GetIter(m, r)
	a = m.M
	a3 = gB
	a4 = 0
	goto i
bc:
	cL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gz = m.G13
	if cL == gz {
		goto ab
	}
	gA = m.G14
	if cL == gA {
		goto ab
	}
	bD = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	bE = 0
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cM {
		a3 = bD
		a4 = bE
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	if cN != 0 {
		a3 = bD
		a4 = bE
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	a3 = bD
	a4 = bE
	goto i
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gw = m.G16
	gx = m.G1
	if cD == gw {
		goto bd
	}
	cE = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[229])))
	gy = m.G35
	if cD != gy {
		goto be
	}
bd:
	cF = m.Env.PyDict_Size(m, r)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if cG <= 1073741823 {
		goto bf
	}
	ap = r
	bF = cF
	bG = 1
	goto E
be:
	if cE == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	cI = 0
	Y = m.Env.PyObject_VectorcallMethod(m, cE, b+80, int32(-2147483647), cI)
	a = m.M
	if Y != 0 {
		goto bc
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = cJ
	goto aX
bf:
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG + cH
	ap = r
	bF = cF
	bG = cH
	goto E
F:
	cb = n
	cc = f
	cd = j
	ce = p
	cf = e
	cg = h
	ch = 215
	ci = g
	cj = l
	ck = k
	cl = ca
	goto V
ac:
	fg = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = fb
	J = g
	K = fc
	L = fd
	N = fe
	O = fg
	P = fg
	Q = ff
	goto b
G:
	fb = b7
	fc = b8
	fd = b9
	fe = 0
	ff = am
	goto ac
H:
	b7 = 218
	b8 = d
	b9 = k
	goto G
I:
	fa = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = b5
	J = g
	K = d
	L = i
	N = fa
	O = fa
	P = b6
	Q = am
	goto b
ad:
	e9 = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = e6
	J = g
	K = d
	L = i
	N = e7
	O = e9
	P = e8
	Q = e9
	goto b
a:
	cb = n
	cc = f
	cd = j
	ce = c
	cf = e
	cg = h
	ch = A
	ci = g
	cj = d
	ck = i
	cl = B
	goto V
J:
	fb = b2
	fc = d
	fd = i
	fe = b3
	ff = b4
	goto ac
ae:
	b2 = 221
	b3 = av
	b4 = y
	goto J
af:
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = e2
	J = g
	K = d
	L = i
	N = e3
	O = e4
	P = 0
	Q = e5
	goto b
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	it = m.G27
	if bX != it {
		goto bg
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		T = d
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eE + 1
	T = d
ah:
	bY = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	eF = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	iI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eH = 25
	eI = 31
	eJ = 2
	eK = 7
	aF = Fn10200(m, b+80, 5, iI+iJ+106, eG<<(uint(eH)%32)>>(uint(eI)%32)+int32(uint32(eG)>>(uint(eJ)%32))&eK|(eF<<(uint(eH)%32)>>(uint(eI)%32)+int32(uint32(eF)>>(uint(eJ)%32))&eK))
	a = m.M
	if aF != 0 {
		goto bh
	}
	e2 = 221
	e3 = av
	e4 = T
	e5 = y
	goto af
ai:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h9 = m.G27
	if bT != h9 {
		goto bi
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		S = d
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
	S = d
aj:
	bU = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = im
	in = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = in
	io = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = io
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	ei = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	ip = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ek = 25
	el = 31
	em = 2
	en = 7
	ao = Fn10200(m, b+80, 5, ip+iq+66, ej<<(uint(ek)%32)>>(uint(el)%32)+int32(uint32(ej)>>(uint(em)%32))&en|(ei<<(uint(ek)%32)>>(uint(el)%32)+int32(uint32(ei)>>(uint(em)%32))&en))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	if ao == 0 {
		e2 = W
		e3 = v
		e4 = S
		e5 = am
		goto af
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eo {
		goto ak
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ep
	if ep != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		goto al
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	ir = *(*int32)(unsafe.Add(a, uint32(v)+4))
	is = m.G12
	if ir == is {
		goto bj
	}
	ac = v
	bi = -2147483647
	bj = cQ
	aC = eq
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	aD = Fn10059(m, ac, bj, bi)
	a = m.M
	Fn10036(m, aC)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto am
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ey
	if ey != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
an:
	if aD == 0 {
		A = W
		B = ez
		goto a
	}
	aE = 0
	Fn10095(m, aD, aE, aE)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eC {
		A = W
		B = aE
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eD
	if eD != 0 {
		A = W
		B = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	A = W
	B = aE
	goto a
d:
	b7 = an
	b8 = d
	b9 = i
	goto G
aY:
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ed {
		goto ao
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ee
	if ee != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	bg = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bg != 0 {
		goto bk
	}
	fw = s
	fx = t
	fy = p
	fz = e
	fA = h
	fB = 231
	fC = g
	fD = l
	fE = k
	fF = 0
	goto U
aZ:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ap
	}
	gF = m.G22
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, cY, gG)
	a = m.M
	if gH != 0 {
		goto bl
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	ca = cZ
	goto F
ap:
	bI = Fn10063(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	if bI == 0 {
		ca = Z
		goto F
	}
	ar = bI
	goto a1
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
a2:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	if bJ == 0 {
		ca = Z
		goto F
	}
	c = bJ
	goto a4
a8:
	gS = m.Env.PyObject_GetAttr(m, c, db)
	a = m.M
	ak = gS
	goto a9
bm:
	fh = n
	fi = f
	fj = j
	fk = c
	fl = e
	fm = h
	fn = 216
	fo = g
	fp = l
	fq = k
	fr = 0
	fs = c7
	goto aQ
a5:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c8 < c7 {
		goto bm
	}
	c9 = c8
	goto a6
ba:
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gU = m.G12
	if gT == gU {
		goto bn
	}
	aa = e
	a5 = 0
	a6 = b + 84
	a7 = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	gV = Fn10059(m, aa, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gV
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a8 == 0 {
		goto M
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	am = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d != 0 {
		goto bo
	}
	b7 = dd
	b8 = l
	b9 = k
	goto G
bn:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = df + 1
bp:
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
bq:
	bK = 2
	bL = b + 80
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		aa = as
		a5 = al
		a6 = bL
		a7 = bK
		goto L
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		aa = as
		a5 = al
		a6 = bL
		a7 = bK
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = as
	a5 = al
	a6 = bL
	a7 = bK
	goto L
bo:
	if l == 0 {
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dr
	gW = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[234])))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dt == dr {
		goto br
	}
	gY = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	u = gY
bs:
	if u == 0 {
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = du + 1
bt:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	q = m.Env.PyObject_VectorcallMethod(m, g1, b+80, int32(-2147483647), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto O
	}
	bM = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		dy = bM
		goto bu
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dx {
		goto O
	}
	dy = dx
bu:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if q == 0 {
		goto H
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g3 = m.G14
	if g2 != g3 {
		goto as
	}
	g4 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, q)
	a = m.M
	if g4 == 0 {
		goto as
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if dA <= 1073741823 {
		goto bv
	}
	i = q
P:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dE
	if k == dE {
		goto Q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g6 == 0 {
		goto bw
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g7)))
	dH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dH {
		o = ba
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dH + 1
	o = ba
at:
	g8 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[236])))
	g9 = m.G5
	if at != g9 {
		goto bx
	}
	ha = m.G5
	if o != ha {
		goto j
	}
	au = 1
k:
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	if au == 0 {
		goto by
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	aw = 220
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[237])))
	y = Fn10053(m, hl)
	a = m.M
	if y == av {
		A = aw
		B = av
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hm = m.G27
	if bR != hm {
		goto bz
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dP + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	ad = f
	goto ag
br:
	gZ = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	u = gZ
	goto bs
av:
	if 1073741823 < bN {
		i = a9
		goto P
	}
	dD = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dD
	if dD != 0 {
		i = a9
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = a9
	goto P
as:
	dC = m.Env.PySequence_List(m, q)
	a = m.M
	if dC == 0 {
		goto H
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(q)))
	bN = g5
	a9 = dC
	goto av
bv:
	dB = dA + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	bN = dB
	a9 = q
	goto av
bB:
	hj = m.Env.PyUnicode_Equal(m, o, at)
	a = m.M
	au = base.B2i32(hj != 0)
	goto k
j:
	dJ = 219
	R = m.Env.PyObject_RichCompare(m, o, at, int32(2))
	a = m.M
	if R == 0 {
		b5 = dJ
		b6 = o
		goto I
	}
	he = m.G18
	if R == he {
		goto aw
	}
	hf = m.G17
	if R == hf {
		goto aw
	}
	hg = m.G5
	if R != hg {
		goto bC
	}
aw:
	hh = m.G18
	bQ = base.B2i32(R == hh)
bD:
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	dM = 0
	if dM <= bQ {
		au = bQ
		goto k
	}
	e6 = dJ
	e7 = dM
	e8 = o
	goto ad
bx:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hb = m.G10
	if bP == hb {
		goto j
	}
	hc = m.G26
	if bP != hc {
		goto bE
	}
	if o != at {
		goto j
	}
	au = 1
	goto k
bF:
	A = 219
	B = bO
	goto a
bw:
	bO = 0
	dI = Fn10187(m, i, bO)
	a = m.M
	if dI == bO {
		goto bF
	}
	o = dI
	goto at
bE:
	hd = m.G27
	if bP != hd {
		goto j
	}
	if o != at {
		goto bB
	}
	au = 1
	goto k
bC:
	hi = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	bQ = hi
	goto bD
by:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dQ == 2 {
		goto bG
	}
	if dQ != -1 {
		goto bH
	}
	an = 224
	goto d
bz:
	hn = m.G26
	if bR != hn {
		goto bI
	}
	ho = m.G26
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+44))
	hq = m.T0[hp].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ax = hq
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	if ax != 0 {
		ad = ax
		goto ag
	}
	goto ae
bI:
	hr = m.G10
	if bR == hr {
		hs = m.G10
		ht = *(*int32)(unsafe.Add(a, uint32(hs)+44))
		hu = m.T0[ht].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ax = hu
		goto ay
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[238])))
	hx = m.Env.PyObject_Format(m, f, hw)
	a = m.M
	ax = hx
	goto ay
bG:
	hM = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[239])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dT == 0 {
		goto bJ
	}
	hO = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, c, dS)
	a = m.M
	w = hO
bK:
	dU = 227
	if w == 0 {
		an = dU
		goto d
	}
	hQ = m.G18
	if w == hQ {
		goto az
	}
	hR = m.G17
	if w == hR {
		goto az
	}
	hS = m.G5
	if w != hS {
		goto bL
	}
az:
	hT = m.G18
	dX = base.B2i32(w == hT)
bM:
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dY {
		goto aA
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dZ
	if dZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dX == 0 {
		goto bN
	}
	hV = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[228])))
	if bb == 0 {
		goto bO
	}
	hW = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, d0)
	a = m.M
	z = hW
bP:
	d1 = 228
	if z == 0 {
		an = d1
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d2 <= bc {
		goto aB
	}
	if bc <= d2>>1 {
		goto aB
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d3 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bc + 1
	hY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hY+bc<<2))) = z
bR:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		s = n
		t = f
		p = c
		l = d
		k = i
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		s = n
		t = f
		p = c
		l = d
		k = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bS:
	s = n
	t = f
	p = c
	l = d
	k = i
	goto h
bH:
	W = 225
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[237])))
	v = Fn10053(m, hz)
	a = m.M
	if v == 0 {
		an = W
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hA = m.G27
	if bS != hA {
		goto bT
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dR + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	ab = f
	goto ai
bT:
	hB = m.G26
	if bS != hB {
		goto bV
	}
	hC = m.G26
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+44))
	hE = m.T0[hD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ay = hE
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	if ay != 0 {
		ab = ay
		goto ai
	}
	b2 = W
	b3 = v
	b4 = am
	goto J
bV:
	hF = m.G10
	if bS == hF {
		hG = m.G10
		hH = *(*int32)(unsafe.Add(a, uint32(hG)+44))
		hI = m.T0[hH].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ay = hI
		goto aC
	}
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[238])))
	hL = m.Env.PyObject_Format(m, f, hK)
	a = m.M
	ay = hL
	goto aC
bJ:
	hP = m.Env.PyObject_GetAttr(m, c, dS)
	a = m.M
	w = hP
	goto bK
bL:
	dV = 0
	dW = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dW < dV {
		e6 = dU
		e7 = dV
		e8 = w
		goto ad
	}
	dX = dW
	goto bM
bN:
	h0 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[240])))
	if bb == 0 {
		goto bW
	}
	h1 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	az = h1
bX:
	bd = 230
	if az == 0 {
		an = bd
		goto d
	}
	h3 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[228])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if d8 == 0 {
		goto bY
	}
	h5 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, c, d7)
	a = m.M
	be = h5
bZ:
	if be == 0 {
		b5 = bd
		b6 = az
		goto I
	}
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	if x != 0 {
		goto b0
	}
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = bd
	J = g
	K = d
	L = i
	N = be
	O = 0
	P = az
	Q = am
	goto b
bO:
	hX = m.Env.PyObject_GetAttr(m, c, d0)
	a = m.M
	z = hX
	goto bP
aB:
	hZ = m.Env.PyList_Append(m, g, z)
	a = m.M
	if hZ == -1 {
		b5 = d1
		b6 = z
		goto I
	}
	goto bR
bW:
	h2 = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	az = h2
	goto bX
bY:
	h6 = m.Env.PyObject_GetAttr(m, c, d7)
	a = m.M
	be = h6
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = az
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d9 <= bf {
		goto aD
	}
	if bf <= d9>>1 {
		goto aD
	}
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ea {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ea + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bf + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h7+bf<<2))) = x
b2:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto aE
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto bS
aD:
	h8 = m.Env.PyList_Append(m, h, x)
	a = m.M
	if h8 == -1 {
		an = bd
		goto d
	}
	goto b2
bk:
	ef = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ef {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ef + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = g
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eg + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = h
	aP = s
	aQ = t
	aR = bg
	aS = p
	aT = e
	aU = h
	aV = g
	aW = l
	aX = k
	goto T
bi:
	ia = m.G26
	if bT != ia {
		goto b5
	}
	ib = m.G26
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+44))
	id = m.T0[ic].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bh = id
aF:
	if bh == 0 {
		b2 = W
		b3 = v
		b4 = am
		goto J
	}
	S = bh
	goto aj
b5:
	ie = m.G10
	if bT == ie {
		ig = m.G10
		ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
		ii = m.T0[ih].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bh = ii
		goto aF
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[238])))
	il = m.Env.PyObject_Format(m, d, ik)
	a = m.M
	bh = il
	goto aF
bj:
	aA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	et = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < et {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = et + 1
b6:
	eu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eu {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eu + 1
b7:
	bV = 2
	bW = b + 72
	ev = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ev {
		ac = aA
		bi = bV
		bj = bW
		aC = aB
		goto K
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ew
	if ew != 0 {
		ac = aA
		bi = bV
		bj = bW
		aC = aB
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ac = aA
	bi = bV
	bj = bW
	aC = aB
	goto K
bg:
	iu = m.G26
	if bX != iu {
		goto b8
	}
	iv = m.G26
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+44))
	ix = m.T0[iw].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bk = ix
aG:
	if bk == 0 {
		goto ae
	}
	T = bk
	goto ah
b8:
	iy = m.G10
	if bX == iy {
		iz = m.G10
		iA = *(*int32)(unsafe.Add(a, uint32(iz)+44))
		iB = m.T0[iA].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bk = iB
		goto aG
	}
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[238])))
	iE = m.Env.PyObject_Format(m, d, iD)
	a = m.M
	bk = iE
	goto aG
bh:
	eL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aI:
	iK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iL = m.G12
	if iK == iL {
		goto b9
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eT = -2147483647
	b1 = iM
	eU = cQ
	aG = y
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aH = Fn10059(m, aG, eU, eT)
	a = m.M
	Fn10036(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eV {
		goto aJ
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eW
	if eW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	aI = 0
	if aH == aI {
		A = aw
		B = aI
		goto a
	}
	eZ = 0
	Fn10095(m, aH, eZ, eZ)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e0 {
		A = aw
		B = aI
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e1
	if e1 != 0 {
		A = aw
		B = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	A = aw
	B = aI
	goto a
b9:
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eP {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eP + 1
cb:
	eQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eQ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eQ + 1
cc:
	eR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eR {
		goto aL
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eS
	if eS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	eT = 2
	b1 = b0
	eU = b + 72
	aG = bZ
	goto ca
}
