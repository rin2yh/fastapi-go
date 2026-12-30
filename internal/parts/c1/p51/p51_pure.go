//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p50"
	"unsafe"
)

func Fn1342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, iR, b, iS, b0, b1, c6, b2, iT, iU, S, a8, iV, iW, iX, a9 int32
	var c7, k, ba, c8, c9, da, iY, b3, iZ, az, db, bb, i0, i1, i2, dc int32
	var dd, de, i3, i4, i5, df, b4, dg, E, i6, i7, bc, bd, dh, di, dj int32
	var dk, dl, aj, aA, dm, dn, c, do, dp, dq, dr, ds, b5, be, b6, F int32
	var i8, b7, T, i9, dt, b8, du, b9, dv, ja, U, l, o, dw, dx, jb int32
	var ca, jc, aB, dy, dz, jd, je, jf, dA, cb, dB, G, jg, jh, bf, bg int32
	var dC, dD, dE, dF, ak, aC, dG, dH, h, dI, dJ, bh, dK, dL, dM, ji int32
	var jj, dN, dO, bi, dP, jk, dQ, bj, dR, dS, aD, jl, jm, jn, jo, cc int32
	var dT, dU, jp, jq, jr, aE, dV, aF, dW, aG, aH, dX, p, dY, dZ, cd int32
	var js, ce, H, aI, d0, d1, d2, jt, d3, d4, ju, jv, jw, jx, jy, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, I, J, aJ, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, n, bk, eo, ep, eq, er, bl, es, et, bm, eu int32
	var ev, K, cf, ew, al, ex, am, ey, w, d, ez, jz, cg, jA, aK, eA int32
	var eB, jB, jC, jD, eC, ch, V, jE, eD, jF, eE, jG, jH, e, eF, eG int32
	var jI, jJ, jK, jL, eH, jM, eI, ci, eJ, cj, ck, eK, eL, cl, eM, jN int32
	var aL, eN, cm, cn, eO, jO, eP, co, an, jP, jQ, jR, bn, cp, eQ, cq int32
	var eR, jS, eS, cr, eT, jT, eU, aM, cs, jU, bo, eV, eW, eX, jV, jW int32
	var bp, eY, eZ, e0, e1, e2, e3, bq, e4, W, jX, ct, X, jY, e5, cu int32
	var e6, cv, e7, jZ, ao, x, y, e8, e9, j0, cw, j1, aN, fa, fb, j2 int32
	var j3, j4, cx, cy, cz, L, j5, j6, br, bs, fc, fd, fe, ff, ap, aO int32
	var fg, fh, i, fi, fj, bt, fk, fl, fm, j7, j8, fn, fo, bu, fp, j9 int32
	var fq, bv, fr, fs, aP, ka, kb, kc, kd, cA, ft, fu, ke, kf, kg, cB int32
	var aQ, fv, aR, fw, cC, cD, fx, fy, fz, q, fA, fB, cE, kh, cF, N int32
	var aS, fC, fD, fE, fF, ki, fG, fH, kj, kk, kl, km, kn, fI, fJ, Y int32
	var Z, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bw, fT, fU, fV, bx, fW int32
	var fX, fY, by, fZ, f0, f1, bz, f2, f3, f4, f5, f6, f7, f8, r, s int32
	var bA, f9, ga, gb, gc, gd, ge, bB, gf, gg, O, cG, gh, aq, gi, ar int32
	var gj, z, f, gk, ko, cH, kp, aT, gl, gm, kq, kr, ks, gn, A, kt int32
	var gp, ku, gq, kv, kw, g, gr, gs, gt, kx, ky, kz, kA, gu, kB, gv int32
	var cI, gw, cJ, cK, gx, gy, cL, gz, kC, aU, gA, cM, cN, gB, kD, gC int32
	var cO, as, kE, kF, kG, bC, cP, gD, cQ, gE, kH, gF, cR, gG, kI, gH int32
	var aV, cS, kJ, bD, gI, gJ, kK, kL, bE, gK, gL, gM, gN, gO, gP, aa int32
	var bF, kM, cT, kN, aW, gQ, gR, kO, kP, kQ, gS, B, kR, gT, kS, gU int32
	var kT, kU, t, gV, gW, kV, at, gX, kW, kX, cU, P, gY, gZ, g0, g1 int32
	var kY, kZ, g2, k0, k1, k2, k3, k4, k5, cV, cW, g3, g4, g5, g6, aX int32
	var au, g7, g8, aY, g9, ha, hb, hc, hd, he, aZ, hf, hg, hh, av, cX int32
	var cY, hi, hj, hk, ab, ac, ad, ae, hl, bG, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, a0, a1, a2, a3, hw, bH, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, j, u, k6, hG, k7, hH, k8, k9, C, hI, bI, hJ, la int32
	var hK, hL, a4, lb, lc, hM, hN, hO, hP, af, hQ, ld, a5, le, lf, lg int32
	var lh, li, D, hR, hS, hT, hU, lj, lk, cZ, ll, lm, ln, a6, hV, hW int32
	var hX, hY, hZ, lo, lp, c0, v, h0, h1, h2, lq, lr, ls, lt, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, lu, ic, lv, lw, id, ie, lx, ly, ig int32
	var bJ, ih, lz, ii, lA, lB, lC, c1, bK, ij, ik, bL, il, im, lD, c2 int32
	var in, Q, R, io, bM, bN, bO, aw, c3, ax, ay, bP, ip, iq, bQ, ir int32
	var is, bR, it, iu, bS, iv, iw, bT, ix, iy, bU, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, c4, bV, bW, bX, bY, iI, iJ, ag, ah, ai, iK, iL int32
	var iM, iN, bZ, iO, iP, a7 int32
	var lE, iQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = iX, i2, jo, jr, jw, jW, kd, kg, kl, kL, k3, lb, lp
	c5 = 0
	iR = m.G0
	b = iR - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5
	iS = m.G1
	lE = *(*int64)(unsafe.Add(a, uint32(iS)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lE
	if l3 == c5 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 < 0 {
		goto d
	}
	if b0 == 0 {
		goto ax
	}
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb + 4936
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb + 99017
	i0 = m.G26
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, bb+98397, b+112)
	a = m.M
d:
	dg = m.G1
	Fn1009(m, dg+4909, 1842, dg+2354)
	a = m.M
	a7 = 0
m:
	m.G0 = b + 208
	return a7
n:
	if ah == 0 {
		goto r
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iK {
		goto r
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iL
	if iL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		goto s
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iN
	if iN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bZ == 0 {
		a7 = ag
		goto m
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iO {
		a7 = ag
		goto m
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iP
	if iP != 0 {
		a7 = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	a7 = ag
	goto m
az:
	iI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iI {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iJ
	if iJ != 0 {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ag = bW
	ah = bX
	ai = bY
	goto n
t:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bP == 0 {
		goto u
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ip {
		goto u
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iq
	if iq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bQ == 0 {
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ir {
		goto v
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = is
	if is != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bR == 0 {
		goto w
	}
	it = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < it {
		goto w
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iu
	if iu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
w:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bS == 0 {
		goto x
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iv {
		goto x
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iw
	if iw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bT == 0 {
		goto y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ix {
		goto y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iy
	if iy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
y:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bU == 0 {
		goto z
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iz {
		goto z
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA
	if iA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	if ay == 0 {
		goto A
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iB {
		goto A
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iC
	if iC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if ax == 0 {
		goto B
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iD {
		goto B
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iE
	if iE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if aw == 0 {
		goto C
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iF {
		goto C
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iG
	if iG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	iH = m.G1
	Fn1009(m, iH+4909, c3, iH+2354)
	a = m.M
	c4 = 0
	if bM == c4 {
		ag = c4
		ah = bN
		ai = bO
		goto n
	}
	bV = bM
	bW = c4
	bX = bN
	bY = bO
	goto az
bu:
	b6 = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	b7 = i8
bv:
	T = *(*int32)(unsafe.Add(a, uint32(b7)))
	if T == 0 {
		goto bw
	}
	i9 = m.G5
	if T != i9 {
		goto bx
	}
bw:
	dt = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dt != 0 {
		b7 = dt
		goto bv
	}
	b8 = 0
	U = b8
	l = b8
	o = b8
by:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	ca = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[2])))
	jc = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jb, ca, jc)
	a = m.M
	if aB == dw {
		goto bz
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dy + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aB
	G = aB
bB:
	jg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jh = m.G32
	if jg == jh {
		goto bC
	}
	ak = 0
	aC = G
	dG = b6
	dH = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	h = Fn1001(m, aC, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	if ak == 0 {
		goto D
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto D
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto aA
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	if h == 0 {
		n = bh
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ji = m.G16
	if dM == ji {
		goto bE
	}
	jj = m.G22
	if dM != jj {
		goto bF
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dN != 2 {
		aD = dN
		goto aB
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dP {
		dQ = dO
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dP + 1
	jk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dQ = jk
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dR + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	aG = bi
	aH = bj
aC:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if dX <= 1073741823 {
		goto bI
	}
	I = aG
	J = aH
	aJ = b + 196
o:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aD:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eh
	if l == eh {
		goto E
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if U == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto F
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	if o == 0 {
		j = I
		u = J
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		j = I
		u = J
		goto e
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		j = I
		u = J
		goto e
	}
	hE = I
	hF = J
bJ:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = hE
	u = hF
e:
	k6 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[3])))
	k7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if hH == 0 {
		goto bK
	}
	k8 = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, j, hG)
	a = m.M
	C = k8
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	if C != 0 {
		goto bM
	}
	Q = 0
	R = 1858
c:
	io = 0
	bM = c
	bN = j
	bO = u
	aw = Q
	c3 = R
	ax = io
	ay = io
	goto t
G:
	be = 0
	bM = be
	bN = be
	bO = k
	aw = b5
	c3 = 1848
	ax = be
	ay = be
	goto t
aE:
	i6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i7 = m.G32
	if i6 == i7 {
		goto bN
	}
	dl = b + 204
	aj = 0
	aA = E
	dm = -2147483648
bO:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aj
	c = Fn1001(m, aA, dl, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	if aj == dn {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dr {
		goto aF
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ds
	if ds != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if c != 0 {
		goto bu
	}
	b5 = dq
	goto G
bP:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto aG
	}
	i3 = m.G8
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, de, i4)
	a = m.M
	if i5 != 0 {
		goto bQ
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = df
	b5 = df
	goto G
bR:
	if S == 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		goto d
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dd
	if dd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
I:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ba
	c8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c8 + 1
bS:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c9
	da = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	b3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[4])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iY, b3, iZ)
	a = m.M
	if az == c9 {
		goto bP
	}
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = az
	E = az
	goto aE
ax:
	if l2 != 1 {
		goto bt
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c7 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	k = a9
	goto I
ay:
	b2 = 0
	iT = m.G1
	iU = Fn1155(m, l3, l1+l2<<2, b+200, b2, b+172, l2, b0, iT+4936, b2)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if iU < b2 {
		goto bR
	}
	if l2 != 0 {
		k = S
		goto I
	}
	if S != 0 {
		k = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8 + 4936
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8 + 99017
	iV = m.G26
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, a8+98397, b+144)
	a = m.M
	goto d
bs:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	goto ay
aG:
	b4 = Fn1012(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	if b4 != 0 {
		E = b4
		goto aE
	}
	b5 = 0
	goto G
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bN:
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dh {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dh + 1
bW:
	di = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < di {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = di + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	dj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	dl = b + 200
	aj = bc
	aA = bd
	dm = 1
	goto bO
bx:
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < du {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = du + 1
bY:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dv {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dv + 1
bZ:
	ja = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	l = b9
	o = ja
	goto by
a:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bk == 0 {
		goto J
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eo {
		goto J
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ep
	if ep != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
J:
	if n == 0 {
		goto K
	}
	eq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eq {
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = er
	if er != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bl == 0 {
		goto L
	}
	es = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < es {
		goto L
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = et
	if et != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bm == 0 {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(F)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	if K != 0 {
		goto b0
	}
	ew = 0
	w = ew
	d = ew
N:
	ez = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[5])))
	jA = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jz, cg, jA)
	a = m.M
	if aK == 0 {
		goto b1
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eA + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	V = aK
b3:
	jE = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[6])))
	jF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if eE == 0 {
		goto b4
	}
	jG = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, V, eD)
	a = m.M
	e = jG
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	if e == 0 {
		goto aI
	}
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eF {
		goto aJ
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eG
	if eG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if d == e {
		bo = 1
		goto O
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+84))
	if -1 < jJ {
		goto P
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if jK&64 == 0 {
		goto P
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jL)+84))
	if -1 < eH {
		goto aK
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jM&64 == 0 {
		goto aK
	}
	eI = 1
	if d == e {
		aL = eI
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ci == 0 {
		goto b6
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if 1 <= eJ {
		goto b7
	}
	eN = 0
b8:
	bo = eN
O:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aL
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eX
	if K == eX {
		goto aM
	}
	jV = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if jV == w {
		goto aM
	}
	jW = m.Env.PyException_SetTraceback(m, K, w)
	a = m.M
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = K
	if bp == 0 {
		goto Q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eY {
		goto Q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eZ
	if eZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
Q:
	if d == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if w == 0 {
		goto S
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto S
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	if bo != 0 {
		goto b9
	}
	ht = bq
	hu = 1850
ca:
	hv = 0
	a0 = ht
	a1 = hu
	a2 = hv
	a3 = hv
p:
	hw = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = U
	if bH == 0 {
		goto T
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hx {
		goto T
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hy
	if hy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hz {
		goto U
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hA
	if hA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	hB = 0
	if o == hB {
		goto V
	}
	hC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hC {
		goto V
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hD
	if hD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	bM = c
	bN = hB
	bO = k
	aw = a0
	c3 = a1
	ax = a2
	ay = a3
	goto t
bz:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto aN
	}
	jd = m.G8
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dz, je)
	a = m.M
	if jf != 0 {
		goto cb
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	n = dA
	goto a
aN:
	cb = Fn1012(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	dB = 0
	if cb == dB {
		n = dB
		goto a
	}
	G = cb
	goto bB
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bC:
	bf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC + 1
cc:
	dD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dD + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bg
	dE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dE {
		goto aO
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	if dF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aO:
	ak = bf
	aC = bg
	dG = b + 200
	dH = 2
	goto bD
aP:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	I = ea
	J = eb
	aJ = ed
	goto o
bI:
	d8 = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d8
	d9 = b + 196
	if d8 != 0 {
		I = aG
		J = aH
		aJ = d9
		goto o
	}
	ea = aG
	eb = aH
	ec = h
	ed = d9
	goto aP
bF:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p == 0 {
		n = bh
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto aQ
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aQ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cd
	js = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(js)+112))
	H = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if H == cd {
		d0 = cd
		goto ce
	}
	aI = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aI
	if aI != 0 {
		goto cf
	}
	d0 = 1
ce:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto aR
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jt = Fn1263(m)
	a = m.M
	if jt != 0 {
		n = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d0
	d3 = m.G1
	if H != 0 {
		goto cg
	}
	d4 = 26280
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3 + d4
	ju = m.G39
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, d3+49410, b+96)
	a = m.M
	n = H
	goto a
ci:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aE
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV + 1
cj:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	dW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dW {
		aG = aE
		aH = aF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW + 1
	aG = aE
	aH = aF
	goto aC
aB:
	if aD < 3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	jl = m.G1
	jm = m.G39
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, jl+98481, b+64)
	a = m.M
	n = bh
	goto a
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dS == 2 {
		goto ci
	}
	aD = dS
	goto aB
ck:
	cc = 0
	if aD < cc {
		n = cc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	dT = m.G1
	if aD == 1 {
		goto cl
	}
	dU = 26280
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dT + dU
	jp = m.G39
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, dT+49410, b+80)
	a = m.M
	n = cc
	goto a
cl:
	dU = 99017
	goto cm
cf:
	jx = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	jy = Fn1266(m, jx, 2)
	a = m.M
	if jy < 0 {
		n = H
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if d5 <= 1073741823 {
		goto cn
	}
	I = H
	J = aI
	aJ = b + 184
	goto o
cg:
	d4 = 99017
	goto ch
cn:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	d7 = b + 184
	if d6 == 0 {
		ea = H
		eb = aI
		ec = p
		ed = d7
		goto aP
	}
	I = H
	J = aI
	aJ = d7
	goto o
b0:
	al = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = al
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ex + 1
co:
	am = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am
	if am == 0 {
		w = 0
		d = al
		goto N
	}
	ey = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ey {
		w = am
		d = al
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ey + 1
	w = am
	d = al
	goto N
aS:
	ht = hs
	hu = 1851
	goto ca
aI:
	hs = 0
	goto aS
b1:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aT
	}
	jB = m.G8
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, eB, jC)
	a = m.M
	if jD != 0 {
		goto cp
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	hs = eC
	goto aS
aT:
	ch = Fn1012(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ch
	if ch == 0 {
		goto aI
	}
	V = ch
	goto b3
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
b4:
	jH = m.Env.PyObject_GetAttr(m, V, eD)
	a = m.M
	e = jH
	goto b5
P:
	jU = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	bo = jU
	goto O
aK:
	if eH&67108864 == 0 {
		goto P
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= cm {
		goto cq
	}
	cs = 0
aU:
	bo = cs
	goto O
g:
	eN = aL
	goto b8
b6:
	cl = d
cr:
	if cl == 0 {
		goto cs
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if eM != e {
		cl = eM
		goto cr
	}
	aL = eI
	goto g
b7:
	cj = ci + 16
	ck = eJ + -1
ct:
	eK = *(*int32)(unsafe.Add(a, uint32(cj)))
	eL = base.B2i32(eK == e)
	if eK == e {
		aL = eL
		goto g
	}
	if ck != 0 {
		cj = cj + 4
		ck = ck + -1
		goto ct
	}
	aL = eL
	goto g
cs:
	jN = m.G30
	aL = base.B2i32(e == jN)
	goto g
cq:
	cn = e + 16
	eO = cm
cu:
	jO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d == jO {
		goto cv
	}
	eP = eO + -1
	if eP != 0 {
		cn = cn + 4
		eO = eP
		goto cu
	}
	co = 0
cw:
	an = *(*int32)(unsafe.Add(a, uint32(e+16+co<<2)))
	jP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto h
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if jR&64 == 0 {
		goto h
	}
	bn = 1
	if d == an {
		aM = bn
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cp == 0 {
		goto cx
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if eQ < 1 {
		goto h
	}
	cq = cp + 16
	eR = eQ
cy:
	jS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if jS == an {
		aM = bn
		goto i
	}
	eS = eR + -1
	if eS == 0 {
		goto h
	}
	cq = cq + 4
	eR = eS
	goto cy
cv:
	cs = 1
	goto aU
i:
	cs = aM
	goto aU
cz:
	aM = 0
	goto i
h:
	eU = co + 1
	if eU != cm {
		co = eU
		goto cw
	}
	goto cz
cx:
	cr = d
cA:
	if cr == 0 {
		goto cB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	if eT != an {
		cr = eT
		goto cA
	}
	aM = bn
	goto i
cB:
	jT = m.G30
	if an == jT {
		aM = bn
		goto i
	}
	goto h
b9:
	e4 = m.G1
	Fn1009(m, e4+4909, 1850, e4+2354)
	a = m.M
	Fn1169(m, F, b+192, b+188, b+196)
	a = m.M
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ct = jX
cC:
	X = *(*int32)(unsafe.Add(a, uint32(ct)))
	if X == 0 {
		goto cD
	}
	jY = m.G5
	if X != jY {
		goto cE
	}
cD:
	e5 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if e5 != 0 {
		ct = e5
		goto cC
	}
	cu = 0
	ao = cu
	x = cu
	y = cu
cF:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e8
	e9 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	cw = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[7])))
	j1 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j0, cw, j1)
	a = m.M
	if aN == e8 {
		goto cG
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fa {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fa + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	L = aN
cI:
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j6 = m.G32
	if j5 == j6 {
		goto cJ
	}
	ap = 0
	aO = L
	fg = -2147483647
	fh = b6
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ap
	i = Fn1001(m, aO, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	if ap == 0 {
		goto W
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fi {
		goto W
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fj
	if fj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bt
	fk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fk {
		goto aV
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fl
	if fl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aV:
	if i == 0 {
		cB = bt
		goto X
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j7 = m.G16
	if fm == j7 {
		goto cL
	}
	j8 = m.G22
	if fm != j8 {
		goto cM
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fn != 2 {
		aP = fn
		goto aW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		fq = fo
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fp + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = j9
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fr {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fr + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	cC = bu
	cD = bv
aX:
	fx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fx {
		goto aY
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fy
	if fy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Y = cC
	Z = cD
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fK {
		goto aZ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fL
	if fL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fM
	if x == fM {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if ao == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	if y == 0 {
		goto ab
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fR {
		goto ab
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fS
	if fS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bw == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ac:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fV
	bx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bx == fV {
		goto ad
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fW {
		goto ad
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fX
	if fX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fY
	by = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if by == fY {
		goto ae
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fZ {
		goto ae
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f0
	if f0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ae:
	f1 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = U
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f2
	if bz == f2 {
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		goto af
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
af:
	if l == 0 {
		goto ag
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	if o == 0 {
		j = Y
		u = Z
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f7 {
		j = Y
		u = Z
		goto e
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f8
	if f8 == 0 {
		hE = Y
		hF = Z
		goto bJ
	}
	j = Y
	u = Z
	goto e
cE:
	e6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e6 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e6 + 1
cP:
	cv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e7 + 1
cQ:
	jZ = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	ao = X
	x = cv
	y = jZ
	goto cF
b:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bA == 0 {
		goto ah
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f9 {
		goto ah
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ga
	if ga != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ah:
	if r == 0 {
		goto ai
	}
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto ai
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if s == 0 {
		goto aj
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto aj
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bB == 0 {
		goto ak
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gf {
		goto ak
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gg
	if gg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ak:
	O = *(*int32)(unsafe.Add(a, uint32(W)+88))
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	if O != 0 {
		goto cR
	}
	gh = 0
	z = gh
	f = gh
al:
	gk = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[1])))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[5])))
	kp = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cH, kp)
	a = m.M
	if aT == 0 {
		goto cS
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		A = aT
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gl + 1
	A = aT
a0:
	kt = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[6])))
	ku = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if gq == 0 {
		goto cT
	}
	kv = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, A, gp)
	a = m.M
	g = kv
cU:
	if g != 0 {
		goto cV
	}
	gr = 0
	ab = gr
	ac = 1854
	ad = gr
	ae = A
am:
	hl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ao
	if bG == 0 {
		goto an
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hm {
		goto an
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hn
	if hn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
an:
	if x == 0 {
		goto ao
	}
	ho = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ho {
		goto ao
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hp
	if hp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	if y == 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hq {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hr
	if hr != 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	a0 = ab
	a1 = ac
	a2 = ad
	a3 = ae
	goto p
cG:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto a1
	}
	j2 = m.G8
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, fb, j3)
	a = m.M
	if j4 != 0 {
		goto cW
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
	r = cx
	s = cx
	goto b
a1:
	cy = Fn1012(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = 0
	if cy == cz {
		r = cz
		s = cz
		goto b
	}
	L = cy
	goto cI
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cJ:
	br = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fc {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fc + 1
cX:
	fd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fd {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fd + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bs
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto a2
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a2:
	ap = br
	aO = bs
	fg = 2
	fh = b + 200
	goto cK
cM:
	fz = 0
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == fz {
		r = bt
		s = fz
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fA {
		goto a3
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fB
	if fB != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	kh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(kh)+112))
	N = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if N == cE {
		fC = cE
		goto cZ
	}
	aS = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aS
	if aS != 0 {
		goto c0
	}
	fC = 1
cZ:
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto a4
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	fF = 0
	ki = Fn1263(m)
	a = m.M
	if ki != 0 {
		r = N
		s = fF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	fG = m.G1
	if N != 0 {
		goto c1
	}
	fH = 26280
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG + fH
	kj = m.G39
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_Format(m, kk, fG+49410, b+48)
	a = m.M
	r = N
	s = fF
	goto b
c3:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	fv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fv {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv + 1
c4:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fw {
		cC = aQ
		cD = aR
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fw + 1
	cC = aQ
	cD = aR
	goto aX
X:
	r = cB
	s = 0
	goto b
aW:
	if aP < 3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ka = m.G1
	kb = m.G39
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, ka+98481, b+16)
	a = m.M
	r = bt
	s = 0
	goto b
cL:
	fs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fs == 2 {
		goto c3
	}
	aP = fs
	goto aW
c5:
	cA = 0
	if aP < cA {
		cB = cA
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	ft = m.G1
	if aP == 1 {
		goto c6
	}
	fu = 26280
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft + fu
	ke = m.G39
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, ft+49410, b+32)
	a = m.M
	cB = cA
	goto X
c6:
	fu = 99017
	goto c7
c0:
	km = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	kn = Fn1266(m, km, 2)
	a = m.M
	if 0 <= kn {
		goto c8
	}
	r = N
	s = q
	goto b
c1:
	fH = 99017
	goto c2
c8:
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		Y = N
		Z = aS
		goto Y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fJ
	if fJ != 0 {
		Y = N
		Z = aS
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = N
	Z = aS
	goto Y
cR:
	aq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gi + 1
c9:
	ar = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	if ar == 0 {
		z = 0
		f = aq
		goto al
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gj {
		z = ar
		f = aq
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gj + 1
	z = ar
	f = aq
	goto al
a5:
	ab = hi
	ac = hj
	ad = hk
	ae = 0
	goto am
ap:
	hi = cX
	hj = cY
	hk = 0
	goto a5
a6:
	cX = 0
	cY = 1854
	goto ap
cS:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto da
	}
	kq = m.G8
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, gm, kr)
	a = m.M
	if ks == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	gn = Fn1012(m, cH)
	a = m.M
	if gn == 0 {
		goto a6
	}
	A = gn
	goto a0
cT:
	kw = m.Env.PyObject_GetAttr(m, A, gp)
	a = m.M
	g = kw
	goto cU
cV:
	gs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gs {
		goto a7
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gt
	if gt != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	if f == g {
		bD = 1
		goto aq
	}
	kx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+84))
	if -1 < ky {
		goto ar
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if kz&64 == 0 {
		goto ar
	}
	kA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kA)+84))
	if -1 < gu {
		goto a8
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if kB&64 == 0 {
		goto a8
	}
	gv = 1
	if f == g {
		aU = gv
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cI == 0 {
		goto db
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if 1 <= gw {
		goto dc
	}
	gA = 0
dd:
	bD = gA
aq:
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gI {
		goto a9
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gJ
	if gJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a9:
	if O == 0 {
		goto ba
	}
	kK = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if kK == z {
		goto ba
	}
	kL = m.Env.PyException_SetTraceback(m, O, z)
	a = m.M
ba:
	bE = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = O
	if bE == 0 {
		goto as
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gK {
		goto as
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gL
	if gL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
as:
	if f == 0 {
		goto at
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gM {
		goto at
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gN
	if gN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if z == 0 {
		goto au
	}
	gO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gO {
		goto au
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gP
	if gP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aa
	if bD != 0 {
		goto de
	}
	cX = aa
	cY = 1853
	goto ap
ar:
	kJ = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	bD = kJ
	goto aq
a8:
	if gu&67108864 == 0 {
		goto ar
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= cM {
		goto df
	}
	cS = 0
bb:
	bD = cS
	goto aq
j:
	gA = aU
	goto dd
db:
	cL = f
dg:
	if cL == 0 {
		goto dh
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if gz != g {
		cL = gz
		goto dg
	}
	aU = gv
	goto j
dc:
	cJ = cI + 16
	cK = gw + -1
di:
	gx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gy = base.B2i32(gx == g)
	if gx == g {
		aU = gy
		goto j
	}
	if cK != 0 {
		cJ = cJ + 4
		cK = cK + -1
		goto di
	}
	aU = gy
	goto j
dh:
	kC = m.G30
	aU = base.B2i32(g == kC)
	goto j
df:
	cN = g + 16
	gB = cM
dj:
	kD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if f == kD {
		goto dk
	}
	gC = gB + -1
	if gC != 0 {
		cN = cN + 4
		gB = gC
		goto dj
	}
	cO = 0
dl:
	as = *(*int32)(unsafe.Add(a, uint32(g+16+cO<<2)))
	kE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+84))
	if -1 < kF {
		goto k
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if kG&64 == 0 {
		goto k
	}
	bC = 1
	if f == as {
		aV = bC
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cP == 0 {
		goto dm
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if gD < 1 {
		goto k
	}
	cQ = cP + 16
	gE = gD
dn:
	kH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if kH == as {
		aV = bC
		goto l
	}
	gF = gE + -1
	if gF == 0 {
		goto k
	}
	cQ = cQ + 4
	gE = gF
	goto dn
dk:
	cS = 1
	goto bb
l:
	cS = aV
	goto bb
do:
	aV = 0
	goto l
k:
	gH = cO + 1
	if gH != cM {
		cO = gH
		goto dl
	}
	goto do
dm:
	cR = f
dp:
	if cR == 0 {
		goto dq
	}
	gG = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if gG != as {
		cR = gG
		goto dp
	}
	aV = bC
	goto l
dq:
	kI = m.G30
	if as == kI {
		aV = bC
		goto l
	}
	goto k
de:
	bF = m.G1
	Fn1009(m, bF+4909, 1853, bF+2354)
	a = m.M
	Fn1169(m, W, b+176, b+184, b+180)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	cT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5])))
	kN = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kM, cT, kN)
	a = m.M
	if aW == 0 {
		goto dr
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gQ {
		B = aW
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gQ + 1
	B = aW
bc:
	kR = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[6])))
	kS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if gU == 0 {
		goto ds
	}
	kT = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, B, gT)
	a = m.M
	t = kT
dt:
	if t != 0 {
		goto du
	}
	hi = aa
	hj = 1855
	hk = B
	goto a5
f:
	cX = av
	cY = 1855
	goto ap
dr:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto dv
	}
	kO = m.G8
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, gR, kP)
	a = m.M
	if kQ == 0 {
		av = aa
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	gS = Fn1012(m, cT)
	a = m.M
	if gS == 0 {
		av = aa
		goto f
	}
	B = gS
	goto bc
ds:
	kU = m.Env.PyObject_GetAttr(m, B, gT)
	a = m.M
	t = kU
	goto dt
du:
	gV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gV {
		goto bd
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gW
	if gW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bd:
	kV = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[8])))
	gX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gX {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gX + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = at
	cU = 0
	P = m.Env.PyObject_VectorcallMethod(m, kX, b+200, int32(-2147483646), cU)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gY {
		goto be
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gZ
	if gZ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
be:
	g0 = 1856
	if P == 0 {
		ab = t
		ac = g0
		ad = 0
		ae = cU
		goto am
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	kY = m.G15
	if g1 == kY {
		goto dx
	}
	kZ = m.G5
	if P != kZ {
		g2 = m.G1
		k0 = *(*int32)(unsafe.Add(a, uint32(g1)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = g2 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k0
		k1 = m.G26
		k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
		k3 = m.Env.PyErr_Format(m, k2, g2+26051, b)
		a = m.M
		ab = t
		ac = g0
		ad = P
		ae = cU
		goto am
	}
dx:
	k4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k5 = m.G32
	if k4 == k5 {
		goto dy
	}
	aX = t
	au = 0
	g7 = -2147483647
	g8 = b6
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = au
	aY = Fn1001(m, aX, g8, g7)
	a = m.M
	if au == 0 {
		goto av
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g9 {
		goto av
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ha
	if ha != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	hb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hb {
		goto bf
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hc
	if hc != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	hd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hd {
		goto bg
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = he
	if he != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bg:
	aZ = 0
	if aY == aZ {
		av = aZ
		goto f
	}
	hf = 0
	Fn1044(m, aY, hf, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hg {
		av = aZ
		goto f
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hh
	if hh != 0 {
		av = aZ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	av = aZ
	goto f
dy:
	cV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < g3 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = g3 + 1
dA:
	g4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < g4 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = g4 + 1
dB:
	g5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g5 {
		goto bh
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g6
	if g6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bh:
	aX = cV
	au = cW
	g7 = 2
	g8 = b + 200
	goto dz
bK:
	k9 = m.Env.PyObject_GetAttr(m, j, hG)
	a = m.M
	C = k9
	goto bL
bM:
	hI = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[10])))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[11])))
	if hJ < 1 {
		goto bi
	}
	la = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if la != 16 {
		goto bi
	}
	hK = m.G1
	hL = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[11]))) = hL
	a4 = *(*int32)(unsafe.Add(a, uint32(hK+883668+hL<<2)+uint32(_consts[12])))
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = iQ
	*(*int64)(unsafe.Add(a, uint32(a4))) = iQ
	lb = m.Env.PyObject_Init(m, a4, bI)
	a = m.M
	m.Env.PyObject_GC_Track(m, a4)
	a = m.M
	af = a4
dC:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	hQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hQ {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hQ + 1
dD:
	ld = m.G2
	a5 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[13])))
	lf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[14])))
	lg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	lh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	li = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[17])))
	D = Fn1167(m, le, ld+420, lf, af, lg, lh, li)
	a = m.M
	if D == 0 {
		a6 = af
		goto aw
	}
	hR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hR {
		goto bj
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hS
	if hS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	hT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hT {
		goto bk
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hU
	if hU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bk:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+60)))
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(lk)
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cZ
	if lj != cZ {
		ll = m.G1
		lm = m.G39
		ln = *(*int32)(unsafe.Add(a, uint32(lm)))
		m.Env.PyErr_SetString(m, ln, ll+51096)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
		Q = cZ
		R = 1857
		goto c
	}
	lo = m.G5
	lp = Fn1025(m, D, lo, b+200)
	a = m.M
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(c0)
	v = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v
	h0 = 1857
	if v == c0 {
		Q = c0
		R = h0
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h1 {
		goto bl
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h2
	if h2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	lq = m.G33
	if v == lq {
		goto bm
	}
	lr = m.G34
	if v == lr {
		goto bm
	}
	ls = m.G5
	if v != ls {
		goto dE
	}
bm:
	lt = m.G33
	h5 = base.B2i32(v == lt)
dF:
	h6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h6 {
		goto bn
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h7
	if h7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bn:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h8
	if h5 == h8 {
		goto bo
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[18])))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[19])))
	lu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(lu)+76))
	if ic == 0 {
		goto dG
	}
	lv = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, c, ib, ia)
	a = m.M
	id = lv
dH:
	ie = 0
	if ie <= id {
		goto bo
	}
	Q = ie
	R = 1859
	goto c
aw:
	hV = 1857
	hW = m.G1
	Fn1009(m, hW+30917, hV, hW+2354)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hX {
		goto bp
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hY
	if hY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bp:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hZ
	Q = hZ
	R = hV
	goto c
bi:
	lc = *(*int32)(unsafe.Add(a, uint32(bI)+152))
	hM = m.T0[lc].(func(*base.Module, int32, int32) int32)(m, bI, 0)
	a = m.M
	if hM != 0 {
		af = hM
		goto dC
	}
	hN = m.G5
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < hO {
		a6 = hN
		goto aw
	}
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(hP))) = hO + 1
	a6 = hP
	goto aw
dE:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if h4 < h3 {
		Q = h3
		R = h0
		goto c
	}
	h5 = h4
	goto dF
bo:
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ly = m.G22
	if lx != ly {
		goto dI
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ig <= bJ {
		goto bq
	}
	if bJ <= ig>>1 {
		goto bq
	}
	ih = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ih {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ih + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ + 1
	lz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lz+bJ<<2))) = j
q:
	bL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bL
	if bL != 0 {
		goto dK
	}
	Q = 0
	R = 1861
	goto c
dG:
	lw = m.Env.PyObject_SetAttr(m, c, ib, ia)
	a = m.M
	id = lw
	goto dH
br:
	Q = in
	R = 1860
	goto c
dI:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	c1 = 0
	bK = m.Env.PyObject_VectorcallMethod(m, lC, b+200, int32(-2147483646), c1)
	a = m.M
	if bK == c1 {
		in = c1
		goto br
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ij {
		goto q
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ik
	if ik != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto q
bq:
	ii = 0
	lA = m.Env.PyList_Append(m, c, j)
	a = m.M
	if ii <= lA {
		goto q
	}
	in = ii
	goto br
dK:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < il {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = il + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = c
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		c2 = bL
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = im + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c2 = lD
dM:
	*(*int32)(unsafe.Add(a, uint32(c2)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	bV = c
	bW = c2
	bX = j
	bY = u
	goto az
}
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bJ, b, bK, Q, R, af, bL, bM, r, C, bN, bO, bP, D, ag int32
	var c, bQ, ah, bR, ai, bS, E, bT, bU, bV, aj, ak, bW, f, al, am int32
	var an, bX, bY, F, ao, S, ap, aq, ar, as, at, au, av, bZ, b0, G int32
	var aw, ax, ay, az, aA, aB, b1, b2, d, aC, aD, b3, b4, b5, aE, b6 int32
	var aF, b7, b8, g, aG, b9, ca, cb, cc, aH, aI, aJ, aK, T, cd, ce int32
	var aL, U, cf, cg, e, aM, aN, ch, y, ci, cj, V, ck, cl, cm, aO int32
	var n, cn, co, cp, cq, cr, W, aP, aQ, cs, z, aR, aS, aT, X, ct int32
	var cu, l, aU, aV, aW, cv, cw, cx, cy, aX, aY, aZ, a0, cz, a1, cA int32
	var a2, cB, cC, h, cD, cE, cF, cG, a3, a4, a5, a6, H, Y, cH, cI int32
	var o, cJ, a7, cK, a8, cL, cM, p, I, a9, cN, cO, Z, aa, ba, bb int32
	var bc, bd, ab, be, A, bf, s, bg, bh, cP, bi, cQ, bj, cR, cS, i int32
	var bk, bl, cT, cU, J, bm, ac, bn, bo, bp, bq, br, t, bs, bt, bu int32
	var bv, u, v, bw, bx, by, bz, bA, K, j, k, bB, cV, ad, L, N int32
	var bC, w, x, bD, bE, O, bF, q, P, bG, bH, bI, B int32
	var cW int64
	_, _ = bP, bV
	ae = 0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	bK = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	if l3 == ae {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 57573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 99017
	bT = m.G26
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, E+98397, b)
	a = m.M
b:
	bI = m.G1
	Fn2141(m, bI+57402, 184, bI+2327)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
q:
	al = 186
	if f == 0 {
		O = al
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
N:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	F = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto k
	}
	S = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		aq = S
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap
O:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if F == 0 {
		O = al
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
P:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483647), av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if G != 0 {
		goto Q
	}
	O = 187
j:
	bF = m.G1
	Fn2141(m, bF+57402, O, bF+2327)
	a = m.M
	q = 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		B = q
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		B = q
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		B = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = q
	goto e
R:
	bW = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	f = bW
	goto q
S:
	if r == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
l:
	bQ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[22])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ai == 0 {
		goto R
	}
	bS = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	f = bS
	goto q
o:
	if l2 != 1 {
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto l
p:
	bL = m.G1
	bM = Fn2227(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bL+57573)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bM < 0 {
		goto S
	}
	if l2 != 0 {
		c = r
		goto l
	}
	if r != 0 {
		c = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 57573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 99017
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+98397, b+32)
	a = m.M
	goto b
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto p
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
V:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		O = 188
		goto j
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[26])))
	if b4 == 0 {
		goto v
	}
	b5 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[27])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aF == 0 {
		goto W
	}
	b7 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	g = b7
X:
	aG = 189
	if g == 0 {
		K = aG
		goto g
	}
	b9 = m.G33
	if g == b9 {
		goto w
	}
	ca = m.G34
	if g == ca {
		goto w
	}
	cb = m.G5
	if g != cb {
		goto Y
	}
w:
	cc = m.G33
	aI = base.B2i32(g == cc)
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if aI == 0 {
		goto v
	}
	T = 0
	cd = m.G42
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	Fn2175(m, ce, T, T)
	a = m.M
	j = T
	k = aG
a:
	bB = m.G1
	Fn2141(m, bB+57402, k, bB+2327)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = cV
	L = 0
	N = j
aa:
	if 1073741823 < ad {
		w = L
		x = N
		goto m
	}
	bC = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		w = L
		x = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	w = L
	x = N
m:
	if x == 0 {
		q = w
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		q = w
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		q = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = w
	goto f
g:
	j = 0
	k = K
	goto a
y:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	K = bA
	goto g
c:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		j = bw
		k = v
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		j = bw
		k = v
		goto a
	}
	bz = u
	bA = v
	goto y
v:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
ab:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483647), U)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e != 0 {
		goto ac
	}
	j = U
	k = 191
	goto a
W:
	b8 = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	g = b8
	goto X
Y:
	aH = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto Z
	}
	u = g
	v = 189
	goto c
ac:
	ch = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[29])))
	ci = m.G5
	if y != ci {
		goto ad
	}
	cj = m.G5
	if e != cj {
		goto h
	}
	z = 1
i:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if z != 0 {
		goto ae
	}
	t = 0
d:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs <= 1073741823 {
		goto af
	}
	w = d
	x = t
	goto m
ag:
	cs = m.Env.PyUnicode_Equal(m, e, y)
	a = m.M
	z = base.B2i32(cs != 0)
	goto i
h:
	aO = 191
	n = m.Env.PyObject_RichCompare(m, e, y, int32(2))
	a = m.M
	if n == 0 {
		u = e
		v = aO
		goto c
	}
	cn = m.G33
	if n == cn {
		goto B
	}
	co = m.G34
	if n == co {
		goto B
	}
	cp = m.G5
	if n != cp {
		goto ah
	}
B:
	cq = m.G33
	W = base.B2i32(n == cq)
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if W < 0 {
		u = e
		v = aO
		goto c
	}
	z = W
	goto i
ad:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G12
	if V == ck {
		goto h
	}
	cl = m.G11
	if V != cl {
		goto aj
	}
	if e != y {
		goto h
	}
	z = 1
	goto i
aj:
	cm = m.G15
	if V != cm {
		goto h
	}
	if e != y {
		goto ag
	}
	z = 1
	goto i
ah:
	cr = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	W = cr
	goto ai
ak:
	if 1073741823 < I {
		j = H
		k = Y
		goto a
	}
	bu = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	bv = 193
	if bu != 0 {
		j = H
		k = bv
		goto a
	}
	bz = o
	bA = bv
	goto y
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
al:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483647), X)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	aW = 192
	if l == 0 {
		j = X
		k = aW
		goto a
	}
	cv = m.G33
	if l == cv {
		goto E
	}
	cw = m.G34
	if l == cw {
		goto E
	}
	cx = m.G5
	if l != cx {
		goto am
	}
E:
	cy = m.G33
	aY = base.B2i32(l == cy)
an:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if aY == 0 {
		goto ao
	}
	t = 0
	goto d
am:
	aX = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto an
	}
	u = l
	v = 192
	goto c
ao:
	cz = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[31])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if a2 == 0 {
		goto ap
	}
	cB = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	h = cB
aq:
	if h == 0 {
		K = aW
		goto g
	}
	cD = m.G33
	if h == cD {
		goto G
	}
	cE = m.G34
	if h == cE {
		goto G
	}
	cF = m.G5
	if h != cF {
		goto ar
	}
G:
	cG = m.G33
	a4 = base.B2i32(h == cG)
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if a4 == 0 {
		goto at
	}
	t = 0
	goto d
ap:
	cC = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	h = cC
	goto aq
ar:
	a3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a3 {
		a4 = a3
		goto as
	}
	u = h
	v = 192
	goto c
at:
	H = 0
	Y = 193
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[32])))
	o = Fn2132(m, cI)
	a = m.M
	if o == H {
		j = H
		k = Y
		goto a
	}
	cJ = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[33])))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a8 == 0 {
		goto au
	}
	cL = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, o, a7)
	a = m.M
	p = cL
av:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto ak
	}
	if 1073741823 < I {
		goto I
	}
	a9 = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	cN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cO = m.G32
	if cN == cO {
		goto aw
	}
	ab = 0
	be = b + 68
	A = p
	bf = -2147483648
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	s = Fn2133(m, A, be, bf)
	a = m.M
	Fn2120(m, ab)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if s == 0 {
		K = Y
		goto g
	}
	cP = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[34])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bj == 0 {
		goto ay
	}
	cR = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	i = cR
az:
	bk = 194
	if i == 0 {
		j = s
		k = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	J = m.Env.PyObject_VectorcallMethod(m, cU, b+64, int32(-2147483645), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto n
	}
	ac = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		bo = ac
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn
aB:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if J == 0 {
		j = s
		k = bk
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		t = s
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		t = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = s
	goto d
au:
	cM = m.Env.PyObject_GetAttr(m, o, a7)
	a = m.M
	p = cM
	goto av
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bb {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	ab = aa
	be = b + 64
	A = Z
	bf = 1
	goto ax
ay:
	cS = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	i = cS
	goto az
af:
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	ad = bt
	L = d
	N = t
	goto aa
}
func Fn2453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, ka, b, es, cn, et, c9, eu, da, ev, db, ew, kb, kc, dc, ex int32
	var dd, ey, de, ez, co, kd, ke, kf, kg, kh, eA, eB, df, dg, ki, dh int32
	var di, av, aw, kj, kk, kl, km, eC, c, U, eD, kn, ko, eE, kp, eF int32
	var kq, kr, N, eG, k, eH, ks, kt, dj, cp, eI, dk, eJ, eK, eL, eM int32
	var eN, ku, eO, kv, eP, kw, kx, aj, eQ, eR, eS, r, ky, eT, kz, eU int32
	var kA, kB, s, kC, dl, eV, kD, aQ, dm, eW, dn, eX, eY, eZ, e0, aR int32
	var e1, do, dp, dq, kE, kF, dr, e2, kG, kH, kI, kJ, ds, e3, aS, kK int32
	var kL, aT, e4, cq, aU, e5, e6, e7, e8, cr, kM, e9, kN, fa, kO, kP int32
	var t, fb, kQ, kR, fc, fd, fe, cs, ak, kS, ff, ct, kT, dt, cu, cv int32
	var cw, fg, i, cx, aV, fh, du, f, l, h, g, Z, kU, kV, fi, kW int32
	var dv, fj, dw, fk, fl, dx, dy, fm, fn, kX, kY, kZ, fo, fp, k0, fq int32
	var k1, fr, k2, k3, u, k4, k5, fs, k6, ft, k7, k8, k9, fu, la, n int32
	var fv, fw, fx, lb, lc, fy, fz, cy, fA, ld, fB, dz, fC, fD, aW, le int32
	var lf, lg, lh, dA, fE, fF, fG, li, lj, lk, cz, fH, dB, fI, fJ, fK int32
	var dC, aX, aY, fL, fM, y, fN, fO, ll, dD, al, aZ, fP, lm, ln, fQ int32
	var fR, fS, fT, fU, j, o, fV, fW, lo, fX, lp, fY, lq, lr, aa, ls int32
	var fZ, lt, f0, lu, lv, am, f1, f2, f3, lw, lx, f4, dE, f5, f6, f7 int32
	var dF, ly, lz, cA, f8, f9, ga, gb, lA, lB, lC, lD, gc, gd, ge, lE int32
	var dG, gf, lF, lG, cB, gg, gh, ab, lH, gi, lI, gj, lJ, lK, O, gk int32
	var gl, lL, lM, gm, cC, gn, dH, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, lN, gB, gC, lO, lP, lQ, dI, dJ, dK, e, cD, gD, gE int32
	var lR, gF, lS, gG, lT, lU, P, cE, a0, gH, gI, lV, lW, v, gJ, dL int32
	var gK, gL, gM, gN, lX, lY, gO, dM, lZ, gP, gQ, l4, l5, l6, l7, l8 int32
	var l9, ma, mb, gR, gS, mc, V, gT, gU, gV, md, me, dN, mf, mg, gW int32
	var mh, gX, mi, mj, mk, ml, ad, gY, gZ, w, mm, dO, g0, g1, g2, g3 int32
	var a1, dP, d, dQ, ac, dR, p, dS, g4, g5, g6, g7, mn, mo, W, g8 int32
	var g9, ha, a2, mp, mq, mr, ms, hb, hc, hd, he, hf, mt, hg, mu, hh int32
	var mv, mw, X, dT, hi, hj, hk, hl, mx, my, mz, mA, ae, hm, hn, dU int32
	var z, ho, hp, hq, hr, mB, mC, mD, mE, hs, ht, hu, hv, cF, ax, hw int32
	var hx, hy, hz, hA, hB, Q, mF, hC, mG, hD, mH, mI, R, cG, hE, hF int32
	var mJ, mK, hG, dV, mL, hH, hI, mM, mN, mO, mP, mQ, mR, mS, mT, hJ int32
	var hK, mU, x, hL, hM, hN, hO, mV, mW, mX, mY, af, hP, hQ, hR, hS int32
	var dW, A, hT, hU, hV, hW, mZ, m0, m1, m2, hX, hY, hZ, h0, ay, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, dX, dY int32
	var dZ, d0, az, aA, aB, aC, aD, aE, ag, ah, ih, ii, ij, ik, m3, il int32
	var m4, im, m5, m6, S, in, m7, m8, d1, ai, io, d2, ip, iq, ir, is int32
	var m9, it, na, iu, nb, nc, q, nd, iv, ne, iw, nf, ng, B, nh, ni int32
	var ix, iy, iz, iA, iB, nj, d3, cH, iC, C, nk, nl, iD, cI, iE, nm int32
	var iF, nn, no, np, d4, cJ, iG, iH, iI, iJ, iK, iL, nq, iM, nr, iN int32
	var ns, nt, T, iO, iP, nu, nv, iQ, cK, iR, d5, iS, iT, iU, d6, d7 int32
	var iV, iW, iX, iY, iZ, a3, a4, a5, i0, nw, nx, ny, d8, a6, a7, a8 int32
	var a9, ba, bb, bc, i1, i2, cL, cM, cN, cO, cP, i3, i4, i5, i6, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, d9, i7, i8, i9, ja, jb, jc int32
	var jd, je, jf, ea, eb, ec, ed, ee, ef, eg, jg, jh, ji, jj, jk, jl int32
	var jm, jn, eh, ei, ej, ek, el, em, en, eo, ep, jo, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, jp, jq, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, eq, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, jr, js, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, jt, ju, bY int32
	var an, bZ, b0, b1, b2, b3, b4, b5, b6, b7, jv, jw, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, jx, jy, ci, cj, jz, jA, jB, jC, jD, jE int32
	var jF, D, E, F, G, H, I, J, K, L, jG, ao, Y, ap, aq, ar int32
	var as, at, au, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, c2 int32
	var jT, jU, c3, jV, jW, c4, jX, jY, ck, c5, nz, nA, nB, c6, jZ, j0 int32
	var c7, j1, j2, c8, j3, j4, j5, cl, cm int32
	var nC, nD, nE, nF, j6, j7, nG, nH, nI, j8, j9 int64
	var nJ, nK float64
	_, _, _, _, _ = kf, lh, lk, lQ, nB
	er = 0
	ka = m.G0
	b = ka - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	es = m.G1
	nC = *(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nD
	if l3 == er {
		goto ab
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn < 0 {
		goto g
	}
	if cn == 0 {
		goto ab
	}
	et = l1 + l2<<2
	switch l2 {
	case 0:
		goto bk
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co + 49172
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co + 26280
	kd = m.G26
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, co+98397, b+48)
	a = m.M
h:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c7 == 0 {
		goto w
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < j1 {
		goto w
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = j2
	if j2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c8 == 0 {
		goto x
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < j3 {
		goto x
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = j4
	if j4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
x:
	j5 = m.G1
	Fn2297(m, j5+49143, 512, j5+2516)
	a = m.M
	cl = b
	cm = 0
i:
	m.G0 = cl + 144
	return cm
g:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c6 == 0 {
		goto h
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < jZ {
		goto h
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = j0
	if j0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5 + 49172
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c5 + 26280
	nz = m.G26
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, c5+98397, b+80)
	a = m.M
	goto g
bn:
	ck = aw + 2
	goto c
bo:
	ck = aw + 3
	goto c
bp:
	ck = l2 + dg
	goto c
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eD {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eD + 1
bq:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ko = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[38])))
	kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if eF == 0 {
		goto br
	}
	kq = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	N = kq
bs:
	eG = 513
	k = 0
	if N != 0 {
		goto bt
	}
	ci = eG
	cj = 0
k:
	jz = 0
	jA = jz
	jB = U
	jC = ci
	jD = cj
	jE = jz
bu:
	jF = 0
	D = jA
	E = b
	F = jF
	G = jB
	H = jC
	I = k
	J = jD
	K = jE
	L = jF
a:
	jG = m.G1
	Fn2297(m, jG+49143, H, jG+2516)
	a = m.M
	ao = D
	Y = E
	ap = F
	aq = G
	ar = I
	as = J
	at = K
	au = L
y:
	if as == 0 {
		goto z
	}
	jH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jH {
		goto z
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jI
	if jI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if ao == 0 {
		goto A
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jJ {
		goto A
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jK
	if jK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	if at == 0 {
		goto B
	}
	jL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jL {
		goto B
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jM
	if jM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	if au == 0 {
		goto C
	}
	jN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jN {
		goto C
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jO
	if jO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	if ap == 0 {
		goto D
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jP {
		goto D
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jQ
	if jQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if aq == 0 {
		goto E
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jR {
		goto E
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jS
	if jS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	if c2 == 0 {
		goto F
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jT {
		goto F
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = jU
	if jU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
F:
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)+116))
	if c3 == 0 {
		goto G
	}
	jV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jV {
		goto G
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = jW
	if jW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+120))
	if c4 == 0 {
		cl = Y
		cm = ar
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jX {
		cl = Y
		cm = ar
		goto i
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jY
	if jY != 0 {
		cl = Y
		cm = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	cl = Y
	cm = ar
	goto i
ae:
	eA = 3
	eB = l2 & eA
	if eB == eA {
		di = l2
		goto bv
	}
	df = b + 112 + l2<<2
	dg = 0
bw:
	ki = *(*int32)(unsafe.Add(a, uint32(df)))
	if ki == 0 {
		goto bp
	}
	dh = dg + 1
	if eB^dh != 3 {
		df = df + 4
		dg = dh
		goto bw
	}
	di = l2 + dh
bv:
	if uint32(l2) < 3 {
		goto j
	}
	av = b + 112 + di<<2
	aw = di
bx:
	kj = *(*int32)(unsafe.Add(a, uint32(av)))
	if kj == 0 {
		ck = aw
		goto c
	}
	kk = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if kk != 0 {
		goto by
	}
	ck = aw + 1
	goto c
bk:
	kg = m.G1
	kh = Fn2386(m, l3, et, b+128, b+112, l2, cn, kg+49172)
	a = m.M
	if kh < 0 {
		goto g
	}
	goto ae
ab:
	if l2 != 3 {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ex = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ex {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ex + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ey {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = ey + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ez {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ez + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = de
	goto j
ac:
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	ew = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ew {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ew + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = db
	kb = m.G1
	kc = Fn2386(m, l3, et, b+128, b+112, l2, cn, kb+49172)
	a = m.M
	if kc < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto ae
ad:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ev {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = ev + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	goto ac
bl:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = eu + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c9
	goto ad
by:
	kl = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if kl == 0 {
		goto bn
	}
	km = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if km == 0 {
		goto bo
	}
	eC = aw + 4
	if eC != 3 {
		av = av + 16
		aw = eC
		goto bx
	}
	goto j
br:
	kr = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	N = kr
	goto bs
bt:
	eH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eH {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eH + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	dj = 0
	cp = m.Env.PyObject_VectorcallMethod(m, kt, b+128, int32(-2147483645), dj)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto H
	}
	dk = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		eK = dk
		goto bG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		goto H
	}
	eK = eJ
bG:
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eL
	if eL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	if cp == 0 {
		ci = eG
		cj = dj
		goto k
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eM {
		goto af
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = eN
	if eN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
af:
	ku = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[38])))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if eP == 0 {
		goto bH
	}
	kw = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, eO)
	a = m.M
	aj = kw
bI:
	if aj != 0 {
		goto bJ
	}
	ci = 514
	cj = dj
	goto k
bH:
	kx = m.Env.PyObject_GetAttr(m, c, eO)
	a = m.M
	aj = kx
	goto bI
bJ:
	eQ = m.Env.PyObject_Size(m, aj)
	a = m.M
	if eQ == -1 {
		jf = aj
		goto ag
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eR {
		goto ah
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eS
	if eS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	r = m.Env.PyLong_FromSsize_t(m, eQ)
	a = m.M
	if r != 0 {
		goto bK
	}
	ci = 514
	cj = 0
	goto k
I:
	jx = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jx {
		D = b8
		E = b9
		F = ca
		G = cb
		H = cc
		I = cd
		J = ce
		K = cg
		L = ch
		goto a
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jy
	if jy != 0 {
		D = b8
		E = b9
		F = ca
		G = cb
		H = cc
		I = cd
		J = ce
		K = cg
		L = ch
		goto a
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	D = b8
	E = b9
	F = ca
	G = cb
	H = cc
	I = cd
	J = ce
	K = cg
	L = ch
	goto a
l:
	if an == 0 {
		goto J
	}
	jv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jv {
		goto J
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jw
	if jw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if b5 == 0 {
		D = bY
		E = bZ
		F = b0
		G = b1
		H = b2
		I = b3
		J = b4
		K = b6
		L = b7
		goto a
	}
	b8 = bY
	b9 = bZ
	ca = b0
	cb = b1
	cc = b2
	cd = b3
	ce = b4
	cf = b5
	cg = b6
	ch = b7
	goto I
ai:
	jt = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jt {
		bY = cR
		an = cS
		bZ = cT
		b0 = cU
		b1 = cV
		b2 = cW
		b3 = cX
		b4 = cY
		b5 = cZ
		b6 = c0
		b7 = c1
		goto l
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ju
	if ju != 0 {
		bY = cR
		an = cS
		bZ = cT
		b0 = cU
		b1 = cV
		b2 = cW
		b3 = cX
		b4 = cY
		b5 = cZ
		b6 = c0
		b7 = c1
		goto l
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	bY = cR
	an = cS
	bZ = cT
	b0 = cU
	b1 = cV
	b2 = cW
	b3 = cX
	b4 = cY
	b5 = cZ
	b6 = c0
	b7 = c1
	goto l
m:
	if bM == 0 {
		bY = bN
		an = bO
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bT
		b4 = bU
		b5 = bV
		b6 = bW
		b7 = bX
		goto l
	}
	cQ = bM
	cR = bN
	cS = bO
	cT = bP
	cU = bQ
	cV = bR
	cW = bS
	cX = bT
	cY = bU
	cZ = bV
	c0 = bW
	c1 = bX
	goto ai
K:
	jr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jr {
		bM = bz
		bN = bA
		bO = bB
		bP = bC
		bQ = bD
		bR = bE
		bS = bF
		bT = bG
		bU = bH
		bV = bI
		bW = bK
		bX = bL
		goto m
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = js
	if js != 0 {
		bM = bz
		bN = bA
		bO = bB
		bP = bC
		bQ = bD
		bR = bE
		bS = bF
		bT = bG
		bU = bH
		bV = bI
		bW = bK
		bX = bL
		goto m
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	bM = bz
	bN = bA
	bO = bB
	bP = bC
	bQ = bD
	bR = bE
	bS = bF
	bT = bG
	bU = bH
	bV = bI
	bW = bK
	bX = bL
	goto m
n:
	eq = 0
	if bx == eq {
		bM = bn
		bN = bo
		bO = bp
		bP = bq
		bQ = br
		bR = bs
		bS = bt
		bT = bu
		bU = bv
		bV = bw
		bW = by
		bX = eq
		goto m
	}
	bz = bn
	bA = bo
	bB = bp
	bC = bq
	bD = br
	bE = bs
	bF = bt
	bG = bu
	bH = bv
	bI = bw
	bJ = bx
	bK = by
	bL = eq
	goto K
o:
	jp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jp {
		bn = aF
		bo = aG
		bp = aH
		bq = b
		br = aI
		bs = aJ
		bt = aK
		bu = k
		bv = aL
		bw = aN
		bx = aO
		by = aP
		goto n
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jq
	if jq != 0 {
		bn = aF
		bo = aG
		bp = aH
		bq = b
		br = aI
		bs = aJ
		bt = aK
		bu = k
		bv = aL
		bw = aN
		bx = aO
		by = aP
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	bn = aF
	bo = aG
	bp = aH
	bq = b
	br = aI
	bs = aJ
	bt = aK
	bu = k
	bv = aL
	bw = aN
	bx = aO
	by = aP
	goto n
L:
	jo = 0
	aF = eh
	aG = ei
	aH = jo
	aI = ej
	aJ = ek
	aK = el
	aL = em
	aM = en
	aN = jo
	aO = eo
	aP = ep
	goto o
aj:
	jn = 0
	eh = jn
	ei = jg
	ej = jh
	ek = ji
	el = jj
	em = jk
	en = jl
	eo = jn
	ep = jm
	goto L
M:
	jg = eb
	jh = 0
	ji = ec
	jj = ed
	jk = ee
	jl = ef
	jm = eg
	goto aj
ag:
	ea = 0
	eb = ea
	ec = U
	ed = 514
	ee = ea
	ef = jf
	eg = ea
	goto M
bK:
	ky = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[40])))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if eU == 0 {
		goto bL
	}
	kA = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	s = kA
bM:
	if s == 0 {
		jf = r
		goto ag
	}
	kC = m.G5
	if r == kC {
		goto ak
	}
	dl = 0
	if r == s {
		aU = dl
		goto p
	}
	eV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kD = m.G11
	if eV != kD {
		goto bN
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aQ != dm {
		goto bO
	}
	aR = int32(uint32(aQ) >> 3)
bP:
	if aR == 0 {
		aU = dl
		goto p
	}
	if aR == 1 {
		goto bQ
	}
	e1 = aR<<2 + 8
	do = r + e1
	dp = aR
	dq = s + e1
bR:
	kE = *(*int32)(unsafe.Add(a, uint32(do)))
	kF = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = kE - kF
	if uint32(dp) < 2 {
		aT = dr
		goto al
	}
	e2 = -4
	if dr == 0 {
		do = do + e2
		dp = dp + -1
		dq = dq + e2
		goto bR
	}
	aT = dr
al:
	if aT == 0 {
		aU = dl
		goto p
	}
	if aQ&2 != 0 {
		goto bS
	}
	e4 = aT
bT:
	cq = e4
N:
	aU = base.B2i32(0 < cq)
p:
	e5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	e7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e7 {
		goto an
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	if aU != 0 {
		goto bU
	}
	cr = 0
	cL = cr
	cM = cr
	cN = cr
	cO = U
	cP = cr
O:
	i3 = m.G5
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < i4 {
		i6 = i3
		goto bV
	}
	i5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i5))) = i4 + 1
	i6 = i5
bV:
	ao = cL
	Y = b
	ap = cN
	aq = cO
	ar = i6
	as = cM
	at = cP
	au = 0
	goto y
bL:
	kB = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	s = kB
	goto bM
P:
	jg = f
	jh = a0
	ji = l
	jj = cE
	jk = e
	jl = i
	jm = g
	goto aj
ao:
	eh = i7
	ei = i8
	ej = i9
	ek = ja
	el = jb
	em = jc
	en = jd
	eo = 0
	ep = je
	goto L
q:
	d9 = 0
	if bj == d9 {
		bn = bd
		bo = be
		bp = bf
		bq = b
		br = d9
		bs = bg
		bt = bh
		bu = k
		bv = bi
		bw = bk
		bx = bl
		by = bm
		goto n
	}
	aF = bd
	aG = be
	aH = bf
	aI = d9
	aJ = bg
	aK = bh
	aL = bi
	aM = bj
	aN = bk
	aO = bl
	aP = bm
	goto o
bQ:
	kK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aT = kK - kL
	goto al
ap:
	e3 = 0
	if e3 <= ds {
		aU = ds
		goto p
	}
	aS = 0
	bd = s
	be = aS
	bf = aS
	bg = U
	bh = 514
	bi = aS
	bj = r
	bk = e3
	bl = aS
	bm = aS
	goto q
ak:
	kI = m.Env.PyObject_RichCompare(m, r, s, int32(4))
	a = m.M
	kJ = Fn2398(m, kI)
	a = m.M
	ds = kJ
	goto ap
bN:
	kG = m.G12
	if eV != kG {
		goto ak
	}
	kH = Fn2454(m, r, s)
	a = m.M
	ds = kH
	goto ap
bO:
	eW = 3
	dn = aQ & eW
	eX = dm & eW
	if !(uint32(dn) <= uint32(eX)) {
		cq = -1
		goto N
	}
	if !(uint32(eX) <= uint32(dn)) {
		cq = 1
		goto N
	}
	eY = 3
	eZ = int32(uint32(aQ) >> (uint(eY) % 32))
	e0 = (eZ - int32(uint32(dm)>>(uint(eY)%32))) * (1 - dn)
	if e0 != 0 {
		cq = e0
		goto N
	}
	aR = eZ
	goto bP
bS:
	e4 = 0 - aT
	goto bT
bU:
	kM = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[41])))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if fa == 0 {
		goto bW
	}
	kO = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, c, e9)
	a = m.M
	t = kO
bX:
	if t != 0 {
		goto bY
	}
	ci = 517
	cj = 0
	goto k
bW:
	kP = m.Env.PyObject_GetAttr(m, c, e9)
	a = m.M
	t = kP
	goto bX
bY:
	fb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kQ = m.G22
	if fb == kQ {
		goto bZ
	}
	kR = m.G16
	if fb != kR {
		goto b0
	}
bZ:
	fc = *(*int32)(unsafe.Add(a, uint32(t)))
	if fc <= 1073741823 {
		goto b1
	}
	i = t
	cx = 0
	aV = 0
Q:
	fh = b + 128 | 4
	du = 0
	f = du
	l = U
	h = du
	g = du
	Z = cx
R:
	if aV != 0 {
		goto b2
	}
	kU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kV = m.G22
	fi = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kU != kV {
		goto b3
	}
	if fi <= Z {
		goto r
	}
	kW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(kW+Z<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(dv)))
	if fj < 1073741824 {
		fl = fj
		dx = dv
		goto aq
	}
	dy = dv
ar:
	e = dy
	cD = Z + 1
b4:
	if h == 0 {
		goto S
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gD {
		goto S
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gE
	if gE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	lR = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[38])))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if gG == 0 {
		goto b5
	}
	lT = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, c, gF)
	a = m.M
	P = lT
b6:
	cE = 518
	a0 = 0
	if P == a0 {
		goto P
	}
	gH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gH {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gH + 1
b7:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gI
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	v = m.Env.PyObject_VectorcallMethod(m, lW, b+128, int32(-2147483647), gI)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gJ {
		goto T
	}
	dL = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		gL = dL
		goto b8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK
b8:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gM
	if gM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	if v == 0 {
		goto P
	}
	gN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lX = m.G11
	lY = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[43])))
	if gN != lX {
		goto b9
	}
	dM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if dM&1 == 0 {
		goto ca
	}
	lZ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	V = lZ
d:
	if V != 0 {
		goto cb
	}
	h9 = v
	ia = a0
	ib = cE
	ic = e
	id = i
	ie = 0
cc:
	ig = 0
	aF = ig
	aG = f
	aH = h9
	aI = ia
	aJ = l
	aK = ib
	aL = ic
	aM = id
	aN = ig
	aO = ie
	aP = g
	goto o
as:
	if 1073741823 < dt {
		i = cu
		cx = cv
		aV = cw
		goto Q
	}
	fg = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fg
	if fg != 0 {
		i = cu
		cx = cv
		aV = cw
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = cu
	cx = cv
	aV = cw
	goto Q
b0:
	cs = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if cs != 0 {
		goto cd
	}
	ak = 0
	cQ = t
	cR = ak
	cS = ak
	cT = b
	cU = ak
	cV = U
	cW = 517
	cX = k
	cY = ak
	cZ = ak
	c0 = ak
	c1 = ak
	goto ai
b1:
	fd = fc + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = fd
	fe = 0
	dt = fd
	cu = t
	cv = fe
	cw = fe
	goto as
cd:
	kS = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(kS)+112))
	if ff == 0 {
		ct = 0
		i7 = t
		i8 = ct
		i9 = ct
		ja = U
		jb = 517
		jc = ct
		jd = cs
		je = ct
		goto ao
	}
	kT = *(*int32)(unsafe.Add(a, uint32(t)))
	dt = kT
	cu = cs
	cv = -1
	cw = ff
	goto as
at:
	i1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i1 {
		f = a3
		l = a4
		h = e
		g = a5
		Z = cD
		goto R
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = i2
	if i2 != 0 {
		f = a3
		l = a4
		h = e
		g = a5
		Z = cD
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = a3
	l = a4
	h = e
	g = a5
	Z = cD
	goto R
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
e:
	bd = a6
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = e
	bj = i
	bk = w
	bl = bb
	bm = bc
	goto q
au:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto at
	}
	nw = m.G37
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = Fn2319(m, i0, nx)
	a = m.M
	if ny != 0 {
		goto ce
	}
	d8 = 0
	a6 = d8
	a7 = a3
	a8 = d8
	a9 = a4
	ba = 518
	bb = d8
	bc = a5
	goto e
av:
	iZ = 0
	a6 = iZ
	a7 = d
	a8 = iZ
	a9 = ac
	ba = iY
	bb = a2
	bc = p
	goto e
aw:
	ih = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ih {
		goto ax
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ii
	if ii != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	ij = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ij {
		goto ay
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ik
	if ik != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	m3 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[38])))
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	im = *(*int32)(unsafe.Add(a, uint32(m4)+72))
	if im == 0 {
		goto cf
	}
	m5 = m.T0[im].(func(*base.Module, int32, int32) int32)(m, c, il)
	a = m.M
	S = m5
cg:
	if S != 0 {
		goto ch
	}
	is = 0
ci:
	D = d
	E = b
	F = 0
	G = ag
	H = 540
	I = k
	J = e
	K = ah
	L = is
	goto a
b:
	bd = az
	be = d
	bf = aA
	bg = aB
	bh = aC
	bi = e
	bj = i
	bk = w
	bl = aD
	bm = aE
	goto q
U:
	az = dX
	aA = dY
	aB = dZ
	aC = d0
	aD = 0
	aE = p
	goto b
r:
	fo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fo {
		goto az
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fp
	if fp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	k0 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[38])))
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if fr == 0 {
		goto cj
	}
	k2 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, c, fq)
	a = m.M
	u = k2
ck:
	if u != 0 {
		goto cl
	}
	jA = f
	jB = l
	jC = 530
	jD = h
	jE = g
	goto bu
b2:
	fm = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if fm != 0 {
		e = fm
		cD = Z
		goto b4
	}
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto r
	}
	kX = m.G37
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = Fn2319(m, fn, kY)
	a = m.M
	if kZ != 0 {
		goto cm
	}
	eb = f
	ec = l
	ed = 517
	ee = h
	ef = i
	eg = g
	goto M
aq:
	*(*int32)(unsafe.Add(a, uint32(dx))) = fl + 1
	dy = dx
	goto ar
b3:
	if fi <= Z {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i+16+Z<<2)))
	fk = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < fk {
		dy = dw
		goto ar
	}
	fl = fk
	dx = dw
	goto aq
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
cj:
	k3 = m.Env.PyObject_GetAttr(m, c, fq)
	a = m.M
	u = k3
	goto ck
cl:
	k4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k5 = m.G22
	if k4 != k5 {
		goto cn
	}
	fs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if fs <= k6>>1 {
		goto co
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ft
	k7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7+ft<<2)))
	fu = k8
cp:
	n = fu
cq:
	if n != 0 {
		goto cr
	}
	eb = f
	ec = l
	ed = 530
	ee = h
	ef = u
	eg = g
	goto M
cn:
	la = Fn2440(m, u)
	a = m.M
	n = la
	goto cq
co:
	k9 = Fn2439(m, u)
	a = m.M
	fu = k9
	goto cp
cr:
	fv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fv {
		goto aA
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fw
	if fw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	fx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lb = m.G16
	if fx == lb {
		goto cs
	}
	lc = m.G22
	if fx != lc {
		goto ct
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fy != 2 {
		aW = fy
		goto aB
	}
	fz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fA {
		fB = fz
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fA + 1
	ld = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fB = ld
cu:
	dz = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if fC <= 1073741823 {
		fJ = fC
		fK = cy
		dC = dz
		goto aC
	}
	aX = cy
	aY = dz
aD:
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		j = aX
		o = aY
		goto s
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM == 0 {
		fS = aX
		fT = n
		fU = aY
		goto aE
	}
	j = aX
	o = aY
s:
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aF:
	lo = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[38])))
	lp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if fY == 0 {
		goto cv
	}
	lq = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, c, fX)
	a = m.M
	aa = lq
cw:
	if aa != 0 {
		goto cx
	}
	D = f
	E = b
	F = 0
	G = j
	H = 531
	I = k
	J = h
	K = g
	L = o
	goto a
V:
	b8 = f
	b9 = b
	ca = 0
	cb = l
	cc = dJ
	cd = k
	ce = h
	cf = n
	cg = g
	ch = dK
	goto I
aG:
	gz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gz {
		goto aH
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gA
	if gA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	lN = Fn2390(m)
	a = m.M
	if lN != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gy
	gB = m.G1
	if al != 0 {
		goto cz
	}
	gC = 26280
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gB + gC
	lO = m.G39
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_Format(m, lP, gB+49410, b+32)
	a = m.M
cy:
	dI = 0
	bd = dI
	be = f
	bf = dI
	bg = l
	bh = 530
	bi = h
	bj = al
	bk = 0
	bl = dI
	bm = g
	goto q
aE:
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	j = fS
	o = fU
	goto s
cB:
	fN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fN {
		goto aI
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fO
	if fO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	ll = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ll)+112))
	al = m.T0[dD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if al != 0 {
		goto cC
	}
	gy = 0
	goto aG
aJ:
	dJ = 530
	dK = 0
	goto V
ct:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto cB
	}
	goto aJ
aC:
	*(*int32)(unsafe.Add(a, uint32(dC))) = fJ + 1
	aX = fK
	aY = dC
	goto aD
cD:
	cz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fH {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fH + 1
cE:
	dB = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741824 <= fI {
		aX = cz
		aY = dB
		goto aD
	}
	fJ = fI
	fK = cz
	dC = dB
	goto aC
aB:
	if aW < 3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	le = m.G1
	lf = m.G39
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, le+98481, b)
	a = m.M
	goto aJ
cs:
	fD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fD == 2 {
		goto cD
	}
	aW = fD
	goto aB
cF:
	dA = 0
	fE = 530
	if aW < dA {
		dJ = fE
		dK = dA
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	fF = m.G1
	if aW == 1 {
		goto cG
	}
	fG = 26280
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fF + fG
	li = m.G39
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, fF+49410, b+16)
	a = m.M
	dJ = fE
	dK = dA
	goto V
cG:
	fG = 99017
	goto cH
cC:
	aZ = m.T0[dD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aZ == 0 {
		gy = 1
		goto aG
	}
	fP = 0
	lm = m.T0[dD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ln = Fn2391(m, lm, 2)
	a = m.M
	if !(fP <= ln) {
		h9 = y
		ia = fP
		ib = 530
		ic = h
		id = al
		ie = aZ
		goto cc
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fQ {
		j = al
		o = aZ
		goto s
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fR
	if fR != 0 {
		j = al
		o = aZ
		goto s
	}
	fS = al
	fT = y
	fU = aZ
	goto aE
cv:
	lr = m.Env.PyObject_GetAttr(m, c, fX)
	a = m.M
	aa = lr
	goto cw
cx:
	ls = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[44])))
	lt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if f0 == 0 {
		goto cI
	}
	lu = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, aa, fZ)
	a = m.M
	am = lu
cJ:
	if am != 0 {
		goto cK
	}
	b8 = f
	b9 = b
	ca = 0
	cb = j
	cc = 531
	cd = k
	ce = h
	cf = aa
	cg = g
	ch = o
	goto I
cI:
	lv = m.Env.PyObject_GetAttr(m, aa, fZ)
	a = m.M
	am = lv
	goto cJ
cK:
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f1 {
		goto aK
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f2
	if f2 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	f3 = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[45])))
	f4 = Fn2392(m, am, lx)
	a = m.M
	if !(f3 <= f4) {
		dE = 0
		bz = dE
		bA = f
		bB = dE
		bC = b
		bD = dE
		bE = j
		bF = 531
		bG = k
		bH = h
		bI = f3
		bJ = am
		bK = g
		bL = o
		goto K
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f5 {
		goto aL
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f6
	if f6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	if f4 != 0 {
		goto cL
	}
	ab = j
t:
	lH = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[38])))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if gj == 0 {
		goto cM
	}
	lJ = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, c, gi)
	a = m.M
	O = lJ
cN:
	gk = 538
	if O != 0 {
		goto cO
	}
	D = f
	E = b
	F = 0
	G = ab
	H = gk
	I = k
	J = h
	K = g
	L = o
	goto a
cL:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f7 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f7 + 1
cP:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dF
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	cA = m.Env.PyObject_VectorcallMethod(m, lz, b+128, int32(-2147483647), dF)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f8 {
		goto aM
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f9
	if f9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	if cA == 0 {
		D = f
		E = b
		F = dF
		G = j
		H = 533
		I = k
		J = h
		K = g
		L = o
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ga {
		goto aN
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gb
	if gb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aN:
	lA = m.G33
	if j == lA {
		goto aO
	}
	lB = m.G34
	if j == lB {
		goto aO
	}
	lC = m.G5
	if j != lC {
		goto cQ
	}
aO:
	lD = m.G33
	ge = base.B2i32(j == lD)
cR:
	if ge == 0 {
		goto cS
	}
	ab = j
	goto t
cQ:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gc <= gd {
		ge = gd
		goto cR
	}
	D = f
	E = b
	F = gc
	G = j
	H = 534
	I = k
	J = h
	K = g
	L = o
	goto a
cS:
	lE = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[47])))
	gf = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < gf {
		cB = dG
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = gf + 1
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[47])))
	cB = lG
cT:
	gg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gg {
		ab = cB
		goto t
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gh
	if gh != 0 {
		ab = cB
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ab = cB
	goto t
cM:
	lK = m.Env.PyObject_GetAttr(m, c, gi)
	a = m.M
	O = lK
	goto cN
cO:
	gl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gl {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gl + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	gm = 0
	cC = m.Env.PyObject_VectorcallMethod(m, lM, b+128, int32(-2147483645), gm)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gn {
		goto W
	}
	dH = gn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		gq = dH
		goto cV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gp {
		goto W
	}
	gq = gp
cV:
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gr
	if gr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	if cC == 0 {
		D = f
		E = b
		F = gm
		G = ab
		H = gk
		I = k
		J = h
		K = g
		L = o
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gs {
		goto aP
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gt
	if gt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aP:
	gu = 0
	gv = m.G5
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < gw {
		ao = f
		Y = b
		ap = gu
		aq = ab
		ar = gv
		as = h
		at = g
		au = o
		goto y
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = gw + 1
	ao = f
	Y = b
	ap = gu
	aq = ab
	ar = gx
	as = h
	at = g
	au = o
	goto y
cz:
	gC = 99017
	goto cA
b5:
	lU = m.Env.PyObject_GetAttr(m, c, gF)
	a = m.M
	P = lU
	goto b6
cW:
	gR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if gP != 0 {
		goto cX
	}
	gS = gR
cY:
	mc = m.Env.PyLong_FromLong(m, gS+-1)
	a = m.M
	V = mc
	goto d
b9:
	l9 = m.G12
	if gN != l9 {
		goto cZ
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(v)+8))
	ma = m.Env.PyFloat_FromDouble(m, base.F64_add(nJ, float64(-1)))
	a = m.M
	V = ma
	goto d
ca:
	gP = dM & 2
	gQ = int32(uint32(dM) >> 3)
	if gQ == 1 {
		goto cW
	}
	if gQ != 2 {
		goto c0
	}
	nE = int64(*(*uint32)(unsafe.Add(a, uint32(v)+16)))
	nF = int64(*(*uint32)(unsafe.Add(a, uint32(v)+12)))
	j6 = nE<<30 | nF
	if gP != 0 {
		goto c1
	}
	j7 = j6
c2:
	l4 = m.Env.PyLong_FromLongLong(m, j7+-1)
	a = m.M
	V = l4
	goto d
c0:
	l5 = m.G11
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	l8 = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, v, gO)
	a = m.M
	V = l8
	goto d
c1:
	j7 = 0 - j6
	goto c2
cZ:
	mb = m.Env.PyNumber_Subtract(m, v, gO)
	a = m.M
	V = mb
	goto d
cX:
	gS = 0 - gR
	goto cY
cb:
	gT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gT {
		goto aQ
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gU
	if gU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	gV = m.G1
	nG = *(*int64)(unsafe.Add(a, uint32(gV)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nG
	md = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[48])))
	me = m.G20
	dN = *(*int32)(unsafe.Add(a, uint32(me)+4))
	if md != dN {
		goto c3
	}
	gW = 24
c4:
	mh = m.G20
	gX = *(*int32)(unsafe.Add(a, uint32(mh+gW)))
	if gX == 0 {
		goto aR
	}
	mi = m.G20
	mj = m.T0[gX].(func(*base.Module, int32, int32, int32, int32) int32)(m, mi, fh, -2147483645, 0)
	a = m.M
	ad = mj
c5:
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto aS
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aS:
	if ad == 0 {
		goto P
	}
	w = m.Env.PyObject_GetIter(m, ad)
	a = m.M
	if w != 0 {
		goto c6
	}
	i7 = ad
	i8 = f
	i9 = a0
	ja = l
	jb = cE
	jc = e
	jd = i
	je = g
	goto ao
aR:
	mk = m.G20
	ml = m.Env.PyObject_VectorcallDict(m, mk, fh, int32(-2147483645), int32(0))
	a = m.M
	ad = ml
	goto c5
c3:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+85)))
	if mf&8 == 0 {
		goto aR
	}
	mg = *(*int32)(unsafe.Add(a, uint32(dN)+28))
	gW = mg
	goto c4
c6:
	mm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(mm)+112))
	if dO == 0 {
		g0 = 0
		aF = ad
		aG = f
		aH = g0
		aI = a0
		aJ = l
		aK = cE
		aL = e
		aM = i
		aN = w
		aO = g0
		aP = g
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g1 {
		goto aT
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g2
	if g2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	g3 = m.T0[dO].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if g3 == 0 {
		a3 = f
		a4 = l
		a5 = g
		goto au
	}
	dP = f
	dQ = g3
	dR = l
	dS = g
	a1 = dP
	d = dQ
	ac = dR
	p = dS
c7:
	if a1 == 0 {
		goto X
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < g4 {
		goto X
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g5
	if g5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
X:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g6 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g6 + 1
c8:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g7
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	W = m.Env.PyObject_VectorcallMethod(m, mo, b+128, int32(-2147483647), g7)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g8 {
		goto aU
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g9
	if g9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aU:
	ha = 519
	a2 = 0
	if W == a2 {
		iY = ha
		goto av
	}
	mp = m.G33
	if W == mp {
		goto aV
	}
	mq = m.G34
	if W == mq {
		goto aV
	}
	mr = m.G5
	if W != mr {
		goto c9
	}
aV:
	ms = m.G33
	hd = base.B2i32(W == ms)
da:
	he = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < he {
		goto aW
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hf
	if hf != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aW:
	if hd != 0 {
		goto db
	}
	Q = ac
aX:
	mF = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[38])))
	mG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if hD == 0 {
		goto dc
	}
	mH = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, c, hC)
	a = m.M
	R = mH
dd:
	cG = 523
	if R != 0 {
		goto de
	}
	hE = 0
	az = hE
	aA = hE
	aB = Q
	aC = cG
	aD = a2
	aE = p
	goto b
df:
	ag = Q
	ah = A
	goto aw
c9:
	hb = 0
	hc = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if hb <= hc {
		hd = hc
		goto da
	}
	a6 = W
	a7 = d
	a8 = hb
	a9 = ac
	ba = ha
	bb = 0
	bc = p
	goto e
db:
	mt = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[38])))
	mu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if hh == 0 {
		goto dg
	}
	mv = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, hg)
	a = m.M
	X = mv
dh:
	dT = 520
	if X == 0 {
		iY = dT
		goto av
	}
	hi = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+52))
	hk = *(*int32)(unsafe.Add(a, uint32(hi)+56))
	if hk == 0 {
		goto aY
	}
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	if hl == 0 {
		goto aY
	}
	mx = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, X, d)
	a = m.M
	ae = mx
aZ:
	if ae != 0 {
		goto di
	}
	a6 = X
	a7 = d
	a8 = 0
	a9 = ac
	ba = dT
	bb = a2
	bc = p
	goto e
dg:
	mw = m.Env.PyObject_GetAttr(m, c, hg)
	a = m.M
	X = mw
	goto dh
aY:
	if hj == 0 {
		goto dj
	}
	my = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	if my != 0 {
		mz = Fn2394(m, X, d)
		a = m.M
		ae = mz
		goto aZ
	}
dj:
	mA = Fn2395(m, X, d)
	a = m.M
	ae = mA
	goto aZ
di:
	hm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hm {
		goto a0
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hn
	if hn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	dU = 0
	z = Fn2393(m, ae, dU, dU)
	a = m.M
	if z == 0 {
		a6 = 0
		a7 = d
		a8 = dU
		a9 = ac
		ba = dT
		bb = ae
		bc = p
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ho {
		goto a1
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hp
	if hp != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a1:
	hq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hq {
		goto a2
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hr
	if hr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a2:
	mB = m.G33
	if z == mB {
		goto a3
	}
	mC = m.G34
	if z == mC {
		goto a3
	}
	mD = m.G5
	if z != mD {
		goto dk
	}
a3:
	mE = m.G33
	hu = base.B2i32(z == mE)
dl:
	if hu == 0 {
		Q = z
		goto aX
	}
	hv = 521
	cF = 0
	ax = Fn2393(m, z, cF, cF)
	a = m.M
	if ax == cF {
		hA = cF
		hB = hv
		goto a4
	}
	hw = 0
	hx = Fn2423(m, ax, e)
	a = m.M
	if hx < hw {
		dX = ax
		dY = hw
		dZ = z
		d0 = hv
		goto U
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hy {
		goto a5
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hz
	if hz != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a5:
	if hx == 0 {
		Q = z
		goto aX
	}
	ag = z
	ah = p
	goto aw
a4:
	dX = 0
	dY = hA
	dZ = z
	d0 = hB
	goto U
dk:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if hs <= ht {
		hu = ht
		goto dl
	}
	hA = hs
	hB = 521
	goto a4
dc:
	mI = m.Env.PyObject_GetAttr(m, c, hC)
	a = m.M
	R = mI
	goto dd
de:
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mJ = m.G11
	mK = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[43])))
	if hF != mJ {
		goto dm
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dV&1 == 0 {
		goto dn
	}
	mL = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = mL
f:
	if x != 0 {
		goto do
	}
	az = R
	aA = 0
	aB = Q
	aC = cG
	aD = a2
	aE = p
	goto b
dp:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if hH != 0 {
		goto dq
	}
	hK = hJ
dr:
	mU = m.Env.PyLong_FromLong(m, hK+-1)
	a = m.M
	x = mU
	goto f
dm:
	mR = m.G12
	if hF != mR {
		goto ds
	}
	nK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	mS = m.Env.PyFloat_FromDouble(m, base.F64_add(nK, float64(-1)))
	a = m.M
	x = mS
	goto f
dn:
	hH = dV & 2
	hI = int32(uint32(dV) >> 3)
	if hI == 1 {
		goto dp
	}
	if hI != 2 {
		goto dt
	}
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	nI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	j8 = nH<<30 | nI
	if hH != 0 {
		goto du
	}
	j9 = j8
dv:
	mM = m.Env.PyLong_FromLongLong(m, j9+-1)
	a = m.M
	x = mM
	goto f
dt:
	mN = m.G11
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+48))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+4))
	mQ = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, d, hG)
	a = m.M
	x = mQ
	goto f
du:
	j9 = 0 - j8
	goto dv
ds:
	mT = m.Env.PyNumber_Subtract(m, d, hG)
	a = m.M
	x = mT
	goto f
dq:
	hK = 0 - hJ
	goto dr
do:
	hL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+52))
	hN = *(*int32)(unsafe.Add(a, uint32(hL)+56))
	if hN == 0 {
		goto a6
	}
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	if hO == 0 {
		goto a6
	}
	mV = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, R, x)
	a = m.M
	af = mV
a7:
	if af != 0 {
		goto dw
	}
	az = R
	aA = 0
	aB = Q
	aC = cG
	aD = x
	aE = p
	goto b
a6:
	if hM == 0 {
		goto dx
	}
	mW = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	if mW != 0 {
		mX = Fn2394(m, R, x)
		a = m.M
		af = mX
		goto a7
	}
dx:
	mY = Fn2395(m, R, x)
	a = m.M
	af = mY
	goto a7
dw:
	hP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hP {
		goto a8
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hQ
	if hQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a8:
	hR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hR {
		goto a9
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hS
	if hS != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a9:
	dW = 0
	A = Fn2393(m, af, 1, dW)
	a = m.M
	if A == dW {
		dX = dW
		dY = af
		dZ = Q
		d0 = cG
		goto U
	}
	hT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hT {
		goto ba
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hU
	if hU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ba:
	if p == 0 {
		goto Y
	}
	hV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hV {
		goto Y
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hW
	if hW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	mZ = m.G33
	if A == mZ {
		goto bb
	}
	m0 = m.G34
	if A == m0 {
		goto bb
	}
	m1 = m.G5
	if A != m1 {
		goto dy
	}
bb:
	m2 = m.G33
	hZ = base.B2i32(A == m2)
dz:
	if hZ == 0 {
		goto bc
	}
	h0 = 524
	ay = Fn2393(m, A, -1, 1)
	a = m.M
	if ay != 0 {
		goto dA
	}
	h1 = 0
	h2 = h0
dB:
	h3 = 0
	az = h3
	aA = h1
	aB = Q
	aC = h2
	aD = h3
	aE = A
	goto b
bc:
	h8 = m.T0[dO].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if h8 == 0 {
		a3 = d
		a4 = Q
		a5 = A
		goto au
	}
	dP = d
	dQ = h8
	dR = Q
	dS = A
	a1 = dP
	d = dQ
	ac = dR
	p = dS
	goto c7
dA:
	h4 = 0
	h5 = Fn2423(m, ay, e)
	a = m.M
	if h4 <= h5 {
		goto dC
	}
	az = 0
	aA = h4
	aB = Q
	aC = h0
	aD = ay
	aE = A
	goto b
dy:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if hX <= hY {
		hZ = hY
		goto dz
	}
	h1 = hX
	h2 = 524
	goto dB
dC:
	h6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h6 {
		goto bd
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h7
	if h7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bd:
	if h5 != 0 {
		goto df
	}
	goto bc
cf:
	m6 = m.Env.PyObject_GetAttr(m, c, il)
	a = m.M
	S = m6
	goto cg
dD:
	m9 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[50])))
	na = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if iu == 0 {
		goto dE
	}
	nb = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, c, it)
	a = m.M
	q = nb
dF:
	if q != 0 {
		goto dG
	}
	d6 = 541
	d7 = d1
be:
	D = d
	E = b
	F = ai
	G = ag
	H = d6
	I = k
	J = e
	K = ah
	L = d7
	goto a
ch:
	in = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < in {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = in + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	d1 = 0
	ai = m.Env.PyObject_VectorcallMethod(m, m8, b+128, int32(-2147483646), d1)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < io {
		goto Z
	}
	d2 = io + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d2
	if d2 != 0 {
		iq = d2
		goto dI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ip {
		goto Z
	}
	iq = ip
dI:
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ir
	if ir != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if ai != 0 {
		goto dD
	}
	is = d1
	goto ci
dE:
	nc = m.Env.PyObject_GetAttr(m, c, it)
	a = m.M
	q = nc
	goto dF
bf:
	eh = iX
	ei = d
	ej = ai
	ek = ag
	el = 541
	em = e
	en = C
	eo = q
	ep = ah
	goto L
dJ:
	iV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iV {
		cL = d
		cM = e
		cN = ai
		cO = ag
		cP = ah
		goto O
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iW
	if iW != 0 {
		cL = d
		cM = e
		cN = ai
		cO = ag
		cP = ah
		goto O
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	cL = d
	cM = e
	cN = ai
	cO = ag
	cP = ah
	goto O
dG:
	nd = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[38])))
	ne = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if iw == 0 {
		goto dK
	}
	nf = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, c, iv)
	a = m.M
	B = nf
dL:
	if B != 0 {
		goto dM
	}
	iA = 0
dN:
	iB = 0
	bz = iB
	bA = d
	bB = 0
	bC = b
	bD = ai
	bE = ag
	bF = 541
	bG = k
	bH = e
	bI = iA
	bJ = q
	bK = ah
	bL = iB
	goto K
dK:
	ng = m.Env.PyObject_GetAttr(m, c, iv)
	a = m.M
	B = ng
	goto dL
u:
	nk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nl = m.G22
	if nk != nl {
		goto dO
	}
	iD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if iD <= cI {
		goto bg
	}
	if cI <= iD>>1 {
		goto bg
	}
	iE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iE {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = iE + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cI + 1
	nm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(nm+cI<<2))) = C
v:
	iI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iI {
		goto bh
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iJ
	if iJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bh:
	iK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iK {
		goto bi
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iL
	if iL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bi:
	nq = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[38])))
	nr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if iN == 0 {
		goto dQ
	}
	ns = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, c, iM)
	a = m.M
	T = ns
dR:
	iO = 542
	if T != 0 {
		goto dS
	}
	d6 = iO
	d7 = 0
	goto be
bj:
	if 1073741823 < d3 {
		C = cH
		goto u
	}
	iC = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iC
	if iC != 0 {
		C = cH
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	C = cH
	goto u
dT:
	nj = *(*int32)(unsafe.Add(a, uint32(B)))
	d3 = nj
	cH = iz
	goto bj
dM:
	nh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ni = m.G15
	if nh != ni {
		goto dU
	}
	ix = *(*int32)(unsafe.Add(a, uint32(B)))
	if ix <= 1073741823 {
		goto dV
	}
	C = B
	goto u
dU:
	iz = m.Env.PyObject_Str(m, B)
	a = m.M
	if iz != 0 {
		goto dT
	}
	iA = B
	goto dN
dV:
	iy = ix + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = iy
	d3 = iy
	cH = B
	goto bj
dO:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	d4 = 0
	cJ = m.Env.PyObject_VectorcallMethod(m, np, b+128, int32(-2147483646), d4)
	a = m.M
	if cJ == d4 {
		iX = d4
		goto bf
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iG {
		goto v
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iH
	if iH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	goto v
bg:
	iF = 0
	nn = m.Env.PyList_Append(m, q, C)
	a = m.M
	if iF <= nn {
		goto v
	}
	iX = iF
	goto bf
dQ:
	nt = m.Env.PyObject_GetAttr(m, c, iM)
	a = m.M
	T = nt
	goto dR
dS:
	iP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iP {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = iP + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	iQ = 0
	cK = m.Env.PyObject_VectorcallMethod(m, nv, b+128, int32(-2147483646), iQ)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iR {
		goto aa
	}
	d5 = iR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d5
	if d5 != 0 {
		iT = d5
		goto dX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iS {
		goto aa
	}
	iT = iS
dX:
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iU
	if iU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	if cK != 0 {
		goto dJ
	}
	d6 = iO
	d7 = iQ
	goto be
}
func Fn2630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, kb, b, eA, cA, eB, do, eC, dp, eD, dq, eE, dr, kc, kd, ds int32
	var eF, dt, eG, du, eH, cB, ke, kf, kg, dv, kh, ki, eI, eJ, dw, dx int32
	var kj, dy, dz, aQ, aR, kk, kl, km, kn, eK, d, eL, ak, D, ko, kp int32
	var eM, kq, kr, eN, e, eO, eP, eQ, ks, kt, ku, dA, b8, dB, f, eR int32
	var kv, eS, kw, eT, kx, ky, E, eU, kz, kA, eV, eW, eX, eY, eZ, cC int32
	var kB, e0, kC, dC, cD, cE, cF, e1, cG, g, b9, af, al, kD, kE, e2 int32
	var kF, dD, e3, dE, e4, e5, dF, dG, e6, e7, kG, kH, kI, e8, e9, kJ int32
	var fa, kK, fb, kL, kM, F, kN, kO, kP, fc, fd, fe, kQ, dH, cH, ff int32
	var cI, fg, fh, I, p, cJ, fi, fj, fk, kR, dI, kS, ca, fl, fm, kT int32
	var kU, kV, fn, i, kW, fo, kX, fp, kY, kZ, A, am, cb, q, ax, k0 int32
	var fq, k1, fr, k2, k3, G, dJ, aS, fs, k4, k5, ft, fu, fv, cK, cc int32
	var k6, fw, cL, k7, dK, cM, cN, cO, fx, cP, cd, x, J, ay, k8, k9 int32
	var fy, la, dL, fz, dM, fA, dN, fB, dO, fC, fD, lb, lc, ld, fE, fF int32
	var fG, fH, le, lf, fI, az, fJ, dP, dQ, fK, fL, fM, fN, fO, fP, aT int32
	var ce, fQ, an, fR, fS, fT, fU, fV, fW, fX, fY, aU, fZ, cQ, f0, lg int32
	var lh, f1, f2, h, f3, f4, f5, f6, li, dR, lj, cf, f7, f8, lk, ll int32
	var lm, f9, y, ln, ga, lo, gb, lp, lq, j, cR, dS, cS, lr, ls, lt int32
	var lu, gc, gd, dT, ge, aA, gf, lv, dU, gg, lw, lx, H, ly, gh, lz int32
	var gi, lA, lB, k, dV, lC, lD, lE, lF, gj, gk, gl, gm, aB, gn, lG int32
	var dW, gp, lH, lI, K, lJ, gq, lK, gr, lL, lM, l, gs, lN, lO, lP int32
	var lQ, gt, gu, gv, aC, gw, lR, dX, gx, lS, lT, ao, lU, lV, dY, dZ int32
	var gy, gz, gA, gB, cg, aV, gC, gD, gE, aD, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, lW, d0, lX, d1, gQ, gR, cT, ch, ci, lY, lZ int32
	var l4, d2, gS, l5, gT, gU, v, gV, B, gW, l6, l7, gX, gY, gZ, g0 int32
	var g1, cU, d3, l8, g2, d4, d5, C, cV, aE, L, l9, ma, g3, mb, d6 int32
	var g4, d7, g5, d8, g6, d9, g7, g8, mc, md, me, g9, ha, hb, hc, cW int32
	var hd, he, ea, cj, hf, w, hg, hh, aW, ck, mf, mg, mh, hi, mi, eb int32
	var mj, cl, hj, hk, mk, ml, mm, hl, hm, ag, aX, hn, mn, mo, mp, ec int32
	var ed, ho, hp, hq, hr, hs, aY, cm, ht, mq, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, aw, mr, ee, ms, ef, hD, hE, cX, hF, ap, aq, ar, as int32
	var hG, cY, hH, at, r, s, c, t, n, mt, mu, mv, mw, mx, my, u int32
	var hI, hJ, au, eg, hK, hL, mz, mA, z, hM, hN, hO, mB, mC, hP, hQ int32
	var ah, mD, eh, mE, ei, hR, hS, cZ, hT, hU, hV, ej, hW, hX, hY, hZ int32
	var mF, mG, aZ, c0, c1, c2, c3, c4, c5, c6, h0, h1, h2, mH, mI, mJ int32
	var h3, h4, mK, mL, h5, h6, h7, mM, mN, h8, mO, mP, mQ, a0, mR, mS int32
	var a1, h9, ia, ib, ic, id, mT, mU, mV, ie, ig, ih, ii, ij, ik, il int32
	var im, in, c7, ek, el, em, en, eo, ep, eq, er, es, et, eu, io, ip int32
	var iq, ai, cn, co, cp, cq, cr, cs, ct, cu, ir, N, O, P, Q, R int32
	var S, T, U, V, W, is, ev, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int32
	var cv, iS, o, iT, iU, iV, iW, c8, X, Y, Z, aa, ab, ac, ad, ae int32
	var iX, iY, iZ, c9, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, je, jf, jg, jh, ji, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, aj, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, jj, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, jk, jl, aF, aG, da, aH int32
	var aI, aJ, db, dc, dd, de, df, dg, aK, aL, aM, aN, aO, aP, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, bP, bQ, bR, bS, bT, bU, bV, ew, ex, ey, jI, jJ int32
	var jK, jL, jM, bW, bX, bY, bZ, b0, b1, b2, jN, b3, av, b4, cw, b5 int32
	var b6, b7, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, dh, jY, jZ, di int32
	var j0, j1, dj, j2, j3, cx, dk, mW, mX, mY, dl, j4, j5, dm, j6, j7 int32
	var dn, j8, j9, ka, cy, cz int32
	var mZ, m0 int64
	_, _ = kg, mY
	ez = 0
	kb = m.G0
	b = kb - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	eA = m.G1
	mZ = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = m0
	if l3 == ez {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cA < 0 {
		goto m
	}
	if cA == 0 {
		goto ak
	}
	eB = l1 + l2<<2
	switch l2 {
	case 0:
		goto bk
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	cB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cB + 57265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB + 26280
	ke = m.G26
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, cB+98397, b)
	a = m.M
n:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dm == 0 {
		goto x
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < j6 {
		goto x
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = j7
	if j7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
x:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dn == 0 {
		goto y
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < j8 {
		goto y
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = j9
	if j9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
y:
	ka = m.G1
	Fn2491(m, ka+56906, 335, ka+843)
	a = m.M
	cy = 0
	cz = b
o:
	m.G0 = cz + 96
	return cy
m:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dl == 0 {
		goto n
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < j4 {
		goto n
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = j5
	if j5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dk + 57265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dk + 26280
	mW = m.G26
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.Env.PyErr_Format(m, mX, dk+98397, b+32)
	a = m.M
	goto m
bn:
	cx = aR + 2
	goto f
bo:
	cx = aR + 3
	goto f
bp:
	cx = l2 + dx
	goto f
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eL + 1
bq:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ko = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ko)+87)))
	if kp&16 == 0 {
		goto br
	}
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eM + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	eN = 0
	e = m.Env.PyObject_VectorcallMethod(m, kr, b+80, int32(-2147483646), eN)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eO {
		goto an
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eP
	if eP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	if e != 0 {
		goto bt
	}
	ew = d
	ex = eN
	ey = 340
ao:
	jI = ew
	jJ = ex
	jK = ey
	jL = 0
bu:
	jM = 0
	bW = b
	bX = jM
	bY = jI
	bZ = jJ
	b0 = jK
	b1 = jL
	b2 = jM
g:
	jN = m.G1
	Fn2491(m, jN+56906, b0, jN+843)
	a = m.M
	b3 = 0
	av = bW
	b4 = bX
	cw = bY
	b5 = bZ
	b6 = b1
	b7 = b2
ap:
	if b5 == 0 {
		goto z
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jO {
		goto z
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jP
	if jP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
z:
	if b6 == 0 {
		goto A
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jQ {
		goto A
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jR
	if jR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
A:
	if b4 == 0 {
		goto B
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jS {
		goto B
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jT
	if jT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
B:
	if b7 == 0 {
		goto C
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jU {
		goto C
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jV
	if jV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
C:
	jW = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jW {
		goto aq
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jX
	if jX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aq:
	dh = *(*int32)(unsafe.Add(a, uint32(av)+64))
	if dh == 0 {
		goto D
	}
	jY = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jY {
		goto D
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jZ
	if jZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
D:
	di = *(*int32)(unsafe.Add(a, uint32(av)+68))
	if di == 0 {
		goto E
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < j0 {
		goto E
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = j1
	if j1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
E:
	dj = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if dj == 0 {
		cy = b3
		cz = av
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < j2 {
		cy = b3
		cz = av
		goto o
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = j3
	if j3 != 0 {
		cy = b3
		cz = av
		goto o
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	cy = b3
	cz = av
	goto o
ar:
	eI = 3
	eJ = l2 & eI
	if eJ == eI {
		dz = l2
		goto bv
	}
	dw = b + 64 + l2<<2
	dx = 0
bw:
	kj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if kj == 0 {
		goto bp
	}
	dy = dx + 1
	if eJ^dy != 3 {
		dw = dw + 4
		dx = dy
		goto bw
	}
	dz = l2 + dy
bv:
	if uint32(l2) < 3 {
		goto p
	}
	aQ = b + 64 + dz<<2
	aR = dz
bx:
	kk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if kk == 0 {
		cx = aR
		goto f
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if kl != 0 {
		goto by
	}
	cx = aR + 1
	goto f
bk:
	dv = 0
	kh = m.G1
	ki = Fn2580(m, l3, eB, b+80, dv, b+64, l2, cA, kh+57265, dv)
	a = m.M
	if ki < dv {
		goto m
	}
	goto ar
ak:
	if l2 != 3 {
		goto bm
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	eF = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < eF {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = eF + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eG {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eG + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eH + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = du
	goto p
al:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	eE = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < eE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = eE + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = 0
	kc = m.G1
	kd = Fn2580(m, l3, eB, b+80, dr, b+64, l2, cA, kc+57265, dr)
	a = m.M
	if kd < dr {
		goto m
	}
	if 2 < uint32(l2) {
		goto p
	}
	goto ar
am:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < eD {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = eD + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	goto al
bl:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < eC {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = eC + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = do
	goto am
by:
	km = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if km == 0 {
		goto bn
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	if kn == 0 {
		goto bo
	}
	eK = aR + 4
	if eK != 3 {
		aQ = aQ + 16
		aR = eK
		goto bx
	}
	goto p
c:
	bW = bP
	bX = bU
	bY = bQ
	bZ = bR
	b0 = bS
	b1 = bT
	b2 = bV
	goto g
q:
	if aK == 0 {
		goto F
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jm {
		goto F
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jn
	if jn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
F:
	if aI == 0 {
		goto G
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jo {
		goto G
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jp
	if jp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	if aP == 0 {
		goto H
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jq {
		goto H
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jr
	if jr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	if aO == 0 {
		goto I
	}
	js = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < js {
		goto I
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jt
	if jt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if aN == 0 {
		goto J
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ju {
		goto J
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jv
	if jv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jw {
		goto K
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jx
	if jx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aJ == 0 {
		goto L
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jy {
		goto L
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jz
	if jz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	if aF == 0 {
		goto M
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jA {
		goto M
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jB
	if jB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
M:
	if aH == 0 {
		goto N
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jC {
		goto N
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jD
	if jD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	if aL == 0 {
		goto O
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jE {
		goto O
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jF
	if jF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
O:
	if aG == 0 {
		goto P
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jG {
		goto P
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jH
	if jH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	bP = da
	bQ = db
	bR = dc
	bS = dd
	bT = de
	bU = df
	bV = dg
	goto c
r:
	jk = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jk {
		aF = bw
		aG = bx
		da = by
		aH = bz
		aI = bA
		aJ = bB
		db = bC
		dc = bD
		dd = bE
		de = bF
		df = bG
		dg = bH
		aK = bJ
		aL = bK
		aM = bL
		aN = bM
		aO = bN
		aP = bO
		goto q
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jl
	if jl != 0 {
		aF = bw
		aG = bx
		da = by
		aH = bz
		aI = bA
		aJ = bB
		db = bC
		dc = bD
		dd = bE
		de = bF
		df = bG
		dg = bH
		aK = bJ
		aL = bK
		aM = bL
		aN = bM
		aO = bN
		aP = bO
		goto q
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	aF = bw
	aG = bx
	da = by
	aH = bz
	aI = bA
	aJ = bB
	db = bC
	dc = bD
	dd = bE
	de = bF
	df = bG
	dg = bH
	aK = bJ
	aL = bK
	aM = bL
	aN = bM
	aO = bN
	aP = bO
	goto q
d:
	jj = 0
	bw = bl
	bx = bm
	by = b
	bz = bn
	bA = bo
	bB = bp
	bC = d
	bD = e
	bE = bq
	bF = f
	bG = p
	bH = jj
	bI = g
	bJ = jj
	bK = br
	bL = bs
	bM = bt
	bN = bu
	bO = bv
	goto r
as:
	aj = 0
	bl = aj
	bm = aj
	bn = aj
	bo = aj
	bp = aj
	bq = 343
	br = aj
	bs = aj
	bt = aj
	bu = aj
	bv = aj
	goto d
h:
	if be == 0 {
		aF = a2
		aG = a3
		da = a4
		aH = a5
		aI = a6
		aJ = a7
		db = a8
		dc = a9
		dd = ba
		de = bb
		df = bc
		dg = bd
		aK = bf
		aL = bg
		aM = bh
		aN = bi
		aO = bj
		aP = bk
		goto q
	}
	bw = a2
	bx = a3
	by = a4
	bz = a5
	bA = a6
	bB = a7
	bC = a8
	bD = a9
	bE = ba
	bF = bb
	bG = bc
	bH = bd
	bI = be
	bJ = bf
	bK = bg
	bL = bh
	bM = bi
	bN = bj
	bO = bk
	goto r
at:
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
	a2 = i1
	a3 = i2
	a4 = b
	a5 = i3
	a6 = i4
	a7 = i5
	a8 = i7
	a9 = i8
	ba = i9
	bb = ja
	bc = jb
	bd = jc
	be = jd
	bf = i6
	bg = je
	bh = jf
	bi = jg
	bj = jh
	bk = ji
	goto h
a:
	iX = *(*int32)(unsafe.Add(a, uint32(X)))
	if iX <= 1073741823 {
		goto bF
	}
	iY = 0
	a2 = Y
	a3 = Z
	a4 = b
	a5 = aa
	a6 = i
	a7 = ab
	a8 = d
	a9 = e
	ba = ac
	bb = f
	bc = p
	bd = iY
	be = g
	bf = iY
	bg = ad
	bh = x
	bi = ae
	bj = q
	bk = A
	goto h
au:
	c8 = 0
	X = h
	Y = c8
	Z = iU
	aa = c8
	ab = c8
	ac = iV
	ad = c8
	ae = iW
	goto a
av:
	iT = 0
	iU = iT
	iV = 344
	iW = iT
	goto au
bG:
	iS = is + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iS
	o = 0
	if iS != 0 {
		a2 = o
		a3 = o
		a4 = b
		a5 = o
		a6 = O
		a7 = o
		a8 = Q
		a9 = R
		ba = S
		bb = T
		bc = U
		bd = V
		be = W
		bf = P
		bg = o
		bh = o
		bi = o
		bj = o
		bk = o
		goto h
	}
	i0 = N
	i1 = o
	i2 = o
	i3 = o
	i4 = O
	i5 = o
	i6 = P
	i7 = Q
	i8 = R
	i9 = S
	ja = T
	jb = U
	jc = V
	jd = W
	je = o
	jf = o
	jg = o
	jh = o
	ji = o
	goto at
aw:
	cv = 0
	a2 = cv
	a3 = cv
	a4 = b
	a5 = cv
	a6 = iF
	a7 = cv
	a8 = iG
	a9 = iH
	ba = iI
	bb = iJ
	bc = iK
	bd = iL
	be = iM
	bf = iN
	bg = cv
	bh = iO
	bi = iP
	bj = iQ
	bk = iR
	goto h
ax:
	iF = it
	iG = iu
	iH = iv
	iI = iw
	iJ = ix
	iK = iy
	iL = iz
	iM = iA
	iN = iB
	iO = 0
	iP = iC
	iQ = iD
	iR = iE
	goto aw
b:
	is = *(*int32)(unsafe.Add(a, uint32(N)))
	if is <= 1073741823 {
		goto bG
	}
	ev = 0
	it = O
	iu = Q
	iv = R
	iw = S
	ix = T
	iy = U
	iz = V
	iA = W
	iB = P
	iC = ev
	iD = ev
	iE = ev
	goto ax
i:
	ir = 0
	N = cn
	O = ir
	P = ir
	Q = co
	R = cp
	S = cq
	T = cr
	U = cs
	V = ct
	W = cu
	goto b
ay:
	ai = 0
	bw = ai
	bx = ai
	by = b
	bz = ai
	bA = ai
	bB = io
	bC = r
	bD = s
	bE = ip
	bF = c
	bG = t
	bH = n
	bI = iq
	bJ = ai
	bK = ai
	bL = ai
	bM = ai
	bN = ai
	bO = ai
	goto r
Q:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	N = ek
	O = em
	P = en
	Q = eo
	R = ep
	S = eq
	T = er
	U = es
	V = et
	W = eu
	goto b
bH:
	ik = *(*int32)(unsafe.Add(a, uint32(z)))
	if ik <= 1073741823 {
		goto bI
	}
	il = 0
	N = u
	O = il
	P = il
	Q = r
	R = s
	S = 359
	T = c
	U = t
	V = n
	W = c
	goto b
bJ:
	h0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < h0 {
		goto az
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = h1
	if h1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	h2 = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[57])))
	mJ = m.Env.PyObject_SetItem(m, ak, mI, aZ)
	a = m.M
	if h2 <= mJ {
		goto bK
	}
	io = h2
	ip = 359
	iq = aZ
	goto ay
s:
	cn = c0
	co = c1
	cp = c2
	cq = c3
	cr = c4
	cs = c5
	ct = c6
	cu = 0
	goto i
aA:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[58])))
	mv = m.Env.PyObject_SetItem(m, ak, mu, c)
	a = m.M
	if 0 <= mv {
		goto bL
	}
	bP = b
	bQ = r
	bR = s
	bS = 357
	bT = c
	bU = t
	bV = n
	goto c
br:
	ci = 0
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[59])))
	l4 = m.Env.PyObject_HasAttrWithError(m, d, lZ)
	a = m.M
	switch l4 + 1 {
	case 0:
		bW = b
		bX = ci
		bY = d
		bZ = ci
		b0 = 351
		b1 = ci
		b2 = ci
		goto g
	case 1:
		goto bM
	default:
		v = d
	}
bN:
	gV = 0
	B = m.Env.PyList_New(m, gV)
	a = m.M
	if B != 0 {
		goto bO
	}
	ew = v
	ex = gV
	ey = 353
	goto ao
bt:
	eQ = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[60])))
	ku = m.Env.PyObject_SetItem(m, ak, kt, e)
	a = m.M
	if !(eQ <= ku) {
		dA = 0
		c0 = e
		c1 = d
		c2 = eQ
		c3 = 340
		c4 = dA
		c5 = dA
		c6 = dA
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
	if b8 == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	dB = 0
	f = m.Env.PyList_New(m, dB)
	a = m.M
	if f == 0 {
		eR = 0
		bW = b
		bX = dB
		bY = d
		bZ = e
		b0 = 341
		b1 = eR
		b2 = eR
		goto g
	}
	kv = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[61])))
	kw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if eT == 0 {
		goto bP
	}
	kx = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, e, eS)
	a = m.M
	E = kx
bQ:
	if E != 0 {
		goto bR
	}
	bW = b
	bX = dB
	bY = d
	bZ = e
	b0 = 342
	b1 = f
	b2 = 0
	goto g
bP:
	ky = m.Env.PyObject_GetAttr(m, e, eS)
	a = m.M
	E = ky
	goto bQ
bR:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kz = m.G22
	if eU == kz {
		goto bS
	}
	kA = m.G16
	if eU != kA {
		goto bT
	}
bS:
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	if eV <= 1073741823 {
		goto bU
	}
	cG = 0
	g = E
	b9 = 0
S:
	af = 0
	al = cG
T:
	if b9 != 0 {
		goto bV
	}
	kD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kE = m.G22
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kD != kE {
		goto bW
	}
	if e2 <= al {
		goto t
	}
	kF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(kF+al<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if e3 < 1073741824 {
		e5 = e3
		dF = dD
		goto aB
	}
	dG = dD
aC:
	p = dG
	cJ = al + 1
bX:
	if af == 0 {
		goto U
	}
	fi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fi {
		goto U
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fj
	if fj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	fk = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[62])))
	dI = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[63])))
	kS = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, kR, dI, kS)
	a = m.M
	if ca == 0 {
		goto bY
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		i = ca
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
	i = ca
aD:
	kW = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[64])))
	kX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fp == 0 {
		goto bZ
	}
	kY = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, p, fo)
	a = m.M
	A = kY
b0:
	if A != 0 {
		goto b1
	}
	am = 0
	bl = am
	bm = am
	bn = am
	bo = i
	bp = am
	bq = 343
	br = am
	bs = am
	bt = am
	bu = am
	bv = am
	goto d
aE:
	if 1073741823 < dC {
		cG = cD
		g = cE
		b9 = cF
		goto S
	}
	e1 = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e1
	if e1 != 0 {
		cG = cD
		g = cE
		b9 = cF
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	cG = cD
	g = cE
	b9 = cF
	goto S
bT:
	eY = 342
	eZ = 0
	cC = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if cC != 0 {
		goto b2
	}
	c0 = E
	c1 = d
	c2 = e
	c3 = eY
	c4 = f
	c5 = eZ
	c6 = 0
	goto s
bU:
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = eW
	eX = 0
	dC = eW
	cD = eX
	cE = E
	cF = eX
	goto aE
b2:
	kB = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(kB)+112))
	if e0 == 0 {
		cn = E
		co = d
		cp = e
		cq = eY
		cr = f
		cs = eZ
		ct = 0
		cu = cC
		goto i
	}
	kC = *(*int32)(unsafe.Add(a, uint32(E)))
	dC = kC
	cD = -1
	cE = cC
	cF = e0
	goto aE
aF:
	I = 0
	bw = I
	bx = I
	by = b
	bz = I
	bA = I
	bB = I
	bC = d
	bD = e
	bE = fg
	bF = f
	bG = af
	bH = I
	bI = fh
	bJ = I
	bK = I
	bL = I
	bM = I
	bN = I
	bO = I
	goto r
t:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aG:
	kJ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[65])))
	kK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fb == 0 {
		goto b3
	}
	kL = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, e, fa)
	a = m.M
	F = kL
b4:
	if F != 0 {
		goto b5
	}
	bW = b
	bX = af
	bY = d
	bZ = e
	b0 = 348
	b1 = f
	b2 = 0
	goto g
bV:
	e6 = m.T0[b9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if e6 != 0 {
		p = e6
		cJ = al
		goto bX
	}
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto t
	}
	kG = m.G37
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = Fn2513(m, e7, kH)
	a = m.M
	if kI != 0 {
		goto b6
	}
	fg = 342
	fh = g
	goto aF
aB:
	*(*int32)(unsafe.Add(a, uint32(dF))) = e5 + 1
	dG = dF
	goto aC
bW:
	if e2 <= al {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g+16+al<<2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < e4 {
		dG = dE
		goto aC
	}
	e5 = e4
	dF = dE
	goto aB
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
b3:
	kM = m.Env.PyObject_GetAttr(m, e, fa)
	a = m.M
	F = kM
	goto b4
b5:
	kN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kO = m.G22
	if kN != kO {
		goto aH
	}
	kP = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, F)
	a = m.M
	if kP == 0 {
		goto aH
	}
	fc = *(*int32)(unsafe.Add(a, uint32(F)))
	if fc <= 1073741823 {
		goto b7
	}
	cI = F
V:
	r = d
	s = e
	c = f
	t = af
	n = cI
	goto aA
aI:
	if 1073741823 < dH {
		cI = cH
		goto V
	}
	ff = dH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ff
	if ff != 0 {
		cI = cH
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	cI = cH
	goto V
aH:
	fe = m.Env.PySequence_List(m, F)
	a = m.M
	if fe != 0 {
		goto b8
	}
	fg = 348
	fh = F
	goto aF
b7:
	fd = fc + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = fd
	dH = fd
	cH = F
	goto aI
b8:
	kQ = *(*int32)(unsafe.Add(a, uint32(F)))
	dH = kQ
	cH = fe
	goto aI
bY:
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto b9
	}
	kT = m.G8
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, fm, kU)
	a = m.M
	if kV == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	fn = Fn2498(m, dI)
	a = m.M
	if fn == 0 {
		goto as
	}
	i = fn
	goto aD
bZ:
	kZ = m.Env.PyObject_GetAttr(m, p, fo)
	a = m.M
	A = kZ
	goto b0
b1:
	cb = 0
	q = m.Env.PyList_New(m, cb)
	a = m.M
	if q == 0 {
		ax = 0
		bl = ax
		bm = ax
		bn = ax
		bo = i
		bp = cb
		bq = 344
		br = ax
		bs = ax
		bt = ax
		bu = ax
		bv = A
		goto d
	}
	k0 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[66])))
	k1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if fr == 0 {
		goto ca
	}
	k2 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, p, fq)
	a = m.M
	G = k2
cb:
	dJ = 347
	if G != 0 {
		goto cc
	}
	aS = 0
	bl = aS
	bm = aS
	bn = aS
	bo = i
	bp = cb
	bq = dJ
	br = aS
	bs = aS
	bt = aS
	bu = q
	bv = A
	goto d
ca:
	k3 = m.Env.PyObject_GetAttr(m, p, fq)
	a = m.M
	G = k3
	goto cb
cc:
	fs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k4 = m.G22
	if fs == k4 {
		goto cd
	}
	k5 = m.G16
	if fs != k5 {
		goto ce
	}
cd:
	ft = *(*int32)(unsafe.Add(a, uint32(G)))
	if ft <= 1073741823 {
		goto cf
	}
	cP = 0
	cd = 0
	x = G
W:
	J = 0
	ay = cP
cg:
	if cd != 0 {
		goto ch
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k9 = m.G22
	fy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if k8 != k9 {
		goto ci
	}
	if fy <= ay {
		goto u
	}
	la = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(la+ay<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(dL)))
	if fz < 1073741824 {
		dN = dL
		fB = fz
		goto aJ
	}
	dO = dL
aK:
	h = dO
	f3 = ay + 1
cj:
	if J == 0 {
		goto X
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f4 {
		goto X
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f5
	if f5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	f6 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[62])))
	dR = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[67])))
	lj = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, li, dR, lj)
	a = m.M
	if cf == 0 {
		goto ck
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < f7 {
		y = cf
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = f7 + 1
	y = cf
aL:
	ln = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[64])))
	lo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if gb == 0 {
		goto cl
	}
	lp = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, h, ga)
	a = m.M
	j = lp
cm:
	cR = 344
	dS = 0
	if j != 0 {
		goto cn
	}
	cS = 0
	X = h
	Y = cS
	Z = cS
	aa = cS
	ab = y
	ac = cR
	ad = cS
	ae = dS
	goto a
aM:
	if 1073741823 < dK {
		cP = cM
		cd = cN
		x = cO
		goto W
	}
	fx = dK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fx
	if fx != 0 {
		cP = cM
		cd = cN
		x = cO
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	cP = cM
	cd = cN
	x = cO
	goto W
ce:
	cK = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if cK != 0 {
		goto co
	}
	cc = 0
	bl = cc
	bm = cc
	bn = cc
	bo = i
	bp = cb
	bq = dJ
	br = cc
	bs = cc
	bt = G
	bu = q
	bv = A
	goto d
cf:
	fu = ft + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = fu
	fv = 0
	dK = fu
	cM = fv
	cN = fv
	cO = G
	goto aM
co:
	k6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if fw == 0 {
		cL = 0
		bl = cL
		bm = cL
		bn = cL
		bo = i
		bp = cb
		bq = dJ
		br = cL
		bs = cK
		bt = G
		bu = q
		bv = A
		goto d
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(G)))
	dK = k7
	cM = -1
	cN = fw
	cO = cK
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	fQ = 0
	an = Fn2482(m, ce, fP, fO, fQ)
	a = m.M
	if aT == fQ {
		goto Y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fR {
		goto Y
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fS
	if fS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Y:
	fT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fT {
		goto aO
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	fV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fV {
		goto aP
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fW
	if fW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aP:
	fX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fX {
		goto aQ
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fY
	if fY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aQ:
	if an != 0 {
		goto cp
	}
	aU = 0
	it = aU
	iu = d
	iv = e
	iw = 343
	ix = f
	iy = p
	iz = aU
	iA = g
	iB = aU
	iC = aU
	iD = aU
	iE = aU
	goto ax
cq:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < fK {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = fK + 1
cr:
	fL = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < fL {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = fL + 1
cs:
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		goto aR
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aR:
	fO = 3
	fP = b + 80
	aT = dQ
	ce = dP
	goto aN
ct:
	fI = 347
	az = 0
	if J != 0 {
		X = J
		Y = az
		Z = az
		aa = az
		ab = az
		ac = fI
		ad = az
		ae = az
		goto a
	}
	fJ = 0
	iF = i
	iG = d
	iH = e
	iI = fI
	iJ = f
	iK = p
	iL = fJ
	iM = g
	iN = fJ
	iO = x
	iP = az
	iQ = q
	iR = A
	goto aw
u:
	fE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fE {
		goto aS
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fF
	if fF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	if J == 0 {
		goto Z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fG {
		goto Z
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fH
	if fH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	le = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lf = m.G32
	if le == lf {
		goto cq
	}
	fO = -2147483646
	fP = b + 84
	aT = 0
	ce = i
	goto aN
ch:
	fC = m.T0[cd].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if fC != 0 {
		h = fC
		f3 = ay
		goto cj
	}
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto u
	}
	lb = m.G37
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = Fn2513(m, fD, lc)
	a = m.M
	if ld == 0 {
		goto ct
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aJ:
	*(*int32)(unsafe.Add(a, uint32(dN))) = fB + 1
	dO = dN
	goto aK
ci:
	if fy <= ay {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(x+16+ay<<2)))
	fA = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < fA {
		dO = dM
		goto aK
	}
	dN = dM
	fB = fA
	goto aJ
cp:
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fZ <= cQ {
		goto aT
	}
	if cQ <= fZ>>1 {
		goto aT
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f0 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cQ + 1
	lg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(lg+cQ<<2))) = an
cv:
	f1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f1 {
		af = p
		al = cJ
		goto T
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f2
	if f2 != 0 {
		af = p
		al = cJ
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	af = p
	al = cJ
	goto T
aT:
	lh = m.Env.PyList_Append(m, f, an)
	a = m.M
	if lh != -1 {
		goto cv
	}
	cn = an
	co = d
	cp = e
	cq = 343
	cr = f
	cs = p
	ct = 0
	cu = g
	goto i
ck:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto cw
	}
	lk = m.G8
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, f8, ll)
	a = m.M
	if lm == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	f9 = Fn2498(m, dR)
	a = m.M
	if f9 == 0 {
		goto av
	}
	y = f9
	goto aL
cl:
	lq = m.Env.PyObject_GetAttr(m, h, ga)
	a = m.M
	j = lq
	goto cm
cn:
	lr = m.G33
	if j == lr {
		goto aU
	}
	ls = m.G34
	if j == ls {
		goto aU
	}
	lt = m.G5
	if j != lt {
		goto cx
	}
aU:
	lu = m.G33
	ge = base.B2i32(j == lu)
cy:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if ge != 0 {
		goto cz
	}
	if 1073741823 < aA {
		goto aV
	}
	gf = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aV:
	lv = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[68])))
	gg = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gg {
		H = dU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gg + 1
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[68])))
	H = lx
j:
	ly = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[69])))
	lz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gi == 0 {
		goto cA
	}
	lA = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, h, gh)
	a = m.M
	k = lA
cB:
	if k != 0 {
		goto cC
	}
	dV = 0
	X = h
	Y = H
	Z = dV
	aa = dV
	ab = y
	ac = 345
	ad = dV
	ae = dS
	goto a
cx:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gc <= gd {
		ge = gd
		goto cy
	}
	dT = 0
	X = h
	Y = dT
	Z = gc
	aa = j
	ab = y
	ac = cR
	ad = dT
	ae = dT
	goto a
cz:
	if 1073741823 < aA {
		H = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 1
	if aA == 1073741823 {
		H = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		H = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	H = j
	goto j
cA:
	lB = m.Env.PyObject_GetAttr(m, h, gh)
	a = m.M
	k = lB
	goto cB
cC:
	lC = m.G33
	if k == lC {
		goto aW
	}
	lD = m.G34
	if k == lD {
		goto aW
	}
	lE = m.G5
	if k != lE {
		goto cD
	}
aW:
	lF = m.G33
	gm = base.B2i32(k == lF)
cE:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if gm != 0 {
		goto cF
	}
	if 1073741823 < aB {
		goto aX
	}
	gn = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gn
	if gn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	lG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[68])))
	gp = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < gp {
		K = dW
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = gp + 1
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[68])))
	K = lI
k:
	lJ = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[70])))
	lK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if gr == 0 {
		goto cG
	}
	lL = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, h, gq)
	a = m.M
	l = lL
cH:
	if l != 0 {
		goto cI
	}
	gs = 0
	X = h
	Y = H
	Z = gs
	aa = K
	ab = y
	ac = 346
	ad = gs
	ae = dS
	goto a
cD:
	gj = 0
	gk = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gj <= gk {
		gm = gk
		goto cE
	}
	gl = 0
	X = h
	Y = H
	Z = gj
	aa = gl
	ab = y
	ac = 345
	ad = k
	ae = gl
	goto a
cF:
	if 1073741823 < aB {
		K = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
	if aB == 1073741823 {
		K = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		K = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	K = k
	goto k
cG:
	lM = m.Env.PyObject_GetAttr(m, h, gq)
	a = m.M
	l = lM
	goto cH
cI:
	lN = m.G33
	if l == lN {
		goto aY
	}
	lO = m.G34
	if l == lO {
		goto aY
	}
	lP = m.G5
	if l != lP {
		goto cJ
	}
aY:
	lQ = m.G33
	gv = base.B2i32(l == lQ)
cK:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if gv != 0 {
		goto cL
	}
	if 1073741823 < aC {
		goto aZ
	}
	gw = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	lR = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[68])))
	gx = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gx {
		ao = dX
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = gx + 1
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[68])))
	ao = lT
l:
	lU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lV = m.G32
	if lU == lV {
		goto cM
	}
	cg = y
	aV = 0
	gC = b + 80 | 4
	gD = -2147483645
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	gE = 0
	aD = Fn2482(m, cg, gC, gD, gE)
	a = m.M
	if aV == gE {
		goto aa
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gF {
		goto aa
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gG
	if gG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aa:
	gH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gH {
		goto a0
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gI
	if gI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	gJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gJ {
		goto a1
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gK
	if gK != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a1:
	gL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gL {
		goto a2
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gM
	if gM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a2:
	gN = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gN {
		goto a3
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gO
	if gO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
a3:
	gP = 0
	if aD != 0 {
		goto cO
	}
	iU = gP
	iV = cR
	iW = 0
	goto au
cJ:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if gt <= gu {
		gv = gu
		goto cK
	}
	X = h
	Y = H
	Z = l
	aa = K
	ab = y
	ac = 346
	ad = 0
	ae = gt
	goto a
cL:
	if 1073741823 < aC {
		ao = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
	if aC == 1073741823 {
		ao = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		ao = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ao = l
	goto l
cM:
	dY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gy {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gy + 1
cP:
	gz = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gz {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = gz + 1
cQ:
	gA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gA {
		goto a4
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gB
	if gB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a4:
	cg = dY
	aV = dZ
	gC = b + 80
	gD = 4
	goto cN
cO:
	lW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lW <= d0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d0 + 1
	lX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(lX+d0<<2))) = aD
	cT = 0
ab:
	ch = 0
	if cT == ch {
		J = h
		ay = f3
		goto cg
	}
	X = h
	Y = ch
	Z = gP
	aa = ch
	ab = ch
	ac = cR
	ad = ch
	ae = aD
	goto a
cR:
	d1 = m.Env.PyList_Append(m, q, aD)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gQ {
		cT = d1
		goto ab
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gR
	if gR != 0 {
		cT = d1
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	cT = d1
	goto ab
bM:
	d2 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d2 == 0 {
		ew = d
		ex = ci
		ey = 352
		goto ao
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gS {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gS + 1
cS:
	l5 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto a5
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gU
	if gU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	v = d2
	goto bN
bO:
	gW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l6 = m.G22
	if gW == l6 {
		goto cT
	}
	l7 = m.G16
	if gW != l7 {
		goto cU
	}
cT:
	gX = 0
	gY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gY {
		d5 = gX
		C = v
		cV = gX
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gY + 1
	gZ = 0
	d5 = gZ
	C = v
	cV = gZ
a6:
	aE = d5
	L = 0
cV:
	if cV != 0 {
		goto cW
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ma = m.G22
	g3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if l9 != ma {
		goto cX
	}
	if g3 <= aE {
		goto v
	}
	mb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(mb+aE<<2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if g4 < 1073741824 {
		d8 = d6
		g6 = g4
		goto a7
	}
	d9 = d6
a8:
	hf = aE + 1
	w = d9
cY:
	if L == 0 {
		goto ac
	}
	hg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hg {
		goto ac
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hh
	if hh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	aW = 353
	ck = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[61])))
	mh = m.Env.PyObject_HasAttrWithError(m, w, mg)
	a = m.M
	switch mh + 1 {
	case 0:
		ap = w
		aq = ck
		ar = ck
		as = aW
		goto e
	case 1:
		goto cZ
	default:
	}
	hm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hm {
		aw = w
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hm + 1
	aw = w
a9:
	mr = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if mr <= ee {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ee + 1
	ms = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(ms+ee<<2))) = aw
	cX = 0
ad:
	hF = 0
	if cX == hF {
		aE = hf
		L = w
		goto cV
	}
	ap = w
	aq = aw
	ar = hF
	as = aW
e:
	hG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if hG <= 1073741823 {
		goto c1
	}
	cY = 0
	N = B
	O = aq
	P = ar
	Q = v
	R = cY
	S = as
	T = cY
	U = cY
	V = cY
	W = C
	goto b
cU:
	g0 = 355
	g1 = 0
	cU = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if cU == 0 {
		d3 = 0
		c0 = B
		c1 = v
		c2 = g1
		c3 = g0
		c4 = d3
		c5 = d3
		c6 = d3
		goto s
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(l8)+112))
	if g2 != 0 {
		d5 = -1
		C = cU
		cV = g2
		goto a6
	}
	d4 = 0
	cn = B
	co = v
	cp = g1
	cq = g0
	cr = d4
	cs = d4
	ct = d4
	cu = cU
	goto i
c2:
	he = 355
	ea = 0
	if L != 0 {
		ap = L
		aq = ea
		ar = ea
		as = he
		goto e
	}
	cj = 0
	N = B
	O = cj
	P = ea
	Q = v
	R = cj
	S = he
	T = cj
	U = cj
	V = cj
	W = C
	goto b
v:
	g9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g9 {
		goto ba
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ha
	if ha != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ba:
	if L == 0 {
		goto ae
	}
	hb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hb {
		goto ae
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hc
	if hc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	cW = 0
	hd = m.Env.PyList_New(m, cW)
	a = m.M
	if hd == cW {
		goto c3
	}
	r = v
	s = cW
	c = B
	t = 0
	n = hd
	goto aA
cW:
	g7 = m.T0[cV].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if g7 != 0 {
		hf = aE
		w = g7
		goto cY
	}
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto v
	}
	mc = m.G37
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = Fn2513(m, g8, md)
	a = m.M
	if me == 0 {
		goto c2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
a7:
	*(*int32)(unsafe.Add(a, uint32(d8))) = g6 + 1
	d9 = d8
	goto a8
cX:
	if g3 <= aE {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(C+16+aE<<2)))
	g5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g5 {
		d9 = d7
		goto a8
	}
	d8 = d7
	g6 = g5
	goto a7
c3:
	jI = v
	jJ = cW
	jK = 356
	jL = B
	goto bu
af:
	aX = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aX == 0 {
		ap = w
		aq = ck
		ar = ag
		as = aW
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hn {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hn + 1
c4:
	mn = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(mn))) = w
	mo = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mp = m.G32
	if mo == mp {
		goto c5
	}
	hs = -2147483646
	aY = 0
	cm = ag
	ht = b + 84
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	hu = 0
	hv = Fn2482(m, cm, ht, hs, hu)
	a = m.M
	if aY == hu {
		goto ag
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hw {
		goto ag
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hx
	if hx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ag:
	hy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hy {
		goto bb
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hz
	if hz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bb:
	hA = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hA {
		goto bc
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hB
	if hB != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bc:
	if hv != 0 {
		aw = hv
		goto a9
	}
	hC = 0
	ap = w
	aq = hC
	ar = hC
	as = aW
	goto e
cZ:
	hi = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[62])))
	eb = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[63])))
	mj = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, mi, eb, mj)
	a = m.M
	if cl == 0 {
		goto c7
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hj {
		ag = cl
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = hj + 1
	ag = cl
	goto af
c7:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto bd
	}
	mk = m.G8
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, hk, ml)
	a = m.M
	if mm != 0 {
		goto c8
	}
	ap = w
	aq = ck
	ar = 0
	as = aW
	goto e
bd:
	hl = Fn2498(m, eb)
	a = m.M
	if hl != 0 {
		ag = hl
		goto af
	}
	ap = w
	aq = ck
	ar = 0
	as = aW
	goto e
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
c5:
	ec = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ho {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = ho + 1
c9:
	hp = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hp {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hp + 1
da:
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hq {
		goto be
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hr
	if hr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
be:
	hs = 3
	aY = ed
	cm = ec
	ht = b + 80
	goto c6
c0:
	ef = m.Env.PyList_Append(m, B, aw)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		cX = ef
		goto ad
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		cX = ef
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	cX = ef
	goto ad
c1:
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hH
	at = 0
	if hH == at {
		ek = B
		el = ap
		em = aq
		en = ar
		eo = v
		ep = at
		eq = as
		er = at
		es = at
		et = at
		eu = C
		goto Q
	}
	N = B
	O = aq
	P = ar
	Q = v
	R = at
	S = as
	T = at
	U = at
	V = at
	W = C
	goto b
bL:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[71])))
	my = m.Env.PyObject_SetItem(m, ak, mx, n)
	a = m.M
	if !(0 <= my) {
		bP = b
		bQ = r
		bR = s
		bS = 358
		bT = c
		bU = t
		bV = n
		goto c
	}
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u == 0 {
		bP = b
		bQ = r
		bR = s
		bS = 359
		bT = c
		bU = t
		bV = n
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hI + 1
db:
	hJ = 0
	au = hJ
	eg = hJ
	hK = -1
dc:
	hL = hK + 1
	mz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mz <= hL {
		goto dd
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(mA+eg)))
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hM + 1
de:
	if au == 0 {
		goto ah
	}
	hN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hN {
		goto ah
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hO
	if hO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ah:
	mB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mC = m.G15
	if mB != mC {
		goto df
	}
	hP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hP {
		ah = z
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hP + 1
	ah = z
bf:
	mD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if mD <= eh {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eh + 1
	mE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(mE+eh<<2))) = ah
	cZ = 0
ai:
	if cZ == 0 {
		au = z
		eg = eg + 4
		hK = hL
		goto dc
	}
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	if hT <= 1073741823 {
		goto dh
	}
	N = u
	O = ah
	P = 0
	Q = r
	R = s
	S = 359
	T = c
	U = t
	V = n
	W = c
	goto b
dd:
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hW {
		goto bg
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hX
	if hX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bg:
	if au == 0 {
		goto aj
	}
	hY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hY {
		goto aj
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hZ
	if hZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aj:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[72])))
	aZ = m.Env.PyUnicode_Join(m, mG, u)
	a = m.M
	if aZ != 0 {
		goto bJ
	}
	c0 = u
	c1 = r
	c2 = s
	c3 = 359
	c4 = c
	c5 = t
	c6 = n
	goto s
df:
	hQ = m.Env.PyObject_Str(m, z)
	a = m.M
	if hQ == 0 {
		goto bH
	}
	ah = hQ
	goto bf
dg:
	ei = m.Env.PyList_Append(m, u, ah)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hR {
		cZ = ei
		goto ai
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hS
	if hS != 0 {
		cZ = ei
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	cZ = ei
	goto ai
dh:
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hU
	hV = 359
	ej = 0
	if hU == ej {
		ek = u
		el = z
		em = ah
		en = ej
		eo = r
		ep = s
		eq = hV
		er = c
		es = t
		et = n
		eu = c
		goto Q
	}
	N = u
	O = ah
	P = ej
	Q = r
	R = s
	S = hV
	T = c
	U = t
	V = n
	W = c
	goto b
bK:
	h3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h3 {
		goto bh
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h4
	if h4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bh:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[60])))
	h5 = m.Env.PySequence_Contains(m, ak, mL)
	a = m.M
	if !(0 <= h5) {
		bP = b
		bQ = r
		bR = s
		bS = 360
		bT = c
		bU = t
		bV = n
		goto c
	}
	if h5 != 0 {
		goto w
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h6 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = h6 + 1
di:
	h7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mM = m.G23
	mN = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[57])))
	if h7 == mM {
		goto dj
	}
	mO = m.G18
	if h7 != mO {
		goto dk
	}
dj:
	mP = Fn2616(m, ak, h8)
	a = m.M
	a0 = mP
dl:
	if a0 != 0 {
		goto dm
	}
	cn = D
	co = r
	cp = s
	cq = 361
	cr = c
	cs = t
	ct = n
	cu = 0
	goto i
w:
	ih = m.G5
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	if ii <= 1073741823 {
		goto dn
	}
	b3 = ih
	av = b
	b4 = t
	cw = r
	b5 = s
	b6 = c
	b7 = n
	goto ap
dk:
	mQ = m.Env.PyObject_GetItem(m, ak, h8)
	a = m.M
	a0 = mQ
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	a1 = m.Env.PyObject_VectorcallMethod(m, mS, b+80, int32(-2147483646), int32(0))
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h9 {
		goto bi
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ia
	if ia != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bi:
	ib = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ib {
		goto bj
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ic
	if ic != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bj:
	if a1 == 0 {
		bP = b
		bQ = r
		bR = s
		bS = 361
		bT = c
		bU = t
		bV = n
		goto c
	}
	id = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[60])))
	mV = m.Env.PyObject_SetItem(m, ak, mU, a1)
	a = m.M
	if !(id <= mV) {
		io = id
		ip = 361
		iq = a1
		goto ay
	}
	ie = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ie {
		goto w
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ig
	if ig != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto w
dn:
	ij = m.G5
	*(*int32)(unsafe.Add(a, uint32(ij))) = ii + 1
	b3 = ij
	av = b
	b4 = t
	cw = r
	b5 = s
	b6 = c
	b7 = n
	goto ap
bI:
	im = ik + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = im
	in = 359
	c7 = 0
	if im != 0 {
		N = u
		O = c7
		P = c7
		Q = r
		R = s
		S = in
		T = c
		U = t
		V = n
		W = c
		goto b
	}
	ek = u
	el = z
	em = c7
	en = c7
	eo = r
	ep = s
	eq = in
	er = c
	es = t
	et = n
	eu = c
	goto Q
bF:
	iZ = iX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iZ
	c9 = 0
	if iZ != 0 {
		a2 = Y
		a3 = Z
		a4 = b
		a5 = aa
		a6 = i
		a7 = ab
		a8 = d
		a9 = e
		ba = ac
		bb = f
		bc = p
		bd = c9
		be = g
		bf = c9
		bg = ad
		bh = x
		bi = ae
		bj = q
		bk = A
		goto h
	}
	i0 = X
	i1 = Y
	i2 = Z
	i3 = aa
	i4 = i
	i5 = ab
	i6 = c9
	i7 = d
	i8 = e
	i9 = ac
	ja = f
	jb = p
	jc = c9
	jd = g
	je = ad
	jf = x
	jg = ae
	jh = q
	ji = A
	goto at
}
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, km, b, d, ej, ek, f, el, em, en, c7, c8, eo, c9, ep, eq int32
	var kn, ko, kp, kq, cj, er, ck, es, e, da, et, eu, ev, kr, db, ks int32
	var ba, ew, cl, kt, ku, kv, cm, ex, ey, cn, ez, eA, eB, eC, kw, kx int32
	var ky, eD, ab, eE, eF, eG, kz, eH, kA, dc, kB, bb, eI, eJ, kC, kD int32
	var kE, eK, ac, kF, kG, dd, kH, kI, co, kJ, kK, bc, aI, eL, eM, kL int32
	var de, kM, bd, eN, eO, kN, kO, kP, eP, s, kQ, kR, F, kS, kT, kU int32
	var kV, eQ, cp, kW, kX, kY, eR, I, eS, kZ, k0, k1, eT, eU, aJ, aK int32
	var eV, eW, eX, k2, k3, be, eY, eZ, e0, cq, aL, e1, e2, g, e3, J int32
	var e4, e5, k4, df, k5, bf, e6, e7, k6, k7, k8, dg, dh, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, aM, fh, fi, fj, fk, di, k9, la, lb, lc int32
	var aN, fl, cr, fm, fn, fo, fp, fq, ld, fr, h, le, dj, fs, lf, r int32
	var ft, fu, fv, lg, cs, lh, bg, fw, fx, li, lj, lk, ll, lm, ln, dk int32
	var lo, fy, fz, lp, lq, lr, ls, lt, fA, bh, dl, fB, lu, fC, lv, lw int32
	var lx, fD, fE, G, ly, lz, fF, lA, fG, lB, lC, c, lD, fH, lE, fI int32
	var lF, lG, A, bi, lH, k, dm, fJ, fK, lI, lJ, lK, lL, fL, fM, fN int32
	var lM, fO, lN, fP, lO, lP, dn, fQ, fR, fS, lQ, do, lR, bj, fT, fU int32
	var lS, lT, lU, fV, dp, dq, K, lV, lW, ct, dr, fW, fX, fY, fZ, bk int32
	var aO, f0, f1, n, f2, f3, f4, f5, f6, f7, lX, lY, f8, f9, bl, ga int32
	var lZ, gb, ds, gc, gd, bm, l4, l5, l6, l7, dt, ge, gf, gg, l8, l9 int32
	var ma, bn, gh, du, gi, dv, gj, gk, bo, bp, gl, gm, t, gn, gp, mb int32
	var dw, aP, bq, gq, mc, md, dx, gr, gs, gt, gu, gv, br, bs, dy, gw int32
	var gx, gy, gz, gA, me, gB, gC, mf, mg, mh, cu, cv, dz, dA, bt, gD int32
	var gE, gF, cw, mi, mj, gG, mk, ml, i, mm, gH, mn, bu, dB, gI, dC int32
	var gJ, gK, gL, gM, bv, gN, dD, dE, dF, mo, mp, dG, gO, mq, mr, ms int32
	var mt, dH, gP, mu, mv, bw, gQ, cx, gR, mw, mx, dI, gS, dJ, ad, gT int32
	var gU, ae, aQ, gV, gW, gX, gY, gZ, g0, cy, g1, g2, g3, g4, y, g5 int32
	var my, mz, g6, H, g7, g8, g9, ha, hb, hc, dK, hd, he, mA, dL, mB int32
	var mC, hf, mD, cz, dM, hg, dN, hh, hi, hj, dO, hk, hl, hm, aR, cA int32
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, dP int32
	var hC, hD, hE, hF, q, o, hG, mE, dQ, mF, bx, hH, hI, mG, mH, mI int32
	var hJ, dR, hK, by, dS, dT, L, mJ, mK, cB, dU, hL, hM, hN, hO, bz int32
	var hP, aS, hQ, l, hR, hS, hT, hU, hV, hW, mL, mM, hX, hY, bA, hZ int32
	var mN, h0, dV, h1, h2, bB, mO, mP, mQ, mR, dW, h3, h4, h5, mS, mT int32
	var mU, bC, h6, dX, h7, dY, h8, h9, bD, bE, ia, ib, u, ic, id, mV int32
	var dZ, aT, bF, ie, mW, mX, ig, ih, ii, ij, ik, il, bG, bH, B, C int32
	var D, E, mY, im, mZ, in, m0, m1, p, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, cC, io, ip, iq, na, cD, ir, is, it, z, nb, iu, nc, nd, ne int32
	var nf, ng, nh, ni, nj, nk, iv, iw, nl, ix, nm, iy, nn, no, bI, iz int32
	var iA, N, O, aU, P, aV, Q, R, np, aW, iB, nq, nr, iC, j, iD int32
	var iE, ns, iF, nt, iG, nu, nv, iH, nw, iI, nx, iJ, ny, nz, iK, nA int32
	var iL, nB, iM, nC, nD, iN, nE, iO, nF, iP, nG, nH, iQ, nI, iR, nJ int32
	var iS, nK, nL, iT, iU, bJ, aX, S, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, iV, iW, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, iX, iY, iZ, i0, i1, nM, i2, i3, nN, nO, nP, cS, cT, cU, cV int32
	var cW, i4, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var i5, i6, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, i7 int32
	var i8, i9, d0, ja, jb, jc, jd, je, jf, jg, jh, ji, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, T, U, V, W, ef, jj int32
	var jk, eg, nQ, nR, cX, nS, nT, bX, a7, jl, jm, X, Y, Z, jn, jo int32
	var jp, jq, eh, jr, js, jt, ju, jv, jw, jx, cY, jy, jz, v, w, x int32
	var ei, jA, jB, jC, jD, jE, jF, jG, jH, jI, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, jJ, at, au, av, aa, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, cZ, jK, jL, jM, cb, cc, cd, a8, c0, c1 int32
	var c2, c3, ce, c4, cf, cg, ch, ci, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, c5, j7, j8, c6 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, aG, aH int32
	_, _, _, _, _, _, _, _, _, _ = kv, ln, lt, l7, ma, mh, mR, mU, nk, nP
	a9 = 0
	km = m.G0
	b = km - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == a9 {
		aG = b
		aH = a9
		goto d
	}
	ej = 2
	if ej < l2 {
		goto bi
	}
	ek = ej
bj:
	f = m.Env.PyTuple_FromArray(m, l1+8, ek+-2)
	a = m.M
	if f != 0 {
		goto bk
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		aG = b
		aH = a9
		goto d
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em == 0 {
		kf = b
		kg = a9
		kh = d
		goto V
	}
	aG = b
	aH = a9
d:
	m.G0 = aG + 192
	return aH
u:
	kj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kj {
		goto W
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kk
	if kk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	kl = m.G1
	Fn7935(m, kl+5471, 313, kl+1860)
	a = m.M
	aG = b
	aH = 0
	goto d
bl:
	ki = eB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ki
	if ki != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto u
V:
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
	aG = kf
	aH = kg
	goto d
bk:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = en
	if l3 == en {
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 <= -1 {
		goto e
	}
	if c7 == 0 {
		goto X
	}
	if uint32(l2) < 2 {
		goto Y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eo {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eo + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ep = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ep {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ep + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c9
	eq = 0
	kn = m.G1
	ko = Fn8095(m, l3, l1+l2<<2, b+180, d, b+152, eq, c7, kn+5481, 1)
	a = m.M
	if ko < eq {
		goto bo
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = kp
	da = kq
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= et {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = et + 1
bq:
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
br:
	ev = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[73])))
	db = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[74])))
	ks = *(*int32)(unsafe.Add(a, uint32(db)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, kr, db, ks)
	a = m.M
	if ba == 0 {
		goto bs
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ew {
		ab = ba
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ew + 1
	ab = ba
Z:
	eE = m.Env.PyObject_IsSubclass(m, da, ab)
	a = m.M
	if eE != -1 {
		goto bt
	}
	e8 = ab
	e9 = 0
	fa = 314
bu:
	fb = 0
	fc = e8
	fd = e9
	fe = 0
	ff = fa
bv:
	fg = 0
	hn = fb
	ho = fc
	hp = fd
	hq = fe
	hr = ff
	hs = fg
	ht = fg
bw:
	hu = hn
	hv = ho
	hw = hp
	hx = hq
	hy = hr
	hz = hs
	hA = 0
	hB = ht
bx:
	dP = 0
	aX = hu
	S = hv
	aY = dP
	aZ = hw
	a0 = hx
	a1 = hy
	a2 = dP
	a3 = hz
	a4 = hA
	a5 = dP
	a6 = hB
h:
	iV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iV {
		goto aa
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iW
	if iW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	cE = aX
	cF = aY
	cG = b
	cH = d
	cI = f
	cJ = e
	cK = aZ
	cL = a0
	cM = a1
	cN = a2
	cO = a3
	cP = a5
	cQ = a4
	cR = a6
ab:
	if cN != 0 {
		af = cE
		ag = cF
		ah = cG
		ai = cH
		aj = cI
		ak = cJ
		al = cK
		am = cL
		an = cM
		ao = cN
		ap = cO
		aq = cP
		ar = cQ
		as = cR
		goto i
	}
	bK = cE
	bL = cF
	bM = cG
	bN = cH
	bO = cI
	bP = cJ
	bQ = cK
	bR = cL
	bS = cM
	bT = cO
	bU = cP
	bV = cQ
	bW = cR
v:
	if bU == 0 {
		goto by
	}
	jn = bK
	jo = bL
	jp = bW
	jq = bM
	eh = bN
	jr = bO
	js = bP
	jt = bQ
	ju = bS
	jv = bR
	jw = bT
	jx = bV
	cY = bU
bz:
	jy = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jy {
		goto ac
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jz
	if jz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ac:
	at = jn
	au = jo
	av = jp
	aa = jq
	aw = eh
	ax = jr
	ay = js
	az = jt
	aA = ju
	aB = eh
	aC = jv
	aD = jw
	aE = jx
	aF = 0
f:
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if cZ == 0 {
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jK {
		goto w
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jL
	if jL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
w:
	jM = m.G1
	Fn7935(m, jM+5471, aA, jM+1860)
	a = m.M
	cb = at
	cc = au
	cd = av
	a8 = aa
	c0 = 0
	c1 = aw
	c2 = ax
	c3 = ay
	ce = az
	c4 = aB
	cf = aC
	cg = aD
	ch = aE
	ci = aF
bA:
	jN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jN {
		goto ad
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jO
	if jO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ad:
	if ce == 0 {
		goto x
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jP {
		goto x
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jQ
	if jQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
x:
	if cb == 0 {
		goto y
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jR {
		goto y
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jS
	if jS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
y:
	if cf == 0 {
		goto z
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jT {
		goto z
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jU
	if jU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
z:
	if cd == 0 {
		goto A
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jV {
		goto A
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jW
	if jW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
A:
	if cg == 0 {
		goto B
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jX {
		goto B
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jY
	if jY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
B:
	if ch == 0 {
		goto C
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jZ {
		goto C
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j0
	if j0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
C:
	if cc == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j1 {
		goto D
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j2
	if j2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
D:
	if ci == 0 {
		goto E
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto E
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
E:
	j5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < j5 {
		goto ae
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = j6
	if j6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(a8)+152))
	if c5 == 0 {
		goto F
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < j7 {
		goto F
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = j8
	if j8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(a8)+156))
	if c6 == 0 {
		goto G
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < j9 {
		goto G
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ka
	if ka != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
G:
	kb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741824 <= kb {
		goto af
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = kc
	if kc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
af:
	kd = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kd {
		aG = a8
		aH = c0
		goto d
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ke
	if ke != 0 {
		aG = a8
		aH = c0
		goto d
	}
	kf = a8
	kg = c0
	kh = c1
	goto V
bi:
	ek = l2
	goto bj
j:
	jJ = 0
	at = b4
	au = jJ
	av = b5
	aa = b
	aw = d
	ax = f
	ay = e
	az = b6
	aA = b7
	aB = d
	aC = b8
	aD = b9
	aE = ca
	aF = jJ
	goto f
k:
	b4 = bY
	b5 = bZ
	b6 = b0
	b7 = b1
	b8 = b2
	b9 = b3
	ca = 0
	goto j
ag:
	jI = 0
	bY = jE
	bZ = jI
	b0 = jF
	b1 = jG
	b2 = jH
	b3 = jI
	goto k
ah:
	jE = jB
	jF = jC
	jG = jD
	jH = 0
	goto ag
H:
	jA = 0
	jB = jA
	jC = jA
	jD = ei
	goto ah
ai:
	ei = 314
	goto H
bs:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto bB
	}
	kw = m.G8
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, eC, kx)
	a = m.M
	if ky == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	eD = Fn7933(m, db)
	a = m.M
	if eD == 0 {
		goto ai
	}
	ab = eD
	goto Z
e:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cn == 0 {
		goto I
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ez {
		goto I
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = eA
	if eA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
I:
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if eB < 1073741824 {
		goto bl
	}
	goto u
bo:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm == 0 {
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ex {
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ey
	if ey != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cl + 5481
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl + 26280
	kt = m.G26
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, cl+98397, b)
	a = m.M
	goto e
X:
	if l2 < 2 {
		goto Y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < er {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = er + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < es {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = es + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	e = ck
	da = cj
	goto bp
aj:
	ei = 315
	goto H
a:
	jB = v
	jC = w
	jD = x
	goto ah
ak:
	ei = 319
	goto H
b:
	jE = X
	jF = g
	jG = Y
	jH = Z
	goto ag
J:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eg
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nR
	cX = 328
	nS = m.G26
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	bX = Fn7923(m, nT, b+184, -2147483647)
	a = m.M
	if bX == eg {
		X = r
		Y = cX
		Z = eg
		goto b
	}
	a7 = 0
	Fn7968(m, bX, a7, a7, a7)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jl {
		X = r
		Y = cX
		Z = a7
		goto b
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jm
	if jm != 0 {
		X = r
		Y = cX
		Z = a7
		goto b
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	X = r
	Y = cX
	Z = a7
	goto b
al:
	bY = h
	bZ = 0
	b0 = g
	b1 = jj
	b2 = jk
	b3 = G
	goto k
K:
	b4 = h
	b5 = k
	b6 = g
	b7 = 336
	b8 = c
	b9 = 0
	ca = ef
	goto j
c:
	b4 = h
	b5 = W
	b6 = g
	b7 = T
	b8 = c
	b9 = U
	ca = V
	goto j
L:
	at = d1
	au = d2
	av = ee
	aa = d3
	aw = d4
	ax = d5
	ay = d6
	az = d7
	aA = d9
	aB = ea
	aC = d8
	aD = eb
	aE = ed
	aF = ec
	goto f
am:
	d1 = i7
	d2 = i8
	d3 = i9
	d4 = d0
	d5 = ja
	d6 = jb
	d7 = jc
	d8 = jd
	d9 = je
	ea = d0
	eb = jf
	ec = jg
	ed = jh
	ee = ji
	goto L
i:
	i5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < i5 {
		bK = af
		bL = ag
		bM = ah
		bN = ai
		bO = aj
		bP = ak
		bQ = al
		bR = am
		bS = an
		bT = ap
		bU = aq
		bV = ar
		bW = as
		goto v
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = i6
	if i6 != 0 {
		bK = af
		bL = ag
		bM = ah
		bN = ai
		bO = aj
		bP = ak
		bQ = al
		bR = am
		bS = an
		bT = ap
		bU = aq
		bV = ar
		bW = as
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	bK = af
	bL = ag
	bM = ah
	bN = ai
	bO = aj
	bP = ak
	bQ = al
	bR = am
	bS = an
	bT = ap
	bU = aq
	bV = ar
	bW = as
	goto v
n:
	i4 = 0
	af = h
	ag = i4
	ah = b
	ai = d
	aj = f
	ak = e
	al = g
	am = c
	an = cS
	ao = cT
	ap = cU
	aq = cV
	ar = i4
	as = cW
	goto i
an:
	iY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iY {
		goto ao
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iZ
	if iZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	i0 = 342
	i1 = 0
	nM = Fn8130(m)
	a = m.M
	if nM != 0 {
		T = i0
		U = q
		V = i1
		W = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iX
	i2 = m.G1
	if aT != 0 {
		goto bE
	}
	i3 = 26280
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i2 + i3
	nN = m.G39
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_Format(m, nO, i2+49410, b+80)
	a = m.M
	T = i0
	U = q
	V = i1
	W = o
	goto c
ap:
	aX = h
	S = z
	aY = B
	aZ = g
	a0 = c
	a1 = 345
	a2 = iu
	a3 = C
	a4 = D
	a5 = 0
	a6 = E
	goto h
o:
	np = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[76])))
	iB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = iB + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = da
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	iC = 0
	j = m.Env.PyObject_VectorcallMethod(m, nr, b+180, int32(-2147483646), iC)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iD {
		goto aq
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iE
	if iE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aq:
	if j != 0 {
		goto bH
	}
	d1 = h
	d2 = N
	d3 = b
	d4 = d
	d5 = f
	d6 = O
	d7 = g
	d8 = aU
	d9 = 351
	ea = P
	eb = aV
	ec = iC
	ed = Q
	ee = R
	goto L
ar:
	mY = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[78])))
	mZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	in = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if in == 0 {
		goto bI
	}
	m0 = m.T0[in].(func(*base.Module, int32, int32) int32)(m, e, im)
	a = m.M
	p = m0
bJ:
	if p != 0 {
		goto bK
	}
	i7 = h
	i8 = B
	i9 = b
	d0 = d
	ja = f
	jb = e
	jc = g
	jd = c
	je = 345
	jf = C
	jg = bi
	jh = D
	ji = E
	goto am
as:
	mJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mK = m.G32
	if mJ == mK {
		goto bL
	}
	bz = L
	hP = -2147483647
	aS = 0
	hQ = fr
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	l = Fn7923(m, bz, hQ, hP)
	a = m.M
	if aS == 0 {
		goto M
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hR {
		goto M
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hS
	if hS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
M:
	hT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hT {
		goto at
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hU
	if hU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
at:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hV
	if l != 0 {
		goto bN
	}
	T = 342
	U = q
	V = hV
	W = o
	goto c
N:
	b4 = h
	b5 = H
	b6 = g
	b7 = dS
	b8 = c
	b9 = i
	ca = dT
	goto j
bO:
	hK = 341
	by = 0
	if c != 0 {
		aX = h
		S = c
		aY = by
		aZ = g
		a0 = c
		a1 = hK
		a2 = by
		a3 = i
		a4 = by
		a5 = by
		a6 = H
		goto h
	}
	dS = hK
	dT = by
	goto N
l:
	hG = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[73])))
	dQ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[79])))
	mF = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mE, dQ, mF)
	a = m.M
	if bx == 0 {
		goto bP
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hH {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hH + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	L = bx
	goto as
bR:
	hC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hC {
		goto au
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hD
	if hD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
au:
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hE {
		q = i
		o = cA
		goto l
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hF
	if hF != 0 {
		q = i
		o = cA
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	q = i
	o = cA
	goto l
av:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fo
	fp = m.Env.PyDict_Size(m, d)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fq {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fq + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	ld = m.Env.PyDict_Size(m, d)
	a = m.M
	if fp != ld {
		fC = fo
		goto aw
	}
	fr = b + 184
	h = 0
bT:
	le = m.Env.PyDict_Next(m, d, b+176, b+180, b+164)
	a = m.M
	if le == 0 {
		goto bU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fs = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fs {
		r = dj
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fs + 1
	lf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	r = lf
bV:
	if h == 0 {
		goto O
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		goto O
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	fv = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[73])))
	cs = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[80])))
	lh = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lg, cs, lh)
	a = m.M
	if bg == 0 {
		goto bW
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fw < 1073741824 {
		goto bX
	}
	if r != bg {
		goto P
	}
	goto J
Q:
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto ax
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	fj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ay:
	if J != aM {
		goto av
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = di
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = la
	lb = m.G26
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	aN = Fn7923(m, lc, b+184, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	fl = 325
	if aN == di {
		v = di
		w = g
		x = fl
		goto a
	}
	cr = 0
	Fn7968(m, aN, cr, cr, cr)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fm {
		goto az
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fn
	if fn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	v = cr
	w = g
	x = fl
	goto a
bt:
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	kz = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[73])))
	if eE == 0 {
		goto bY
	}
	kA = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[74])))
	kB = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, eH, dc, kB)
	a = m.M
	if bb == 0 {
		goto bZ
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eI {
		ac = bb
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eI + 1
	ac = bb
aB:
	kF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+64))
	if kG != 0 {
		g = ac
		goto R
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kI
	co = 317
	kJ = m.G26
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	bc = Fn7923(m, kK, b+184, -2147483647)
	a = m.M
	if bc == dd {
		v = dd
		w = ac
		x = co
		goto a
	}
	aI = 0
	Fn7968(m, bc, aI, aI, aI)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eL {
		v = aI
		w = ac
		x = co
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eM
	if eM != 0 {
		v = aI
		w = ac
		x = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	v = aI
	w = ac
	x = co
	goto a
R:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e3 == 0 {
		goto av
	}
	J = *(*int32)(unsafe.Add(a, uint32(f+e3<<2+12)))
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = e4 + 1
b0:
	e5 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[73])))
	df = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[80])))
	k5 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, k4, df, k5)
	a = m.M
	if bf == 0 {
		goto b1
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e6 {
		aM = bf
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = e6 + 1
	aM = bf
	goto Q
bY:
	kL = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[83])))
	kM = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, eH, de, kM)
	a = m.M
	if bd == 0 {
		goto b2
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eN {
		s = bd
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eN + 1
	s = bd
aC:
	kQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+64))
	if kR != 0 {
		g = s
		goto R
	}
	F = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[84])))
	kU = m.Env.PyObject_HasAttrWithError(m, e, kT)
	a = m.M
	switch kU + 1 {
	case 0:
		at = F
		au = F
		av = F
		aa = b
		aw = d
		ax = f
		ay = e
		az = s
		aA = 321
		aB = d
		aC = F
		aD = F
		aE = F
		aF = F
		goto f
	case 1:
		goto b3
	default:
		g = s
		goto R
	}
bZ:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto b4
	}
	kC = m.G8
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, eJ, kD)
	a = m.M
	if kE == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	eK = Fn7933(m, dc)
	a = m.M
	if eK == 0 {
		goto aj
	}
	ac = eK
	goto aB
b2:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto b5
	}
	kN = m.G8
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, eO, kO)
	a = m.M
	if kP == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	eP = Fn7933(m, de)
	a = m.M
	if eP == 0 {
		goto ak
	}
	s = eP
	goto aC
b3:
	kV = m.G1
	eQ = 322
	cp = m.Env.PyObject_Repr(m, e)
	a = m.M
	if cp == 0 {
		v = F
		w = s
		x = eQ
		goto a
	}
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[85])))
	kX = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	kY = m.G15
	if kX == kY {
		I = cp
		goto b6
	}
	eR = Fn8157(m, cp, kW)
	a = m.M
	if eR == 0 {
		v = F
		w = s
		x = eQ
		goto a
	}
	I = eR
b6:
	eS = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = I
	k1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eT = k1 + 54
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aJ = Fn8149(m, b+180, 3, eT, eU<<25>>31+int32(uint32(eU)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	if aJ == 0 {
		aK = 0
		jn = aK
		jo = aK
		jp = aK
		jq = b
		eh = d
		jr = f
		js = e
		jt = s
		ju = 322
		jv = aK
		jw = aK
		jx = aK
		cY = I
		goto bz
	}
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	k2 = m.G26
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	be = Fn7923(m, k3, b+168, -2147483647)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e0
	cq = 322
	if be == e0 {
		v = eX
		w = s
		x = cq
		goto a
	}
	aL = 0
	Fn7968(m, be, aL, aL, aL)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e1 {
		v = aL
		w = s
		x = cq
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e2
	if e2 != 0 {
		v = aL
		w = s
		x = cq
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	v = aL
	w = s
	x = cq
	goto a
b1:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto aF
	}
	k6 = m.G8
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_GivenExceptionMatches(m, e7, k7)
	a = m.M
	if k8 != 0 {
		goto b7
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	fb = dg
	fc = J
	fd = g
	fe = dg
	ff = 324
	goto bv
aF:
	dh = Fn7933(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dh
	if dh != 0 {
		aM = dh
		goto Q
	}
	e8 = J
	e9 = g
	fa = 324
	goto bu
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bU:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fD {
		goto aG
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	if fE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	ly = m.Env.PyObject_IsInstance(m, e, g)
	a = m.M
	switch ly + 1 {
	case 0:
		at = h
		au = G
		av = G
		aa = b
		aw = d
		ax = f
		ay = e
		az = g
		aA = 329
		aB = d
		aC = G
		aD = G
		aE = G
		aF = G
		goto f
	case 1:
		goto b8
	default:
	}
	lz = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[88])))
	lA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto b9
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, e, fF)
	a = m.M
	c = lB
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto cb
	}
	jj = 330
	jk = 0
	goto al
aw:
	lv = m.G1
	lw = m.G6
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+43941)
	a = m.M
	X = fC
	Y = 326
	Z = 0
	goto b
cc:
	fC = r
	goto aw
P:
	lu = m.Env.PyDict_Size(m, d)
	a = m.M
	if fp == lu {
		h = r
		goto bT
	}
	goto cc
aH:
	if 1073741823 < dl {
		goto aI
	}
	fB = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fB
	if fB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	if r == bh {
		goto J
	}
	goto P
bX:
	fA = fw + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA
	bh = bg
	dl = fA
	goto aH
bW:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto aJ
	}
	li = m.G8
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, fx, lj)
	a = m.M
	if lk != 0 {
		goto cd
	}
	X = r
	Y = 327
	Z = 0
	goto b
aJ:
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[89])))
	ln = m.Env.PyObject_GetOptionalAttr(m, lm, cs, b+180)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dk == 0 {
		goto ce
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dk)))
	bh = dk
	dl = lo
	goto aH
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
ce:
	fy = 327
	fz = 0
	lp = m.Env.PyErr_Occurred(m)
	a = m.M
	if lp != 0 {
		X = r
		Y = fy
		Z = fz
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cs
	lq = m.G1
	lr = m.G9
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_Format(m, ls, lq+68755, b+144)
	a = m.M
	X = r
	Y = fy
	Z = fz
	goto b
aI:
	if r == bh {
		goto J
	}
	goto P
aK:
	if gD != 0 {
		goto cf
	}
	q = 0
	o = k
	goto l
S:
	bt = 0
	aX = h
	S = n
	aY = bt
	aZ = g
	a0 = dz
	a1 = dA
	a2 = bt
	a3 = bt
	a4 = bt
	a5 = bt
	a6 = f
	goto h
p:
	bY = h
	bZ = f
	b0 = g
	b1 = cu
	b2 = cv
	b3 = 0
	goto k
aL:
	lV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lW = m.G32
	if lV == lW {
		goto cg
	}
	bk = K
	aO = 0
	f0 = -2147483647
	f1 = fr
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	n = Fn7923(m, bk, f1, f0)
	a = m.M
	if aO == 0 {
		goto T
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f2 {
		goto T
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f3
	if f3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	f4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aM:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f6
	if n != 0 {
		goto ci
	}
	cu = 349
	cv = f6
	goto p
cj:
	dq = 0
	af = h
	ag = dq
	ah = b
	ai = d
	aj = f
	ak = e
	al = g
	am = c
	an = 344
	ao = c
	ap = dq
	aq = fQ
	ar = dq
	as = A
	goto i
b8:
	fR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fR + 1
ck:
	fS = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[73])))
	do = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[79])))
	lR = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, do, lR)
	a = m.M
	if bj == 0 {
		goto cl
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fT {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fT + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	K = bj
	goto aL
b9:
	lC = m.Env.PyObject_GetAttr(m, e, fF)
	a = m.M
	c = lC
	goto ca
cb:
	lD = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[90])))
	lE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if fI == 0 {
		goto cn
	}
	lF = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, e, fH)
	a = m.M
	A = lF
co:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	if A != 0 {
		goto cp
	}
	jj = 331
	jk = c
	goto al
cn:
	lG = m.Env.PyObject_GetAttr(m, e, fH)
	a = m.M
	A = lG
	goto co
cp:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bi
	lH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lH == bi {
		goto cq
	}
	k = m.Env.PyNumber_InPlaceAdd(m, A, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	if k != 0 {
		goto cr
	}
	dm = 0
	at = h
	au = dm
	av = A
	aa = b
	aw = d
	ax = f
	ay = e
	az = g
	aA = 333
	aB = d
	aC = c
	aD = dm
	aE = dm
	aF = bi
	goto f
cq:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
cs:
	lM = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[91])))
	lN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if fP == 0 {
		goto ct
	}
	lO = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, e, fO)
	a = m.M
	dn = lO
cu:
	fQ = 0
	if dn == fQ {
		goto cj
	}
	B = dn
	C = 0
	D = c
	E = A
	goto ar
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fJ {
		goto aN
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fK
	if fK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lI = m.G33
	if c == lI {
		goto aO
	}
	lJ = m.G34
	if c == lJ {
		goto aO
	}
	lK = m.G5
	if c != lK {
		goto cv
	}
aO:
	lL = m.G33
	gD = base.B2i32(c == lL)
	goto aK
cv:
	fL = 0
	fM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fL <= fM {
		gD = fM
		goto aK
	}
	bY = h
	bZ = k
	b0 = g
	b1 = 334
	b2 = c
	b3 = fL
	goto k
ct:
	lP = m.Env.PyObject_GetAttr(m, e, fO)
	a = m.M
	dn = lP
	goto cu
cl:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto aP
	}
	lS = m.G8
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, fU, lT)
	a = m.M
	if lU != 0 {
		goto cw
	}
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fV
	cu = 349
	cv = fV
	goto p
aP:
	dp = Fn7933(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dp
	if dp != 0 {
		K = dp
		goto aL
	}
	bY = h
	bZ = f
	b0 = g
	b1 = 349
	b2 = 0
	b3 = G
	goto k
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cg:
	ct = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fW {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fW + 1
cx:
	fX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fX {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fX + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto aQ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	bk = ct
	aO = dr
	f0 = 2
	f1 = b + 180
	goto ch
ci:
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lX = m.G16
	if f7 == lX {
		goto cz
	}
	lY = m.G22
	if f7 != lY {
		goto cA
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if f8 != 2 {
		bm = f8
		goto aR
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ga {
		gb = f9
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ga + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gb = lZ
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl
	ds = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gc <= 1073741823 {
		dv = ds
		gj = gc
		gk = bl
		goto aS
	}
	bo = ds
	bp = bl
aT:
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		br = bo
		bs = bp
		goto q
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm == 0 {
		gt = bo
		gu = n
		gv = bp
		goto aU
	}
	br = bo
	bs = bp
q:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dy
	N = br
	O = e
	aU = dy
	P = d
	aV = dy
	Q = bs
	R = f
	goto o
aV:
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gx {
		goto aW
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gy
	if gy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	gz = 349
	gA = 0
	me = Fn8130(m)
	a = m.M
	if me != 0 {
		cu = gz
		cv = gA
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gw
	gB = m.G1
	if aP != 0 {
		goto cC
	}
	gC = 26280
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gB + gC
	mf = m.G39
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, gB+49410, b+128)
	a = m.M
	cu = gz
	cv = gA
	goto p
aU:
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
	br = gt
	bs = gv
	goto q
cE:
	gn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gn {
		goto aX
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gp
	if gp != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	mb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(mb)+112))
	aP = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	if aP != 0 {
		goto cF
	}
	gw = 0
	goto aV
aY:
	dz = 0
	dA = 349
	goto S
cA:
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if t != 0 {
		goto cE
	}
	goto aY
aS:
	*(*int32)(unsafe.Add(a, uint32(dv))) = gj + 1
	bo = dv
	bp = gk
	goto aT
cG:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	gh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gh {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gh + 1
cH:
	du = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741824 <= gi {
		bo = du
		bp = bn
		goto aT
	}
	dv = du
	gj = gi
	gk = bn
	goto aS
aR:
	if bm < 3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	l4 = m.G1
	l5 = m.G39
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_Format(m, l6, l4+98481, b+96)
	a = m.M
	goto aY
cz:
	gd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gd == 2 {
		goto cG
	}
	bm = gd
	goto aR
cI:
	dt = 0
	ge = 349
	if bm < dt {
		dz = dt
		dA = ge
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	gf = m.G1
	if bm == 1 {
		goto cJ
	}
	gg = 26280
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gf + gg
	l8 = m.G39
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, gf+49410, b+112)
	a = m.M
	dz = dt
	dA = ge
	goto S
cJ:
	gg = 99017
	goto cK
cF:
	bq = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if bq == 0 {
		gw = 1
		goto aV
	}
	gq = 0
	mc = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	md = Fn8128(m, mc, 2)
	a = m.M
	if !(gq <= md) {
		dx = 0
		af = h
		ag = dx
		ah = b
		ai = d
		aj = f
		ak = e
		al = g
		am = dx
		an = 349
		ao = bq
		ap = gq
		aq = t
		ar = dx
		as = f
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		br = bq
		bs = aP
		goto q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		br = bq
		bs = aP
		goto q
	}
	gt = bq
	gu = t
	gv = aP
	goto aU
cC:
	gC = 99017
	goto cD
cf:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gF == -1 {
		ef = gE
		goto K
	}
	cw = m.Env.PyLong_FromSsize_t(m, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	if cw == 0 {
		ef = gE
		goto K
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	mj = m.G11
	if mi == mj {
		i = cw
		goto cL
	}
	gG = 0
	mk = Fn8154(m, b+172)
	a = m.M
	if mk < gG {
		ef = gG
		goto K
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+172))
	i = ml
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mm = m.G5
	if i == mm {
		goto aZ
	}
	if i != c {
		goto cM
	}
	y = k
g:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g5 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g5 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	g6 = 0
	H = m.Env.PyObject_VectorcallMethod(m, mz, b+180, int32(-2147483646), g6)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g7 {
		goto a0
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g8
	if g8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	if H != 0 {
		goto cO
	}
	b4 = h
	b5 = y
	b6 = g
	b7 = 339
	b8 = c
	b9 = i
	ca = g6
	goto j
a1:
	if gR != 0 {
		goto cP
	}
	y = k
	goto g
r:
	gR = int32(uint32(cx) >> 31)
	goto a1
U:
	if bw != 0 {
		goto cQ
	}
	y = k
	goto g
cR:
	mu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = mu - mv
	goto U
a2:
	gP = 0
	if gP <= dH {
		gR = dH
		goto a1
	}
	T = 337
	U = i
	V = gP
	W = k
	goto c
aZ:
	ms = m.Env.PyObject_RichCompare(m, i, c, int32(0))
	a = m.M
	mt = Fn8159(m, ms)
	a = m.M
	dH = mt
	goto a2
cM:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mn = m.G11
	if gH != mn {
		goto cS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != dB {
		goto cT
	}
	bv = int32(uint32(bu) >> 3)
cU:
	if bv != 0 {
		goto cV
	}
	y = k
	goto g
cS:
	mq = m.G12
	if gH != mq {
		goto aZ
	}
	mr = Fn8158(m, i, c)
	a = m.M
	dH = mr
	goto a2
cT:
	gI = 3
	dC = bu & gI
	gJ = dB & gI
	if !(uint32(dC) <= uint32(gJ)) {
		cx = -1
		goto r
	}
	if !(uint32(gJ) <= uint32(dC)) {
		cx = 1
		goto r
	}
	gK = 3
	gL = int32(uint32(bu) >> (uint(gK) % 32))
	gM = (gL - int32(uint32(dB)>>(uint(gK)%32))) * (1 - dC)
	if gM != 0 {
		cx = gM
		goto r
	}
	bv = gL
	goto cU
cV:
	if bv == 1 {
		goto cR
	}
	gN = bv<<2 + 8
	dD = bv
	dE = c + gN
	dF = i + gN
cW:
	mo = *(*int32)(unsafe.Add(a, uint32(dF)))
	mp = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = mo - mp
	if uint32(dD) < 2 {
		bw = dG
		goto U
	}
	gO = -4
	if dG == 0 {
		dD = dD + -1
		dE = dE + gO
		dF = dF + gO
		goto cW
	}
	bw = dG
	goto U
cQ:
	if bu&2 != 0 {
		goto cX
	}
	gQ = bw
cY:
	cx = gQ
	goto r
cX:
	gQ = 0 - bw
	goto cY
cP:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[80])))
	dI = Fn7920(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dI
	gS = 338
	dJ = 0
	if dI == dJ {
		T = gS
		U = i
		V = dJ
		W = k
		goto c
	}
	ad = Fn8160(m, c, i)
	a = m.M
	if ad == 0 {
		T = gS
		U = i
		V = dJ
		W = k
		goto c
	}
	gT = 338
	gU = 0
	ae = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ae == 0 {
		hu = h
		hv = ad
		hw = g
		hx = c
		hy = gT
		hz = i
		hA = gU
		hB = k
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = dI
	aQ = m.Env.PyNumber_InPlaceMultiply(m, ae, ad)
	a = m.M
	if aQ == 0 {
		gV = 0
		aX = h
		S = ad
		aY = gV
		aZ = g
		a0 = c
		a1 = gT
		a2 = ae
		a3 = i
		a4 = gU
		a5 = gV
		a6 = k
		goto h
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gZ {
		goto a4
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g0
	if g0 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	cy = m.Env.PyNumber_InPlaceAdd(m, k, aQ)
	a = m.M
	if cy == 0 {
		cS = 338
		cT = aQ
		cU = i
		cV = gY
		cW = k
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a5:
	g3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g3 {
		y = cy
		goto g
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g4
	if g4 != 0 {
		y = cy
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = cy
	goto g
cO:
	g9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g9 {
		goto a6
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ha
	if ha != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	hb = 0
	hc = Fn8161(m, i, c)
	a = m.M
	if !(hb <= hc) {
		dS = 340
		dT = hb
		goto N
	}
	if hc == 0 {
		q = i
		o = H
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		he = dK
		goto cZ
	}
	hd = dK + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hd
	he = hd
cZ:
	mA = m.G5
	if c != mA {
		goto c0
	}
	cz = 0
	dM = he
c1:
	if 1073741823 < dM {
		goto a7
	}
	hg = dM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	dN = 0
	hh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hi = hh + cz
	if dN < hi {
		goto c2
	}
	hj = dN
c3:
	if cz < 0 {
		goto c4
	}
	dO = cz
c5:
	hk = hh - dO
	hl = 0
	if hl < hk {
		goto c6
	}
	hm = hl
c7:
	aR = m.Env.PyTuple_FromArray(m, f+dO<<2+16, hm)
	a = m.M
	if aR != 0 {
		goto c8
	}
	dS = 341
	dT = dN
	goto N
c0:
	dL = Fn8133(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dL
	if dL != -1 {
		hf = dL
		goto c9
	}
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB != 0 {
		goto bO
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hf = mC
c9:
	mD = *(*int32)(unsafe.Add(a, uint32(c)))
	cz = hf
	dM = mD
	goto c1
c8:
	cA = m.Env.PyNumber_InPlaceAdd(m, H, aR)
	a = m.M
	if cA != 0 {
		goto bR
	}
	hn = h
	ho = aR
	hp = g
	hq = c
	hr = 341
	hs = i
	ht = H
	goto bw
c2:
	hj = hi
	goto c3
c4:
	dO = hj
	goto c5
c6:
	hm = hk
	goto c7
bP:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto a8
	}
	mG = m.G8
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, hI, mH)
	a = m.M
	if mI != 0 {
		goto da
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hJ
	T = 342
	U = q
	V = hJ
	W = o
	goto c
a8:
	dR = Fn7933(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	if dR != 0 {
		L = dR
		goto as
	}
	T = 342
	U = q
	V = 0
	W = o
	goto c
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
bL:
	cB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hL {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = hL + 1
db:
	hM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hM {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hM + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	hN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hN {
		goto a9
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hO
	if hO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a9:
	bz = cB
	hP = 2
	aS = dU
	hQ = b + 180
	goto bM
bN:
	hW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mL = m.G16
	if hW == mL {
		goto dd
	}
	mM = m.G22
	if hW != mM {
		goto de
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hX != 2 {
		bB = hX
		goto ba
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hZ {
		h0 = hY
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hZ + 1
	mN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h0 = mN
df:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bA
	dV = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if h1 <= 1073741823 {
		dY = dV
		h8 = h1
		h9 = bA
		goto bb
	}
	bD = dV
	bE = bA
bc:
	ia = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ia {
		bG = bD
		bH = bE
		goto s
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ib
	if ib == 0 {
		ij = bD
		ik = l
		il = bE
		goto bd
	}
	bG = bD
	bH = bE
s:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	B = bG
	C = q
	D = bH
	E = o
	goto ar
bd:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	bG = ij
	bH = il
	goto s
dg:
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto be
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	mV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(mV)+112))
	aT = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	if aT != 0 {
		goto dh
	}
	iX = 0
	goto an
bf:
	cS = 342
	cT = l
	cU = q
	cV = 0
	cW = o
	goto n
de:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u != 0 {
		goto dg
	}
	goto bf
bb:
	*(*int32)(unsafe.Add(a, uint32(dY))) = h8 + 1
	bD = dY
	bE = h9
	goto bc
di:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	h6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < h6 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = h6 + 1
dj:
	dX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	h7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741824 <= h7 {
		bD = dX
		bE = bC
		goto bc
	}
	dY = dX
	h8 = h7
	h9 = bC
	goto bb
ba:
	if bB < 3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	mO = m.G1
	mP = m.G39
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, mO+98481, b+48)
	a = m.M
	goto bf
dd:
	h2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if h2 == 2 {
		goto di
	}
	bB = h2
	goto ba
dk:
	dW = 0
	h3 = 342
	if bB < dW {
		cS = h3
		cT = l
		cU = q
		cV = dW
		cW = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	h4 = m.G1
	if bB == 1 {
		goto dl
	}
	h5 = 26280
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4 + h5
	mS = m.G39
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_Format(m, mT, h4+49410, b+64)
	a = m.M
	cS = h3
	cT = l
	cU = q
	cV = dW
	cW = o
	goto n
dl:
	h5 = 99017
	goto dm
dh:
	bF = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bF == 0 {
		iX = 1
		goto an
	}
	ie = 0
	mW = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	mX = Fn8128(m, mW, 2)
	a = m.M
	if !(ie <= mX) {
		ig = 0
		aX = h
		S = bF
		aY = ig
		aZ = g
		a0 = c
		a1 = 342
		a2 = ig
		a3 = q
		a4 = ie
		a5 = u
		a6 = o
		goto h
	}
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ih {
		bG = bF
		bH = aT
		goto s
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ii
	if ii != 0 {
		bG = bF
		bH = aT
		goto s
	}
	ij = bF
	ik = u
	il = aT
	goto bd
bI:
	m1 = m.Env.PyObject_GetAttr(m, e, im)
	a = m.M
	p = m1
	goto bJ
bK:
	m2 = m.G5
	if p == m2 {
		m3 = m.G1
		m4 = m.G26
		m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
		m.Env.PyErr_SetString(m, m5, m3+59359)
		a = m.M
		m6 = m.G5
		af = h
		ag = B
		ah = b
		ai = d
		aj = f
		ak = e
		al = g
		am = c
		an = 345
		ao = m6
		ap = C
		aq = 0
		ar = D
		as = E
		goto i
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m8 = m.G23
	if m7 != m8 {
		goto dn
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if m9 != 1 {
		goto do
	}
	z = p
m:
	nb = m.Env.PyDict_Update(m, z, d)
	a = m.M
	if -1 < nb {
		goto dp
	}
	iu = 0
	nc = m.G4
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_ExceptionMatches(m, nd)
	a = m.M
	if ne == iu {
		goto ap
	}
	nf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ng
	nh = m.G1
	ni = m.G26
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, nh+51969, b+32)
	a = m.M
	goto ap
bg:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = it
	goto m
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iq
	na = m.G23
	cD = Fn7923(m, na, b+184, -2147483647)
	a = m.M
	if cD != 0 {
		goto dq
	}
	cE = h
	cF = B
	cG = b
	cH = d
	cI = f
	cJ = e
	cK = g
	cL = c
	cM = 345
	cN = p
	cO = C
	cP = iq
	cQ = D
	cR = E
	goto ab
do:
	cC = m.Env.PyDict_Copy(m, p)
	a = m.M
	if cC == 0 {
		cE = h
		cF = B
		cG = b
		cH = d
		cI = f
		cJ = e
		cK = g
		cL = c
		cM = 345
		cN = p
		cO = C
		cP = 0
		cQ = D
		cR = E
		goto ab
	}
	io = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < io {
		z = cC
		goto m
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ip
	if ip == 0 {
		it = cC
		goto bg
	}
	z = cC
	goto m
dq:
	ir = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ir {
		z = cD
		goto m
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = is
	if is != 0 {
		z = cD
		goto m
	}
	it = cD
	goto bg
dp:
	iv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iv {
		goto bh
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iw
	if iw != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	nl = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[92])))
	nm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if iy == 0 {
		goto dr
	}
	nn = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, e, ix)
	a = m.M
	bI = nn
ds:
	if bI != 0 {
		goto dt
	}
	d1 = h
	d2 = B
	d3 = b
	d4 = d
	d5 = f
	d6 = e
	d7 = g
	d8 = c
	d9 = 346
	ea = z
	eb = C
	ec = bi
	ed = D
	ee = E
	goto L
dr:
	no = m.Env.PyObject_GetAttr(m, e, ix)
	a = m.M
	bI = no
	goto ds
dt:
	iz = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(iz <= 1073741823) {
		N = B
		O = bI
		aU = c
		P = z
		aV = C
		Q = D
		R = E
		goto o
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iA
	if iA != 0 {
		N = B
		O = bI
		aU = c
		P = z
		aV = C
		Q = D
		R = E
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	N = B
	O = bI
	aU = c
	P = z
	aV = C
	Q = D
	R = E
	goto o
bH:
	ns = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[92])))
	nt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if iG == 0 {
		goto du
	}
	nu = m.T0[iG].(func(*base.Module, int32, int32, int32) int32)(m, j, iF, O)
	a = m.M
	iH = nu
dv:
	if 0 <= iH {
		goto dw
	}
	bJ = 352
t:
	at = h
	au = N
	av = R
	aa = b
	aw = d
	ax = f
	ay = O
	az = g
	aA = bJ
	aB = P
	aC = aU
	aD = aV
	aE = Q
	aF = j
	goto f
du:
	nv = m.Env.PyObject_SetAttr(m, j, iF, O)
	a = m.M
	iH = nv
	goto dv
dw:
	nw = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[90])))
	nx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(nx)+76))
	if iJ == 0 {
		goto dx
	}
	ny = m.T0[iJ].(func(*base.Module, int32, int32, int32) int32)(m, j, iI, R)
	a = m.M
	iK = ny
dy:
	if 0 <= iK {
		goto dz
	}
	bJ = 353
	goto t
dx:
	nz = m.Env.PyObject_SetAttr(m, j, iI, R)
	a = m.M
	iK = nz
	goto dy
dz:
	nA = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[78])))
	nB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(nB)+76))
	if iM == 0 {
		goto dA
	}
	nC = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, j, iL, P)
	a = m.M
	iN = nC
dB:
	if 0 <= iN {
		goto dC
	}
	bJ = 354
	goto t
dA:
	nD = m.Env.PyObject_SetAttr(m, j, iL, P)
	a = m.M
	iN = nD
	goto dB
dC:
	nE = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[88])))
	nF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(nF)+76))
	if iP == 0 {
		goto dD
	}
	nG = m.T0[iP].(func(*base.Module, int32, int32, int32) int32)(m, j, iO, Q)
	a = m.M
	iQ = nG
dE:
	if 0 <= iQ {
		goto dF
	}
	bJ = 355
	goto t
dD:
	nH = m.Env.PyObject_SetAttr(m, j, iO, Q)
	a = m.M
	iQ = nH
	goto dE
dF:
	nI = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[91])))
	nJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(nJ)+76))
	if iS == 0 {
		goto dG
	}
	nK = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, j, iR, N)
	a = m.M
	iT = nK
dH:
	if 0 <= iT {
		goto dI
	}
	bJ = 356
	goto t
dG:
	nL = m.Env.PyObject_SetAttr(m, j, iR, N)
	a = m.M
	iT = nL
	goto dH
dI:
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iU {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iU + 1
dJ:
	cb = h
	cc = N
	cd = R
	a8 = b
	c0 = j
	c1 = d
	c2 = f
	c3 = O
	ce = g
	c4 = P
	cf = aU
	cg = aV
	ch = Q
	ci = j
	goto bA
bE:
	i3 = 99017
	goto bF
by:
	i7 = bK
	i8 = bL
	i9 = bM
	d0 = bN
	ja = bO
	jb = bP
	jc = bQ
	jd = bR
	je = bS
	jf = bT
	jg = 0
	jh = bV
	ji = bW
	goto am
}
func Fn9537(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, hj, b, hk, cy, hl, hm, hn, cz, cA, bi, A, cB, cC, cD, cE int32
	var cF, cG, bM, ho, hp, hq, hr, bN, cH, bO, cI, hs, bP, ht, bQ, hu int32
	var cJ, bR, cK, cL, bS, cM, cN, bT, g, aM, cO, cP, bU, hv, hw, ar int32
	var bj, aa, hx, hy, cQ, cR, hz, cS, cT, bV, aN, hA, hB, bW, bk, bX int32
	var bY, bl, bm, bZ, bn, b0, b1, hC, hD, cU, cV, bo, hE, bp, cW, cX int32
	var hF, cY, cZ, hG, b2, c0, hH, c1, hI, c2, c3, c4, b3, c5, hJ, hK int32
	var hL, c6, b4, hM, c7, c8, hN, c9, bq, hO, hP, da, aO, db, dc, dd int32
	var de, hQ, hR, df, hS, hT, hU, hV, dg, b5, hW, hX, hY, hZ, b6, h0 int32
	var h1, dh, di, h2, h3, n, b7, dj, h4, dk, h5, b8, f, h6, br, h7 int32
	var h8, h9, ia, as, dl, dm, dn, ib, ic, id, do, dp, ab, ie, ig, ac int32
	var dq, dr, ds, ih, ii, ij, dt, du, ad, ik, il, ae, dv, dw, dx, im int32
	var in, io, dy, dz, aP, B, ip, iq, af, dA, ir, is, it, dB, dC, iu int32
	var iv, C, dD, dE, dF, dG, iw, dH, ix, iy, dI, b9, dJ, dK, iz, iA int32
	var D, dL, dM, dN, dO, iB, dP, iC, iD, dQ, aQ, dR, dS, at, ca, iE int32
	var iF, E, iG, dT, iH, dU, iI, iJ, F, dV, dW, iK, iL, G, dX, dY int32
	var iM, iN, o, iO, dZ, iP, d0, iQ, iR, d1, d2, d3, d4, d5, iS, cb int32
	var iT, iU, iV, iW, iX, aR, iY, iZ, d6, i0, H, cc, i1, d7, au, d8 int32
	var d9, i2, i3, i4, ea, eb, ec, ed, aS, bs, i5, i6, I, ee, i7, ef int32
	var i8, eg, i9, ja, J, eh, ei, jb, jc, av, jd, je, aT, bt, ej, ek int32
	var el, em, en, eo, ep, eq, jf, er, jg, jh, ji, jj, jk, aU, aV, cd int32
	var jl, jm, jn, bu, es, et, eu, jo, jp, jq, jr, js, aw, bv, bw, jt int32
	var ju, K, jv, ev, jw, ew, jx, jy, ag, ex, ey, ax, jz, jA, jB, ez int32
	var eA, eB, eC, bx, jC, jD, jE, aW, L, jF, jG, ah, eD, jH, jI, jJ int32
	var eE, eF, jK, jL, N, eG, eH, eI, eJ, eK, jM, eL, jN, jO, eM, ce int32
	var eN, eO, jP, jQ, O, eP, eQ, eR, eS, jR, eT, jS, jT, eU, aX, eV int32
	var eW, ay, jU, jV, P, eX, jW, eY, jX, eZ, jY, jZ, Q, e0, e1, e2 int32
	var j0, j1, ai, e3, e4, j2, j3, p, e5, j4, e6, j5, e7, j6, j7, e8 int32
	var e9, fa, fb, fc, j8, cf, j9, ka, l, kb, kc, kd, aY, ke, kf, fd int32
	var kg, R, cg, kh, fe, az, ff, ki, kj, kk, fg, fh, fi, fj, by, bz int32
	var kl, km, S, kn, fk, ko, fl, kp, kq, aj, fm, fn, kr, ks, aZ, fo int32
	var bA, fp, fq, fr, fs, bB, ft, fu, ch, kt, ku, T, kv, kw, U, kx int32
	var fv, ky, fw, kz, kA, fx, fy, fz, fA, fB, fC, kB, fD, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, fE, fF, fG, fH, fI, fJ, fK, a0, q, kK, kL int32
	var kM, kN, kO, bC, fL, fM, fN, kP, kQ, kR, kS, kT, aA, bD, bE, kU int32
	var kV, V, kW, fO, kX, fP, kY, kZ, ak, fQ, fR, aB, k0, k1, k2, fS int32
	var fT, fU, fV, bF, k3, k4, k5, k6, k7, W, ci, cj, k8, fW, k9, fX int32
	var la, lb, al, fY, fZ, a1, f0, lc, ld, le, f1, f2, lf, lg, X, ck int32
	var lh, f3, li, f4, lj, lk, am, f5, f6, an, f7, ll, lm, ln, f8, f9 int32
	var bG, cl, lo, h, lp, lq, ao, cm, lr, ga, aC, gb, ls, lt, lu, gc int32
	var gd, ge, gf, gg, a2, lv, lw, lx, ly, ap, gh, lz, cn, gi, lA, lB int32
	var lC, gj, gk, a3, lD, lE, lF, lG, Y, gl, lH, lI, co, gm, cp, gn int32
	var lJ, lK, lL, gp, gq, aD, gr, cq, gs, lM, lN, lO, gt, gu, a4, lP int32
	var lQ, lR, lS, aq, gv, lT, cr, gw, lU, lV, lW, gx, gy, aE, gz, gA int32
	var lX, lY, lZ, gB, gC, l1, l2, l3, gD, c, d, e, gE, gF, gG, gH int32
	var cs, r, s, a5, a6, a7, gI, aF, aG, aH, aI, aJ, l4, l5, l6, gJ int32
	var t, u, gK, a8, a9, ba, bb, bc, bd, be, bf, bg, l7, l8, l9, Z int32
	var gL, gM, gN, gO, gP, ct, cu, gQ, gR, ma, mb, mc, cv, gS, gT, gU int32
	var bh, i, j, gV, gW, gX, bH, v, aK, w, x, aL, y, z, bI, gY int32
	var gZ, bJ, g0, g1, bK, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, md, he, me, mf, cw, hf, bL, mg, hg, hh, mh, mi, mj, mk, ml int32
	var mm, hi, cx int32
	_, _, _, _ = hs, lz, lH, lT
	k = 0
	hj = m.G0
	b = hj - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	hk = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[93])))
	if cy == k {
		goto aL
	}
	if cy == l0 {
		cx = k
		goto z
	}
	hl = m.G1
	hm = m.G6
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+97834)
	a = m.M
	cx = -1
z:
	m.G0 = b + 288
	return cx
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cz + 1
aM:
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[93]))) = l0
	bi = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[94]))) = bi
	A = 1
	if bi == 0 {
		bh = A
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cB + 1
aN:
	cC = m.G1
	cD = m.Env.PyImport_AddModuleRef(m, cC+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[95]))) = cD
	if cD == 0 {
		bh = A
		goto h
	}
	cE = m.G1
	cF = m.Env.PyImport_AddModuleRef(m, cE+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[96]))) = cF
	if cF == 0 {
		bh = A
		goto h
	}
	cG = 0
	bM = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[93])))
	hp = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[95])))
	hq = m.Env.PyObject_SetAttrString(m, ho, bM+79331, hp)
	a = m.M
	if hq < cG {
		i = cG
		j = A
		goto b
	}
	hr = m.G7
	bN = *(*int32)(unsafe.Add(a, uint32(hr)))
	if bN&-65536 == 51314688 {
		goto A
	}
	cH = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bN) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bN)>>(uint(cH)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bO + 71347
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO + 50919
	cI = b + 80
	hs = m.Env.PyOS_snprintf(m, cI, int32(200), bO+70480, b+cH)
	a = m.M
	bP = 0
	ht = m.Env.PyErr_WarnEx(m, bP, cI, int32(1))
	a = m.M
	if bP <= ht {
		goto A
	}
	gV = bP
	gW = 1
	gX = 0
aO:
	bH = 0
	v = gV
	aK = gW
	w = gX
	x = bH
	aL = bH
	y = bH
	z = bH
i:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bI == 0 {
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gY {
		goto o
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gZ
	if gZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bJ == 0 {
		goto p
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g0 {
		goto p
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g1
	if g1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
p:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bK == 0 {
		goto q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g2 {
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g3
	if g3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g4 {
		goto r
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g5
	if g5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g6 {
		goto s
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g7
	if g7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto t
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if v == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ha {
		goto u
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hb
	if hb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	hc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hc {
		goto v
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hd
	if hd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	md = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[93])))
	if he == 0 {
		goto aP
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[94])))
	if aL^1|base.B2i32(mf == 0) != 0 {
		bL = he
		goto aQ
	}
	cw = m.G1
	Fn9548(m, cw+71342, aK, cw+3632)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[93])))
	if hf == 0 {
		goto e
	}
	bL = hf
aQ:
	mg = m.G1
	*(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[93]))) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hg {
		goto e
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hh
	if hh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
e:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[93])))
	if mm != 0 {
		goto aR
	}
	hi = -1
aS:
	cx = hi
	goto z
b:
	gV = i
	gW = j
	gX = 0
	goto aO
h:
	i = 0
	j = bh
	goto b
A:
	bQ = 0
	hu = m.G1
	cJ = m.Env.PyTuple_New(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[97]))) = cJ
	if cJ == bQ {
		i = bQ
		j = A
		goto b
	}
	bR = 0
	cK = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, cK+99017, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[98]))) = cL
	if cL == bR {
		i = bR
		j = A
		goto b
	}
	bS = 0
	cM = m.G1
	cN = m.Env.PyUnicode_FromStringAndSize(m, cM+99017, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[99]))) = cN
	if cN == bS {
		i = bS
		j = A
		goto b
	}
	bT = 0
	g = m.Env.PyBytes_FromStringAndSize(m, bT, int32(1248))
	a = m.M
	if g == bT {
		i = bT
		j = A
		goto b
	}
	aM = g + 16
	cO = 0
	cP = cO
	bU = cO
aT:
	hv = m.G1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv+528080+bU))))
	ar = cP
	bj = hw | 65280
	aa = bU + 1
aU:
	if bj&1 == 0 {
		goto aV
	}
	hx = m.G1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx+528080+aa))))
	*(*uint8)(unsafe.Add(a, uint32(aM+ar))) = uint8(hy)
	cQ = 1
	bl = ar + cQ
	bm = aa + cQ
aW:
	if 1248 <= uint32(bl) {
		goto aX
	}
	if bj&512 == 0 {
		cP = bl
		bU = bm
		goto aT
	}
	ar = bl
	bj = int32(uint32(bj) >> 1)
	aa = bm
	goto aU
aX:
	if bm != 985 {
		goto aY
	}
	bZ = 0
	bn = bZ
	b0 = bZ
	b1 = bZ
aZ:
	hC = m.G1
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC+527776+bn))))
	cU = hD & 127
	cV = 0
	bo = m.Env.PyUnicode_DecodeUTF8(m, aM+b0, cU, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	if bo == cV {
		bp = bo
		goto B
	}
	if uint32(b1) < 15 {
		bp = bo
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bp = hE
B:
	if bp != 0 {
		goto a0
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	i = 0
	j = 1
	goto b
aV:
	cR = aa + 2
	hz = m.G1
	cS = hz + 528080 + aa
	cT = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	bV = cT & 255
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cS+1))))
	if cT <= -1 {
		goto a1
	}
	bW = cR
	bk = aN
	bX = bV
D:
	bY = bk + 3
	if bY == 0 {
		goto a2
	}
	base.MemoryCopy(m, aM+ar, aM+(ar-(bX+bk))+-3, bY)
a2:
	bl = bY + ar
	bm = bW
	goto aW
a1:
	if !(base.I32_extend8_s(aN) < 0) {
		bW = cR
		bk = aN & 31
		bX = aN<<2&384 + bV
		goto D
	}
	hA = m.G1
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA+528080+aa+2))))
	bW = aa + 3
	bk = hB
	bX = aN<<7&16256 + bV
	goto D
E:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = 0
	j = gU
	goto b
aY:
	ma = m.G1
	mb = m.G6
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	m.Env.PyErr_SetString(m, mc, ma+69012)
	a = m.M
	cv = 1
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gS {
		i = 0
		j = cv
		goto b
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gT
	if gT != 0 {
		i = 0
		j = cv
		goto b
	}
	gU = cv
	goto E
a3:
	hG = m.G1
	b2 = aM + cY
	c0 = m.Env.PyBytes_FromStringAndSize(m, b2, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[100]))) = c0
	if c0 == 0 {
		goto w
	}
	hH = m.G1
	c1 = m.Env.PyBytes_FromStringAndSize(m, b2+32, int32(270))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[101]))) = c1
	if c1 == 0 {
		goto w
	}
	hI = m.G1
	c2 = m.Env.PyBytes_FromStringAndSize(m, b2+302, int32(87))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[102]))) = c2
	if c2 == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		goto F
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	b3 = 112
a4:
	c5 = 1
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+976068+b3)))
	hL = m.Env.PyObject_Hash(m, hK)
	a = m.M
	if hL == -1 {
		bh = c5
		goto h
	}
	c6 = b3 + 4
	if c6 != 416 {
		b3 = c6
		goto a4
	}
	b4 = 0
	hM = m.G1
	c7 = m.Env.PyLong_FromLong(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[103]))) = c7
	if c7 == b4 {
		i = b4
		j = c5
		goto b
	}
	c8 = 1
	hN = m.G1
	c9 = m.Env.PyLong_FromLong(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[104]))) = c9
	if c9 == 0 {
		bh = c8
		goto h
	}
	bq = 0
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO != 0 {
		Z = bq
		goto f
	}
	hP = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = hP
	da = 1
	aO = m.Env.PyTuple_Pack(m, da, b)
	a = m.M
	if aO == 0 {
		goto a5
	}
	db = m.G1
	dc = Fn9538(m, 0, db+834768, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[105]))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dd {
		df = dc
		goto a6
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = de
	if de != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a7:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[105])))
	df = hR
a6:
	if df != 0 {
		goto a8
	}
a5:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS != 0 {
		gL = bq
		gM = da
		goto G
	}
a8:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT != 0 {
		Z = bq
		goto f
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[106])))
	if hV == 0 {
		goto H
	}
	dg = 0
	b5 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[93])))
	hX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[107])))
	hY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[108])))
	hZ = m.Env.PyObject_SetAttr(m, hW, hX, hY)
	a = m.M
	if dg <= hZ {
		goto H
	}
	gN = 0
	gO = 1
	gP = dg
a9:
	ct = 0
	v = gN
	aK = gO
	w = gP
	x = ct
	aL = 1
	y = ct
	z = ct
	goto i
a0:
	hF = m.G1
	*(*int32)(unsafe.Add(a, uint32(hF+976068+bn+112))) = bp
	cY = b0 + cU
	cZ = b1 + 1
	if cZ != 73 {
		bn = bn + 4
		b0 = cY
		b1 = cZ
		goto aZ
	}
	goto a3
w:
	cu = 1
	gQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gQ {
		i = 0
		j = cu
		goto b
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gR
	if gR != 0 {
		i = 0
		j = cu
		goto b
	}
	gU = cu
	goto E
G:
	gN = gL
	gO = gM
	gP = 0
	goto a9
f:
	gL = Z
	gM = 1
	goto G
H:
	b6 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b6 == 0 {
		Z = bq
		goto f
	}
	h0 = m.G1
	h1 = m.Env.PyDict_GetItemString(m, b6, h0+71347)
	a = m.M
	if h1 != 0 {
		goto ba
	}
	dh = 0
	di = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[93])))
	h3 = m.Env.PyDict_SetItemString(m, b6, di+71347, h2)
	a = m.M
	if h3 < dh {
		Z = dh
		goto f
	}
ba:
	n = m.G1
	b7 = m.G23
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112]))) = n + 976468
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113]))) = n + 976432
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114]))) = n + 976392
	dj = 0
	h4 = Fn9539(m)
	a = m.M
	if h4 < dj {
		Z = dj
		goto f
	}
	dk = 0
	h5 = Fn9540(m)
	a = m.M
	if h5 < dk {
		Z = dk
		goto f
	}
	b8 = 0
	f = 1
	h6 = Fn9541(m)
	a = m.M
	if b8 <= h6 {
		goto bb
	}
	gE = b8
	gF = 1
	gG = 0
	gH = f
bc:
	cs = 0
	v = gE
	aK = gF
	w = gG
	x = cs
	aL = gH
	y = cs
	z = cs
	goto i
j:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9552(m, aP, l7, l8, l9)
	a = m.M
	v = bc
	aK = bd
	w = 0
	x = be
	aL = f
	y = bf
	z = bg
	goto i
k:
	bc = a8
	bd = a9
	be = ba
	bf = 0
	bg = bb
	goto j
c:
	gK = 0
	a8 = t
	a9 = u
	ba = gK
	bb = gK
	goto k
I:
	t = 0
	u = gJ
	goto c
g:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9552(m, aW, l4, l5, l6)
	a = m.M
	v = aF
	aK = aG
	w = aH
	x = aI
	aL = f
	y = aJ
	z = 0
	goto i
l:
	gI = 0
	aF = a5
	aG = a6
	aH = a7
	aI = gI
	aJ = gI
	goto g
d:
	a5 = r
	a6 = s
	a7 = 0
	goto l
bb:
	br = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ia
	as = Fn9542(m, b+80, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	dl = 2
	if as == 0 {
		c = b8
		d = dl
		e = f
		goto a
	}
	dm = 0
	dn = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[94])))
	ic = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[119])))
	id = m.Env.PyDict_SetItem(m, ib, ic, as)
	a = m.M
	if id < dm {
		c = dm
		d = dl
		e = f
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
J:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[120])))
	ac = Fn9543(m, ig, ab, ab, ab, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	dq = 12
	if ac == ab {
		c = ab
		d = dq
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	dr = 0
	ds = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[94])))
	ii = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[120])))
	ij = m.Env.PyDict_SetItem(m, ih, ii, ac)
	a = m.M
	if ij < dr {
		c = dr
		d = dq
		e = f
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		goto K
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = du
	if du != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[121])))
	ae = Fn9543(m, il, ad, ad, ad, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	dv = 13
	if ae == ad {
		c = ad
		d = dv
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	dw = 0
	dx = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[94])))
	in = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[121])))
	io = m.Env.PyDict_SetItem(m, im, in, ae)
	a = m.M
	if io < dw {
		c = dw
		d = dv
		e = f
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9544(m, aP, b+76, b+68, b+64)
	a = m.M
	B = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[122])))
	af = Fn9543(m, iq, B, B, B, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	if af == B {
		goto M
	}
	dA = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[94])))
	is = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[123])))
	it = m.Env.PyDict_SetItem(m, ir, is, af)
	a = m.M
	if it < 0 {
		goto M
	}
	dB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dB {
		goto N
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dC
	if dC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[123])))
	C = Fn9545(m, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	dD = 23
	if C == 0 {
		gJ = dD
		goto I
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[124])))
	dG = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[107])))
	iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(iw)+76))
	if dH == 0 {
		goto bd
	}
	ix = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, C, dG, dF)
	a = m.M
	dI = ix
be:
	b9 = 0
	if dI < b9 {
		t = b9
		u = dD
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto O
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[123])))
	D = Fn9545(m, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	dL = 24
	if D == 0 {
		t = b9
		u = dL
		goto c
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[125])))
	dO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[126])))
	iB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if dP == 0 {
		goto bf
	}
	iC = m.T0[dP].(func(*base.Module, int32, int32, int32) int32)(m, D, dO, dN)
	a = m.M
	dQ = iC
bg:
	aQ = 0
	if dQ < aQ {
		bc = aQ
		bd = dL
		be = aQ
		bf = aQ
		bg = aQ
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto P
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dS
	if dS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9544(m, at, b+60, b+56, b+52)
	a = m.M
	ca = 0
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[127])))
	E = Fn9545(m, iF)
	a = m.M
	if E == ca {
		aU = ca
		aV = ca
		goto n
	}
	iG = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[128])))
	iH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dU == 0 {
		goto bh
	}
	iI = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, E, dT)
	a = m.M
	F = iI
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	if F != 0 {
		goto bj
	}
	aU = 0
	aV = E
n:
	Fn9536(m, aV)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn9536(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd
	jl = m.G9
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = Fn9547(m, at, jm)
	a = m.M
	if jn == cd {
		goto bk
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at)+88))
	es = 0
	*(*int32)(unsafe.Add(a, uint32(at)+88)) = es
	if bu == es {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
x:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9552(m, at, jo, jp, jq)
	a = m.M
bl:
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[123])))
	aw = Fn9545(m, js)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	bv = 31
	bw = 0
	if aw == bw {
		t = bw
		u = bv
		goto c
	}
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[121])))
	K = Fn9545(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if K == 0 {
		t = bw
		u = bv
		goto c
	}
	jv = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[129])))
	jw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if ew == 0 {
		goto bm
	}
	jx = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, K, ev)
	a = m.M
	ag = jx
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	if ag == 0 {
		t = bw
		u = bv
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto Q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[124])))
	jB = m.Env.PyObject_SetItem(m, ag, jA, aw)
	a = m.M
	if jB < ax {
		bc = ax
		bd = bv
		be = ax
		bf = ax
		bg = ax
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	jC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9536(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	jD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9536(m, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	jE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9536(m, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
bo:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9544(m, aW, b+64, b+68, b+76)
	a = m.M
	L = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[130])))
	ah = Fn9543(m, jG, L, L, L, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == L {
		goto T
	}
	eD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[94])))
	jI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[131])))
	jJ = m.Env.PyDict_SetItem(m, jH, jI, ah)
	a = m.M
	if jJ < 0 {
		goto T
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eE {
		goto U
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eF
	if eF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[131])))
	N = Fn9545(m, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	eG = 40
	if N != 0 {
		goto bp
	}
	eH = 0
	a5 = eH
	a6 = eG
	a7 = eH
	goto l
a:
	gE = c
	gF = d
	gG = 0
	gH = e
	goto bc
bq:
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9552(m, ay, l1, l2, l3)
	a = m.M
	gD = 0
	a5 = gD
	a6 = 43
	a7 = gD
	goto l
V:
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[131])))
	W = Fn9545(m, k7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	ci = 51
	cj = 0
	if W == cj {
		c = cj
		d = ci
		e = f
		goto a
	}
	k8 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[132])))
	k9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fX == 0 {
		goto br
	}
	la = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, W, fW)
	a = m.M
	al = la
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	if al == 0 {
		c = cj
		d = ci
		e = f
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fY {
		goto W
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fZ
	if fZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	f0 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[94])))
	ld = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[132])))
	le = m.Env.PyDict_SetItem(m, lc, ld, al)
	a = m.M
	if le < a1 {
		c = a1
		d = ci
		e = f
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f1 {
		goto X
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f2
	if f2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[131])))
	X = Fn9545(m, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	ck = 52
	if X == 0 {
		c = a1
		d = ck
		e = f
		goto a
	}
	lh = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[133])))
	li = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if f4 == 0 {
		goto bt
	}
	lj = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, X, f3)
	a = m.M
	am = lj
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	if am == 0 {
		c = a1
		d = ck
		e = f
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f5 {
		goto Y
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f6
	if f6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	f7 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[94])))
	lm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[133])))
	ln = m.Env.PyDict_SetItem(m, ll, lm, am)
	a = m.M
	if ln < an {
		v = an
		aK = ck
		w = an
		x = an
		aL = f
		y = an
		z = an
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f8 {
		goto Z
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f9
	if f9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	cl = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lo
	h = 1
	lp = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[123])))
	lq = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[134])))
	ao = Fn9543(m, lp, b+80, h, lq, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	cm = 60
	if ao == bG {
		c = bG
		d = cm
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	lr = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[115])))
	aC = Fn9550(m, ao, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	if aC == 0 {
		c = bG
		d = cm
		e = h
		goto a
	}
	gb = 0
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[94])))
	lu = m.Env.PyDict_SetItem(m, lt, ga, aC)
	a = m.M
	if lu < gb {
		c = gb
		d = cm
		e = h
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gc {
		goto aa
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gd
	if gd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gf {
		goto ab
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gg
	if gg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	a2 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[117])))
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[125])))
	lx = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[94])))
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[135])))
	ap = Fn9553(m, a2+834720, lv, lw, lx, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	gh = 63
	if ap == 0 {
		c = ge
		d = gh
		e = h
		goto a
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	cn = 0
	gi = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[94])))
	lB = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[117])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, ap)
	a = m.M
	if lC < cn {
		c = cn
		d = gh
		e = h
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gj {
		goto ac
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gk
	if gk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ac:
	a3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[116])))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[125])))
	lF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[94])))
	lG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[136])))
	Y = Fn9553(m, a3+834736, lD, lE, lF, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	gl = 71
	if Y == 0 {
		c = cn
		d = gl
		e = h
		goto a
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	lI = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = co
	gm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gm + 1
bv:
	cp = 0
	gn = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[94])))
	lK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[116])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, Y)
	a = m.M
	if lL < cp {
		c = cp
		d = gl
		e = h
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gp {
		goto ad
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gq
	if gq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ad:
	aD = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	gr = 91
	if aD == 0 {
		c = cp
		d = gr
		e = h
		goto a
	}
	cq = 0
	gs = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[94])))
	lN = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[138])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, aD)
	a = m.M
	if lO < cq {
		c = cq
		d = gr
		e = h
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ae:
	a4 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[118])))
	lQ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[125])))
	lR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[94])))
	lS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[139])))
	aq = Fn9553(m, a4+834752, lP, lQ, lR, lS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	gv = 94
	if aq == 0 {
		c = cq
		d = gv
		e = h
		goto a
	}
	lT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	cr = 0
	gw = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[94])))
	lV = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[118])))
	lW = m.Env.PyDict_SetItem(m, lU, lV, aq)
	a = m.M
	if lW < cr {
		c = cr
		d = gv
		e = h
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gx {
		goto af
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gy
	if gy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
af:
	aE = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE == 0 {
		Z = cr
		goto f
	}
	gz = 0
	gA = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[94])))
	lY = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[140])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aE)
	a = m.M
	if lZ < gz {
		Z = gz
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto e
ag:
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[131])))
	aA = Fn9545(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	bD = 48
	bE = 0
	if aA == bE {
		r = bE
		s = bD
		goto d
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[121])))
	V = Fn9545(m, kV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	if V == 0 {
		r = bE
		s = bD
		goto d
	}
	kW = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[129])))
	kX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fP == 0 {
		goto bw
	}
	kY = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, V, fO)
	a = m.M
	ak = kY
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	if ak == 0 {
		r = bE
		s = bD
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fQ {
		goto ah
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fR
	if fR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[141])))
	k2 = m.Env.PyObject_SetItem(m, ak, k1, aA)
	a = m.M
	if k2 < aB {
		aF = aB
		aG = bD
		aH = aB
		aI = aB
		aJ = aB
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fS {
		goto ai
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fT
	if fT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fU {
		goto aj
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fV
	if fV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aj:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9536(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9536(m, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9536(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	goto V
m:
	Fn9536(m, a0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	Fn9536(m, q)
	a = m.M
	Fn9536(m, q)
	a = m.M
	Fn9536(m, q)
	a = m.M
	Fn9536(m, q)
	a = m.M
	Fn9536(m, q)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9536(m, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	kL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9536(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	kM = m.G9
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = Fn9547(m, ay, kN)
	a = m.M
	if kO == q {
		goto bq
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = fL
	if bC == fL {
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fM {
		goto y
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fN
	if fN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9552(m, ay, kP, kQ, kR)
	a = m.M
	goto ag
ak:
	aF = fH
	aG = fI
	aH = fJ
	aI = 0
	aJ = fK
	goto g
al:
	fH = fE
	fI = fF
	fJ = 0
	fK = fG
	goto ak
bk:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9552(m, at, kH, kI, kJ)
	a = m.M
	t = 0
	u = 26
	goto c
M:
	Fn9536(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iV = m.G3
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = Fn9547(m, aP, iW)
	a = m.M
	if iX != 0 {
		goto by
	}
	t = B
	u = 16
	goto c
bd:
	iy = m.Env.PyObject_SetAttr(m, C, dG, dF)
	a = m.M
	dI = iy
	goto be
bf:
	iD = m.Env.PyObject_SetAttr(m, D, dO, dN)
	a = m.M
	dQ = iD
	goto bg
bh:
	iJ = m.Env.PyObject_GetAttr(m, E, dT)
	a = m.M
	F = iJ
	goto bi
bj:
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto am
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dW
	if dW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[142])))
	G = Fn9546(m, F, iL)
	a = m.M
	if G == 0 {
		aU = F
		aV = 0
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[123])))
	o = Fn9545(m, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	if o == 0 {
		aU = 0
		aV = G
		goto n
	}
	iO = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[127])))
	iP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(iP)+76))
	if d0 == 0 {
		goto bz
	}
	iQ = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, o, dZ, G)
	a = m.M
	d1 = iQ
bA:
	if d1 < 0 {
		aU = o
		aV = G
		goto n
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d4 {
		goto ap
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d5
	if d5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9536(m, iS)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	iT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9536(m, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	iU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9536(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	goto bl
bz:
	iR = m.Env.PyObject_SetAttr(m, o, dZ, G)
	a = m.M
	d1 = iR
	goto bA
by:
	aR = m.G1
	Fn9548(m, aR+71347, 16, aR+3632)
	a = m.M
	Fn9549(m, aP, b+48, b+44, b+72)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[143])))
	d6 = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[144])))
	H = Fn9543(m, iZ, b+80, d6, i0, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	cc = 18
	if H == 0 {
		t = B
		u = cc
		goto c
	}
	i1 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[123])))
	au = Fn9550(m, H, d7)
	a = m.M
	if au == 0 {
		d8 = 0
		bc = B
		bd = cc
		be = d8
		bf = H
		bg = d8
		goto j
	}
	d9 = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[94])))
	i4 = m.Env.PyDict_SetItem(m, i3, d7, au)
	a = m.M
	if !(d9 <= i4) {
		bc = d9
		bd = cc
		be = 0
		bf = H
		bg = au
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aq:
	ec = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	aS = 19
	bs = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[123])))
	I = Fn9545(m, i6)
	a = m.M
	if I == 0 {
		ee = 0
		a8 = ee
		a9 = aS
		ba = ee
		bb = bs
		goto k
	}
	i7 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[145])))
	i8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if eg == 0 {
		goto bB
	}
	i9 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, I, ef)
	a = m.M
	J = i9
bC:
	if J != 0 {
		goto bD
	}
	a8 = 0
	a9 = aS
	ba = I
	bb = bs
	goto k
bB:
	ja = m.Env.PyObject_GetAttr(m, I, ef)
	a = m.M
	J = ja
	goto bC
bD:
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[121])))
	av = Fn9545(m, jc)
	a = m.M
	if av == 0 {
		a8 = J
		a9 = aS
		ba = 0
		bb = bs
		goto k
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[120])))
	aT = Fn9545(m, je)
	a = m.M
	if aT == 0 {
		a8 = J
		a9 = aS
		ba = av
		bb = bs
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	bt = Fn9551(m, J, b+84, -2147483646)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	el = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
au:
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	if bt == 0 {
		gJ = aS
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aw:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9536(m, jf)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	jg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9536(m, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = er
	jh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9536(m, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9552(m, aP, ji, jj, jk)
	a = m.M
	goto bo
bm:
	jy = m.Env.PyObject_GetAttr(m, K, ev)
	a = m.M
	ag = jy
	goto bn
T:
	l = 0
	Fn9536(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	Fn9536(m, l)
	a = m.M
	Fn9536(m, l)
	a = m.M
	Fn9536(m, l)
	a = m.M
	Fn9536(m, l)
	a = m.M
	Fn9536(m, l)
	a = m.M
	Fn9536(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	Fn9536(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	kb = m.G3
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = Fn9547(m, aW, kc)
	a = m.M
	if kd != 0 {
		goto bE
	}
	a5 = L
	a6 = 34
	a7 = 0
	goto l
bp:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[141])))
	eK = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[107])))
	jM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if eL == 0 {
		goto bF
	}
	jN = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, N, eK, eJ)
	a = m.M
	eM = jN
bG:
	ce = 0
	if eM < ce {
		r = ce
		s = eG
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[131])))
	O = Fn9545(m, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	eP = 41
	if O == 0 {
		r = ce
		s = eP
		goto d
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[125])))
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[126])))
	jR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jR)+76))
	if eT == 0 {
		goto bH
	}
	jS = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, O, eS, eR)
	a = m.M
	eU = jS
bI:
	aX = 0
	if eU < aX {
		aF = aX
		aG = eP
		aH = aX
		aI = aX
		aJ = aX
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eV {
		goto ay
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9544(m, ay, b+52, b+56, b+60)
	a = m.M
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[127])))
	P = Fn9545(m, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	eX = 0
	if P == eX {
		a0 = eX
		goto m
	}
	jW = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[128])))
	jX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if eZ == 0 {
		goto bJ
	}
	jY = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, P, eY)
	a = m.M
	Q = jY
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	e0 = 0
	if Q == e0 {
		a0 = e0
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[146])))
	ai = Fn9546(m, Q, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ai != 0 {
		goto bL
	}
	a0 = Q
	goto m
bF:
	jO = m.Env.PyObject_SetAttr(m, N, eK, eJ)
	a = m.M
	eM = jO
	goto bG
bH:
	jT = m.Env.PyObject_SetAttr(m, O, eS, eR)
	a = m.M
	eU = jT
	goto bI
bJ:
	jZ = m.Env.PyObject_GetAttr(m, P, eY)
	a = m.M
	Q = jZ
	goto bK
bL:
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto aA
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[131])))
	p = Fn9545(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	e5 = 0
	if p == e5 {
		a0 = e5
		goto m
	}
	j4 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[127])))
	j5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if e7 == 0 {
		goto bM
	}
	j6 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, p, e6, ai)
	a = m.M
	e8 = j6
bN:
	if 0 <= e8 {
		goto bO
	}
	a0 = p
	goto m
bM:
	j7 = m.Env.PyObject_SetAttr(m, p, e6, ai)
	a = m.M
	e8 = j7
	goto bN
bO:
	e9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fb {
		goto aC
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fc
	if fc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aC:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9536(m, j8)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9536(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	ka = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9536(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	goto ag
bE:
	aY = m.G1
	Fn9548(m, aY+71347, 34, aY+3632)
	a = m.M
	Fn9549(m, aW, b+44, b+48, b+72)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[143])))
	fd = 1
	kg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[144])))
	R = Fn9543(m, kf, b+80, fd, kg, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	cg = 36
	if R == 0 {
		r = L
		s = cg
		goto d
	}
	kh = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[131])))
	az = Fn9550(m, R, fe)
	a = m.M
	if az == 0 {
		fE = L
		fF = cg
		fG = R
		goto al
	}
	ff = 0
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[94])))
	kk = m.Env.PyDict_SetItem(m, kj, fe, az)
	a = m.M
	if !(ff <= kk) {
		fH = az
		fI = cg
		fJ = ff
		fK = R
		goto ak
	}
	fg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fg {
		goto aD
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fh
	if fh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aD:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto aE
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	by = 37
	bz = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[131])))
	S = Fn9545(m, km)
	a = m.M
	if S == bz {
		r = bz
		s = by
		goto d
	}
	kn = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[147])))
	ko = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if fl == 0 {
		goto bP
	}
	kp = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, S, fk)
	a = m.M
	aj = kp
bQ:
	if aj == 0 {
		a5 = bz
		a6 = by
		a7 = S
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fm {
		goto aF
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fn
	if fn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[123])))
	aZ = Fn9545(m, ks)
	a = m.M
	if aZ != 0 {
		goto bR
	}
	fo = 0
	aF = bz
	aG = by
	aH = fo
	aI = aj
	aJ = fo
	goto g
bP:
	kq = m.Env.PyObject_GetAttr(m, S, fk)
	a = m.M
	aj = kq
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	bA = Fn9551(m, aj, b+84, -2147483647)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fp {
		goto aG
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fq
	if fq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aG:
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fr {
		goto aH
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs
	if fs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	bB = 0
	if bA == bB {
		r = bB
		s = by
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ft {
		goto aI
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fu
	if fu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aI:
	ch = 38
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[131])))
	T = Fn9545(m, ku)
	a = m.M
	if T == 0 {
		r = bB
		s = ch
		goto d
	}
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[123])))
	U = Fn9545(m, kw)
	a = m.M
	if U == 0 {
		fE = bB
		fF = ch
		fG = T
		goto al
	}
	kx = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[131])))
	ky = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(ky)+76))
	if fw == 0 {
		goto bS
	}
	kz = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, U, fv, T)
	a = m.M
	fx = kz
bT:
	fy = 0
	if fy <= fx {
		goto bU
	}
	aF = fy
	aG = ch
	aH = 0
	aI = U
	aJ = T
	goto g
bS:
	kA = m.Env.PyObject_SetAttr(m, U, fv, T)
	a = m.M
	fx = kA
	goto bT
bU:
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fB {
		goto aK
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fC
	if fC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aK:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9536(m, kB)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fD
	kC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9536(m, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fD
	kD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9536(m, kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9552(m, aW, kE, kF, kG)
	a = m.M
	goto V
bw:
	kZ = m.Env.PyObject_GetAttr(m, V, fO)
	a = m.M
	ak = kZ
	goto bx
br:
	lb = m.Env.PyObject_GetAttr(m, W, fW)
	a = m.M
	al = lb
	goto bs
bt:
	lk = m.Env.PyObject_GetAttr(m, X, f3)
	a = m.M
	am = lk
	goto bu
aP:
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh != 0 {
		goto e
	}
	mi = m.G1
	mj = m.G3
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	m.Env.PyErr_SetString(m, mk, mi+71342)
	a = m.M
	goto e
aR:
	hi = 0
	goto aS
}
func Fn11123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, iC, b, iD, cb, cc, de, iE, iF, al, bq, iG, iH, iI, br, df int32
	var am, a3, an, bs, iJ, iK, iL, dg, dh, di, e, cd, g, ce, dj, iM int32
	var iN, dk, dl, bt, dm, iO, dn, do, d, dp, cf, cg, f, q, iP, iQ int32
	var dq, iR, ch, dr, ci, ds, dt, cj, bu, ck, du, iS, iT, iU, dv, dw int32
	var aM, dx, l, dy, dz, dA, iV, dB, dC, bv, iW, dD, iX, cl, iY, a4 int32
	var dE, dF, iZ, i0, i1, dG, K, i2, i3, cm, cn, dH, dI, dJ, dK, aN int32
	var a5, dL, dM, i4, dN, dO, dP, dQ, ao, co, C, dR, i5, i6, dS, dT int32
	var dU, bw, i7, dV, dW, i8, cp, bx, by, bz, dX, bA, a6, n, dY, o int32
	var L, p, i9, ja, dZ, jb, cq, d0, cr, d1, cs, d2, bB, ct, d3, jc int32
	var jd, je, d4, d5, r, bC, d6, jf, jg, d7, d8, cu, d9, jh, ea, cv int32
	var eb, ec, a7, ji, jj, jk, jl, cw, ed, ee, jm, jn, jo, bD, ef, cx int32
	var eg, cy, eh, ei, u, ej, ek, cz, jp, cA, ap, el, em, en, eo, jq int32
	var jr, js, ep, eq, N, er, es, aO, et, eu, ev, ew, jt, cB, ju, a8 int32
	var ex, ey, jv, jw, jx, ez, O, jy, jz, bE, cC, eA, eB, eC, eD, eE int32
	var a9, eF, eG, jA, bF, eH, eI, eJ, eK, eL, ba, jB, eM, eN, eO, eP int32
	var jC, jD, jE, aP, aQ, eQ, eR, jF, cD, jG, bb, eS, eT, jH, jI, jJ int32
	var eU, D, cE, eV, jK, jL, bG, cF, eW, eX, eY, eZ, bc, e0, e1, e2 int32
	var e3, bH, e4, e5, cG, e6, e7, e8, e9, fa, fb, fc, c, E, fd, fe int32
	var ff, jM, cH, jN, bd, fg, fh, jO, jP, jQ, cI, be, cJ, fi, fj, fk int32
	var fl, fm, jR, P, fn, jS, fo, jT, fp, jU, jV, aa, cK, cL, fq, fr int32
	var jW, fs, jX, ft, jY, jZ, aq, fu, fv, fw, fx, fy, fz, j0, bf, fA int32
	var fB, j1, j2, cM, aR, bI, j3, j4, j5, fC, v, fD, fE, fF, j6, bJ int32
	var fG, j7, fH, ar, j8, bg, j9, ka, kb, cN, kc, kd, fI, ke, fJ, kf int32
	var kg, as, cO, kh, fK, ki, fL, kj, kk, at, bK, fM, fN, fO, fP, fQ int32
	var fR, fS, kl, Q, fT, km, fU, kn, fV, ko, kp, au, cP, fW, fX, kq int32
	var fY, kr, fZ, ks, kt, av, f0, f1, f2, f3, f4, f5, f6, ab, ku, bh int32
	var bL, kv, kw, kx, f7, w, f8, f9, ga, ky, bM, gb, kz, gc, aw, kA int32
	var bN, kB, kC, kD, gd, ac, ge, gf, gg, kE, kF, gh, kG, kH, gi, gj int32
	var gk, gl, gm, aS, gn, gp, gq, gr, gs, cQ, kI, kJ, aT, gt, gu, gv int32
	var bi, gw, gx, gy, gz, bj, kK, cR, ax, kL, gA, cS, gB, cT, gC, kM int32
	var ay, az, aA, kN, gD, kO, gE, kP, kQ, F, gF, bO, gG, kR, kS, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, kT, bP, kU, kV, kW, cU, gQ, kX int32
	var gR, kY, kZ, aB, gS, k0, gT, gU, k1, cV, k2, k3, gV, k4, R, gW int32
	var k5, gX, k6, gY, k7, k8, aC, cW, cX, gZ, g0, k9, g1, la, g2, lb int32
	var lc, aD, g3, g4, g5, g6, g7, g8, ld, bk, g9, ha, le, hb, lf, bl int32
	var lg, lh, li, cY, lj, aE, cZ, bQ, hc, hd, he, lk, bR, hf, ll, hg int32
	var ad, lm, bS, ln, lo, lp, hh, ae, hi, hj, hk, lq, lr, hl, hm, ls int32
	var lt, hn, ho, hp, hq, hr, bm, hs, ht, hu, hv, hw, lu, lv, aU, hx int32
	var hy, bn, hz, hA, hB, hC, hD, hE, hF, hG, c0, c1, c2, c3, c4, c5 int32
	var c6, hH, aF, hI, hJ, hK, lw, lx, hL, ly, lz, hM, hN, hO, hP, hQ int32
	var aV, hR, hS, hT, hU, hV, c7, lA, lB, aW, hW, hX, hY, bo, hZ, h0 int32
	var h1, h2, c8, c9, da, G, H, I, h3, aX, aY, aZ, h4, a0, a1, a2 int32
	var h5, h, i, j, k, db, S, T, U, V, W, X, Y, Z, h6, h7 int32
	var bT, bU, bV, bW, bX, bY, bZ, h8, h9, ia, b0, af, ag, ah, ai, aj int32
	var ak, ib, x, y, z, J, A, B, s, t, b1, ic, id, ie, ig, ih int32
	var ii, b2, ij, ik, b3, il, im, in, dc, b4, b5, b6, b7, b8, b9, io int32
	var ip, aG, aH, aI, aJ, aK, aL, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, ca, iA, iB, bp int32
	var lC int64
	_, _, _, _, _ = iI, iL, jl, jo, jE
	dd = 0
	iC = m.G0
	b = iC - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	iD = m.G1
	lC = *(*int64)(unsafe.Add(a, uint32(iD)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lC
	if l3 == dd {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb < 0 {
		goto f
	}
	if cb == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs + 22693
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs + 99017
	iJ = m.G26
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bs+98397, b+48)
	a = m.M
f:
	h8 = m.G1
	Fn10864(m, h8+22683, 301, h8+1359)
	a = m.M
	bp = 0
j:
	m.G0 = b + 144
	return bp
k:
	if aJ == 0 {
		goto o
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iq {
		goto o
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ir
	if ir != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
o:
	if aK == 0 {
		goto p
	}
	is = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < is {
		goto p
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = it
	if it != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	if aI == 0 {
		goto q
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iu {
		goto q
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iv
	if iv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	if aG == 0 {
		goto r
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iw {
		goto r
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ix
	if ix != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	if aL == 0 {
		goto s
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iy {
		goto s
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iz
	if iz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
s:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ca == 0 {
		bp = aH
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iA {
		bp = aH
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iB
	if iB != 0 {
		bp = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	bp = aH
	goto j
P:
	io = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < io {
		aG = b4
		aH = b5
		aI = b6
		aJ = b7
		aK = b8
		aL = b9
		goto k
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ip
	if ip != 0 {
		aG = b4
		aH = b5
		aI = b6
		aJ = b7
		aK = b8
		aL = b9
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aG = b4
	aH = b5
	aI = b6
	aJ = b7
	aK = b8
	aL = b9
	goto k
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b1 == 0 {
		goto t
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ic {
		goto t
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = id
	if id != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ie {
		goto u
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ig
	if ig != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	ih = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ih {
		goto v
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ii
	if ii != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b2 == 0 {
		goto w
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ij {
		goto w
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ik
	if ik != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b3 == 0 {
		goto x
	}
	il = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < il {
		goto x
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = im
	if im != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	in = m.G1
	Fn10864(m, in+22683, J, in+1359)
	a = m.M
	dc = 0
	if an == dc {
		aG = x
		aH = dc
		aI = y
		aJ = z
		aK = A
		aL = B
		goto k
	}
	b4 = x
	b5 = dc
	b6 = y
	b7 = z
	b8 = A
	b9 = B
	goto P
e:
	ib = 0
	x = af
	y = ag
	z = ah
	J = ai
	A = aj
	B = ak
	s = ib
	t = ib
	goto b
Q:
	b0 = 0
	af = b0
	ag = b0
	ah = h9
	ai = ia
	aj = b0
	ak = b0
	goto e
bb:
	di = 0
	e = m.Env.PyList_New(m, di)
	a = m.M
	if e != 0 {
		goto bc
	}
	h9 = di
	ia = 320
	goto Q
bd:
	if al == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dg {
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dh
	if dh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	an = m.Env.PyList_New(m, a3)
	a = m.M
	if an != 0 {
		goto bb
	}
	h9 = a3
	ia = 319
	goto Q
N:
	if l2 != 1 {
		goto ba
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	df = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < df {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = df + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	am = br
	goto y
O:
	iE = m.G1
	iF = Fn11049(m, l3, l1+l2<<2, b+112, b+100, l2, cb, iE+22693)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if iF < 0 {
		goto bd
	}
	if l2 != 0 {
		am = al
		goto y
	}
	if al != 0 {
		am = al
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq + 22693
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bq + 99017
	iG = m.G26
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_Format(m, iH, bq+98397, b+80)
	a = m.M
	goto f
a9:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	de = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < de {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = de + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	goto O
bc:
	cd = 0
	g = m.Env.PyList_New(m, cd)
	a = m.M
	if g == 0 {
		ce = 0
		af = ce
		ag = cd
		ah = e
		ai = 321
		aj = ce
		ak = ce
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	iM = m.G22
	if dj == iM {
		goto bg
	}
	iN = m.G16
	if dj != iN {
		goto bh
	}
bg:
	dk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dk {
		dl = 0
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dk + 1
	dl = 0
bi:
	d = am
	dp = 0
	cf = dl
bj:
	cg = b + 116
	f = 0
	q = dp
d:
	if cf != 0 {
		goto bk
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G22
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iP != iQ {
		goto bl
	}
	if dq <= q {
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(iR+q<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dr < 1073741824 {
		dt = dr
		cj = ch
		goto R
	}
	bu = ch
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	c = bu
	E = q + 1
bm:
	if f == 0 {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ff = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[149])))
	cH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[150])))
	jN = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jM, cH, jN)
	a = m.M
	if bd == 0 {
		goto bn
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	be = bd
bp:
	cJ = 0
	fi = m.Env.PyObject_IsInstance(m, c, be)
	a = m.M
	if fi != -1 {
		goto bq
	}
	h = cJ
	i = c
	j = d
	k = 325
a:
	db = 0
	S = h
	T = i
	U = j
	V = e
	W = k
	X = db
	Y = db
	Z = db
g:
	h6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h6 {
		bT = S
		bU = T
		bV = V
		bW = W
		bX = X
		bY = Y
		bZ = Z
		goto A
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = h7
	if h7 != 0 {
		bT = S
		bU = T
		bV = V
		bW = W
		bX = X
		bY = Y
		bZ = Z
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	bT = S
	bU = T
	bV = V
	bW = W
	bX = X
	bY = Y
	bZ = Z
A:
	x = bT
	y = bU
	z = bV
	J = bW
	A = g
	B = bX
	s = bY
	t = bZ
	goto b
bh:
	bt = m.Env.PyObject_GetIter(m, am)
	a = m.M
	if bt == 0 {
		dm = 0
		af = dm
		ag = cd
		ah = e
		ai = 324
		aj = g
		ak = dm
		goto e
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(iO)+112))
	if dn != 0 {
		d = bt
		dp = -1
		cf = dn
		goto bj
	}
	do = 0
	h = do
	i = do
	j = bt
	k = 324
	goto a
h:
	h5 = 0
	S = a0
	T = c
	U = d
	V = e
	W = a1
	X = h5
	Y = a2
	Z = h5
	goto g
i:
	h4 = 0
	S = aX
	T = c
	U = d
	V = e
	W = aY
	X = h4
	Y = h4
	Z = aZ
	goto g
c:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = h3
	aX = h3
	aY = H
	aZ = I
	goto i
B:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	G = c9
	H = da
	I = 0
	goto c
T:
	hI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hI {
		goto U
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hJ
	if hJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
U:
	hK = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	hL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	ly = *(*int32)(unsafe.Add(a, uint32(v)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	hN = 25
	hO = 31
	hP = 2
	hQ = 7
	aV = Fn11093(m, b+112, 4, ly+lz+33, hM<<(uint(hN)%32)>>(uint(hO)%32)+int32(uint32(hM)>>(uint(hP)%32))&hQ|(hL<<(uint(hN)%32)>>(uint(hO)%32)+int32(uint32(hL)>>(uint(hP)%32))&hQ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	hR = 327
	if aV == 0 {
		aX = aR
		aY = hR
		aZ = v
		goto i
	}
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hS {
		goto V
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hT
	if hT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	hU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hU {
		goto W
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hV
	if hV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	lA = m.G26
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	aW = Fn10857(m, lB, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	hW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hW {
		goto X
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hX
	if hX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
X:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hY
	if aW == hY {
		h = c7
		i = c
		j = d
		k = hR
		goto a
	}
	bo = 0
	Fn10898(m, aW, bo, bo, bo)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if hZ <= 1073741823 {
		goto br
	}
	G = b + 140
	H = 327
	I = bo
	goto c
Y:
	hH = 0
	if c2 != 0 {
		S = c0
		T = c1
		U = c2
		V = c3
		W = c4
		X = c5
		Y = hH
		Z = c6
		goto g
	}
	bT = c0
	bU = c1
	bV = c3
	bW = c4
	bX = c5
	bY = hH
	bZ = c6
	goto A
Z:
	Fn11057(m, bj, aA, ay, az)
	a = m.M
	c0 = 0
	c1 = c
	c2 = d
	c3 = e
	c4 = hF
	c5 = bP
	c6 = hG
	goto Y
aa:
	hF = hE
	hG = 0
	goto Z
bs:
	hB = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hB
	hC = b + 140
	hD = 340
	if hB == 0 {
		c8 = aU
		c9 = hC
		da = hD
		goto B
	}
	G = hC
	H = hD
	I = bn
	goto c
ab:
	h = 0
	i = c
	j = d
	k = hA
	goto a
ac:
	cZ = 341
	bQ = 0
	hc = -1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	he = hd + hc
	if uint32(hd) <= uint32(he) {
		goto bt
	}
	lk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(lk+he<<2)))
	hf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hf {
		hg = bR
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hf + 1
	ad = bR
bu:
	if ad == 0 {
		h = bQ
		i = c
		j = d
		k = cZ
		goto a
	}
	lm = m.G1
	bS = m.Env.PyObject_Str(m, ad)
	a = m.M
	if bS == 0 {
		aX = bQ
		aY = cZ
		aZ = ad
		goto i
	}
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[153])))
	lo = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	lp = m.G15
	if lo == lp {
		ae = bS
		goto bv
	}
	hh = Fn11050(m, bS, ln)
	a = m.M
	if hh == 0 {
		aX = bQ
		aY = cZ
		aZ = ad
		goto i
	}
	ae = hh
bv:
	hi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hi {
		goto ae
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hj
	if hj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	hk = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	hl = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	hm = 340
	ls = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ho = 25
	hp = 31
	hq = 2
	hr = 7
	bm = Fn11093(m, b+112, 4, ls+lt+33, hn<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hn)>>(uint(hq)%32))&hr|(hl<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hl)>>(uint(hq)%32))&hr))
	a = m.M
	if bm == 0 {
		a0 = bQ
		a1 = hm
		a2 = ae
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hs {
		goto af
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ht
	if ht != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hu {
		goto ag
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hv
	if hv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	lu = m.G26
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	aU = Fn10857(m, lv, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	hx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hx {
		goto ah
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hy
	if hy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ah:
	if aU == 0 {
		hA = hm
		goto ab
	}
	bn = 0
	Fn10898(m, aU, bn, bn, bn)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if hz <= 1073741823 {
		goto bs
	}
	G = b + 140
	H = 340
	I = bn
	goto c
bw:
	h = 0
	i = c
	j = d
	k = 342
	goto a
ai:
	h = 0
	i = f
	j = fb
	k = fc
	goto a
l:
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	aM = m.Env.PySet_New(m, e)
	a = m.M
	if aM != 0 {
		goto bx
	}
	dx = 0
	af = dx
	ag = f
	ah = e
	ai = 345
	aj = g
	ak = dx
	goto e
bk:
	ck = m.T0[cf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	if ck != 0 {
		c = ck
		E = q
		goto bm
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto l
	}
	iS = m.G37
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = Fn10887(m, du, iT)
	a = m.M
	if iU != 0 {
		goto by
	}
	fb = d
	fc = 324
	goto ai
R:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dt + 1
	bu = cj
	goto S
bl:
	if dq <= q {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ds {
		bu = ci
		goto S
	}
	dt = ds
	cj = ci
	goto R
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bx:
	l = m.Env.PySequence_List(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	if l == 0 {
		fb = aM
		fc = 345
		goto ai
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	dA = 0
	iV = m.Env.PyList_Sort(m, l)
	a = m.M
	if !(dA <= iV) {
		af = dA
		ag = f
		ah = e
		ai = 345
		aj = g
		ak = 0
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	iW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iW == bv {
		aP = bv
		aQ = bv
		goto m
	}
	dD = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[149])))
	cl = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[154])))
	iY = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, iX, cl, iY)
	a = m.M
	if a4 == 0 {
		goto bz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dE {
		K = a4
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dE + 1
	K = a4
am:
	i2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i3 = m.G32
	if i2 == i3 {
		goto bA
	}
	aN = 0
	a5 = K
	dL = -2147483647
	dM = cg
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	i4 = Fn10857(m, a5, dM, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i4
	if aN == 0 {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
an:
	ao = 349
	co = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C == co {
		goto ao
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i5 = m.G22
	if dR == i5 {
		goto bC
	}
	i6 = m.G16
	if dR != i6 {
		goto bD
	}
bC:
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if dS <= 1073741823 {
		goto bE
	}
	bA = 0
	a6 = 0
	n = C
D:
	dY = 0
	o = dY
	L = bA
	p = dY
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if a6 != 0 {
		goto bF
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ja = m.G22
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i9 != ja {
		goto bG
	}
	if dZ <= L {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(jb+L<<2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if d0 < 1073741824 {
		cs = cq
		d2 = d0
		goto ap
	}
	bB = cq
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	r = bB
	bC = L + 1
bH:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jf = m.G16
	if d6 == jf {
		goto bI
	}
	jg = m.G22
	if d6 != jg {
		goto bJ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d7 != 2 {
		a7 = d7
		goto ar
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d9 {
		ea = d8
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d9 + 1
	jh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ea = jh
bK:
	cv = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eb + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cy = cu
as:
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	N = cy
F:
	if o == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto H
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto H
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ev
	ew = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[149])))
	cB = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[155])))
	ju = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cB, ju)
	a = m.M
	if a8 == ev {
		goto bM
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ex {
		O = a8
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ex + 1
	O = a8
au:
	jy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jz = m.G32
	if jy == jz {
		goto bN
	}
	eE = 0
	a9 = O
	eF = cg
	eG = -2147483646
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	jA = Fn10857(m, a9, eF, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jA
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bF == 0 {
		goto I
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eJ {
		goto av
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eK
	if eK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
av:
	eL = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ba == eL {
		goto aw
	}
	jB = m.Env.PyList_Extend(m, an, ba)
	a = m.M
	if jB == -1 {
		goto aw
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eM {
		o = N
		L = bC
		p = aO
		goto E
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eN
	if eN != 0 {
		o = N
		L = bC
		p = aO
		goto E
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	o = N
	L = bC
	p = aO
	goto E
ax:
	fa = 0
	af = fa
	ag = f
	ah = l
	ai = 349
	aj = g
	ak = fa
	goto e
ao:
	af = co
	ag = f
	ah = l
	ai = ao
	aj = g
	ak = 0
	goto e
ay:
	c0 = o
	c1 = f
	c2 = ap
	c3 = l
	c4 = 349
	c5 = p
	c6 = n
	goto Y
az:
	x = N
	y = f
	z = l
	J = 350
	A = g
	B = aO
	s = 0
	t = n
	goto b
aw:
	x = N
	y = f
	z = l
	J = 350
	A = g
	B = aO
	s = eL
	t = n
	goto b
m:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eQ
	eR = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[149])))
	cD = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[156])))
	jG = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, jF, cD, jG)
	a = m.M
	if bb == eQ {
		goto bP
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eS {
		D = bb
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eS + 1
	D = bb
aA:
	cE = m.Env.PyNumber_Add(m, an, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	if cE != 0 {
		goto bQ
	}
	eV = 0
	S = aP
	T = f
	U = D
	V = l
	W = 352
	X = aQ
	Y = eV
	Z = eV
	goto g
bz:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto bR
	}
	iZ = m.G8
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, dF, i0)
	a = m.M
	if i1 == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dG = Fn10871(m, cl)
	a = m.M
	if dG == 0 {
		goto ax
	}
	K = dG
	goto am
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dI + 1
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dJ {
		goto aB
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	if dK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	aN = cn
	a5 = cm
	dL = 2
	dM = b + 112
	goto bB
aC:
	if 1073741823 < cp {
		bA = bx
		a6 = by
		n = bz
		goto D
	}
	dX = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		bA = bx
		a6 = by
		n = bz
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bA = bx
	a6 = by
	n = bz
	goto D
bD:
	bw = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if bw == 0 {
		goto ao
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(i7)+112))
	if dV != 0 {
		goto bU
	}
	dW = 0
	x = co
	y = f
	z = l
	J = ao
	A = g
	B = dW
	s = dW
	t = bw
	goto b
bE:
	dT = dS + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	dU = 0
	cp = dT
	bx = dU
	by = dU
	bz = C
	goto aC
bU:
	i8 = *(*int32)(unsafe.Add(a, uint32(C)))
	cp = i8
	bx = -1
	by = dV
	bz = bw
	goto aC
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	eO = m.G1
	if ap != 0 {
		goto bW
	}
	eP = 26280
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eO + eP
	jC = m.G39
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, eO+49410, b+32)
	a = m.M
	goto ay
n:
	d4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d4 {
		aP = o
		aQ = p
		goto m
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d5
	if d5 != 0 {
		aP = o
		aQ = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aP = o
	aQ = p
	goto m
bF:
	ct = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	if ct != 0 {
		r = ct
		bC = L
		goto bH
	}
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto n
	}
	jc = m.G37
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = Fn10887(m, d3, jd)
	a = m.M
	if je != 0 {
		goto bY
	}
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(cs))) = d2 + 1
	bB = cs
	goto aq
bG:
	if dZ <= L {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n+16+L<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d1 {
		bB = cr
		goto aq
	}
	cs = cr
	d2 = d1
	goto ap
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
bJ:
	u = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if u != 0 {
		goto bZ
	}
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
b0:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ef + 1
b1:
	cx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	eg = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eg {
		cy = bD
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eg + 1
	cy = bD
	goto as
ar:
	if a7 < 3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ji = m.G1
	jj = m.G39
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, ji+98481, b)
	a = m.M
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
bI:
	ec = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ec == 2 {
		goto b0
	}
	a7 = ec
	goto ar
b2:
	cw = 0
	if a7 < cw {
		x = o
		y = f
		z = l
		J = ao
		A = g
		B = p
		s = cw
		t = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	ed = m.G1
	if a7 == 1 {
		goto b3
	}
	ee = 26280
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed + ee
	jm = m.G39
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, ed+49410, b+16)
	a = m.M
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = cw
	t = n
	goto b
b3:
	ee = 99017
	goto b4
bZ:
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto aD
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	jp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(jp)+112))
	ap = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ap == cz {
		em = cz
		goto b5
	}
	el = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	if el != 0 {
		goto b6
	}
	em = 1
b5:
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < en {
		goto aE
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eo
	if eo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	jq = Fn11124(m)
	a = m.M
	if jq == 0 {
		goto bV
	}
	goto ay
b6:
	jr = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	js = Fn11125(m, jr, 2)
	a = m.M
	if !(0 <= js) {
		S = o
		T = f
		U = ap
		V = l
		W = 349
		X = p
		Y = u
		Z = n
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		N = ap
		goto F
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		N = ap
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	N = ap
	goto F
bM:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto b7
	}
	jv = m.G8
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, ey, jw)
	a = m.M
	if jx == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	ez = Fn10871(m, cB)
	a = m.M
	if ez == 0 {
		goto az
	}
	O = ez
	goto au
bN:
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	cC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eA + 1
b8:
	eB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eB + 1
b9:
	eC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	eE = bE
	a9 = cC
	eF = b + 112
	eG = 3
	goto bO
bW:
	eP = 99017
	goto bX
J:
	af = aP
	ag = f
	ah = l
	ai = 352
	aj = g
	ak = aQ
	goto e
bP:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto ca
	}
	jH = m.G8
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, eT, jI)
	a = m.M
	if jJ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	eU = Fn10871(m, cD)
	a = m.M
	if eU == 0 {
		goto J
	}
	D = eU
	goto aA
bQ:
	jK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jL = m.G32
	if jK == jL {
		goto cb
	}
	bc = D
	e0 = 0
	e1 = -2147483647
	e2 = cg
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	e3 = Fn10857(m, bc, e2, e1)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bH == 0 {
		goto K
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e4 {
		goto K
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = e5
	if e5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aH:
	if e3 != 0 {
		b4 = aP
		b5 = e3
		b6 = f
		b7 = l
		b8 = g
		b9 = aQ
		goto P
	}
	goto J
cb:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bG
	cF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eW {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eW + 1
cd:
	eX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eX {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = eX + 1
ce:
	eY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aI:
	bc = cF
	e0 = bG
	e1 = 2
	e2 = b + 112
	goto cc
bn:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto aJ
	}
	jO = m.G8
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, fh, jP)
	a = m.M
	if jQ != 0 {
		goto cf
	}
	G = b + 140
	H = 325
	I = 0
	goto c
aJ:
	cI = Fn10871(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cI
	if cI != 0 {
		be = cI
		goto bp
	}
	h = 0
	i = c
	j = d
	k = 325
	goto a
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bq:
	fj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fj {
		goto aK
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fk
	if fk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aK:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fl
	if fi == fl {
		goto cg
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fm != 0 {
		goto ch
	}
	bf = 0
ci:
	fA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fA <= bf {
		goto aL
	}
	if bf <= fA>>1 {
		goto aL
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fB + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j1+bf<<2))) = c
	f = c
	q = E
	goto d
cg:
	kd = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[157])))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if fJ == 0 {
		goto ck
	}
	kf = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, c, fI)
	a = m.M
	as = kf
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	cO = 330
	if as == 0 {
		h = cJ
		i = c
		j = d
		k = cO
		goto a
	}
	kh = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[158])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fL == 0 {
		goto cm
	}
	kj = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, c, fK)
	a = m.M
	at = kj
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	if at == 0 {
		h = cJ
		i = c
		j = d
		k = cO
		goto a
	}
	bK = 0
	fM = Fn11092(m, as, at)
	a = m.M
	if fM < bK {
		h = bK
		i = c
		j = d
		k = cO
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fN {
		goto aM
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fO
	if fO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fR
	if fM == fR {
		goto co
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fS == 0 {
		goto aO
	}
	kl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(kl+fS<<2+-4)))
	fT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fT {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fT + 1
cp:
	km = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	kn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fV == 0 {
		goto cq
	}
	ko = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, Q, fU)
	a = m.M
	au = ko
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	cP = 331
	if au == 0 {
		h = bK
		i = c
		j = d
		k = cP
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fW {
		goto aP
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fX
	if fX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	kq = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[159])))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if fZ == 0 {
		goto cs
	}
	ks = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, c, fY)
	a = m.M
	av = ks
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	if av == 0 {
		h = bK
		i = c
		j = d
		k = cP
		goto a
	}
	f0 = 0
	f1 = Fn11070(m, au, av)
	a = m.M
	if f1 < f0 {
		h = f0
		i = c
		j = d
		k = cP
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f2 {
		goto aQ
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f3
	if f3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f4 {
		goto aR
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f5
	if f5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f6
	if f1 == f6 {
		goto aO
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	ku = m.G1
	bh = 333
	bL = m.Env.PyObject_Str(m, c)
	a = m.M
	if bL == ab {
		h = ab
		i = c
		j = d
		k = bh
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[153])))
	kw = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	kx = m.G15
	if kw == kx {
		w = bL
		goto cu
	}
	f7 = Fn11050(m, bL, kv)
	a = m.M
	if f7 == 0 {
		h = ab
		i = c
		j = d
		k = bh
		goto a
	}
	w = f7
cu:
	f8 = -1
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = f9 + f8
	if uint32(f9) <= uint32(ga) {
		goto cv
	}
	ky = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(ky+ga<<2)))
	gb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gb {
		gc = bM
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gb + 1
	aw = bM
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	if aw == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	kA = m.G1
	bN = m.Env.PyObject_Str(m, aw)
	a = m.M
	if bN == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[153])))
	kC = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	kD = m.G15
	if kC == kD {
		ac = bN
		goto cx
	}
	gd = Fn11050(m, bN, kB)
	a = m.M
	if gd == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	ac = gd
cx:
	ge = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ge {
		goto aT
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gf
	if gf != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aT:
	gg = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	gh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	kG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	gj = 25
	gk = 31
	gl = 2
	gm = 7
	aS = Fn11093(m, b+112, 4, kG+kH+33, gi<<(uint(gj)%32)>>(uint(gk)%32)+int32(uint32(gi)>>(uint(gl)%32))&gm|(gh<<(uint(gj)%32)>>(uint(gk)%32)+int32(uint32(gh)>>(uint(gl)%32))&gm))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	gn = 332
	if aS != 0 {
		goto cy
	}
	S = ab
	T = c
	U = d
	V = e
	W = gn
	X = 0
	Y = w
	Z = ac
	goto g
aL:
	kc = m.Env.PyList_Append(m, e, c)
	a = m.M
	if kc != -1 {
		f = c
		q = E
		goto d
	}
	h = 0
	i = c
	j = d
	k = 329
	goto a
cz:
	j2 = m.G1
	cM = 328
	aR = 0
	bI = m.Env.PyObject_Str(m, c)
	a = m.M
	if bI == aR {
		h = aR
		i = c
		j = d
		k = cM
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[153])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	j5 = m.G15
	if j4 == j5 {
		v = bI
		goto cA
	}
	fC = Fn11050(m, bI, j3)
	a = m.M
	if fC == 0 {
		h = aR
		i = c
		j = d
		k = cM
		goto a
	}
	v = fC
cA:
	fD = -1
	fE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fF = fE + fD
	if uint32(fE) <= uint32(fF) {
		goto cB
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(j6+fF<<2)))
	fG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fG {
		fH = bJ
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fG + 1
	ar = bJ
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	if ar == 0 {
		aX = aR
		aY = cM
		aZ = v
		goto i
	}
	j8 = m.G1
	bg = m.Env.PyObject_Str(m, ar)
	a = m.M
	if bg != 0 {
		goto cD
	}
	G = b + 132
	H = 328
	I = v
	goto c
ch:
	jR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(jR+fm<<2+-4)))
	fn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fn {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fn + 1
cE:
	jS = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	jT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if fp == 0 {
		goto cF
	}
	jU = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, P, fo)
	a = m.M
	aa = jU
cG:
	cK = 326
	cL = 0
	if aa == cL {
		h = cL
		i = c
		j = d
		k = cK
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto aV
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	jW = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[159])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if ft == 0 {
		goto cH
	}
	jY = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, c, fs)
	a = m.M
	aq = jY
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	if aq == 0 {
		a0 = cL
		a1 = cK
		a2 = aa
		goto h
	}
	fu = 0
	fv = Fn11070(m, aa, aq)
	a = m.M
	if fv < fu {
		a0 = fu
		a1 = cK
		a2 = aa
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fw {
		goto aW
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	if fx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aW:
	fy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fy {
		goto aX
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fz
	if fz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if fv != 0 {
		goto cz
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = j0
	goto ci
cF:
	jV = m.Env.PyObject_GetAttr(m, P, fo)
	a = m.M
	aa = jV
	goto cG
cH:
	jZ = m.Env.PyObject_GetAttr(m, c, fs)
	a = m.M
	aq = jZ
	goto cI
aU:
	ar = fH
	goto cC
cB:
	j7 = Fn11127(m, e, fD)
	a = m.M
	fH = j7
	goto aU
cD:
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[153])))
	ka = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	kb = m.G15
	if ka == kb {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
		aF = bg
		goto T
	}
	cN = Fn11050(m, bg, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	if cN != 0 {
		aF = cN
		goto T
	}
	aX = aR
	aY = 328
	aZ = v
	goto i
ck:
	kg = m.Env.PyObject_GetAttr(m, c, fI)
	a = m.M
	as = kg
	goto cl
cm:
	kk = m.Env.PyObject_GetAttr(m, c, fK)
	a = m.M
	at = kk
	goto cn
co:
	gV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gV != 0 {
		goto cJ
	}
	bk = 0
cK:
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if g9 <= bk {
		goto aY
	}
	if bk <= g9>>1 {
		goto aY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk + 1
	le = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(le+bk<<2))) = c
	f = c
	q = E
	goto d
aO:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	cR = kK
cM:
	ax = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ax == 0 {
		goto cN
	}
	kL = m.G5
	if ax != kL {
		goto cO
	}
cN:
	gA = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if gA != 0 {
		cR = gA
		goto cM
	}
	cS = 0
	ay = cS
	az = cS
	aA = cS
cP:
	kN = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[160])))
	kO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gE == 0 {
		goto cQ
	}
	kP = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, c, gD)
	a = m.M
	F = kP
cR:
	if F == 0 {
		goto aZ
	}
	gF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gF <= bO {
		goto a0
	}
	if bO <= gF>>1 {
		goto a0
	}
	gG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gG {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gG + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bO + 1
	kR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(kR+bO<<2))) = F
cT:
	gH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gH {
		goto a1
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gI
	if gI != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a1:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gJ
	if aA == gJ {
		goto L
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gK {
		goto L
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gL
	if gL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
L:
	if ay == 0 {
		goto M
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gM {
		goto M
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gN
	if gN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	if az == 0 {
		f = c
		q = E
		goto d
	}
	gO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gO {
		f = c
		q = E
		goto d
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gP
	if gP != 0 {
		f = c
		q = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	f = c
	q = E
	goto d
cq:
	kp = m.Env.PyObject_GetAttr(m, Q, fU)
	a = m.M
	au = kp
	goto cr
cs:
	kt = m.Env.PyObject_GetAttr(m, c, fY)
	a = m.M
	av = kt
	goto ct
aS:
	aw = gc
	goto cw
cv:
	kz = Fn11127(m, e, f8)
	a = m.M
	gc = kz
	goto aS
cy:
	gp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gp {
		goto a2
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gq
	if gq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto a3
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	kI = m.G26
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	aT = Fn10857(m, kJ, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	gt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gt {
		goto a4
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gu
	if gu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a4:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gv
	if aT == gv {
		h = cQ
		i = c
		j = d
		k = gn
		goto a
	}
	bi = 0
	Fn10898(m, aT, bi, bi, bi)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if !(gw <= 1073741823) {
		G = b + 136
		H = 332
		I = bi
		goto c
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gx
	gy = b + 136
	gz = 332
	if gx == 0 {
		c8 = aT
		c9 = gy
		da = gz
		goto B
	}
	G = gy
	H = gz
	I = bi
	goto c
cO:
	gB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gB {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gB + 1
cU:
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gC + 1
cV:
	kM = m.Env.PyException_GetTraceback(m, ax)
	a = m.M
	ay = ax
	az = kM
	aA = cT
	goto cP
cQ:
	kQ = m.Env.PyObject_GetAttr(m, c, gD)
	a = m.M
	F = kQ
	goto cR
aZ:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn10823(m, kT)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	Fn10823(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn11063(m, bj, kV)
	a = m.M
	if kW != 0 {
		goto cW
	}
	hE = 335
	goto aa
a0:
	kS = m.Env.PyList_Append(m, e, F)
	a = m.M
	if kS == -1 {
		goto aZ
	}
	goto cT
cW:
	cU = m.G1
	Fn10864(m, cU+22683, 335, cU+1359)
	a = m.M
	Fn11062(m, bj, b+136, b+132, b+140)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[161])))
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if gR == 0 {
		goto cX
	}
	kY = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, c, gQ)
	a = m.M
	aB = kY
cY:
	gS = 337
	if aB == 0 {
		hE = gS
		goto aa
	}
	k0 = Fn11120(m, e, aB)
	a = m.M
	if k0 == -1 {
		hF = gS
		hG = aB
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gT {
		goto a5
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gU
	if gU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a5:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10823(m, k1)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cV
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn10823(m, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10823(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cV
	Fn11057(m, bj, aA, ay, az)
	a = m.M
	f = c
	q = E
	goto d
cX:
	kZ = m.Env.PyObject_GetAttr(m, c, gQ)
	a = m.M
	aB = kZ
	goto cY
aY:
	lj = m.Env.PyList_Append(m, g, c)
	a = m.M
	if lj != -1 {
		f = c
		q = E
		goto d
	}
	goto bw
cZ:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hb
	lf = m.G1
	bl = m.Env.PyObject_Str(m, c)
	a = m.M
	if bl != 0 {
		goto c0
	}
	G = b + 136
	H = 341
	I = hb
	goto c
cJ:
	k4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k4+gV<<2+-4)))
	gW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gW {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gW + 1
c1:
	k5 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	k6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gY == 0 {
		goto c2
	}
	k7 = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, R, gX)
	a = m.M
	aC = k7
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	cW = 339
	cX = 0
	if aC == cX {
		h = cX
		i = c
		j = d
		k = cW
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gZ {
		goto a6
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g0
	if g0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a6:
	k9 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[159])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if g2 == 0 {
		goto c4
	}
	lb = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, c, g1)
	a = m.M
	aD = lb
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	if aD == 0 {
		h = cX
		i = c
		j = d
		k = cW
		goto a
	}
	g3 = 0
	g4 = Fn11070(m, aC, aD)
	a = m.M
	if g4 < g3 {
		h = g3
		i = c
		j = d
		k = cW
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g5 {
		goto a7
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g7 {
		goto a8
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g8
	if g8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if g4 != 0 {
		goto cZ
	}
	ld = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = ld
	goto cK
c2:
	k8 = m.Env.PyObject_GetAttr(m, R, gX)
	a = m.M
	aC = k8
	goto c3
c4:
	lc = m.Env.PyObject_GetAttr(m, c, g1)
	a = m.M
	aD = lc
	goto c5
c0:
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[153])))
	lh = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	li = m.G15
	if lh == li {
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = bl
		aE = bl
		goto ac
	}
	cY = Fn11050(m, bl, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cY
	if cY != 0 {
		aE = cY
		goto ac
	}
	hA = 341
	goto ab
ad:
	ad = hg
	goto bu
bt:
	ll = Fn11127(m, g, hc)
	a = m.M
	hg = ll
	goto ad
br:
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h0
	h1 = b + 140
	h2 = 327
	if h0 != 0 {
		G = h1
		H = h2
		I = bo
		goto c
	}
	c8 = aW
	c9 = h1
	da = h2
	goto B
}
