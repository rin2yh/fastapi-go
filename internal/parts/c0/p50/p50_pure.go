//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p49"
	"unsafe"
)

func Fn730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, fr, n, bE, a2, a3, bF, a4, bG, a5, bH, a6, fs, ft, fu, fv int32
	var bI, fw, fx, fy, a7, fz, a8, bJ, bK, a9, bL, ba, bM, fA, bN, fB int32
	var fC, aa, fD, bO, bP, fE, fF, fG, E, bQ, o, bR, fH, bb, fI, ab int32
	var bS, bT, fJ, fK, fL, bU, F, fM, fN, au, K, bV, bW, bX, bY, fO int32
	var fP, bZ, fQ, bc, fR, b0, L, b1, ac, b2, ad, b3, b, b4, b5, b6 int32
	var b7, b8, b9, bd, ca, cb, fS, cc, fT, cd, fU, fV, A, ce, fW, fX int32
	var fY, fZ, cf, cg, ch, ci, be, av, cj, ck, cl, f0, cm, f1, cn, f2 int32
	var f3, B, f4, f5, f6, f7, co, cp, cq, cr, cs, ct, f8, bf, f9, ae int32
	var cu, cv, ga, gb, gc, cw, gd, cx, ge, cy, gf, gg, C, cz, gh, gi int32
	var gj, gk, cA, cB, cC, cD, cE, gl, cF, gm, cG, gn, gp, D, gq, gr int32
	var gs, gt, cH, cI, cJ, cK, cL, cM, gu, bg, gv, af, cN, cO, gw, gx int32
	var gy, cP, gz, cQ, gA, cR, gB, gC, c, cS, bh, gD, gE, d, cT, cU int32
	var bi, cV, bj, gF, gG, e, cW, cX, cY, gH, gI, gJ, gK, cZ, c0, c1 int32
	var gL, gM, gN, gO, c2, c3, c4, bk, c5, gP, c6, gQ, c7, gR, gS, N int32
	var c8, c9, da, aw, gT, db, gU, dc, gV, gW, ax, dd, p, gX, de, gY int32
	var df, gZ, g0, O, dg, dh, di, dj, ay, g1, dk, g2, dl, g3, g4, az int32
	var x, dm, dn, G, g5, g6, g7, g8, g9, bl, do, dp, ha, hb, hc, hd int32
	var dq, he, dr, hf, hg, hh, hi, ds, hj, hk, dt, hl, hm, hn, ho, du int32
	var dv, dw, hp, dx, dy, hq, hr, hs, ht, hu, hv, H, dz, bm, hw, hx int32
	var dA, dB, hy, hz, dC, bn, hA, hB, dD, dE, hC, hD, dF, bo, hE, hF int32
	var dG, dH, hG, hH, dI, bp, hI, hJ, dJ, dK, bq, hK, hL, dL, dM, hM int32
	var hN, dN, br, hO, hP, dO, dP, hQ, hR, dQ, bs, hS, hT, dR, dS, hU int32
	var hV, dT, bt, hW, hX, dU, dV, dW, bu, hY, hZ, dX, bv, dY, bw, h0 int32
	var h1, dZ, h2, d0, h3, d1, h4, h5, I, h6, d2, h7, d3, h8, h9, P int32
	var d4, d5, d6, d7, d8, d9, ia, ib, ic, id, ea, eb, ie, ec, ig, ed int32
	var ih, ii, J, ee, ij, ef, ik, eg, il, im, Q, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, in, io, ip, iq, et, eu, bx, ir, is int32
	var ev, ew, by, it, iu, ex, bz, iv, iw, ey, ez, bA, ix, iy, eA, bB int32
	var iz, iA, eB, eC, iB, iC, eD, iD, iE, eE, eF, iF, iG, eG, iH, iI int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aA, aB, aC, aD int32
	var aE, Y, ag, ah, ai, aj, ak, eT, eU, al, am, an, ao, Z, ap, aq int32
	var ar, as, eV, eW, aF, aG, aH, aI, aJ, aK, aL, bC, eX, eY, R, aM int32
	var eZ, aN, f, g, h, i, j, k, l, e0, q, r, s, t, u, v int32
	var w, aO, aP, aQ, aR, aS, aT, aU, e1, e2, S, T, U, V, W, X int32
	var e3, e4, e5, e6, e7, e8, e9, fa, y, z, fb, fc, aV, fd, fe, aW int32
	var ff, fg, aX, fh, fi, fj, aY, iJ, iK, iL, aZ, fk, fl, a0, fm, fn int32
	var a1, fo, fp, fq, at int32
	var iM, iN int64
	var iO float64
	_, _, _ = fD, fG, iL
	bD = 0
	fr = m.G0
	n = fr - 96
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bD
	*(*int64)(unsafe.Add(a, uint32(n)+80)) = 0
	bE = m.G1
	iM = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = iN
	if l3 == bD {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 < 0 {
		goto m
	}
	if a2 == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = l2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 56619
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa + 30434
	fD = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aE
	}
	bO = aa + 6331
aF:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bO
	if l2 < 2 {
		goto aG
	}
	bP = 3
aH:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bP
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aa+123345, n)
	a = m.M
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if a0 == 0 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fm {
		goto n
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fn
	if fn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if a1 == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fo {
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fp
	if fp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	fq = m.G1
	Fn388(m, fq+56600, 2999, fq+2422)
	a = m.M
	at = 0
g:
	m.G0 = n + 96
	return at
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+80))
	if aZ == 0 {
		goto f
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fk {
		goto f
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fl
	if fl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(n+48))) = fj
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aY + 56619
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = aY + 7301
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = aY + 30434
	iJ = m.G10
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, aY+123345, n+32)
	a = m.M
	goto m
e:
	E = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ + 1
aI:
	o = *(*int32)(unsafe.Add(a, uint32(n)+80))
	bR = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[2])))
	bb = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	fI = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bb, fI)
	a = m.M
	if ab == 0 {
		goto aJ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bS {
		F = ab
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bS + 1
	F = ab
C:
	fM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fN = m.G43
	if fM != fN {
		goto aK
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)+8))
	K = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bV + 1
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bW + 1
aM:
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto D
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	fO = m.G31
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = fO
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = K
	fP = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[4])))
	if bZ == 0 {
		goto aN
	}
	L = bZ
	b1 = n + 64
	ac = au
	b2 = 2
	ad = K
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b3 + 1
aP:
	b = m.Env.PyObject_Vectorcall(m, ac, b1, b2, L)
	a = m.M
	if ad == 0 {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b6 {
		goto E
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b7
	if b7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b8 {
		goto F
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b9
	if b9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	bd = 0
	if b == bd {
		eZ = bd
		goto G
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto H
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	fS = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[5])))
	fT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if cd == 0 {
		goto aQ
	}
	fU = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, o, cc)
	a = m.M
	A = fU
aR:
	ce = 3009
	if A == 0 {
		R = ce
		goto d
	}
	fW = m.G31
	if A == fW {
		goto I
	}
	fX = m.G30
	if A == fX {
		goto I
	}
	fY = m.G5
	if A != fY {
		goto aS
	}
I:
	fZ = m.G31
	cj = base.B2i32(A == fZ)
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if cj == 0 {
		goto K
	}
	f0 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[5])))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cn == 0 {
		goto aU
	}
	f2 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, b, cm)
	a = m.M
	B = f2
aV:
	if B == 0 {
		R = ce
		goto d
	}
	f4 = m.G31
	if B == f4 {
		goto L
	}
	f5 = m.G30
	if B == f5 {
		goto L
	}
	f6 = m.G5
	if B != f6 {
		goto aW
	}
L:
	f7 = m.G31
	cq = base.B2i32(B == f7)
aX:
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cr {
		goto M
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cs
	if cs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if cq != 0 {
		goto K
	}
	ct = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[2])))
	bf = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[6])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bf, f9)
	a = m.M
	if ae == 0 {
		goto aY
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		y = ae
		z = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu + 1
	y = ae
	z = b
c:
	fb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+80))
	if aV == 0 {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fd {
		goto q
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fe
	if fe != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if aW == 0 {
		goto r
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ff {
		goto r
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fg
	if fg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if aX == 0 {
		at = y
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fh {
		at = y
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fi
	if fi != 0 {
		at = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	at = y
	goto g
x:
	switch l2 + -2 {
	case 0:
		bK = 1
		goto O
	case 1:
		goto aZ
	default:
		goto aD
	}
y:
	a6 = 0
	fs = m.G1
	ft = Fn524(m, l3, l1+l2<<2, n+64, a6, n+80, l2, a2, fs+56619, a6)
	a = m.M
	if ft < a6 {
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if fu != 0 {
		goto a0
	}
	fv = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < bI {
		goto a1
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = bI + 1
a1:
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = fx
a0:
	if 1 < uint32(l2) {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n+80+l2<<2)))
	if fy == 0 {
		fj = l2
		goto B
	}
	a7 = l2 + 1
	if a7 == 2 {
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(n+80+a7<<2)))
	if fz == 0 {
		fj = a7
		goto B
	}
	goto e
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bH + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = a5
	goto y
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bG {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bG + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = a4
	goto z
aC:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bF + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = a3
	goto A
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bL {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bL + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bM + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = ba
	if bK == 0 {
		goto e
	}
	fA = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < bN {
		goto a7
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = bN + 1
a7:
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = fC
	goto e
aZ:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bJ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bJ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = a8
	bK = 0
	goto O
aE:
	bO = aa + 7301
	goto aF
aG:
	bP = 2
	goto aH
h:
	if W == 0 {
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e3 {
		goto s
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e4
	if e4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if X == 0 {
		goto t
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e5 {
		goto t
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e6
	if e6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e7 {
		goto u
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e8
	if e8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if V == 0 {
		y = T
		z = U
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e9 {
		y = T
		z = U
		goto c
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fa
	if fa != 0 {
		y = T
		z = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	y = T
	z = U
	goto c
P:
	e1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e1 {
		S = aO
		T = aP
		U = aQ
		V = aR
		W = aT
		X = aU
		goto h
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e2
	if e2 != 0 {
		S = aO
		T = aP
		U = aQ
		V = aR
		W = aT
		X = aU
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	S = aO
	T = aP
	U = aQ
	V = aR
	W = aT
	X = aU
	goto h
b:
	if u == 0 {
		S = q
		T = r
		U = s
		V = t
		W = v
		X = w
		goto h
	}
	aO = q
	aP = r
	aQ = s
	aR = t
	aS = u
	aT = v
	aU = w
	goto P
a:
	e0 = m.G1
	Fn388(m, e0+56600, k, e0+2422)
	a = m.M
	q = f
	r = 0
	s = g
	t = h
	u = i
	v = j
	w = l
	goto b
G:
	aN = 0
	f = aN
	g = E
	h = eZ
	i = aN
	j = aN
	k = 3006
	l = aN
	goto a
Q:
	eZ = 0
	goto G
aJ:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a9
	}
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, bT, fK)
	a = m.M
	if fL == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	bU = Fn410(m, bb)
	a = m.M
	if bU == 0 {
		goto Q
	}
	F = bU
	goto C
d:
	aM = 0
	f = aM
	g = b
	h = bd
	i = aM
	j = aM
	k = R
	l = aM
	goto a
R:
	bC = 0
	eX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eX {
		f = aF
		g = aH
		h = bC
		i = aI
		j = aJ
		k = aK
		l = aL
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eY
	if eY != 0 {
		f = aF
		g = aH
		h = bC
		i = aI
		j = aJ
		k = aK
		l = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	f = aF
	g = aH
	h = bC
	i = aI
	j = aJ
	k = aK
	l = aL
	goto a
i:
	eV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eV {
		goto S
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eW
	if eW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	if an != 0 {
		aF = am
		aG = an
		aH = ao
		aI = ap
		aJ = aq
		aK = ar
		aL = as
		goto R
	}
	f = am
	g = ao
	h = 0
	i = ap
	j = aq
	k = ar
	l = as
	goto a
j:
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eT {
		goto T
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eU
	if eU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	al = 0
	if ag == al {
		f = al
		g = b
		h = al
		i = ah
		j = ai
		k = aj
		l = ak
		goto a
	}
	am = al
	an = al
	ao = b
	Z = ag
	ap = ah
	aq = ai
	ar = aj
	as = ak
	goto i
k:
	Y = aA
	ag = 0
	ah = aB
	ai = aC
	aj = aD
	ak = aE
	goto j
U:
	eS = 0
	aA = eP
	aB = eQ
	aC = eS
	aD = eR
	aE = eS
	goto k
V:
	eP = eN
	eQ = eO
	eR = 3009
	goto U
W:
	R = 3010
	goto d
X:
	eP = eL
	eQ = eM
	eR = 3011
	goto U
Y:
	R = 3012
	goto d
Z:
	f = 0
	g = b
	h = eK
	i = c
	j = d
	k = 3018
	l = e
	goto a
aa:
	f = 0
	g = b
	h = eJ
	i = c
	j = d
	k = 3021
	l = e
	goto a
ab:
	aF = p
	aG = eI
	aH = b
	aI = c
	aJ = d
	aK = 3022
	aL = e
	goto R
ac:
	if eF == 0 {
		goto ba
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[7])))
	eG = Fn382(m, iG)
	a = m.M
	if eG != 0 {
		q = p
		r = eG
		s = b
		t = x
		u = c
		v = d
		w = e
		goto b
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3025
	l = e
	goto a
ad:
	if eC == 0 {
		goto bb
	}
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[6])))
	eD = Fn382(m, iC)
	a = m.M
	if eD != 0 {
		q = p
		r = eD
		s = b
		t = x
		u = c
		v = d
		w = e
		goto b
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3030
	l = e
	goto a
ae:
	if ez == 0 {
		goto bc
	}
	bA = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[7])))
	eA = Fn382(m, iy)
	a = m.M
	if eA == bA {
		goto bd
	}
	q = 0
	r = eA
	s = b
	t = bA
	u = c
	v = d
	w = e
	goto b
be:
	eo = Fn559(m, J, Q)
	a = m.M
	if 0 <= eo {
		goto bf
	}
	Y = Q
	ag = J
	ah = c
	ai = d
	aj = 3064
	ak = e
	goto j
af:
	en = 0
	am = en
	an = en
	ao = eh
	Z = ei
	ap = ej
	aq = ek
	ar = el
	as = em
	goto i
v:
	av = 0
	am = av
	an = av
	ao = E
	Z = au
	ap = 0
	aq = av
	ar = 3006
	as = av
	goto i
bg:
	be = 0
	eh = E
	ei = F
	ej = be
	ek = be
	el = 3006
	em = be
	goto af
aN:
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ch {
		goto v
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ci
	if ci != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto v
aK:
	fQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = fQ
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = E
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = bc
	fR = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[4])))
	if b0 == bc {
		goto bg
	}
	L = b0
	b1 = n + 68
	ac = F
	b2 = -2147483647
	ad = bc
	goto aO
aQ:
	fV = m.Env.PyObject_GetAttr(m, o, cc)
	a = m.M
	A = fV
	goto aR
aS:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if cf <= cg {
		cj = cg
		goto aT
	}
	eN = A
	eO = cf
	goto V
K:
	gd = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[5])))
	ge = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cy == 0 {
		goto bh
	}
	gf = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, o, cx)
	a = m.M
	C = gf
bi:
	cz = 3011
	if C == 0 {
		R = cz
		goto d
	}
	gh = m.G31
	if C == gh {
		goto ag
	}
	gi = m.G30
	if C == gi {
		goto ag
	}
	gj = m.G5
	if C != gj {
		goto bj
	}
ag:
	gk = m.G31
	cC = base.B2i32(C == gk)
bk:
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto ah
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	if cC != 0 {
		goto ai
	}
	gl = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[5])))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cG == 0 {
		goto bl
	}
	gn = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, b, cF)
	a = m.M
	D = gn
bm:
	if D == 0 {
		R = cz
		goto d
	}
	gq = m.G31
	if D == gq {
		goto aj
	}
	gr = m.G30
	if D == gr {
		goto aj
	}
	gs = m.G5
	if D != gs {
		goto bn
	}
aj:
	gt = m.G31
	cJ = base.B2i32(D == gt)
bo:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	if cJ == 0 {
		goto ai
	}
	cM = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[2])))
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[7])))
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bg, gv)
	a = m.M
	if af == 0 {
		goto bp
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		y = af
		z = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cN + 1
	y = af
	z = b
	goto c
aU:
	f3 = m.Env.PyObject_GetAttr(m, b, cm)
	a = m.M
	B = f3
	goto aV
aW:
	co = 0
	cp = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if cp < co {
		eN = B
		eO = co
		goto V
	}
	cq = cp
	goto aX
aY:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bq
	}
	ga = m.G11
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cv, gb)
	a = m.M
	if gc == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cw = Fn410(m, bf)
	a = m.M
	if cw != 0 {
		y = cw
		z = b
		goto c
	}
	goto W
bh:
	gg = m.Env.PyObject_GetAttr(m, o, cx)
	a = m.M
	C = gg
	goto bi
bj:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if cB < cA {
		eL = C
		eM = cA
		goto X
	}
	cC = cB
	goto bk
ai:
	gz = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[5])))
	gA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cR == 0 {
		goto br
	}
	gB = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, o, cQ)
	a = m.M
	c = gB
bs:
	if c != 0 {
		goto bt
	}
	R = 3013
	goto d
bl:
	gp = m.Env.PyObject_GetAttr(m, b, cF)
	a = m.M
	D = gp
	goto bm
bn:
	cH = 0
	cI = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if cI < cH {
		eL = D
		eM = cH
		goto X
	}
	cJ = cI
	goto bo
bp:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bu
	}
	gw = m.G11
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, cO, gx)
	a = m.M
	if gy == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cP = Fn410(m, bg)
	a = m.M
	if cP != 0 {
		y = cP
		z = b
		goto c
	}
	goto Y
br:
	gC = m.Env.PyObject_GetAttr(m, o, cQ)
	a = m.M
	c = gC
	goto bs
bt:
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cS + 1
bv:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = bh
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = o
	d = m.Env.PyObject_VectorcallMethod(m, gE, n+64, int32(-2147483647), bh)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto al
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	if d == 0 {
		bi = 0
		f = bi
		g = b
		h = bh
		i = c
		j = bi
		k = 3016
		l = bi
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cV {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cV + 1
bw:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = bj
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = b
	e = m.Env.PyObject_VectorcallMethod(m, gG, n+64, int32(-2147483647), bj)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
am:
	if e == 0 {
		cY = 0
		f = cY
		g = b
		h = bj
		i = c
		j = d
		k = 3017
		l = cY
		goto a
	}
	gH = m.G31
	if d == gH {
		goto an
	}
	gI = m.G30
	if d == gI {
		goto an
	}
	gJ = m.G5
	if d != gJ {
		goto bx
	}
an:
	gK = m.G31
	c1 = base.B2i32(d == gK)
by:
	if c1 != 0 {
		goto bz
	}
	gL = m.G31
	if e == gL {
		goto ao
	}
	gM = m.G30
	if e == gM {
		goto ao
	}
	gN = m.G5
	if e != gN {
		goto bA
	}
ao:
	gO = m.G31
	c4 = base.B2i32(e == gO)
bB:
	if c4 == 0 {
		goto w
	}
bz:
	bk = 0
	c5 = Fn392(m, d, e)
	a = m.M
	if bk <= c5 {
		goto bC
	}
	f = 0
	g = b
	h = bk
	i = c
	j = d
	k = 3019
	l = e
	goto a
bx:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if c0 < cZ {
		eK = cZ
		goto Z
	}
	c1 = c0
	goto by
w:
	dV = 0
	dW = Fn573(m, o, b)
	a = m.M
	if dV <= dW {
		goto bD
	}
	f = 0
	g = b
	h = dV
	i = c
	j = d
	k = 3054
	l = e
	goto a
bA:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if c3 < c2 {
		eK = c2
		goto Z
	}
	c4 = c3
	goto bB
bC:
	if c5 == 0 {
		goto bE
	}
	gP = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[9])))
	gQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c7 == 0 {
		goto bF
	}
	gR = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, o, c6)
	a = m.M
	N = gR
bG:
	if N == 0 {
		eJ = bk
		goto aa
	}
	c8 = m.Env.PyObject_Size(m, N)
	a = m.M
	if c8 != -1 {
		goto bH
	}
	aA = N
	aB = c
	aC = d
	aD = 3021
	aE = e
	goto k
bE:
	hl = m.G31
	if c == hl {
		goto ap
	}
	hm = m.G30
	if c == hm {
		goto ap
	}
	hn = m.G5
	if c != hn {
		goto bI
	}
ap:
	ho = m.G31
	dw = base.B2i32(c == ho)
bJ:
	hp = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[10])))
	if d != dx {
		goto bK
	}
	H = 1
l:
	if dw == 0 {
		goto bL
	}
	dz = 0
	if dz <= H {
		goto bM
	}
	f = 0
	g = b
	h = dz
	i = c
	j = d
	k = 3036
	l = e
	goto a
bF:
	gS = m.Env.PyObject_GetAttr(m, o, c6)
	a = m.M
	N = gS
	goto bG
bH:
	c9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c9 {
		goto aq
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = da
	if da != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	aw = m.Env.PyLong_FromSsize_t(m, c8)
	a = m.M
	if aw == 0 {
		eJ = 0
		goto aa
	}
	gT = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[9])))
	gU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dc == 0 {
		goto bN
	}
	gV = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, o, db)
	a = m.M
	ax = gV
bO:
	dd = 3021
	if ax == 0 {
		aA = aw
		aB = c
		aC = d
		aD = dd
		aE = e
		goto k
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		Y = aw
		ag = ax
		ah = c
		ai = d
		aj = dd
		ak = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aw
	gX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[9])))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if df == 0 {
		goto bP
	}
	gZ = m.T0[df].(func(*base.Module, int32, int32) int32)(m, b, de)
	a = m.M
	O = gZ
bQ:
	dg = 0
	if O != 0 {
		goto bR
	}
	f = p
	g = b
	h = dg
	i = c
	j = d
	k = 3022
	l = e
	goto a
bN:
	gW = m.Env.PyObject_GetAttr(m, o, db)
	a = m.M
	ax = gW
	goto bO
bP:
	g0 = m.Env.PyObject_GetAttr(m, b, de)
	a = m.M
	O = g0
	goto bQ
bR:
	dh = m.Env.PyObject_Size(m, O)
	a = m.M
	if dh == -1 {
		eI = O
		goto ab
	}
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < di {
		goto ar
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dj
	if dj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	ay = m.Env.PyLong_FromSsize_t(m, dh)
	a = m.M
	if ay == 0 {
		f = p
		g = b
		h = dg
		i = c
		j = d
		k = 3022
		l = e
		goto a
	}
	g1 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[9])))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dl == 0 {
		goto bS
	}
	g3 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, b, dk)
	a = m.M
	az = g3
bT:
	if az == 0 {
		eI = ay
		goto ab
	}
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x != 0 {
		goto bU
	}
	am = p
	an = ay
	ao = b
	Z = az
	ap = c
	aq = d
	ar = 3022
	as = e
	goto i
bS:
	g4 = m.Env.PyObject_GetAttr(m, b, dk)
	a = m.M
	az = g4
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ay
	dm = 3023
	dn = 0
	G = m.Env.PyObject_RichCompare(m, p, x, dn)
	a = m.M
	if G == dn {
		f = p
		g = b
		h = x
		i = c
		j = d
		k = dm
		l = e
		goto a
	}
	g5 = m.G31
	if G == g5 {
		goto as
	}
	g6 = m.G30
	if G == g6 {
		goto as
	}
	g7 = m.G5
	if G != g7 {
		goto bV
	}
as:
	g8 = m.G31
	bl = base.B2i32(G == g8)
bW:
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < do {
		goto at
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dp
	if dp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	if bl < 0 {
		f = p
		g = b
		h = x
		i = c
		j = d
		k = dm
		l = e
		goto a
	}
	if bl == 0 {
		goto bX
	}
	ha = m.G31
	if c == ha {
		goto au
	}
	hb = m.G30
	if c == hb {
		goto au
	}
	hc = m.G5
	if c != hc {
		goto bY
	}
au:
	hd = m.G31
	eF = base.B2i32(c == hd)
	goto ac
bV:
	g9 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bl = g9
	goto bW
bX:
	he = m.Env.PyObject_RichCompare(m, p, x, int32(4))
	a = m.M
	dr = Fn423(m, he)
	a = m.M
	if 0 <= dr {
		goto bZ
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3028
	l = e
	goto a
bY:
	dq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= dq {
		eF = dq
		goto ac
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3024
	l = e
	goto a
bZ:
	if dr == 0 {
		goto b0
	}
	hf = m.G31
	if c == hf {
		goto av
	}
	hg = m.G30
	if c == hg {
		goto av
	}
	hh = m.G5
	if c != hh {
		goto b1
	}
av:
	hi = m.G31
	eC = base.B2i32(c == hi)
	goto ad
b0:
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[11])))
	dt = Fn382(m, hk)
	a = m.M
	if dt != 0 {
		aO = p
		aP = dt
		aQ = b
		aR = x
		aS = c
		aT = d
		aU = e
		goto P
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3033
	l = e
	goto a
b1:
	ds = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ds {
		eC = ds
		goto ad
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3029
	l = e
	goto a
bI:
	du = 0
	dv = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if du <= dv {
		dw = dv
		goto bJ
	}
	f = 0
	g = b
	h = du
	i = c
	j = d
	k = 3035
	l = e
	goto a
bK:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hq = m.G36
	if dy != hq {
		goto b2
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hr&-6 == 8 {
		goto b3
	}
	H = 0
	goto l
b2:
	ht = m.G35
	if dy != ht {
		goto b4
	}
	iO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	H = base.F64_eq(iO, float64(1))
	goto l
b3:
	hs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = base.B2i32(hs == 1)
	goto l
b4:
	hu = m.Env.PyObject_RichCompare(m, d, dx, int32(2))
	a = m.M
	hv = Fn423(m, hu)
	a = m.M
	H = hv
	goto l
bL:
	dK = 0
	if dK <= H {
		goto b5
	}
	f = 0
	g = b
	h = dK
	i = c
	j = d
	k = 3045
	l = e
	goto a
bM:
	if H == 0 {
		goto b6
	}
	bm = 0
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[6])))
	dA = Fn382(m, hx)
	a = m.M
	if dA == bm {
		goto b7
	}
	q = 0
	r = dA
	s = b
	t = bm
	u = c
	v = d
	w = e
	goto b
b6:
	dB = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[10])))
	dC = Fn546(m, e, hz, 1)
	a = m.M
	if dB <= dC {
		goto b8
	}
	f = 0
	g = b
	h = dB
	i = c
	j = d
	k = 3038
	l = e
	goto a
b7:
	f = 0
	g = b
	h = bm
	i = c
	j = d
	k = 3037
	l = e
	goto a
b8:
	if dC == 0 {
		goto b9
	}
	bn = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[7])))
	dD = Fn382(m, hB)
	a = m.M
	if dD == bn {
		goto ca
	}
	q = 0
	r = dD
	s = b
	t = bn
	u = c
	v = d
	w = e
	goto b
b9:
	dE = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[12])))
	dF = Fn546(m, d, hD, 2)
	a = m.M
	if dE <= dF {
		goto cb
	}
	f = 0
	g = b
	h = dE
	i = c
	j = d
	k = 3040
	l = e
	goto a
ca:
	f = 0
	g = b
	h = bn
	i = c
	j = d
	k = 3039
	l = e
	goto a
cb:
	if dF == 0 {
		goto cc
	}
	bo = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[6])))
	dG = Fn382(m, hF)
	a = m.M
	if dG == bo {
		goto cd
	}
	q = 0
	r = dG
	s = b
	t = bo
	u = c
	v = d
	w = e
	goto b
cc:
	dH = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[12])))
	dI = Fn546(m, e, hH, 2)
	a = m.M
	if dH <= dI {
		goto ce
	}
	f = 0
	g = b
	h = dH
	i = c
	j = d
	k = 3042
	l = e
	goto a
cd:
	f = 0
	g = b
	h = bo
	i = c
	j = d
	k = 3041
	l = e
	goto a
ce:
	if dI == 0 {
		goto w
	}
	bp = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[7])))
	dJ = Fn382(m, hJ)
	a = m.M
	if dJ != bp {
		q = 0
		r = dJ
		s = b
		t = bp
		u = c
		v = d
		w = e
		goto b
	}
	f = 0
	g = b
	h = bp
	i = c
	j = d
	k = 3043
	l = e
	goto a
b5:
	if H == 0 {
		goto cf
	}
	bq = 0
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[7])))
	dL = Fn382(m, hL)
	a = m.M
	if dL == bq {
		goto cg
	}
	q = 0
	r = dL
	s = b
	t = bq
	u = c
	v = d
	w = e
	goto b
cf:
	dM = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[10])))
	dN = Fn546(m, e, hN, 1)
	a = m.M
	if dM <= dN {
		goto ch
	}
	f = 0
	g = b
	h = dM
	i = c
	j = d
	k = 3047
	l = e
	goto a
cg:
	f = 0
	g = b
	h = bq
	i = c
	j = d
	k = 3046
	l = e
	goto a
ch:
	if dN == 0 {
		goto ci
	}
	br = 0
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[6])))
	dO = Fn382(m, hP)
	a = m.M
	if dO == br {
		goto cj
	}
	q = 0
	r = dO
	s = b
	t = br
	u = c
	v = d
	w = e
	goto b
ci:
	dP = 0
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[12])))
	dQ = Fn546(m, d, hR, 2)
	a = m.M
	if dP <= dQ {
		goto ck
	}
	f = 0
	g = b
	h = dP
	i = c
	j = d
	k = 3049
	l = e
	goto a
cj:
	f = 0
	g = b
	h = br
	i = c
	j = d
	k = 3048
	l = e
	goto a
ck:
	if dQ == 0 {
		goto cl
	}
	bs = 0
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[7])))
	dR = Fn382(m, hT)
	a = m.M
	if dR == bs {
		goto cm
	}
	q = 0
	r = dR
	s = b
	t = bs
	u = c
	v = d
	w = e
	goto b
cl:
	dS = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[12])))
	dT = Fn546(m, e, hV, 2)
	a = m.M
	if dS <= dT {
		goto cn
	}
	f = 0
	g = b
	h = dS
	i = c
	j = d
	k = 3051
	l = e
	goto a
cm:
	f = 0
	g = b
	h = bs
	i = c
	j = d
	k = 3050
	l = e
	goto a
cn:
	if dT == 0 {
		goto w
	}
	bt = 0
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[6])))
	dU = Fn382(m, hX)
	a = m.M
	if dU != bt {
		q = 0
		r = dU
		s = b
		t = bt
		u = c
		v = d
		w = e
		goto b
	}
	f = 0
	g = b
	h = bt
	i = c
	j = d
	k = 3052
	l = e
	goto a
bD:
	if dW == 0 {
		goto co
	}
	bu = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[6])))
	dX = Fn382(m, hZ)
	a = m.M
	if dX == bu {
		goto cp
	}
	q = 0
	r = dX
	s = b
	t = bu
	u = c
	v = d
	w = e
	goto b
co:
	bv = 0
	dY = Fn559(m, o, b)
	a = m.M
	if bv <= dY {
		goto cq
	}
	f = 0
	g = b
	h = bv
	i = c
	j = d
	k = 3056
	l = e
	goto a
cp:
	f = 0
	g = b
	h = bu
	i = c
	j = d
	k = 3055
	l = e
	goto a
cq:
	if dY == 0 {
		goto cr
	}
	bw = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[7])))
	dZ = Fn382(m, h1)
	a = m.M
	if dZ == bw {
		goto cs
	}
	q = 0
	r = dZ
	s = b
	t = bw
	u = c
	v = d
	w = e
	goto b
cr:
	h2 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[13])))
	h3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if d1 == 0 {
		goto ct
	}
	h4 = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, o, d0)
	a = m.M
	I = h4
cu:
	if I != 0 {
		goto cv
	}
	f = 0
	g = b
	h = bv
	i = c
	j = d
	k = 3059
	l = e
	goto a
cs:
	f = 0
	g = b
	h = bw
	i = c
	j = d
	k = 3057
	l = e
	goto a
ct:
	h5 = m.Env.PyObject_GetAttr(m, o, d0)
	a = m.M
	I = h5
	goto cu
cv:
	h6 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[13])))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if d3 == 0 {
		goto cw
	}
	h8 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, b, d2)
	a = m.M
	P = h8
cx:
	d4 = 3059
	if P == 0 {
		aA = I
		aB = c
		aC = d
		aD = d4
		aE = e
		goto k
	}
	d5 = Fn573(m, I, P)
	a = m.M
	if d5 < 0 {
		Y = I
		ag = P
		ah = c
		ai = d
		aj = d4
		ak = e
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	if d5 == 0 {
		goto cy
	}
	ia = m.G31
	if c == ia {
		goto ay
	}
	ib = m.G30
	if c == ib {
		goto ay
	}
	ic = m.G5
	if c != ic {
		goto cz
	}
ay:
	id = m.G31
	ez = base.B2i32(c == id)
	goto ae
cw:
	h9 = m.Env.PyObject_GetAttr(m, b, d2)
	a = m.M
	P = h9
	goto cx
cy:
	ie = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[13])))
	ig = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if ed == 0 {
		goto cA
	}
	ih = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, o, ec)
	a = m.M
	J = ih
cB:
	if J != 0 {
		goto cC
	}
	ee = 0
	f = ee
	g = b
	h = ee
	i = c
	j = d
	k = 3064
	l = e
	goto a
cz:
	ea = 0
	eb = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ea <= eb {
		ez = eb
		goto ae
	}
	f = 0
	g = b
	h = ea
	i = c
	j = d
	k = 3060
	l = e
	goto a
cA:
	ii = m.Env.PyObject_GetAttr(m, o, ec)
	a = m.M
	J = ii
	goto cB
cC:
	ij = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[13])))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if eg == 0 {
		goto cD
	}
	il = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, b, ef)
	a = m.M
	Q = il
cE:
	if Q != 0 {
		goto be
	}
	eh = b
	ei = J
	ej = c
	ek = d
	el = 3064
	em = e
	goto af
cD:
	im = m.Env.PyObject_GetAttr(m, b, ef)
	a = m.M
	Q = im
	goto cE
bf:
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto az
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
az:
	er = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < er {
		goto aA
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = es
	if es != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	if eo == 0 {
		goto cF
	}
	in = m.G31
	if c == in {
		goto aB
	}
	io = m.G30
	if c == io {
		goto aB
	}
	ip = m.G5
	if c != ip {
		goto cG
	}
aB:
	iq = m.G31
	ew = base.B2i32(c == iq)
cH:
	if ew == 0 {
		goto cI
	}
	by = 0
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[6])))
	ex = Fn382(m, iu)
	a = m.M
	if ex == by {
		goto cJ
	}
	q = 0
	r = ex
	s = b
	t = by
	u = c
	v = d
	w = e
	goto b
cF:
	bx = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[11])))
	ev = Fn382(m, is)
	a = m.M
	if ev == bx {
		goto cK
	}
	q = 0
	r = ev
	s = b
	t = bx
	u = c
	v = d
	w = e
	goto b
cG:
	et = 0
	eu = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if et <= eu {
		ew = eu
		goto cH
	}
	f = 0
	g = b
	h = et
	i = c
	j = d
	k = 3065
	l = e
	goto a
cK:
	f = 0
	g = b
	h = bx
	i = c
	j = d
	k = 3069
	l = e
	goto a
cI:
	bz = 0
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[7])))
	ey = Fn382(m, iw)
	a = m.M
	if ey == bz {
		goto cL
	}
	q = 0
	r = ey
	s = b
	t = bz
	u = c
	v = d
	w = e
	goto b
cJ:
	f = 0
	g = b
	h = by
	i = c
	j = d
	k = 3066
	l = e
	goto a
cL:
	f = 0
	g = b
	h = bz
	i = c
	j = d
	k = 3068
	l = e
	goto a
bc:
	bB = 0
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[6])))
	eB = Fn382(m, iA)
	a = m.M
	if eB == bB {
		goto cM
	}
	q = 0
	r = eB
	s = b
	t = bB
	u = c
	v = d
	w = e
	goto b
bd:
	f = 0
	g = b
	h = bA
	i = c
	j = d
	k = 3061
	l = e
	goto a
cM:
	f = 0
	g = b
	h = bB
	i = c
	j = d
	k = 3063
	l = e
	goto a
bb:
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[7])))
	eE = Fn382(m, iE)
	a = m.M
	if eE != 0 {
		q = p
		r = eE
		s = b
		t = x
		u = c
		v = d
		w = e
		goto b
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3032
	l = e
	goto a
ba:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[6])))
	eH = Fn382(m, iI)
	a = m.M
	if eH != 0 {
		q = p
		r = eH
		s = b
		t = x
		u = c
		v = d
		w = e
		goto b
	}
	f = p
	g = b
	h = x
	i = c
	j = d
	k = 3027
	l = e
	goto a
}
func Fn901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, fZ, c, b5, bo, bp, b6, bq, b7, br, b8, bs, f0, f1, b9, f2 int32
	var ca, f3, cb, aW, f4, bt, f5, aX, cc, bu, bv, cd, bw, ce, f6, cf int32
	var f7, cg, ac, f8, ch, ci, f9, ga, gb, n, d, b, cj, ck, cl, gc int32
	var bx, gd, ad, cm, cn, ge, gf, gg, co, I, cp, cq, cr, aY, cs, ct int32
	var cu, gh, by, gi, ae, cv, cw, gj, gk, gl, cx, w, gm, cy, gn, cz int32
	var gp, gq, J, cA, cB, cC, cD, cE, gr, cF, gs, cG, gt, gu, o, gv int32
	var gw, gx, gy, cH, cI, gz, gA, gB, cJ, gC, cK, cL, cM, gD, bz, gE int32
	var af, cN, cO, gF, gG, gH, cP, x, gI, cQ, gJ, cR, gK, gL, K, cS int32
	var cT, cU, cV, cW, gM, cX, gN, cY, gO, gP, p, gQ, cZ, c0, gR, gS int32
	var gT, c1, gU, c2, aZ, c3, c4, gV, c5, gW, c6, gX, gY, bA, c7, c8 int32
	var i, c9, gZ, g0, g1, da, g2, bB, g3, ag, db, dc, g4, g5, g6, dd int32
	var g7, bC, de, g8, g9, y, ha, hb, bD, bE, df, dg, dh, di, ah, U int32
	var dj, dk, dl, h, dm, dn, do, dp, hc, dq, dr, hd, ds, he, dt, hf int32
	var hg, G, du, hh, bF, hi, ai, dv, dw, hj, hk, hl, dx, L, hm, hn int32
	var ho, dy, dz, dA, dB, dC, dD, hp, bG, hq, aj, dE, dF, hr, hs, ht int32
	var dG, V, dH, hu, hv, a0, dI, dJ, dK, dL, dM, dN, dO, dP, hw, bH int32
	var hx, ak, dQ, dR, hy, hz, hA, dS, z, hB, dT, hC, dU, hD, hE, A int32
	var dV, dW, hF, hG, bI, bJ, dX, dY, dZ, d0, al, d1, W, d2, bK, d3 int32
	var d4, d5, d6, a1, d7, d8, X, d9, ea, eb, ec, ed, hH, bL, hI, am int32
	var ee, ef, hJ, hK, hL, eg, j, hM, eh, hN, ei, hO, hP, t, bM, hQ int32
	var ej, hR, ek, hS, hT, k, an, el, em, hU, hV, en, eo, ep, eq, hW int32
	var bN, a2, er, B, hX, es, hY, et, hZ, h0, N, q, eu, ev, ew, ex int32
	var h1, h2, ey, ez, eA, h3, bO, a3, eB, H, h4, eC, h5, eD, h6, h7 int32
	var Y, eE, C, D, E, F, eF, eG, bP, eH, eI, bQ, h8, h9, bR, bS int32
	var eJ, eK, eL, eM, ao, Z, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, u, e2, ia, bT, ib, ap, e3, e4, ic, id, ie int32
	var e5, v, ig, e6, ih, e7, ii, ij, aa, ik, il, bU, bV, e8, e9, fa int32
	var fb, aq, fc, ab, fd, bW, fe, ff, fg, fh, fi, fj, a4, fk, O, P int32
	var Q, R, S, ar, as, at, au, av, aw, fl, fm, a5, fn, fo, fp, fq int32
	var fr, fs, ft, fu, bX, bY, bZ, b0, b1, b2, b3, ax, ay, az, aA, aB int32
	var aC, aD, a6, a7, a8, a9, ba, bb, bc, fv, fw, aE, aF, aG, aH, T int32
	var aI, fx, fy, aJ, aK, aL, aM, aN, fz, fA, aO, aP, aQ, bd, fB, b4 int32
	var aR, aS, aT, aU, fC, fD, be, bf, fE, fF, e, f, g, fG, l, r int32
	var s, fH, fI, fJ, fK, bg, fL, fM, bh, fN, fO, bi, fP, fQ, fR, bj int32
	var im, in, io, bk, fS, fT, bl, fU, fV, bm, fW, fX, fY, aV int32
	var ip, iq int64
	var ir float64
	_, _, _ = f8, gb, io
	bn = 0
	fZ = m.G0
	c = fZ - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bn
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	b5 = m.G1
	ip = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = iq
	if l3 == bn {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto k
	}
	if bo == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 49010
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac + 30434
	f8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	ch = ac + 6331
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ch
	if l2 < 2 {
		goto aR
	}
	ci = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ci
	f9 = m.G10
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, ac+123345, c)
	a = m.M
h:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bl == 0 {
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fU {
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fV
	if fV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bm == 0 {
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fW {
		goto m
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fX
	if fX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
m:
	fY = m.G1
	Fn388(m, fY+48999, 6115, fY+2422)
	a = m.M
	aV = 0
i:
	m.G0 = c + 96
	return aV
k:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bk == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = fR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bj + 49010
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bj + 7301
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bj + 30434
	im = m.G10
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, bj+123345, c+32)
	a = m.M
	goto k
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cj {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cj + 1
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
aU:
	cl = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[2])))
	bx = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[16])))
	gd = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bx, gd)
	a = m.M
	if ad == 0 {
		goto aV
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cm {
		I = ad
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm + 1
	I = ad
G:
	cp = m.Env.PyObject_IsInstance(m, d, I)
	a = m.M
	if cp != -1 {
		goto aW
	}
	be = I
	bf = 6122
aX:
	fE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fE {
		e = d
		f = b
		g = bf
		goto a
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fF
	if fF != 0 {
		e = d
		f = b
		g = bf
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = d
	f = b
	g = bf
a:
	fG = m.G1
	Fn388(m, fG+48999, g, fG+2422)
	a = m.M
	l = 0
	r = e
	s = f
b:
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto H
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	fJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fJ {
		goto I
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fK
	if fK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bg == 0 {
		goto n
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fL {
		goto n
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fM
	if fM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
n:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bh == 0 {
		goto o
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fN {
		goto o
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fO
	if fO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bi == 0 {
		aV = l
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fP {
		aV = l
		goto i
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fQ
	if fQ != 0 {
		aV = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aV = l
	goto i
B:
	switch l2 + -2 {
	case 0:
		bu = bn
		goto J
	case 1:
		goto aY
	default:
		goto aO
	}
C:
	bs = 0
	f0 = m.G1
	f1 = Fn524(m, l3, l1+l2<<2, c+80, bs, c+64, l2, bo, f0+49010, bs)
	a = m.M
	if f1 < bs {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b9 != 0 {
		aW = b9
		goto aZ
	}
	f2 = m.G30
	ca = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ca {
		goto a0
	}
	f3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(f3))) = ca + 1
a0:
	cb = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cb
	aW = cb
aZ:
	if 1 < uint32(l2) {
		n = aW
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c+64+l2<<2)))
	if f4 == 0 {
		fR = l2
		goto F
	}
	bt = l2 + 1
	if bt == 2 {
		n = aW
		goto d
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+64+bt<<2)))
	if f5 == 0 {
		fR = bt
		goto F
	}
	n = aW
	goto d
D:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b8 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = br
	goto C
E:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bq
	goto D
aN:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b6 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bp
	goto E
J:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ce {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ce + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bw
	if bu != 0 {
		n = bu
		goto d
	}
	f6 = m.G30
	cf = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < cf {
		goto a6
	}
	f7 = m.G30
	*(*int32)(unsafe.Add(a, uint32(f7))) = cf + 1
a6:
	cg = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cg
	n = cg
	goto d
aY:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aX
	bu = aX
	goto J
aP:
	ch = ac + 7301
	goto aQ
aR:
	ci = 2
	goto aS
aV:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto K
	}
	ge = m.G11
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cn, gf)
	a = m.M
	if gg != 0 {
		goto a8
	}
	e = d
	f = b
	g = 6122
	goto a
K:
	co = Fn410(m, bx)
	a = m.M
	if co != 0 {
		I = co
		goto G
	}
	e = d
	f = b
	g = 6122
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aW:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if cp == 0 {
		goto a9
	}
	aY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aY != 0 {
		goto ba
	}
	e = d
	f = b
	g = 6123
	goto a
a9:
	cu = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[2])))
	by = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[17])))
	gi = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gh, by, gi)
	a = m.M
	if ae == 0 {
		goto bb
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		w = ae
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	w = ae
M:
	gm = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[18])))
	gn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cz == 0 {
		goto bc
	}
	gp = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, w, cy)
	a = m.M
	J = gp
bd:
	if J != 0 {
		goto be
	}
	be = w
	bf = 6129
	goto aX
ba:
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cs {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cs + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = b
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ct + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = d
	l = aY
	r = d
	s = b
	goto b
bb:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto N
	}
	gj = m.G11
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cw, gk)
	a = m.M
	if gl != 0 {
		goto bh
	}
	e = d
	f = b
	g = 6129
	goto a
N:
	cx = Fn410(m, by)
	a = m.M
	if cx != 0 {
		w = cx
		goto M
	}
	e = d
	f = b
	g = 6129
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
bc:
	gq = m.Env.PyObject_GetAttr(m, w, cy)
	a = m.M
	J = gq
	goto bd
be:
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto O
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	cC = m.Env.PyObject_IsInstance(m, d, J)
	a = m.M
	if cC != -1 {
		goto bi
	}
	O = d
	P = b
	Q = J
	R = 0
	S = 6129
c:
	ar = O
	as = P
	at = Q
	au = R
	av = S
	aw = 0
P:
	fl = *(*int32)(unsafe.Add(a, uint32(at)))
	if fl <= 1073741823 {
		goto bj
	}
	ax = 0
	ay = ar
	az = as
	aA = au
	aB = 0
	aC = av
	aD = aw
p:
	if aD == 0 {
		aE = ax
		aF = ay
		aG = az
		aH = aA
		T = aB
		aI = aC
		goto q
	}
	a6 = ax
	a7 = ay
	a8 = az
	a9 = aA
	ba = aB
	bb = aC
	bc = aD
bk:
	fv = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fv {
		aE = a6
		aF = a7
		aG = a8
		aH = a9
		T = ba
		aI = bb
		goto q
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fw
	if fw != 0 {
		aE = a6
		aF = a7
		aG = a8
		aH = a9
		T = ba
		aI = bb
		goto q
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aE = a6
	aF = a7
	aG = a8
	aH = a9
	T = ba
	aI = bb
q:
	if T == 0 {
		goto r
	}
	fx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fx {
		goto r
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fy
	if fy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	if aE == 0 {
		aO = aF
		aP = aG
		aQ = aH
		bd = aI
		goto s
	}
	aJ = aE
	aK = aF
	aL = aG
	aM = aH
	aN = aI
Q:
	fz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fz {
		aO = aK
		aP = aL
		aQ = aM
		bd = aN
		goto s
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fA
	if fA != 0 {
		aO = aK
		aP = aL
		aQ = aM
		bd = aN
		goto s
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aO = aK
	aP = aL
	aQ = aM
	bd = aN
s:
	fB = m.G1
	Fn388(m, fB+48999, bd, fB+2422)
	a = m.M
	b4 = 0
	if aQ == b4 {
		l = b4
		r = aO
		s = aP
		goto b
	}
	aR = b4
	aS = aO
	aT = aP
	aU = aQ
R:
	fC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fC {
		l = aR
		r = aS
		s = aT
		goto b
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fD
	if fD != 0 {
		l = aR
		r = aS
		s = aT
		goto b
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	l = aR
	r = aS
	s = aT
	goto b
t:
	ax = bX
	ay = bY
	az = bZ
	aA = b0
	aB = b2
	aC = b1
	aD = b3
	goto p
S:
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	bX = fn
	bY = fo
	bZ = fp
	b0 = fr
	b1 = fs
	b2 = ft
	b3 = fu
	goto t
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cD {
		goto T
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cE
	if cE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	if cC == 0 {
		goto bl
	}
	gr = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[24])))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cG == 0 {
		goto bm
	}
	gt = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, b, cF)
	a = m.M
	o = gt
bn:
	if o != 0 {
		goto bo
	}
	e = d
	f = b
	g = 6130
	goto a
U:
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto V
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	if ea != 0 {
		u = b
		goto W
	}
	ed = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[2])))
	bL = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[25])))
	hI = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hH, bL, hI)
	a = m.M
	if am == 0 {
		goto bp
	}
	ee = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ee {
		j = am
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ee + 1
	j = am
X:
	hM = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[5])))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if ei == 0 {
		goto bq
	}
	hO = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, b, eh)
	a = m.M
	t = hO
br:
	bM = 0
	if t != 0 {
		goto bs
	}
	el = 6131
bt:
	em = 0
	C = em
	D = el
	E = em
	F = bM
e:
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		goto Y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eG
	if eG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	bP = 0
	if t == bP {
		bX = C
		bY = d
		bZ = b
		b0 = bP
		b1 = D
		b2 = E
		b3 = F
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eH {
		bX = C
		bY = d
		bZ = b
		b0 = bP
		b1 = D
		b2 = E
		b3 = F
		goto t
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eI
	bQ = 0
	if eI == bQ {
		fn = C
		fo = d
		fp = b
		fq = t
		fr = bQ
		fs = D
		ft = E
		fu = F
		goto S
	}
	ax = C
	ay = d
	az = b
	aA = bQ
	aB = E
	aC = D
	aD = F
	goto p
bl:
	gz = m.G5
	gA = m.G30
	gB = m.G31
	cJ = base.B2i32(n == gB) | (base.B2i32(n == gA) | base.B2i32(n == gz))
	if cJ != 1 {
		goto bu
	}
	gC = m.G31
	cL = base.B2i32(n == gC)
bv:
	if cL == 0 {
		i = d
		goto j
	}
	cM = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[2])))
	bz = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[17])))
	gE = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gD, bz, gE)
	a = m.M
	if af == 0 {
		goto bw
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		x = af
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cN + 1
	x = af
Z:
	gI = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[26])))
	gJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if cR == 0 {
		goto bx
	}
	gK = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, x, cQ)
	a = m.M
	K = gK
by:
	if K != 0 {
		goto bz
	}
	aJ = x
	aK = d
	aL = b
	aM = 0
	aN = 6139
	goto Q
bm:
	gu = m.Env.PyObject_GetAttr(m, b, cF)
	a = m.M
	o = gu
	goto bn
bo:
	gv = m.G31
	if o == gv {
		goto aa
	}
	gw = m.G30
	if o == gw {
		goto aa
	}
	gx = m.G5
	if o != gx {
		goto bA
	}
aa:
	gy = m.G31
	ea = base.B2i32(o == gy)
	goto U
bA:
	cH = 0
	cI = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cH <= cI {
		ea = cI
		goto U
	}
	O = d
	P = b
	Q = o
	R = cH
	S = 6130
	goto c
bu:
	cK = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cK {
		cL = cK
		goto bv
	}
	e = d
	f = b
	g = 6139
	goto a
j:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gZ = m.G35
	if c9 == gZ {
		goto bB
	}
	g0 = m.G35
	g1 = m.Env.PyType_IsSubtype(m, c9, g0)
	a = m.M
	if g1 == 0 {
		goto bC
	}
bB:
	da = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[2])))
	bB = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[19])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bB, g3)
	a = m.M
	if ag == 0 {
		goto bD
	}
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		y = ag
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = db + 1
	y = ag
ab:
	ha = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hb = m.G43
	if ha == hb {
		goto bE
	}
	ah = y
	U = 0
	dj = c + 84
	dk = -2147483648
bF:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dl
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = U
	h = Fn399(m, ah, dj, dk)
	a = m.M
	if U == dl {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto ac
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ac:
	if h != 0 {
		goto bG
	}
	e = i
	f = b
	g = 6142
	goto a
bw:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ad
	}
	gF = m.G11
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, cO, gG)
	a = m.M
	if gH != 0 {
		goto bH
	}
	e = d
	f = b
	g = 6139
	goto a
ad:
	cP = Fn410(m, bz)
	a = m.M
	if cP != 0 {
		x = cP
		goto Z
	}
	e = d
	f = b
	g = 6139
	goto a
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bx:
	gL = m.Env.PyObject_GetAttr(m, x, cQ)
	a = m.M
	K = gL
	goto by
bz:
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	cU = m.Env.PyObject_IsInstance(m, d, K)
	a = m.M
	if cU == -1 {
		O = d
		P = b
		Q = K
		R = 0
		S = 6139
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	if cU == 0 {
		i = d
		goto j
	}
	gM = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[27])))
	gN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if cY == 0 {
		goto bI
	}
	gO = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, d, cX)
	a = m.M
	p = gO
bJ:
	if p != 0 {
		goto bK
	}
	e = d
	f = b
	g = 6139
	goto a
bI:
	gP = m.Env.PyObject_GetAttr(m, d, cX)
	a = m.M
	p = gP
	goto bJ
bK:
	gQ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[28])))
	if p != cZ {
		goto bL
	}
	aZ = 1
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	if aZ == 0 {
		i = d
		goto j
	}
	gV = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[29])))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if c6 == 0 {
		goto bM
	}
	gX = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	bA = gX
bN:
	if bA != 0 {
		goto bO
	}
	e = d
	f = b
	g = 6140
	goto a
bL:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gR = m.G36
	if c0 == gR {
		gS = *(*int32)(unsafe.Add(a, uint32(p)+8))
		aZ = gS & 1
		goto v
	}
	gT = m.G35
	if c0 == gT {
		ir = *(*float64)(unsafe.Add(a, uint32(p)+8))
		aZ = base.F64_eq(ir, float64(0))
		goto v
	}
	c1 = 0
	gU = m.Env.PyObject_RichCompare(m, p, cZ, int32(2))
	a = m.M
	c2 = Fn423(m, gU)
	a = m.M
	if c1 <= c2 {
		aZ = c2
		goto v
	}
	O = d
	P = b
	Q = p
	R = c1
	S = 6139
	goto c
bM:
	gY = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	bA = gY
	goto bN
bO:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	i = bA
	goto j
bC:
	g7 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[30])))
	de = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < de {
		l = bC
		r = i
		s = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = de + 1
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[30])))
	l = g9
	r = i
	s = b
	goto b
bD:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto ai
	}
	g4 = m.G11
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, dc, g5)
	a = m.M
	if g6 != 0 {
		goto bP
	}
	e = i
	f = b
	g = 6142
	goto a
ai:
	dd = Fn410(m, bB)
	a = m.M
	if dd != 0 {
		y = dd
		goto ab
	}
	e = i
	f = b
	g = 6142
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bE:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < df {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = df + 1
bQ:
	dg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dg + 1
bR:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto aj
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aj:
	ah = bD
	U = bE
	dj = c + 80
	dk = 1
	goto bF
bG:
	if cJ == 0 {
		goto bS
	}
	hc = m.G31
	dr = base.B2i32(n == hc)
bT:
	if dr == 0 {
		goto bU
	}
	hd = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[31])))
	he = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dt == 0 {
		goto bV
	}
	hf = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, h, ds)
	a = m.M
	G = hf
bW:
	if G != 0 {
		goto bX
	}
	X = 6144
f:
	d9 = m.G1
	Fn388(m, d9+48999, X, d9+2422)
	a = m.M
	aR = 0
	aS = i
	aT = b
	aU = h
	goto R
bS:
	dq = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dq {
		dr = dq
		goto bT
	}
	X = 6143
	goto f
ak:
	O = i
	P = b
	Q = G
	R = h
	S = 6144
	goto c
al:
	ar = i
	as = b
	at = h
	au = h
	av = 6146
	aw = 0
	goto P
g:
	dP = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[2])))
	bH = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[16])))
	hx = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hw, bH, hx)
	a = m.M
	if ak == 0 {
		goto bY
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dQ {
		z = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ + 1
	z = ak
am:
	hB = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[23])))
	hC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if dU == 0 {
		goto bZ
	}
	hD = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, z, dT)
	a = m.M
	A = hD
b0:
	if A != 0 {
		goto b1
	}
	O = i
	P = b
	Q = z
	R = h
	S = 6148
	goto c
an:
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	goto g
bU:
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dC {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dC + 1
b2:
	dD = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[2])))
	bG = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[20])))
	hq = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bG, hq)
	a = m.M
	if aj == 0 {
		goto b3
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dE {
		V = aj
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dE + 1
	V = aj
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = V
	dH = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	a0 = m.Env.PyObject_VectorcallMethod(m, hv, c+80, int32(-2147483645), int32(0))
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ap:
	dK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dK {
		goto aq
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dL
	if dL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	if a0 != 0 {
		goto b4
	}
	X = 6146
	goto f
bV:
	hg = m.Env.PyObject_GetAttr(m, h, ds)
	a = m.M
	G = hg
	goto bW
bX:
	du = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[2])))
	bF = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[20])))
	hi = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bF, hi)
	a = m.M
	if ai == 0 {
		goto b5
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dv {
		L = ai
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv + 1
	L = ai
ar:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[10])))
	ho = m.Env.PyObject_SetItem(m, G, L, hn)
	a = m.M
	if 0 <= ho {
		goto b6
	}
	ar = i
	as = b
	at = G
	au = h
	av = 6144
	aw = L
	goto P
b5:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto b7
	}
	hj = m.G11
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, dw, hk)
	a = m.M
	if hl == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dx = Fn410(m, bF)
	a = m.M
	if dx == 0 {
		goto ak
	}
	L = dx
	goto ar
b6:
	dy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		goto g
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB == 0 {
		dO = L
		goto an
	}
	goto g
b3:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto b8
	}
	hr = m.G11
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dF, hs)
	a = m.M
	if ht == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dG = Fn410(m, bG)
	a = m.M
	if dG == 0 {
		goto al
	}
	V = dG
	goto ao
b4:
	dM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dM {
		goto g
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dN
	if dN != 0 {
		goto g
	}
	dO = a0
	goto an
bY:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto at
	}
	hy = m.G11
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_GivenExceptionMatches(m, dR, hz)
	a = m.M
	if hA != 0 {
		goto b9
	}
	X = 6148
	goto f
at:
	dS = Fn410(m, bH)
	a = m.M
	if dS != 0 {
		z = dS
		goto am
	}
	X = 6148
	goto f
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bZ:
	hE = m.Env.PyObject_GetAttr(m, z, dT)
	a = m.M
	A = hE
	goto b0
b1:
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto au
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dW
	if dW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	hF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hG = m.G43
	if hF == hG {
		goto ca
	}
	al = A
	d1 = c + 84
	W = 0
	d2 = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = W
	bK = Fn399(m, al, d1, d2)
	a = m.M
	if W == 0 {
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d3 {
		goto w
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d4
	if d4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		goto av
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	if bK != 0 {
		goto cc
	}
	X = 6148
	goto f
ca:
	bI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dX {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dX + 1
cd:
	dY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dY {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dY + 1
ce:
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dZ {
		goto aw
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d0
	if d0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	al = bI
	d1 = c + 80
	W = bJ
	d2 = 2
	goto cb
cc:
	a1 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a1 == 0 {
		d7 = 0
		a6 = d7
		a7 = i
		a8 = b
		a9 = h
		ba = d7
		bb = 6148
		bc = bK
		goto bk
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d8 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d8 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = bK
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = b
	aR = a1
	aS = i
	aT = b
	aU = h
	goto R
W:
	e2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[2])))
	bT = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[16])))
	ib = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bT, ib)
	a = m.M
	if ap == 0 {
		goto cg
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e3 {
		v = ap
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = e3 + 1
	v = ap
ax:
	ig = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[32])))
	ih = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if e7 == 0 {
		goto ch
	}
	ii = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, d, e6)
	a = m.M
	aa = ii
ci:
	if aa != 0 {
		goto cj
	}
	aJ = v
	aK = d
	aL = u
	aM = 0
	aN = 6134
	goto Q
bp:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto ay
	}
	hJ = m.G11
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, ef, hK)
	a = m.M
	if hL != 0 {
		goto ck
	}
	e = d
	f = b
	g = 6131
	goto a
ay:
	eg = Fn410(m, bL)
	a = m.M
	if eg != 0 {
		j = eg
		goto X
	}
	e = d
	f = b
	g = 6131
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bq:
	hP = m.Env.PyObject_GetAttr(m, b, eh)
	a = m.M
	t = hP
	goto br
cl:
	h8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h9 = m.G43
	if h8 == h9 {
		goto cm
	}
	ao = j
	Z = 0
	eN = -2147483645
	eO = c + 80 | 4
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Z
	eP = Fn399(m, ao, eO, eN)
	a = m.M
	if Z == 0 {
		goto x
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eQ {
		goto x
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eR
	if eR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	eS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eS {
		goto az
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eT
	if eT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	eU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eU {
		goto aA
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eV
	if eV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aA:
	eW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eW {
		goto aB
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eX
	if eX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	eY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eY {
		goto aC
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eZ
	if eZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	if eP != 0 {
		goto co
	}
	e = d
	f = b
	g = 6131
	goto a
cp:
	hU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hV = m.G36
	if hU != hV {
		goto cq
	}
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	if en <= 1073741823 {
		goto cr
	}
	B = k
y:
	hX = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[33])))
	hY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if et == 0 {
		goto cs
	}
	hZ = m.T0[et].(func(*base.Module, int32, int32) int32)(m, d, es)
	a = m.M
	N = hZ
ct:
	if N != 0 {
		goto cu
	}
	C = 0
	D = an
	E = B
	F = bM
	goto e
bs:
	hQ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[9])))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if ek == 0 {
		goto cv
	}
	hS = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, b, ej)
	a = m.M
	k = hS
cw:
	an = 6132
	if k != 0 {
		goto cp
	}
	el = an
	goto bt
cv:
	hT = m.Env.PyObject_GetAttr(m, b, ej)
	a = m.M
	k = hT
	goto cw
aD:
	if 1073741823 < bN {
		B = a2
		goto y
	}
	er = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = er
	if er != 0 {
		B = a2
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	B = a2
	goto y
cq:
	ep = m.Env.PyNumber_Long(m, k)
	a = m.M
	if ep != 0 {
		goto cx
	}
	eq = 0
	C = eq
	D = an
	E = eq
	F = k
	goto e
cr:
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = eo
	bN = eo
	a2 = k
	goto aD
cx:
	hW = *(*int32)(unsafe.Add(a, uint32(k)))
	bN = hW
	a2 = ep
	goto aD
cs:
	h0 = m.Env.PyObject_GetAttr(m, d, es)
	a = m.M
	N = h0
	goto ct
cu:
	q = Fn620(m, B, N)
	a = m.M
	if q == 0 {
		C = 0
		D = an
		E = B
		F = N
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto aE
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ev
	if ev != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	ew = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ew {
		goto aF
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ex
	if ex != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	h1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h2 = m.G17
	if h1 != h2 {
		goto cy
	}
	ey = *(*int32)(unsafe.Add(a, uint32(q)))
	if ey <= 1073741823 {
		goto cz
	}
	H = q
z:
	h4 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[13])))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if eD == 0 {
		goto cA
	}
	h6 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, b, eC)
	a = m.M
	Y = h6
cB:
	if Y != 0 {
		goto cl
	}
	eE = 0
	C = eE
	D = 6133
	E = eE
	F = H
	goto e
aG:
	if 1073741823 < bO {
		H = a3
		goto z
	}
	eB = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eB
	if eB != 0 {
		H = a3
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	H = a3
	goto z
cy:
	eA = m.Env.PyObject_Str(m, q)
	a = m.M
	if eA != 0 {
		goto cC
	}
	C = q
	D = an
	E = 0
	F = bM
	goto e
cz:
	ez = ey + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ez
	bO = ez
	a3 = q
	goto aG
cC:
	h3 = *(*int32)(unsafe.Add(a, uint32(q)))
	bO = h3
	a3 = eA
	goto aG
cA:
	h7 = m.Env.PyObject_GetAttr(m, b, eC)
	a = m.M
	Y = h7
	goto cB
cm:
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eJ {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ + 1
cD:
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eK {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK + 1
cE:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	ao = bR
	Z = bS
	eN = 4
	eO = c + 80
	goto cn
co:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e0 {
		goto aI
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	if e1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aI:
	u = eP
	goto W
cg:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto aJ
	}
	ic = m.G11
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, e4, id)
	a = m.M
	if ie != 0 {
		goto cF
	}
	e = d
	f = u
	g = 6134
	goto a
aJ:
	e5 = Fn410(m, bT)
	a = m.M
	if e5 != 0 {
		v = e5
		goto ax
	}
	e = d
	f = u
	g = 6134
	goto a
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
ch:
	ij = m.Env.PyObject_GetAttr(m, d, e6)
	a = m.M
	aa = ij
	goto ci
cj:
	ik = *(*int32)(unsafe.Add(a, uint32(v)+4))
	il = m.G43
	if ik == il {
		goto cG
	}
	aq = v
	fc = c + 84
	ab = 0
	fd = -2147483647
cH:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ab
	bW = Fn399(m, aq, fc, fd)
	a = m.M
	if ab == 0 {
		goto A
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fe {
		goto A
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ff
	if ff != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	fg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fg {
		goto aK
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fh
	if fh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	fi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fi {
		goto aL
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fj
	if fj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aL:
	if bW != 0 {
		goto cI
	}
	e = d
	f = u
	g = 6134
	goto a
cG:
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < e8 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = e8 + 1
cJ:
	e9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < e9 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = e9 + 1
cK:
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aM:
	aq = bU
	fc = c + 80
	ab = bV
	fd = 2
	goto cH
cI:
	a4 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a4 == 0 {
		O = d
		P = u
		Q = bW
		R = 0
		S = 6134
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fk {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fk + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = bW
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = u
	l = a4
	r = d
	s = u
	goto b
bj:
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fm
	a5 = 0
	if fm != 0 {
		ax = a5
		ay = ar
		az = as
		aA = au
		aB = a5
		aC = av
		aD = aw
		goto p
	}
	fn = a5
	fo = ar
	fp = as
	fq = at
	fr = au
	fs = av
	ft = a5
	fu = aw
	goto S
}
func Fn1344(m *base.Module) int32 {
	a := m.M
	var bu, b, am, c, A, bv, bw, bx, by, bz, bA, an, Y, bB, bC, bD int32
	var bE, ao, t, bF, bG, bH, bI, bJ, bK, bL, ap, u, bM, bN, bO, bP int32
	var bQ, bR, bS, aq, v, bT, bU, bV, bW, bX, bY, bZ, ar, Z, b0, b1 int32
	var b2, b3, as, aa, b4, b5, b6, b7, at, ab, b8, b9, ca, cb, au, p int32
	var cc, cd, ce, cf, cg, ch, ci, av, B, cj, ck, cl, cm, cn, co, aw int32
	var e, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, ax, k, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var ay, ac, cS, cT, cU, cV, az, l, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, aA, J, c5, c6, c7, c8, c9, aB, w, da, db, aC, aD, dc, dd int32
	var de, aE, C, df, dg, dh, di, dj, dk, aF, K, dl, dm, dn, do, dp int32
	var aG, L, dq, dr, ds, dt, du, aH, N, dv, dw, dx, dy, dz, aI, j int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aJ, g, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aK, x, d1 int32
	var d2, d3, aL, d4, d5, d6, aM, O, d7, d8, d9, ea, eb, aN, q, ec int32
	var ed, ee, ef, eg, eh, ei, ej, aO, ad, ek, el, em, en, aP, r, eo int32
	var ep, eq, er, es, et, aQ, P, eu, ev, ew, ex, ey, aR, h, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aS, ae, eO int32
	var eP, eQ, eR, aT, Q, eS, eT, eU, eV, eW, aU, R, eX, aV, eY, eZ int32
	var e0, aW, S, e1, aX, e2, e3, e4, aY, T, e5, aZ, e6, e7, e8, a0 int32
	var U, e9, a1, fa, fb, fc, a2, y, fd, fe, ff, fg, fh, fi, fj, a3 int32
	var n, fk, fl, fm, fn, fo, fp, fq, fr, fs, a4, D, ft, fu, aj, fv int32
	var fw, fx, a5, o, fy, fz, fA, fB, fC, fD, fE, fF, fG, a6, E, fH int32
	var fI, fJ, fK, fL, fM, a7, F, fN, fO, fP, fQ, fR, fS, a8, V, fT int32
	var fU, fV, fW, fX, a9, G, fY, fZ, f0, f1, f2, f3, ba, f, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, bb, bc, gh, gi, gj int32
	var bd, i, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int32
	var be, af, gz, gA, gB, gC, bf, ag, gD, gE, gF, gG, bg, d, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, bh, s, g1, g2, g3, g4, g5, g6, g7, g8, bi, H, g9, ha int32
	var hb, hc, hd, he, bj, ah, hf, hg, hh, hi, bk, z, hj, hk, hl, hm int32
	var hn, ho, hp, bl, W, hq, hr, hs, ht, hu, bm, X, hv, hw, hx, hy int32
	var hz, bn, I, hA, hB, hC, hD, hE, hF, bo, bp, bq, ak, br, al, bs int32
	var bt, ai int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int64
	bu = m.G0
	b = bu - 528
	m.G0 = b
	am = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ai = am
		goto b
	}
	A = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bx
	hG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hG
	by = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
	an = Fn1371(m, b+440, b+448, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[41]))) = an
	if an == 0 {
		goto a
	}
	Y = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bB
	hH = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hH
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[38])))
	bD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[44])))
	bE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[45])))
	ao = Fn1371(m, b+432, b+448, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[46]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bI
	hI = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hI
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51])))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	ap = Fn1371(m, b+424, b+448, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53]))) = ap
	if ap == 0 {
		goto a
	}
	u = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bP
	hJ = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hJ
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57])))
	aq = Fn1371(m, b+416, b+448, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58]))) = aq
	if aq == 0 {
		goto a
	}
	v = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bW
	hK = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hK
	bX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	ar = Fn1371(m, b+408, b+448, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62]))) = ar
	if ar == 0 {
		goto a
	}
	Z = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b0
	hL = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hL
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[38])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[65])))
	as = Fn1371(m, b+400, b+448, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[66]))) = as
	if as == 0 {
		goto a
	}
	aa = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b4
	hM = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hM
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[38])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[69])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[70])))
	at = Fn1371(m, b+392, b+448, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[71]))) = at
	if at == 0 {
		goto a
	}
	ab = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b8
	hN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hN
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[38])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[69])))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[73])))
	au = Fn1371(m, b+384, b+448, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[74]))) = au
	if au == 0 {
		goto a
	}
	p = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cf
	hO = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hP
	cg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	av = Fn1371(m, b+376, b+448, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82]))) = av
	if av == 0 {
		goto a
	}
	B = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cl
	hQ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hQ
	cm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	cn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	co = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	aw = Fn1371(m, b+368, b+448, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89]))) = aw
	if aw == 0 {
		goto a
	}
	e = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cw
	hR = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = base.I64_rotl(hR, int64(32))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	hS = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hS
	ax = Fn1371(m, b+360, b+448, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))) = ax
	if ax == 0 {
		goto a
	}
	k = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	hT = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hT
	ay = Fn1371(m, b+352, b+448, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115]))) = ay
	if ay == 0 {
		goto a
	}
	ac = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cS
	hU = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hU
	cT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[38])))
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[117])))
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[118])))
	az = Fn1371(m, b+344, b+448, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[119]))) = az
	if az == 0 {
		goto a
	}
	l = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = c1
	hV = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hV
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	aA = Fn1371(m, b+336, b+448, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128]))) = aA
	if aA == 0 {
		goto a
	}
	J = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = c6
	hW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hW
	c7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	c8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[130])))
	c9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[131])))
	aB = Fn1371(m, b+328, b+448, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[132]))) = aB
	if aB == 0 {
		goto a
	}
	w = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = da
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = db
	aC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aD
	hX = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hX
	dc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[135])))
	de = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	aE = Fn1371(m, b+320, b+448, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137]))) = aE
	if aE == 0 {
		goto a
	}
	C = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dh
	hY = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hY
	di = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	dj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	aF = Fn1371(m, b+312, b+448, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[141]))) = aF
	if aF == 0 {
		goto a
	}
	K = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dm
	hZ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hZ
	dn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	do = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	dp = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[144])))
	aG = Fn1371(m, b+304, b+448, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[145]))) = aG
	if aG == 0 {
		goto a
	}
	L = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dr
	h0 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h0
	ds = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	dt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	du = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148])))
	aH = Fn1371(m, b+296, b+448, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[149]))) = aH
	if aH == 0 {
		goto a
	}
	N = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dw
	h1 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h1
	dx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[38])))
	dy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[152])))
	dz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[153])))
	aI = Fn1371(m, b+288, b+448, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154]))) = aI
	if aI == 0 {
		goto a
	}
	j = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	dK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	h2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h2
	aJ = Fn1371(m, b+280, b+448, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159]))) = aJ
	if aJ == 0 {
		goto a
	}
	g = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dS
	h3 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = base.I64_rotl(h3, int64(32))
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dX
	h4 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h4
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	aK = Fn1371(m, b+272, b+448, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172]))) = aK
	if aK == 0 {
		goto a
	}
	x = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = d3
	aL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aL
	h5 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h5
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	aM = Fn1371(m, b+264, b+448, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[176]))) = aM
	if aM == 0 {
		goto a
	}
	O = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = d8
	h6 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h6
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	ea = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[178])))
	eb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[179])))
	aN = Fn1371(m, b+256, b+448, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[180]))) = aN
	if aN == 0 {
		goto a
	}
	q = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eg
	h7 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h7
	eh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	ei = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[183])))
	ej = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[184])))
	aO = Fn1371(m, b+248, b+448, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[185]))) = aO
	if aO == 0 {
		goto a
	}
	ad = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ek
	h8 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h8
	el = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[38])))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[139])))
	en = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[187])))
	aP = Fn1371(m, b+240, b+448, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[188]))) = aP
	if aP == 0 {
		goto a
	}
	r = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eq
	h9 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = base.I64_rotl(ib, int64(32))
	er = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	es = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[190])))
	et = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[191])))
	aQ = Fn1371(m, b+232, b+448, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192]))) = aQ
	if aQ == 0 {
		goto a
	}
	P = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ev
	ic = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ic
	ew = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[38])))
	ex = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[195])))
	ey = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[196])))
	aR = Fn1371(m, b+224, b+448, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[197]))) = aR
	if aR == 0 {
		goto a
	}
	h = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eK
	id = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = id
	eL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	eM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	eN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	aS = Fn1371(m, b+216, b+448, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205]))) = aS
	if aS == 0 {
		goto a
	}
	ae = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eO
	ie = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ie
	eP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[38])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[152])))
	eR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[207])))
	aT = Fn1371(m, b+208, b+448, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[208]))) = aT
	if aT == 0 {
		goto a
	}
	Q = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eT
	ig = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ig
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[38])))
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[211])))
	eW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[88])))
	aU = Fn1371(m, b+200, b+448, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[212]))) = aU
	if aU == 0 {
		goto a
	}
	R = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eX
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aV
	ih = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ih
	eY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	eZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[215])))
	e0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[216])))
	aW = Fn1371(m, b+192, b+448, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[217]))) = aW
	if aW == 0 {
		goto a
	}
	S = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = e1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aX
	ii = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ii
	e2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[38])))
	e3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[219])))
	e4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[220])))
	aY = Fn1371(m, b+184, b+448, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[221]))) = aY
	if aY == 0 {
		goto a
	}
	T = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = e5
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aZ
	ij = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ij
	e6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	e7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[223])))
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[224])))
	a0 = Fn1371(m, b+176, b+448, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[225]))) = a0
	if a0 == 0 {
		goto a
	}
	U = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = e9
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = a1
	ik = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ik
	fa = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[38])))
	fb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[227])))
	fc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[228])))
	a2 = Fn1371(m, b+168, b+448, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[229]))) = a2
	if a2 == 0 {
		goto a
	}
	y = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fg
	il = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = il
	fh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	fi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[233])))
	fj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[234])))
	a3 = Fn1371(m, b+160, b+448, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[235]))) = a3
	if a3 == 0 {
		goto a
	}
	n = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fp
	im = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = im
	fq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	fr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[239])))
	fs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	a4 = Fn1371(m, b+152, b+448, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[241]))) = a4
	if a4 == 0 {
		goto a
	}
	D = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fu
	aj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aj
	in = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = in
	fv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	fw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[243])))
	fx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[244])))
	a5 = Fn1371(m, b+144, b+448, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[245]))) = a5
	if a5 == 0 {
		goto a
	}
	o = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fD
	io = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = io
	fE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	fF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	fG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248])))
	a6 = Fn1371(m, b+136, b+448, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[249]))) = a6
	if a6 == 0 {
		goto a
	}
	E = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fJ
	ip = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ip
	fK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[252])))
	fM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[253])))
	a7 = Fn1371(m, b+128, b+448, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[254]))) = a7
	if a7 == 0 {
		goto a
	}
	F = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fP
	iq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iq
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	fR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[257])))
	fS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[258])))
	a8 = Fn1371(m, b+120, b+448, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[259]))) = a8
	if a8 == 0 {
		goto a
	}
	V = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fU
	ir = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ir
	fV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[38])))
	fW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[261])))
	fX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[262])))
	a9 = Fn1371(m, b+112, b+448, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[263]))) = a9
	if a9 == 0 {
		goto a
	}
	G = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = f0
	is = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = is
	f1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[38])))
	f2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[265])))
	f3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[266])))
	ba = Fn1371(m, b+104, b+448, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[267]))) = ba
	if ba == 0 {
		goto a
	}
	f = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gg
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bc
	it = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = it
	gh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	gi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	gj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	bd = Fn1371(m, b+96, b+448, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278]))) = bd
	if bd == 0 {
		goto a
	}
	i = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gv
	iu = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iu
	gw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	gx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283])))
	gy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[284])))
	be = Fn1371(m, b+88, b+448, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285]))) = be
	if be == 0 {
		goto a
	}
	af = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gz
	iv = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	gA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[38])))
	gB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[288])))
	gC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[289])))
	bf = Fn1371(m, b+80, b+448, gA, gB, gC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[290]))) = bf
	if bf == 0 {
		goto a
	}
	ag = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gD
	iw = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	gE = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[292])))
	gG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[293])))
	bg = Fn1371(m, b+72, b+448, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[294]))) = bg
	if bg == 0 {
		goto a
	}
	d = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gO
	ix = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = base.I64_rotl(ix, int64(32))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305])))
	iy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iy
	bh = Fn1371(m, b+64, b+448, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307]))) = bh
	if bh == 0 {
		goto a
	}
	s = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = g5
	iz = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iz
	g6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	g7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[310])))
	g8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[311])))
	bi = Fn1371(m, b+56, b+448, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[312]))) = bi
	if bi == 0 {
		goto a
	}
	H = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hb
	iA = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iA
	hc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	hd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[317])))
	he = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[318])))
	bj = Fn1371(m, b+48, b+448, hc, hd, he, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[319]))) = bj
	if bj == 0 {
		goto a
	}
	ah = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hf
	iB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iB
	hg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[38])))
	hh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[321])))
	hi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[322])))
	bk = Fn1371(m, b+40, b+448, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[323]))) = bk
	if bk == 0 {
		goto a
	}
	z = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = hm
	iC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iC
	hn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	ho = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[325])))
	hp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[326])))
	bl = Fn1371(m, b+32, b+448, hn, ho, hp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[327]))) = bl
	if bl == 0 {
		goto a
	}
	W = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hr
	iD = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iD
	hs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[38])))
	ht = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[329])))
	hu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[330])))
	bm = Fn1371(m, b+24, b+448, hs, ht, hu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[331]))) = bm
	if bm == 0 {
		goto a
	}
	X = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hw
	iE = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iE
	hx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[38])))
	hy = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[80])))
	hz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[333])))
	bn = Fn1371(m, b+16, b+448, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[334]))) = bn
	if bn == 0 {
		goto a
	}
	I = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hC
	iF = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iF
	hD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[38])))
	hE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[337])))
	hF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[338])))
	bo = Fn1371(m, b+8, b+448, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[339]))) = bo
	if bo == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		ai = 0
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	ak = 0
	if bq == ak {
		bt = ak
		goto c
	}
	ai = ak
b:
	m.G0 = b + 528
	return ai
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = bt
	goto b
a:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		ai = am
		goto b
	}
	al = -1
	bs = br + al
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		ai = al
		goto b
	}
	bt = al
	goto c
}
func Fn10956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, j, cC, U, V, am, an, aN, ao, aO, ap, aP, aq, aQ, ar int32
	var aR, cD, cE, aS, cF, aT, cG, aU, r, aV, cH, aW, cI, aX, s, aY int32
	var cJ, aZ, cK, a0, t, a1, cL, a2, cM, a3, u, a4, cN, a5, cO, a6 int32
	var v, a7, W, a8, w, a9, X, ba, x, bb, cP, bc, cQ, bd, y, cR int32
	var as, cS, at, cT, au, cU, Y, be, av, aw, bf, ax, bg, ay, bh, az int32
	var bi, cV, bj, cW, bk, bl, cX, bm, cY, cZ, c0, z, c1, bn, c2, bo int32
	var c3, c4, Z, bp, aa, bq, c5, br, c6, K, c7, L, c8, bs, bt, c9 int32
	var da, db, A, B, C, D, E, F, G, H, bu, h, bv, dc, dd, de int32
	var df, ab, bw, bx, by, bz, bA, dg, aA, dh, N, bB, bC, di, dj, dk int32
	var bD, d, dl, bE, dm, bF, dn, do, e, bG, bH, bI, dp, dq, aB, aC int32
	var bJ, bK, bL, bM, f, c, bN, bO, dr, k, bP, i, bQ, bR, bS, bT int32
	var bU, bV, bW, ds, aD, dt, O, bX, bY, du, dv, dw, bZ, ac, P, b0 int32
	var b1, g, dx, dy, aE, aF, b2, b3, b4, b5, l, I, b6, b7, dz, n int32
	var b8, ad, b9, ca, cb, cc, cd, ce, cf, cg, dA, ch, dB, ci, dC, dD int32
	var aG, aH, aI, aJ, ae, cj, ck, o, p, q, cl, cm, af, Q, cn, aK int32
	var co, cp, R, S, cq, cr, ag, cs, T, aL, ah, ct, cu, cv, ai, aj int32
	var dE, dF, dG, ak, aM, al, cw, cx, cy, cz, cA int32
	var J, dH, dI, dJ, dK, dL, dM int64
	_, _, _ = c8, db, dG
	cB = m.G0
	b = cB - 176
	m.G0 = b
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	j = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	dH = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	V = 0
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < V {
		ak = V
		goto e
	}
	if am == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 8353
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 30434
	c8 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto M
	}
	bs = L + 6331
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	if l2 < 4 {
		goto O
	}
	bt = 5
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, L+123345, b)
	a = m.M
	ak = 0
e:
	aM = ak
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b+128+aM)))
	if al == 0 {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cw {
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cx
	if cx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
f:
	cy = aM + 4
	if cy != 48 {
		aM = cy
		goto Q
	}
	cz = m.G1
	Fn10781(m, cz+8253, 75, cz+933)
	a = m.M
	cA = 0
R:
	m.G0 = b + 176
	return cA
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 8353
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 30434
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, aj+123345, b+32)
	a = m.M
	ak = V
	goto e
a:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	h = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
S:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ab = m.Env.PyObject_VectorcallMethod(m, df, b+64, int32(-2147483646), int32(0))
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if ab != 0 {
		goto T
	}
	ag = 83
g:
	cs = m.G1
	Fn10781(m, cs+8253, ag, cs+933)
	a = m.M
	T = 0
c:
	aL = 0
U:
	ah = *(*int32)(unsafe.Add(a, uint32(b+128+aL)))
	if ah == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	cv = aL + 4
	if cv != 48 {
		aL = cv
		goto U
	}
	cA = T
	goto R
n:
	switch l2 + -4 {
	case 0:
		av = 0
		goto u
	case 1:
		goto V
	default:
		goto L
	}
o:
	cD = m.G1
	cE = Fn10947(m, l3, l1+l2<<2, b+64, b+128, l2, am, cD+8353)
	a = m.M
	if cE < 0 {
		ak = V
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aS != 0 {
		r = aS
		goto W
	}
	cF = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aT {
		goto X
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aT + 1
X:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	r = aU
W:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aV != 0 {
		s = aV
		goto Y
	}
	cH = m.G30
	aW = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aW {
		goto Z
	}
	cI = m.G30
	*(*int32)(unsafe.Add(a, uint32(cI))) = aW + 1
Z:
	aX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	s = aX
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY != 0 {
		t = aY
		goto aa
	}
	cJ = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aZ {
		goto ab
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aZ + 1
ab:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a0
	t = a0
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a1 != 0 {
		u = a1
		goto ac
	}
	cL = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < a2 {
		goto ad
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = a2 + 1
ad:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	u = a3
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a4 != 0 {
		v = a4
		goto ae
	}
	cN = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < a5 {
		goto af
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = a5 + 1
af:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a6
	v = a6
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a7 != 0 {
		w = a7
		goto ag
	}
	W = *(*int32)(unsafe.Add(a, uint32(U)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a8 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a8 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = W
	w = W
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a9 != 0 {
		x = a9
		goto ai
	}
	X = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = X
	x = X
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bb != 0 {
		y = bb
		goto ak
	}
	cP = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < bc {
		goto al
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bc + 1
al:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bd
	y = bd
ak:
	if 3 < uint32(l2) {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if cR != 0 {
		goto am
	}
	ai = l2
	goto b
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	goto o
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	goto p
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	goto q
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	goto r
K:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = an
	goto s
am:
	as = l2 + 1
	if as == 4 {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+128+as<<2)))
	if cS == 0 {
		ai = as
		goto b
	}
	at = l2 + 2
	if at == 4 {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+128+at<<2)))
	if cT == 0 {
		ai = at
		goto b
	}
	au = l2 + 3
	if au == 4 {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+128+au<<2)))
	if cU == 0 {
		ai = au
		goto b
	}
	A = y
	B = r
	C = w
	D = x
	E = s
	F = t
	G = u
	H = v
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bf {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bf + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bg {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bg + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bi + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = az
	if av != 0 {
		bl = av
		goto aw
	}
	cV = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bj {
		goto ax
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = bj + 1
ax:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = bk
aw:
	cX = m.G30
	bm = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bm {
		goto ay
	}
	cY = m.G30
	*(*int32)(unsafe.Add(a, uint32(cY))) = bm + 1
ay:
	cZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	c0 = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(c0)))
	if z < 1073741824 {
		goto az
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
aA:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c2
v:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c4
	Z = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bp + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bq + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aa
	c5 = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < br {
		goto aD
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = br + 1
aD:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	c7 = m.G30
	A = K
	B = bl
	C = Z
	D = aa
	E = c7
	F = K
	G = K
	H = K
	goto a
V:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = be + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	av = Y
	goto u
aF:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = z + 2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	if 1073741821 < z {
		goto v
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = z + 3
	goto v
az:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bn
	if z != 1073741823 {
		goto aF
	}
	goto aA
M:
	bs = L + 7301
	goto N
O:
	bt = 4
	goto P
T:
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	bA = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[348])))
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[349])))
	dh = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aA, dh)
	a = m.M
	if N == 0 {
		goto aG
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		d = N
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bB + 1
	d = N
x:
	dl = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[350])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bF == 0 {
		goto aH
	}
	dn = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, d, bE)
	a = m.M
	e = dn
aI:
	if e != 0 {
		goto aJ
	}
	bG = 0
	aH = bG
	aI = 84
	aJ = bG
	ae = d
aK:
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	if aH == 0 {
		af = aI
		Q = aJ
		goto i
	}
	o = aH
	p = aI
	q = aJ
d:
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		af = p
		Q = q
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		af = p
		Q = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	af = p
	Q = q
i:
	cn = m.G1
	Fn10781(m, cn+8253, af, cn+933)
	a = m.M
	aK = 0
	if Q == aK {
		T = aK
		goto c
	}
	R = aK
	S = Q
z:
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cq {
		T = R
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cr
	if cr != 0 {
		T = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	T = R
	goto c
aG:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto A
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bC, dj)
	a = m.M
	if dk != 0 {
		goto aL
	}
	ag = 84
	goto g
A:
	bD = Fn10802(m, aA)
	a = m.M
	if bD != 0 {
		d = bD
		goto x
	}
	ag = 84
	goto g
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aH:
	do = m.Env.PyObject_GetAttr(m, d, bE)
	a = m.M
	e = do
	goto aI
B:
	cp = m.G1
	Fn10781(m, cp+8253, co, cp+933)
	a = m.M
	R = 0
	S = i
	goto z
j:
	co = 90
	goto B
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = m.G43
	if dp == dq {
		goto aM
	}
	f = e
	c = 0
	bN = b + 64 | 4
	bO = -2147483642
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dr = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[351])))
	if k == 0 {
		goto aO
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bP + 1
aP:
	i = m.Env.PyObject_Vectorcall(m, f, bN, bO, k)
	a = m.M
	if c == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto D
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if i != 0 {
		goto aQ
	}
	ag = 84
	goto g
aM:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
aR:
	bK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bK + 1
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto F
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	f = aB
	c = aC
	bN = b + 64
	bO = 7
	goto aN
l:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G43
	if dx == dy {
		goto aT
	}
	l = 0
	I = g
	b6 = b + 64 | 4
	b7 = -2147483645
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	dz = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[352])))
	if n == 0 {
		goto aV
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b8 + 1
aW:
	ad = m.Env.PyObject_Vectorcall(m, I, b6, b7, n)
	a = m.M
	if l == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cb {
		goto G
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cc
	if cc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	cd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cd {
		goto H
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ce
	if ce != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	if ad == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		goto I
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg
	if cg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	dA = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[353])))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if ci == 0 {
		goto aX
	}
	dC = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, i, ch)
	a = m.M
	aG = dC
aY:
	if aG != 0 {
		R = aG
		S = i
		goto z
	}
	co = 92
	goto B
aO:
	ac = 84
	P = 0
	if c == P {
		o = f
		p = ac
		q = P
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		o = f
		p = ac
		q = P
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		o = f
		p = ac
		q = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	p = ac
	q = P
	goto d
aQ:
	bW = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[348])))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[354])))
	dt = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aD, dt)
	a = m.M
	if O == 0 {
		goto aZ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		g = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
	g = O
	goto l
aZ:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto a0
	}
	du = m.G11
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bY, dv)
	a = m.M
	if dw == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bZ = Fn10802(m, aD)
	a = m.M
	if bZ != 0 {
		g = bZ
		goto l
	}
	goto j
aT:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b2 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b2 + 1
a1:
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
a2:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto J
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	l = aF
	I = aE
	b6 = b + 64
	b7 = 4
	goto aU
aV:
	aH = l
	aI = 90
	aJ = i
	ae = I
	goto aK
aX:
	dD = m.Env.PyObject_GetAttr(m, i, ch)
	a = m.M
	aG = dD
	goto aY
}
func Fn11054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, fz, b, fA, a2, a3, bR, fB, fC, Q, aw, fD, fE, fF, ax, bS int32
	var c, E, fG, bT, fH, bU, fI, ay, fJ, fK, fL, bV, bW, fM, v, bX int32
	var fN, fO, fP, fQ, bY, bZ, b0, b1, b2, b3, b4, b5, R, fR, a4, S int32
	var fS, b6, a5, b7, a6, b8, fT, T, n, o, fU, b9, fV, ca, fW, fX int32
	var w, cb, cc, cd, fY, fZ, d, ce, a7, cf, cg, ch, f0, ci, f1, f2 int32
	var az, f3, f4, ad, a8, cj, ck, k, p, aA, cl, f5, i, f6, U, f7 int32
	var x, f8, f9, ga, ae, a9, ba, cm, cn, bb, bc, co, bd, gb, be, cp int32
	var gc, cq, bf, cr, bg, bh, cs, ct, bi, cu, gd, q, aB, cv, cw, cx int32
	var cy, cz, cA, F, ge, bj, V, gf, cB, bk, gg, gh, cC, cD, cE, ac int32
	var aC, aD, gi, gj, aE, cF, cG, cH, cI, aF, aG, aH, aI, cJ, cK, cL int32
	var gk, W, K, gl, cM, gm, gn, gp, gq, gr, bl, cN, bm, cO, gs, cP int32
	var bn, cQ, gt, gu, bo, cR, r, cS, cT, cU, gv, gw, aJ, cV, cW, cX int32
	var cY, gx, cZ, gy, bp, c0, c1, bq, c2, c3, c4, br, c5, c6, c7, c8 int32
	var aK, c9, da, db, dc, dd, af, gz, de, gA, df, gB, gC, aL, dg, dh int32
	var gD, gE, gF, gG, gH, gI, bs, ag, ah, ai, aj, bt, L, di, aM, dj int32
	var dk, dl, dm, ak, dn, do, dp, bu, dq, gJ, X, G, H, gK, dr, gL int32
	var ds, gM, gN, y, dt, gO, gP, l, du, bv, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, gQ, gR, gS, gT, al, am, gU, j, gV, Y, gW int32
	var z, gX, gY, gZ, an, bw, bx, dG, dH, by, bz, dI, bA, g0, bB, dJ int32
	var g1, dK, bC, dL, bD, bE, dM, dN, bF, dO, g2, s, aN, g3, g4, g5 int32
	var g6, aO, dP, Z, dQ, dR, dS, g7, dT, g8, g9, dU, ha, hb, hc, hd int32
	var he, dV, dW, dX, dY, hf, hg, hh, hi, hj, hk, hl, dZ, t, d0, d1 int32
	var d2, hm, hn, aP, d3, d4, d5, d6, ho, d7, hp, bG, d8, d9, ea, eb int32
	var bH, ec, ed, ee, ef, eg, aQ, eh, ei, ej, ek, ao, hq, el, hr, em int32
	var hs, ht, aR, en, eo, hu, hv, hw, hx, hy, hz, bI, ep, eq, er, es int32
	var bJ, et, eu, ev, ew, ex, hA, hB, ap, ey, ez, eA, eB, eC, eD, eE int32
	var aa, hC, bK, ab, hD, eF, bL, eG, bM, eH, hE, aS, aT, aU, hF, eI int32
	var hG, eJ, hH, hI, A, eK, hJ, hK, aV, eL, bN, eM, eN, eO, eP, eQ int32
	var eR, aq, eS, hL, eT, hM, hN, hO, hP, hQ, eU, eV, eW, eX, hR, hS int32
	var hT, hU, hV, hW, hX, eY, u, eZ, e0, e1, hY, hZ, aW, e2, e3, e4 int32
	var e5, e6, e7, h0, e8, e9, fa, h1, aX, fb, fc, h2, h3, h4, h5, h6 int32
	var h7, bO, fd, fe, ff, fg, bP, fh, B, C, D, aY, fi, fj, N, O int32
	var P, aZ, fk, fl, ar, as, at, a0, fm, fn, fo, fp, fq, fr, e, f int32
	var g, h, fs, ft, fu, fv, J, I, a1, fw, fx, fy, au, av int32
	var h8 int64
	_, _, _ = fF, fL, gj
	bQ = 0
	fz = m.G0
	b = fz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bQ
	fA = m.G1
	h8 = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h8
	if l3 == bQ {
		goto O
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 < 0 {
		goto e
	}
	if a2 == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 41050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 123923
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, ay+123345, b)
	a = m.M
e:
	fy = m.G1
	Fn10781(m, fy+41001, 977, fy+933)
	a = m.M
	au = 0
	av = b
h:
	m.G0 = av + 112
	return au
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto aB
	}
	bX = 0
	N = bX
	O = bX
	P = 978
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		ar = N
		as = O
		at = P
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fk {
		ar = N
		as = O
		at = P
		goto j
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fl
	if fl != 0 {
		ar = N
		as = O
		at = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ar = N
	as = O
	at = P
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fm {
		goto n
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fn
	if fn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	fo = m.G1
	Fn10781(m, fo+41001, at, fo+933)
	a = m.M
	e = 0
	f = b
	g = ar
	h = as
a:
	if h == 0 {
		goto o
	}
	fs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fs {
		goto o
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ft
	if ft != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		J = e
		I = f
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		J = e
		I = f
		goto g
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		J = e
		I = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	J = e
	I = f
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+60))
	if a1 == 0 {
		au = J
		av = I
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fw {
		au = J
		av = I
		goto h
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fx
	if fx != 0 {
		au = J
		av = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	au = J
	av = I
	goto h
aC:
	fM = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	v = fM
	goto Q
aD:
	if Q == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto e
p:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	fG = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[356])))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if bU == E {
		goto aC
	}
	fI = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	v = fI
	goto Q
O:
	if l2 != 1 {
		goto aA
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bS {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bS + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	c = ax
	goto p
P:
	fB = m.G1
	fC = Fn10947(m, l3, l1+l2<<2, b+64, b+60, l2, a2, fB+41050)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fC < 0 {
		goto aD
	}
	if l2 != 0 {
		c = Q
		goto p
	}
	if Q != 0 {
		c = Q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 41050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 123923
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, aw+123345, b+32)
	a = m.M
	goto e
az:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	goto P
R:
	fp = m.G5
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < fq {
		e = fp
		f = b
		g = l
		h = d
		goto a
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = fq + 1
	e = fr
	f = b
	g = l
	h = d
	goto a
aB:
	fN = m.G31
	if v == fN {
		goto S
	}
	fO = m.G30
	if v == fO {
		goto S
	}
	fP = m.G5
	if v != fP {
		goto aG
	}
S:
	fQ = m.G31
	b0 = base.B2i32(v == fQ)
aH:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	if b0 == 0 {
		goto aI
	}
	b3 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < b4 {
		J = b3
		I = b
		goto g
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4 + 1
	J = b5
	I = b
	goto g
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		N = B
		O = C
		P = D
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fi {
		N = B
		O = C
		P = D
		goto i
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fj
	if fj != 0 {
		N = B
		O = C
		P = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	N = B
	O = C
	P = D
	goto i
aG:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if bY <= bZ {
		b0 = bZ
		goto aH
	}
	B = bY
	C = 0
	D = 978
	goto d
aI:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(R)+92))
	a4 = fR
aJ:
	S = *(*int32)(unsafe.Add(a, uint32(a4)))
	if S == 0 {
		goto aK
	}
	fS = m.G5
	if S != fS {
		goto aL
	}
aK:
	b6 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if b6 != 0 {
		a4 = b6
		goto aJ
	}
	a5 = 0
	T = a5
	n = a5
	o = a5
aM:
	fU = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[357])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if ca == 0 {
		goto aN
	}
	fW = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	w = fW
aO:
	cb = 982
	if w != 0 {
		goto aP
	}
	k = 0
	p = cb
f:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	cl = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if cl == aA {
		i = 0
		goto aQ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	i = f5
aQ:
	f6 = m.G74
	U = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = m.G75
	if i == U {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(f7)))
	if i == x {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+84))
	if -1 < f9 {
		goto U
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if ga&64 == 0 {
		goto U
	}
	if U == 0 {
		goto aR
	}
	ae = 1
	if i == U {
		q = ae
		goto b
	}
	if i == x {
		q = ae
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if a9 != 0 {
		goto aS
	}
	ba = i
aT:
	if ba == 0 {
		goto aU
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ba)+128))
	if cm != U {
		ba = cm
		goto aT
	}
	q = ae
b:
	aB = q
r:
	cC = aB
aV:
	if cC == 0 {
		goto aW
	}
q:
	cD = m.G1
	Fn10781(m, cD+41001, p, cD+933)
	a = m.M
	Fn10782(m, R, b+108, b+100, b+104)
	a = m.M
	cE = m.Env.PyThreadState_Get(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aD == 0 {
		goto V
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if gi == ac {
		goto V
	}
	gj = m.Env.PyException_SetTraceback(m, aD, ac)
	a = m.M
V:
	aE = *(*int32)(unsafe.Add(a, uint32(cE)+88))
	*(*int32)(unsafe.Add(a, uint32(cE)+88)) = aD
	if aE == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
s:
	if aC == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	aF = 986
	aG = b + 104
	aH = b + 100
	aI = b + 108
	if ac == 0 {
		ag = aG
		ah = aF
		ai = aH
		aj = aI
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		ag = aG
		ah = aF
		ai = aH
		aj = aI
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		ag = aG
		ah = aF
		ai = aH
		aj = aI
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ag = aG
	ah = aF
	ai = aH
	aj = aI
k:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = bt
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt
	L = ah
l:
	di = *(*int32)(unsafe.Add(a, uint32(R)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = T
	if aM == 0 {
		goto u
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dj {
		goto u
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dk
	if dk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		goto v
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	ak = 0
	if o == ak {
		B = ak
		C = k
		D = L
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		B = ak
		C = k
		D = L
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		B = ak
		C = k
		D = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	B = ak
	C = k
	D = L
	goto d
aL:
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b7 + 1
aX:
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b8 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b8 + 1
aY:
	fT = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	n = a6
	o = fT
	goto aM
aN:
	fX = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	w = fX
	goto aO
W:
	gK = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[358])))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if ds == 0 {
		goto aZ
	}
	gM = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, c, dr)
	a = m.M
	y = gM
a0:
	if y == 0 {
		goto X
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dt + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	l = m.Env.PyObject_VectorcallMethod(m, gP, b+64, int32(-2147483646), int32(0))
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	if du < 1073741824 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
w:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dy
	if l == dy {
		goto X
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	if G == dz {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dA {
		goto x
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dB
	if dB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if X == 0 {
		goto y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	if H == 0 {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dF
	if dF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	gQ = m.G31
	if l == gQ {
		goto Y
	}
	gR = m.G30
	if l == gR {
		goto Y
	}
	gS = m.G5
	if l != gS {
		goto a3
	}
Y:
	gT = m.G31
	ev = base.B2i32(l == gT)
a4:
	if ev != 0 {
		goto a5
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ew + 1
a6:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ap = m.Env.PyObject_VectorcallMethod(m, hB, b+64, int32(-2147483647), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto Z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ap != 0 {
		goto a7
	}
	ar = l
	as = d
	at = 1003
	goto j
a8:
	dp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dp {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dp + 1
a9:
	bu = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dq + 1
ba:
	gJ = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	X = V
	G = bu
	H = gJ
	goto W
aW:
	cL = *(*int32)(unsafe.Add(a, uint32(R)+88))
	gk = m.G70
	if cL == 0 {
		L = p
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	K = *(*int32)(unsafe.Add(a, uint32(gk)))
	if W == K {
		goto A
	}
	gl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gl)+84))
	if cM&67108864 == 0 {
		goto bb
	}
	gm = Fn10800(m, W, K)
	a = m.M
	bo = gm
aa:
	if bo == 0 {
		L = p
		goto l
	}
A:
	cR = m.G1
	Fn10781(m, cR+41001, p, cR+933)
	a = m.M
	Fn10782(m, R, b+104, b+100, b+108)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cS + 1
bc:
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	cU = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aJ = m.Env.PyObject_VectorcallMethod(m, gw, b+64, int32(-2147483645), int32(0))
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if aJ == 0 {
		goto be
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cX {
		goto ac
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cY
	if cY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ac:
	gx = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < cZ {
		goto bf
	}
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(gy))) = cZ + 1
bf:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < c0 {
		goto ad
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = c1
	if c1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c2 {
		goto ae
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = c3
	if c3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c4 < 1073741824 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = T
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c9
	if aK == c9 {
		goto C
	}
	da = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < da {
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto D
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dd
	if dd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	af = 0
	gz = m.G5
	if o == af {
		e = gz
		f = b
		g = af
		h = k
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	gA = m.G5
	if 1073741823 < de {
		e = gA
		f = b
		g = af
		h = k
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = df
	gB = m.G5
	if df != 0 {
		e = gB
		f = b
		g = af
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	gC = m.G5
	e = gC
	f = b
	g = af
	h = k
	goto a
U:
	gg = m.Env.PyErr_GivenExceptionMatches(m, i, U)
	a = m.M
	if gg != 0 {
		goto q
	}
	gh = m.Env.PyErr_GivenExceptionMatches(m, i, x)
	a = m.M
	cC = gh
	goto aV
bh:
	if n == 0 {
		goto E
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		goto E
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if T == 0 {
		goto F
	}
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cx {
		goto F
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cy
	if cy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	if o == 0 {
		goto G
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto G
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bj = ge
bi:
	V = *(*int32)(unsafe.Add(a, uint32(bj)))
	if V == 0 {
		goto bj
	}
	gf = m.G5
	if V != gf {
		goto a8
	}
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cB != 0 {
		bj = cB
		goto bi
	}
	bk = 0
	X = bk
	G = bk
	H = bk
	goto W
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cc + 1
bk:
	cd = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	d = m.Env.PyObject_VectorcallMethod(m, fZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if ce < 1073741824 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
H:
	if d != 0 {
		goto bm
	}
	k = 0
	p = cb
	goto f
bl:
	a7 = ce + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cg = a7
bo:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto H
bn:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		goto H
	}
	cg = cf
	goto bo
bm:
	f0 = m.Env.PyObject_Size(m, d)
	a = m.M
	switch f0 + 1 {
	case 0:
		k = d
		p = 983
		goto f
	case 1:
	default:
		goto bh
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f2
	az = 984
	f3 = m.G6
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	ad = Fn10786(m, f4, b+68, -2147483647)
	a = m.M
	if ad == ci {
		k = d
		p = az
		goto f
	}
	a8 = 0
	Fn10831(m, ad, a8, a8, a8)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		k = d
		p = az
		goto f
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		k = d
		p = az
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	k = d
	p = az
	goto f
aR:
	cq = 1
	if i == x {
		q = cq
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bf == 0 {
		goto bp
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if 1 <= cr {
		goto bq
	}
	aB = 0
	goto r
aU:
	gb = m.G14
	if U == gb {
		q = ae
		goto b
	}
	be = i
br:
	if be == 0 {
		goto bs
	}
	cp = *(*int32)(unsafe.Add(a, uint32(be)+128))
	if cp != x {
		be = cp
		goto br
	}
	q = ae
	goto b
aS:
	cn = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if !(1 <= cn) {
		aB = 0
		goto r
	}
	bb = a9 + 16
	bc = cn + -1
bt:
	co = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = base.B2i32(co == U) | base.B2i32(co == x)
	if bd != 0 {
		q = bd
		goto b
	}
	if bc != 0 {
		bb = bb + 4
		bc = bc + -1
		goto bt
	}
	q = bd
	goto b
bs:
	gc = m.G14
	aB = base.B2i32(x == gc)
	goto r
bp:
	bi = i
bu:
	if bi == 0 {
		goto bv
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if cu != x {
		bi = cu
		goto bu
	}
	q = cq
	goto b
bq:
	bg = bf + 16
	bh = cr + -1
bw:
	cs = *(*int32)(unsafe.Add(a, uint32(bg)))
	ct = base.B2i32(cs == x)
	if cs == x {
		q = ct
		goto b
	}
	if bh != 0 {
		bg = bg + 4
		bh = bh + -1
		goto bw
	}
	q = ct
	goto b
bv:
	gd = m.G14
	q = base.B2i32(x == gd)
	goto b
bb:
	gn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+84))
	if -1 < gp {
		goto m
	}
	if -1 < cM {
		goto m
	}
	gq = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if gq&1073741824 == 0 {
		goto m
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if gr&64 == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if bl == 0 {
		goto bx
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if cN < 1 {
		L = p
		goto l
	}
	bm = bl + 16
	cO = cN
by:
	gs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gs == K {
		goto A
	}
	cP = cO + -1
	if cP == 0 {
		L = p
		goto l
	}
	bm = bm + 4
	cO = cP
	goto by
m:
	gu = m.Env.PyErr_GivenExceptionMatches(m, W, K)
	a = m.M
	bo = gu
	goto aa
bx:
	bn = W
bz:
	if bn == 0 {
		goto bA
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if cQ != K {
		bn = cQ
		goto bz
	}
	goto A
bA:
	gt = m.G14
	bo = base.B2i32(K == gt)
	goto aa
be:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn10976(m, aL, b+84, b+80, b+76)
	a = m.M
	Fn10782(m, aL, b+96, b+92, b+88)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dg {
		goto af
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dh
	if dh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10783(m, aL, gD, gE, gF)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10827(m, aL, gG, gH, gI)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	ag = b + 76
	ah = 988
	ai = b + 80
	aj = b + 84
	goto k
bg:
	br = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c6 = br
bC:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c7
	if c7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto B
bB:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c5 {
		goto B
	}
	c6 = c5
	goto bC
aZ:
	gN = m.Env.PyObject_GetAttr(m, c, dr)
	a = m.M
	y = gN
	goto a0
a3:
	eu = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= eu {
		ev = eu
		goto a4
	}
	B = l
	C = d
	D = 1002
	goto d
X:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	am = *(*int32)(unsafe.Add(a, uint32(F)+88))
	if am == al {
		j = al
		goto bD
	}
	gU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	j = gU
bD:
	gV = m.G80
	Y = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = m.G79
	if j == Y {
		Z = am
		goto I
	}
	z = *(*int32)(unsafe.Add(a, uint32(gW)))
	if j == z {
		Z = am
		goto I
	}
	gX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+84))
	if -1 < gY {
		goto ag
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if gZ&64 == 0 {
		goto ag
	}
	if Y == 0 {
		goto bE
	}
	an = 1
	if j == Y {
		s = an
		goto c
	}
	if j == z {
		s = an
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if bw != 0 {
		goto bF
	}
	bx = j
bG:
	if bx == 0 {
		goto bH
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bx)+128))
	if dG != Y {
		bx = dG
		goto bG
	}
	s = an
c:
	aN = s
J:
	aO = am
	dP = aN
bI:
	if dP == 0 {
		goto bJ
	}
	Z = aO
I:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = dQ
	if Z == dQ {
		goto K
	}
	dR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dR {
		goto K
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS
	if dS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	g7 = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < dT {
		goto ah
	}
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g8))) = dT + 1
ah:
	eg = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = X
	if aQ == 0 {
		goto L
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eh {
		goto L
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ei
	if ei != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
L:
	if G == 0 {
		goto M
	}
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto M
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	ao = 0
	hq = m.G5
	if H == ao {
		e = hq
		f = b
		g = ao
		h = d
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(H)))
	hr = m.G5
	if 1073741823 < el {
		e = hr
		f = b
		g = ao
		h = d
		goto a
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = em
	hs = m.G5
	if em != 0 {
		e = hs
		f = b
		g = ao
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ht = m.G5
	e = ht
	f = b
	g = ao
	h = d
	goto a
a2:
	bv = du + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dw = bv
bL:
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dx
	if dx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto w
bK:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dv {
		goto w
	}
	dw = dv
	goto bL
ai:
	Fn10783(m, F, G, X, H)
	a = m.M
	B = 0
	C = d
	D = et
	goto d
aj:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(ep))) = bJ
	*(*int32)(unsafe.Add(a, uint32(er))) = bJ
	*(*int32)(unsafe.Add(a, uint32(eq))) = bJ
	et = es
	goto ai
bM:
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Fn10976(m, aR, b+88, b+92, b+96)
	a = m.M
	Fn10782(m, aR, b+76, b+80, b+84)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto ak
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eo
	if eo != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn10783(m, aR, hu, hv, hw)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10827(m, aR, hx, hy, hz)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	ep = b + 92
	eq = b + 96
	er = b + 88
	es = 999
	goto aj
bJ:
	if aO != 0 {
		goto bN
	}
	dU = 0
bO:
	ha = m.G75
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.G74
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = Fn10835(m, dU, hd, hb)
	a = m.M
	if he == 0 {
		goto bP
	}
	dV = m.G1
	Fn10781(m, dV+41001, 993, dV+933)
	a = m.M
	dW = b + 108
	dX = b + 104
	dY = b + 100
	Fn10782(m, F, dW, dX, dY)
	a = m.M
	hf = m.Env.PyThreadState_Get(m)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn10827(m, hf, hg, hh, hi)
	a = m.M
	ep = dX
	eq = dY
	er = dW
	es = 997
	goto aj
ag:
	g3 = m.Env.PyErr_GivenExceptionMatches(m, j, Y)
	a = m.M
	if g3 == 0 {
		goto bQ
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(F)+88))
	Z = g4
	goto I
bE:
	dK = 1
	if j == z {
		s = dK
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if bC == 0 {
		goto bR
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if 1 <= dL {
		goto bS
	}
	aN = 0
	goto J
bH:
	g0 = m.G14
	if Y == g0 {
		s = an
		goto c
	}
	bB = j
bT:
	if bB == 0 {
		goto bU
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bB)+128))
	if dJ != z {
		bB = dJ
		goto bT
	}
	s = an
	goto c
bF:
	dH = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if !(1 <= dH) {
		aN = 0
		goto J
	}
	by = bw + 16
	bz = dH + -1
bV:
	dI = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = base.B2i32(dI == Y) | base.B2i32(dI == z)
	if bA != 0 {
		s = bA
		goto c
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bV
	}
	s = bA
	goto c
bU:
	g1 = m.G14
	aN = base.B2i32(z == g1)
	goto J
bR:
	bF = j
bW:
	if bF == 0 {
		goto bX
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if dO != z {
		bF = dO
		goto bW
	}
	s = dK
	goto c
bS:
	bD = bC + 16
	bE = dL + -1
bY:
	dM = *(*int32)(unsafe.Add(a, uint32(bD)))
	dN = base.B2i32(dM == z)
	if dM == z {
		s = dN
		goto c
	}
	if bE != 0 {
		bD = bD + 4
		bE = bE + -1
		goto bY
	}
	s = dN
	goto c
bX:
	g2 = m.G14
	s = base.B2i32(z == g2)
	goto c
bQ:
	g5 = m.Env.PyErr_GivenExceptionMatches(m, j, z)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(F)+88))
	aO = g6
	dP = g5
	goto bI
bN:
	g9 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dU = g9
	goto bO
bP:
	hj = m.G70
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = Fn10780(m, F, hk)
	a = m.M
	if hl == 0 {
		et = 993
		goto ai
	}
	dZ = m.G1
	Fn10781(m, dZ+41001, 993, dZ+933)
	a = m.M
	Fn10782(m, F, b+100, b+104, b+108)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d0 + 1
bZ:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	d2 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aP = m.Env.PyObject_VectorcallMethod(m, hn, b+64, int32(-2147483645), int32(0))
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto al
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if aP == 0 {
		goto bM
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		goto am
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d6
	if d6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
am:
	ho = m.G5
	d7 = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < d7 {
		goto b1
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = d7 + 1
b1:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d8 {
		goto an
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = d9
	if d9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ea {
		goto ao
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eb
	if eb != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ec = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ec {
		goto ap
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ed
	if ed != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto aq
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ef
	if ef != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto ah
a5:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bK = hC
b2:
	ab = *(*int32)(unsafe.Add(a, uint32(bK)))
	if ab == 0 {
		goto b3
	}
	hD = m.G5
	if ab != hD {
		goto b4
	}
b3:
	eF = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if eF != 0 {
		bK = eF
		goto b2
	}
	bL = 0
	aS = bL
	aT = bL
	aU = bL
b5:
	hF = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[357])))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if eJ == 0 {
		goto b6
	}
	hH = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, c, eI)
	a = m.M
	A = hH
b7:
	if A == 0 {
		goto ar
	}
	eK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eK {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eK + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aV = m.Env.PyObject_VectorcallMethod(m, hK, b+64, int32(-2147483646), int32(0))
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(A)))
	if eL < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
N:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eP
	if aV == eP {
		goto ar
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eQ {
		goto as
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eR
	if eR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Fn10759(m, aT)
	a = m.M
	Fn10759(m, aS)
	a = m.M
	Fn10759(m, aU)
	a = m.M
	goto R
a7:
	eA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eA {
		goto at
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eB
	if eB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < eD {
		e = eC
		f = b
		g = l
		h = d
		goto a
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = eD + 1
	e = eE
	f = b
	g = l
	h = d
	goto a
b4:
	eG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eG {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG + 1
ca:
	bM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eH {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eH + 1
cb:
	hE = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	aS = ab
	aT = bM
	aU = hE
	goto b5
b6:
	hI = m.Env.PyObject_GetAttr(m, c, eI)
	a = m.M
	A = hI
	goto b7
ar:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	eS = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	if eS == aq {
		eT = aq
		goto cc
	}
	hL = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	eT = hL
cc:
	hM = m.G75
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.G74
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = Fn10835(m, eT, hP, hN)
	a = m.M
	if hQ == 0 {
		goto cd
	}
	eU = m.G1
	Fn10781(m, eU+41001, 1007, eU+933)
	a = m.M
	eV = b + 108
	eW = b + 100
	eX = b + 104
	Fn10782(m, aa, eV, eW, eX)
	a = m.M
	hR = m.Env.PyThreadState_Get(m)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10827(m, hR, hS, hT, hU)
	a = m.M
	fd = eW
	fe = eX
	ff = 1009
	fg = eV
ce:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(fd))) = bP
	*(*int32)(unsafe.Add(a, uint32(fg))) = bP
	*(*int32)(unsafe.Add(a, uint32(fe))) = bP
	fh = ff
cf:
	Fn10783(m, aa, aT, aS, aU)
	a = m.M
	B = l
	C = d
	D = fh
	goto d
b9:
	bN = eL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eN = bN
ch:
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eO
	if eO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto N
cg:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eM {
		goto N
	}
	eN = eM
	goto ch
cd:
	hV = m.G70
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = Fn10780(m, aa, hW)
	a = m.M
	if hX == 0 {
		fh = 1007
		goto cf
	}
	eY = m.G1
	Fn10781(m, eY+41001, 1007, eY+933)
	a = m.M
	Fn10782(m, aa, b+104, b+100, b+108)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eZ + 1
ci:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e0 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	e1 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.Env.PyObject_VectorcallMethod(m, hZ, b+64, int32(-2147483645), int32(0))
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto au
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e3
	if e3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if aW == 0 {
		goto ck
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e4 {
		goto av
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e5
	if e5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
av:
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto aw
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10759(m, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		goto ax
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fa
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn10759(m, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fa
	Fn10783(m, aa, aT, aS, aU)
	a = m.M
	goto R
ck:
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn10976(m, aX, b+84, b+80, b+76)
	a = m.M
	Fn10782(m, aX, b+96, b+92, b+88)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fb {
		goto ay
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fc
	if fc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10783(m, aX, h2, h3, h4)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10827(m, aX, h5, h6, h7)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	fd = b + 80
	fe = b + 76
	ff = 1011
	fg = b + 84
	goto ce
}
func Fn12646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, fC, b, fD, a0, a1, bF, a2, fE, fF, G, ar, fG, fH, fI, as int32
	var bG, c, ab, bH, C, fJ, a3, H, fK, bI, a4, at, fL, fM, fN, bJ int32
	var bK, bL, a5, bM, fO, I, k, o, bN, bO, fP, a6, fQ, ac, bP, bQ int32
	var fR, fS, fT, bR, x, fU, bS, fV, bT, fW, fX, v, bU, bV, fY, bW int32
	var fZ, bX, f0, f1, J, f2, bY, f3, bZ, f4, f5, S, f6, f7, T, U int32
	var b0, b1, a7, a8, b2, b3, D, au, av, K, b4, d, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, V, f8, f9, ga, gb, cd, ce, aw, cf, cg, p, ch int32
	var ax, ci, cj, ck, cl, cm, ay, cn, co, a9, ad, gc, i, gd, L, ge int32
	var t, gf, gg, gh, ae, ba, bb, cp, cq, bc, bd, cr, be, gi, bf, cs int32
	var gj, ct, bg, cu, bh, bi, cv, cw, bj, cx, gk, q, az, gl, gm, gn int32
	var gp, cy, aA, N, cz, cA, cB, gq, af, aB, O, E, gr, cC, gs, gt int32
	var gu, gv, gw, bk, cD, bl, cE, gx, cF, bm, cG, gy, gz, bn, bo, cH int32
	var r, cI, cJ, cK, gA, gB, aC, cL, cM, cN, cO, cP, cQ, aD, cR, cS int32
	var cT, cU, cV, aE, cW, cX, cY, aF, cZ, c0, c1, c2, bp, c3, c4, bq int32
	var ag, c5, y, br, gC, c6, c7, bs, c8, ah, c9, bt, da, ai, aj, db int32
	var dc, dd, de, aG, df, dg, dh, di, dj, dk, W, aH, aI, gD, gE, aJ int32
	var dl, dm, dn, do, dp, dq, aK, aL, aM, dr, ds, gF, aN, gG, dt, gH int32
	var gI, u, du, dv, gJ, gK, ak, dw, bu, dx, dy, dz, dA, dB, gL, dC int32
	var gM, gN, s, bv, dD, bw, gO, gP, w, dE, bx, dF, dG, dH, gQ, gR int32
	var gS, gT, dI, dJ, dK, dL, dM, dN, dO, dP, gU, by, gV, al, dQ, dR int32
	var gW, gX, gY, dS, z, gZ, dT, g0, dU, g1, g2, A, dV, dW, dX, g3 int32
	var g4, X, am, dY, dZ, bz, bA, d0, d1, aO, aP, aQ, P, g5, g6, d2 int32
	var g7, aR, d3, d4, d5, d6, d7, aS, d8, d9, g8, ea, g9, eb, ha, hb int32
	var hc, hd, ec, aT, he, ed, hf, ee, hg, hh, l, bB, ef, hi, eg, hj int32
	var eh, hk, hl, Y, hm, hn, an, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, ho, es, hp, et, hq, hr, j, eu, aU, ev, hs, ew, ht, ex, hu int32
	var hv, B, hw, ey, hx, ez, hy, hz, Q, eA, eB, hA, hB, ao, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, hC, eM, hD, eN, hE, hF, n, eO int32
	var bC, eP, hG, eQ, hH, eR, hI, hJ, R, hK, hL, hM, ap, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, F int32
	var fa, fb, fc, fd, bD, fe, e, g, f, h, ff, aV, fg, fh, fi, fj int32
	var fk, fl, aW, fm, fn, aX, fo, fp, fq, fr, aY, fs, ft, fu, fv, fw int32
	var Z, aa, fx, fy, aZ, fz, fA, fB, aq int32
	var hN int64
	_, _, _ = fI, fN, gE
	bE = 0
	fC = m.G0
	b = fC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	fD = m.G1
	hN = *(*int64)(unsafe.Add(a, uint32(fD)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hN
	if l3 == bE {
		goto U
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto d
	}
	if a0 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 4019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 123923
	fL = m.G10
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, at+123345, b)
	a = m.M
d:
	fB = m.G1
	Fn12445(m, fB+3976, 548, fB+903)
	a = m.M
	aq = 0
f:
	m.G0 = b + 96
	return aq
W:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[370])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[371])))
	fQ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fP, a6, fQ)
	a = m.M
	if ac == bN {
		goto aN
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bP {
		x = ac
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bP + 1
	x = ac
X:
	fU = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[372])))
	fV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if bT == 0 {
		goto aO
	}
	fW = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, x, bS)
	a = m.M
	v = fW
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	if v == 0 {
		p = x
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto Y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	fY = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[373])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if bX == 0 {
		goto aQ
	}
	f0 = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	J = f0
aR:
	if J != 0 {
		goto aS
	}
	p = 0
c:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == ch {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
k:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ck
	if p == ck {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		goto l
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
m:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	ad = *(*int32)(unsafe.Add(a, uint32(C)+88))
	if ad == a9 {
		i = a9
		goto aT
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	i = gc
aT:
	gd = m.G80
	L = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = m.G79
	if i == L {
		N = ad
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(ge)))
	if i == t {
		N = ad
		goto n
	}
	gf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if -1 < gg {
		goto Z
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if gh&64 == 0 {
		goto Z
	}
	if L == 0 {
		goto aU
	}
	ae = 1
	if i == L {
		q = ae
		goto b
	}
	if i == t {
		q = ae
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ba != 0 {
		goto aV
	}
	bb = i
aW:
	if bb == 0 {
		goto aX
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cp != L {
		bb = cp
		goto aW
	}
	q = ae
b:
	az = q
o:
	cy = az
	aA = ad
aY:
	if cy == 0 {
		goto aZ
	}
	N = aA
n:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = cz
	if N == cz {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cA {
		goto g
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cB
	if cB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	cY = *(*int32)(unsafe.Add(a, uint32(C)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = I
	if aF == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c1 {
		goto q
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bp = 0
	if o == bp {
		F = bp
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		F = bp
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	bq = 0
	if c4 == bq {
		e9 = bq
		goto aa
	}
	F = bq
e:
	fa = m.G5
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		Z = fa
		aa = F
		goto ab
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = fb + 1
	Z = fc
	aa = F
ab:
	if aa == 0 {
		goto r
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fx {
		goto r
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fy
	if fy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ == 0 {
		aq = Z
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fz {
		aq = Z
		goto f
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fA
	if fA != 0 {
		aq = Z
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aq = Z
	goto f
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bL + 1
a1:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bM + 1
a2:
	fO = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	I = H
	k = a5
	o = fO
	goto W
a3:
	if G == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
s:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	bH = b + 60
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(C)+92))
	a3 = fJ
a4:
	H = *(*int32)(unsafe.Add(a, uint32(a3)))
	if H == 0 {
		goto a5
	}
	fK = m.G5
	if H != fK {
		goto a0
	}
a5:
	bI = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bI != 0 {
		a3 = bI
		goto a4
	}
	a4 = 0
	I = a4
	k = a4
	o = a4
	goto W
U:
	if l2 != 1 {
		goto aM
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bG + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	c = as
	goto s
V:
	a2 = 0
	fE = m.G1
	fF = Fn12564(m, l3, l1+l2<<2, b+56, a2, b+52, l2, a0, fE+4019, a2)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fF < a2 {
		goto a3
	}
	if l2 != 0 {
		c = G
		goto s
	}
	if G != 0 {
		c = G
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 4019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 123923
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, ar+123345, b+32)
	a = m.M
	goto d
aL:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bF + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	goto V
a:
	ff = *(*int32)(unsafe.Add(a, uint32(C)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = I
	if aV == 0 {
		goto t
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fg {
		goto t
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fh
	if fh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fi {
		goto u
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fj
	if fj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if o == 0 {
		goto v
	}
	fk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fk {
		goto v
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fl
	if fl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aW == 0 {
		goto w
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fm {
		goto w
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fn
	if fn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
w:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aX == 0 {
		goto x
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fo {
		goto x
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fp
	if fp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fq {
		goto y
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fr
	if fr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aY == 0 {
		goto z
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fs {
		goto z
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ft
	if ft != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto A
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	fw = m.G1
	Fn12445(m, fw+3976, h, fw+903)
	a = m.M
	Z = 0
	aa = g
	goto ab
B:
	fe = 0
	e = fe
	g = d
	f = fe
	h = bD
	goto a
ac:
	fd = 0
	e = fd
	g = d
	f = fd
	h = 560
	goto a
aa:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	F = e9
	goto e
ad:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if ds == 0 {
		goto a8
	}
	gG = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[374])))
	if aN == 0 {
		goto a9
	}
	gH = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	u = gH
ba:
	du = 557
	if u == 0 {
		bD = du
		goto B
	}
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dv + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	ak = m.Env.PyObject_VectorcallMethod(m, gK, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if dw < 1073741824 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
C:
	if ak == 0 {
		bD = du
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dA {
		goto h
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dB
	if dB == 0 {
		e1 = ak
		goto ae
	}
h:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	if k == e2 {
		goto D
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e3 {
		goto D
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e4
	if e4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if I == 0 {
		goto E
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e5 {
		goto E
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e6
	if e6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if o == 0 {
		F = d
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e7 {
		F = d
		goto e
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	if e8 != 0 {
		F = d
		goto e
	}
	e9 = d
	goto aa
aN:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto af
	}
	fR = m.G11
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, bQ, fS)
	a = m.M
	if fT != 0 {
		goto bd
	}
	p = 0
	goto c
af:
	bR = Fn12448(m, a6)
	a = m.M
	if bR != 0 {
		x = bR
		goto X
	}
	p = 0
	goto c
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aO:
	fX = m.Env.PyObject_GetAttr(m, x, bS)
	a = m.M
	v = fX
	goto aP
aQ:
	f1 = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	J = f1
	goto aR
aS:
	f2 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[376])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if bZ == 0 {
		goto be
	}
	f4 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	S = f4
bf:
	if S == 0 {
		p = J
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f7 = m.G43
	if f6 == f7 {
		goto bg
	}
	D = 0
	au = bH
	av = -2147483646
	K = v
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	b4 = 0
	d = Fn12434(m, K, au, av, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if D == b4 {
		goto G
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto ag
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	b9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b9 {
		goto ah
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ca
	if ca != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cb {
		goto ai
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cc
	if cc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	if d == V {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f8 = m.G31
	if d == f8 {
		goto aj
	}
	f9 = m.G30
	if d == f9 {
		goto aj
	}
	ga = m.G5
	if d != ga {
		goto bi
	}
aj:
	gb = m.G31
	ds = base.B2i32(d == gb)
	goto ad
be:
	f5 = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	S = f5
	goto bf
bg:
	T = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b0 + 1
bj:
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b1 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	a7 = 3
	a8 = b + 56
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		D = T
		au = a8
		av = a7
		K = U
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		D = T
		au = a8
		av = a7
		K = U
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	D = T
	au = a8
	av = a7
	K = U
	goto F
bh:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aw == 0 {
		p = V
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cf {
		p = V
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cg
	if cg != 0 {
		p = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	p = V
	goto c
bi:
	cd = 0
	ce = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cd <= ce {
		ds = ce
		goto ad
	}
	e = cd
	g = d
	f = 0
	h = 556
	goto a
i:
	dr = 0
	e = aL
	g = dr
	f = dr
	h = aM
	goto a
bl:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	y = *(*int32)(unsafe.Add(a, uint32(c5)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c5))) = br
	if y == br {
		goto bm
	}
	gC = m.G5
	if y != gC {
		goto bn
	}
bm:
	if y == 0 {
		goto H
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c6 {
		goto H
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c7
	if c7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	da = 0
	ai = da
	aj = da
	db = br
bo:
	Fn12582(m, ag, b+80, b+76, b+72)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	de = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = db
	if aG == 0 {
		goto I
	}
	df = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < df {
		goto I
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dg
	if dg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	if aj == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	if ai == 0 {
		goto K
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dj {
		goto K
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dk
	if dk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI == 0 {
		goto al
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if gD == W {
		goto al
	}
	gE = m.Env.PyException_SetTraceback(m, aI, W)
	a = m.M
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = aI
	if aJ == 0 {
		goto L
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dl {
		goto L
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dm
	if dm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	if aH == 0 {
		goto M
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dn {
		goto M
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = do
	if do != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	if W == 0 {
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = aK
	aM = 554
	goto i
aZ:
	gq = m.G67
	af = 0
	aB = 550
	if aA == af {
		aL = af
		aM = aB
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	E = *(*int32)(unsafe.Add(a, uint32(gq)))
	if O == E {
		goto O
	}
	gr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gr)+84))
	if cC&67108864 == 0 {
		goto bp
	}
	gs = Fn12571(m, O, E)
	a = m.M
	bn = gs
am:
	bo = 0
	if bn == bo {
		e = af
		g = bo
		f = bo
		h = aB
		goto a
	}
O:
	cH = m.G1
	Fn12445(m, cH+3976, 550, cH+903)
	a = m.M
	Fn12582(m, C, b+92, b+88, b+84)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cI + 1
bq:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cK = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, gB, b+56, int32(-2147483645), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto an
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if aC == 0 {
		goto bl
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cN {
		goto ao
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cO
	if cO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ao:
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto ap
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD == 0 {
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cT {
		goto aq
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	if cU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cV
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == cV {
		goto Q
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cW {
		goto Q
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cX
	if cX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto g
Z:
	gl = m.Env.PyErr_GivenExceptionMatches(m, i, L)
	a = m.M
	if gl == 0 {
		goto bs
	}
	gm = *(*int32)(unsafe.Add(a, uint32(C)+88))
	N = gm
	goto n
aU:
	ct = 1
	if i == t {
		q = ct
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bg == 0 {
		goto bt
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if 1 <= cu {
		goto bu
	}
	az = 0
	goto o
aX:
	gi = m.G14
	if L == gi {
		q = ae
		goto b
	}
	bf = i
bv:
	if bf == 0 {
		goto bw
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if cs != t {
		bf = cs
		goto bv
	}
	q = ae
	goto b
aV:
	cq = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if !(1 <= cq) {
		az = 0
		goto o
	}
	bc = ba + 16
	bd = cq + -1
bx:
	cr = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = base.B2i32(cr == L) | base.B2i32(cr == t)
	if be != 0 {
		q = be
		goto b
	}
	if bd != 0 {
		bc = bc + 4
		bd = bd + -1
		goto bx
	}
	q = be
	goto b
bw:
	gj = m.G14
	az = base.B2i32(t == gj)
	goto o
bt:
	bj = i
by:
	if bj == 0 {
		goto bz
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cx != t {
		bj = cx
		goto by
	}
	q = ct
	goto b
bu:
	bh = bg + 16
	bi = cu + -1
bA:
	cv = *(*int32)(unsafe.Add(a, uint32(bh)))
	cw = base.B2i32(cv == t)
	if cv == t {
		q = cw
		goto b
	}
	if bi != 0 {
		bh = bh + 4
		bi = bi + -1
		goto bA
	}
	q = cw
	goto b
bz:
	gk = m.G14
	q = base.B2i32(t == gk)
	goto b
bs:
	gn = m.Env.PyErr_GivenExceptionMatches(m, i, t)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(C)+88))
	cy = gn
	aA = gp
	goto aY
bp:
	gt = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+84))
	if -1 < gu {
		goto j
	}
	if -1 < cC {
		goto j
	}
	gv = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if gv&1073741824 == 0 {
		goto j
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if gw&64 == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)+172))
	if bk == 0 {
		goto bB
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if cD < 1 {
		aL = af
		aM = aB
		goto i
	}
	bl = bk + 16
	cE = cD
bC:
	gx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gx == E {
		goto O
	}
	cF = cE + -1
	if cF == 0 {
		aL = af
		aM = aB
		goto i
	}
	bl = bl + 4
	cE = cF
	goto bC
j:
	gz = m.Env.PyErr_GivenExceptionMatches(m, O, E)
	a = m.M
	bn = gz
	goto am
bB:
	bm = O
bD:
	if bm == 0 {
		goto bE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if cG != E {
		bm = cG
		goto bD
	}
	goto O
bE:
	gy = m.G14
	bn = base.B2i32(E == gy)
	goto am
bn:
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c8 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c8 + 1
bF:
	ah = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ah != 0 {
		goto bG
	}
	bt = 0
ar:
	ai = bt
	aj = bs
	db = y
	goto bo
bG:
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		bt = ah
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c9 + 1
	bt = ah
	goto ar
ae:
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	goto h
a8:
	gL = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[379])))
	if aN == 0 {
		goto bH
	}
	gM = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	s = gM
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	bv = 559
	if s == 0 {
		bD = bv
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dD + 1
bJ:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	w = m.Env.PyObject_VectorcallMethod(m, gP, b+56, int32(-2147483647), bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	dE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dE {
		goto R
	}
	bx = dE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		dG = bx
		goto bK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dF {
		goto R
	}
	dG = dF
bK:
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if w != 0 {
		goto bL
	}
	e = bw
	g = d
	f = 0
	h = bv
	goto a
a9:
	gI = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	u = gI
	goto ba
bc:
	bu = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dy = bu
bN:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto C
bM:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dx {
		goto C
	}
	dy = dx
	goto bN
bH:
	gN = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	s = gN
	goto bI
bL:
	gQ = m.G31
	if w == gQ {
		goto as
	}
	gR = m.G30
	if w == gR {
		goto as
	}
	gS = m.G5
	if w != gS {
		goto bO
	}
as:
	gT = m.G31
	dK = base.B2i32(w == gT)
bP:
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto at
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dN
	if dK == dN {
		goto au
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	dP = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[370])))
	by = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[381])))
	gV = *(*int32)(unsafe.Add(a, uint32(by)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gU, by, gV)
	a = m.M
	if al == dO {
		goto bQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		z = al
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dQ + 1
	z = al
av:
	gZ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[382])))
	g0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dU == 0 {
		goto bR
	}
	g1 = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, z, dT)
	a = m.M
	A = g1
bS:
	dV = 560
	if A != 0 {
		goto bT
	}
	e = z
	g = d
	f = 0
	h = dV
	goto a
bO:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dI <= dJ {
		dK = dJ
		goto bP
	}
	e = dI
	g = d
	f = 0
	h = bv
	goto a
au:
	g8 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[383])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if eb == 0 {
		goto bU
	}
	ha = m.G31
	hb = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, c, ea, ha)
	a = m.M
	ec = hb
bV:
	aT = 0
	if aT <= ec {
		goto bW
	}
	e = aT
	g = d
	f = 0
	h = 561
	goto a
bQ:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto bX
	}
	gW = m.G11
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dR, gX)
	a = m.M
	if gY == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dS = Fn12448(m, by)
	a = m.M
	if dS == 0 {
		goto ac
	}
	z = dS
	goto av
bR:
	g2 = m.Env.PyObject_GetAttr(m, z, dT)
	a = m.M
	A = g2
	goto bS
bT:
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dW {
		goto aw
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dX
	if dX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aw:
	g3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g4 = m.G43
	if g3 == g4 {
		goto bY
	}
	aO = 0
	aP = -2147483646
	aQ = bH
	P = A
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g6
	d2 = 0
	g7 = Fn12434(m, P, aQ, aP, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g7
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aR == d2 {
		goto T
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d3 {
		goto T
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d4
	if d4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
T:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto ax
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS != 0 {
		goto bZ
	}
	e = d5
	g = d
	f = 0
	h = dV
	goto a
bY:
	X = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	am = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dY {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dY + 1
b0:
	dZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dZ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dZ + 1
b1:
	bz = 3
	bA = b + 56
	d0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d0 {
		aO = X
		aP = bz
		aQ = bA
		P = am
		goto S
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d1
	if d1 != 0 {
		aO = X
		aP = bz
		aQ = bA
		P = am
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aO = X
	aP = bz
	aQ = bA
	P = am
	goto S
bZ:
	d8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d8 {
		goto ay
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d9
	if d9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto au
bU:
	hc = m.G31
	hd = m.Env.PyObject_SetAttr(m, c, ea, hc)
	a = m.M
	ec = hd
	goto bV
bW:
	he = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[379])))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if ee == 0 {
		goto b2
	}
	hg = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, c, ed)
	a = m.M
	l = hg
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	bB = 562
	if l != 0 {
		goto b4
	}
	e = aT
	g = d
	f = 0
	h = bB
	goto a
b2:
	hh = m.Env.PyObject_GetAttr(m, c, ed)
	a = m.M
	l = hh
	goto b3
b4:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ef + 1
b5:
	hi = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[373])))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if eh == 0 {
		goto b6
	}
	hk = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, c, eg)
	a = m.M
	Y = hk
b7:
	if Y == 0 {
		e = aT
		g = d
		f = l
		h = bB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	an = m.Env.PyObject_VectorcallMethod(m, hn, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto az
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	ek = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ek {
		goto aA
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = el
	if el != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < em {
		goto aB
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = en
	if en != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	if an != 0 {
		goto b8
	}
	e = eo
	g = d
	f = 0
	h = bB
	goto a
b6:
	hl = m.Env.PyObject_GetAttr(m, c, eg)
	a = m.M
	Y = hl
	goto b7
b8:
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ep {
		goto aC
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eq
	if eq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = er
	ho = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[379])))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if et == er {
		goto b9
	}
	hq = m.T0[et].(func(*base.Module, int32, int32) int32)(m, c, es)
	a = m.M
	j = hq
ca:
	eu = 0
	aU = 563
	if j != 0 {
		goto cb
	}
	e = 0
	g = d
	f = eu
	h = aU
	goto a
b9:
	hr = m.Env.PyObject_GetAttr(m, c, es)
	a = m.M
	j = hr
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ev {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ev + 1
cc:
	hs = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[374])))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if ex == 0 {
		goto cd
	}
	hu = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, c, ew)
	a = m.M
	B = hu
ce:
	if B == 0 {
		e = j
		g = d
		f = eu
		h = aU
		goto a
	}
	hw = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[386])))
	hx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if ez == 0 {
		goto cf
	}
	hy = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, B, ey)
	a = m.M
	Q = hy
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	if Q != 0 {
		goto ch
	}
	e = j
	g = d
	f = B
	h = aU
	goto a
cd:
	hv = m.Env.PyObject_GetAttr(m, c, ew)
	a = m.M
	B = hv
	goto ce
cf:
	hz = m.Env.PyObject_GetAttr(m, B, ey)
	a = m.M
	Q = hz
	goto cg
ch:
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto aD
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ao = m.Env.PyObject_VectorcallMethod(m, hB, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto aE
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eE {
		goto aF
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eF
	if eF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aF:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eH {
		goto aG
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eI
	if eI != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aG:
	if ao == 0 {
		e = 0
		g = d
		f = eG
		h = aU
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eJ {
		goto aH
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eK
	if eK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eL
	hC = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[379])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if eN == eL {
		goto ci
	}
	hE = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, c, eM)
	a = m.M
	n = hE
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	eO = 0
	bC = 564
	if n != 0 {
		goto ck
	}
	e = 0
	g = d
	f = eO
	h = bC
	goto a
ci:
	hF = m.Env.PyObject_GetAttr(m, c, eM)
	a = m.M
	n = hF
	goto cj
ck:
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eP + 1
cl:
	hG = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[388])))
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(hH)+72))
	if eR == 0 {
		goto cm
	}
	hI = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, c, eQ)
	a = m.M
	R = hI
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if R == 0 {
		e = n
		g = d
		f = eO
		h = bC
		goto a
	}
	hK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	ap = m.Env.PyObject_VectorcallMethod(m, hM, b+56, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eS {
		goto aI
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eT
	if eT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	eU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eU {
		goto aJ
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eV
	if eV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aJ:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if ap != 0 {
		goto co
	}
	e = 0
	g = d
	f = eW
	h = bC
	goto a
cm:
	hJ = m.Env.PyObject_GetAttr(m, c, eQ)
	a = m.M
	R = hJ
	goto cn
co:
	eZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eZ {
		goto h
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e0
	if e0 != 0 {
		goto h
	}
	e1 = ap
	goto ae
}
func Fn13410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fn, b, bv, fo, ar, bw, aX, bx, aY, by, fp, bz, fq, aZ, bA, a0 int32
	var bB, as, fr, fs, ft, fu, bC, fv, bD, a1, a2, bE, fw, bF, bG, a3 int32
	var S, T, fx, fy, fz, fA, bH, bI, c, a4, fB, bJ, fC, bK, fD, fE int32
	var s, bL, fF, bM, bN, G, fG, bO, bP, fH, fI, bQ, bR, e, bS, fJ int32
	var bT, bU, H, bV, bW, bX, at, fK, I, bY, fL, au, av, bZ, b0, b1 int32
	var b2, ad, U, b3, b4, b5, aw, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var ax, fM, a5, J, fN, cf, a6, cg, a7, ch, fO, ay, t, u, fP, ci int32
	var fQ, cj, fR, fS, d, ck, fT, a8, fU, ae, cl, cm, fV, fW, fX, cn int32
	var K, L, co, cp, cq, cr, fY, a9, fZ, af, cs, ct, f0, f1, f2, cu int32
	var f3, f4, cv, cw, N, cx, cy, cz, cA, cB, cC, f5, ba, f6, ag, cD int32
	var cE, f7, f8, f9, cF, O, cG, cH, cI, cJ, cK, ga, cL, gb, cM, gc int32
	var gd, cN, cO, cP, ge, bb, gf, ah, cQ, cR, gg, gh, gi, bc, P, gj int32
	var cS, gk, cT, gl, gm, cU, cV, cW, cX, gn, cY, gp, cZ, gq, gr, g int32
	var c0, gs, gt, c1, c2, c3, az, c4, bd, gu, c5, gv, be, aA, aB, aC int32
	var c6, aD, B, ai, gw, i, w, aE, gx, gy, c7, gz, bf, c8, bg, c9 int32
	var bh, da, bi, db, dc, gA, gB, gC, bj, dd, de, df, gD, dg, gE, dh int32
	var gF, gG, k, di, dj, dk, gH, gI, aj, dl, bk, dm, dn, do, dp, dq int32
	var dr, ds, gJ, dt, gK, du, gL, gM, gN, dv, gO, gP, gQ, gR, Q, dw int32
	var dx, dy, dz, n, aF, dA, dB, dC, gS, gT, aG, dD, dE, bl, dF, dG int32
	var dH, gU, bm, gV, ak, dI, dJ, gW, gX, gY, dK, bn, C, gZ, x, dL int32
	var g0, dM, g1, dN, g2, g3, V, g4, g5, D, dO, dP, dQ, dR, bo, dS int32
	var dT, g6, g7, dU, g8, g9, ha, hb, hc, hd, aH, bp, dV, dW, dX, dY int32
	var W, al, dZ, d0, X, d1, d2, d3, d4, d5, d6, d7, d8, bq, d9, ea int32
	var aI, eb, ec, br, ed, y, z, aJ, bs, ee, ef, h, j, l, eg, eh int32
	var ei, ej, ek, f, v, aK, el, em, aL, en, eo, ep, A, Y, Z, aa int32
	var he, eq, hf, hg, hh, er, hi, hj, hk, hl, o, es, et, eu, ev, hm int32
	var hn, ho, hp, hq, bt, ew, ex, hr, aM, R, ey, aN, ez, eA, eB, eC int32
	var aO, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aP, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, E, eX, bu, hs, ht, am, eY, eZ, e0, e1 int32
	var e2, e3, e4, p, q, r, aQ, e5, e6, an, ao, F, aR, e7, e8, e9 int32
	var fa, fb, ab, ac, fc, fd, aS, fe, ff, aT, fg, fh, ap, aU, hu, hv int32
	var hw, aV, fi, fj, aW, fk, fl, fm, aq int32
	var hx int64
	_, _, _ = ft, hb, hw
	fn = m.G0
	b = fn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bv = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fo
	hx = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hx
	if l3 == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto g
	}
	if ar == 0 {
		goto M
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto N
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as + 11472
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as + 30434
	fr = m.G10
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, as+123345, b+16)
	a = m.M
h:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto m
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fk {
		goto m
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fl
	if fl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
m:
	fm = m.G1
	Fn13203(m, fm+11440, 536, fm+2568)
	a = m.M
	aq = 0
i:
	m.G0 = b + 112
	return aq
g:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV == 0 {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fi {
		goto h
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fj
	if fj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 11472
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU + 30434
	hu = m.G10
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, aU+123345, b+48)
	a = m.M
	goto g
aN:
	ap = S + 2
	goto f
aO:
	ap = S + 3
	goto f
j:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	fB = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[391])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if bK == a4 {
		goto aP
	}
	fD = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, bJ)
	a = m.M
	s = fD
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto aR
	}
	bL = 0
	an = bL
	ao = 541
	F = bL
k:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto n
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e7 {
		goto n
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8
	if e8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	if F == 0 {
		goto o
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
o:
	fb = m.G1
	Fn13203(m, fb+11440, ao, fb+2568)
	a = m.M
	ab = 0
	ac = an
O:
	if ac == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto q
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fe {
		goto q
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ff
	if ff != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aT == 0 {
		aq = ab
		goto i
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		aq = ab
		goto i
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		aq = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aq = ab
	goto i
P:
	bD = (2 - l2) & 3
	if bD == 0 {
		a3 = l2
		goto aS
	}
	a1 = l2
	a2 = b + 80 + l2<<2
	bE = bD
aT:
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fw == 0 {
		ap = a1
		goto f
	}
	bF = a1 + 1
	bG = bE + -1
	if bG != 0 {
		a1 = bF
		a2 = a2 + 4
		bE = bG
		goto aT
	}
	a3 = bF
aS:
	if uint32(l2+1) < 3 {
		goto j
	}
	S = a3
	T = b + 80 + a3<<2
aU:
	fx = *(*int32)(unsafe.Add(a, uint32(T)))
	if fx == 0 {
		ap = S
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fy != 0 {
		goto aV
	}
	ap = S + 1
	goto f
aK:
	fu = m.G1
	bC = 0
	fv = Fn13324(m, l3, bw, b+88, b+80, l2, ar, fu+11472, bC)
	a = m.M
	if fv < bC {
		goto g
	}
	goto P
M:
	if l2 != 2 {
		goto aM
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bA {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bA + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bB {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bB + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	goto j
N:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = by + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	fp = m.G1
	bz = 0
	fq = Fn13324(m, l3, bw, b+88, b+80, l2, ar, fp+11472, bz)
	a = m.M
	if fq < bz {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto P
aL:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bx {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bx + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	goto N
aV:
	fz = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fz == 0 {
		goto aN
	}
	fA = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fA == 0 {
		goto aO
	}
	bH = S + 4
	if bH != 2 {
		S = bH
		T = T + 16
		goto aU
	}
	goto j
aP:
	fE = m.Env.PyObject_GetAttr(m, c, bJ)
	a = m.M
	s = fE
	goto aQ
aR:
	fF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[392])))
	G = m.Env.X_PyType_Lookup(m, bM, bN)
	a = m.M
	if G == 0 {
		goto a0
	}
	fG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fG)+136))
	if bO != 0 {
		goto a1
	}
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bP {
		e = G
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bP + 1
	e = G
Q:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	fJ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[393])))
	H = m.Env.X_PyType_Lookup(m, bT, bU)
	a = m.M
	if H == bS {
		goto a2
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+136))
	if bW != 0 {
		goto a3
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bX + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = H
	bY = bV
a5:
	fL = m.G43
	if bY == fL {
		goto a6
	}
	ad = I
	U = 0
	b3 = b + 92
	b4 = -2147483648
a7:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	aw = Fn13193(m, ad, b3, b4)
	a = m.M
	if U == b5 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if aw == ca {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto S
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cc
	if cc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	a5 = fM
a8:
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	if J == 0 {
		goto a9
	}
	fN = m.G5
	if J != fN {
		goto ba
	}
a9:
	cf = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if cf != 0 {
		a5 = cf
		goto a8
	}
	a6 = 0
	ay = a6
	t = a6
	u = a6
bb:
	fP = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[394])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cj == 0 {
		goto bc
	}
	fR = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	d = fR
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto be
	}
	f = 0
	v = 542
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK == 0 {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < el {
		goto t
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = em
	if em != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aL == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < en {
		goto u
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eo
	if eo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	ep = m.G1
	Fn13203(m, ep+11440, v, ep+2568)
	a = m.M
	Fn13334(m, ax, b+100, b+104, b+108)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if aa == 0 {
		R = A
		goto v
	}
	he = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if eq != 0 {
		goto bf
	}
	hf = m.Env.PyObject_Call(m, e, aa, int32(0))
	a = m.M
	o = hf
U:
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < es {
		goto V
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = et
	if et != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	eu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	if o == 0 {
		R = A
		goto v
	}
	hm = m.G31
	if o == hm {
		goto X
	}
	hn = m.G30
	if o == hn {
		goto X
	}
	ho = m.G5
	if o != ho {
		goto bg
	}
X:
	hp = m.G31
	bt = base.B2i32(o == hp)
bh:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto Y
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if bt < 0 {
		R = A
		goto v
	}
	if bt != 0 {
		goto bi
	}
	hr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, hr, A, Y, Z)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	R = aM
v:
	ey = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ay
	if aN == 0 {
		goto w
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ez {
		goto w
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eA
	if eA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	eB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eB {
		goto x
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eC
	if eC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	aO = 541
	if u == 0 {
		p = f
		q = aO
		r = R
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		p = f
		q = aO
		r = R
		goto d
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		p = f
		q = aO
		r = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = f
	q = aO
	r = R
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		an = p
		ao = q
		F = r
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e5 {
		an = p
		ao = q
		F = r
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e6
	if e6 != 0 {
		an = p
		ao = q
		F = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	an = p
	ao = q
	F = r
	goto k
Z:
	bR = 0
	p = bR
	q = 541
	r = bR
	goto d
a1:
	bQ = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, G, s, bM)
	a = m.M
	if bQ != 0 {
		e = bQ
		goto Q
	}
	goto Z
a0:
	fH = m.G4
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	m.Env.PyErr_SetObject(m, fI, bN)
	a = m.M
	goto Z
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eX + 1
bj:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	am = m.Env.PyObject_VectorcallMethod(m, ht, b+88, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aa
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if am != 0 {
		goto bk
	}
	p = E
	q = 549
	r = bu
	goto d
ab:
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
	E = eV
	goto e
a:
	eg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eg {
		goto ac
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eh
	if eh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ei
	if h == ei {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ej {
		goto y
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ek
	if ek != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	f = 0
	v = l
	goto b
ad:
	h = 0
	j = d
	l = 542
	goto a
bl:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	bs = 543
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		f = aJ
		v = bs
		goto b
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		f = aJ
		v = bs
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = aJ
	v = bs
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f = y
	v = z
	goto b
bm:
	ec = 543
	br = 0
	ed = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ed == br {
		f = br
		v = ec
		goto b
	}
	h = br
	j = ed
	l = ec
	goto a
l:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	f = eb
	v = aI
	goto b
ae:
	dH = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[396])))
	bm = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[397])))
	gV = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bm, gV)
	a = m.M
	if ak == 0 {
		goto bn
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dI + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	C = ak
bp:
	gZ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[398])))
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dL + 1
bq:
	g0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[394])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dN == 0 {
		goto br
	}
	g2 = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	V = g2
bs:
	if V == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	D = m.Env.PyObject_VectorcallMethod(m, g5, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	dO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		goto ag
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dR
	if dR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	bo = 0
	dS = 543
	if D == bo {
		y = bo
		z = dS
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g6 = m.G17
	if dT == g6 {
		goto ah
	}
	g7 = m.G5
	if D == g7 {
		goto ah
	}
	dU = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dU + 30500
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, dU+30205, b)
	a = m.M
	y = bo
	z = dS
	goto c
bt:
	cC = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[396])))
	ba = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[400])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f5, ba, f6)
	a = m.M
	if ag == 0 {
		goto bu
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cD {
		O = ag
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD + 1
	O = ag
ai:
	cG = Fn13350(m, d, O)
	a = m.M
	if cG < 0 {
		h = O
		j = d
		l = L
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto ak
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cG != 0 {
		goto ae
	}
	ga = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[401])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gb)+76))
	if cM == 0 {
		goto bv
	}
	gc = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, c, cL, bI)
	a = m.M
	cN = gc
bw:
	cO = 0
	if cO <= cN {
		goto bx
	}
	y = cO
	z = 544
	goto c
al:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto am
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto ae
z:
	cx = Fn13350(m, d, N)
	a = m.M
	if cx < 0 {
		h = N
		j = d
		l = L
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cy {
		goto an
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cz
	if cz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
an:
	if cx == 0 {
		goto bt
	}
	goto al
s:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ao
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	p = 0
	q = 541
	r = 0
	goto d
a2:
	f3 = m.G4
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetObject(m, f4, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto s
a3:
	at = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, H, s, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	if at == 0 {
		goto s
	}
	fK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	I = at
	bY = fK
	goto a5
a6:
	au = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bZ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ + 1
by:
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b0 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto ap
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	ad = av
	U = au
	b3 = b + 88
	b4 = 1
	goto a7
ba:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cg + 1
bA:
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ch {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ch + 1
bB:
	fO = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	ay = J
	t = a7
	u = fO
	goto bb
bc:
	fS = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	d = fS
	goto bd
be:
	ck = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[396])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[402])))
	fU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fT, a8, fU)
	a = m.M
	if ae == 0 {
		goto bC
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		K = ae
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl + 1
	K = ae
aq:
	L = 542
	co = Fn13350(m, d, K)
	a = m.M
	if co < 0 {
		h = K
		j = d
		l = L
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cp {
		goto ar
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cq
	if cq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if co != 0 {
		goto al
	}
	cr = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[396])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[403])))
	fZ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fY, a9, fZ)
	a = m.M
	if af == 0 {
		goto bD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		N = af
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cs + 1
	N = af
	goto z
bC:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bE
	}
	fV = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, cm, fW)
	a = m.M
	if fX == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cn = Fn13206(m, a8)
	a = m.M
	if cn == 0 {
		goto ad
	}
	K = cn
	goto aq
bD:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto as
	}
	f0 = m.G11
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, ct, f1)
	a = m.M
	if f2 != 0 {
		goto bF
	}
	h = 0
	j = d
	l = L
	goto a
as:
	cu = Fn13206(m, a9)
	a = m.M
	if cu != 0 {
		N = cu
		goto z
	}
	h = 0
	j = d
	l = L
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bu:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto at
	}
	f7 = m.G11
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cE, f8)
	a = m.M
	if f9 != 0 {
		goto bG
	}
	h = 0
	j = d
	l = L
	goto a
at:
	cF = Fn13206(m, ba)
	a = m.M
	if cF != 0 {
		O = cF
		goto ai
	}
	h = 0
	j = d
	l = L
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bv:
	gd = m.Env.PyObject_SetAttr(m, c, cL, bI)
	a = m.M
	cN = gd
	goto bw
bx:
	cP = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[396])))
	bb = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[400])))
	gf = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bb, gf)
	a = m.M
	if ah == 0 {
		goto bH
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cQ + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	P = ah
bJ:
	gj = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[394])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gk)+76))
	if cT == 0 {
		goto bK
	}
	gl = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, c, cS, P)
	a = m.M
	cU = gl
bL:
	cV = 0
	if cV <= cU {
		goto bM
	}
	h = cV
	j = P
	l = 545
	goto a
bH:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto au
	}
	gg = m.G11
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, cR, gh)
	a = m.M
	if gi != 0 {
		goto bN
	}
	aI = 545
	goto l
au:
	bc = Fn13206(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	if bc != 0 {
		P = bc
		goto bJ
	}
	f = 0
	v = 545
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bK:
	gm = m.Env.PyObject_SetAttr(m, c, cS, P)
	a = m.M
	cU = gm
	goto bL
bM:
	cW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cW {
		goto av
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cX
	if cX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	gn = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[404])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cZ == 0 {
		goto bO
	}
	gq = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, cY)
	a = m.M
	g = gq
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if g != 0 {
		goto bQ
	}
	f = 0
	v = 546
	goto b
bO:
	gr = m.Env.PyObject_GetAttr(m, c, cY)
	a = m.M
	g = gr
	goto bP
bQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gs = m.G20
	if c0 == gs {
		goto bR
	}
	gt = m.G21
	if c0 != gt {
		goto bS
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c1 <= 1073741823 {
		goto bT
	}
	aD = 0
	B = g
	ai = 0
A:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = 0
	w = aD
	aE = gw
B:
	if ai != 0 {
		goto bU
	}
	gx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gy = m.G20
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if gx != gy {
		goto bV
	}
	if c7 <= w {
		goto aw
	}
	gz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(gz+w<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if c8 < 1073741824 {
		bh = bf
		da = c8
		goto ax
	}
	bi = bf
ay:
	n = bi
	aF = w + 1
bW:
	if i == 0 {
		goto C
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dC {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dC + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	aG = m.Env.PyObject_VectorcallMethod(m, gT, b+88, int32(-2147483646), int32(0))
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dD {
		goto az
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	if dE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	if aG == 0 {
		goto bY
	}
	bl = 0
	dF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dF {
		i = n
		w = aF
		aE = bl
		goto B
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dG
	if dG != 0 {
		i = n
		w = aF
		aE = bl
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	i = n
	w = aF
	aE = bl
	goto B
aA:
	if 1073741823 < be {
		aD = aA
		B = aB
		ai = aC
		goto A
	}
	c6 = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		aD = aA
		B = aB
		ai = aC
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = aA
	B = aB
	ai = aC
	goto A
bS:
	az = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	c4 = 546
	bd = 0
	if az == bd {
		h = bd
		j = g
		l = c4
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gu)+112))
	if c5 == 0 {
		h = bd
		j = g
		l = c4
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(g)))
	be = gv
	aA = -1
	aB = az
	aC = c5
	goto aA
bT:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	c3 = 0
	be = c2
	aA = c3
	aB = g
	aC = c3
	goto aA
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	y = n
	z = 547
	goto c
D:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dd {
		goto aB
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = de
	if de != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aB:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	gD = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[391])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dh == df {
		goto bZ
	}
	gF = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	k = gF
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	di = 548
	if k == 0 {
		y = i
		z = di
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dj + 1
b1:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	aj = m.Env.PyObject_VectorcallMethod(m, gI, b+88, int32(-2147483647), dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if dl < 1073741824 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
E:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dp
	if aj == dp {
		y = i
		z = di
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dq {
		goto aC
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dr
	if dr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	Fn13174(m, t)
	a = m.M
	Fn13174(m, ay)
	a = m.M
	Fn13174(m, u)
	a = m.M
	gJ = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[407])))
	gK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if du != 0 {
		goto b3
	}
	gL = m.Env.PyObject_Call(m, e, dt, int32(0))
	a = m.M
	Q = gL
F:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto aD
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	if Q != 0 {
		goto b4
	}
	p = i
	q = 541
	r = 0
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto D
bU:
	db = m.T0[ai].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if db != 0 {
		n = db
		aF = w
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto D
	}
	gA = m.G22
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = Fn13226(m, dc, gB)
	a = m.M
	if gC != 0 {
		goto b5
	}
	y = i
	z = 546
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(bh))) = da + 1
	bi = bh
	goto ay
bV:
	if c7 <= w {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B+16+w<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c9 {
		bi = bg
		goto ay
	}
	bh = bg
	da = c9
	goto ax
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
bZ:
	gG = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	k = gG
	goto b0
b2:
	bk = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dn = bk
b7:
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto E
b6:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm
	goto b7
b3:
	gM = m.G1
	gN = m.Env.Py_EnterRecursiveCall(m, gM+19374)
	a = m.M
	if gN != 0 {
		Q = ds
		goto F
	}
	dv = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, e, dt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv != 0 {
		Q = dv
		goto F
	}
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO != 0 {
		goto b8
	}
	gP = m.G1
	gQ = m.G12
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	m.Env.PyErr_SetString(m, gR, gP+55649)
	a = m.M
b8:
	Q = 0
	goto F
b4:
	dy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dy {
		E = i
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dz
	if dz != 0 {
		E = i
		goto e
	}
	eV = i
	eW = Q
	goto ab
bn:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto aE
	}
	gW = m.G11
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dJ, gX)
	a = m.M
	if gY != 0 {
		goto b9
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dK
	y = dK
	z = 543
	goto c
aE:
	bn = Fn13206(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	if bn != 0 {
		C = bn
		goto bp
	}
	y = 0
	z = 543
	goto c
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
br:
	g3 = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	V = g3
	goto bs
ah:
	hc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hd = m.G43
	if hc == hd {
		goto ca
	}
	W = 0
	al = C
	dZ = -2147483647
	d0 = b + 92
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	X = Fn13193(m, al, d0, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if W == 0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	d3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d3 {
		goto aF
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d4
	if d4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		goto aG
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d7
	if X == d7 {
		goto bm
	}
	d8 = 0
	Fn13237(m, X, d8, d8)
	a = m.M
	bq = 543
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		aI = bq
		goto l
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		aI = bq
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aI = bq
	goto l
ca:
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dV {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dV + 1
cc:
	dW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dW {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto aH
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	W = bp
	al = aH
	dZ = 2
	d0 = b + 88
	goto cb
bi:
	if A == 0 {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eF {
		goto H
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eG
	if eG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eH
	if Y == eH {
		goto I
	}
	eI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eI {
		goto I
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eJ
	if eJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eK
	if Z == eK {
		goto J
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eL {
		goto J
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eM
	if eM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	eN = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = ay
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	if aP == eO {
		goto K
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eP {
		goto K
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eQ
	if eQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	if t == 0 {
		goto L
	}
	eR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eR {
		goto L
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eS
	if eS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if u == 0 {
		E = f
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eT {
		E = f
		goto e
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eU
	if eU != 0 {
		E = f
		goto e
	}
	eV = f
	eW = u
	goto ab
bf:
	hg = m.G1
	hh = m.Env.Py_EnterRecursiveCall(m, hg+19374)
	a = m.M
	if hh != 0 {
		goto aI
	}
	er = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, e, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if er != 0 {
		o = er
		goto U
	}
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi != 0 {
		goto aI
	}
	hj = m.G1
	hk = m.G12
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.Env.PyErr_SetString(m, hl, hj+55649)
	a = m.M
aI:
	o = 0
	goto U
bg:
	hq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bt = hq
	goto bh
bk:
	e0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e0 {
		goto aJ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e1
	if e1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e2 = m.G5
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < e3 {
		ab = e2
		ac = E
		goto O
	}
	e4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e4))) = e3 + 1
	ab = e4
	ac = E
	goto O
}
func Fn13411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fn, b, bv, fo, ar, bw, aX, bx, aY, by, fp, bz, fq, aZ, bA, a0 int32
	var bB, as, fr, fs, ft, fu, bC, fv, bD, a1, a2, bE, fw, bF, bG, a3 int32
	var S, T, fx, fy, fz, fA, bH, bI, c, a4, fB, bJ, fC, bK, fD, fE int32
	var s, bL, fF, bM, bN, G, fG, bO, bP, fH, fI, bQ, bR, e, bS, fJ int32
	var bT, bU, H, bV, bW, bX, at, fK, I, bY, fL, au, av, bZ, b0, b1 int32
	var b2, ad, U, b3, b4, b5, aw, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var ax, fM, a5, J, fN, cf, a6, cg, a7, ch, fO, ay, t, u, fP, ci int32
	var fQ, cj, fR, fS, d, ck, fT, a8, fU, ae, cl, cm, fV, fW, fX, cn int32
	var K, L, co, cp, cq, cr, fY, a9, fZ, af, cs, ct, f0, f1, f2, cu int32
	var f3, f4, cv, cw, N, cx, cy, cz, cA, cB, cC, f5, ba, f6, ag, cD int32
	var cE, f7, f8, f9, cF, O, cG, cH, cI, cJ, cK, ga, cL, gb, cM, gc int32
	var gd, cN, cO, cP, ge, bb, gf, ah, cQ, cR, gg, gh, gi, bc, P, gj int32
	var cS, gk, cT, gl, gm, cU, cV, cW, cX, gn, cY, gp, cZ, gq, gr, g int32
	var c0, gs, gt, c1, c2, c3, az, c4, bd, gu, c5, gv, be, aA, aB, aC int32
	var c6, aD, B, ai, gw, i, w, aE, gx, gy, c7, gz, bf, c8, bg, c9 int32
	var bh, da, bi, db, dc, gA, gB, gC, bj, dd, de, df, gD, dg, gE, dh int32
	var gF, gG, k, di, dj, dk, gH, gI, aj, dl, bk, dm, dn, do, dp, dq int32
	var dr, ds, gJ, dt, gK, du, gL, gM, gN, dv, gO, gP, gQ, gR, Q, dw int32
	var dx, dy, dz, n, aF, dA, dB, dC, gS, gT, aG, dD, dE, bl, dF, dG int32
	var dH, gU, bm, gV, ak, dI, dJ, gW, gX, gY, dK, bn, C, gZ, x, dL int32
	var g0, dM, g1, dN, g2, g3, V, g4, g5, D, dO, dP, dQ, dR, bo, dS int32
	var dT, g6, g7, dU, g8, g9, ha, hb, hc, hd, aH, bp, dV, dW, dX, dY int32
	var W, al, dZ, d0, X, d1, d2, d3, d4, d5, d6, d7, d8, bq, d9, ea int32
	var aI, eb, ec, br, ed, y, z, aJ, bs, ee, ef, h, j, l, eg, eh int32
	var ei, ej, ek, f, v, aK, el, em, aL, en, eo, ep, A, Y, Z, aa int32
	var he, eq, hf, hg, hh, er, hi, hj, hk, hl, o, es, et, eu, ev, hm int32
	var hn, ho, hp, hq, bt, ew, ex, hr, aM, R, ey, aN, ez, eA, eB, eC int32
	var aO, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aP, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, E, eX, bu, hs, ht, am, eY, eZ, e0, e1 int32
	var e2, e3, e4, p, q, r, aQ, e5, e6, an, ao, F, aR, e7, e8, e9 int32
	var fa, fb, ab, ac, fc, fd, aS, fe, ff, aT, fg, fh, ap, aU, hu, hv int32
	var hw, aV, fi, fj, aW, fk, fl, fm, aq int32
	var hx int64
	_, _, _ = ft, hb, hw
	fn = m.G0
	b = fn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bv = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fo
	hx = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hx
	if l3 == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto g
	}
	if ar == 0 {
		goto M
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto N
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as + 49377
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as + 30434
	fr = m.G10
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, as+123345, b+16)
	a = m.M
h:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto m
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fk {
		goto m
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fl
	if fl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
m:
	fm = m.G1
	Fn13203(m, fm+49345, 551, fm+2568)
	a = m.M
	aq = 0
i:
	m.G0 = b + 112
	return aq
g:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV == 0 {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fi {
		goto h
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fj
	if fj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 49377
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU + 30434
	hu = m.G10
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, aU+123345, b+48)
	a = m.M
	goto g
aN:
	ap = S + 2
	goto f
aO:
	ap = S + 3
	goto f
j:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	fB = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[391])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if bK == a4 {
		goto aP
	}
	fD = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, bJ)
	a = m.M
	s = fD
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto aR
	}
	bL = 0
	an = bL
	ao = 556
	F = bL
k:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto n
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e7 {
		goto n
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8
	if e8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	if F == 0 {
		goto o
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
o:
	fb = m.G1
	Fn13203(m, fb+49345, ao, fb+2568)
	a = m.M
	ab = 0
	ac = an
O:
	if ac == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto q
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fe {
		goto q
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ff
	if ff != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aT == 0 {
		aq = ab
		goto i
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		aq = ab
		goto i
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		aq = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aq = ab
	goto i
P:
	bD = (2 - l2) & 3
	if bD == 0 {
		a3 = l2
		goto aS
	}
	a1 = l2
	a2 = b + 80 + l2<<2
	bE = bD
aT:
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fw == 0 {
		ap = a1
		goto f
	}
	bF = a1 + 1
	bG = bE + -1
	if bG != 0 {
		a1 = bF
		a2 = a2 + 4
		bE = bG
		goto aT
	}
	a3 = bF
aS:
	if uint32(l2+1) < 3 {
		goto j
	}
	S = a3
	T = b + 80 + a3<<2
aU:
	fx = *(*int32)(unsafe.Add(a, uint32(T)))
	if fx == 0 {
		ap = S
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fy != 0 {
		goto aV
	}
	ap = S + 1
	goto f
aK:
	fu = m.G1
	bC = 0
	fv = Fn13324(m, l3, bw, b+88, b+80, l2, ar, fu+49377, bC)
	a = m.M
	if fv < bC {
		goto g
	}
	goto P
M:
	if l2 != 2 {
		goto aM
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bA {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bA + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bB {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bB + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	goto j
N:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = by + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	fp = m.G1
	bz = 0
	fq = Fn13324(m, l3, bw, b+88, b+80, l2, ar, fp+49377, bz)
	a = m.M
	if fq < bz {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto P
aL:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bx {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bx + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	goto N
aV:
	fz = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fz == 0 {
		goto aN
	}
	fA = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fA == 0 {
		goto aO
	}
	bH = S + 4
	if bH != 2 {
		S = bH
		T = T + 16
		goto aU
	}
	goto j
aP:
	fE = m.Env.PyObject_GetAttr(m, c, bJ)
	a = m.M
	s = fE
	goto aQ
aR:
	fF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[392])))
	G = m.Env.X_PyType_Lookup(m, bM, bN)
	a = m.M
	if G == 0 {
		goto a0
	}
	fG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fG)+136))
	if bO != 0 {
		goto a1
	}
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bP {
		e = G
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bP + 1
	e = G
Q:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	fJ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[393])))
	H = m.Env.X_PyType_Lookup(m, bT, bU)
	a = m.M
	if H == bS {
		goto a2
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+136))
	if bW != 0 {
		goto a3
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bX + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = H
	bY = bV
a5:
	fL = m.G43
	if bY == fL {
		goto a6
	}
	ad = I
	U = 0
	b3 = b + 92
	b4 = -2147483648
a7:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	aw = Fn13193(m, ad, b3, b4)
	a = m.M
	if U == b5 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if aw == ca {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto S
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cc
	if cc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	a5 = fM
a8:
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	if J == 0 {
		goto a9
	}
	fN = m.G5
	if J != fN {
		goto ba
	}
a9:
	cf = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if cf != 0 {
		a5 = cf
		goto a8
	}
	a6 = 0
	ay = a6
	t = a6
	u = a6
bb:
	fP = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[394])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cj == 0 {
		goto bc
	}
	fR = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	d = fR
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto be
	}
	f = 0
	v = 557
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK == 0 {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < el {
		goto t
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = em
	if em != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aL == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < en {
		goto u
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eo
	if eo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	ep = m.G1
	Fn13203(m, ep+49345, v, ep+2568)
	a = m.M
	Fn13334(m, ax, b+100, b+104, b+108)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if aa == 0 {
		R = A
		goto v
	}
	he = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if eq != 0 {
		goto bf
	}
	hf = m.Env.PyObject_Call(m, e, aa, int32(0))
	a = m.M
	o = hf
U:
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < es {
		goto V
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = et
	if et != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	eu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	if o == 0 {
		R = A
		goto v
	}
	hm = m.G31
	if o == hm {
		goto X
	}
	hn = m.G30
	if o == hn {
		goto X
	}
	ho = m.G5
	if o != ho {
		goto bg
	}
X:
	hp = m.G31
	bt = base.B2i32(o == hp)
bh:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto Y
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if bt < 0 {
		R = A
		goto v
	}
	if bt != 0 {
		goto bi
	}
	hr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, hr, A, Y, Z)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	R = aM
v:
	ey = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ay
	if aN == 0 {
		goto w
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ez {
		goto w
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eA
	if eA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	eB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eB {
		goto x
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eC
	if eC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	aO = 556
	if u == 0 {
		p = f
		q = aO
		r = R
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		p = f
		q = aO
		r = R
		goto d
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		p = f
		q = aO
		r = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = f
	q = aO
	r = R
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		an = p
		ao = q
		F = r
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e5 {
		an = p
		ao = q
		F = r
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e6
	if e6 != 0 {
		an = p
		ao = q
		F = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	an = p
	ao = q
	F = r
	goto k
Z:
	bR = 0
	p = bR
	q = 556
	r = bR
	goto d
a1:
	bQ = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, G, s, bM)
	a = m.M
	if bQ != 0 {
		e = bQ
		goto Q
	}
	goto Z
a0:
	fH = m.G4
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	m.Env.PyErr_SetObject(m, fI, bN)
	a = m.M
	goto Z
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eX + 1
bj:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	am = m.Env.PyObject_VectorcallMethod(m, ht, b+88, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aa
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if am != 0 {
		goto bk
	}
	p = E
	q = 564
	r = bu
	goto d
ab:
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
	E = eV
	goto e
a:
	eg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eg {
		goto ac
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eh
	if eh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ei
	if h == ei {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ej {
		goto y
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ek
	if ek != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	f = 0
	v = l
	goto b
ad:
	h = 0
	j = d
	l = 557
	goto a
bl:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	bs = 558
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		f = aJ
		v = bs
		goto b
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		f = aJ
		v = bs
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = aJ
	v = bs
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f = y
	v = z
	goto b
bm:
	ec = 558
	br = 0
	ed = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ed == br {
		f = br
		v = ec
		goto b
	}
	h = br
	j = ed
	l = ec
	goto a
l:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	f = eb
	v = aI
	goto b
ae:
	dH = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[396])))
	bm = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[397])))
	gV = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bm, gV)
	a = m.M
	if ak == 0 {
		goto bn
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dI + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	C = ak
bp:
	gZ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[398])))
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dL + 1
bq:
	g0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[394])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dN == 0 {
		goto br
	}
	g2 = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	V = g2
bs:
	if V == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	D = m.Env.PyObject_VectorcallMethod(m, g5, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	dO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		goto ag
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dR
	if dR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	bo = 0
	dS = 558
	if D == bo {
		y = bo
		z = dS
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g6 = m.G17
	if dT == g6 {
		goto ah
	}
	g7 = m.G5
	if D == g7 {
		goto ah
	}
	dU = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dU + 30500
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, dU+30205, b)
	a = m.M
	y = bo
	z = dS
	goto c
bt:
	cC = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[396])))
	ba = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[400])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f5, ba, f6)
	a = m.M
	if ag == 0 {
		goto bu
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cD {
		O = ag
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD + 1
	O = ag
ai:
	cG = Fn13350(m, d, O)
	a = m.M
	if cG < 0 {
		h = O
		j = d
		l = L
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto ak
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cG != 0 {
		goto ae
	}
	ga = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[410])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gb)+76))
	if cM == 0 {
		goto bv
	}
	gc = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, c, cL, bI)
	a = m.M
	cN = gc
bw:
	cO = 0
	if cO <= cN {
		goto bx
	}
	y = cO
	z = 559
	goto c
al:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto am
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto ae
z:
	cx = Fn13350(m, d, N)
	a = m.M
	if cx < 0 {
		h = N
		j = d
		l = L
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cy {
		goto an
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cz
	if cz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
an:
	if cx == 0 {
		goto bt
	}
	goto al
s:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ao
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	p = 0
	q = 556
	r = 0
	goto d
a2:
	f3 = m.G4
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetObject(m, f4, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto s
a3:
	at = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, H, s, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	if at == 0 {
		goto s
	}
	fK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	I = at
	bY = fK
	goto a5
a6:
	au = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bZ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ + 1
by:
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b0 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto ap
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	ad = av
	U = au
	b3 = b + 88
	b4 = 1
	goto a7
ba:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cg + 1
bA:
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ch {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ch + 1
bB:
	fO = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	ay = J
	t = a7
	u = fO
	goto bb
bc:
	fS = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	d = fS
	goto bd
be:
	ck = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[396])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[402])))
	fU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fT, a8, fU)
	a = m.M
	if ae == 0 {
		goto bC
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		K = ae
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl + 1
	K = ae
aq:
	L = 557
	co = Fn13350(m, d, K)
	a = m.M
	if co < 0 {
		h = K
		j = d
		l = L
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cp {
		goto ar
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cq
	if cq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if co != 0 {
		goto al
	}
	cr = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[396])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[403])))
	fZ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fY, a9, fZ)
	a = m.M
	if af == 0 {
		goto bD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		N = af
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cs + 1
	N = af
	goto z
bC:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bE
	}
	fV = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, cm, fW)
	a = m.M
	if fX == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cn = Fn13206(m, a8)
	a = m.M
	if cn == 0 {
		goto ad
	}
	K = cn
	goto aq
bD:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto as
	}
	f0 = m.G11
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, ct, f1)
	a = m.M
	if f2 != 0 {
		goto bF
	}
	h = 0
	j = d
	l = L
	goto a
as:
	cu = Fn13206(m, a9)
	a = m.M
	if cu != 0 {
		N = cu
		goto z
	}
	h = 0
	j = d
	l = L
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bu:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto at
	}
	f7 = m.G11
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cE, f8)
	a = m.M
	if f9 != 0 {
		goto bG
	}
	h = 0
	j = d
	l = L
	goto a
at:
	cF = Fn13206(m, ba)
	a = m.M
	if cF != 0 {
		O = cF
		goto ai
	}
	h = 0
	j = d
	l = L
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bv:
	gd = m.Env.PyObject_SetAttr(m, c, cL, bI)
	a = m.M
	cN = gd
	goto bw
bx:
	cP = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[396])))
	bb = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[400])))
	gf = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bb, gf)
	a = m.M
	if ah == 0 {
		goto bH
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cQ + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	P = ah
bJ:
	gj = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[394])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gk)+76))
	if cT == 0 {
		goto bK
	}
	gl = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, c, cS, P)
	a = m.M
	cU = gl
bL:
	cV = 0
	if cV <= cU {
		goto bM
	}
	h = cV
	j = P
	l = 560
	goto a
bH:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto au
	}
	gg = m.G11
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, cR, gh)
	a = m.M
	if gi != 0 {
		goto bN
	}
	aI = 560
	goto l
au:
	bc = Fn13206(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	if bc != 0 {
		P = bc
		goto bJ
	}
	f = 0
	v = 560
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bK:
	gm = m.Env.PyObject_SetAttr(m, c, cS, P)
	a = m.M
	cU = gm
	goto bL
bM:
	cW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cW {
		goto av
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cX
	if cX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	gn = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[404])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cZ == 0 {
		goto bO
	}
	gq = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, cY)
	a = m.M
	g = gq
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if g != 0 {
		goto bQ
	}
	f = 0
	v = 561
	goto b
bO:
	gr = m.Env.PyObject_GetAttr(m, c, cY)
	a = m.M
	g = gr
	goto bP
bQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gs = m.G20
	if c0 == gs {
		goto bR
	}
	gt = m.G21
	if c0 != gt {
		goto bS
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c1 <= 1073741823 {
		goto bT
	}
	aD = 0
	B = g
	ai = 0
A:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = 0
	w = aD
	aE = gw
B:
	if ai != 0 {
		goto bU
	}
	gx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gy = m.G20
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if gx != gy {
		goto bV
	}
	if c7 <= w {
		goto aw
	}
	gz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(gz+w<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if c8 < 1073741824 {
		bh = bf
		da = c8
		goto ax
	}
	bi = bf
ay:
	n = bi
	aF = w + 1
bW:
	if i == 0 {
		goto C
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dC {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dC + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	aG = m.Env.PyObject_VectorcallMethod(m, gT, b+88, int32(-2147483646), int32(0))
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dD {
		goto az
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	if dE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	if aG == 0 {
		goto bY
	}
	bl = 0
	dF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dF {
		i = n
		w = aF
		aE = bl
		goto B
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dG
	if dG != 0 {
		i = n
		w = aF
		aE = bl
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	i = n
	w = aF
	aE = bl
	goto B
aA:
	if 1073741823 < be {
		aD = aA
		B = aB
		ai = aC
		goto A
	}
	c6 = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		aD = aA
		B = aB
		ai = aC
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = aA
	B = aB
	ai = aC
	goto A
bS:
	az = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	c4 = 561
	bd = 0
	if az == bd {
		h = bd
		j = g
		l = c4
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gu)+112))
	if c5 == 0 {
		h = bd
		j = g
		l = c4
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(g)))
	be = gv
	aA = -1
	aB = az
	aC = c5
	goto aA
bT:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	c3 = 0
	be = c2
	aA = c3
	aB = g
	aC = c3
	goto aA
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	y = n
	z = 562
	goto c
D:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dd {
		goto aB
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = de
	if de != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aB:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	gD = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[391])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dh == df {
		goto bZ
	}
	gF = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	k = gF
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	di = 563
	if k == 0 {
		y = i
		z = di
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dj + 1
b1:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	aj = m.Env.PyObject_VectorcallMethod(m, gI, b+88, int32(-2147483647), dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if dl < 1073741824 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
E:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dp
	if aj == dp {
		y = i
		z = di
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dq {
		goto aC
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dr
	if dr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	Fn13174(m, t)
	a = m.M
	Fn13174(m, ay)
	a = m.M
	Fn13174(m, u)
	a = m.M
	gJ = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[407])))
	gK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if du != 0 {
		goto b3
	}
	gL = m.Env.PyObject_Call(m, e, dt, int32(0))
	a = m.M
	Q = gL
F:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto aD
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	if Q != 0 {
		goto b4
	}
	p = i
	q = 556
	r = 0
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto D
bU:
	db = m.T0[ai].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if db != 0 {
		n = db
		aF = w
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto D
	}
	gA = m.G22
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = Fn13226(m, dc, gB)
	a = m.M
	if gC != 0 {
		goto b5
	}
	y = i
	z = 561
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(bh))) = da + 1
	bi = bh
	goto ay
bV:
	if c7 <= w {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B+16+w<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c9 {
		bi = bg
		goto ay
	}
	bh = bg
	da = c9
	goto ax
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
bZ:
	gG = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	k = gG
	goto b0
b2:
	bk = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dn = bk
b7:
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto E
b6:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm
	goto b7
b3:
	gM = m.G1
	gN = m.Env.Py_EnterRecursiveCall(m, gM+19374)
	a = m.M
	if gN != 0 {
		Q = ds
		goto F
	}
	dv = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, e, dt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv != 0 {
		Q = dv
		goto F
	}
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO != 0 {
		goto b8
	}
	gP = m.G1
	gQ = m.G12
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	m.Env.PyErr_SetString(m, gR, gP+55649)
	a = m.M
b8:
	Q = 0
	goto F
b4:
	dy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dy {
		E = i
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dz
	if dz != 0 {
		E = i
		goto e
	}
	eV = i
	eW = Q
	goto ab
bn:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto aE
	}
	gW = m.G11
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dJ, gX)
	a = m.M
	if gY != 0 {
		goto b9
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dK
	y = dK
	z = 558
	goto c
aE:
	bn = Fn13206(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	if bn != 0 {
		C = bn
		goto bp
	}
	y = 0
	z = 558
	goto c
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
br:
	g3 = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	V = g3
	goto bs
ah:
	hc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hd = m.G43
	if hc == hd {
		goto ca
	}
	W = 0
	al = C
	dZ = -2147483647
	d0 = b + 92
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	X = Fn13193(m, al, d0, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if W == 0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	d3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d3 {
		goto aF
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d4
	if d4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		goto aG
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d7
	if X == d7 {
		goto bm
	}
	d8 = 0
	Fn13237(m, X, d8, d8)
	a = m.M
	bq = 558
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		aI = bq
		goto l
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		aI = bq
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aI = bq
	goto l
ca:
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dV {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dV + 1
cc:
	dW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dW {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto aH
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	W = bp
	al = aH
	dZ = 2
	d0 = b + 88
	goto cb
bi:
	if A == 0 {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eF {
		goto H
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eG
	if eG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eH
	if Y == eH {
		goto I
	}
	eI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eI {
		goto I
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eJ
	if eJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eK
	if Z == eK {
		goto J
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eL {
		goto J
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eM
	if eM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	eN = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = ay
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	if aP == eO {
		goto K
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eP {
		goto K
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eQ
	if eQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	if t == 0 {
		goto L
	}
	eR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eR {
		goto L
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eS
	if eS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if u == 0 {
		E = f
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eT {
		E = f
		goto e
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eU
	if eU != 0 {
		E = f
		goto e
	}
	eV = f
	eW = u
	goto ab
bf:
	hg = m.G1
	hh = m.Env.Py_EnterRecursiveCall(m, hg+19374)
	a = m.M
	if hh != 0 {
		goto aI
	}
	er = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, e, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if er != 0 {
		o = er
		goto U
	}
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi != 0 {
		goto aI
	}
	hj = m.G1
	hk = m.G12
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.Env.PyErr_SetString(m, hl, hj+55649)
	a = m.M
aI:
	o = 0
	goto U
bg:
	hq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bt = hq
	goto bh
bk:
	e0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e0 {
		goto aJ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e1
	if e1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e2 = m.G5
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < e3 {
		ab = e2
		ac = E
		goto O
	}
	e4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e4))) = e3 + 1
	ab = e4
	ac = E
	goto O
}
func Fn13414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, gd, b, cg, ch, g, bA, bB, bC, ci, bD, cj, ck, cl, ge, cm int32
	var gf, cn, gg, co, gh, cp, aX, gi, gj, bE, cq, cr, gk, cs, gl, ct int32
	var aY, cu, bF, bG, cv, gm, cw, cx, bH, Q, R, gn, gp, gq, gr, cy int32
	var bI, cz, bJ, cA, gs, cB, gt, gu, gv, bK, cC, gw, cD, gx, bL, A int32
	var S, cE, aZ, bM, bN, cF, gy, cG, cH, u, gz, a0, gA, gB, gC, gD int32
	var cI, cJ, cK, cL, cM, c, cN, cO, cP, cQ, gE, v, gF, Y, gG, gH int32
	var gI, gJ, cR, gK, gL, a1, gM, gN, Z, cS, cT, cU, cV, gO, gP, gQ int32
	var cW, cX, gR, gS, a2, gT, gU, aa, cY, cZ, c0, gV, gW, c1, gX, bO int32
	var gY, ab, c2, c3, gZ, g0, g1, c4, o, g2, c5, g3, c6, g4, g5, p int32
	var c7, c8, g6, g7, bP, bQ, c9, da, db, dc, ac, dd, T, de, df, U int32
	var dg, dh, di, dj, g8, dk, ad, dl, dm, g9, bR, ha, dn, bS, hb, hc int32
	var do, hd, he, hf, hg, dp, dq, ae, hh, hi, hj, hk, dr, ds, dt, hl int32
	var bT, hm, af, du, dv, hn, ho, hp, dw, f, ag, dx, hq, hr, dy, dz int32
	var a3, dA, hs, dB, dC, i, bU, B, l, ht, hu, dD, hv, bV, dE, bW int32
	var dF, dG, bX, bY, dH, dI, hw, hx, hy, dJ, dK, dL, dM, bZ, dN, h int32
	var dO, dP, hz, dQ, b0, hA, dR, hB, hC, j, ah, dS, dT, b1, w, dU int32
	var b2, dV, hD, dW, hE, hF, dX, dY, C, D, dZ, d0, d1, d2, hG, d3 int32
	var hH, hI, d4, hJ, hK, hL, hM, b3, d5, E, d6, d7, d8, d9, hN, b4 int32
	var hO, b5, ea, eb, a4, b6, b7, F, G, H, x, I, ec, ed, ee, a5 int32
	var a6, a7, a8, a9, ba, bb, ef, eg, ai, aj, ak, al, am, an, q, hP int32
	var eh, hQ, ei, hR, hS, n, ej, ek, el, hT, b8, hU, ao, em, en, hV int32
	var hW, hX, eo, r, hY, hZ, b9, ca, ep, eq, er, es, et, eu, ap, V int32
	var h0, h1, y, ev, ew, ex, ey, ez, bc, eA, h2, eB, eC, J, h3, h4 int32
	var eD, eE, eF, eG, z, eH, eI, h5, aq, h6, h7, h8, h9, ia, ar, eJ int32
	var eK, eL, eM, ib, ic, as, eN, eO, eP, eQ, cb, cc, eR, eS, eT, eU int32
	var W, eV, eW, at, eX, eY, eZ, e0, e1, e2, e3, au, e4, id, cd, ie int32
	var av, e5, e6, ig, ih, ii, e7, s, ij, e8, ik, e9, il, im, t, fa int32
	var fb, in, io, ce, cf, fc, fd, fe, ff, X, fg, aw, fh, ip, fi, fj int32
	var fk, fl, fm, ax, iq, ir, is, it, ay, d, e, fn, bd, fo, fp, fq int32
	var fr, fs, ft, be, az, aA, aB, aC, aD, aE, fu, fv, aF, aG, aH, aI int32
	var aJ, fw, fx, fy, fz, fA, fB, aK, aL, aM, aN, aO, fC, fD, aP, aQ int32
	var aR, aS, bf, bg, bh, bi, fE, fF, K, bj, bk, bl, bm, L, fG, fH int32
	var fI, fJ, fK, k, N, O, P, fL, fM, bn, fN, fO, bo, fP, fQ, bp int32
	var fR, fS, bq, fT, fU, br, fV, fW, fX, fY, aT, bs, iu, iv, iw, bt int32
	var fZ, f0, bu, f1, f2, bv, f3, f4, bw, f5, f6, bx, f7, f8, f9, ga int32
	var gb, aU, aV int32
	var gc, ix, iy, iz, aW, by int64
	_, _, _, _ = gz, gC, h3, iw
	bz = 0
	gd = m.G0
	b = gd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gc
	cg = 2
	if cg < l2 {
		goto aJ
	}
	ch = cg
aK:
	g = m.Env.PyTuple_FromArray(m, l1+8, ch+-2)
	a = m.M
	if g == 0 {
		aU = b
		aV = bz
		goto e
	}
	bA = m.G1
	ix = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iz
	if l3 == 0 {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB < 0 {
		goto N
	}
	if bB == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ci {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ci + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
aL:
	ck = 2
	if l2 < ck {
		goto aP
	}
	cl = ck
aQ:
	ge = m.G1
	cm = 0
	gf = Fn13324(m, l3, l1+l2<<2, b+64, b+96, cl, bB, ge+45274, cm)
	a = m.M
	if gf < cm {
		goto N
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cn != 0 {
		aX = cn
		goto aR
	}
	gg = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < co {
		goto aS
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = co + 1
aS:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	aX = cp
aR:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gi != 0 {
		goto aT
	}
	gj = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[415])))
	cq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cq {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cq + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
aT:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cr != 0 {
		aY = cr
		goto aV
	}
	gk = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < cs {
		goto aW
	}
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(gl))) = cs + 1
aW:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	aY = ct
aV:
	if 1 < l2 {
		A = aY
		S = aX
		goto f
	}
	cu = (2 - l2) & 3
	if cu == 0 {
		bH = l2
		goto aX
	}
	bF = b + 96 + l2<<2
	bG = l2
	cv = cu
aY:
	gm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gm == 0 {
		aT = bG
		goto g
	}
	cw = bG + 1
	cx = cv + -1
	if cx != 0 {
		bF = bF + 4
		bG = cw
		cv = cx
		goto aY
	}
	bH = cw
aX:
	if uint32(l2+1) < 3 {
		A = aY
		S = aX
		goto f
	}
	Q = b + 96 + bH<<2
	R = bH
aZ:
	gn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gn == 0 {
		aT = R
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if gp != 0 {
		goto a0
	}
	aT = R + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs + 45274
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs + 30434
	iu = m.G10
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, bs+123345, b+32)
	a = m.M
N:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bt == 0 {
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fZ {
		goto h
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f0
	if f0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
h:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bu == 0 {
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f1 {
		goto n
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f2
	if f2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bv == 0 {
		goto o
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f3 {
		goto o
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f4
	if f4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bw == 0 {
		goto p
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f5 {
		goto p
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f6
	if f6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bx == 0 {
		goto q
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f7 {
		goto q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f8
	if f8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
q:
	f9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= f9 {
		goto O
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ga
	if ga != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	gb = m.G1
	Fn13203(m, gb+45240, 610, gb+2568)
	a = m.M
	aU = b
	aV = bz
e:
	m.G0 = aU + 128
	return aV
aJ:
	ch = l2
	goto aK
a1:
	aT = R + 2
	goto g
a2:
	aT = R + 3
	goto g
b:
	fL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fL {
		goto P
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fM
	if fM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if bn == 0 {
		goto r
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fN {
		goto r
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fO
	if fO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
r:
	bo = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if bo == 0 {
		goto s
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fP {
		goto s
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fQ
	if fQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+104))
	if bp == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
t:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if bq == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if br == 0 {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fV {
		goto v
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fW
	if fW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	fX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= fX {
		aU = k
		aV = N
		goto e
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fY
	if fY != 0 {
		aU = k
		aV = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aU = k
	aV = N
	goto e
i:
	if L == 0 {
		goto w
	}
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto w
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	if K == 0 {
		goto x
	}
	fI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fI {
		goto x
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fJ
	if fJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	fK = m.G1
	Fn13203(m, fK+45240, bk, fK+2568)
	a = m.M
	k = bj
	N = 0
	O = bl
	P = bm
	goto b
Q:
	fE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fE {
		K = bf
		bj = b
		bk = bg
		bl = g
		bm = c
		L = bi
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fF
	if fF != 0 {
		K = bf
		bj = b
		bk = bg
		bl = g
		bm = c
		L = bi
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	K = bf
	bj = b
	bk = bg
	bl = g
	bm = c
	L = bi
	goto i
j:
	if aR == 0 {
		K = aP
		bj = b
		bk = aQ
		bl = g
		bm = c
		L = aS
		goto i
	}
	bf = aP
	bg = aQ
	bh = aR
	bi = aS
	goto Q
y:
	fC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fC {
		aP = aK
		aQ = aL
		aR = aM
		aS = aO
		goto j
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fD
	if fD != 0 {
		aP = aK
		aQ = aL
		aR = aM
		aS = aO
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aP = aK
	aQ = aL
	aR = aM
	aS = aO
	goto j
R:
	fB = 0
	aK = fB
	aL = fy
	aM = fz
	aN = fA
	aO = fB
	goto y
S:
	fy = fw
	fz = 0
	fA = fx
	goto R
k:
	if aI == 0 {
		aP = aF
		aQ = aG
		aR = aH
		aS = aJ
		goto j
	}
	aK = aF
	aL = aG
	aM = aH
	aN = aI
	aO = aJ
	goto y
z:
	fu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fu {
		aF = aA
		aG = aB
		aH = aC
		aI = aD
		aJ = aE
		goto k
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fv
	if fv != 0 {
		aF = aA
		aG = aB
		aH = aC
		aI = aD
		aJ = aE
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aF = aA
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	goto k
T:
	be = 0
	az = fs
	aA = be
	aB = ft
	aC = be
	aD = be
	aE = be
	goto z
A:
	fw = 648
	fx = n
	goto S
B:
	fr = 0
	az = y
	aA = 0
	aB = eN
	aC = fr
	aD = n
	aE = fr
	goto z
a3:
	bd = Fn13416(m, ay)
	a = m.M
	if bd != 0 {
		goto a4
	}
	fo = m.G1
	Fn13203(m, fo+45240, 678, fo+2568)
	a = m.M
a4:
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		k = b
		N = bd
		O = g
		P = c
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		k = b
		N = bd
		O = g
		P = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	k = b
	N = bd
	O = g
	P = c
	goto b
a:
	fn = m.G1
	Fn13203(m, fn+45240, d, fn+2568)
	a = m.M
	k = b
	N = 0
	O = g
	P = e
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	cN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cN {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cN + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bM
	cO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cO {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cO + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S
	cP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cP + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cQ {
		v = A
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ + 1
	gE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = gE
a8:
	gF = m.G5
	if v == gF {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if Y < 1073741824 {
		goto a9
	}
	gG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG)+87)))
	if gH&1 == 0 {
		goto V
	}
ba:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gO = m.G5
	if cV == gO {
		goto C
	}
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[415])))
	cW = Fn13381(m, cV, gQ)
	a = m.M
	if 0 <= cW {
		goto bb
	}
	d = 639
	e = c
	goto a
W:
	gD = *(*int32)(unsafe.Add(a, uint32(aZ)+152))
	cI = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, aZ, 0)
	a = m.M
	if cI != 0 {
		c = cI
		goto U
	}
	cJ = 610
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		d = cJ
		e = cK
		goto a
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	d = cJ
	e = cM
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 45274
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 30434
	gA = m.G10
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, a0+123345, b)
	a = m.M
	goto h
f:
	cE = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[416])))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[417])))
	if cF < 1 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if gy != 40 {
		goto W
	}
	cG = m.G1
	cH = cF + -1
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[417]))) = cH
	u = *(*int32)(unsafe.Add(a, uint32(cG+997524+cH<<2)+1804))
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(u))) = aW
	gz = m.Env.PyObject_Init(m, u, aZ)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
	goto U
M:
	if l2 < 2 {
		goto bc
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cz {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cz + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cA + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	gs = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < cB {
		goto bf
	}
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(gt))) = cB + 1
bf:
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gu
	gv = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[415])))
	cC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cC {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cC + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	gw = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < cD {
		goto bh
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = cD + 1
bh:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	A = bL
	S = bL
	goto f
aP:
	cl = l2
	goto aQ
a0:
	gq = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if gq == 0 {
		goto a1
	}
	gr = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if gr == 0 {
		goto a2
	}
	cy = R + 4
	if cy != 2 {
		Q = Q + 16
		R = cy
		goto aZ
	}
	A = aY
	S = aX
	goto f
C:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gW = m.G5
	if gV == gW {
		goto X
	}
	c1 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[396])))
	bO = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[418])))
	gY = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bO, gY)
	a = m.M
	if ab == 0 {
		goto bi
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c2 {
		o = ab
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2 + 1
	o = ab
Y:
	g2 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[419])))
	g3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if c6 == 0 {
		goto bj
	}
	g4 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, o, c5)
	a = m.M
	p = g4
bk:
	if p != 0 {
		goto bl
	}
	fw = 643
	fx = o
	goto S
V:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gL
	a1 = 638
	gM = m.G10
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	Z = Fn13193(m, gN, b+68, -2147483647)
	a = m.M
	if Z == cR {
		d = a1
		e = c
		goto a
	}
	cS = 0
	Fn13237(m, Z, cS, cS)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cT {
		d = a1
		e = c
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU
	if cU != 0 {
		d = a1
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	d = a1
	e = c
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
	gI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+84))
	if Y == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	if Y != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if gJ&16777216 != 0 {
		goto ba
	}
	goto V
bb:
	if cW == 0 {
		goto C
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cX
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gS
	a2 = 640
	gT = m.G25
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aa = Fn13193(m, gU, b+68, -2147483647)
	a = m.M
	if aa == cX {
		d = a2
		e = c
		goto a
	}
	cY = 0
	Fn13237(m, aa, cY, cY)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		d = a2
		e = c
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		d = a2
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = a2
	e = c
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	e4 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[396])))
	cd = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[422])))
	ie = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, id, cd, ie)
	a = m.M
	if av == 0 {
		goto bm
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		s = av
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = e5 + 1
	s = av
aa:
	ij = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[423])))
	ik = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if e9 == 0 {
		goto bn
	}
	il = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, s, e8)
	a = m.M
	t = il
bo:
	if t != 0 {
		goto bp
	}
	fs = s
	ft = 655
	goto T
D:
	hP = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[424])))
	hQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if ei == 0 {
		goto bq
	}
	hR = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, q, eh)
	a = m.M
	n = hR
br:
	if n != 0 {
		goto bs
	}
	fs = q
	ft = 647
	goto T
l:
	if ai == 0 {
		aF = aj
		aG = ak
		aH = al
		aI = am
		aJ = an
		goto k
	}
	az = ai
	aA = aj
	aB = ak
	aC = al
	aD = am
	aE = an
	goto z
ab:
	ef = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ef {
		ai = a5
		aj = a7
		ak = a8
		al = a9
		am = ba
		an = bb
		goto l
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eg
	if eg != 0 {
		ai = a5
		aj = a7
		ak = a8
		al = a9
		am = ba
		an = bb
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	ai = a5
	aj = a7
	ak = a8
	al = a9
	am = ba
	an = bb
	goto l
X:
	g9 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[425])))
	ha = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(ha)+64))
	if dn == 0 {
		goto bt
	}
	bS = 645
	hb = m.G1
	hc = m.Env.Py_EnterRecursiveCall(m, hb+19374)
	a = m.M
	if hc != 0 {
		d = bS
		e = c
		goto a
	}
	do = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, bR, g, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if do != 0 {
		dq = do
		goto ac
	}
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd != 0 {
		d = bS
		e = c
		goto a
	}
	he = m.G1
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+55649)
	a = m.M
	d = bS
	e = c
	goto a
bi:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto ad
	}
	gZ = m.G11
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, c3, g0)
	a = m.M
	if g1 != 0 {
		goto bu
	}
	d = 643
	e = c
	goto a
ad:
	c4 = Fn13206(m, bO)
	a = m.M
	if c4 != 0 {
		o = c4
		goto Y
	}
	d = 643
	e = c
	goto a
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bj:
	g5 = m.Env.PyObject_GetAttr(m, o, c5)
	a = m.M
	p = g5
	goto bk
bl:
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto ae
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G43
	if g6 == g7 {
		goto bv
	}
	ac = p
	dd = -2147483648
	T = 0
	de = b + 68
bw:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = Fn13193(m, ac, de, dd)
	a = m.M
	if T == df {
		goto E
	}
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < di {
		goto af
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dj
	if dj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	if U != 0 {
		goto bx
	}
	d = 643
	e = c
	goto a
bv:
	bP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c9 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c9 + 1
by:
	da = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < da {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = da + 1
bz:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	ac = bP
	dd = 1
	T = bQ
	de = b + 64
	goto bw
bx:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dk = Fn13377(m, g8, U)
	a = m.M
	if dk == 0 {
		ad = 0
		a5 = ad
		a6 = U
		a7 = ad
		a8 = 643
		a9 = ad
		ba = ad
		bb = ad
		goto ab
	}
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dk
	goto X
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dq
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hh = m.G31
	if ae == hh {
		goto ai
	}
	hi = m.G30
	if ae == hi {
		goto ai
	}
	hj = m.G5
	if ae != hj {
		goto bA
	}
ai:
	hk = m.G31
	ds = base.B2i32(ae == hk)
bB:
	if ds == 0 {
		goto bC
	}
	dt = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[396])))
	bT = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[426])))
	hm = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bT, hm)
	a = m.M
	if af == 0 {
		goto bD
	}
	du = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < du {
		q = af
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = du + 1
	q = af
	goto D
bt:
	dp = m.Env.PyObject_Call(m, bR, g, int32(0))
	a = m.M
	if dp != 0 {
		dq = dp
		goto ac
	}
	d = 645
	e = c
	goto a
bA:
	dr = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if 0 <= dr {
		ds = dr
		goto bB
	}
	d = 646
	e = c
	goto a
bC:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f != 0 {
		goto bE
	}
	d = 651
	e = c
	goto a
bD:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto aj
	}
	hn = m.G11
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, dv, ho)
	a = m.M
	if hp != 0 {
		goto bF
	}
	d = 647
	e = c
	goto a
aj:
	dw = Fn13206(m, bT)
	a = m.M
	if dw != 0 {
		q = dw
		goto D
	}
	d = 647
	e = c
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bE:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hq = m.G20
	if dx == hq {
		goto bG
	}
	hr = m.G21
	if dx != hr {
		goto bH
	}
bG:
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		dz = 0
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy + 1
	dz = 0
bI:
	dC = dz
	i = ag
	bU = 0
bJ:
	B = dC
	l = 0
bK:
	if bU != 0 {
		goto bL
	}
	ht = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hu = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ht != hu {
		goto bM
	}
	if dD <= B {
		goto m
	}
	hv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(hv+B<<2)))
	dE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dE < 1073741824 {
		dG = dE
		bX = bV
		goto ak
	}
	bY = bV
al:
	dN = B + 1
	h = bY
bN:
	if l == 0 {
		goto F
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto F
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	hz = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[427])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hA = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dR == 0 {
		goto bO
	}
	hB = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, b0, dQ)
	a = m.M
	j = hB
bP:
	ah = 0
	if j != 0 {
		goto bQ
	}
	dS = h
	dT = ah
bR:
	b1 = 0
	F = b1
	G = b1
	H = b1
	x = dS
	I = dT
d:
	ec = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ec {
		goto am
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ed
	if ed != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	ee = 651
	if G == 0 {
		ai = F
		aj = H
		ak = ee
		al = f
		am = i
		an = I
		goto l
	}
	a5 = F
	a6 = G
	a7 = H
	a8 = ee
	a9 = f
	ba = i
	bb = I
	goto ab
bH:
	a3 = m.Env.PyObject_GetIter(m, ag)
	a = m.M
	if a3 == 0 {
		dA = 0
		bf = dA
		bg = 651
		bh = f
		bi = dA
		goto Q
	}
	hs = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hs)+112))
	if dB != 0 {
		dC = -1
		i = a3
		bU = dB
		goto bJ
	}
	fy = 651
	fz = f
	fA = a3
	goto R
G:
	F = 0
	G = b7
	H = j
	x = h
	I = D
	goto d
bS:
	b7 = 0
	goto G
bQ:
	w = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if w != 0 {
		goto bT
	}
	dU = 0
	F = dU
	G = dU
	H = j
	x = h
	I = ah
	goto d
bU:
	bZ = 0
	if l == bZ {
		goto bV
	}
	dS = l
	dT = bZ
	goto bR
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dJ {
		goto an
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	if l == 0 {
		au = f
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dL {
		au = f
		goto c
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dM
	if dM != 0 {
		au = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	au = f
	goto c
bL:
	dH = m.T0[bU].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dH != 0 {
		dN = B
		h = dH
		goto bN
	}
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto m
	}
	hw = m.G22
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = Fn13226(m, dI, hx)
	a = m.M
	if hy == 0 {
		goto bU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(bX))) = dG + 1
	bY = bX
	goto al
bM:
	if dD <= B {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i+16+B<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dF {
		bY = bW
		goto al
	}
	dG = dF
	bX = bW
	goto ak
bV:
	aK = 0
	aL = 651
	aM = f
	aN = i
	aO = bZ
	goto y
bO:
	hC = m.Env.PyObject_GetAttr(m, b0, dQ)
	a = m.M
	j = hC
	goto bP
bT:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dV {
		dW = b2
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dV + 1
	hD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dW = hD
bW:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = dW
	hE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hF = m.G21
	if hE != hF {
		goto bX
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		C = h
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dX + 1
	C = h
ao:
	D = m.Env.PyNumber_Add(m, w, C)
	a = m.M
	if D == 0 {
		F = C
		G = w
		H = j
		x = h
		I = ah
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto ap
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	hG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hG)+64))
	if d3 == 0 {
		goto bY
	}
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+19374)
	a = m.M
	if hI != 0 {
		goto ar
	}
	d4 = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, j, D, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d4 != 0 {
		E = d4
		goto as
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		goto ar
	}
	hK = m.G1
	hL = m.G12
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+55649)
	a = m.M
	b7 = 0
	goto G
bX:
	dY = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if dY != 0 {
		C = dY
		goto ao
	}
	F = 0
	G = w
	H = j
	x = h
	I = ah
	goto d
ar:
	goto bS
as:
	d6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d8 {
		goto au
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d9
	if d9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	hN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hN <= b4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b4 + 1
	hO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(hO+b4<<2))) = E
	a4 = 0
H:
	b6 = 0
	if a4 == b6 {
		B = dN
		l = h
		goto bK
	}
	F = E
	G = b6
	H = b6
	x = h
	I = ah
	goto d
bY:
	b3 = 0
	d5 = m.Env.PyObject_Call(m, j, D, b3)
	a = m.M
	if d5 == b3 {
		b7 = b3
		goto G
	}
	E = d5
	goto as
bZ:
	b5 = m.Env.PyList_Append(m, f, E)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ea {
		a4 = b5
		goto H
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eb
	if eb != 0 {
		a4 = b5
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	a4 = b5
	goto H
bq:
	hS = m.Env.PyObject_GetAttr(m, q, eh)
	a = m.M
	n = hS
	goto br
bs:
	ej = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ej {
		goto av
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ek
	if ek != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	el = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[396])))
	b8 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[428])))
	hU = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hT, b8, hU)
	a = m.M
	if ao == 0 {
		goto b0
	}
	em = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < em {
		r = ao
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = em + 1
	r = ao
aw:
	hY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hZ = m.G43
	if hY == hZ {
		goto b1
	}
	et = b + 68
	eu = -2147483646
	ap = r
	V = 0
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h1
	y = Fn13193(m, ap, et, eu)
	a = m.M
	if V == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto I
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	ex = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	if y == 0 {
		goto A
	}
	ez = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[429])))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[430])))
	if eA < 1 {
		goto ay
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if h2 != 32 {
		goto ay
	}
	eB = m.G1
	eC = eA + -1
	*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[430]))) = eC
	J = *(*int32)(unsafe.Add(a, uint32(eB+997524+eC<<2)+1840))
	by = 0
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = by
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = by
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(J))) = by
	h3 = m.Env.PyObject_Init(m, J, bc)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	z = J
b3:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eH {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eH + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	eI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eI {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eI + 1
b5:
	h5 = m.G2
	aq = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[431])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[432])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[433])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[434])))
	ia = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[435])))
	ar = Fn13352(m, h6, h5+8090, h7, z, h8, h9, ia)
	a = m.M
	if ar == 0 {
		as = z
		goto J
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
az:
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto aA
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	ib = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ic = m.G43
	if ib == ic {
		goto b6
	}
	W = 0
	eV = -2147483647
	eW = b + 68
	at = n
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	eX = Fn13193(m, at, eW, eV)
	a = m.M
	if W == 0 {
		goto K
	}
	eY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	e0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e0 {
		goto aB
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e1
	if e1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	e2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e2 {
		goto aC
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e3
	if e3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aC:
	if eX != 0 {
		au = eX
		goto c
	}
	d = 647
	e = c
	goto a
b0:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto b8
	}
	hV = m.G11
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, en, hW)
	a = m.M
	if hX == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	eo = Fn13206(m, b8)
	a = m.M
	if eo == 0 {
		goto A
	}
	r = eo
	goto aw
b1:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ep {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ep + 1
b9:
	eq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eq {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eq + 1
ca:
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto aD
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	if es != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	et = b + 64
	eu = 3
	ap = b9
	V = ca
	goto b2
b6:
	cb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eR + 1
cb:
	eS = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eS {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eS + 1
cc:
	eT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eT {
		goto aE
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eU
	if eU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aE:
	W = cc
	eV = 2
	eW = b + 64
	at = cb
	goto b7
J:
	eN = 648
	eO = m.G1
	Fn13203(m, eO+32907, eN, eO+2568)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eP {
		goto B
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eQ
	if eQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto B
ay:
	h4 = *(*int32)(unsafe.Add(a, uint32(bc)+152))
	eD = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, bc, 0)
	a = m.M
	if eD != 0 {
		z = eD
		goto b3
	}
	eE = m.G5
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < eF {
		as = eE
		goto J
	}
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(eG))) = eF + 1
	as = eG
	goto J
bm:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aF
	}
	ig = m.G11
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, e6, ih)
	a = m.M
	if ii != 0 {
		goto cd
	}
	d = 655
	e = c
	goto a
aF:
	e7 = Fn13206(m, cd)
	a = m.M
	if e7 != 0 {
		s = e7
		goto aa
	}
	d = 655
	e = c
	goto a
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bn:
	im = m.Env.PyObject_GetAttr(m, s, e8)
	a = m.M
	t = im
	goto bo
bp:
	fa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fa {
		goto aG
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fb
	if fb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	in = *(*int32)(unsafe.Add(a, uint32(t)+4))
	io = m.G43
	if in == io {
		goto ce
	}
	X = 0
	fg = -2147483647
	aw = t
	fh = b + 68
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	ip = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ip
	fi = Fn13193(m, aw, fh, fg)
	a = m.M
	if X == 0 {
		goto L
	}
	fj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fj {
		goto L
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fk
	if fk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	fl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	if fi != 0 {
		goto cg
	}
	d = 655
	e = c
	goto a
ce:
	ce = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fc {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fc + 1
ch:
	fd = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fd {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fd + 1
ci:
	fe = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fe {
		goto aI
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ff
	if ff != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	X = cf
	fg = 2
	aw = ce
	fh = b + 64
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fi
	ax = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[436])))
	ir = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[435])))
	is = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[396])))
	it = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[437])))
	ay = Fn13198(m, ax+879752, iq, c, ir, is, it)
	a = m.M
	if ay != 0 {
		goto a3
	}
	d = 659
	e = c
	goto a
}
