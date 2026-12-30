//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p51"
	"unsafe"
)

func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, e3, b, aR, bE, aS, aT, bF, aU, bG, aV, bH, e4, e5, e6, aW int32
	var bI, bJ, e7, ac, bK, ad, bL, e8, bM, e9, bN, ae, fa, aX, fb, aY int32
	var bO, bP, aZ, bQ, a0, bR, a1, bS, fc, af, bT, fd, bU, fe, bV, J int32
	var ff, bW, bX, fg, fh, fi, q, ag, bY, K, B, n, fj, a2, u, fk int32
	var bZ, a3, b0, a4, b1, fl, g, ah, h, fm, fn, fo, fp, b2, b3, b4 int32
	var fq, ai, fr, aj, fs, ft, i, b5, b6, fu, fv, L, b7, a5, b8, b9 int32
	var ca, cb, a6, fw, fx, f, cc, cd, fy, fz, r, ce, fA, fB, a7, cf int32
	var cg, ch, ci, cj, ck, cl, cm, ak, a8, a9, cn, v, co, cp, al, cq int32
	var cr, cs, ct, cu, cv, am, C, an, cw, cx, k, s, cy, ao, cz, cA int32
	var cB, cC, cD, ap, cE, cF, t, ba, cG, D, cH, E, cI, o, c, cJ int32
	var fC, bb, fD, N, cK, cL, fE, fF, fG, cM, d, fH, fI, fJ, fK, cN int32
	var fL, cO, bc, cP, bd, be, cQ, cR, bf, cS, fM, O, cT, bg, bh, cU int32
	var fN, cV, bi, F, fO, fP, fQ, aq, bj, cW, bk, cX, fR, cY, bl, cZ int32
	var fS, c0, P, bm, fT, ar, c1, c2, fU, fV, as, c3, c4, c5, c6, c7 int32
	var c8, at, c9, e, da, db, fW, bn, fX, Q, dc, dd, fY, fZ, f0, de int32
	var l, df, f1, f2, w, dg, f3, f4, G, dh, di, dj, dk, dl, dm, f5 int32
	var f6, bo, bp, dn, do, dp, dq, H, dr, ds, x, f7, y, dt, bq, du int32
	var dv, dw, dx, dy, dz, dA, dB, br, dC, dD, dE, z, au, f8, dF, f9 int32
	var ga, bs, dG, dH, bt, dI, dJ, bu, dK, dL, dM, dN, dO, av, dP, dQ int32
	var dR, dS, dT, dU, dV, aw, bv, bw, bx, by, bz, R, S, T, U, V int32
	var W, X, ax, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, p, bA int32
	var gb, d7, d8, bB, d9, Y, ea, bC, eb, Z, aa, ec, ed, ee, ef, ay int32
	var eg, eh, ei, ej, ek, el, I, az, aA, gc, gd, aB, em, en, eo, ep int32
	var eq, er, A, es, aC, et, eu, ev, ew, ex, ey, aD, ez, eA, aE, eB int32
	var eC, aF, eD, eE, eF, j, aG, eG, eH, aH, eI, eJ, aI, eK, eL, aJ int32
	var eM, eN, aK, eO, eP, eQ, aL, ge, gf, gg, aM, eR, eS, aN, eT, eU int32
	var aO, eV, eW, aP, eX, eY, aQ, eZ, e0, e1, ab int32
	var e2, gh, gi, gj int64
	_, _, _, _, _ = ff, fi, fV, gd, gg
	bD = 0
	e3 = m.G0
	b = e3 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e2
	aR = m.G1
	gh = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gj
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bD {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto k
	}
	if aS == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 53815
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 24961
	ff = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aK
	}
	bW = J + 7248
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	if l2 < 2 {
		goto aM
	}
	bX = 3
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	fg = m.G10
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, J+94797, b)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aN == 0 {
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		goto l
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aO == 0 {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eV {
		goto m
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eW
	if eW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP == 0 {
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eX {
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY
	if eY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ == 0 {
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eZ {
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e0
	if e0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	e1 = m.G1
	Fn969(m, e1+53785, 173, e1+4316)
	a = m.M
	ab = 0
h:
	m.G0 = b + 144
	return ab
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aM == 0 {
		goto g
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eR {
		goto g
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eS
	if eS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 53815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 24961
	ge = m.G10
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, aL+94797, b+32)
	a = m.M
	goto k
i:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(n)+92))
	a2 = fj
aO:
	u = *(*int32)(unsafe.Add(a, uint32(a2)))
	if u == 0 {
		goto aP
	}
	fk = m.G5
	if u != fk {
		goto aQ
	}
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if bZ != 0 {
		a2 = bZ
		goto aO
	}
	a3 = 0
	g = a3
	ah = a3
	h = a3
aR:
	fm = m.G12
	if q == fm {
		goto ae
	}
	fn = m.G11
	if q == fn {
		goto ae
	}
	fo = m.G5
	if q != fo {
		goto aS
	}
ae:
	fp = m.G12
	b4 = base.B2i32(q == fp)
aT:
	fq = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[3])))
	fr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if b4 == 0 {
		goto aU
	}
	if aj == 0 {
		goto aV
	}
	fs = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, K, ai)
	a = m.M
	i = fs
aW:
	b5 = 183
	if i != 0 {
		goto aX
	}
	k = 0
	s = b5
b:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	ao = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ao == cy {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cB
	if k == cB {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cE {
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cF
	if cF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(n)+88))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	if t != 0 {
		goto aY
	}
	cG = 0
	o = cG
	c = cG
s:
	cJ = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[4])))
	bb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[5])))
	fD = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bb, fD)
	a = m.M
	if N == 0 {
		goto aZ
	}
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		d = N
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cK + 1
	d = N
af:
	if c == d {
		ar = 1
		goto t
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < fI {
		goto u
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fJ&64 == 0 {
		goto u
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fK)+84))
	if -1 < cN {
		goto ag
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fL&64 == 0 {
		goto ag
	}
	cO = 1
	if c == d {
		O = cO
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bc == 0 {
		goto a0
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if 1 <= cP {
		goto a1
	}
	cT = 0
a2:
	ar = cT
t:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	if t == 0 {
		goto ai
	}
	fU = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if fU == o {
		goto ai
	}
	fV = m.Env.PyException_SetTraceback(m, t, o)
	a = m.M
ai:
	as = *(*int32)(unsafe.Add(a, uint32(n)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = t
	if as == 0 {
		goto v
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c3 {
		goto v
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c4
	if c4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto w
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto x
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	if ar == at {
		A = s
		goto c
	}
	c9 = m.G1
	Fn969(m, c9+53785, s, c9+4316)
	a = m.M
	Fn1083(m, n, b+136, b+140, b+132)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
a3:
	db = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[4])))
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[6])))
	fX = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bn, fX)
	a = m.M
	if Q == 0 {
		goto a4
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dc {
		l = Q
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dc + 1
	l = Q
aj:
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = df + 1
a5:
	f1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f2 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[7])))
	if w == 0 {
		dl = e
		goto a6
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dg + 1
a7:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[8])))
	G = m.Env.PyObject_VectorcallMethod(m, f4, b+64, int32(-2147483647), w)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	if G != 0 {
		goto a8
	}
	dl = 0
a6:
	dm = 0
	bv = l
	bw = dm
	bx = 190
	by = dm
	bz = dl
am:
	R = bv
	S = 0
	T = bw
	U = bx
	V = by
	W = bz
a9:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	if V == ax {
		goto y
	}
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dW {
		goto y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dX
	if dX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dY {
		goto z
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dZ
	if dZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	if T == 0 {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d0 {
		goto A
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d1
	if d1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	if W == 0 {
		goto B
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d2 {
		goto B
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d3
	if d3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	if S == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	d6 = *(*int32)(unsafe.Add(a, uint32(X)+92))
	p = *(*int32)(unsafe.Add(a, uint32(d6)))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(d6))) = bA
	if p == bA {
		goto ba
	}
	gb = m.G5
	if p != gb {
		goto bb
	}
ba:
	if p == 0 {
		goto D
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d7 {
		goto D
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d8
	if d8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	eb = 0
	Z = eb
	aa = eb
	ec = bA
bc:
	Fn1083(m, X, b+128, b+124, b+120)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	ef = *(*int32)(unsafe.Add(a, uint32(X)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = ec
	if ay == 0 {
		goto E
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		goto E
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eh
	if eh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	if aa == 0 {
		goto F
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ei {
		goto F
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ej
	if ej != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if Z == 0 {
		goto G
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		goto G
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = el
	if el != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		goto ao
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if gc == I {
		goto ao
	}
	gd = m.Env.PyException_SetTraceback(m, aA, I)
	a = m.M
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(X)+88))
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = aA
	if aB == 0 {
		goto H
	}
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		goto H
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = en
	if en != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
H:
	if az == 0 {
		goto I
	}
	eo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eo {
		goto I
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ep
	if ep != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
I:
	if I == 0 {
		A = U
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eq {
		A = U
		goto c
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = er
	if er != 0 {
		A = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = U
c:
	es = *(*int32)(unsafe.Add(a, uint32(n)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = ah
	if aC == 0 {
		goto J
	}
	et = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto K
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto L
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ey
	if ey != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aD == 0 {
		goto M
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ez {
		goto M
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eA
	if eA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aE == 0 {
		goto N
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eB {
		goto N
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eC
	if eC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aF == 0 {
		goto O
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eD {
		goto O
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eE
	if eE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
O:
	eF = m.G1
	Fn969(m, eF+53785, A, eF+4316)
	a = m.M
	j = 0
a:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto P
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		goto P
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eH
	if eH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto Q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eI {
		goto Q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eJ
	if eJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto R
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eK {
		goto R
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eL
	if eL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		goto S
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eM {
		goto S
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eN
	if eN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
S:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == 0 {
		ab = j
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eO {
		ab = j
		goto h
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eP
	if eP != 0 {
		ab = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ab = j
	goto h
Z:
	switch l2 + -2 {
	case 0:
		bP = 1
		goto ap
	case 1:
		goto bd
	default:
		goto aJ
	}
aa:
	e4 = m.G1
	e5 = Fn1066(m, l3, l1+l2<<2, b+64, b+96, l2, aS, e4+53815)
	a = m.M
	if e5 < 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e6 != 0 {
		goto be
	}
	aW = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bI {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bI + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
be:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bJ != 0 {
		ad = bJ
		goto bg
	}
	e7 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[9])))
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bK + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ad = ac
bg:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bL != 0 {
		ae = bL
		goto bi
	}
	e8 = m.G11
	bM = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < bM {
		goto bj
	}
	e9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(e9))) = bM + 1
bj:
	bN = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	ae = bN
bi:
	if 1 < uint32(l2) {
		q = ae
		ag = ad
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fa == 0 {
		eQ = l2
		goto ad
	}
	aX = l2 + 1
	if aX == 2 {
		q = ae
		ag = ad
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b+96+aX<<2)))
	if fb == 0 {
		eQ = aX
		goto ad
	}
	q = ae
	ag = ad
	goto i
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	goto aa
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	goto ab
aI:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bF + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	goto ac
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bR + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	if bP == 0 {
		goto bp
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bS + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
bp:
	fc = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[9])))
	bT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bT + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	fd = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < bU {
		goto bs
	}
	fe = m.G11
	*(*int32)(unsafe.Add(a, uint32(fe))) = bU + 1
bs:
	bV = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	q = bV
	ag = af
	goto i
bd:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bO + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	bP = 0
	goto ap
aK:
	bW = J + 7675
	goto aL
aM:
	bX = 2
	goto aN
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b0 + 1
bu:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b1 + 1
bv:
	fl = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	g = a4
	ah = u
	h = fl
	goto aR
aq:
	aw = 0
	bv = aw
	bw = aw
	bx = 189
	by = aw
	bz = aw
	goto am
ar:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = dV
	goto a
aS:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if b2 <= b3 {
		b4 = b3
		goto aT
	}
	k = b2
	s = 182
	goto b
j:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		goto as
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	k = am
	s = an
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(n)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ah
	if al == 0 {
		goto T
	}
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	if g == 0 {
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	if h == 0 {
		j = v
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		j = v
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		j = v
		goto a
	}
	dV = v
	goto ar
bw:
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	if a9 == 0 {
		am = a6
		C = L
		an = cb
		goto j
	}
	cn = a6
	v = a9
	co = L
	goto at
aU:
	if aj == 0 {
		goto bx
	}
	fw = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, K, ai)
	a = m.M
	f = fw
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	cc = 185
	if f != 0 {
		goto bz
	}
	k = 0
	s = cc
	goto b
aV:
	ft = m.Env.PyObject_GetAttr(m, K, ai)
	a = m.M
	i = ft
	goto aW
aX:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b6 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	L = m.Env.PyObject_VectorcallMethod(m, fv, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b7 < 1073741824 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
V:
	if L != 0 {
		goto bC
	}
	k = 0
	s = b5
	goto b
bB:
	a5 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	b9 = a5
bE:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto V
bD:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8
	goto bE
bC:
	cb = 183
	a6 = m.Env.PyList_New(m, int32(0))
	a = m.M
	if a6 != 0 {
		goto bw
	}
	am = 0
	C = L
	an = cb
	goto j
bx:
	fx = m.Env.PyObject_GetAttr(m, K, ai)
	a = m.M
	f = fx
	goto by
bz:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cd + 1
bF:
	fy = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	fz = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	if r == 0 {
		goto bG
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ce + 1
bH:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[12])))
	a7 = m.Env.PyObject_VectorcallMethod(m, fB, b+64, int32(-2147483646), r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto au
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ch {
		goto av
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ci
	if ci != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto aw
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	if a7 == 0 {
		k = cj
		s = cc
		goto b
	}
	cm = 0
	ak = m.Env.PyList_New(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	if ak != 0 {
		goto bI
	}
	k = cm
	s = 186
	goto b
bG:
	am = f
	C = f
	an = 185
	goto j
bI:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	if a8 != 0 {
		cn = ak
		v = a8
		co = a7
		goto at
	}
	am = 0
	C = ak
	an = 185
	goto j
aY:
	D = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cH + 1
bJ:
	E = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	if E == 0 {
		o = 0
		c = D
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cI {
		o = E
		c = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cI + 1
	o = E
	c = D
	goto s
aZ:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ax
	}
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, cL, fF)
	a = m.M
	if fG != 0 {
		goto bK
	}
	A = 188
	goto c
ax:
	cM = Fn972(m, bb)
	a = m.M
	if cM != 0 {
		d = cM
		goto af
	}
	A = 188
	goto c
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
u:
	fT = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ar = fT
	goto t
ag:
	if cN&67108864 == 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= bg {
		goto bL
	}
	bm = 0
ay:
	ar = bm
	goto t
d:
	cT = O
	goto a2
a0:
	bf = c
bM:
	if bf == 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if cS != d {
		bf = cS
		goto bM
	}
	O = cO
	goto d
a1:
	bd = bc + 16
	be = cP + -1
bO:
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	cR = base.B2i32(cQ == d)
	if cQ == d {
		O = cR
		goto d
	}
	if be != 0 {
		bd = bd + 4
		be = be + -1
		goto bO
	}
	O = cR
	goto d
bN:
	fM = m.G18
	O = base.B2i32(d == fM)
	goto d
bL:
	bh = d + 16
	cU = bg
bP:
	fN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if c == fN {
		goto bQ
	}
	cV = cU + -1
	if cV != 0 {
		bh = bh + 4
		cU = cV
		goto bP
	}
	bi = 0
bR:
	F = *(*int32)(unsafe.Add(a, uint32(d+16+bi<<2)))
	fO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if -1 < fP {
		goto e
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if fQ&64 == 0 {
		goto e
	}
	aq = 1
	if c == F {
		P = aq
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bj == 0 {
		goto bS
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if cW < 1 {
		goto e
	}
	bk = bj + 16
	cX = cW
bT:
	fR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fR == F {
		P = aq
		goto f
	}
	cY = cX + -1
	if cY == 0 {
		goto e
	}
	bk = bk + 4
	cX = cY
	goto bT
bQ:
	bm = 1
	goto ay
f:
	bm = P
	goto ay
bU:
	P = 0
	goto f
e:
	c0 = bi + 1
	if c0 != bg {
		bi = c0
		goto bR
	}
	goto bU
bS:
	bl = c
bV:
	if bl == 0 {
		goto bW
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if cZ != F {
		bl = cZ
		goto bV
	}
	P = aq
	goto f
bW:
	fS = m.G18
	if F == fS {
		P = aq
		goto f
	}
	goto e
a4:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bX
	}
	fY = m.G15
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, dd, fZ)
	a = m.M
	if f0 == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	de = Fn972(m, bn)
	a = m.M
	if de == 0 {
		goto aq
	}
	l = de
	goto aj
a8:
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f6 = m.G21
	if f5 == f6 {
		goto bY
	}
	H = l
	dr = b + 68
	ds = -2147483648
	x = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	f7 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[13])))
	if y == 0 {
		dC = H
		dD = G
		dE = x
		goto b0
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dt + 1
b1:
	bq = m.Env.PyObject_Vectorcall(m, H, dr, ds, y)
	a = m.M
	if x == 0 {
		goto W
	}
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto W
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto az
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dx
	if dx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
az:
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dy {
		goto aA
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dz
	if dz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dA {
		goto aB
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dB
	if dB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	if bq != 0 {
		goto b2
	}
	br = 0
	dC = br
	dD = br
	dE = br
b0:
	bv = dC
	bw = dD
	bx = 189
	by = dE
	bz = 0
	goto am
bY:
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dn + 1
b3:
	do = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < do {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = do + 1
b4:
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto aC
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aC:
	H = bo
	dr = b + 64
	ds = 1
	x = bp
	goto bZ
b2:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z == 0 {
		au = 0
		R = au
		S = bq
		T = au
		U = 189
		V = au
		W = au
		goto a9
	}
	f8 = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < dF {
		goto b5
	}
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = dF + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bq
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ga
	bs = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dG {
		goto aD
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dH
	if dH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dK {
		goto aF
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dL
	if dL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aF:
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dM {
		goto aG
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dN
	if dN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(n)+92))
	av = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = ah
	if av == 0 {
		goto X
	}
	dP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dP {
		goto X
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dQ
	if dQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
X:
	if g == 0 {
		goto Y
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dR {
		goto Y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dS
	if dS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if h == 0 {
		j = z
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dT {
		j = z
		goto a
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dU
	if dU != 0 {
		j = z
		goto a
	}
	dV = z
	goto ar
bb:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d9 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d9 + 1
b6:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if Y != 0 {
		goto b7
	}
	bC = 0
aH:
	Z = bC
	aa = bB
	ec = p
	goto bc
b7:
	ea = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ea {
		bC = Y
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ea + 1
	bC = Y
	goto aH
}
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, fb, b, d, aV, fc, fd, aW, bN, fe, ff, fg, fh, bO, aX, fi int32
	var bP, fj, fk, o, bQ, fl, fm, bR, bS, bT, aY, bU, aj, fn, bV, fo int32
	var aZ, ak, al, am, bW, an, ao, ap, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, a0, a1, a2, c, X, a3, a4, a5, aq, k, x, s, l, Y, fp int32
	var fq, b6, fr, a6, b7, a7, b8, b9, a8, a9, ba, ar, ca, as, cb, cc int32
	var cd, ce, fs, bb, ft, Z, cf, cg, fu, fv, fw, ch, fx, fy, fz, ci int32
	var bc, y, fA, cj, bd, fB, ck, fC, fD, D, z, fE, fF, P, aa, cl int32
	var cm, be, bf, cn, co, at, u, au, E, cp, fG, F, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, bg, fH, G, cA, cB, H, fI, cC, cD, fJ int32
	var fK, cE, A, fL, cF, cG, I, cH, cI, cJ, av, fM, J, cK, fN, Q int32
	var ab, cL, cM, bh, bi, cN, cO, aw, B, K, ax, cP, ac, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, fO, bj, L, fP, cZ, bk, c0, bl, c1, fQ int32
	var ay, az, aA, c2, bm, c3, fR, v, fS, fT, R, S, c4, c5, bn, bo int32
	var c6, c7, C, aB, N, aC, c8, e, c9, da, db, dc, dd, fU, bp, fV int32
	var fW, fX, fY, fZ, f0, de, df, f1, dg, dh, di, dj, f2, f3, f4, f5 int32
	var dk, f6, f7, aD, f8, f9, ga, gb, gc, gd, ge, n, gf, gg, gh, gi int32
	var gj, gk, gl, bq, gm, gn, gp, gq, gr, dl, br, dm, gs, gt, gu, f int32
	var gv, dn, gw, gx, gy, gz, gA, gB, gC, gD, do, bs, dp, gE, dq, dr int32
	var gF, ds, dt, ad, du, dv, gG, dw, gH, dx, dy, T, gI, gJ, aE, dz int32
	var dA, dB, j, bt, dC, dD, bu, dE, dF, aF, dG, dH, aG, dI, dJ, aH int32
	var dK, dL, aI, dM, dN, dO, gK, gL, gM, U, gN, dP, gO, gP, gQ, dQ int32
	var gR, gS, gT, gU, p, dR, dS, dT, dU, gV, gW, gX, gY, gZ, bv, dV int32
	var dW, g0, g1, g2, g3, bw, dX, aJ, dY, dZ, d0, d1, ae, aK, d2, d3 int32
	var aL, d4, d5, d6, aM, d7, d8, d9, aN, ea, eb, ec, aO, ed, ee, ef int32
	var eg, eh, ei, ej, g4, ek, g5, el, g6, g7, g8, em, g9, ha, hb, hc int32
	var w, en, eo, ep, eq, bx, hd, he, by, er, es, et, eu, ev, ew, hf int32
	var O, ex, bz, bA, g, h, i, aP, ey, ez, eA, eB, eC, eD, af, aQ int32
	var eE, eF, aR, eG, eH, hg, eI, eJ, hh, q, hi, r, hj, hk, hl, hm int32
	var eK, hn, eL, bB, eM, bC, bD, eN, eO, bE, eP, ho, ag, eQ, bF, bG int32
	var eR, hp, eS, bH, V, hq, hr, hs, aS, bI, eT, bJ, eU, ht, eV, bK int32
	var eW, hu, eX, ah, bL, hv, bM, aT, eY, eZ, aU, e0, e1, e2, hw, hx int32
	var W, ai, e3, e4, hy, hz, e5, e6, e7, e8, hA, e9 int32
	var fa int64
	_, _ = gk, gr
	t = 0
	fb = m.G0
	b = fb - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aV = b + 48
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fc {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		e9 = t
	}
aD:
	m.G0 = b + 80
	return e9
V:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e9 = hA
	goto aD
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1213(m, l0)
	a = m.M
	goto V
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		goto m
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto m
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == 0 {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		goto n
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eH
	if eH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hg == 0 {
		goto k
	}
	eI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+88))
	if eJ != 0 {
		goto aE
	}
	q = 0
aF:
	hi = m.G25
	r = *(*int32)(unsafe.Add(a, uint32(hi)))
	if q == r {
		goto aG
	}
	hj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+84))
	if -1 < hk {
		goto o
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if hl&64 == 0 {
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hm)+84))
	if -1 < eK {
		goto W
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if hn&64 == 0 {
		goto W
	}
	eL = 1
	if q == r {
		ag = eL
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if bB == 0 {
		goto aH
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if 1 <= eM {
		goto aI
	}
	eQ = 0
aJ:
	bM = eQ
X:
	if bM == 0 {
		goto c
	}
aG:
	Fn1298(m, eI, b+44, b+76, b+72)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aT == 0 {
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eY {
		goto p
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eZ
	if eZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aU == 0 {
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e0 {
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e1
	if e1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
q:
	e2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e2 + 42710
	hw = m.G6
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	W = m.Env.PyObject_CallFunction(m, hx, e2+24961, b)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W != 0 {
		goto aK
	}
	if ai == 0 {
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e3 {
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e4
	if e4 == 0 {
		e7 = ai
		goto Y
	}
c:
	e8 = m.G1
	Fn1203(m, e8+82336, af, e8+3265)
	a = m.M
	goto k
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP == 0 {
		goto r
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ey {
		goto r
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez
	if ez != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eA {
		goto s
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eB
	if eB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if g == 0 {
		af = h
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eC {
		af = h
		goto f
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	if eD != 0 {
		af = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	af = h
	goto f
t:
	g = bz
	h = bA
	i = 0
	goto a
u:
	aq = a0
	k = a1
	x = a2
	s = a3
	l = a4
	Y = a5
v:
	switch aq {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
	Fn1185(m, s)
	a = m.M
	Fn1185(m, Y)
	a = m.M
	Fn1185(m, k)
	a = m.M
	if l == 0 {
		O = k
		goto d
	}
	g4 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[14])))
	g5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	el = *(*int32)(unsafe.Add(a, uint32(g5)+64))
	if el != 0 {
		goto aN
	}
	g6 = m.Env.PyObject_Call(m, l, ek, int32(0))
	a = m.M
	w = g6
w:
	en = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	if w == 0 {
		goto aa
	}
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		O = w
		goto d
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		O = w
		goto d
	}
	bx = w
aO:
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	O = bx
d:
	aq = 0
	k = O
	goto v
aC:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = fa
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = fa
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l2 == bZ {
		goto aP
	}
	a0 = 2
	a1 = b2
	a2 = b5
	c = bY
	X = b4
	a3 = b0
	a4 = b1
	a5 = b3
	goto u
aB:
	fd = m.G5
	if l2 == fd {
		goto aQ
	}
	aW = 0
	bN = 64
	if l2 == aW {
		bz = aW
		bA = bN
		goto t
	}
	fe = m.G1
	ff = m.G10
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	m.Env.PyErr_SetString(m, fg, fe+56311)
	a = m.M
	bz = aW
	bA = bN
	goto t
aQ:
	fh = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[15])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if bP == 0 {
		goto aR
	}
	fj = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, aX, bO)
	a = m.M
	o = fj
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	if o != 0 {
		goto aT
	}
	af = 65
	goto f
aR:
	fk = m.Env.PyObject_GetAttr(m, aX, bO)
	a = m.M
	o = fk
	goto aS
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fl = m.G30
	if bQ == fl {
		goto aU
	}
	fm = m.G31
	if bQ != fm {
		goto aV
	}
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if bR <= 1073741823 {
		goto aW
	}
	an = 0
	ao = o
	ap = 0
x:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	a0 = bX
	a1 = t
	a2 = an
	c = ao
	X = ap
	a3 = t
	a4 = t
	a5 = t
	goto u
ab:
	if 1073741823 < aZ {
		an = ak
		ao = al
		ap = am
		goto x
	}
	bW = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		an = ak
		ao = al
		ap = am
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	an = ak
	ao = al
	ap = am
	goto x
aV:
	aY = 0
	bU = 65
	aj = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aj == aY {
		bz = aY
		bA = bU
		goto t
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fn)+112))
	if bV == 0 {
		g = aY
		h = bU
		i = aj
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = fo
	ak = -1
	al = aj
	am = bV
	goto ab
aW:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	bT = 0
	aZ = bS
	ak = bT
	al = o
	am = bT
	goto ab
aP:
	a0 = 1
	a1 = b2
	a2 = b5
	c = bY
	X = b4
	a3 = b0
	a4 = b1
	a5 = b3
	goto u
ac:
	g = ex
	h = 66
	i = c
	goto a
aa:
	ex = 0
	goto ac
aX:
	aq = 2
	k = ay
	x = ar
	s = az
	l = A
	Y = aA
	goto v
l:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto ad
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	if eu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ew {
		goto k
	}
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(hf))) = ew + 1
	goto k
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
y:
	by = 0
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < er {
		g = by
		h = z
		i = c
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = es
	if es != 0 {
		g = by
		h = z
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = by
	h = z
	i = c
	goto a
aZ:
	hd = m.G4
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	m.Env.PyErr_SetObject(m, he, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto y
aM:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aI == 0 {
		goto A
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dM {
		goto A
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dN
	if dN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
A:
	dO = m.G1
	Fn1203(m, dO+81507, 67, dO+3265)
	a = m.M
	Fn1298(m, l1, b+64, b+56, b+60)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gM
	U = m.Env.PyTuple_FromArray(m, b+44, int32(3))
	a = m.M
	if U == 0 {
		goto B
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gN)+64))
	if dP != 0 {
		goto a0
	}
	gO = m.Env.PyObject_Call(m, l, U, int32(0))
	a = m.M
	p = gO
C:
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dS
	if dS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if p == 0 {
		goto B
	}
	gV = m.G12
	if p == gV {
		goto ag
	}
	gW = m.G11
	if p == gW {
		goto ag
	}
	gX = m.G5
	if p != gX {
		goto a1
	}
ag:
	gY = m.G12
	bv = base.B2i32(p == gY)
a2:
	dV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dV {
		goto ah
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dW
	if dW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	if bv < 0 {
		goto B
	}
	if bv != 0 {
		goto a3
	}
	g0 = m.Env.PyThreadState_Get(m)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1229(m, g0, g1, g2, g3)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
B:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = Y
	if aJ == 0 {
		goto D
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dY {
		goto D
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dZ
	if dZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto E
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	ae = 0
	aK = 66
	if k == ae {
		g = ae
		h = aK
		i = c
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		g = ae
		h = aK
		i = c
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d3
	if d3 != 0 {
		g = ae
		h = aK
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = ae
	h = aK
	i = c
	goto a
aL:
	if X != 0 {
		goto a4
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = m.G30
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fp != fq {
		goto a5
	}
	if b6 <= x {
		goto l
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(fr+x<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if b7 < 1073741824 {
		b9 = b7
		a8 = a6
		goto ai
	}
	a9 = a6
aj:
	ar = x + 1
	ca = a9
a6:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ca
	if as == 0 {
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cb {
		goto F
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cc
	if cc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
F:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[16])))
	bb = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[17])))
	ft = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bb, ft)
	a = m.M
	if Z == cd {
		goto a7
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cf + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	y = Z
a9:
	fA = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[18])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if ck == 0 {
		goto ba
	}
	fC = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, bd, cj)
	a = m.M
	D = fC
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	z = 66
	if D != 0 {
		goto bc
	}
	g = 0
	h = z
	i = c
	goto a
a7:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto ak
	}
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, ch, fy)
	a = m.M
	if fz != 0 {
		goto bd
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	ex = ci
	goto ac
be:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto l
	}
	fu = m.G25
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn1234(m, cg, fv)
	a = m.M
	if fw != 0 {
		goto aY
	}
	g = 0
	h = 65
	i = c
	goto a
a4:
	ba = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	if ba == 0 {
		goto be
	}
	ar = x
	ca = ba
	goto a6
ai:
	*(*int32)(unsafe.Add(a, uint32(a8))) = b9 + 1
	a9 = a8
	goto aj
a5:
	if b6 <= x {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+x<<2+16)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b8 {
		a9 = a7
		goto aj
	}
	b9 = b8
	a8 = a7
	goto ai
ak:
	bc = Fn1205(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	if bc == 0 {
		goto aa
	}
	y = bc
	goto a9
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
ba:
	fD = m.Env.PyObject_GetAttr(m, bd, cj)
	a = m.M
	D = fD
	goto bb
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fF = m.G21
	if fE == fF {
		goto bf
	}
	at = aV
	u = 0
	au = -2147483648
	E = y
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	cp = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	F = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[20])))
	if F == 0 {
		g = u
		h = z
		i = c
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cq + 1
bg:
	cr = m.Env.PyObject_Vectorcall(m, E, at, au, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	if u == 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto al
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto am
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto an
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	if cr == bg {
		g = bg
		h = z
		i = c
		goto a
	}
	fH = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[21])))
	H = m.Env.X_PyType_Lookup(m, cA, cB)
	a = m.M
	if H == 0 {
		goto bh
	}
	fI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fI)+136))
	if cC != 0 {
		goto bi
	}
	cD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cD {
		A = H
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cD + 1
	A = H
ao:
	fL = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[22])))
	I = m.Env.X_PyType_Lookup(m, cF, cG)
	a = m.M
	if I == 0 {
		goto aZ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+136))
	if cI != 0 {
		goto bj
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = I
	cK = cH
bl:
	fN = m.G21
	if cK == fN {
		goto bm
	}
	aw = -2147483648
	B = 0
	K = J
	ax = aV
I:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	ac = Fn1196(m, K, ax, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	if B == cP {
		goto J
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto J
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cR
	if cR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto ap
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cU
	if ac == cU {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		goto aq
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cW
	if cW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto ar
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bj = fO
bn:
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	if L == 0 {
		goto bo
	}
	fP = m.G5
	if L != fP {
		goto bp
	}
bo:
	cZ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cZ != 0 {
		bj = cZ
		goto bn
	}
	bk = 0
	ay = bk
	az = bk
	aA = bk
bq:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c3 {
		v = bm
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c3 + 1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = fR
br:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fT = m.G21
	if fS == fT {
		goto bs
	}
	C = c2
	aB = aV
	N = v
	aC = -2147483648
K:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	e = Fn1196(m, N, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	if C == c8 {
		goto L
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto L
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	if da != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	if e == dd {
		goto bt
	}
	fU = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[23])))
	if bp != fV {
		goto bu
	}
	fW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if fW == 0 {
		goto bv
	}
	fX = m.G1
	fY = m.G6
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	m.Env.PyErr_SetString(m, fZ, fX+5149)
	a = m.M
	j = -1
b:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if j == 1 {
		goto bw
	}
	if j != 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dE = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dE {
		goto au
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dF
	if dF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto aX
bf:
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cl + 1
bx:
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cm {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cm + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	be = 1
	bf = b + 44
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		at = bf
		u = aa
		au = be
		E = P
		goto G
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		at = bf
		u = aa
		au = be
		E = P
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	at = bf
	u = aa
	au = be
	E = P
	goto G
bj:
	av = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, I, G, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	if av == 0 {
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	J = av
	cK = fM
	goto bl
bz:
	g = 0
	h = z
	i = c
	goto a
bi:
	cE = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, H, G, cA)
	a = m.M
	if cE == 0 {
		goto bz
	}
	A = cE
	goto ao
bh:
	fJ = m.G4
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetObject(m, fK, cB)
	a = m.M
	g = 0
	h = z
	i = c
	goto a
bm:
	Q = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL + 1
bA:
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cM {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bh = 1
	bi = b + 44
	cN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cN {
		aw = bh
		B = ab
		K = Q
		ax = bi
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cO
	if cO != 0 {
		aw = bh
		B = ab
		K = Q
		ax = bi
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aw = bh
	B = ab
	K = Q
	ax = bi
	goto I
bp:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c0 + 1
bC:
	bl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c1 + 1
bD:
	fQ = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	ay = fQ
	az = bl
	aA = L
	goto bq
bs:
	R = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c4 + 1
bE:
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c5 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	bn = 1
	bo = b + 44
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c6 {
		C = R
		aB = bo
		N = S
		aC = bn
		goto K
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c7
	if c7 != 0 {
		C = R
		aB = bo
		N = S
		aC = bn
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	C = R
	aB = bo
	N = S
	aC = bn
	goto K
h:
	aq = 1
	k = ay
	x = ar
	s = az
	l = A
	Y = aA
	goto v
bt:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aG == 0 {
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dI {
		goto h
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dJ
	if dJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto h
av:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = dB
	goto b
bG:
	gI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gJ = Fn1233(m, gI, b+68)
	a = m.M
	if gJ != 0 {
		goto bH
	}
	aE = 0
bI:
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		j = aE
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	if dA != 0 {
		j = aE
		goto b
	}
	dB = aE
	goto av
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T
	j = 1
	goto b
bu:
	di = *(*int32)(unsafe.Add(a, uint32(bp)+40))
	if di == 0 {
		goto aw
	}
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj == 0 {
		goto aw
	}
	f2 = m.T0[dj].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	n = f2
M:
	if n != 0 {
		goto bJ
	}
	Fn1297(m, e)
	a = m.M
	j = -1
	goto b
bv:
	f0 = m.G5
	de = Fn1218(m, e, f0, b+68)
	a = m.M
	if de != 1 {
		j = de
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = df + 1
bK:
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(f1)+40))
	if dg == 0 {
		T = e
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	if dh == 0 {
		T = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dh
	T = e
	goto e
bL:
	gG = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	dw = m.T0[gG].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	if dw == 0 {
		goto bG
	}
	gH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gH)+40))
	if dx == 0 {
		T = f
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if dy == 0 {
		T = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dy
	T = f
	goto e
N:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		j = ad
		goto b
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv == 0 {
		dB = ad
		goto av
	}
	j = ad
	goto b
bM:
	gE = m.G5
	dq = Fn1218(m, f, gE, b+68)
	a = m.M
	if dq != 1 {
		ad = dq
		goto N
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dr + 1
bN:
	gF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gF)+40))
	if ds == 0 {
		goto ax
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if dt == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dt
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	ad = 1
	goto N
ay:
	gB = m.G1
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	m.Env.PyErr_SetString(m, gD, gB+56438)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		j = -1
		goto b
	}
	bs = -1
	dp = do + bs
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		j = bs
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = bs
	goto b
O:
	gv = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[23])))
	if dn != gw {
		goto bL
	}
	gx = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if gx == 0 {
		goto bM
	}
	gy = m.G1
	gz = m.G6
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	m.Env.PyErr_SetString(m, gA, gy+5149)
	a = m.M
	ad = -1
	goto N
bJ:
	gl = m.Env.PyIter_Check(m, n)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if gl != 0 {
		goto bO
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gm
	gn = m.G1
	gp = m.G10
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+95107, b+16)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		j = -1
		goto b
	}
	br = -1
	dm = dl + br
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		j = br
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = br
	goto b
bP:
	gf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gg
	gh = m.G1
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, gh+43064, b+32)
	a = m.M
	j = -1
	goto b
aw:
	f3 = m.G44
	if bp != f3 {
		goto az
	}
	f4 = m.Env.PyGen_GetCode(m, e)
	a = m.M
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+25)))
	if f5&1 == 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= dk {
		f = e
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dk + 1
	f = e
	goto O
az:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[24])))
	aD = m.Env.PyObject_VectorcallMethod(m, f7, b+44, int32(-2147483647), int32(0))
	a = m.M
	if aD != 0 {
		n = aD
		goto M
	}
	f8 = m.G4
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_ExceptionMatches(m, f9)
	a = m.M
	if ga == 0 {
		n = aD
		goto M
	}
	gb = m.G1
	gc = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[24])))
	ge = m.Env.PyObject_HasAttr(m, e, gd)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, gc)
	a = m.M
	if ge == 0 {
		goto bP
	}
	n = aD
	goto M
bO:
	gs = m.G45
	gt = m.G1
	if bq == gs {
		goto ay
	}
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[23])))
	if bq == gu {
		goto ay
	}
	f = n
	goto O
bH:
	aE = -1
	goto bI
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dG {
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH
	if dH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto V
a3:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == 0 {
		goto Q
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d4 {
		goto Q
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d5
	if d5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d6
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM == d6 {
		goto R
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto R
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == d9 {
		goto S
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ea {
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eb
	if eb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
S:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = Y
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ed
	if aO == ed {
		goto T
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ee {
		goto T
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ef
	if ef != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	if s == 0 {
		goto U
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	if k == 0 {
		O = k
		goto d
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		O = k
		goto d
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		O = k
		goto d
	}
	bx = k
	goto aO
a0:
	gP = m.G1
	gQ = m.Env.Py_EnterRecursiveCall(m, gP+12646)
	a = m.M
	if gQ != 0 {
		p = 0
		goto C
	}
	dQ = m.T0[dP].(func(*base.Module, int32, int32, int32) int32)(m, l, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dQ != 0 {
		p = dQ
		goto C
	}
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR != 0 {
		goto bQ
	}
	gS = m.G1
	gT = m.G14
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetString(m, gU, gS+45831)
	a = m.M
bQ:
	p = 0
	goto C
a1:
	gZ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bv = gZ
	goto a2
aN:
	g7 = m.G1
	g8 = m.Env.Py_EnterRecursiveCall(m, g7+12646)
	a = m.M
	if g8 != 0 {
		w = 0
		goto w
	}
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, l, ek, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if em != 0 {
		w = em
		goto w
	}
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		goto bR
	}
	ha = m.G1
	hb = m.G14
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+45831)
	a = m.M
bR:
	w = 0
	goto w
aE:
	hh = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	q = hh
	goto aF
o:
	hv = m.Env.PyErr_GivenExceptionMatches(m, q, r)
	a = m.M
	bM = hv
	goto X
W:
	if eK&67108864 == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= bF {
		goto bS
	}
	bL = 0
aA:
	bM = bL
	goto X
g:
	eQ = ag
	goto aJ
aH:
	bE = q
bT:
	if bE == 0 {
		goto bU
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bE)+128))
	if eP != r {
		bE = eP
		goto bT
	}
	ag = eL
	goto g
aI:
	bC = bB + 16
	bD = eM + -1
bV:
	eN = *(*int32)(unsafe.Add(a, uint32(bC)))
	eO = base.B2i32(eN == r)
	if eN == r {
		ag = eO
		goto g
	}
	if bD != 0 {
		bC = bC + 4
		bD = bD + -1
		goto bV
	}
	ag = eO
	goto g
bU:
	ho = m.G18
	ag = base.B2i32(r == ho)
	goto g
bS:
	bG = r + 16
	eR = bF
bW:
	hp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if q == hp {
		goto bX
	}
	eS = eR + -1
	if eS != 0 {
		bG = bG + 4
		eR = eS
		goto bW
	}
	bH = 0
bY:
	V = *(*int32)(unsafe.Add(a, uint32(r+16+bH<<2)))
	hq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+84))
	if -1 < hr {
		goto i
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if hs&64 == 0 {
		goto i
	}
	aS = 1
	if q == V {
		ah = aS
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if bI == 0 {
		goto bZ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if eT < 1 {
		goto i
	}
	bJ = bI + 16
	eU = eT
b0:
	ht = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ht == V {
		ah = aS
		goto j
	}
	eV = eU + -1
	if eV == 0 {
		goto i
	}
	bJ = bJ + 4
	eU = eV
	goto b0
bX:
	bL = 1
	goto aA
j:
	bL = ah
	goto aA
b1:
	ah = 0
	goto j
i:
	eX = bH + 1
	if eX != bF {
		bH = eX
		goto bY
	}
	goto b1
bZ:
	bK = q
b2:
	if bK == 0 {
		goto b3
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	if eW != V {
		bK = eW
		goto b2
	}
	ah = aS
	goto j
b3:
	hu = m.G18
	if V == hu {
		ah = aS
		goto j
	}
	goto i
Y:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	goto c
aK:
	m.Env.PyException_SetCause(m, W, ai)
	a = m.M
	hy = m.G6
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetObject(m, hz, W)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e5 {
		goto c
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e6
	if e6 != 0 {
		goto c
	}
	e7 = W
	goto Y
}
func Fn1464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, eH, b, c, eI, eJ, bk, eK, eL, eM, eN, bl, aN, eO, bm, eP int32
	var eQ, aO, bn, eR, bo, bp, bq, C, eS, br, bs, aP, bt, bu, eT, bv int32
	var bw, bx, D, by, bz, bA, ah, eU, bB, E, eV, ai, aj, bC, bD, bE int32
	var bF, I, Z, bG, bH, bI, J, bJ, bK, bL, bM, bN, bO, bP, bQ, eW int32
	var ak, bR, bS, eX, bT, bU, K, eY, aQ, t, eZ, bV, al, bW, aR, bX int32
	var e0, bY, aS, bZ, b0, e1, L, e2, am, b1, b2, e3, b3, b4, b5, b6 int32
	var e4, e5, b7, aT, b8, b9, l, u, i, j, aa, v, e6, ca, aU, e7 int32
	var cb, e8, e9, fa, fb, cc, fc, fd, fe, cd, ce, ff, fg, fh, cf, aV int32
	var fi, cg, fj, fk, fl, fm, ch, ci, cj, ck, cl, cm, cn, co, fn, fo int32
	var cp, cq, an, N, cr, cs, aW, aX, aY, O, fp, ct, fq, fr, fs, cu int32
	var ft, fu, fv, fw, w, cv, cw, cx, cy, cz, cA, cB, fx, cC, cD, aZ int32
	var a0, a1, a2, a3, a4, ao, ap, fy, cE, n, k, P, x, ab, y, F int32
	var G, H, fz, fA, fB, fC, fD, a5, cF, cG, cH, fE, a6, Q, o, R int32
	var p, cI, aq, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, ar, cY, cZ, c0, c1, c2, c3, c4, S, h, fF, c5, fG, c6 int32
	var fH, fI, fJ, c7, fK, fL, fM, fN, z, c8, c9, da, db, dc, dd, de int32
	var fO, as, df, dg, fP, fQ, dh, di, at, a7, a8, dj, au, T, fR, dk int32
	var dl, a9, fS, dm, fT, fU, fV, ba, dn, do, fW, dp, fX, fY, g, U int32
	var av, dq, dr, ds, aw, dt, du, dv, ax, dw, dx, dy, q, bb, fZ, dz int32
	var dA, dB, bc, dC, ac, dD, bd, dE, dF, f0, be, f1, ad, dG, dH, f2 int32
	var f3, f4, bf, bg, A, f5, f6, ay, az, dI, dJ, dK, dL, dM, ae, V int32
	var dN, dO, W, dP, dQ, dR, dS, dT, dU, dV, dW, dX, bh, dY, dZ, d0 int32
	var d1, f7, aA, d2, d3, d4, r, s, d5, f8, d6, d7, bi, f9, d8, ga int32
	var gb, d9, ea, B, eb, ec, ed, ee, ef, eg, aB, eh, ei, aC, ej, ek int32
	var aD, aE, el, em, en, eo, ep, eq, er, es, X, aF, aG, gc, gd, aH int32
	var et, eu, ev, ew, aI, ex, ey, d, e, aJ, ez, eA, af, ag, aK, eB int32
	var eC, aL, eD, eE, ge, eF, gf, aM, Y int32
	var eG, bj int64
	_ = gd
	f = 0
	eH = m.G0
	b = eH - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eI {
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
	default:
		Y = f
	}
d:
	m.G0 = b + 64
	return Y
U:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = L
	m.Env.PyObject_GC_Track(m, aM)
	a = m.M
	Y = aM
	goto d
e:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Y = gf
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1328(m, l0)
	a = m.M
	goto e
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aK == 0 {
		goto m
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eB {
		goto m
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC
	if eC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aL == 0 {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eD {
		goto n
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eE
	if eE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	ge = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if ge == 0 {
		goto i
	}
	eF = m.G1
	Fn1460(m)
	a = m.M
	Fn1317(m, eF+10256, ag, eF+873)
	a = m.M
	goto i
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ == 0 {
		af = d
		ag = e
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ez {
		af = d
		ag = e
		goto f
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA
	if eA != 0 {
		af = d
		ag = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	af = d
	ag = e
	goto f
V:
	Fn1453(m, g, b+52, b+36, b+40)
	a = m.M
	f8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[25])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(f9)+76))
	if d8 == 0 {
		goto aA
	}
	ga = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, bi, d6, d7)
	a = m.M
	d9 = ga
aB:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+92))
	B = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = d5
	if -1 < d9 {
		goto aC
	}
	if B == 0 {
		goto o
	}
	eb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eb {
		goto o
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ec
	if ec != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ef {
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aC == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	aD = 78
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aE == 0 {
		d = g
		e = aD
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		d = g
		e = aD
		goto a
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = em
	if em != 0 {
		d = g
		e = aD
		goto a
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	d = g
	e = aD
	goto a
j:
	d4 = 0
	r = d4
	s = d4
	d5 = dz
	goto V
aD:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d2 {
		goto t
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d3
	if d3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto e
k:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		goto i
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = d1 + 1
	goto i
W:
	f5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f6 = m.G21
	if f5 == f6 {
		goto aE
	}
	dM = b + 4
	ae = A
	V = 0
	dN = -2147483648
aF:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = Fn1313(m, ae, dM, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	if V == dO {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = 80
	if W == dT {
		d = T
		e = dU
		goto a
	}
	dV = Fn1457(m, l0, W, b+60)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dW {
		goto Y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dX
	if dX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if dV == 1 {
		goto aD
	}
	if dV != 0 {
		d = T
		e = dU
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto k
v:
	d = bg
	e = 80
	goto a
az:
	if l2 != 0 {
		goto k
	}
	bg = l1
	goto v
aG:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dE
	dF = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[26])))
	be = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[27])))
	f1 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f0, be, f1)
	a = m.M
	if ad == dE {
		goto aH
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	A = ad
	goto W
b:
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == U {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw == ds {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dt {
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = du
	if du != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
x:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ax == dv {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
y:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+92))
	q = *(*int32)(unsafe.Add(a, uint32(dy)))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(dy))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	if q == bb {
		goto aJ
	}
	fZ = m.G5
	if q != fZ {
		goto aK
	}
aJ:
	dz = 0
	if q == dz {
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dA {
		goto j
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	if dB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto j
aL:
	fX = m.G4
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	m.Env.PyErr_SetObject(m, fY, bq)
	a = m.M
	goto b
Z:
	if 0 <= dp {
		goto aG
	}
	d = T
	e = 78
	goto a
aM:
	fW = m.Env.PyObject_SetAttr(m, a9, dk, dl)
	a = m.M
	dp = fW
	goto Z
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dn {
		goto b
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = do
	if do != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto b
aN:
	fU = m.G4
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.Env.PyErr_SetObject(m, fV, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto g
aa:
	fR = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[25])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fS)+76))
	if dm == 0 {
		goto aM
	}
	fT = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, a9, dk, dl)
	a = m.M
	dp = fT
	goto Z
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	T = au
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if 1073741823 < a8 {
		au = at
		goto l
	}
	dj = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dj
	if dj != 0 {
		au = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	au = at
	goto l
ay:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fP
	if l2 == 0 {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dh < 1073741824 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	au = l1
	goto l
h:
	if h == 0 {
		T = S
		goto aa
	}
	fF = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[28])))
	fG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fG)+64))
	if c6 != 0 {
		goto aP
	}
	fH = m.Env.PyObject_Call(m, h, c5, int32(0))
	a = m.M
	z = fH
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c8 {
		goto ad
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9
	if c9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	if z == da {
		goto b
	}
	db = Fn1457(m, l0, z, b+60)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	if db == 1 {
		goto aQ
	}
	if db != 0 {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(de)))
	at = S
	a7 = de
	a8 = fO
	goto ab
aR:
	if F == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cR
	if G == cR {
		goto A
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cU
	if H == cU {
		goto B
	}
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto B
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	cX = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = ab
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	if ar == cY {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	if y == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if x == 0 {
		S = n
		h = P
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		S = n
		h = P
		goto h
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		S = n
		h = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	S = n
	h = P
	goto h
c:
	cI = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = R
	if aq == 0 {
		goto E
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	if p == 0 {
		goto F
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto F
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cM
	if cM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if o == 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cN {
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cO
	if cO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
G:
	fz = m.G12
	if k == fz {
		goto af
	}
	fA = m.G11
	if k == fA {
		goto af
	}
	fB = m.G5
	if k != fB {
		goto aS
	}
af:
	fC = m.G12
	a5 = base.B2i32(k == fC)
aT:
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto ag
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH
	if a5 < cH {
		Q = n
		o = x
		R = ab
		p = y
		goto c
	}
	if a5 != 0 {
		goto aR
	}
	fE = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1346(m, fE, F, G, H)
	a = m.M
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	Q = n
	o = x
	R = ab
	p = y
	goto c
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bj
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bj
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	fy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fy
	if l2 == a0 {
		Q = l1
		o = ao
		R = ap
		p = a3
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cE {
		n = l1
		k = l2
		P = a2
		x = ao
		ab = ap
		y = a3
		F = a4
		G = aZ
		H = a1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cE + 1
	n = l1
	k = l2
	P = a2
	x = ao
	ab = ap
	y = a3
	F = a4
	G = aZ
	H = a1
	goto G
aw:
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eG
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if l2 != 0 {
		goto aU
	}
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	Fn1301(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	Fn1301(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	Fn1301(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	Fn1459(m, aa, b+20, b+16, b+12)
	a = m.M
	Fn1453(m, aa, b+32, b+28, b+24)
	a = m.M
	e6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[25])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e7)+76))
	if cb == v {
		goto aV
	}
	e8 = m.G12
	e9 = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, aU, ca, e8)
	a = m.M
	cc = e9
aW:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1458(m, aa, fc, fd, fe)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 <= cc {
		goto aX
	}
	Fn1301(m, cd)
	a = m.M
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce
	ff = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1301(m, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ce
	fg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1301(m, fg)
	a = m.M
	cq = 76
aY:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	N = aa
	cr = cq
aZ:
	cs = m.G1
	Fn1317(m, cs+10236, cr, cs+873)
	a = m.M
	Fn1453(m, N, b+44, b+56, b+48)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if O == 0 {
		Q = N
		o = i
		R = j
		p = l
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fp)+64))
	if ct != 0 {
		goto a0
	}
	fq = m.Env.PyObject_Call(m, u, O, int32(0))
	a = m.M
	w = fq
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	if w == 0 {
		Q = N
		o = i
		R = j
		p = l
		goto c
	}
	cz = Fn1457(m, l0, w, b+60)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto ak
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if cz == 1 {
		goto a1
	}
	if cz != 0 {
		Q = N
		o = i
		R = j
		p = l
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cC
	n = N
	k = fx
	P = cC
	x = i
	ab = j
	y = l
	F = aW
	G = aX
	H = aY
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aQ = eY
a2:
	t = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if t == 0 {
		goto a3
	}
	eZ = m.G5
	if t != eZ {
		goto a4
	}
a3:
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bV != 0 {
		aQ = bV
		goto a2
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	bY = al
	aS = al
	bZ = al
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b0 {
		L = K
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b0 + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = e1
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bZ
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	e3 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[29])))
	if b3 == 0 {
		goto a7
	}
	b4 = m.G1
	b5 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[29]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b4+822756+b5<<2+712)))
	m.Env.X_Py_NewReference(m, b6)
	a = m.M
	aM = b6
	goto U
av:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	if l2 == bT {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bU {
		K = l2
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bU + 1
	K = l2
	goto H
au:
	eJ = m.G5
	if l2 == eJ {
		goto a8
	}
	bk = 64
	if l2 == 0 {
		d = l1
		e = bk
		goto a
	}
	eK = m.G1
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.Env.PyErr_SetString(m, eM, eK+33026)
	a = m.M
	d = l1
	e = bk
	goto a
a8:
	eN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[25])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if bm == 0 {
		goto a9
	}
	eP = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, aN, bl)
	a = m.M
	aO = eP
ba:
	if aO != 0 {
		goto bb
	}
	af = l1
	ag = 70
	goto f
a9:
	eQ = m.Env.PyObject_GetAttr(m, aN, bl)
	a = m.M
	aO = eQ
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aO
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	eR = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[30])))
	C = m.Env.X_PyType_Lookup(m, bp, bq)
	a = m.M
	if C == bn {
		goto aL
	}
	eS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eS)+136))
	if br != 0 {
		goto bc
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	bt = C
be:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
	eT = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[31])))
	D = m.Env.X_PyType_Lookup(m, bw, bx)
	a = m.M
	if D == bu {
		goto aN
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+136))
	if bz != 0 {
		goto bf
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bA + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	bB = by
	E = D
bh:
	eV = m.G21
	if bB == eV {
		goto bi
	}
	I = 0
	Z = E
	bG = b + 4
	bH = -2147483648
bj:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = Fn1313(m, Z, bG, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if I == bI {
		goto J
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		goto al
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	if bM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	if J == bN {
		goto g
	}
	bO = Fn1457(m, l0, J, b+60)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto am
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ
	if bQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if bO == 1 {
		goto bk
	}
	if bO != 0 {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = eW
	goto H
bc:
	aP = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, C, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	if aP == 0 {
		goto b
	}
	bt = aP
	goto be
bf:
	ah = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, D, bv, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	if ah == 0 {
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bB = eU
	E = ah
	goto bh
bi:
	ai = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
bl:
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto an
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	I = ai
	Z = aj
	bG = b
	bH = 1
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bW + 1
bn:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
bo:
	e0 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	bY = t
	aS = e0
	bZ = aR
	goto a5
a7:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[32])))
	b7 = m.Env.X_PyObject_GC_New(m, e5)
	a = m.M
	if b7 != 0 {
		aM = b7
		goto U
	}
	aT = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		Y = aT
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		Y = aT
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	Y = aT
	goto d
aX:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1346(m, aa, cd, fn, fo)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = 74
	goto aY
aU:
	fh = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[25])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fi)+76))
	if cg == 0 {
		goto bp
	}
	fj = m.G12
	fk = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, aV, cf, fj)
	a = m.M
	ch = fk
bq:
	if 0 <= ch {
		goto br
	}
	N = l1
	cr = 76
	goto aZ
aV:
	fa = m.G12
	fb = m.Env.PyObject_SetAttr(m, aU, ca, fa)
	a = m.M
	cc = fb
	goto aW
bp:
	fl = m.G12
	fm = m.Env.PyObject_SetAttr(m, aV, cf, fl)
	a = m.M
	ch = fm
	goto bq
br:
	if l == 0 {
		goto L
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto L
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if j == 0 {
		goto M
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cm
	if i == cm {
		goto N
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	S = l1
	h = u
	goto h
a0:
	fr = m.G1
	fs = m.Env.Py_EnterRecursiveCall(m, fr+12646)
	a = m.M
	if fs != 0 {
		goto ao
	}
	cu = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, u, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cu != 0 {
		w = cu
		goto ah
	}
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft != 0 {
		goto ao
	}
	fu = m.G1
	fv = m.G14
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	m.Env.PyErr_SetString(m, fw, fu+45831)
	a = m.M
ao:
	w = 0
	goto ah
a1:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
aS:
	fD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	a5 = fD
	goto aT
aP:
	fI = m.G1
	fJ = m.Env.Py_EnterRecursiveCall(m, fI+12646)
	a = m.M
	if fJ != 0 {
		goto ap
	}
	c7 = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, h, c5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c7 != 0 {
		z = c7
		goto ac
	}
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK != 0 {
		goto ap
	}
	fL = m.G1
	fM = m.G14
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	m.Env.PyErr_SetString(m, fN, fL+45831)
	a = m.M
ap:
	z = 0
	goto ac
aQ:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < df {
		goto O
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dg
	if dg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto e
aO:
	di = dh + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = di
	at = l1
	a7 = l2
	a8 = di
	goto ab
aK:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dC + 1
bs:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ac != 0 {
		goto bt
	}
	bd = 0
aq:
	r = bd
	s = bc
	d5 = q
	goto V
bt:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dD {
		bd = ac
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD + 1
	bd = ac
	goto aq
aH:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto ar
	}
	f2 = m.G15
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dH, f3)
	a = m.M
	if f4 != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bg = T
	goto v
ar:
	bf = Fn1320(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf
	if bf != 0 {
		A = bf
		goto W
	}
	bg = T
	goto v
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
aE:
	ay = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dI + 1
bv:
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dJ + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	dK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dK {
		goto as
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dL
	if dL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	dM = b
	ae = az
	V = ay
	dN = 1
	goto aF
aA:
	gb = m.Env.PyObject_SetAttr(m, bi, d6, d7)
	a = m.M
	d9 = gb
	goto aB
aC:
	if B == 0 {
		goto P
	}
	en = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < en {
		goto P
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eo
	if eo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if s == 0 {
		goto Q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if r == 0 {
		goto R
	}
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aG == 0 {
		goto at
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if gc == X {
		goto at
	}
	gd = m.Env.PyException_SetTraceback(m, aG, X)
	a = m.M
at:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = aG
	if aH == 0 {
		goto S
	}
	et = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < et {
		goto S
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eu
	if eu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
S:
	if aF == 0 {
		goto T
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ev {
		goto T
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ew
	if ew != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
T:
	aI = 72
	if X == 0 {
		d = g
		e = aI
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		d = g
		e = aI
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		d = g
		e = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = g
	e = aI
	goto a
}
func Fn2064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, fD, b, b4, ak, fE, bh, N, fF, b5, bi, b6, bj, b7, fG, O int32
	var d, e, b8, fH, b9, fI, A, fJ, fK, f, al, ca, cb, cc, fL, fM int32
	var cd, fN, fO, ce, fP, fQ, bk, cf, cg, ch, ci, bl, cj, ck, cl, cm int32
	var cn, aI, p, bm, co, fR, c, fS, P, fT, l, fU, fV, fW, am, bn int32
	var bo, cp, cq, bp, bq, cr, br, fX, bs, cs, fY, ct, bt, cu, bu, bv int32
	var cv, cw, bw, cx, fZ, g, aJ, f0, f1, cy, cz, cA, aK, f2, bx, Q int32
	var f3, cB, by, cC, bz, cD, f4, ab, q, r, cE, f5, f6, R, cF, f7 int32
	var f8, h, cG, cH, cI, cJ, cK, cL, cM, cN, aL, f9, bA, S, ga, cO int32
	var bB, cP, bC, cQ, gb, ac, s, t, cR, gc, gd, B, ge, gf, u, an int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, aM int32
	var c7, c8, c9, aN, da, db, dc, aO, dd, de, df, aP, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, C, dp, gg, aQ, T, D, gh, dq, gi, gj, gk int32
	var gl, gm, bD, dr, bE, ds, gn, dt, bF, du, gp, gq, bG, aR, gr, bH int32
	var gs, ao, dv, dw, gt, gu, gv, dx, v, gw, dy, gx, dz, gy, gz, n int32
	var bI, dA, dB, dC, gA, bJ, gB, ap, dD, dE, gC, gD, gE, dF, ad, gF int32
	var gG, aq, ar, dG, dH, bK, dI, dJ, aS, E, U, aT, dK, aU, dL, dM int32
	var dN, dO, dP, dQ, bL, dR, dS, dT, gH, bM, gI, as, dU, dV, gJ, gK int32
	var gL, dW, ae, bN, gM, gN, at, dX, dY, aV, au, gO, dZ, d0, av, aw int32
	var w, x, y, d1, aW, d2, d3, d4, d5, d6, d7, bO, bP, bQ, bR, d8 int32
	var aX, aY, aZ, a0, a1, d9, ea, F, V, W, X, eb, a2, ec, ed, ee int32
	var a3, ef, eg, eh, ei, ej, ek, el, em, gP, af, Y, G, gQ, en, gR int32
	var gS, gT, gU, gV, bS, eo, bT, ep, gW, eq, bU, er, gX, gY, bV, a4 int32
	var gZ, bW, g0, ax, es, et, g1, g2, g3, eu, z, g4, ev, g5, ew, g6 int32
	var g7, o, bX, ex, ey, ez, g8, bY, g9, ay, eA, eB, ha, hb, hc, eC int32
	var ag, hd, he, az, aA, eD, eE, bZ, eF, eG, Z, a5, H, a6, eH, a7 int32
	var eI, eJ, eK, eL, eM, eN, b0, eO, eP, eQ, hf, b1, hg, aB, eR, eS int32
	var hh, hi, hj, eT, ah, b2, hk, hl, aC, eU, eV, a8, aD, hm, eW, eX int32
	var aE, aF, i, j, k, eY, a9, eZ, e0, e1, e2, e3, e4, I, J, aG int32
	var aH, e5, ba, e6, e7, e8, e9, fa, fb, bb, fc, fd, bc, fe, ff, bd int32
	var fg, fh, be, fi, fj, bf, fk, fl, bg, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, K, L, fw, fx, fy, ai, b3, aj, fz, fA, fB, fC int32
	aa = 0
	fD = m.G0
	b = fD - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	b4 = b + 4
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bh = fE
aN:
	N = *(*int32)(unsafe.Add(a, uint32(bh)))
	if N == 0 {
		goto aO
	}
	fF = m.G5
	if N != fF {
		goto aP
	}
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if b5 != 0 {
		bh = b5
		goto aN
	}
	bi = 0
	O = bi
	d = bi
	e = bi
aQ:
	b8 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	b9 = 0
	fI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[34])))
	A = Fn1798(m, fI, b, 1)
	a = m.M
	if A == b9 {
		goto g
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[33])))
	f = Fn1799(m, A, fK)
	a = m.M
	if f == 0 {
		goto aR
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	if al == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ca {
		goto ag
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cb
	if cb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[35])))
	if fM == cc {
		goto ah
	}
	cd = 133
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[36])))
	ce = Fn2065(m, f, fO)
	a = m.M
	if 0 <= ce {
		goto aS
	}
	aI = cd
	p = f
ai:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	co = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	if co == bm {
		c = b9
		goto aT
	}
	fR = *(*int32)(unsafe.Add(a, uint32(co)+4))
	c = fR
aT:
	fS = m.G3
	P = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = m.G51
	if c == P {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(fT)))
	if c == l {
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+84))
	if -1 < fV {
		goto aj
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fW&64 == 0 {
		goto aj
	}
	if P == 0 {
		goto aU
	}
	am = 1
	if c == P {
		g = am
		goto a
	}
	if c == l {
		g = am
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bn != 0 {
		goto aV
	}
	bo = c
aW:
	if bo == 0 {
		goto aX
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if cp != P {
		bo = cp
		goto aW
	}
	g = am
a:
	aJ = g
n:
	cy = aJ
aY:
	if cy != 0 {
		goto h
	}
	cz = 0
	I = cz
	J = cz
	aG = aI
	aH = p
i:
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = O
	if ba == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e6 {
		goto o
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e7
	if e7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e8 {
		goto p
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e9
	if e9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fa {
		goto q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fb
	if fb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bb == 0 {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fc {
		goto r
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fd
	if fd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bc == 0 {
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fe {
		goto s
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ff
	if ff != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bd == 0 {
		goto t
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fg {
		goto t
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fh
	if fh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
t:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if be == 0 {
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fi {
		goto u
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fj
	if fj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bf == 0 {
		goto v
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fk {
		goto v
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fl
	if fl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
v:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg == 0 {
		goto w
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fm {
		goto w
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fn
	if fn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	if I == 0 {
		goto x
	}
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto x
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if J == 0 {
		goto y
	}
	fq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fq {
		goto y
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fr
	if fr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	fs = m.G1
	Fn1806(m, fs+64277, aG, fs+2056)
	a = m.M
	ft = 0
	ai = ft
	b3 = ft
	aj = aH
ak:
	if aj == 0 {
		goto z
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fz {
		goto z
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fA
	if fA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	if ai == 0 {
		goto A
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fB {
		goto A
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fC
	if fC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	m.G0 = b + 32
	return b3
aP:
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b6 + 1
aZ:
	bj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b7 + 1
a0:
	fG = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	d = bj
	e = fG
	goto aQ
d:
	fw = m.G5
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if fx <= 1073741823 {
		goto a1
	}
	ai = K
	b3 = fw
	aj = L
	goto ak
al:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = fu
	L = fv
	goto d
g:
	aI = 130
	p = 0
	goto ai
aR:
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto g
ah:
	if d == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if O == 0 {
		goto C
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		goto C
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	if ci != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
C:
	bl = 0
	if e == bl {
		K = bl
		L = f
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		K = bl
		L = f
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	cl = 0
	if ck != 0 {
		K = cl
		L = f
		goto d
	}
	fu = cl
	fv = f
	goto al
aS:
	if ce != 0 {
		goto ah
	}
	fP = m.G51
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	bk = 0
	Fn1840(m, fQ, bk, bk, bk)
	a = m.M
	aI = cd
	p = f
	goto ai
h:
	cA = m.G1
	Fn1806(m, cA+64277, aI, cA+2056)
	a = m.M
	Fn2066(m, ak, b+28, b+24, b+20)
	a = m.M
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bx = f2
a2:
	Q = *(*int32)(unsafe.Add(a, uint32(bx)))
	if Q == 0 {
		goto a3
	}
	f3 = m.G5
	if Q != f3 {
		goto a4
	}
a3:
	cB = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if cB != 0 {
		bx = cB
		goto a2
	}
	by = 0
	ab = by
	q = by
	r = by
a5:
	cE = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[37])))
	R = Fn1798(m, f6, b, 1)
	a = m.M
	if R != 0 {
		goto a6
	}
	cF = 0
	bO = 137
	bP = p
	bQ = cF
	bR = cF
a7:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d8 == 0 {
		F = bO
		V = bP
		W = bQ
		X = bR
		goto D
	}
	aX = d8
	aY = bO
	aZ = bP
	a0 = bQ
	a1 = bR
a8:
	d9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d9 {
		F = aY
		V = aZ
		W = a0
		X = a1
		goto D
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ea
	if ea != 0 {
		F = aY
		V = aZ
		W = a0
		X = a1
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	F = aY
	V = aZ
	W = a0
	X = a1
D:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eb
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a2 == eb {
		goto E
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ec {
		goto E
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ed
	if ed != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
E:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ee
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a3 == ee {
		goto F
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ef {
		goto F
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eg
	if eg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
F:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh
	if W == eh {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	if X == 0 {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ek {
		goto H
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	em = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	gP = m.G3
	af = 0
	if em != 0 {
		goto a9
	}
	i = af
	j = 0
	k = F
b:
	eY = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ab
	if a9 == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
I:
	if q == 0 {
		goto J
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		goto J
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if r == 0 {
		I = i
		J = j
		aG = k
		aH = V
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e3 {
		I = i
		J = j
		aG = k
		aH = V
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e4
	if e4 != 0 {
		I = i
		J = j
		aG = k
		aH = V
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = i
	J = j
	aG = k
	aH = V
	goto i
aj:
	f0 = m.Env.PyErr_GivenExceptionMatches(m, c, P)
	a = m.M
	if f0 != 0 {
		goto h
	}
	f1 = m.Env.PyErr_GivenExceptionMatches(m, c, l)
	a = m.M
	cy = f1
	goto aY
aU:
	ct = 1
	if c == l {
		g = ct
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bt == 0 {
		goto ba
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if 1 <= cu {
		goto bb
	}
	aJ = 0
	goto n
aX:
	fX = m.G18
	if P == fX {
		g = am
		goto a
	}
	bs = c
bc:
	if bs == 0 {
		goto bd
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if cs != l {
		bs = cs
		goto bc
	}
	g = am
	goto a
aV:
	cq = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if !(1 <= cq) {
		aJ = 0
		goto n
	}
	bp = bn + 16
	bq = cq + -1
be:
	cr = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = base.B2i32(cr == P) | base.B2i32(cr == l)
	if br != 0 {
		g = br
		goto a
	}
	if bq != 0 {
		bp = bp + 4
		bq = bq + -1
		goto be
	}
	g = br
	goto a
bd:
	fY = m.G18
	aJ = base.B2i32(l == fY)
	goto n
ba:
	bw = c
bf:
	if bw == 0 {
		goto bg
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if cx != l {
		bw = cx
		goto bf
	}
	g = ct
	goto a
bb:
	bu = bt + 16
	bv = cu + -1
bh:
	cv = *(*int32)(unsafe.Add(a, uint32(bu)))
	cw = base.B2i32(cv == l)
	if cv == l {
		g = cw
		goto a
	}
	if bv != 0 {
		bu = bu + 4
		bv = bv + -1
		goto bh
	}
	g = cw
	goto a
bg:
	fZ = m.G18
	g = base.B2i32(l == fZ)
	goto a
a4:
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC + 1
bi:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cD + 1
bj:
	f4 = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	ab = Q
	q = bz
	r = f4
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[33])))
	h = Fn1799(m, R, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if h == 0 {
		cG = 0
		aX = R
		aY = 137
		aZ = p
		a0 = cG
		a1 = cG
		goto a8
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cH + 1
bk:
	if p == 0 {
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto K
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto am
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cM {
		goto an
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cN
	if cN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	bA = f9
bl:
	S = *(*int32)(unsafe.Add(a, uint32(bA)))
	if S == 0 {
		goto bm
	}
	ga = m.G5
	if S != ga {
		goto bn
	}
bm:
	cO = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if cO != 0 {
		bA = cO
		goto bl
	}
	bB = 0
	ac = bB
	s = bB
	t = bB
bo:
	cR = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[39])))
	B = Fn1798(m, gd, b, 1)
	a = m.M
	if B == 0 {
		goto j
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[38])))
	u = Fn1799(m, B, gf)
	a = m.M
	if u == 0 {
		goto bp
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	if an == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto ao
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cU
	if s == cU {
		goto M
	}
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if ac == 0 {
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	if t == 0 {
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cZ {
		goto O
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	if c0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if q == 0 {
		goto P
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if ab == 0 {
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	if r == 0 {
		goto R
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c5 {
		goto R
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c6
	if c6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aM == 0 {
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c7 {
		goto S
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = c8
	if c8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
S:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c9
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aN == c9 {
		goto T
	}
	da = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < da {
		goto T
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = db
	if db != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
T:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aO == dc {
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	df = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = O
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg
	if aP == dg {
		goto V
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = di
	if di != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto W
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if dk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if e == 0 {
		K = u
		L = h
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		K = u
		L = h
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm == 0 {
		fu = u
		fv = h
		goto al
	}
	K = u
	L = h
	goto d
bn:
	cP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cP {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cP + 1
bq:
	bC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cQ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cQ + 1
br:
	gb = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	ac = S
	s = bC
	t = gb
	goto bo
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	dp = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	gg = m.G3
	aQ = 143
	if dp != 0 {
		goto bs
	}
	w = aQ
	x = 0
	y = C
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ac
	if aW == 0 {
		goto X
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d2 {
		goto X
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d3
	if d3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
X:
	if s == 0 {
		goto Y
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d4 {
		goto Y
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d5
	if d5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if t == 0 {
		goto Z
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d6 {
		goto Z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d7
	if d7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	bO = w
	bP = h
	bQ = x
	bR = y
	goto a7
bp:
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto j
bs:
	T = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	D = *(*int32)(unsafe.Add(a, uint32(gg)))
	if T == D {
		goto aa
	}
	gh = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if dq&67108864 == 0 {
		goto bt
	}
	gi = Fn2067(m, T, D)
	a = m.M
	bG = gi
ap:
	if bG == 0 {
		w = aQ
		x = 0
		y = C
		goto c
	}
aa:
	aR = m.G1
	Fn1806(m, aR+64277, 143, aR+2056)
	a = m.M
	Fn2066(m, aL, b+16, b+12, b+8)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[40])))
	bH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[41])))
	gs = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bH, gs)
	a = m.M
	if ao == 0 {
		goto bu
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dv {
		v = ao
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv + 1
	v = ao
aq:
	gw = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[42])))
	gx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if dz == 0 {
		goto bv
	}
	gy = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, v, dy)
	a = m.M
	n = gy
bw:
	bI = 147
	if n == 0 {
		w = bI
		x = v
		y = C
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dA {
		goto ar
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dB
	if dB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	dC = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[40])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[43])))
	gB = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bJ, gB)
	a = m.M
	if ap == 0 {
		goto bx
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dD {
		ad = ap
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dD + 1
	ad = ap
as:
	gF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gG = m.G21
	if gF == gG {
		goto by
	}
	aS = b4
	E = 0
	U = n
	aT = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	dK = 0
	aU = Fn1802(m, U, aS, aT, dK)
	a = m.M
	if E == dK {
		goto ac
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dL {
		goto ac
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dM
	if dM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	dN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
at:
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto au
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
au:
	bL = 0
	if aU == bL {
		av = bI
		aw = bL
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
av:
	dT = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[40])))
	bM = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[43])))
	gI = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gH, bM, gI)
	a = m.M
	if as == 0 {
		goto bz
	}
	dU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dU {
		ae = as
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dU + 1
	ae = as
aw:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	gM = m.G6
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	at = Fn1802(m, gN, b+4, -2147483647, bN)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ax:
	aV = 148
	if at != 0 {
		goto bA
	}
	w = aV
	x = 0
	y = bN
	goto c
bt:
	gj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+84))
	if -1 < gk {
		goto k
	}
	if -1 < dq {
		goto k
	}
	gl = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if gl&1073741824 == 0 {
		goto k
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if gm&64 == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if bD == 0 {
		goto bB
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if 1 <= dr {
		goto bC
	}
	w = aQ
	x = 0
	y = C
	goto c
k:
	gq = m.Env.PyErr_GivenExceptionMatches(m, T, D)
	a = m.M
	bG = gq
	goto ap
bB:
	bF = T
bD:
	if bF == 0 {
		goto bE
	}
	du = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if du == D {
		goto aa
	}
	bF = du
	goto bD
bC:
	bE = bD + 16
	ds = dr
bF:
	gn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if gn == D {
		goto aa
	}
	dt = ds + -1
	if dt != 0 {
		bE = bE + 4
		ds = dt
		goto bF
	}
	w = aQ
	x = 0
	y = C
	goto c
bE:
	gp = m.G18
	bG = base.B2i32(D == gp)
	goto ap
ay:
	w = 147
	x = 0
	y = C
	goto c
bu:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bG
	}
	gt = m.G15
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, dw, gu)
	a = m.M
	if gv == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dx = Fn1813(m, bH)
	a = m.M
	if dx == 0 {
		goto ay
	}
	v = dx
	goto aq
bv:
	gz = m.Env.PyObject_GetAttr(m, v, dy)
	a = m.M
	n = gz
	goto bw
az:
	w = bI
	x = 0
	y = n
	goto c
bx:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto bH
	}
	gC = m.G15
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dE, gD)
	a = m.M
	if gE == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dF = Fn1813(m, bJ)
	a = m.M
	if dF == 0 {
		goto az
	}
	ad = dF
	goto as
by:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dG {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dG + 1
bI:
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dH + 1
bJ:
	bK = 2
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		aS = b
		E = ar
		U = aq
		aT = bK
		goto ab
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		aS = b
		E = ar
		U = aq
		aT = bK
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = b
	E = ar
	U = aq
	aT = bK
	goto ab
e:
	w = av
	x = aw
	y = 0
	goto c
aA:
	av = 148
	aw = bL
	goto e
bz:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto bK
	}
	gJ = m.G15
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, dV, gK)
	a = m.M
	if gL == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dW = Fn1813(m, bM)
	a = m.M
	if dW == 0 {
		goto aA
	}
	ae = dW
	goto aw
bA:
	au = 0
	gO = m.G5
	Fn1840(m, at, au, au, gO)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dZ {
		av = aV
		aw = au
		goto e
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d0
	if d0 != 0 {
		av = aV
		aw = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	av = aV
	aw = au
	goto e
a9:
	Y = *(*int32)(unsafe.Add(a, uint32(em)+4))
	G = *(*int32)(unsafe.Add(a, uint32(gP)))
	if Y == G {
		goto ad
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	en = *(*int32)(unsafe.Add(a, uint32(gQ)+84))
	if en&67108864 == 0 {
		goto bL
	}
	gR = Fn2067(m, Y, G)
	a = m.M
	bV = gR
aB:
	if bV == 0 {
		i = af
		j = 0
		k = F
		goto b
	}
ad:
	a4 = m.G1
	Fn1806(m, a4+64277, F, a4+2056)
	a = m.M
	Fn2066(m, aK, b+8, b+12, b+16)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[40])))
	bW = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[41])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bW, g0)
	a = m.M
	if ax == 0 {
		goto bM
	}
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		z = ax
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = es + 1
	z = ax
aC:
	g4 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[42])))
	g5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if ew == 0 {
		goto bN
	}
	g6 = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, z, ev)
	a = m.M
	o = g6
bO:
	bX = 150
	if o == 0 {
		i = af
		j = z
		k = bX
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	ez = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[40])))
	bY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[44])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bY, g9)
	a = m.M
	if ay == 0 {
		goto bP
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eA {
		ag = ay
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eA + 1
	ag = ay
aE:
	hd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	he = m.G21
	if hd == he {
		goto bQ
	}
	Z = o
	a5 = b4
	H = 0
	a6 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	eH = 0
	a7 = Fn1802(m, Z, a5, a6, eH)
	a = m.M
	if H == eH {
		goto af
	}
	eI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eI {
		goto af
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eJ
	if eJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	eK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eK {
		goto aF
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eL
	if eL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aF:
	eM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	b0 = 0
	if a7 == b0 {
		aE = b0
		aF = bX
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aH:
	eQ = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[40])))
	b1 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[44])))
	hg = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hf, b1, hg)
	a = m.M
	if aB == 0 {
		goto bR
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eR {
		ah = aB
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR + 1
	ah = aB
aI:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	hk = m.G6
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	aC = Fn1802(m, hl, b+4, -2147483647, b2)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eU {
		goto aJ
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eV
	if eV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aJ:
	a8 = 151
	if aC != 0 {
		goto bS
	}
	i = b2
	j = 0
	k = a8
	goto b
bL:
	gS = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+84))
	if -1 < gT {
		goto l
	}
	if -1 < en {
		goto l
	}
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if gU&1073741824 == 0 {
		goto l
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if gV&64 == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if bS == 0 {
		goto bT
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if 1 <= eo {
		goto bU
	}
	i = af
	j = 0
	k = F
	goto b
l:
	gY = m.Env.PyErr_GivenExceptionMatches(m, Y, G)
	a = m.M
	bV = gY
	goto aB
bT:
	bU = Y
bV:
	if bU == 0 {
		goto bW
	}
	er = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if er == G {
		goto ad
	}
	bU = er
	goto bV
bU:
	bT = bS + 16
	ep = eo
bX:
	gW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if gW == G {
		goto ad
	}
	eq = ep + -1
	if eq != 0 {
		bT = bT + 4
		ep = eq
		goto bX
	}
	i = af
	j = 0
	k = F
	goto b
bW:
	gX = m.G18
	bV = base.B2i32(G == gX)
	goto aB
aK:
	i = af
	j = 0
	k = 150
	goto b
bM:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto bY
	}
	g1 = m.G15
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, et, g2)
	a = m.M
	if g3 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	eu = Fn1813(m, bW)
	a = m.M
	if eu == 0 {
		goto aK
	}
	z = eu
	goto aC
bN:
	g7 = m.Env.PyObject_GetAttr(m, z, ev)
	a = m.M
	o = g7
	goto bO
aL:
	i = o
	j = 0
	k = bX
	goto b
bP:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bZ
	}
	ha = m.G15
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, eB, hb)
	a = m.M
	if hc == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	eC = Fn1813(m, bY)
	a = m.M
	if eC == 0 {
		goto aL
	}
	ag = eC
	goto aE
bQ:
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eD + 1
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eE {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eE + 1
b1:
	bZ = 2
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eF {
		Z = az
		a5 = b
		H = aA
		a6 = bZ
		goto ae
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eG
	if eG != 0 {
		Z = az
		a5 = b
		H = aA
		a6 = bZ
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Z = az
	a5 = b
	H = aA
	a6 = bZ
	goto ae
f:
	i = 0
	j = aE
	k = aF
	goto b
aM:
	aE = b0
	aF = 151
	goto f
bR:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto b2
	}
	hh = m.G15
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_GivenExceptionMatches(m, eS, hi)
	a = m.M
	if hj == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	eT = Fn1813(m, b1)
	a = m.M
	if eT == 0 {
		goto aM
	}
	ah = eT
	goto aI
bS:
	aD = 0
	hm = m.G5
	Fn1840(m, aC, aD, aD, hm)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eW {
		aE = aD
		aF = a8
		goto f
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eX
	if eX != 0 {
		aE = aD
		aF = a8
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	aE = aD
	aF = a8
	goto f
a1:
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = fx + 1
	ai = K
	b3 = fy
	aj = L
	goto ak
}
func Fn3759(m *base.Module, l0 int32) int32 {
	a := m.M
	var eL, b, eM, bv, eN, eO, eP, bw, bx, aA, aY, by, bz, bA, bB, bC int32
	var bD, aZ, eQ, eR, eS, eT, a0, bE, a1, bF, eU, bG, a2, eV, bH, eW int32
	var bI, bJ, bK, bL, bM, bN, bO, a3, j, ae, bP, bQ, a4, eX, eY, U int32
	var aB, D, eZ, e0, bR, bS, e1, bT, bU, a5, af, e2, e3, a6, aC, a7 int32
	var a8, aD, aE, a9, aF, ba, bb, e4, e5, bV, bW, aG, e6, aH, bX, bY int32
	var e7, bZ, b0, e8, bc, b1, e9, b2, fa, b3, b4, b5, bd, fb, fc, fd int32
	var b6, fe, b7, ag, b8, b9, ca, cb, ff, fg, cc, fh, fi, be, fj, cd int32
	var ce, cf, cg, ch, fk, fl, fm, bf, fn, fo, fp, fq, bg, fr, fs, ci int32
	var ft, fu, v, bh, fv, fw, fx, fy, cj, fz, fA, E, ck, fB, cl, V int32
	var cm, fC, fD, fE, cn, co, cp, cq, cr, fF, F, fG, G, cs, fH, ct int32
	var W, cu, fI, fJ, fK, cv, cw, cx, cy, cz, fL, fM, H, cA, fN, fO int32
	var X, cB, cC, fP, fQ, fR, cD, cE, cF, cG, cH, fS, fT, I, cI, fU int32
	var cJ, Y, cK, fV, fW, fX, cL, cM, cN, cO, cP, fY, fZ, J, cQ, f0 int32
	var cR, Z, cS, f1, f2, f3, cT, cU, cV, cW, cX, f4, f5, K, cY, f6 int32
	var cZ, aa, c0, f7, f8, f9, c1, c2, c3, c4, c5, ga, gb, L, c6, gc int32
	var c7, ab, c8, gd, ge, gf, c9, da, db, dc, gg, gh, ac, dd, de, g int32
	var bi, df, dg, dh, f, di, dj, dk, h, bj, aI, bk, dl, gi, gj, e int32
	var dm, gk, gl, dn, do, i, dp, dq, gm, gn, gp, gq, dr, gr, gs, gt int32
	var gu, bl, gv, gw, gx, gy, k, ds, dt, gz, gA, gB, du, dv, gC, gD int32
	var gE, dw, dx, gF, gG, gH, dy, dz, gI, gJ, gK, bm, ah, gL, gM, gN int32
	var gO, o, gP, dA, dB, dC, dD, dE, dF, gQ, gR, gS, dG, gT, gU, dH int32
	var dI, dJ, dK, C, dL, dM, dN, gV, gW, gX, bn, ai, gY, gZ, g0, g1 int32
	var w, g2, aj, g3, g4, g5, dO, g6, g7, dP, dQ, dR, dS, dT, dU, l int32
	var dV, dW, dX, g8, g9, ha, bo, dY, hb, hc, hd, ak, he, hf, hg, hh int32
	var x, hi, al, hj, hk, hl, dZ, hm, hn, d0, d1, d2, d3, ho, hp, N int32
	var d4, hq, d5, d6, hr, hs, ht, d7, d8, d9, ea, eb, ec, ed, ee, ad int32
	var ef, eg, hu, hv, hw, eh, ei, ej, aJ, aK, ek, am, an, ao, O, P int32
	var el, y, z, A, B, em, ap, aq, ar, as, at, au, p, q, n, r int32
	var s, t, u, en, eo, aL, aM, aN, aO, aP, aQ, ep, eq, av, aw, ax int32
	var ay, az, aR, aS, aT, aU, aV, er, es, Q, R, S, T, et, eu, ev int32
	var ew, aW, ex, ey, ez, bp, bq, eA, eB, hx, hy, hz, br, bs, eC, eD int32
	var eE, eF, c, d, hA, eG, hB, hC, bt, eH, aX, hD, eI, eJ, hE, hF int32
	var hG, hH, hI, hJ, eK, bu int32
	_, _, _, _, _ = eU, gP, g2, hi, hq
	eL = m.G0
	b = eL - 256
	m.G0 = b
	eM = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[45])))
	if bv == 0 {
		goto ac
	}
	if bv != l0 {
		goto ad
	}
	bu = 0
s:
	m.G0 = b + 256
	return bu
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bw + 1
ae:
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[45]))) = l0
	aA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[46]))) = aA
	aY = 0
	if aA != 0 {
		goto af
	}
	c = aY
	d = 1
a:
	hA = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[45])))
	if eG == 0 {
		goto ag
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[46])))
	if c^1|base.B2i32(hC == 0) != 0 {
		aX = eG
		goto ah
	}
	bt = m.G1
	Fn3773(m, bt+45269, d, bt+2865)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[45])))
	if eH == 0 {
		goto e
	}
	aX = eH
ah:
	hD = m.G1
	*(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[45]))) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eI {
		goto e
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eJ
	if eJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
e:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[45])))
	if hJ != 0 {
		goto ai
	}
	eK = -1
aj:
	bu = eK
	goto s
ad:
	eN = m.G1
	eO = m.G6
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	m.Env.PyErr_SetString(m, eP, eN+92158)
	a = m.M
	bu = -1
	goto s
af:
	by = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < by {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = by + 1
ak:
	bz = m.G1
	bA = m.Env.PyImport_AddModuleRef(m, bz+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[47]))) = bA
	if bA == 0 {
		c = aY
		d = 1
		goto a
	}
	bB = m.G1
	bC = m.Env.PyImport_AddModuleRef(m, bB+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[48]))) = bC
	if bC == 0 {
		c = aY
		d = 1
		goto a
	}
	bD = 0
	aZ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[45])))
	eR = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[47])))
	eS = m.Env.PyObject_SetAttrString(m, eQ, aZ+76223, eR)
	a = m.M
	if !(bD <= eS) {
		c = bD
		d = 1
		goto a
	}
	eT = m.G7
	a0 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if a0&-65536 == 51314688 {
		goto al
	}
	bE = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(a0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(a0)>>(uint(bE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1 + 45274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1 + 49329
	bF = b + 48
	eU = m.Env.PyOS_snprintf(m, bF, int32(200), a1+66380, b+bE)
	a = m.M
	bG = 1
	a2 = 0
	eV = m.Env.PyErr_WarnEx(m, a2, bF, bG)
	a = m.M
	if eV < a2 {
		c = a2
		d = bG
		goto a
	}
al:
	bH = 0
	eW = m.G1
	bI = m.Env.PyTuple_New(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[49]))) = bI
	if bI == 0 {
		c = bH
		d = 1
		goto a
	}
	bJ = 0
	bK = m.G1
	bL = m.Env.PyBytes_FromStringAndSize(m, bK+95378, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[50]))) = bL
	if bL == 0 {
		c = bJ
		d = 1
		goto a
	}
	bM = 0
	bN = m.G1
	bO = m.Env.PyUnicode_FromStringAndSize(m, bN+95378, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[51]))) = bO
	if bO == 0 {
		c = bM
		d = 1
		goto a
	}
	a3 = 0
	j = m.Env.PyBytes_FromStringAndSize(m, a3, int32(2544))
	a = m.M
	if j == a3 {
		c = a3
		d = 1
		goto a
	}
	ae = j + 16
	bP = 0
	bQ = bP
	a4 = bP
am:
	eX = m.G1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX+207920+a4))))
	U = bQ
	aB = eY | 65280
	D = a4 + 1
an:
	if aB&1 == 0 {
		goto ao
	}
	eZ = m.G1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+207920+D))))
	*(*uint8)(unsafe.Add(a, uint32(ae+U))) = uint8(e0)
	bR = 1
	aD = U + bR
	aE = D + bR
ap:
	if 2544 <= uint32(aD) {
		goto aq
	}
	if aB&512 == 0 {
		bQ = aD
		a4 = aE
		goto am
	}
	U = aD
	aB = int32(uint32(aB) >> 1)
	D = aE
	goto an
aq:
	if aE != 1489 {
		goto ar
	}
	a9 = 0
	aF = a9
	ba = a9
	bb = a9
as:
	e4 = m.G1
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(e4+207600+aF))))
	bV = e5 & 1023
	bW = 0
	aG = m.Env.PyUnicode_DecodeUTF8(m, ae+ba, bV, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	if aG == bW {
		aH = aG
		goto t
	}
	if uint32(bb) < 15 {
		aH = aG
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aH = e6
t:
	if aH != 0 {
		goto at
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	c = 0
	d = 1
	goto a
ao:
	bS = D + 2
	e1 = m.G1
	bT = e1 + 207920 + D
	bU = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	a5 = bU & 255
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bT+1))))
	if bU <= -1 {
		goto au
	}
	a6 = bS
	aC = af
	a7 = a5
u:
	a8 = aC + 3
	if a8 == 0 {
		goto av
	}
	base.MemoryCopy(m, ae+U, ae+(U-(a7+aC))+-3, a8)
av:
	aD = a8 + U
	aE = a6
	goto ap
au:
	if !(base.I32_extend8_s(af) < 0) {
		a6 = bS
		aC = af & 31
		a7 = af<<2&384 + a5
		goto u
	}
	e2 = m.G1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+207920+D+2))))
	a6 = D + 3
	aC = e3
	a7 = af<<7&16256 + a5
	goto u
v:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = eE
	d = eF
	goto a
ar:
	hx = m.G1
	hy = m.G6
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetString(m, hz, hx+64509)
	a = m.M
	br = 0
	bs = 1
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		c = br
		d = bs
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		c = br
		d = bs
		goto a
	}
	eE = br
	eF = bs
	goto v
aw:
	e8 = m.G1
	bc = ae + bZ
	b1 = m.Env.PyBytes_FromStringAndSize(m, bc, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[52]))) = b1
	if b1 == 0 {
		goto m
	}
	e9 = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, bc+72, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[53]))) = b2
	if b2 == 0 {
		goto m
	}
	fa = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, bc+102, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[54]))) = b3
	if b3 == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto w
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bd = 112
ax:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb+844564+bd)))
	fd = m.Env.PyObject_Hash(m, fc)
	a = m.M
	if fd == -1 {
		goto l
	}
	b6 = bd + 4
	if b6 != 432 {
		bd = b6
		goto ax
	}
	fe = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	b7 = 1
	ag = m.Env.PyTuple_Pack(m, b7, b)
	a = m.M
	if ag == 0 {
		goto ay
	}
	b8 = m.G1
	b9 = Fn3760(m, 0, b8+690432, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[55]))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		cc = b9
		goto az
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aA:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[55])))
	cc = fg
az:
	if cc != 0 {
		goto x
	}
ay:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto x
	}
	c = 1
	d = b7
	goto a
at:
	e7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e7+844564+aF+112))) = aH
	bZ = ba + bV
	b0 = bb + 1
	if b0 != 77 {
		aF = aF + 4
		ba = bZ
		bb = b0
		goto as
	}
	goto aw
m:
	bp = 0
	bq = 1
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		c = bp
		d = bq
		goto a
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB == 0 {
		eE = bp
		eF = bq
		goto v
	}
	c = bp
	d = bq
	goto a
x:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi != 0 {
		goto b
	}
	be = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[55])))
	cd = 0
	ce = Fn3760(m, fj, be+690520, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[56]))) = ce
	if ce == cd {
		goto aB
	}
	cf = m.G1
	cg = 0
	ch = Fn3760(m, cg, cf+690540, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[57]))) = ch
	if ch != 0 {
		goto aC
	}
aB:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk != 0 {
		goto b
	}
aC:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[58])))
	if fm == 0 {
		goto aD
	}
	bf = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[45])))
	fo = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[59])))
	fp = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[60])))
	fq = m.Env.PyObject_SetAttr(m, fn, fo, fp)
	a = m.M
	if fq < 0 {
		goto b
	}
aD:
	bg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bg == 0 {
		goto b
	}
	fr = m.G1
	fs = m.Env.PyDict_GetItemString(m, bg, fr+45274)
	a = m.M
	if fs != 0 {
		goto aE
	}
	ci = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[45])))
	fu = m.Env.PyDict_SetItemString(m, bg, ci+45274, ft)
	a = m.M
	if fu < 0 {
		goto b
	}
aE:
	v = m.G1
	bh = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61]))) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62]))) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63]))) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64]))) = v + 844980
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65]))) = v + 844924
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66]))) = v + 844904
	fv = Fn3761(m)
	a = m.M
	if fv < 0 {
		goto b
	}
	fw = Fn3762(m)
	a = m.M
	if fw < 0 {
		goto b
	}
	fx = Fn3763(m)
	a = m.M
	if fx < 0 {
		goto b
	}
	fy = Fn3764(m)
	a = m.M
	if fy < 0 {
		goto b
	}
	cj = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[68])))
	E = Fn3765(m, fA, b+48)
	a = m.M
	if E == 0 {
		goto b
	}
	ck = 1
	fB = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[67])))
	V = Fn3766(m, E, cl)
	a = m.M
	if V == 0 {
		O = ck
		P = E
		goto f
	}
	cm = 0
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[46])))
	fE = m.Env.PyDict_SetItem(m, fD, cl, V)
	a = m.M
	if fE < cm {
		y = ck
		z = E
		A = cm
		B = V
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	cr = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fF
	F = 1
	fG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[70])))
	G = Fn3765(m, fG, b+48)
	a = m.M
	if G != 0 {
		goto aF
	}
	c = F
	d = 3
	goto a
b:
	ez = 1
	c = ez
	d = ez
	goto a
i:
	if S == 0 {
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < et {
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eu
	if eu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	if Q == 0 {
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ev {
		goto o
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ew
	if ew != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	aW = 1
	if T == 0 {
		c = aW
		d = R
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ex {
		c = aW
		d = R
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ey
	if ey != 0 {
		c = aW
		d = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = aW
	d = R
	goto a
A:
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		Q = aR
		R = aS
		S = aU
		T = aV
		goto i
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		Q = aR
		R = aS
		S = aU
		T = aV
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	Q = aR
	R = aS
	S = aU
	T = aV
	goto i
j:
	if ax == 0 {
		Q = av
		R = aw
		S = ay
		T = az
		goto i
	}
	aR = av
	aS = aw
	aT = ax
	aU = ay
	aV = az
	goto A
B:
	ep = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ep {
		av = aL
		aw = aM
		ax = aN
		ay = aP
		az = aQ
		goto j
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eq
	if eq != 0 {
		av = aL
		aw = aM
		ax = aN
		ay = aP
		az = aQ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	av = aL
	aw = aM
	ax = aN
	ay = aP
	az = aQ
	goto j
d:
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto C
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if s == 0 {
		av = p
		aw = q
		ax = r
		ay = t
		az = u
		goto j
	}
	aL = p
	aM = q
	aN = r
	aO = s
	aP = t
	aQ = u
	goto B
g:
	p = ap
	q = aq
	n = ar
	r = as
	s = at
	t = au
	u = 0
	goto d
c:
	em = 0
	ap = em
	aq = y
	ar = z
	as = A
	at = B
	au = em
	goto g
f:
	el = 0
	y = O
	z = P
	A = el
	B = el
	goto c
aF:
	cs = 3
	fH = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[69])))
	W = Fn3766(m, G, ct)
	a = m.M
	if W == 0 {
		O = cs
		P = G
		goto f
	}
	cu = 0
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[46])))
	fK = m.Env.PyDict_SetItem(m, fJ, ct, W)
	a = m.M
	if fK < cu {
		y = cs
		z = G
		A = cu
		B = W
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	cx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	cz = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[72])))
	H = Fn3765(m, fM, b+48)
	a = m.M
	if H == 0 {
		c = F
		d = 4
		goto a
	}
	cA = 4
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[71])))
	X = Fn3766(m, H, fO)
	a = m.M
	if X == 0 {
		O = cA
		P = H
		goto f
	}
	cB = 0
	cC = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[46])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[73])))
	fR = m.Env.PyDict_SetItem(m, fP, fQ, X)
	a = m.M
	if fR < cB {
		y = cA
		z = H
		A = cB
		B = X
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto G
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	cH = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[75])))
	I = Fn3765(m, fT, b+48)
	a = m.M
	if I == 0 {
		c = F
		d = 5
		goto a
	}
	cI = 5
	fU = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[74])))
	Y = Fn3766(m, I, cJ)
	a = m.M
	if Y == 0 {
		O = cI
		P = I
		goto f
	}
	cK = 0
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[46])))
	fX = m.Env.PyDict_SetItem(m, fW, cJ, Y)
	a = m.M
	if fX < cK {
		y = cI
		z = I
		A = cK
		B = Y
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cL {
		goto H
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cM
	if cM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cO
	if cO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	cP = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[77])))
	J = Fn3765(m, fZ, b+48)
	a = m.M
	if J == 0 {
		c = F
		d = 6
		goto a
	}
	cQ = 6
	f0 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[76])))
	Z = Fn3766(m, J, cR)
	a = m.M
	if Z == 0 {
		O = cQ
		P = J
		goto f
	}
	cS = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[46])))
	f3 = m.Env.PyDict_SetItem(m, f2, cR, Z)
	a = m.M
	if f3 < cS {
		y = cQ
		z = J
		A = cS
		B = Z
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cT {
		goto J
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU
	if cU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cV {
		goto K
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cW
	if cW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	cX = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[79])))
	K = Fn3765(m, f5, b+48)
	a = m.M
	if K == 0 {
		c = F
		d = 7
		goto a
	}
	cY = 7
	f6 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[78])))
	aa = Fn3766(m, K, cZ)
	a = m.M
	if aa == 0 {
		O = cY
		P = K
		goto f
	}
	c0 = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[46])))
	f9 = m.Env.PyDict_SetItem(m, f8, cZ, aa)
	a = m.M
	if f9 < c0 {
		y = cY
		z = K
		A = c0
		B = aa
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	c5 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[81])))
	L = Fn3765(m, gb, b+48)
	a = m.M
	if L == 0 {
		c = F
		d = 8
		goto a
	}
	c6 = 8
	gc = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[80])))
	ab = Fn3766(m, L, c7)
	a = m.M
	if ab == 0 {
		O = c6
		P = L
		goto f
	}
	c8 = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[46])))
	gf = m.Env.PyDict_SetItem(m, ge, c7, ab)
	a = m.M
	if gf < c8 {
		y = c6
		z = L
		A = c8
		B = ab
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c9 {
		goto N
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = da
	if da != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[74])))
	ac = Fn3767(m, gh)
	a = m.M
	if ac == 0 {
		c = F
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	dd = 11
	de = 0
	g = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if g == 0 {
		bi = 0
		ap = bi
		aq = dd
		ar = ac
		as = bi
		at = bi
		au = de
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dh + 1
aG:
	f = Fn3768(m, g)
	a = m.M
	if f == 0 {
		di = 0
		ap = di
		aq = dd
		ar = g
		as = di
		at = g
		au = de
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	h = Fn3769(m, f)
	a = m.M
	if h == 0 {
		bj = 0
		aL = bj
		aM = 11
		aN = f
		aO = g
		aP = bj
		aQ = bj
		goto B
	}
	aI = 11
	bk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[71])))
	gi = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[82])))
	gj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[83])))
	e = Fn3770(m, h, f, dl, dl, gi, gj)
	a = m.M
	if e == 0 {
		y = aI
		z = h
		A = f
		B = g
		goto c
	}
	if f == g {
		goto aH
	}
	dm = 0
	gk = m.G1
	gl = m.Env.PyDict_SetItemString(m, e, gk+76538, g)
	a = m.M
	if gl < dm {
		ap = dm
		aq = aI
		ar = h
		as = f
		at = g
		au = e
		goto g
	}
aH:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto R
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto aI
	}
	dp = 0
	an = dp
	ao = dp
k:
	p = an
	q = 22
	n = h
	r = f
	s = ao
	t = e
	u = 0
	goto d
aI:
	dq = 0
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[84])))
	gp = m.G5
	gq = m.Env.PyDict_SetItem(m, i, gn, gp)
	a = m.M
	if gq < dq {
		an = dq
		ao = i
		goto k
	}
	dr = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[85])))
	gt = m.G5
	gu = m.Env.PyDict_SetItem(m, i, gs, gt)
	a = m.M
	if gu < dr {
		an = dr
		ao = i
		goto k
	}
	bl = 0
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[86])))
	gx = m.G12
	gy = m.Env.PyDict_SetItem(m, i, gw, gx)
	a = m.M
	if gy < bl {
		an = bl
		ao = i
		goto k
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		an = bl
		ao = i
		goto k
	}
	ds = 0
	dt = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[87])))
	gA = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[88])))
	gB = m.Env.PyDict_SetItem(m, k, gz, gA)
	a = m.M
	if gB < ds {
		am = ds
		goto h
	}
	du = 0
	dv = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[84])))
	gD = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[89])))
	gE = m.Env.PyDict_SetItem(m, k, gC, gD)
	a = m.M
	if gE < du {
		am = du
		goto h
	}
	dw = 0
	dx = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[85])))
	gG = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[90])))
	gH = m.Env.PyDict_SetItem(m, k, gF, gG)
	a = m.M
	if gH < dw {
		am = dw
		goto h
	}
	dy = 0
	dz = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[86])))
	gJ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[91])))
	gK = m.Env.PyDict_SetItem(m, k, gI, gJ)
	a = m.M
	if gK < dy {
		am = dy
		goto h
	}
	bm = 0
	ah = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[92])))
	gM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[82])))
	gN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[46])))
	gO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[93])))
	o = Fn3771(m, ah+690384, bm, gL, gM, gN, gO)
	a = m.M
	if o == bm {
		am = bm
		goto h
	}
	gP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = i
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dA + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = k
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dB + 1
aK:
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dC {
		goto S
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	if dD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	dE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dE {
		goto T
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dF
	if dF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gR = m.G9
	gS = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[94])))
	if gQ != gR {
		goto aL
	}
	gT = m.Env.PyDict_SetItem(m, e, dG, o)
	a = m.M
	dH = gT
aM:
	dI = 0
	if dI <= dH {
		goto aN
	}
	p = 0
	q = 22
	n = h
	r = f
	s = dI
	t = e
	u = o
	goto d
h:
	p = k
	q = 22
	n = h
	r = f
	s = i
	t = e
	u = am
	goto d
aL:
	gU = m.Env.PyObject_SetItem(m, e, dG, o)
	a = m.M
	dH = gU
	goto aM
aN:
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto aO
	}
	dL = 0
	dR = dL
	dS = dL
aP:
	p = dR
	q = 80
	n = h
	r = f
	s = dS
	t = e
	u = 0
	goto d
V:
	p = 0
	q = 80
	n = h
	r = f
	s = ek
	t = e
	u = C
	goto d
aQ:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto W
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aR
	}
	dV = 0
	aJ = dV
	aK = dV
p:
	p = aJ
	q = 87
	n = h
	r = f
	s = aK
	t = e
	u = 0
	goto d
aO:
	dM = 0
	dN = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[95])))
	gW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[76])))
	gX = m.Env.PyDict_SetItem(m, C, gV, gW)
	a = m.M
	if gX < dM {
		ek = dM
		goto V
	}
	bn = 0
	ai = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[96])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[82])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[46])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[97])))
	w = Fn3771(m, ai+690400, bn, gY, gZ, g0, g1)
	a = m.M
	if w == bn {
		ek = bn
		goto V
	}
	g2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = C
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aj + 1
	if aj == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g4 = m.G9
	g5 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[98])))
	if g3 != g4 {
		goto aS
	}
	g6 = m.Env.PyDict_SetItem(m, e, dO, w)
	a = m.M
	dP = g6
aT:
	dQ = 0
	if dQ <= dP {
		goto aQ
	}
	dR = w
	dS = dQ
	goto aP
aS:
	g7 = m.Env.PyObject_SetItem(m, e, dO, w)
	a = m.M
	dP = g7
	goto aT
aR:
	dW = 0
	dX = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[99])))
	g9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[78])))
	ha = m.Env.PyDict_SetItem(m, l, g8, g9)
	a = m.M
	if ha < dW {
		aJ = l
		aK = dW
		goto p
	}
	bo = 0
	dY = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[95])))
	hc = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[100])))
	hd = m.Env.PyDict_SetItem(m, l, hb, hc)
	a = m.M
	if hd < bo {
		aJ = l
		aK = bo
		goto p
	}
	ak = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[101])))
	hf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[82])))
	hg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[46])))
	hh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[102])))
	x = Fn3771(m, ak+690416, 8, he, hf, hg, hh)
	a = m.M
	if x == 0 {
		aJ = l
		aK = bo
		goto p
	}
	hi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = l
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
	if al == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	hj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hk = m.G9
	hl = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[103])))
	if hj != hk {
		goto aU
	}
	hm = m.Env.PyDict_SetItem(m, e, dZ, x)
	a = m.M
	d0 = hm
aV:
	d1 = 0
	if d1 <= d0 {
		goto aW
	}
	p = 0
	q = 87
	n = h
	r = f
	s = d1
	t = e
	u = x
	goto d
aU:
	hn = m.Env.PyObject_SetItem(m, e, dZ, x)
	a = m.M
	d0 = hn
	goto aV
aW:
	d2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d2 {
		goto X
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d3
	if d3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[71])))
	N = Fn3772(m, h, hp, f, e)
	a = m.M
	if N == 0 {
		d4 = 0
		ap = d4
		aq = aI
		ar = h
		as = f
		at = d4
		au = e
		goto g
	}
	hq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	d5 = 0
	d6 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[46])))
	hs = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[71])))
	ht = m.Env.PyDict_SetItem(m, hr, hs, N)
	a = m.M
	if !(d5 <= ht) {
		p = 0
		q = aI
		n = h
		r = f
		s = d5
		t = e
		u = N
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d7 {
		goto Y
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	if d8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d9 {
		goto Z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ea
	if ea != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eb {
		goto aa
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ec
	if ec != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ed {
		goto ab
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ee
	if ee != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		goto b
	}
	ef = 0
	eg = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[46])))
	hv = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[104])))
	hw = m.Env.PyDict_SetItem(m, hu, hv, ad)
	a = m.M
	if !(ef <= hw) {
		eh = 0
		aR = eh
		aS = 1
		aT = ad
		aU = eh
		aV = ef
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ei {
		goto e
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ej
	if ej != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
ag:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE != 0 {
		goto e
	}
	hF = m.G1
	hG = m.G3
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	m.Env.PyErr_SetString(m, hH, hF+45269)
	a = m.M
	goto e
ai:
	eK = 0
	goto aj
}
func Fn4802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eK, b, bM, eL, aB, bN, a6, bO, a7, bP, eM, eN, a8, bQ, a9, bR int32
	var aC, eO, eP, eQ, eR, eS, bS, ba, bb, bT, eT, bU, bV, bc, R, S int32
	var eU, eV, eW, eX, bW, n, bX, s, bY, d, bZ, b0, eY, bd, eZ, ag int32
	var b1, b2, e0, e1, e2, b3, o, e3, b4, e4, b5, e5, e6, i, aD, b6 int32
	var b7, e7, e8, aE, y, b8, be, b9, ca, cb, cc, cd, ce, e9, bf, fa int32
	var ah, cf, cg, fb, fc, fd, ch, t, fe, ff, bg, bh, ci, cj, ck, cl int32
	var T, ai, cm, cn, c, co, cp, cq, cr, bi, cs, fg, bj, fh, aj, ct int32
	var cu, fi, fj, fk, cv, u, fl, cw, fm, cx, fn, fo, C, cy, cz, cA int32
	var fp, bk, fq, ak, cB, cC, fr, fs, ft, cD, U, cE, cF, cG, cH, aF int32
	var fu, fv, cI, cJ, aG, fw, cK, g, cL, bl, j, v, fx, fy, cM, fz int32
	var bm, cN, bn, cO, cP, bo, bp, cQ, cR, fA, fB, fC, cS, cT, h, aH int32
	var cU, cV, cW, fD, fE, al, am, cX, cY, bq, br, cZ, c0, z, aI, D int32
	var aJ, p, c1, c2, c3, c4, c5, c6, fF, fG, fH, fI, c7, c8, c9, da int32
	var db, dc, aK, dd, fJ, fK, de, an, df, fL, fM, dg, dh, aL, fN, di int32
	var e, dj, bs, k, w, fO, fP, dk, fQ, bt, dl, bu, dm, dn, bv, bw int32
	var do, dp, fR, fS, fT, dq, dr, f, aM, ds, dt, du, dv, fU, bx, fV int32
	var ao, dw, dx, fW, fX, fY, dy, x, fZ, dz, f0, dA, f1, f2, l, aN int32
	var dB, dC, dD, f3, f4, ap, dE, by, dF, dG, dH, f5, f6, aq, ar, dI int32
	var dJ, bz, bA, dK, dL, A, aO, E, aP, q, dM, dN, dO, dP, dQ, dR int32
	var dS, f7, f8, f9, ga, dT, dU, dV, dW, dX, dY, aQ, dZ, gb, gc, d0 int32
	var d1, V, d2, d3, d4, d5, d6, d7, d8, as, at, au, av, bB, bC, bD int32
	var d9, ea, eb, ec, ed, ee, W, X, F, Y, Z, aa, ef, eg, aR, aS int32
	var aT, aU, aV, eh, ei, G, H, I, J, ej, ek, el, em, en, eo, ep int32
	var eq, er, aw, ax, bE, es, ab, ac, ad, ae, K, af, et, gd, bF, bG int32
	var bH, bI, bJ, bK, bL, eu, aW, aX, aY, aZ, a0, ev, ew, L, N, O int32
	var P, ex, ey, B, r, Q, ez, eA, a1, eB, eC, a2, eD, eE, ay, a3 int32
	var ge, gf, gg, a4, eF, eG, a5, eH, eI, eJ, az, aA int32
	var gh int64
	_, _ = eQ, gg
	eK = m.G0
	b = eK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bM = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eL
	gh = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gh
	if l3 == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto f
	}
	if aB == 0 {
		goto F
	}
	bN = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto G
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 35462
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 24961
	eO = m.G10
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aC+94797, b)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a5 == 0 {
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eH {
		goto n
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eI
	if eI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	eJ = m.G1
	Fn4721(m, eJ+35454, 53, eJ+3023)
	a = m.M
	az = 0
	aA = b
h:
	m.G0 = aA + 80
	return az
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4 == 0 {
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eF {
		goto g
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eG
	if eG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3 + 35462
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3 + 24961
	ge = m.G10
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, a3+94797, b+32)
	a = m.M
	goto f
aw:
	ay = R + 2
	goto a
ax:
	ay = R + 3
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bX + 1
ay:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bY = 0
	d = m.Env.PyList_New(m, bY)
	a = m.M
	if d != 0 {
		goto az
	}
	bZ = m.G1
	Fn4721(m, bZ+35454, 55, bZ+3023)
	a = m.M
	B = bY
	r = b
	Q = n
j:
	ez = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ez {
		goto H
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eA
	if eA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if a1 == 0 {
		goto o
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eB {
		goto o
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eC
	if eC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if a2 == 0 {
		az = B
		aA = r
		goto h
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eD {
		az = B
		aA = r
		goto h
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eE
	if eE != 0 {
		az = B
		aA = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	az = B
	aA = r
	goto h
I:
	bS = (2 - l2) & 3
	if bS == 0 {
		bc = l2
		goto aA
	}
	ba = l2
	bb = b + 72 + l2<<2
	bT = bS
aB:
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if eT == 0 {
		ay = ba
		goto a
	}
	bU = ba + 1
	bV = bT + -1
	if bV != 0 {
		ba = bU
		bb = bb + 4
		bT = bV
		goto aB
	}
	bc = bU
aA:
	if uint32(l2+1) < 3 {
		goto i
	}
	R = bc
	S = b + 72 + bc<<2
aC:
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if eU == 0 {
		ay = R
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if eV != 0 {
		goto aD
	}
	ay = R + 1
	goto a
at:
	eR = m.G1
	eS = Fn4796(m, l3, bN, b+56, b+72, l2, aB, eR+35462)
	a = m.M
	if eS < 0 {
		goto f
	}
	goto I
F:
	if l2 != 2 {
		goto av
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bQ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bQ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	goto i
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bP + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	eM = m.G1
	eN = Fn4796(m, l3, bN, b+56, b+72, l2, aB, eM+35462)
	a = m.M
	if eN < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto I
au:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bO + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	goto G
aD:
	eW = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if eW == 0 {
		goto aw
	}
	eX = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if eX == 0 {
		goto ax
	}
	bW = R + 4
	if bW != 2 {
		R = bW
		S = S + 16
		goto aC
	}
	goto i
az:
	b0 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[107])))
	bd = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[108])))
	eZ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eY, bd, eZ)
	a = m.M
	if ag == 0 {
		goto aI
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b1 {
		o = ag
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b1 + 1
	o = ag
J:
	e3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[109])))
	e4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if b5 == 0 {
		goto aJ
	}
	e5 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, o, b4)
	a = m.M
	i = e5
aK:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if i == 0 {
		goto aL
	}
	if 1073741823 < aD {
		goto K
	}
	b6 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b7 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aE = 0
	y = m.Env.PyObject_VectorcallMethod(m, e8, b+56, int32(-2147483646), aE)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto p
	}
	be = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		ca = be
		goto aN
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b9 {
		goto p
	}
	ca = b9
aN:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if y == 0 {
		es = aE
		goto L
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ce = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[107])))
	bf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[111])))
	fa = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, e9, bf, fa)
	a = m.M
	if ah == 0 {
		goto aO
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cf {
		t = ah
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cf + 1
	t = ah
N:
	fe = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ff = m.G21
	if fe == ff {
		goto aP
	}
	T = 0
	ai = t
	cm = b + 60
	cn = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	c = Fn4720(m, ai, cm, cn)
	a = m.M
	if T == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cq {
		goto O
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cr
	if cr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	bi = 0
	if c == bi {
		bE = bi
		goto r
	}
	cs = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[107])))
	bj = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[108])))
	fh = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fg, bj, fh)
	a = m.M
	if aj == 0 {
		goto aR
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ct {
		u = aj
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct + 1
	u = aj
P:
	fl = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[109])))
	fm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cx == 0 {
		goto aS
	}
	fn = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, u, cw)
	a = m.M
	C = fn
aT:
	if C != 0 {
		goto aU
	}
	bC = u
	bD = 58
Q:
	d9 = 0
	ea = d9
	eb = bC
	ec = d9
	ed = bD
aV:
	ee = 0
	W = ea
	X = ee
	F = eb
	Y = ec
	Z = ed
	aa = ee
k:
	ef = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if Y == 0 {
		G = W
		H = X
		I = Z
		J = aa
		goto s
	}
	aR = W
	aS = X
	aT = Y
	aU = Z
	aV = aa
aW:
	eh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eh {
		G = aR
		H = aS
		I = aU
		J = aV
		goto s
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ei
	if ei != 0 {
		G = aR
		H = aS
		I = aU
		J = aV
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	G = aR
	H = aS
	I = aU
	J = aV
s:
	if J == 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ej {
		goto t
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ek
	if ek != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	if H == 0 {
		aw = G
		ax = I
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < el {
		aw = G
		ax = I
		goto b
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = em
	if em != 0 {
		ab = G
		ac = c
		ad = b
		ae = y
		K = d
		af = I
		goto c
	}
	en = G
	eo = H
	ep = c
	eq = y
	er = I
aX:
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	ab = en
	ac = ep
	ad = b
	ae = eq
	K = d
	af = er
c:
	et = m.G1
	Fn4721(m, et+35454, af, et+3023)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(K)))
	bF = ab
	bG = ac
	bH = 0
	bI = ad
	bJ = ae
	bK = K
	bL = gd
aY:
	if 1073741823 < bL {
		goto S
	}
	eu = bL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eu
	if eu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	if bG == 0 {
		L = bF
		N = bH
		O = bI
		P = bJ
		goto u
	}
	aW = bF
	aX = bG
	aY = bH
	aZ = bI
	a0 = bJ
aZ:
	ev = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ev {
		L = aW
		N = aY
		O = aZ
		P = a0
		goto u
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ew
	if ew != 0 {
		L = aW
		N = aY
		O = aZ
		P = a0
		goto u
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	L = aW
	N = aY
	O = aZ
	P = a0
u:
	if L == 0 {
		B = N
		r = O
		Q = P
		goto j
	}
	ex = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ex {
		B = N
		r = O
		Q = P
		goto j
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ey
	if ey != 0 {
		B = N
		r = O
		Q = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = N
	r = O
	Q = P
	goto j
L:
	ab = es
	ac = 0
	ad = b
	ae = n
	K = d
	af = 56
	goto c
v:
	es = 0
	goto L
aI:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto a0
	}
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, b2, e1)
	a = m.M
	if e2 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b3 = Fn4727(m, bd)
	a = m.M
	if b3 == 0 {
		goto v
	}
	o = b3
	goto J
aJ:
	e6 = m.Env.PyObject_GetAttr(m, o, b4)
	a = m.M
	i = e6
	goto aK
r:
	ab = bE
	ac = 0
	ad = b
	ae = y
	K = d
	af = 57
	goto c
b:
	ab = aw
	ac = c
	ad = b
	ae = y
	K = d
	af = ax
	goto c
T:
	aw = bi
	ax = 58
	goto b
U:
	bB = 0
	aR = bB
	aS = bB
	aT = C
	aU = 58
	aV = bB
	goto aW
a1:
	bC = aG
	bD = 60
	goto Q
d:
	ea = as
	eb = at
	ec = au
	ed = av
	goto aV
V:
	as = d6
	at = d7
	au = 0
	av = d8
	goto d
a2:
	bC = aL
	bD = 64
	goto Q
W:
	d5 = 0
	W = f
	X = d5
	F = e
	Y = d5
	Z = d4
	aa = c
	goto k
X:
	d4 = 65
	goto W
e:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d2 <= 1073741823 {
		goto a3
	}
	aW = V
	aX = c
	aY = d
	aZ = b
	a0 = y
	goto aZ
Y:
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	V = d0
	goto e
a4:
	fL = m.G30
	if aF == fL {
		goto a5
	}
	fM = m.G31
	if aF != fM {
		goto a6
	}
a5:
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		dh = 0
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dg + 1
	dh = 0
a7:
	e = s
	dj = 0
	bs = dh
a8:
	k = 0
	w = dj
w:
	if bs != 0 {
		goto a9
	}
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fP = m.G30
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fO != fP {
		goto ba
	}
	if dk <= w {
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(fQ+w<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dl < 1073741824 {
		dn = dl
		bv = bt
		goto Z
	}
	bw = bt
aa:
	f = bw
	aM = w + 1
bb:
	if k == 0 {
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto x
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bc:
	dv = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[107])))
	bx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[108])))
	fV = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bx, fV)
	a = m.M
	if ao == 0 {
		goto bd
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		x = ao
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dw + 1
	x = ao
ab:
	fZ = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[109])))
	f0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dA == 0 {
		goto be
	}
	f1 = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, x, dz)
	a = m.M
	l = f1
bf:
	aN = 65
	if l != 0 {
		goto bg
	}
	W = f
	X = x
	F = e
	Y = 0
	Z = aN
	aa = c
	goto k
aL:
	if 1073741823 < aD {
		goto v
	}
	de = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	an = 0
	df = 56
	if de == an {
		en = an
		eo = o
		ep = an
		eq = n
		er = df
		goto aX
	}
	ab = an
	ac = an
	ad = b
	ae = n
	K = d
	af = df
	goto c
aO:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto bh
	}
	fb = m.G15
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, cg, fc)
	a = m.M
	if fd == 0 {
		bE = aE
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ch = Fn4727(m, bf)
	a = m.M
	if ch == 0 {
		bE = aE
		goto r
	}
	t = ch
	goto N
aP:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ci {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ci + 1
bi:
	cj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cj {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cj + 1
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	T = bh
	ai = bg
	cm = b + 56
	cn = 2
	goto aQ
aR:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bk
	}
	fi = m.G15
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cu, fj)
	a = m.M
	if fk == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cv = Fn4727(m, bj)
	a = m.M
	if cv == 0 {
		goto T
	}
	u = cv
	goto P
aS:
	fo = m.Env.PyObject_GetAttr(m, u, cw)
	a = m.M
	C = fo
	goto aT
aU:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	cA = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[107])))
	bk = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[112])))
	fq = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bk, fq)
	a = m.M
	if ak == 0 {
		goto bl
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		U = ak
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB + 1
	U = ak
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if C != U {
		goto a4
	}
	fu = m.G30
	if aF == fu {
		goto bm
	}
	fv = m.G31
	if aF != fv {
		goto bn
	}
bm:
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		cJ = 0
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cI + 1
	cJ = 0
bo:
	g = s
	cL = 0
	bl = cJ
bp:
	j = 0
	v = cL
y:
	if bl != 0 {
		goto bq
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fy = m.G30
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fx != fy {
		goto br
	}
	if cM <= v {
		goto m
	}
	fz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(fz+v<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cN < 1073741824 {
		cP = cN
		bo = bm
		goto ah
	}
	bp = bm
ai:
	h = bp
	aH = v + 1
bs:
	if j == 0 {
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
bt:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = m.G21
	if fD == fE {
		goto bu
	}
	z = 0
	aI = -2147483647
	D = c
	aJ = b + 60
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	p = Fn4720(m, D, aJ, aI)
	a = m.M
	if z == 0 {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c1 {
		goto B
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c2
	if c2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	c5 = 61
	c6 = 0
	if p != 0 {
		goto bv
	}
	as = h
	at = g
	au = c6
	av = c5
	goto d
bl:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bw
	}
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cC, fs)
	a = m.M
	if ft == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cD = Fn4727(m, bk)
	a = m.M
	if cD == 0 {
		goto U
	}
	U = cD
	goto ae
bn:
	aG = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if aG == 0 {
		aw = 0
		ax = 60
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fw)+112))
	if cK == 0 {
		goto a1
	}
	g = aG
	cL = -1
	bl = cK
	goto bp
bx:
	as = h
	at = g
	au = c6
	av = 62
	goto d
m:
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		V = j
		goto e
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT == 0 {
		d0 = j
		d1 = g
		goto Y
	}
	V = j
	goto e
bq:
	cQ = m.T0[bl].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cQ != 0 {
		h = cQ
		aH = v
		goto bs
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto m
	}
	fA = m.G25
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = Fn4742(m, cR, fB)
	a = m.M
	if fC != 0 {
		goto by
	}
	d6 = j
	d7 = g
	d8 = 60
	goto V
ah:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cP + 1
	bp = bo
	goto ai
br:
	if cM <= v {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g+16+v<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cO {
		bp = bn
		goto ai
	}
	cP = cO
	bo = bn
	goto ah
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bu:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cX + 1
bz:
	cY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cY {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cY + 1
bA:
	bq = 2
	br = b + 56
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		z = am
		aI = bq
		D = al
		aJ = br
		goto A
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		z = am
		aI = bq
		D = al
		aJ = br
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = am
	aI = bq
	D = al
	aJ = br
	goto A
bv:
	fF = m.G12
	if p == fF {
		goto ak
	}
	fG = m.G11
	if p == fG {
		goto ak
	}
	fH = m.G5
	if p != fH {
		goto bB
	}
ak:
	fI = m.G12
	c9 = base.B2i32(p == fI)
bC:
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	if c9 == 0 {
		j = h
		v = aH
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc <= aK {
		goto am
	}
	if aK <= dc>>1 {
		goto am
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dd + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fJ+aK<<2))) = h
	j = h
	v = aH
	goto y
bB:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c7 <= c8 {
		c9 = c8
		goto bC
	}
	W = h
	X = 0
	F = g
	Y = p
	Z = c5
	aa = c7
	goto k
am:
	fK = m.Env.PyList_Append(m, d, h)
	a = m.M
	if fK != -1 {
		j = h
		v = aH
		goto y
	}
	goto bx
a6:
	aL = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if aL == 0 {
		aw = 0
		ax = 64
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	di = *(*int32)(unsafe.Add(a, uint32(fN)+112))
	if di == 0 {
		goto a2
	}
	e = aL
	dj = -1
	bs = di
	goto a8
bE:
	as = f
	at = e
	au = dS
	av = 66
	goto d
l:
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		V = k
		goto e
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		V = k
		goto e
	}
	d0 = k
	d1 = e
	goto Y
a9:
	do = m.T0[bs].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if do != 0 {
		f = do
		aM = w
		goto bb
	}
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto l
	}
	fR = m.G25
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = Fn4742(m, dp, fS)
	a = m.M
	if fT != 0 {
		goto bF
	}
	d6 = k
	d7 = e
	d8 = 64
	goto V
Z:
	*(*int32)(unsafe.Add(a, uint32(bv))) = dn + 1
	bw = bv
	goto aa
ba:
	if dk <= w {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e+16+w<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dm {
		bw = bu
		goto aa
	}
	dn = dm
	bv = bu
	goto Z
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bd:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bG
	}
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, dx, fX)
	a = m.M
	if fY == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dy = Fn4727(m, bx)
	a = m.M
	if dy == 0 {
		goto X
	}
	x = dy
	goto ab
be:
	f2 = m.Env.PyObject_GetAttr(m, x, dz)
	a = m.M
	l = f2
	goto bf
bg:
	dB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dB {
		goto an
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dC
	if dC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	dD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dD + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	ap = m.Env.PyObject_VectorcallMethod(m, f4, b+56, int32(-2147483646), int32(0))
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto C
	}
	by = dE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		dG = by
		goto bI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto C
	}
	dG = dF
bI:
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dH
	if dH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if ap == 0 {
		d4 = aN
		goto W
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f6 = m.G21
	if f5 == f6 {
		goto bJ
	}
	A = 0
	aO = -2147483647
	E = c
	aP = b + 60
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	q = Fn4720(m, E, aP, aO)
	a = m.M
	if A == 0 {
		goto E
	}
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto E
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto ao
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dP
	if dP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ao:
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dQ {
		goto ap
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dR
	if dR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	dS = 0
	if q != 0 {
		goto bK
	}
	as = f
	at = e
	au = dS
	av = aN
	goto d
bJ:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dI {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dI + 1
bL:
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dJ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dJ + 1
bM:
	bz = 2
	bA = b + 56
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		A = ar
		aO = bz
		E = aq
		aP = bA
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	if dL != 0 {
		A = ar
		aO = bz
		E = aq
		aP = bA
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = ar
	aO = bz
	E = aq
	aP = bA
	goto D
bK:
	f7 = m.G12
	if q == f7 {
		goto aq
	}
	f8 = m.G11
	if q == f8 {
		goto aq
	}
	f9 = m.G5
	if q != f9 {
		goto bN
	}
aq:
	ga = m.G12
	dV = base.B2i32(q == ga)
bO:
	dW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	if dV == 0 {
		k = f
		w = aM
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dY <= aQ {
		goto as
	}
	if aQ <= dY>>1 {
		goto as
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dZ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aQ + 1
	gb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gb+aQ<<2))) = f
	k = f
	w = aM
	goto w
bN:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dT <= dU {
		dV = dU
		goto bO
	}
	W = f
	X = 0
	F = e
	Y = q
	Z = aN
	aa = dT
	goto k
as:
	gc = m.Env.PyList_Append(m, d, f)
	a = m.M
	if gc != -1 {
		k = f
		w = aM
		goto w
	}
	goto bE
a3:
	d3 = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = d3
	bF = V
	bG = c
	bH = d
	bI = b
	bJ = y
	bK = d
	bL = d3
	goto aY
}
func Fn6511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, eK, b, bO, aM, bP, bb, bQ, bc, bR, bd, bS, be, eL, eM, bf int32
	var bT, bg, bU, bh, bV, aN, eN, eO, eP, bi, eQ, eR, bW, bX, bj, bk int32
	var eS, bl, bm, N, O, eT, eU, eV, eW, bY, aO, P, c, ag, bZ, b0 int32
	var eX, b1, b2, eY, eZ, b3, d, b4, b5, e0, Q, b6, b7, e1, e2, b8 int32
	var h, b9, ca, e3, ah, cb, e4, ai, e5, bn, B, e6, cc, bo, cd, bp int32
	var ce, e7, C, D, E, cf, e8, e9, R, bq, cg, ch, ci, fa, fb, fc int32
	var fd, fe, ff, fg, fh, cj, ck, fi, F, fj, cl, fk, cm, fl, fm, S int32
	var fn, fo, cn, co, cp, aj, cq, br, fp, bs, cr, ak, fq, i, cs, ct int32
	var cu, cv, fr, fs, cw, cx, bt, ft, fu, aP, bu, cy, G, fv, cz, fw int32
	var cA, fx, cB, cC, cD, cE, cF, cG, cH, fy, fz, fA, fB, fC, aQ, fD int32
	var bv, fE, fF, fG, bw, cI, fH, T, bx, s, U, cJ, cK, by, fI, fJ int32
	var cL, bz, cM, cN, fK, cO, fL, cP, fM, fN, bA, cQ, fO, cR, fP, cS int32
	var fQ, fR, cT, fS, fT, bB, al, fU, fV, j, cU, fW, fX, V, cV, H int32
	var t, cW, cX, fY, bC, fZ, cY, f0, f1, f2, f3, I, cZ, c0, c1, f4 int32
	var f5, W, am, c2, c3, bD, bE, c4, c5, J, aR, an, aS, c6, ao, c7 int32
	var c8, c9, da, db, X, dc, dd, aT, Y, Z, aa, de, aU, aV, aW, aX int32
	var aY, ap, aq, ar, as, at, au, f6, aZ, df, f7, dg, f8, f9, u, dh int32
	var bF, ga, di, av, gb, aw, dj, dk, dl, dm, gc, gd, ge, gf, gg, dn int32
	var do, dp, dq, dr, ax, ay, e, k, K, L, gh, gi, gj, gk, ds, dt int32
	var du, az, f, dv, gl, dw, bG, gm, gn, gp, gq, aA, bH, dx, dy, gr int32
	var dz, gs, gt, gu, gv, gw, dA, gx, dB, gy, aB, dC, gz, dD, aC, dE int32
	var dF, dG, g, gA, dH, gB, gC, gD, gE, aD, bI, dI, dJ, gF, dK, gG int32
	var gH, gI, gJ, gK, dL, gL, dM, gM, aE, dN, gN, dO, aF, dP, dQ, dR int32
	var dS, dT, gO, gP, gQ, gR, gS, dU, gT, gU, aG, dV, dW, dX, l, bJ int32
	var dY, gV, bK, dZ, gW, bL, d0, v, w, x, y, z, A, d1, d2, d3 int32
	var d4, d5, d6, d7, bM, ab, ac, ad, ae, n, o, af, p, q, r, a0 int32
	var d8, d9, a1, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var a2, aH, a3, aI, aJ, en, eo, ep, eq, er, es, et, eu, a4, ev, ew int32
	var a5, ex, ey, a6, ez, eA, aK, a7, gX, gY, gZ, a8, eB, eC, a9, eD int32
	var eE, ba, eF, eG, eH, aL int32
	var g0, g1, g2, g3, eI, eJ int64
	var g4 float64
	_, _, _, _, _ = eP, fC, gg, gS, gZ
	bN = 0
	eK = m.G0
	b = eK - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bO = m.G1
	g0 = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g1
	if l3 == bN {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto g
	}
	if aM == 0 {
		goto K
	}
	bP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 7817
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN + 24961
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aN+94797, b+48)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a9 == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
s:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ba == 0 {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eF {
		goto t
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eG
	if eG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
t:
	eH = m.G1
	Fn6298(m, eH+7790, 977, eH+1266)
	a = m.M
	aL = 0
i:
	m.G0 = b + 160
	return aL
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a8 == 0 {
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eB {
		goto h
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eC
	if eC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7 + 7817
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7 + 24961
	gX = m.G10
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+94797, b+80)
	a = m.M
	goto g
au:
	aK = O + 2
	goto b
av:
	aK = O + 3
	goto b
aw:
	aK = l2 + bk
	goto b
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	P = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
ax:
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b0 + 1
ay:
	eX = m.G5
	if aO == eX {
		goto az
	}
	e = c
	k = aO
	K = 0
	L = 0
aA:
	gh = m.G12
	if e == gh {
		goto N
	}
	gi = m.G11
	if e == gi {
		goto N
	}
	gj = m.G5
	if e != gj {
		goto aB
	}
N:
	gk = m.G12
	du = base.B2i32(e == gk)
aC:
	if du != 0 {
		goto aD
	}
	l = e
c:
	bJ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	if bJ != 0 {
		goto aE
	}
	v = l
	w = k
	x = K
	y = L
	z = 0
	A = 995
a:
	d1 = v
	d2 = w
	d3 = x
	d4 = y
	d5 = z
	d6 = A
	d7 = 0
aF:
	bM = 0
	ab = d1
	ac = d2
	ad = d3
	ae = d4
	n = d5
	o = bM
	af = d6
	p = d7
	q = bM
	r = bM
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a1 == 0 {
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ea {
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eb
	if eb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if q == 0 {
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ei {
		goto z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ej
	if ej != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if o == 0 {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto A
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	em = m.G1
	Fn6298(m, em+7790, af, em+1266)
	a = m.M
	a2 = ab
	aH = 0
	a3 = ac
	aI = ad
	aJ = ae
aG:
	if aI == 0 {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < en {
		goto B
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo
	if eo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	if aJ == 0 {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ep {
		goto C
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eq
	if eq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	er = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < er {
		goto O
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = es
	if es != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
O:
	et = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < et {
		goto P
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eu
	if eu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a4 == 0 {
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ev {
		goto D
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ew
	if ew != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a5 == 0 {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ex {
		goto E
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ey
	if ey != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a6 == 0 {
		aL = aH
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ez {
		aL = aH
		goto i
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eA
	if eA != 0 {
		aL = aH
		goto i
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aL = aH
	goto i
Q:
	bW = 3
	bX = l2 & bW
	if bX == bW {
		bm = l2
		goto aH
	}
	bj = b + 128 + l2<<2
	bk = 0
aI:
	eS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if eS == 0 {
		goto aw
	}
	bl = bk + 1
	if bX^bl != 3 {
		bj = bj + 4
		bk = bl
		goto aI
	}
	bm = l2 + bl
aH:
	if uint32(l2) < 3 {
		goto j
	}
	N = b + 128 + bm<<2
	O = bm
aJ:
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if eT == 0 {
		aK = O
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if eU != 0 {
		goto aK
	}
	aK = O + 1
	goto b
ar:
	bi = 0
	eQ = m.G1
	eR = Fn6398(m, l3, bP, b+112, bi, b+128, l2, aM, eQ+7817, bi)
	a = m.M
	if eR < bi {
		goto g
	}
	goto Q
K:
	if l2 != 3 {
		goto at
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bU + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bV {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bV + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bh
	goto j
L:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bS + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = 0
	eL = m.G1
	eM = Fn6398(m, l3, bP, b+112, be, b+128, l2, aM, eL+7817, be)
	a = m.M
	if eM < be {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto Q
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bR {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bR + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	goto L
as:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bQ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	goto M
aK:
	eV = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if eV == 0 {
		goto au
	}
	eW = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if eW == 0 {
		goto av
	}
	bY = O + 4
	if bY != 3 {
		N = N + 16
		O = bY
		goto aJ
	}
	goto j
az:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b1 + 1
aR:
	b2 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b3 = 0
	d = m.Env.PyObject_VectorcallMethod(m, eZ, b+112, int32(-2147483646), b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	e0 = m.G5
	if d == 0 {
		Q = 0
		ab = c
		ac = e0
		ad = Q
		ae = b3
		n = Q
		o = Q
		af = 979
		p = Q
		q = Q
		r = Q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
aS:
	b7 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b8 = 0
	h = m.Env.PyObject_VectorcallMethod(m, e2, b+112, int32(-2147483646), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	e3 = m.G5
	if h == 0 {
		v = c
		w = e3
		x = d
		y = 0
		z = b8
		A = 980
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	cb = Fn6451(m, d, h)
	a = m.M
	e4 = m.G5
	if !(ah <= cb) {
		v = c
		w = e4
		x = d
		y = h
		z = ah
		A = 981
		goto a
	}
	if cb == 0 {
		goto aT
	}
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bn = e5
aU:
	B = *(*int32)(unsafe.Add(a, uint32(bn)))
	if B == 0 {
		goto aV
	}
	e6 = m.G5
	if B != e6 {
		goto aW
	}
aV:
	cc = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cc != 0 {
		bn = cc
		goto aU
	}
	bo = 0
	C = bo
	D = bo
	E = bo
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e8 = m.G34
	e9 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[118])))
	if cf != e8 {
		goto aY
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq&1 == 0 {
		goto aZ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cg + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	aj = R
a1:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cq)+56))
	if br == 0 {
		goto T
	}
	fp = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if fp == 0 {
		goto T
	}
	bs = 0
	cr = m.G5
	ak = m.Env.PySlice_New(m, aj, cr, cr)
	a = m.M
	if ak == bs {
		aQ = bs
		goto k
	}
	fq = *(*int32)(unsafe.Add(a, uint32(br)+4))
	i = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	if i == 0 {
		aQ = bs
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto V
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	fr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fs = m.G34
	if fr != fs {
		goto a2
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if cw <= 1073741823 {
		goto a3
	}
	G = i
F:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fv = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < cz {
		goto W
	}
	fw = m.G5
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = cA
	if cA != 0 {
		goto W
	}
	fx = m.G5
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
W:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	if D == cB {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto G
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if C == 0 {
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto H
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if E == 0 {
		u = G
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cG {
		u = G
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cH
	if cH != 0 {
		u = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = G
l:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if bF == 0 {
		goto X
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if ga == 0 {
		goto X
	}
	di = m.G5
	av = m.Env.PySlice_New(m, di, d, di)
	a = m.M
	if av == 0 {
		goto Y
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aw = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dj {
		goto Z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dk
	if dk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	if aw == 0 {
		do = ah
		goto aa
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		ax = aw
		ay = u
		goto m
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm == 0 {
		dp = aw
		dq = u
		dr = c
		goto ab
	}
	ax = aw
	ay = u
m:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	e = ax
	k = ay
	K = d
	L = h
	goto aA
ab:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	ax = dp
	ay = dq
	goto m
k:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn6265(m, fD)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	Fn6265(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	fE = m.G24
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = Fn6296(m, ai, fF)
	a = m.M
	if fG != 0 {
		goto a4
	}
	Y = 983
	Z = 0
	aa = bv
e:
	de = 0
	aU = de
	aV = Y
	aW = de
	aX = Z
	aY = aa
I:
	ap = 0
	aq = aU
	ar = aV
	as = aW
	at = aX
	au = aY
a5:
	Fn6297(m, ai, D, C, E)
	a = m.M
	f6 = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aZ == 0 {
		ab = c
		ac = f6
		ad = d
		ae = h
		n = ap
		o = aq
		af = ar
		p = as
		q = at
		r = au
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	f7 = m.G5
	if 1073741823 < df {
		ab = c
		ac = f7
		ad = d
		ae = h
		n = ap
		o = aq
		af = ar
		p = as
		q = at
		r = au
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dg
	f8 = m.G5
	if dg != 0 {
		ab = c
		ac = f8
		ad = d
		ae = h
		n = ap
		o = aq
		af = ar
		p = as
		q = at
		r = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	f9 = m.G5
	ab = c
	ac = f9
	ad = d
	ae = h
	n = ap
	o = aq
	af = ar
	p = as
	q = at
	r = au
	goto d
ac:
	aQ = 0
	goto k
aT:
	fj = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[119])))
	fk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cm == 0 {
		goto a6
	}
	fl = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, P, cl)
	a = m.M
	S = fl
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	fn = m.G5
	if S != 0 {
		goto a8
	}
	v = c
	w = fn
	x = d
	y = h
	z = ah
	A = 991
	goto a
aW:
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cd + 1
a9:
	bp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ce {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ce + 1
ba:
	e7 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	D = bp
	E = e7
	goto aX
f:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if F != 0 {
		aj = F
		goto a1
	}
	goto ac
bb:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ch != 0 {
		goto bc
	}
	ck = cj
bd:
	fi = m.Env.PyLong_FromLong(m, ck+1)
	a = m.M
	F = fi
	goto f
aY:
	ff = m.G33
	if cf != ff {
		goto be
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fg = m.Env.PyFloat_FromDouble(m, base.F64_add(g4, float64(1)))
	a = m.M
	F = fg
	goto f
aZ:
	ch = bq & 2
	ci = int32(uint32(bq) >> 3)
	if ci == 1 {
		goto bb
	}
	if ci != 2 {
		goto bf
	}
	g2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	g3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	eI = g2<<30 | g3
	if ch != 0 {
		goto bg
	}
	eJ = eI
bh:
	fa = m.Env.PyLong_FromLongLong(m, eJ+1)
	a = m.M
	F = fa
	goto f
bf:
	fb = m.G34
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+48))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	F = fe
	goto f
bg:
	eJ = 0 - eI
	goto bh
be:
	fh = m.Env.PyNumber_Add(m, d, R)
	a = m.M
	F = fh
	goto f
bc:
	ck = 0 - cj
	goto bd
a6:
	fm = m.Env.PyObject_GetAttr(m, P, cl)
	a = m.M
	S = fm
	goto a7
a8:
	fo = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(fo)))
	if !(cn <= 1073741823) {
		ax = c
		ay = S
		goto m
	}
	co = m.G5
	cp = cn + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	if cp != 0 {
		ax = c
		ay = S
		goto m
	}
	dp = c
	dq = S
	dr = co
	goto ab
T:
	fy = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fz = m.G1
	fA = m.G10
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+58379, b+32)
	a = m.M
	goto ac
ad:
	if 1073741823 < bu {
		G = aP
		goto F
	}
	cy = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		G = aP
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = aP
	goto F
a2:
	bt = m.Env.PyNumber_Long(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bt
	if bt != 0 {
		goto bi
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aQ = ft
	goto k
a3:
	cx = cw + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	aP = i
	bu = cx
	goto ad
bi:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = bt
	bu = fu
	goto ad
a4:
	bw = m.G1
	Fn6298(m, bw+7790, 983, bw+1266)
	a = m.M
	Fn6399(m, ai, b+156, b+152, b+148)
	a = m.M
	cI = 0
	fH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[118])))
	T = Fn6421(m, d, fH, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	bx = 985
	if T == 0 {
		Y = bx
		Z = cI
		aa = 0
		goto e
	}
	s = 0
	U = Fn6407(m, c, s, s, b+144, s, s, s, s)
	a = m.M
	if U == s {
		Y = bx
		Z = s
		aa = T
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		goto ae
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = by
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[120])))
	cL = Fn6435(m, U, fJ)
	a = m.M
	if !(by <= cL) {
		bz = 0
		ap = U
		aq = bz
		ar = bx
		as = bz
		at = bz
		au = by
		goto a5
	}
	cM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if cL == 0 {
		goto bj
	}
	fK = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[119])))
	fL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cP == 0 {
		goto bk
	}
	fM = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, P, cO)
	a = m.M
	bA = fM
bl:
	if bA != 0 {
		goto bm
	}
	cQ = 0
	Y = 986
	Z = cQ
	aa = cQ
	goto e
bj:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	al = 988
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[121])))
	j = Fn6279(m, fV)
	a = m.M
	if j == bB {
		aT = bB
		goto n
	}
	cU = 0
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[118])))
	V = Fn6421(m, d, fX, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	if V != 0 {
		goto bn
	}
	cV = 0
	aU = cV
	aV = al
	aW = j
	aX = cV
	aY = cU
	goto I
bk:
	fN = m.Env.PyObject_GetAttr(m, P, cO)
	a = m.M
	bA = fN
	goto bl
bm:
	fO = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cR {
		goto ag
	}
	fP = m.G5
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = cS
	if cS != 0 {
		goto ag
	}
	fQ = m.G5
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
ag:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn6265(m, fR)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	fS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn6265(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cT
	fT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn6265(m, fT)
	a = m.M
	Fn6297(m, ai, D, C, E)
	a = m.M
	u = bA
	goto l
n:
	Y = al
	Z = 0
	aa = aT
	goto e
bn:
	H = 0
	t = Fn6407(m, c, H, H, b+140, H, H, H, H)
	a = m.M
	if t == 0 {
		aU = 0
		aV = al
		aW = j
		aX = V
		aY = H
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	fY = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[122])))
	fZ = m.G5
	if bC == fZ {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(cY)+84))
	f1 = m.G20
	if cY == f1 {
		goto ai
	}
	if f0&268435456 == 0 {
		goto ai
	}
bo:
	f2 = m.Env.PyNumber_Remainder(m, bC, t)
	a = m.M
	I = f2
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	if I != 0 {
		goto bq
	}
	cZ = 0
	aU = t
	aV = al
	aW = j
	aX = cZ
	aY = cZ
	goto I
ai:
	f3 = m.Env.PyUnicode_Format(m, bC, t)
	a = m.M
	I = f3
	goto bp
bq:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f5 = m.G21
	if f4 == f5 {
		goto br
	}
	J = j
	aR = -2147483647
	an = 0
	aS = b + 116
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	c6 = 0
	ao = Fn6282(m, J, aS, aR, c6)
	a = m.M
	Fn6265(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c6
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
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	if ao == 0 {
		aT = c9
		goto n
	}
	X = 0
	Fn6335(m, ao, X, X, X)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		aT = X
		goto n
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dd
	if dd != 0 {
		aT = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = al
	Z = 0
	aa = X
	goto e
br:
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c2 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = c2 + 1
bs:
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c3 + 1
bt:
	bD = 2
	bE = b + 112
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		J = am
		aR = bD
		an = W
		aS = bE
		goto J
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		J = am
		aR = bD
		an = W
		aS = bE
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	J = am
	aR = bD
	an = W
	aS = bE
	goto J
aa:
	v = c
	w = u
	x = d
	y = h
	z = do
	A = 989
	goto a
Y:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dn
	do = dn
	goto aa
X:
	gc = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gc
	gd = m.G1
	ge = m.G10
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, gd+58379, b+16)
	a = m.M
	goto Y
aB:
	ds = 0
	dt = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ds <= dt {
		du = dt
		goto aC
	}
	v = e
	w = k
	x = K
	y = L
	z = ds
	A = 992
	goto a
am:
	v = e
	w = k
	x = K
	y = L
	z = az
	A = dv
	goto a
an:
	d1 = e
	d2 = k
	d3 = K
	d4 = L
	d5 = 0
	d6 = dv
	d7 = d0
	goto aF
aD:
	az = 0
	f = Fn6512(m, e, az, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	dv = 992
	if f == az {
		goto am
	}
	gl = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[123])))
	if f == dw {
		goto ao
	}
	bG = 0
	gm = m.G5
	if f == gm {
		aC = bG
		goto o
	}
	gn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gp = m.G20
	if gn != gp {
		goto bu
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gq != 1 {
		aC = bG
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bH = aA & 32
	dx = int32(uint32(aA)>>2) & 7
	if dx == 1 {
		goto bv
	}
	if dx != 2 {
		goto bw
	}
	if bH == 0 {
		goto bx
	}
	if aA&64 != 0 {
		goto by
	}
	dy = 28
bz:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(f+dy))))
	aB = gr
p:
	if aB == 91 {
		goto ao
	}
	aC = bG
o:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	if aC != 0 {
		goto bA
	}
	l = e
	goto c
ao:
	aC = 1
	goto o
bu:
	dC = 0
	gz = m.Env.PyObject_RichCompare(m, f, dw, int32(2))
	a = m.M
	dD = Fn6417(m, gz)
	a = m.M
	if dC <= dD {
		aC = dD
		goto o
	}
	d0 = dC
	goto an
bw:
	if bH == 0 {
		goto bB
	}
	if aA&64 != 0 {
		goto bC
	}
	dA = 28
bD:
	dB = f + dA
bE:
	gy = *(*int32)(unsafe.Add(a, uint32(dB)))
	aB = gy
	goto p
bx:
	gv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(gv))))
	aB = gw
	goto p
bv:
	if bH == 0 {
		goto bF
	}
	if aA&64 != 0 {
		goto bG
	}
	dz = 28
bH:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(f+dz))))
	aB = gs
	goto p
by:
	dy = 20
	goto bz
bF:
	gt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	aB = gu
	goto p
bG:
	dz = 20
	goto bH
bB:
	gx = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dB = gx
	goto bE
bC:
	dA = 20
	goto bD
bA:
	dG = 1
	g = Fn6512(m, e, -1, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	if g == 0 {
		goto am
	}
	gA = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[117])))
	if g == dH {
		aF = dG
		goto q
	}
	gB = m.G5
	if g == gB {
		aF = 0
		goto q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gD = m.G20
	if gC != gD {
		goto bI
	}
	gE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gE != 1 {
		goto bJ
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bI = aD & 32
	dI = int32(uint32(aD)>>2) & 7
	if dI == 1 {
		goto bK
	}
	if dI != 2 {
		goto bL
	}
	if bI == 0 {
		goto bM
	}
	if aD&64 != 0 {
		goto bN
	}
	dJ = 28
bO:
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(g+dJ))))
	aE = gF
r:
	if aE == 93 {
		aF = 1
		goto q
	}
bJ:
	aF = 0
q:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	if aF != 0 {
		goto bP
	}
	l = e
	goto c
bI:
	dN = 0
	gN = m.Env.PyObject_RichCompare(m, g, dH, int32(2))
	a = m.M
	dO = Fn6417(m, gN)
	a = m.M
	if dO < dN {
		d0 = dN
		goto an
	}
	aF = dO
	goto q
bL:
	if bI == 0 {
		goto bQ
	}
	if aD&64 != 0 {
		goto bR
	}
	dL = 28
bS:
	dM = g + dL
bT:
	gM = *(*int32)(unsafe.Add(a, uint32(dM)))
	aE = gM
	goto r
bM:
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	aE = gK
	goto r
bK:
	if bI == 0 {
		goto bU
	}
	if aD&64 != 0 {
		goto bV
	}
	dK = 28
bW:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(g+dK))))
	aE = gG
	goto r
bN:
	dJ = 20
	goto bO
bU:
	gH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	aE = gI
	goto r
bV:
	dK = 20
	goto bW
bQ:
	gL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dM = gL
	goto bT
bR:
	dL = 20
	goto bS
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+56))
	if dS == 0 {
		goto bX
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT != 0 {
		goto bY
	}
bX:
	gO = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gO
	gP = m.G1
	gQ = m.G10
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, gP+58379, b)
	a = m.M
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dU
	dV = dU
bZ:
	v = e
	w = k
	x = K
	y = L
	z = dV
	A = 993
	goto a
b0:
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		l = aG
		goto c
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX != 0 {
		l = aG
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = aG
	goto c
bY:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[124])))
	aG = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, e, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	if aG != 0 {
		goto b0
	}
	dV = az
	goto bZ
aE:
	dY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dY {
		bK = bJ
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dY + 1
	gV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bK = gV
b1:
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = l
	dZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dZ {
		bL = bK
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dZ + 1
	gW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bL = gW
b2:
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	a2 = l
	aH = bL
	a3 = k
	aI = K
	aJ = L
	goto aG
}
func Fn6521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, eu, b, ev, aU, aV, bg, aW, ew, ex, B, am, ey, ez, eA, an int32
	var bh, c, o, bi, eB, aX, eC, V, bj, ao, eD, eE, eF, bk, bl, bm int32
	var eG, eH, eI, bn, aY, bo, C, eJ, bp, eK, bq, eL, eM, h, aZ, ap int32
	var br, bs, eN, bt, eO, bu, eP, eQ, aq, eR, bv, eS, bw, eT, eU, O int32
	var eV, eW, a0, a1, bx, by, bz, bA, W, P, bB, bC, eX, eY, bD, eZ int32
	var bE, bF, a2, bG, bH, bI, bJ, bK, bL, ar, bM, bN, bO, bP, e0, bQ int32
	var e1, bR, e2, e3, X, as, a3, e4, bS, e5, bT, e6, e7, at, v, e8 int32
	var bU, e9, bV, fa, fb, D, fc, bW, fd, bX, fe, ff, Q, fg, fh, E int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, fi, b8, fj, b9, fk, fl int32
	var ca, au, cb, cc, Y, fm, a4, F, fn, cd, a5, ce, a6, cf, fo, G int32
	var f, g, fp, cg, fq, ch, fr, fs, d, av, ci, cj, ft, a7, fu, Z int32
	var ck, cl, fv, fw, fx, cm, p, fy, cn, fz, co, fA, fB, w, cp, cq int32
	var cr, fC, a8, fD, aa, cs, ct, fE, fF, fG, cu, q, fH, cv, fI, cw int32
	var fJ, fK, R, cx, cy, cz, cA, fL, fM, ab, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, aw, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ac, ad int32
	var ae, cU, ax, cV, cW, cX, ay, az, aA, cY, cZ, H, I, aB, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, fN, aC, J, x, fO, c8, fP, fQ, fR, fS int32
	var fT, a9, c9, ba, da, fU, db, bb, dc, fV, fW, bc, dd, e, de, fX int32
	var df, fY, dg, fZ, f0, r, aD, dh, di, f1, bd, f2, af, dj, dk, f3 int32
	var f4, f5, dl, s, f6, dm, f7, dn, f8, f9, K, do, dp, dq, dr, ds int32
	var dt, du, dv, ga, gb, gc, ag, dw, dx, aE, dy, dz, dA, dB, dC, aF int32
	var dD, dE, dF, aG, dG, dH, dI, dJ, dK, dL, dM, gd, dN, ge, dO, gf int32
	var gg, i, dP, gh, gi, gj, gk, aH, dQ, dR, dS, dT, dU, be, gl, gm int32
	var ah, dV, dW, dX, dY, dZ, d0, d1, aI, aJ, aK, d2, d3, d4, d5, aL int32
	var S, d6, d7, gn, gp, gq, gr, gs, gt, T, y, d8, aM, d9, ea, eb int32
	var ec, ai, ed, ee, t, u, aN, aO, aP, j, k, l, n, aQ, ef, eg int32
	var eh, ei, z, L, A, aj, aR, ej, ek, el, em, en, eo, aS, ep, eq int32
	var er, U, N, aT, es, et, ak, al int32
	var gu int64
	_, _ = eA, eF
	bf = 0
	eu = m.G0
	b = eu - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	ev = m.G1
	gu = *(*int64)(unsafe.Add(a, uint32(ev)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gu
	if l3 == bf {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto d
	}
	if aU == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 12117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 95378
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ao+94797, b)
	a = m.M
d:
	bo = m.G1
	Fn6298(m, bo+12090, 1060, bo+1266)
	a = m.M
	ak = 0
	al = b
f:
	m.G0 = al + 128
	return ak
k:
	aT = *(*int32)(unsafe.Add(a, uint32(N)+60))
	if aT == 0 {
		ak = U
		al = N
		goto f
	}
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < es {
		ak = U
		al = N
		goto f
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = et
	if et != 0 {
		ak = U
		al = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ak = U
	al = N
	goto f
e:
	aR = *(*int32)(unsafe.Add(a, uint32(L)+120))
	if aR == 0 {
		goto l
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ej {
		goto l
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ek
	if ek != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	el = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < el {
		goto m
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = em
	if em != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto n
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(L)+116))
	if aS == 0 {
		goto o
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ep {
		goto o
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eq
	if eq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
o:
	er = m.G1
	Fn6298(m, er+12090, aj, er+1266)
	a = m.M
	U = 0
	N = L
	goto k
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aQ == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
p:
	if l == 0 {
		z = j
		L = b
		A = k
		aj = n
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eh {
		z = j
		L = b
		A = k
		aj = n
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ei
	if ei != 0 {
		z = j
		L = b
		A = k
		aj = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = j
	L = b
	A = k
	aj = n
	goto e
g:
	j = aN
	k = aO
	l = 0
	n = aP
	goto b
a:
	aN = 0
	aO = t
	aP = u
	goto g
K:
	eJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[126])))
	eK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if bq == 0 {
		goto az
	}
	eL = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, C, bp)
	a = m.M
	h = eL
aA:
	aZ = 1062
	ap = 0
	if h == ap {
		t = ap
		u = aZ
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	eN = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[127])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if bu == 0 {
		goto aB
	}
	eP = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	aq = eP
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	if aq == 0 {
		aN = h
		aO = ap
		aP = aZ
		goto g
	}
	eR = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[128])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bw == 0 {
		goto aD
	}
	eT = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	O = eT
aE:
	if O == 0 {
		aN = h
		aO = ap
		aP = aZ
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eW = m.G21
	if eV == eW {
		goto aF
	}
	W = h
	P = 0
	bB = b + 64 | 4
	bC = -2147483644
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	bD = 0
	eZ = Fn6282(m, W, bB, bC, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eZ
	if P == bD {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ar != 0 {
		goto aH
	}
	bM = 0
	z = bM
	L = b
	A = bM
	aj = 1062
	goto e
aI:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto P
	}
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, bm, eH)
	a = m.M
	if eI != 0 {
		goto aJ
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	t = bn
	u = 1062
	goto a
aK:
	if B == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
r:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	bi = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[130])))
	aX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[131])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if V == o {
		goto aI
	}
	bj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bj + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	C = V
	goto K
I:
	if l2 != 1 {
		goto ay
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bh {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bh + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	c = an
	goto r
J:
	aW = 0
	ew = m.G1
	ex = Fn6398(m, l3, l1+l2<<2, b+64, aW, b+60, l2, aU, ew+12117, aW)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ex < aW {
		goto aK
	}
	if l2 != 0 {
		c = B
		goto r
	}
	if B != 0 {
		c = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 12117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 95378
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, am+94797, b+32)
	a = m.M
	goto d
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bg {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bg + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto J
P:
	aY = Fn6301(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	if aY != 0 {
		C = aY
		goto K
	}
	t = 0
	u = 1062
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
az:
	eM = m.Env.PyObject_GetAttr(m, C, bp)
	a = m.M
	h = eM
	goto aA
aB:
	eQ = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	aq = eQ
	goto aC
aD:
	eU = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	O = eU
	goto aE
aF:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bx {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bx + 1
aO:
	by = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < by {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = by + 1
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	W = a0
	P = a1
	bB = b + 64
	bC = 5
	goto aG
aH:
	bN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bN {
		goto R
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bO
	if bO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aQ:
	e0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[127])))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if bR == 0 {
		goto aR
	}
	e2 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	X = e2
aS:
	as = 1064
	a3 = 0
	if X != 0 {
		goto aT
	}
	j = c
	k = 0
	l = a3
	n = as
	goto b
aR:
	e3 = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	X = e3
	goto aS
aT:
	e4 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[128])))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if bT == 0 {
		goto aU
	}
	e6 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	at = e6
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	if at != 0 {
		goto aW
	}
	j = c
	k = X
	l = a3
	n = as
	goto b
aU:
	e7 = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	at = e7
	goto aV
aW:
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v == 0 {
		j = c
		k = X
		l = a3
		n = as
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = X
	e8 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[132])))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if bV == 0 {
		goto aX
	}
	fa = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	D = fa
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		goto S
	}
	fc = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[133])))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if bX == 0 {
		goto aZ
	}
	fe = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	Q = fe
a0:
	if Q == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	b7 = 1063
	if E != 0 {
		goto a1
	}
	aN = b4
	aO = 0
	aP = b7
	goto g
aX:
	fb = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	D = fb
	goto aY
S:
	j = c
	k = 0
	l = v
	n = as
	goto b
aZ:
	ff = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	Q = ff
	goto a0
a1:
	fi = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[135])))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fj)+76))
	if b9 == 0 {
		goto a2
	}
	fk = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, E)
	a = m.M
	ca = fk
a3:
	au = 0
	if ca < au {
		j = au
		k = au
		l = au
		n = b7
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto X
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	a4 = fm
a4:
	F = *(*int32)(unsafe.Add(a, uint32(a4)))
	if F == 0 {
		goto a5
	}
	fn = m.G5
	if F != fn {
		goto a6
	}
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if cd != 0 {
		a4 = cd
		goto a4
	}
	a5 = 0
	G = a5
	f = a5
	g = a5
a7:
	fp = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[135])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if ch == 0 {
		goto a8
	}
	fr = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, c, cg)
	a = m.M
	d = fr
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	av = 0
	if d == av {
		ac = av
		ad = av
		ae = av
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ci + 1
ba:
	cj = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[130])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[136])))
	fu = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ft, a7, fu)
	a = m.M
	if Z == 0 {
		goto bb
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		p = Z
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck + 1
	p = Z
Y:
	fy = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[137])))
	fz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if co == 0 {
		goto bc
	}
	fA = m.T0[co].(func(*base.Module, int32, int32) int32)(m, p, cn)
	a = m.M
	w = fA
bd:
	if w != 0 {
		goto be
	}
	ac = p
	ad = 0
	ae = d
s:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax == cU {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	if ac == cX {
		H = ad
		I = ae
		goto u
	}
	ay = ac
	az = ad
	aA = ae
bf:
	cY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cY {
		H = az
		I = aA
		goto u
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cZ
	if cZ != 0 {
		H = az
		I = aA
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	H = az
	I = aA
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aB == 0 {
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c0 {
		goto v
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c1
	if c1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	if H == c2 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if I == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	fN = m.G67
	aC = 1067
	if c7 == 0 {
		y = aC
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	x = *(*int32)(unsafe.Add(a, uint32(fN)))
	if J == x {
		goto y
	}
	fO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if c8&67108864 == 0 {
		goto bg
	}
	fP = Fn6309(m, J, x)
	a = m.M
	bc = fP
Z:
	if bc == 0 {
		y = aC
		goto h
	}
y:
	dd = m.G1
	Fn6298(m, dd+12090, 1067, dd+1266)
	a = m.M
	Fn6399(m, Y, b+124, b+120, b+116)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = de + 1
bh:
	fX = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[138])))
	fY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if dg == 0 {
		goto bi
	}
	fZ = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, e, df)
	a = m.M
	r = fZ
bj:
	aD = 1069
	if r != 0 {
		goto bk
	}
	dh = 0
	aI = dh
	aJ = dh
	aK = aD
z:
	d2 = aI
	d3 = aJ
	d4 = aK
	d5 = 0
bl:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	Fn6265(m, d5)
	a = m.M
	Fn6265(m, d3)
	a = m.M
	Fn6265(m, d2)
	a = m.M
	Fn6408(m, aL, b+100, b+96, b+92)
	a = m.M
	Fn6399(m, aL, b+112, b+108, b+104)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		goto aa
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d7
	if d7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn6297(m, aL, gn, gp, gq)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6311(m, aL, gr, gs, gt)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	y = d4
h:
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = G
	if aM == 0 {
		goto A
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto A
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ec
	if ec != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ai = 0
	if g == ai {
		t = ai
		u = y
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		t = ai
		u = y
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ee
	if ee != 0 {
		t = ai
		u = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = ai
	u = y
	goto a
a2:
	fl = m.Env.PyObject_SetAttr(m, c, b8, E)
	a = m.M
	ca = fl
	goto a3
a6:
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ce + 1
bm:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cf {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf + 1
bn:
	fo = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	f = a6
	g = fo
	goto a7
a8:
	fs = m.Env.PyObject_GetAttr(m, c, cg)
	a = m.M
	d = fs
	goto a9
ab:
	aI = 0
	aJ = r
	aK = aD
	goto z
c:
	gd = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[139])))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if dO == 0 {
		goto bo
	}
	gf = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, c, dN)
	a = m.M
	i = gf
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	dP = 1072
	if i != 0 {
		goto bq
	}
	t = 0
	u = dP
	goto a
ac:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
ad:
	ac = 0
	ad = cT
	ae = d
	goto s
ae:
	cT = 0
	goto ad
bb:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto br
	}
	fv = m.G15
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cl, fw)
	a = m.M
	if fx == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	cm = Fn6301(m, a7)
	a = m.M
	if cm == 0 {
		goto ae
	}
	p = cm
	goto Y
bc:
	fB = m.Env.PyObject_GetAttr(m, p, cn)
	a = m.M
	w = fB
	goto bd
be:
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	cr = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[130])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[136])))
	fD = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fC, a8, fD)
	a = m.M
	if aa == 0 {
		goto bs
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		q = aa
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs + 1
	q = aa
ag:
	fH = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[140])))
	fI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cw == 0 {
		goto bt
	}
	fJ = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, q, cv)
	a = m.M
	R = fJ
bu:
	if R != 0 {
		goto bv
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	ay = q
	az = w
	aA = d
	goto bf
ah:
	cT = w
	goto ad
bs:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bw
	}
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, ct, fF)
	a = m.M
	if fG == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cu = Fn6301(m, a8)
	a = m.M
	if cu == 0 {
		goto ah
	}
	q = cu
	goto ag
bt:
	fK = m.Env.PyObject_GetAttr(m, q, cv)
	a = m.M
	R = fK
	goto bu
bv:
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto ai
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cA = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ab = m.Env.PyObject_VectorcallMethod(m, fM, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto aj
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cF {
		goto al
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cG
	if cG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto am
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	if cJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	if ab == aw {
		ac = aw
		ad = aw
		ae = cH
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		goto an
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL
	if cL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	if f == cM {
		goto C
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto C
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if G == 0 {
		goto D
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto D
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	if g == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS == 0 {
		goto ac
	}
	goto c
bg:
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+84))
	if -1 < fR {
		goto i
	}
	if -1 < c8 {
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if fS&1073741824 == 0 {
		goto i
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if fT&64 == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if a9 == 0 {
		goto bx
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c9 < 1 {
		y = aC
		goto h
	}
	ba = a9 + 16
	da = c9
by:
	fU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fU == x {
		goto y
	}
	db = da + -1
	if db == 0 {
		y = aC
		goto h
	}
	ba = ba + 4
	da = db
	goto by
i:
	fW = m.Env.PyErr_GivenExceptionMatches(m, J, x)
	a = m.M
	bc = fW
	goto Z
bx:
	bb = J
bz:
	if bb == 0 {
		goto bA
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if dc != x {
		bb = dc
		goto bz
	}
	goto y
bA:
	fV = m.G18
	bc = base.B2i32(x == fV)
	goto Z
bi:
	f0 = m.Env.PyObject_GetAttr(m, e, df)
	a = m.M
	r = f0
	goto bj
bk:
	di = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[130])))
	bd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[138])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bd, f2)
	a = m.M
	if af == 0 {
		goto bB
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		s = af
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dj + 1
	s = af
ao:
	f6 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[142])))
	f7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if dn == 0 {
		goto bC
	}
	f8 = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, s, dm)
	a = m.M
	K = f8
bD:
	if K == 0 {
		aI = s
		aJ = r
		aK = aD
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto ap
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	dq = 0
	dr = Fn6434(m, r, K)
	a = m.M
	if dr < dq {
		d2 = dq
		d3 = r
		d4 = aD
		d5 = K
		goto bl
	}
	ds = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ds {
		goto aq
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dt
	if dt != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		goto ar
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if dr == 0 {
		goto bE
	}
	ga = m.Env.PyThreadState_Get(m)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6311(m, ga, gb, e, gc)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	aI = ag
	aJ = ag
	aK = 1070
	goto z
bB:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bF
	}
	f3 = m.G15
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, dk, f4)
	a = m.M
	if f5 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dl = Fn6301(m, bd)
	a = m.M
	if dl == 0 {
		goto ab
	}
	s = dl
	goto ao
bC:
	f9 = m.Env.PyObject_GetAttr(m, s, dm)
	a = m.M
	K = f9
	goto bD
bE:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto as
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aE == 0 {
		goto E
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dy {
		goto E
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz
	if dz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dA {
		goto at
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dB
	if dB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dC
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == dC {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	dF = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = G
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dG
	if aG == dG {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if g == 0 {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto c
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto c
	}
	goto ac
bo:
	gg = m.Env.PyObject_GetAttr(m, c, dN)
	a = m.M
	i = gg
	goto bp
bq:
	gh = m.G12
	if i == gh {
		goto au
	}
	gi = m.G11
	if i == gi {
		goto au
	}
	gj = m.G5
	if i != gj {
		goto bG
	}
au:
	gk = m.G12
	dR = base.B2i32(i == gk)
bH:
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	if dR == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dU + 1
bI:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, gm, b+64, int32(-2147483647), be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto aw
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if ah != 0 {
		goto bJ
	}
	t = be
	u = 1073
	goto a
bG:
	aH = 0
	dQ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dQ < aH {
		j = aH
		k = aH
		l = aH
		n = dP
		goto b
	}
	dR = dQ
	goto bH
j:
	dZ = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		U = dZ
		N = b
		goto k
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0 + 1
	U = d1
	N = b
	goto k
bJ:
	dX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dX {
		goto j
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dY
	if dY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto j
}
func Fn10130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, eQ, b, aK, aa, aL, bs, aM, bt, aN, bu, aO, bv, aP, bw, eR int32
	var eS, aQ, bx, aR, aS, aT, by, bz, bA, aU, aV, eT, bB, bC, eU, eV int32
	var aW, bD, aX, bE, eW, bF, eX, eY, bG, eZ, bH, e0, bI, ab, bJ, e1 int32
	var bK, e2, bL, ac, e3, e4, bM, e5, e6, bN, aY, aZ, bO, e7, bP, bQ int32
	var a0, E, F, e8, e9, fa, fb, bR, a1, a2, bS, bT, ad, bU, bV, bW int32
	var ae, bX, a3, bY, a4, a5, bZ, a6, b0, fc, b1, fd, b2, a7, fe, b3 int32
	var ff, b4, a8, fg, b5, fh, fi, G, H, b6, h, a9, fj, b7, fk, b8 int32
	var fl, O, fm, b9, ca, fn, fo, fp, fq, y, fr, cb, cc, z, fs, cd int32
	var ce, ft, fu, cf, c, cg, fv, ch, ci, A, ba, cj, ck, bb, fw, u int32
	var bc, fx, af, bd, cl, cm, cn, co, P, cp, cq, cr, be, fy, ag, cs int32
	var ct, cu, cv, ah, cw, cx, bf, cy, cz, Q, fz, bg, B, fA, cA, bh int32
	var cB, bi, cC, fB, ai, e, f, fC, cD, fD, cE, fE, fF, I, cF, cG int32
	var fG, fH, cH, fI, cI, fJ, fK, i, cJ, cK, fL, fM, cL, cM, bj, cN int32
	var cO, cP, cQ, cR, fN, bk, fO, R, cS, cT, fP, fQ, fR, bl, v, fS int32
	var fT, aj, bm, cU, cV, cW, cX, S, cY, C, cZ, fU, w, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, g, fV, c9, fW, da, fX, fY, d, fZ, f0 int32
	var db, ak, dc, f1, f2, f3, f4, dd, al, de, df, dg, dh, di, dj, am int32
	var f5, f6, bn, dk, dl, T, an, ao, ap, bo, dm, dn, bp, aq, U, do int32
	var ar, dp, dq, dr, ds, dt, du, f7, dv, f8, dw, f9, ga, gb, dx, gc int32
	var gd, ge, gf, J, dy, dz, dA, dB, bq, dC, k, l, n, dD, as, dE int32
	var dF, o, x, V, dG, at, dH, dI, dJ, dK, dL, dM, K, p, L, N int32
	var gg, dN, gh, gi, gj, dO, gk, gl, gm, gn, j, dP, dQ, dR, dS, gp int32
	var gq, gr, gs, gt, br, dT, dU, gu, au, D, dV, av, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, aw, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, q, r, ax, el, em, en, eo, W, ay, ep int32
	var eq, er, s, t, es, et, az, eu, ev, aA, ew, ex, aB, ey, ez, aC int32
	var eA, eB, aD, eC, eD, X, aE, gv, gw, gx, aF, eE, eF, aG, eG, eH int32
	var aH, eI, eJ, aI, eK, eL, aJ, eM, eN, eO, Y int32
	var eP, gy, gz, gA int64
	_, _, _ = fm, fp, gx
	Z = 0
	eQ = m.G0
	b = eQ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eP
	aK = m.G1
	gy = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gA
	if l3 == Z {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 35679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 24961
	fm = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	b9 = O + 7248
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	if l2 < 2 {
		goto aF
	}
	ca = 5
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	fn = m.G10
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, O+94797, b)
	a = m.M
h:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eH
	if eH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH == 0 {
		goto n
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eI {
		goto n
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eJ
	if eJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
n:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI == 0 {
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eK {
		goto o
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eL
	if eL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto p
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eM {
		goto p
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eN
	if eN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
p:
	eO = m.G1
	Fn10076(m, eO+35469, 160, eO+4010)
	a = m.M
	Y = 0
i:
	m.G0 = b + 128
	return Y
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF == 0 {
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eE {
		goto h
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eF
	if eF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 35679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 24961
	gv = m.G10
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, aE+94797, b+32)
	a = m.M
	goto g
aH:
	X = F + 2
	goto b
aI:
	X = F + 3
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	if y != 0 {
		goto aJ
	}
	W = 0
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ay == 0 {
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ep {
		goto q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eq
	if eq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
q:
	er = m.G1
	Fn10076(m, er+35469, 168, er+4010)
	a = m.M
	s = 0
	t = W
c:
	if t == 0 {
		goto r
	}
	es = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < es {
		goto r
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = et
	if et != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if az == 0 {
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eu {
		goto s
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ev
	if ev != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto t
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ew {
		goto t
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ex
	if ex != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto u
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ey {
		goto u
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez
	if ez != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto v
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		goto v
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == 0 {
		Y = s
		goto i
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eC {
		Y = s
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eD
	if eD != 0 {
		Y = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	Y = s
	goto i
aK:
	fq = m.Env.PyObject_GetAttr(m, h, b7)
	a = m.M
	y = fq
	goto V
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	fj = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[147])))
	fk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if b8 == a9 {
		goto aK
	}
	fl = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, h, b7)
	a = m.M
	y = fl
	goto V
P:
	a1 = 1
	switch l2 + -2 {
	case 0:
		a3 = Z
		bY = a1
		a4 = 0
		goto W
	case 1:
		bV = Z
		bW = a1
		goto X
	case 2:
		bT = a1
		goto Y
	case 3:
		goto aL
	default:
		goto aC
	}
Q:
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+87)))
	if eS&4 == 0 {
		goto aM
	}
	aQ = l2 << 2
	bx = l1 + aQ
	aR = b + 64 + aQ
	aS = 0
aN:
	aT = aS << 2
	by = *(*int32)(unsafe.Add(a, uint32(l3+16+aT)))
	bz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bz == 0 {
		goto aO
	}
	bA = bz
	aU = aR + 4
	aV = b + 96 + aQ
aP:
	eT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if eT == by {
		goto aQ
	}
	bB = 4
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bC != 0 {
		bA = bC
		aU = aU + bB
		aV = aV + bB
		goto aP
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eU = m.G1
	eV = Fn10123(m, by, b+64, aR, b+124, eU+35679)
	a = m.M
	switch eV + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto aR
	}
Z:
	bF = aS + 1
	if bF != aa {
		aS = bF
		goto aN
	}
aS:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bG != 0 {
		ab = bG
		goto aT
	}
	eZ = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < bH {
		goto aU
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = bH + 1
aU:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	ab = bI
aT:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bJ != 0 {
		ac = bJ
		goto aV
	}
	e1 = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < bK {
		goto aW
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = bK + 1
aW:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	ac = bL
aV:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e3 != 0 {
		goto aX
	}
	e4 = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < bM {
		goto aY
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = bM + 1
aY:
	e6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e6
aX:
	if 1 < l2 {
		G = ac
		H = ab
		goto d
	}
	bN = (2 - l2) & 3
	if bN == 0 {
		a0 = l2
		goto aZ
	}
	aY = b + 96 + l2<<2
	aZ = l2
	bO = bN
a0:
	e7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if e7 == 0 {
		X = aZ
		goto b
	}
	bP = aZ + 1
	bQ = bO + -1
	if bQ != 0 {
		aY = aY + 4
		aZ = bP
		bO = bQ
		goto a0
	}
	a0 = bP
aZ:
	if uint32(l2+1) < 3 {
		G = ac
		H = ab
		goto d
	}
	E = b + 96 + a0<<2
	F = a0
a1:
	e8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if e8 == 0 {
		X = F
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if e9 != 0 {
		goto a2
	}
	X = F + 1
	goto b
R:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bw {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bw + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	goto Q
S:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bv {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bv + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	goto R
T:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bu {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bu + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	goto S
U:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bt {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bt + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	goto T
aB:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bs + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	goto U
aM:
	eX = m.G1
	eY = Fn10124(m, l3, b+64, b+96, l2, aa, eX+35679, 1)
	a = m.M
	if eY < 0 {
		goto g
	}
	goto aS
aR:
	aX = *(*int32)(unsafe.Add(a, uint32(bx+aT)))
	bE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bE + 1
a8:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+eW<<2))) = aX
	goto Z
aQ:
	aW = *(*int32)(unsafe.Add(a, uint32(bx+aT)))
	bD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bD {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bD + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	goto Z
a2:
	fa = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if fa == 0 {
		goto aH
	}
	fb = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if fb == 0 {
		goto aI
	}
	bR = F + 4
	if bR != 2 {
		E = E + 16
		F = bR
		goto a1
	}
	G = ac
	H = ab
	goto d
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bZ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bZ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b0 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	if a4 != 0 {
		a7 = a4
		goto bc
	}
	fc = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < b1 {
		goto bd
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = b1 + 1
bd:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	a7 = b2
bc:
	if a3 != 0 {
		a8 = a3
		goto be
	}
	fe = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < b3 {
		goto bf
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = b3 + 1
bf:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	a8 = b4
be:
	if bY == 0 {
		G = a8
		H = a7
		goto d
	}
	fg = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < b5 {
		goto bg
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = b5 + 1
bg:
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fi
	G = a8
	H = a7
	goto d
X:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bX {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bX + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	a3 = bV
	bY = bW
	a4 = ae
	goto W
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	bV = ad
	bW = bT
	goto X
aL:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bS + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	bT = 0
	goto Y
aD:
	b9 = O + 7675
	goto aE
aF:
	ca = 2
	goto aG
aJ:
	fr = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[148])))
	z = m.Env.X_PyType_Lookup(m, cb, cc)
	a = m.M
	if z == 0 {
		goto bk
	}
	fs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fs)+136))
	if cd != 0 {
		goto bl
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		c = z
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ce + 1
	c = z
aa:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	fv = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[149])))
	A = m.Env.X_PyType_Lookup(m, ch, ci)
	a = m.M
	if A == cg {
		goto bm
	}
	ba = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)+136))
	if cj != 0 {
		goto bn
	}
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		u = A
		bc = ba
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ck + 1
	u = A
	bc = ba
ab:
	fx = m.G21
	if bc == fx {
		goto bo
	}
	P = u
	cp = 0
	cq = b + 68
	cr = -2147483648
bp:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	fy = Fn10068(m, P, cq, cr, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fy
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == be {
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cs {
		goto w
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ct
	if ct != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto ad
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cy = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ae:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	bg = fz
bq:
	B = *(*int32)(unsafe.Add(a, uint32(bg)))
	if B == 0 {
		goto br
	}
	fA = m.G5
	if B != fA {
		goto bs
	}
br:
	cA = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if cA != 0 {
		bg = cA
		goto bq
	}
	bh = 0
	ai = bh
	e = bh
	f = bh
bt:
	fC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[150])))
	fD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cE == 0 {
		goto bu
	}
	fE = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, h, cD)
	a = m.M
	I = fE
bv:
	if I != 0 {
		goto bw
	}
	bq = 169
af:
	dC = 0
	k = dC
	l = dC
	n = bq
a:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dD
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as == dD {
		o = k
		x = l
		V = n
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		o = k
		x = l
		V = n
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dF
	if dF != 0 {
		o = k
		x = l
		V = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	o = k
	x = l
	V = n
k:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dG
	at = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if at == dG {
		goto y
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dI
	if dI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
y:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dJ
	if x == dJ {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	dM = m.G1
	Fn10076(m, dM+35469, V, dM+4010)
	a = m.M
	Fn10131(m, Q, b+124, b+120, b+116)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		D = p
		goto A
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(gg)+64))
	if dN != 0 {
		goto bx
	}
	gh = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	j = gh
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dR {
		goto ai
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dS
	if dS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	if j == 0 {
		D = p
		goto A
	}
	gp = m.G12
	if j == gp {
		goto aj
	}
	gq = m.G11
	if j == gq {
		goto aj
	}
	gr = m.G5
	if j != gr {
		goto by
	}
aj:
	gs = m.G12
	br = base.B2i32(j == gs)
bz:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	if br < 0 {
		D = p
		goto A
	}
	if br != 0 {
		goto bA
	}
	gu = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10132(m, gu, K, p, L)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	D = au
A:
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	av = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = ai
	if av == 0 {
		goto B
	}
	dW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dW {
		goto B
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dX
	if dX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if e == 0 {
		q = D
		r = o
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d0 {
		q = D
		r = o
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d1
	if d1 != 0 {
		q = D
		r = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = D
	r = o
e:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ax == 0 {
		goto D
	}
	el = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < el {
		goto D
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = em
	if em != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	if q == 0 {
		W = r
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < en {
		W = r
		goto j
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eo
	if eo != 0 {
		W = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	W = r
	goto j
al:
	do = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = ai
	if ar == 0 {
		goto E
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto E
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto F
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if e == 0 {
		goto G
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		goto G
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	f7 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[151])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(f8)+64))
	if dw != 0 {
		goto bB
	}
	f9 = m.Env.PyObject_Call(m, c, dv, int32(0))
	a = m.M
	J = f9
am:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if J != 0 {
		goto bC
	}
	q = 0
	r = U
	goto e
ao:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	o = bp
	x = bp
	V = 172
	goto k
ap:
	bo = 0
	dm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dm {
		k = ao
		l = bo
		n = ap
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dn
	if dn != 0 {
		k = ao
		l = bo
		n = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	k = ao
	l = bo
	n = ap
	goto a
aq:
	an = d
	ao = g
	ap = 173
	goto ap
f:
	q = T
	r = 0
	goto e
bl:
	cf = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, z, y, cb)
	a = m.M
	if cf != 0 {
		c = cf
		goto aa
	}
	T = 0
	goto f
bk:
	ft = m.G4
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	m.Env.PyErr_SetObject(m, fu, cc)
	a = m.M
	T = 0
	goto f
x:
	bn = 0
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		T = bn
		goto f
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		T = bn
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	T = bn
	goto f
bm:
	f5 = m.G4
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetObject(m, f6, ci)
	a = m.M
	goto x
bn:
	bb = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, A, y, ch)
	a = m.M
	if bb == 0 {
		goto x
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	u = bb
	bc = fw
	goto ab
bo:
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	bd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cl + 1
bD:
	cm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cm {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cm + 1
bE:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto ar
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	P = bd
	cp = af
	cq = b + 64
	cr = 1
	goto bp
bs:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cB + 1
bF:
	bi = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cC {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cC + 1
bG:
	fB = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	ai = B
	e = fB
	f = bi
	goto bt
bu:
	fF = m.Env.PyObject_GetAttr(m, h, cD)
	a = m.M
	I = fF
	goto bv
bw:
	cF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cF {
		goto as
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cG
	if cG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fG = m.G5
	if I == fG {
		goto bH
	}
	fH = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[150])))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cI == 0 {
		goto bI
	}
	fJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, h, cH)
	a = m.M
	i = fJ
bJ:
	cJ = 170
	if i == 0 {
		bq = cJ
		goto af
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cK + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cL = m.Env.PyObject_VectorcallMethod(m, fM, b+64, int32(-2147483644), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	if cM < 1073741824 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
H:
	if cL == 0 {
		bq = cJ
		goto af
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	aq = cL
	U = cQ
	goto al
bH:
	cR = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[153])))
	bk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[154])))
	fO = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bk, fO)
	a = m.M
	if R == 0 {
		goto bM
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cS + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	v = R
bO:
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fT = m.G21
	if fS == fT {
		goto bP
	}
	S = v
	cY = -2147483647
	C = 0
	cZ = b + 64 | 4
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	fU = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	if w != 0 {
		goto bR
	}
	k = 0
	l = C
	n = 172
	goto a
bI:
	fK = m.Env.PyObject_GetAttr(m, h, cH)
	a = m.M
	i = fK
	goto bJ
bL:
	bj = cM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cO = bj
bT:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cP
	if cP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto H
bS:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto H
	}
	cO = cN
	goto bT
bM:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto at
	}
	fP = m.G15
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_GivenExceptionMatches(m, cT, fQ)
	a = m.M
	if fR != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ao
at:
	bl = Fn10078(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	if bl == 0 {
		goto ao
	}
	v = bl
	goto bO
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bP:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cU + 1
bV:
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cV + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto au
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	S = aj
	cY = 2
	C = bm
	cZ = b + 64
	goto bQ
bR:
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c0 + 1
bX:
	c1 = m.Env.PyObject_Vectorcall(m, S, cZ, cY, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	if C == 0 {
		goto I
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	c4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c4 {
		goto av
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c5
	if c5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto aw
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c7
	if c7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c8
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c1 == c8 {
		goto bY
	}
	fV = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[156])))
	fW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if da == 0 {
		goto bZ
	}
	fX = m.T0[da].(func(*base.Module, int32, int32) int32)(m, h, c9)
	a = m.M
	d = fX
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d != 0 {
		goto b1
	}
	k = g
	l = 0
	n = 173
	goto a
bY:
	dj = 172
	am = 0
	if g == am {
		k = am
		l = am
		n = dj
		goto a
	}
	an = g
	ao = am
	ap = dj
	goto ap
bZ:
	fY = m.Env.PyObject_GetAttr(m, h, c9)
	a = m.M
	d = fY
	goto b0
b1:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f0 = m.G30
	if fZ != f0 {
		goto b2
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if db <= ak {
		goto ax
	}
	if ak <= db>>1 {
		goto ax
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dc + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f1+ak<<2))) = g
l:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto ay
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = di + 1
b4:
	aq = g
	U = g
	goto al
b2:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dd = 0
	al = m.Env.PyObject_VectorcallMethod(m, f4, b+64, int32(-2147483646), dd)
	a = m.M
	if al == dd {
		goto aq
	}
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < de {
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = df
	if df != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto l
ax:
	f2 = m.Env.PyList_Append(m, d, g)
	a = m.M
	if 0 <= f2 {
		goto l
	}
	goto aq
bB:
	ga = m.G1
	gb = m.Env.Py_EnterRecursiveCall(m, ga+12646)
	a = m.M
	if gb != 0 {
		goto az
	}
	dx = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, c, dv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dx != 0 {
		J = dx
		goto am
	}
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc != 0 {
		goto az
	}
	gd = m.G1
	ge = m.G14
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	m.Env.PyErr_SetString(m, gf, gd+45831)
	a = m.M
az:
	J = 0
	goto am
bC:
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dA {
		s = aq
		t = U
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	if dB != 0 {
		s = aq
		t = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	s = aq
	t = U
	goto c
bA:
	if K == 0 {
		goto J
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d2 {
		goto J
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d3
	if d3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d4
	if p == d4 {
		goto K
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto K
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	if d6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	if L == d7 {
		goto L
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto L
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	ea = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ai
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	if aw == eb {
		goto M
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ec {
		goto M
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ed
	if ed != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		goto N
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ef
	if ef != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eg {
		goto O
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eh
	if eh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	ei = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ej {
		s = ei
		t = o
		goto c
	}
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(ek))) = ej + 1
	s = ek
	t = o
	goto c
bx:
	gi = m.G1
	gj = m.Env.Py_EnterRecursiveCall(m, gi+12646)
	a = m.M
	if gj != 0 {
		goto aA
	}
	dO = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dO != 0 {
		j = dO
		goto ag
	}
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk != 0 {
		goto aA
	}
	gl = m.G1
	gm = m.G14
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	m.Env.PyErr_SetString(m, gn, gl+45831)
	a = m.M
aA:
	j = 0
	goto ag
by:
	gt = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	br = gt
	goto bz
}
func Fn11144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f9, b, cc, ga, bu, bv, cd, bw, ce, gb, gc, cf, gd, cg, ge, ch int32
	var bx, gf, aQ, gg, gh, gi, aR, ci, cj, aS, ck, by, bz, cl, gj, cm int32
	var gk, cn, p, s, R, E, S, gl, co, cp, cq, gm, gn, gp, aT, cr int32
	var cs, ct, gq, cu, gr, cv, gs, gt, cw, cx, cy, cz, gu, cA, cB, cC int32
	var cD, aU, cE, i, cF, gv, bA, gw, aa, cG, cH, gx, gy, gz, cI, j int32
	var gA, bB, cJ, gB, ab, bC, cK, bD, cL, cM, cN, cO, ac, cP, bE, bF int32
	var bG, gC, gD, bH, cQ, gE, gF, gG, gH, bI, cR, gI, gJ, ad, cS, aV int32
	var ae, cT, cU, cV, cW, cX, gK, bJ, gL, af, cY, cZ, gM, gN, gO, c0 int32
	var t, gP, c1, gQ, c2, gR, gS, q, aW, c3, c4, c5, gT, bK, gU, ag int32
	var c6, c7, gV, gW, gX, c8, T, gY, gZ, bL, bM, c9, da, db, dc, U int32
	var ah, dd, de, g0, g1, aX, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, g2, g3, dr, ds, aY, g4, dt, h, du, bN, dv, dw, f, g int32
	var k, g5, g6, dx, g7, bO, dy, bP, dz, bQ, dA, bR, dB, dC, g8, g9 int32
	var ha, dD, dE, dF, dG, dH, dI, dJ, c, z, dK, hb, hc, dL, dM, aZ int32
	var dN, hd, dO, bS, dP, dQ, ai, he, hf, hg, hh, bT, dR, dS, dT, hi int32
	var hj, hk, a0, dU, bU, dV, bV, dW, dX, aj, ak, dY, dZ, d0, n, d1 int32
	var d2, hl, bW, F, al, hm, hn, d3, d4, d5, d6, d7, e, d, d8, d9 int32
	var ea, eb, ec, ho, bX, hp, am, ed, ee, hq, hr, hs, ef, u, ht, hu int32
	var bY, bZ, eg, eh, ei, ej, an, ek, V, el, r, em, en, eo, ep, a1 int32
	var eq, hv, hw, hx, hy, er, es, et, eu, ev, hz, ew, hA, ex, hB, hC int32
	var G, ey, ez, eA, eB, eC, eD, hD, b0, hE, ao, eE, eF, hF, hG, hH int32
	var eG, v, hI, eH, hJ, eI, hK, hL, w, eJ, eK, eL, hM, hN, b1, b2 int32
	var eM, eN, eO, eP, ap, eQ, W, eR, hO, hP, a2, eS, eT, eU, eV, eW int32
	var eX, hQ, eY, hR, eZ, hS, hT, H, e0, e1, hU, e2, e3, e4, hV, b3 int32
	var hW, aq, e5, e6, hX, hY, hZ, e7, x, h0, e8, h1, e9, h2, h3, y int32
	var fa, fb, fc, h4, h5, b4, b5, fd, fe, ff, fg, ar, fh, X, fi, h6 int32
	var h7, a3, fj, fk, fl, fm, fn, fo, b6, fp, fq, b7, b8, fr, fs, ft int32
	var fu, fv, b9, A, B, C, D, fw, fx, fy, h8, fz, fA, h9, ia, ib int32
	var as, at, au, av, ca, Y, Z, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, a4, aw, a5, a6, a7, a8, a9, fL, fM, cb, I, J, K, L, N int32
	var O, P, fN, fO, ax, ay, az, aA, aB, aC, ba, bb, bc, bd, be, bf int32
	var fP, fQ, aD, aE, aF, aG, aH, aI, aJ, bg, bh, bi, bj, bk, bl, bm int32
	var fR, fS, bn, bo, bp, bq, br, Q, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var aK, aL, aM, aN, f1, f2, f3, f4, l, o, bs, f5, f6, bt, f7, f8 int32
	var aO, aP int32
	var ic int64
	_, _, _, _, _, _ = gi, gl, gp, hh, hk, ib
	f9 = m.G0
	b = f9 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cc = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ga
	ic = *(*int64)(unsafe.Add(a, uint32(cc)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ic
	if l3 == 0 {
		goto E
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu < 0 {
		goto p
	}
	if bu == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 74495
	gl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aL
	}
	co = S + 7248
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	if l2 < 1 {
		goto aN
	}
	cp = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	if l2 < 1 {
		goto aP
	}
	cq = S + 24961
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	gm = m.G10
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, S+94797, b)
	a = m.M
g:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cr {
		goto q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cs
	if cs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	ct = m.G1
	Fn11033(m, ct+73240, 245, ct+2830)
	a = m.M
	aO = b
	aP = 0
h:
	m.G0 = aO + 128
	return aP
a:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if bs == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
r:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if bt == 0 {
		aO = l
		aP = o
		goto h
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f7 {
		aO = l
		aP = o
		goto h
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f8
	if f8 != 0 {
		aO = l
		aP = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aO = l
	aP = o
	goto h
H:
	if aN == 0 {
		goto s
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f1 {
		goto s
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f2
	if f2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
s:
	if aK == 0 {
		l = aL
		o = aM
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f3 {
		l = aL
		o = aM
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f4
	if f4 != 0 {
		l = aL
		o = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	l = aL
	o = aM
	goto a
I:
	f0 = m.G1
	Fn11033(m, f0+73240, fY, f0+2830)
	a = m.M
	aK = fV
	aL = fW
	aM = fX
	aN = fZ
	goto H
i:
	if Q == 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fT {
		goto t
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fU
	if fU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	fV = bn
	fW = bo
	fX = bq
	fY = br
	fZ = bp
	goto I
J:
	fR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fR {
		bn = bg
		bo = bi
		bp = bj
		bq = bk
		br = bl
		Q = bm
		goto i
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fS
	if fS != 0 {
		bn = bg
		bo = bi
		bp = bj
		bq = bk
		br = bl
		Q = bm
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	bn = bg
	bo = bi
	bp = bj
	bq = bk
	br = bl
	Q = bm
	goto i
j:
	if aE == 0 {
		bn = aD
		bo = aF
		bp = aG
		bq = aH
		br = aI
		Q = aJ
		goto i
	}
	bg = aD
	bh = aE
	bi = aF
	bj = aG
	bk = aH
	bl = aI
	bm = aJ
	goto J
K:
	fP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fP {
		aD = ba
		aE = bb
		aF = b
		aG = bc
		aH = R
		aI = bd
		aJ = bf
		goto j
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fQ
	if fQ != 0 {
		aD = ba
		aE = bb
		aF = b
		aG = bc
		aH = R
		aI = bd
		aJ = bf
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aD = ba
	aE = bb
	aF = b
	aG = bc
	aH = R
	aI = bd
	aJ = bf
	goto j
k:
	if aB == 0 {
		aD = ax
		aE = ay
		aF = b
		aG = az
		aH = R
		aI = aA
		aJ = aC
		goto j
	}
	ba = ax
	bb = ay
	bc = az
	bd = aA
	be = aB
	bf = aC
	goto K
e:
	fN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fN {
		ax = I
		ay = J
		az = K
		aA = L
		aB = O
		aC = P
		goto k
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fO
	if fO != 0 {
		ax = I
		ay = J
		az = K
		aA = L
		aB = O
		aC = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ax = I
	ay = J
	az = K
	aA = L
	aB = O
	aC = P
	goto k
u:
	fL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fL {
		goto L
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fM
	if fM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
L:
	cb = 0
	if a7 == cb {
		ax = a4
		ay = cb
		az = a5
		aA = a6
		aB = a8
		aC = a9
		goto k
	}
	I = a4
	J = cb
	K = a5
	L = a6
	N = a7
	O = a8
	P = a9
	goto e
M:
	fK = 0
	a4 = fF
	aw = fG
	a5 = fH
	a6 = fI
	a7 = fJ
	a8 = fK
	a9 = fK
	goto u
N:
	fE = 0
	fF = fE
	fG = fB
	fH = fC
	fI = fD
	fJ = fE
	goto M
O:
	fB = i
	fC = 0
	fD = 252
	goto N
d:
	fV = 0
	fW = b
	fX = R
	fY = Y
	fZ = Z
	goto I
aR:
	gq = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[160])))
	gr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gr)+76))
	if cv == 0 {
		goto aS
	}
	gs = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, s, cu, E)
	a = m.M
	cw = gs
aT:
	cx = 0
	if cx <= cw {
		goto aU
	}
	fB = E
	fC = cx
	fD = 249
	goto N
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = 0
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto aR
	}
	Y = 249
	Z = 0
	goto d
E:
	switch l2 + -1 {
	case 0:
		by = 0
		goto P
	case 1:
		goto aV
	default:
		goto aK
	}
p:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ci {
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj
	if cj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto g
F:
	gb = m.G1
	gc = Fn11118(m, l3, l1+l2<<2, b+112, b+104, l2, bu, gb+74495)
	a = m.M
	if gc < 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cf != 0 {
		bx = cf
		goto aW
	}
	gd = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < cg {
		goto aX
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = cg + 1
aX:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	bx = ch
aW:
	if l2 != 0 {
		p = bx
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if gf != 0 {
		p = bx
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ + 95378
	gg = m.G10
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, aQ+94797, b+80)
	a = m.M
	goto p
G:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ce + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	goto F
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cd {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cd + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	goto G
P:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cl + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	if by != 0 {
		p = by
		goto l
	}
	gj = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < cm {
		goto a1
	}
	gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(gk))) = cm + 1
a1:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cn
	p = cn
	goto l
aV:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ck {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ck + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	by = aS
	goto P
aL:
	co = S + 7675
	goto aM
aN:
	cp = 1
	goto aO
aP:
	cq = S + 95378
	goto aQ
aS:
	gt = m.Env.PyObject_SetAttr(m, s, cu, E)
	a = m.M
	cw = gt
	goto aT
aU:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto Q
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	gu = m.G5
	if p != gu {
		goto a3
	}
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		l = b
		o = cA
		goto a
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	l = b
	o = cC
	goto a
a3:
	cD = 252
	aU = 0
	cE = m.Env.PyObject_Size(m, p)
	a = m.M
	if cE == -1 {
		Y = cD
		Z = aU
		goto d
	}
	i = m.Env.PyLong_FromSsize_t(m, cE)
	a = m.M
	if i == 0 {
		Y = cD
		Z = aU
		goto d
	}
	cF = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[161])))
	bA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[162])))
	gw = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bA, gw)
	a = m.M
	if aa == 0 {
		goto a4
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		j = aa
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG + 1
	j = aa
R:
	gA = m.G5
	if i == gA {
		goto S
	}
	bB = 0
	if i == j {
		ae = bB
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gB = m.G34
	if cJ != gB {
		goto a5
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ab != bC {
		goto a6
	}
	ac = int32(uint32(ab) >> 3)
a7:
	if ac == 0 {
		ae = bB
		goto m
	}
	if ac == 1 {
		goto a8
	}
	cP = ac<<2 + 8
	bE = i + cP
	bF = ac
	bG = j + cP
a9:
	gC = *(*int32)(unsafe.Add(a, uint32(bE)))
	gD = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = gC - gD
	if uint32(bF) < 2 {
		ad = bH
		goto T
	}
	cQ = -4
	if bH == 0 {
		bE = bE + cQ
		bF = bF + -1
		bG = bG + cQ
		goto a9
	}
	ad = bH
T:
	if ad == 0 {
		ae = bB
		goto m
	}
	if ab&2 != 0 {
		goto ba
	}
	cS = ad
bb:
	aV = cS
v:
	ae = base.B2i32(0 < aV)
m:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if ae == 0 {
		goto bc
	}
	cX = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[161])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[163])))
	gL = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bJ, gL)
	a = m.M
	if af == 0 {
		goto bd
	}
	cY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cY {
		t = af
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cY + 1
	t = af
W:
	gP = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[164])))
	gQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c2 == 0 {
		goto be
	}
	gR = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, t, c1)
	a = m.M
	q = gR
bf:
	if q != 0 {
		goto bg
	}
	aW = 0
	ba = aW
	bb = aW
	bc = aW
	bd = 253
	be = t
	bf = aW
	goto K
a4:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bh
	}
	gx = m.G15
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, cH, gy)
	a = m.M
	if gz == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cI = Fn11036(m, bA)
	a = m.M
	if cI == 0 {
		goto O
	}
	j = cI
	goto R
a8:
	gI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = gI - gJ
	goto T
X:
	cR = 0
	if cR <= bI {
		ae = bI
		goto m
	}
	fF = 0
	fG = i
	fH = cR
	fI = 252
	fJ = j
	goto M
S:
	gG = m.Env.PyObject_RichCompare(m, i, j, int32(4))
	a = m.M
	gH = Fn11146(m, gG)
	a = m.M
	bI = gH
	goto X
a5:
	gE = m.G33
	if cJ != gE {
		goto S
	}
	gF = Fn11145(m, i, j)
	a = m.M
	bI = gF
	goto X
a6:
	cK = 3
	bD = ab & cK
	cL = bC & cK
	if !(uint32(bD) <= uint32(cL)) {
		aV = -1
		goto v
	}
	if !(uint32(cL) <= uint32(bD)) {
		aV = 1
		goto v
	}
	cM = 3
	cN = int32(uint32(ab) >> (uint(cM) % 32))
	cO = (cN - int32(uint32(bC)>>(uint(cM)%32))) * (1 - bD)
	if cO != 0 {
		aV = cO
		goto v
	}
	ac = cN
	goto a7
ba:
	cS = 0 - ad
	goto bb
Y:
	Y = 253
	Z = aU
	goto d
Z:
	ca = 0
	bg = ca
	bh = q
	bi = b
	bj = ca
	bk = R
	bl = 255
	bm = ca
	goto J
bc:
	dq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g2 = m.G30
	if dq == g2 {
		goto bi
	}
	g3 = m.G31
	if dq != g3 {
		goto bj
	}
bi:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dr {
		ds = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dr + 1
	ds = 0
bk:
	h = p
	du = 0
	bN = ds
bl:
	dv = b + 116
	dw = 0
	f = dw
	g = dw
	k = du
c:
	if bN != 0 {
		goto bm
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g6 = m.G30
	dx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g5 != g6 {
		goto bn
	}
	if dx <= k {
		goto n
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(g7+k<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(bO)))
	if dy < 1073741824 {
		bQ = bO
		dA = dy
		goto aa
	}
	bR = bO
ab:
	c = bR
	z = k + 1
bo:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hb = m.G31
	if dK == hb {
		goto bp
	}
	hc = m.G30
	if dK != hc {
		goto bq
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dL != 2 {
		ai = dL
		goto ac
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dN {
		dO = dM
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dN + 1
	hd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dO = hd
br:
	bS = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dP <= 1073741823 {
		bV = bS
		dW = aZ
		dX = dP
		goto ad
	}
	aj = bS
	ak = aZ
ae:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		e = aj
		d = ak
		goto o
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ == 0 {
		d5 = c
		d6 = aj
		d7 = ak
		goto af
	}
	e = aj
	d = ak
o:
	if g == 0 {
		goto w
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		goto w
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	ec = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[161])))
	bX = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[165])))
	hp = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bX, hp)
	a = m.M
	if am == 0 {
		goto bs
	}
	ed = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ed {
		u = am
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ed + 1
	u = am
ag:
	ht = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hu = m.G21
	if ht == hu {
		goto bt
	}
	an = u
	ek = -2147483646
	V = 0
	el = dv
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	r = Fn11022(m, an, el, ek)
	a = m.M
	if V == 0 {
		goto y
	}
	em = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < em {
		goto y
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = en
	if en != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	eo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eo {
		goto ah
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ep
	if ep != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	a1 = 0
	eq = 260
	if r == a1 {
		fu = eq
		goto ai
	}
	hv = m.G12
	if r == hv {
		goto aj
	}
	hw = m.G11
	if r == hw {
		goto aj
	}
	hx = m.G5
	if r != hx {
		goto bv
	}
aj:
	hy = m.G12
	et = base.B2i32(r == hy)
bw:
	eu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eu {
		goto ak
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ev
	if ev != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	if et == 0 {
		goto bx
	}
	hz = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[160])))
	hA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if ex == 0 {
		goto by
	}
	hB = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, s, ew)
	a = m.M
	G = hB
bz:
	ey = 261
	if G == 0 {
		fu = ey
		goto ai
	}
	ez = 0
	eA = m.Env.PySequence_Contains(m, G, d)
	a = m.M
	if eA < ez {
		fr = G
		fs = ey
		ft = ez
		goto al
	}
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eB {
		goto am
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eC
	if eC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	if eA != 1 {
		goto bA
	}
	eD = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[161])))
	b0 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[163])))
	hE = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hD, b0, hE)
	a = m.M
	if ao == 0 {
		goto bB
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eE {
		v = ao
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eE + 1
	v = ao
an:
	hI = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[164])))
	hJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if eI == 0 {
		goto bC
	}
	hK = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, v, eH)
	a = m.M
	w = hK
bD:
	if w != 0 {
		goto bE
	}
	eJ = 0
	a4 = e
	aw = v
	a5 = d
	a6 = 262
	a7 = h
	a8 = eJ
	a9 = eJ
	goto u
bd:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bF
	}
	gM = m.G15
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, cZ, gN)
	a = m.M
	if gO == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	c0 = Fn11036(m, bJ)
	a = m.M
	if c0 == 0 {
		goto Y
	}
	t = c0
	goto W
be:
	gS = m.Env.PyObject_GetAttr(m, t, c1)
	a = m.M
	q = gS
	goto bf
bg:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	c5 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[161])))
	bK = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[162])))
	gU = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bK, gU)
	a = m.M
	if ag == 0 {
		goto bG
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		T = ag
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6 + 1
	T = ag
ap:
	gY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gZ = m.G21
	if gY == gZ {
		goto bH
	}
	U = 0
	ah = q
	dd = b + 116
	de = -2147483646
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g1
	aX = Fn11022(m, ah, dd, de)
	a = m.M
	if U == 0 {
		goto z
	}
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto z
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dg
	if dg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto aq
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = di
	if di != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ar:
	if aX != 0 {
		goto bJ
	}
	Y = 253
	Z = 0
	goto d
bG:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bK
	}
	gV = m.G15
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, c7, gW)
	a = m.M
	if gX == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	c8 = Fn11036(m, bK)
	a = m.M
	if c8 == 0 {
		goto Z
	}
	T = c8
	goto ap
bH:
	bL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c9 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c9 + 1
bL:
	da = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < da {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = da + 1
bM:
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	U = bM
	ah = bL
	dd = b + 112
	de = 3
	goto bI
bJ:
	dl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dl {
		goto at
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dm
	if dm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
at:
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		l = b
		o = dn
		goto a
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	l = b
	o = dp
	goto a
bN:
	av = 0
	I = av
	J = av
	K = av
	L = 259
	N = aY
	O = av
	P = av
	goto e
bj:
	aY = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aY == 0 {
		Y = 259
		Z = aU
		goto d
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(g4)+112))
	if dt == 0 {
		goto bN
	}
	h = aY
	du = -1
	bN = dt
	goto bl
f:
	I = f
	J = as
	K = g
	L = at
	N = h
	O = 0
	P = au
	goto e
au:
	fx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fx {
		goto av
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fy
	if fy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	h8 = Fn11148(m)
	a = m.M
	if h8 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fw
	fz = m.G1
	if F != 0 {
		goto bP
	}
	fA = 24961
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz + fA
	h9 = m.G24
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, fz+48057, b+64)
	a = m.M
bO:
	I = f
	J = 0
	K = g
	L = d0
	N = h
	O = F
	P = 0
	goto e
b:
	I = e
	J = A
	K = d
	L = B
	N = h
	O = C
	P = D
	goto e
aw:
	b9 = 0
	A = b9
	B = 260
	C = b9
	D = b9
	goto b
ai:
	fv = 0
	A = fv
	B = fu
	C = fv
	D = a1
	goto b
al:
	A = fr
	B = fs
	C = 0
	D = ft
	goto b
A:
	b8 = 0
	A = b8
	B = 262
	C = b8
	D = b8
	goto b
ax:
	b7 = 0
	A = b7
	B = fq
	C = b7
	D = b7
	goto b
bR:
	fp = 0
	A = fp
	B = 266
	C = fp
	D = a1
	goto b
n:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dE {
		goto ay
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	dG = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < dH {
		dJ = dG
		goto bS
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH + 1
	dJ = dI
bS:
	aK = f
	aL = b
	aM = dJ
	aN = g
	goto H
bm:
	dB = m.T0[bN].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dB != 0 {
		c = dB
		z = k
		goto bo
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto n
	}
	g8 = m.G25
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = Fn11057(m, dC, g9)
	a = m.M
	if ha != 0 {
		goto bT
	}
	dD = 0
	as = dD
	at = 259
	au = dD
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dA + 1
	bR = bQ
	goto ab
bn:
	if dx <= k {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h+16+k<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dz {
		bR = bP
		goto ab
	}
	bQ = bP
	dA = dz
	goto aa
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
af:
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	e = d6
	d = d7
	goto o
bq:
	d0 = 259
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n != 0 {
		goto bU
	}
	as = c
	at = d0
	au = 0
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(bV))) = dX + 1
	aj = bV
	ak = dW
	goto ae
bV:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dU {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dU + 1
bW:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741824 <= dV {
		aj = bU
		ak = a0
		goto ae
	}
	bV = bU
	dW = a0
	dX = dV
	goto ad
ac:
	if ai < 3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	he = m.G1
	hf = m.G24
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, he+94881, b+32)
	a = m.M
	as = c
	at = 259
	au = 0
	goto f
bp:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dQ == 2 {
		goto bV
	}
	ai = dQ
	goto ac
bX:
	bT = 0
	dR = 259
	if ai < bT {
		as = c
		at = dR
		au = bT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	dS = m.G1
	if ai == 1 {
		goto bY
	}
	dT = 24961
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS + dT
	hi = m.G24
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, dS+48057, b+48)
	a = m.M
	as = c
	at = dR
	au = bT
	goto f
bY:
	dT = 95378
	goto bZ
bU:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	hl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(hl)+112))
	F = m.T0[bW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if F == 0 {
		fw = 0
		goto au
	}
	al = m.T0[bW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if al == 0 {
		fw = 1
		goto au
	}
	hm = m.T0[bW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	hn = Fn11147(m, hm)
	a = m.M
	if !(0 <= hn) {
		a4 = f
		aw = al
		a5 = g
		a6 = 259
		a7 = h
		a8 = F
		a9 = n
		goto u
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		e = al
		d = F
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d4
	if d4 != 0 {
		e = al
		d = F
		goto o
	}
	d5 = n
	d6 = al
	d7 = F
	goto af
bs:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto b0
	}
	hq = m.G15
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, ee, hr)
	a = m.M
	if hs == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	ef = Fn11036(m, bX)
	a = m.M
	if ef == 0 {
		goto aw
	}
	u = ef
	goto ag
bt:
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eg {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eg + 1
b1:
	eh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eh {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eh + 1
b2:
	ei = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ei {
		goto aA
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ej
	if ej != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	an = bY
	ek = 3
	V = bZ
	el = b + 112
	goto bu
bv:
	er = 0
	es = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if er <= es {
		et = es
		goto bw
	}
	A = r
	B = eq
	C = er
	D = 0
	goto b
aB:
	goto bR
B:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	f = e
	g = d
	k = z
	goto c
bx:
	e4 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[161])))
	b3 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[163])))
	hW = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b3, hW)
	a = m.M
	if aq == 0 {
		goto b3
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e5 {
		x = aq
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = e5 + 1
	x = aq
aC:
	h0 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[164])))
	h1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if e9 == 0 {
		goto b4
	}
	h2 = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, x, e8)
	a = m.M
	y = h2
b5:
	fa = 266
	if y != 0 {
		goto b6
	}
	A = 0
	B = fa
	C = x
	D = a1
	goto b
by:
	hC = m.Env.PyObject_GetAttr(m, s, ew)
	a = m.M
	G = hC
	goto bz
bA:
	hQ = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[160])))
	hR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if eZ == 0 {
		goto b7
	}
	hS = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, s, eY)
	a = m.M
	H = hS
b8:
	e0 = 264
	if H == 0 {
		fq = e0
		goto ax
	}
	e1 = 0
	hU = m.Env.PyObject_SetItem(m, H, d, e)
	a = m.M
	if hU < e1 {
		fr = H
		fs = e0
		ft = e1
		goto al
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e2 {
		f = e
		g = d
		k = z
		goto c
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e3
	if e3 != 0 {
		f = e
		g = d
		k = z
		goto c
	}
	b6 = H
	goto B
bB:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto b9
	}
	hF = m.G15
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eF, hG)
	a = m.M
	if hH == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eG = Fn11036(m, b0)
	a = m.M
	if eG == 0 {
		goto A
	}
	v = eG
	goto an
bC:
	hL = m.Env.PyObject_GetAttr(m, v, eH)
	a = m.M
	w = hL
	goto bD
bE:
	eK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eK {
		goto aD
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eL
	if eL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	hM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hN = m.G21
	if hM == hN {
		goto ca
	}
	ap = w
	eQ = -2147483646
	W = 0
	eR = dv
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	a2 = Fn11022(m, ap, eR, eQ)
	a = m.M
	if W == 0 {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eS {
		goto C
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eT
	if eT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	eU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eU {
		goto aE
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eV
	if eV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	if a2 == 0 {
		goto A
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eW {
		f = e
		g = d
		k = z
		goto c
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eX
	if eX != 0 {
		f = e
		g = d
		k = z
		goto c
	}
	b6 = a2
	goto B
ca:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eM {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eM + 1
cc:
	eN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eN + 1
cd:
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	ap = b1
	eQ = 3
	W = b2
	eR = b + 112
	goto cb
b7:
	hT = m.Env.PyObject_GetAttr(m, s, eY)
	a = m.M
	H = hT
	goto b8
b3:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto ce
	}
	hX = m.G15
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, e6, hY)
	a = m.M
	if hZ == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	e7 = Fn11036(m, b3)
	a = m.M
	if e7 == 0 {
		goto aB
	}
	x = e7
	goto aC
b4:
	h3 = m.Env.PyObject_GetAttr(m, x, e8)
	a = m.M
	y = h3
	goto b5
b6:
	fb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fb {
		goto aG
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fc
	if fc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aG:
	h4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h5 = m.G21
	if h4 == h5 {
		goto cf
	}
	ar = y
	fh = -2147483645
	X = 0
	fi = b + 112 | 4
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h7
	a3 = Fn11022(m, ar, fi, fh)
	a = m.M
	if X == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	fl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aH:
	if a3 == 0 {
		fq = fa
		goto ax
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fn {
		f = e
		g = d
		k = z
		goto c
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fo
	if fo != 0 {
		f = e
		g = d
		k = z
		goto c
	}
	b6 = a3
	goto B
cf:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fd {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fd + 1
ch:
	fe = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fe {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fe + 1
ci:
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto aI
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aI:
	ar = b4
	fh = 4
	X = b5
	fi = b + 112
	goto cg
bP:
	fA = 95378
	goto bQ
}
