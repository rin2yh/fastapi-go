//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p44"
	"unsafe"
)

func Fn1321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dx, jU, b, jV, ci, cj, dy, ck, jW, jX, ai, bn, jY, jZ, j0, bo int32
	var dz, s, dA, dB, dC, j1, cl, j2, aI, dD, bp, j3, j4, j5, dE, dF int32
	var dG, j6, j7, j8, dH, cm, dI, W, j9, ka, bq, br, dJ, dK, dL, dM int32
	var dN, aJ, aq, dO, dP, d, dQ, dR, dS, dT, dU, cn, aK, aL, ar, bs int32
	var dV, kb, co, kc, aM, dW, dX, kd, ke, kf, dY, cp, aN, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, kg, cq, kh, aO, d8, d9, ki, kj, kk, ea int32
	var cr, X, kl, km, bt, bu, eb, ec, ed, ee, aP, as, ef, eg, i, eh int32
	var ei, bv, ej, ek, el, Y, em, kn, ko, en, eo, bw, ep, kp, eq, bx int32
	var er, es, aQ, kq, kr, ks, kt, cs, et, eu, ku, kv, kw, aR, ev, aS int32
	var ew, ct, cu, ex, ey, v, ez, eA, cv, kx, cw, at, aT, eB, eC, eD int32
	var eE, ky, eF, eG, kz, kA, kB, eH, kC, kD, cx, eI, eJ, r, O, eK int32
	var eL, kE, kF, eM, by, eN, kG, eO, kH, kI, kJ, cy, bz, eP, eQ, e int32
	var c, eR, eS, kK, kL, eT, K, eU, eV, eW, eX, kM, kN, kO, kP, eY int32
	var eZ, e0, e1, e2, e3, e4, Z, kQ, cz, aj, kR, e5, cA, e6, cB, e7 int32
	var kS, ak, L, N, e8, e9, kT, cC, kU, aU, fa, fb, kV, kW, kX, cD int32
	var cE, cF, aa, kY, kZ, bA, bB, fc, fd, fe, ff, aV, fg, au, fh, j int32
	var fi, fj, bC, fk, fl, fm, k0, k1, fn, fo, bD, fp, k2, fq, cG, fr int32
	var fs, aW, k3, k4, k5, k6, cH, ft, fu, k7, k8, k9, cI, aX, fv, cJ int32
	var fw, cK, fx, fy, fz, w, fA, fB, cL, la, cM, P, fC, fD, fE, fF int32
	var fG, lb, fH, fI, lc, ld, le, lf, lg, fJ, fK, al, fL, fM, bE, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, lh, cN, li, aY, fY, fZ int32
	var lj, lk, ll, f0, cO, ab, lm, ln, bF, bG, f1, f2, f3, f4, f5, aZ int32
	var av, f6, k, f7, f8, bH, f9, ga, gb, ac, gc, lo, lp, gd, ge, bI int32
	var gf, lq, gg, cP, gh, gi, a0, lr, ls, lt, lu, cQ, gj, gk, lv, lw int32
	var lx, a1, gl, cR, gm, cS, gn, gp, x, gq, gr, cT, ly, cU, aw, gs int32
	var gt, gu, gv, gw, lz, gx, gy, lA, lB, lC, gz, lD, lE, gA, gB, bJ int32
	var gC, gD, lF, gE, gF, E, F, bK, gG, gH, gI, gJ, bL, gK, gL, gM int32
	var gN, ad, cV, gO, ax, gP, ay, gQ, Q, f, gR, lG, cW, lH, a2, gS int32
	var gT, lI, lJ, lK, gU, R, lL, gV, lM, gW, lN, lO, h, cX, gX, gY int32
	var lP, lQ, lR, lS, gZ, lT, g0, cY, g1, cZ, c0, g2, g3, c1, g4, lU int32
	var a3, g5, c2, c3, g6, lV, g7, c4, az, lW, lX, lY, bM, c5, g8, c6 int32
	var g9, lZ, ha, c7, hb, l4, hc, a4, c8, l5, bN, hd, he, l6, l7, bO int32
	var hf, hg, hh, hi, hj, hk, a5, bP, l8, c9, l9, a6, hl, hm, ma, mb int32
	var mc, hn, S, md, me, da, db, ho, hp, hq, hr, a7, aA, hs, ht, l int32
	var hu, hv, hw, hx, dc, a8, hy, mf, mg, hz, hA, bQ, hB, mh, hC, dd int32
	var hD, hE, a9, mi, mj, mk, ml, de, hF, hG, mm, mn, mo, bR, hH, df int32
	var hI, dg, hJ, hK, ba, bb, hL, hM, y, bS, hN, hO, hP, mp, dh, ae int32
	var bc, hQ, mq, mr, hR, hS, hT, hU, hV, bd, be, hW, hX, ms, di, mt int32
	var mu, g, n, mv, mw, hY, bT, hZ, mx, h0, my, mz, mA, dj, bU, h1 int32
	var h2, mB, mC, mD, mE, h3, h4, h5, bf, aB, bV, h6, mF, dk, mG, bg int32
	var h7, h8, mH, mI, mJ, h9, dl, bh, ia, ib, ic, id, ie, ig, ih, ii int32
	var mK, dm, mL, bi, ij, ik, mM, mN, mO, il, dn, af, mP, mQ, bW, bX int32
	var im, in, io, ip, bj, aC, iq, ir, o, is, it, bY, iu, iv, iw, ag int32
	var ix, mR, mS, iy, iz, bZ, iA, mT, iB, do, iC, iD, bk, mU, mV, mW int32
	var mX, dp, iE, iF, mY, mZ, m0, bl, iG, dq, iH, dr, iI, iJ, z, iK int32
	var iL, ds, m1, dt, aD, iM, iN, iO, iP, iQ, m2, iR, iS, m3, m4, m5 int32
	var iT, m6, m7, iU, iV, aE, iW, iX, iY, iZ, i0, i1, m8, am, b0, b1 int32
	var b2, i2, i3, m9, du, dv, i4, p, q, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, na, je, jf, nb, nc, nd, jg, aF, aG, aH, jh, b3, b4, b5 int32
	var b6, b7, ji, b8, jj, jk, jl, jm, jn, jo, jp, A, B, C, D, jq int32
	var jr, js, jt, ju, jv, jw, t, u, b9, T, G, U, H, V, ah, I int32
	var J, ca, jx, jy, cb, jz, jA, cc, jB, jC, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, jL, dw, cd, ce, cf, cg, jM, jN, an, ao, ap, jO, jP, jQ int32
	var jR, ch, jS, jT, bm int32
	var ne int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j0, j5, kt, kw, kB, k6, k9, le, lu, lx, lC, l7, ml, mo, mX, m0
	_, _ = m5, nd
	dx = 0
	jU = m.G0
	b = jU - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dx
	jV = m.G1
	ne = *(*int64)(unsafe.Add(a, uint32(jV)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ne
	if l3 == dx {
		goto af
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ci < 0 {
		goto f
	}
	if ci == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto bx
	default:
	}
by:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bp + 46023
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bp + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bp + 99017
	j3 = m.G26
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_Format(m, j4, bp+98397, b+240)
	a = m.M
f:
	dI = m.G1
	Fn1009(m, dI+45996, 1388, dI+2354)
	a = m.M
	bm = 0
m:
	m.G0 = b + 320
	return bm
n:
	if ap == 0 {
		goto s
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jO {
		goto s
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jP
	if jP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	if ao == 0 {
		goto t
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jQ {
		goto t
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jR
	if jR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ch == 0 {
		bm = an
		goto m
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jS {
		bm = an
		goto m
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jT
	if jT != 0 {
		bm = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	bm = an
	goto m
ah:
	jM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jM {
		an = ce
		ao = cf
		ap = cg
		goto n
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jN
	if jN != 0 {
		an = ce
		ao = cf
		ap = cg
		goto n
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	an = ce
	ao = cf
	ap = cg
	goto n
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ca == 0 {
		goto u
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jx {
		goto u
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jy
	if jy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
u:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cb == 0 {
		goto v
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jz {
		goto v
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jA
	if jA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cc == 0 {
		goto w
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jB {
		goto w
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jC
	if jC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
w:
	if J == 0 {
		goto x
	}
	jD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jD {
		goto x
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jE
	if jE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	if I == 0 {
		goto y
	}
	jF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jF {
		goto y
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jG
	if jG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	if G == 0 {
		goto z
	}
	jH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jH {
		goto z
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jI
	if jI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	if H == 0 {
		goto A
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jJ {
		goto A
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jK
	if jK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	jL = m.G1
	Fn1009(m, jL+45996, ah, jL+2354)
	a = m.M
	dw = 0
	if T == dw {
		an = dw
		ao = U
		ap = V
		goto n
	}
	cd = T
	ce = dw
	cf = U
	cg = V
	goto ah
bz:
	aL = 0
	ar = Fn1176(m, s, aL, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ar
	bs = 1395
	if ar == aL {
		t = aL
		u = bs
		goto b
	}
	dV = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	co = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[2])))
	kc = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, kb, co, kc)
	a = m.M
	if aM == 0 {
		goto bA
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dW + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aM
	aN = aM
bC:
	dZ = 0
	d0 = m.Env.PySequence_Contains(m, aN, ar)
	a = m.M
	if d0 < dZ {
		t = dZ
		u = bs
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d1 {
		goto ai
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d2
	if d2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto aj
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4
	if d4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aj:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d5
	if d0 == 1 {
		goto bD
	}
	e = d5
	c = s
h:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eR + 1
bE:
	eS = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c
	eT = 0
	K = m.Env.PyObject_VectorcallMethod(m, kL, b+312, int32(-2147483646), eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = K
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto ak
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eW
	eX = 1398
	if K == eW {
		A = eT
		B = e
		C = c
		D = eX
		goto c
	}
	kM = m.G33
	if K == kM {
		goto al
	}
	kN = m.G34
	if K == kN {
		goto al
	}
	kO = m.G5
	if K != kO {
		goto bF
	}
al:
	kP = m.G33
	e0 = base.B2i32(K == kP)
bG:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto am
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e3
	if e0 == e3 {
		goto bH
	}
	e4 = b + 316
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	cz = kQ
bI:
	aj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if aj == 0 {
		goto bJ
	}
	kR = m.G5
	if aj != kR {
		goto bK
	}
bJ:
	e5 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if e5 != 0 {
		cz = e5
		goto bI
	}
	cA = 0
	ak = cA
	L = cA
	N = cA
bL:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e8
	e9 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	cC = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[5])))
	kU = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cC, kU)
	a = m.M
	if aU == e8 {
		goto bM
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fa {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fa + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aU
	aa = aU
bO:
	kY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kZ = m.G32
	if kY == kZ {
		goto bP
	}
	aV = aa
	fg = -2147483647
	au = 0
	fh = e4
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = au
	j = Fn1001(m, aV, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	if au == 0 {
		goto B
	}
	fi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fi {
		goto B
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fj
	if fj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bC
	fk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
an:
	if j == 0 {
		cI = bC
		goto C
	}
	fm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k0 = m.G16
	if fm == k0 {
		goto bR
	}
	k1 = m.G22
	if fm != k1 {
		goto bS
	}
	fn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fn != 2 {
		aW = fn
		goto ao
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fp {
		fq = fo
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fp + 1
	k2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fq = k2
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bD
	cG = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fr {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fr + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cG
	cK = bD
ap:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	al = cK
D:
	if e == 0 {
		goto E
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fL {
		goto E
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fM
	if fM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+308))
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto ar
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fP
	if L == fP {
		goto F
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fQ {
		goto F
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fR
	if fR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	if ak == 0 {
		goto G
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fS {
		goto G
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fT
	if fT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if N == 0 {
		g = bE
		n = al
		goto i
	}
	fU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fU {
		g = bE
		n = al
		goto i
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fV
	if fV != 0 {
		g = bE
		n = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	g = bE
	n = al
i:
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G22
	if mv != mw {
		goto bV
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hY <= bT {
		goto as
	}
	if bT <= hY>>1 {
		goto as
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hZ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hZ + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bT + 1
	mx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mx+bT<<2))) = n
o:
	mB = m.G33
	if g == mB {
		goto at
	}
	mC = m.G34
	if g == mC {
		goto at
	}
	mD = m.G5
	if g != mD {
		goto bX
	}
at:
	mE = m.G33
	h5 = base.B2i32(g == mE)
bY:
	if h5 != 0 {
		goto bZ
	}
	am = g
	b0 = n
au:
	b1 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b1
	if b1 != 0 {
		goto b0
	}
	b2 = 0
	T = d
	G = b2
	U = am
	H = b2
	V = b0
	ah = 1411
	I = b2
	J = b2
	goto d
H:
	aK = 0
	T = aK
	G = aK
	U = s
	H = cn
	V = aK
	ah = 1394
	I = aK
	J = aK
	goto d
av:
	j9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ka = m.G32
	if j9 == ka {
		goto b1
	}
	dN = b + 316
	aJ = W
	aq = 0
	dO = -2147483648
b2:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aq
	d = Fn1001(m, aJ, dN, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	if aq == dP {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		goto aw
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dU
	if dU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	if d != 0 {
		goto bz
	}
	cn = dS
	goto H
b3:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ax
	}
	j6 = m.G8
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, dG, j7)
	a = m.M
	if j8 != 0 {
		goto b4
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dH
	cn = dH
	goto H
b5:
	if ai == 0 {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dE {
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dF
	if dF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dA + 1
b6:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dB
	dC = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	cl = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[6])))
	j2 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, j1, cl, j2)
	a = m.M
	if aI == dB {
		goto b3
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dD {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dD + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aI
	W = aI
	goto av
af:
	if l2 != 1 {
		goto by
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dz {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dz + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bo
	s = bo
	goto J
ag:
	ck = 0
	jW = m.G1
	jX = Fn1155(m, l3, l1+l2<<2, b+312, ck, b+296, l2, ci, jW+46023, ck)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if jX < ck {
		goto b5
	}
	if l2 != 0 {
		s = ai
		goto J
	}
	if ai != 0 {
		s = ai
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b+288))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bn + 46023
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bn + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn + 99017
	jY = m.G26
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, bn+98397, b+272)
	a = m.M
	goto f
bx:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dy {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dy + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cj
	goto ag
ax:
	cm = Fn1012(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cm
	if cm != 0 {
		W = cm
		goto av
	}
	cn = 0
	goto H
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
b1:
	bq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dJ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dJ + 1
ca:
	dK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dK {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dK + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = br
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto ay
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	dN = b + 312
	aJ = br
	aq = bq
	dO = 1
	goto b2
b:
	b9 = 0
	T = d
	G = b9
	U = s
	H = t
	V = b9
	ah = u
	I = b9
	J = b9
	goto d
bA:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto az
	}
	kd = m.G8
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, dX, ke)
	a = m.M
	if kf != 0 {
		goto cc
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dY
	t = dY
	u = bs
	goto b
az:
	cp = Fn1012(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cp
	if cp == 0 {
		t = aL
		u = bs
		goto b
	}
	aN = cp
	goto bC
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
aA:
	T = d
	G = jr
	U = ju
	H = js
	V = jt
	ah = jv
	I = jw
	J = 0
	goto d
c:
	jq = 0
	jr = jq
	js = A
	jt = B
	ju = C
	jv = D
	jw = jq
	goto aA
aB:
	A = jp
	B = r
	C = O
	D = 1397
	goto c
bD:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d6
	d7 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	cq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[7])))
	kh = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kg, cq, kh)
	a = m.M
	if aO == d6 {
		goto cd
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d8 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d8 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aO
	X = aO
cf:
	kl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	km = m.G32
	if kl == km {
		goto cg
	}
	aP = X
	as = 0
	ef = b + 316
	eg = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = as
	i = Fn1001(m, aP, ef, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = i
	if as == 0 {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eh {
		goto K
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ei
	if ei != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bv
	ej = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ej {
		goto aC
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ek
	if ek != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aC:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = el
	Y = 1396
	if i == el {
		t = bv
		u = Y
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kn = m.G16
	if em == kn {
		goto ci
	}
	ko = m.G22
	if em != ko {
		goto cj
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if en != 2 {
		aQ = en
		goto aD
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ep {
		eq = eo
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ep + 1
	kp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eq = kp
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < er {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = er + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bx
	ct = bw
	cu = bx
aE:
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto aF
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ey
	if ey != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	r = ct
	O = cu
L:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kF = m.G22
	if kE != kF {
		goto cm
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eM <= by {
		goto aH
	}
	if by <= eM>>1 {
		goto aH
	}
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eN {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eN + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by + 1
	kG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kG+by<<2))) = r
	e = r
	c = O
	goto h
cd:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto aI
	}
	ki = m.G8
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_GivenExceptionMatches(m, d9, kj)
	a = m.M
	if kk != 0 {
		goto co
	}
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ea
	t = ea
	u = 1396
	goto b
aI:
	cr = Fn1012(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cr
	if cr != 0 {
		X = cr
		goto cf
	}
	t = 0
	u = 1396
	goto b
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cg:
	bt = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eb {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eb + 1
cp:
	ec = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ec {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ec + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bu
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ed {
		goto aJ
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ee
	if ee != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	aP = bu
	as = bt
	ef = b + 312
	eg = 2
	goto ch
cj:
	v = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if v == 0 {
		t = bv
		u = Y
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cv
	kx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(kx)+112))
	at = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = at
	if at == cv {
		eB = cv
		goto cr
	}
	aT = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aT
	if aT != 0 {
		goto cs
	}
	eB = 1
cr:
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eC {
		goto aL
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eD
	if eD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	eE = 0
	ky = Fn1263(m)
	a = m.M
	if ky != 0 {
		t = eE
		u = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eB
	eF = m.G1
	if at != 0 {
		goto ct
	}
	eG = 26280
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eF + eG
	kz = m.G39
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, eF+49410, b+224)
	a = m.M
	t = eE
	u = Y
	goto b
cv:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aR
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ev + 1
cw:
	aS = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aS
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ew {
		ct = aR
		cu = aS
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ew + 1
	ct = aR
	cu = aS
	goto aE
aD:
	if aQ < 3 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	kq = m.G1
	kr = m.G39
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_Format(m, ks, kq+98481, b+192)
	a = m.M
	t = bv
	u = Y
	goto b
ci:
	es = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if es == 2 {
		goto cv
	}
	aQ = es
	goto aD
cx:
	cs = 0
	if aQ < cs {
		t = cs
		u = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aQ
	et = m.G1
	if aQ == 1 {
		goto cy
	}
	eu = 26280
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = et + eu
	ku = m.G39
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, et+49410, b+208)
	a = m.M
	t = cs
	u = Y
	goto b
cy:
	eu = 99017
	goto cz
cs:
	eH = 0
	kC = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	kD = Fn1266(m, kC, 2)
	a = m.M
	if eH <= kD {
		goto cA
	}
	cx = 0
	T = d
	G = cx
	U = s
	H = eH
	V = cx
	ah = Y
	I = cx
	J = v
	goto d
ct:
	eG = 99017
	goto cu
cA:
	eI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eI {
		r = at
		O = aT
		goto L
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eJ
	if eJ != 0 {
		r = at
		O = aT
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = at
	O = aT
	goto L
cm:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	cy = 0
	bz = m.Env.PyObject_VectorcallMethod(m, kJ, b+312, int32(-2147483646), cy)
	a = m.M
	if bz == cy {
		jp = cy
		goto aB
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eP {
		e = r
		c = O
		goto h
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eQ
	if eQ != 0 {
		e = r
		c = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	e = r
	c = O
	goto h
aH:
	eO = 0
	kH = m.Env.PyList_Append(m, d, r)
	a = m.M
	if eO <= kH {
		e = r
		c = O
		goto h
	}
	jp = eO
	goto aB
bF:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if eZ < eY {
		A = eY
		B = e
		C = c
		D = eX
		goto c
	}
	e0 = eZ
	goto bG
p:
	ji = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = ak
	if b8 == 0 {
		goto M
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jj {
		goto M
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jk
	if jk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	jl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jl {
		goto N
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jm
	if jm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	if N == 0 {
		goto O
	}
	jn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jn {
		goto O
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jo
	if jo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	T = d
	G = b7
	U = c
	H = b3
	V = e
	ah = b4
	I = b5
	J = b6
	goto d
g:
	jh = 0
	b3 = aF
	b4 = aG
	b5 = jh
	b6 = jh
	b7 = aH
	goto p
aM:
	jg = 0
	aF = jg
	aG = 1401
	aH = jg
	goto g
aN:
	aF = a5
	aG = 1404
	aH = 0
	goto g
aO:
	jb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jb {
		goto aP
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jc
	if jc != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	jd = 0
	na = Fn1263(m)
	a = m.M
	if na != 0 {
		aF = jd
		aG = a8
		aH = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ja
	je = m.G1
	if ae != 0 {
		goto cB
	}
	jf = 26280
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = je + jf
	nb = m.G39
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, je+49410, b+128)
	a = m.M
	aF = jd
	aG = a8
	aH = ae
	goto g
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bK == 0 {
		goto P
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gG {
		goto P
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gH
	if gH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
P:
	if F == 0 {
		goto Q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gI {
		goto Q
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gJ
	if gJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bL == 0 {
		goto R
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gK {
		goto R
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gL
	if gL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
R:
	if E == 0 {
		goto S
	}
	gM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gM {
		goto S
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gN
	if gN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ad
	if ad != 0 {
		goto cD
	}
	gO = 0
	Q = gO
	f = gO
T:
	gR = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[1])))
	cW = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[9])))
	lH = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cW, lH)
	a = m.M
	if a2 == 0 {
		goto cE
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gS {
		R = a2
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gS + 1
	R = a2
aQ:
	lL = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[10])))
	lM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gW == 0 {
		goto cF
	}
	lN = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, R, gV)
	a = m.M
	h = lN
cG:
	if h != 0 {
		goto cH
	}
	cX = 0
	b3 = cX
	b4 = 1401
	b5 = cX
	b6 = R
	b7 = cX
	goto p
bH:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fW
	fX = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	cN = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[11])))
	li = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cN, li)
	a = m.M
	if aY == fW {
		goto cI
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fY {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fY + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aY
	ab = aY
cK:
	lm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ln = m.G32
	if lm == ln {
		goto cL
	}
	f5 = b + 316
	aZ = ab
	av = 0
	f6 = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = av
	k = Fn1001(m, aZ, f5, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = k
	if av == 0 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f8
	if f8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
U:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bH
	f9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f9 {
		goto aR
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aR:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gb
	ac = 1406
	if k == gb {
		A = bH
		B = e
		C = c
		D = ac
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lo = m.G16
	if gc == lo {
		goto cN
	}
	lp = m.G22
	if gc != lp {
		goto cO
	}
	gd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gd != 2 {
		a0 = gd
		goto aS
	}
	ge = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gf {
		gg = ge
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gf + 1
	lq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gg = lq
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bI
	cP = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gh {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gh + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cP
	cS = bI
aT:
	gn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gn {
		goto aU
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gp
	if gp != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	bJ = cS
V:
	if e == 0 {
		goto W
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gC {
		goto W
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	lF = *(*int32)(unsafe.Add(a, uint32(b)+308))
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto aV
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	g = lF
	n = bJ
	goto i
bK:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = e6 + 1
cR:
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < e7 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = e7 + 1
cS:
	kS = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	ak = aj
	L = cB
	N = kS
	goto bL
bM:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto aW
	}
	kV = m.G8
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, fb, kW)
	a = m.M
	if kX != 0 {
		goto cT
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cD
	E = cD
	F = cD
	goto e
aW:
	cE = Fn1012(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = 0
	if cE == cF {
		E = cF
		F = cF
		goto e
	}
	aa = cE
	goto bO
cT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
bP:
	bA = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fc {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fc + 1
cU:
	fd = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fd {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fd + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bB
	fe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fe {
		goto aX
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ff
	if ff != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aX:
	aV = bB
	fg = 2
	au = bA
	fh = b + 312
	goto bQ
bS:
	fz = 0
	w = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if w == fz {
		E = fz
		F = bC
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto aY
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fB
	if fB != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cL
	la = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(la)+112))
	P = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = P
	if P == cL {
		fD = cL
		goto cW
	}
	fC = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fC
	if fC != 0 {
		goto cX
	}
	fD = 1
cW:
	fE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fE {
		goto aZ
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fF
	if fF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aZ:
	fG = 0
	lb = Fn1263(m)
	a = m.M
	if lb != 0 {
		E = fG
		F = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fD
	fH = m.G1
	if P != 0 {
		goto cY
	}
	fI = 26280
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH + fI
	lc = m.G39
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, fH+49410, b+176)
	a = m.M
	E = fG
	F = P
	goto e
c0:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aX
	fv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fv {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fv + 1
c1:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cJ
	fw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fw {
		cK = aX
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fw + 1
	cK = aX
	goto ap
C:
	E = 0
	F = cI
	goto e
ao:
	if aW < 3 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	k3 = m.G1
	k4 = m.G39
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, k3+98481, b+144)
	a = m.M
	E = 0
	F = bC
	goto e
bR:
	fs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fs == 2 {
		goto c0
	}
	aW = fs
	goto ao
c2:
	cH = 0
	if aW < cH {
		cI = cH
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	ft = m.G1
	if aW == 1 {
		goto c3
	}
	fu = 26280
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft + fu
	k7 = m.G39
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, ft+49410, b+160)
	a = m.M
	cI = cH
	goto C
c3:
	fu = 99017
	goto c4
cX:
	lf = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	lg = Fn1266(m, lf, 2)
	a = m.M
	if 0 <= lg {
		goto c5
	}
	E = w
	F = P
	goto e
cY:
	fI = 99017
	goto cZ
c5:
	fJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fJ {
		al = P
		goto D
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fK
	if fK != 0 {
		al = P
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	al = P
	goto D
cI:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto a0
	}
	lj = m.G8
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, fZ, lk)
	a = m.M
	if ll != 0 {
		goto c6
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f0
	A = f0
	B = e
	C = c
	D = 1406
	goto c
a0:
	cO = Fn1012(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cO
	if cO != 0 {
		ab = cO
		goto cK
	}
	A = 0
	B = e
	C = c
	D = 1406
	goto c
c6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cL:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f1 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = f1 + 1
c7:
	f2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f2 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f2 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bG
	f3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f3 {
		goto a1
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f4
	if f4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a1:
	f5 = b + 312
	aZ = bG
	av = bF
	f6 = 2
	goto cM
cO:
	x = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if x == 0 {
		A = bH
		B = e
		C = c
		D = ac
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gq {
		goto a2
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gr
	if gr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cT
	ly = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ly)+112))
	aw = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aw
	if aw == cT {
		gt = cT
		goto c9
	}
	gs = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gs
	if gs != 0 {
		goto da
	}
	gt = 1
c9:
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gu {
		goto a3
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gv
	if gv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	gw = 0
	lz = Fn1263(m)
	a = m.M
	if lz != 0 {
		A = gw
		B = e
		C = c
		D = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gt
	gx = m.G1
	if aw != 0 {
		goto db
	}
	gy = 26280
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gx + gy
	lA = m.G39
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, gx+49410, b+80)
	a = m.M
	A = gw
	B = e
	C = c
	D = ac
	goto c
dd:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a1
	gl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gl {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gl + 1
de:
	cR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cR
	gm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gm {
		cS = a1
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gm + 1
	cS = a1
	goto aT
aS:
	if a0 < 3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lr = m.G1
	ls = m.G39
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_Format(m, lt, lr+98481, b+48)
	a = m.M
	A = bH
	B = e
	C = c
	D = ac
	goto c
cN:
	gi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gi == 2 {
		goto dd
	}
	a0 = gi
	goto aS
df:
	cQ = 0
	if a0 < cQ {
		A = cQ
		B = e
		C = c
		D = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	gj = m.G1
	if a0 == 1 {
		goto dg
	}
	gk = 26280
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gj + gk
	lv = m.G39
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, gj+49410, b+64)
	a = m.M
	A = cQ
	B = e
	C = c
	D = ac
	goto c
dg:
	gk = 99017
	goto dh
da:
	gz = 0
	lD = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	lE = Fn1266(m, lD, 2)
	a = m.M
	if gz <= lE {
		goto di
	}
	jr = 0
	js = gz
	jt = e
	ju = c
	jv = ac
	jw = x
	goto aA
db:
	gy = 99017
	goto dc
di:
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		bJ = aw
		goto V
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gB
	if gB != 0 {
		bJ = aw
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bJ = aw
	goto V
cD:
	ax = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ax
	gP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gP {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gP + 1
dj:
	ay = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ay
	if ay == 0 {
		Q = 0
		f = ax
		goto T
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gQ {
		Q = ay
		f = ax
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gQ + 1
	Q = ay
	f = ax
	goto T
cE:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto dk
	}
	lI = m.G8
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gT, lJ)
	a = m.M
	if lK == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	gU = Fn1012(m, cW)
	a = m.M
	if gU == 0 {
		goto aM
	}
	R = gU
	goto aQ
cF:
	lO = m.Env.PyObject_GetAttr(m, R, gV)
	a = m.M
	h = lO
	goto cG
cH:
	gX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gX {
		goto a4
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gY
	if gY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a4:
	if f == h {
		bN = 1
		goto X
	}
	lP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+84))
	if -1 < lQ {
		goto Y
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if lR&64 == 0 {
		goto Y
	}
	lS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if -1 < gZ {
		goto a5
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if lT&64 == 0 {
		goto a5
	}
	g0 = 1
	if f == h {
		a3 = g0
		goto j
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cY == 0 {
		goto dl
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if 1 <= g1 {
		goto dm
	}
	g5 = 0
dn:
	bN = g5
X:
	hd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hd {
		goto a6
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = he
	if he != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a6:
	if ad == 0 {
		goto a7
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if l6 == Q {
		goto a7
	}
	l7 = m.Env.PyException_SetTraceback(m, ad, Q)
	a = m.M
a7:
	bO = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = ad
	if bO == 0 {
		goto Z
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hf {
		goto Z
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg
	if hg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Z:
	if f == 0 {
		goto aa
	}
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hh {
		goto aa
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hi
	if hi != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if Q == 0 {
		goto ab
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hk
	if hk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a5
	if bN != 0 {
		goto do
	}
	aF = a5
	aG = 1400
	aH = 0
	goto g
Y:
	l5 = m.Env.PyErr_GivenExceptionMatches(m, f, h)
	a = m.M
	bN = l5
	goto X
a5:
	if gZ&67108864 == 0 {
		goto Y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= c2 {
		goto dp
	}
	c8 = 0
a8:
	bN = c8
	goto X
j:
	g5 = a3
	goto dn
dl:
	c1 = f
dq:
	if c1 == 0 {
		goto dr
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c1)+128))
	if g4 != h {
		c1 = g4
		goto dq
	}
	a3 = g0
	goto j
dm:
	cZ = cY + 16
	c0 = g1 + -1
ds:
	g2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g3 = base.B2i32(g2 == h)
	if g2 == h {
		a3 = g3
		goto j
	}
	if c0 != 0 {
		cZ = cZ + 4
		c0 = c0 + -1
		goto ds
	}
	a3 = g3
	goto j
dr:
	lU = m.G30
	a3 = base.B2i32(h == lU)
	goto j
dp:
	c3 = h + 16
	g6 = c2
dt:
	lV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if f == lV {
		goto du
	}
	g7 = g6 + -1
	if g7 != 0 {
		c3 = c3 + 4
		g6 = g7
		goto dt
	}
	c4 = 0
dv:
	az = *(*int32)(unsafe.Add(a, uint32(h+16+c4<<2)))
	lW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+84))
	if -1 < lX {
		goto k
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if lY&64 == 0 {
		goto k
	}
	bM = 1
	if f == az {
		a4 = bM
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if c5 == 0 {
		goto dw
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if g8 < 1 {
		goto k
	}
	c6 = c5 + 16
	g9 = g8
dx:
	lZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if lZ == az {
		a4 = bM
		goto l
	}
	ha = g9 + -1
	if ha == 0 {
		goto k
	}
	c6 = c6 + 4
	g9 = ha
	goto dx
du:
	c8 = 1
	goto a8
l:
	c8 = a4
	goto a8
dy:
	a4 = 0
	goto l
k:
	hc = c4 + 1
	if hc != c2 {
		c4 = hc
		goto dv
	}
	goto dy
dw:
	c7 = f
dz:
	if c7 == 0 {
		goto dA
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c7)+128))
	if hb != az {
		c7 = hb
		goto dz
	}
	a4 = bM
	goto l
dA:
	l4 = m.G30
	if az == l4 {
		a4 = bM
		goto l
	}
	goto k
do:
	bP = m.G1
	Fn1009(m, bP+45996, 1400, bP+2354)
	a = m.M
	Fn1169(m, Z, b+304, b+308, b+300)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	c9 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[11])))
	l9 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, l8, c9, l9)
	a = m.M
	if a6 == 0 {
		goto dB
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hl {
		S = a6
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hl + 1
	S = a6
a9:
	md = *(*int32)(unsafe.Add(a, uint32(S)+4))
	me = m.G32
	if md == me {
		goto dC
	}
	a7 = S
	aA = 0
	hs = -2147483647
	ht = e4
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aA
	l = Fn1001(m, a7, ht, hs)
	a = m.M
	if aA == 0 {
		goto ac
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hu {
		goto ac
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hv
	if hv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ac:
	hw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hw {
		goto ba
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hx
	if hx != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ba:
	dc = 0
	a8 = 1404
	if l != 0 {
		goto dE
	}
	aF = dc
	aG = a8
	aH = 0
	goto g
dB:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto dF
	}
	ma = m.G8
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, hm, mb)
	a = m.M
	if mc == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	hn = Fn1012(m, c9)
	a = m.M
	if hn == 0 {
		goto aN
	}
	S = hn
	goto a9
dC:
	da = *(*int32)(unsafe.Add(a, uint32(S)+8))
	db = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ho {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ho + 1
dG:
	hp = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hp {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hp + 1
dH:
	hq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hq {
		goto bb
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hr
	if hr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bb:
	a7 = da
	aA = db
	hs = 2
	ht = b + 312
	goto dD
dE:
	hy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mf = m.G16
	if hy == mf {
		goto dI
	}
	mg = m.G22
	if hy != mg {
		goto dJ
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hz != 2 {
		a9 = hz
		goto bc
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hB {
		hC = hA
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hB + 1
	mh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hC = mh
dK:
	dd = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if hD <= 1073741823 {
		dg = dd
		hJ = hD
		hK = bQ
		goto bd
	}
	ba = dd
	bb = bQ
be:
	hL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hL {
		bd = ba
		be = bb
		goto q
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hM
	if hM == 0 {
		hT = ba
		hU = l
		hV = bb
		goto bf
	}
	bd = ba
	be = bb
q:
	Fn975(m, e)
	a = m.M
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
	ms = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn975(m, ms)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = di
	mt = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn975(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = di
	mu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn975(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = di
	Fn1268(m, Z, L, ak, N)
	a = m.M
	g = bd
	n = be
	goto i
bf:
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
	bd = hT
	be = hV
	goto q
dL:
	hO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hO {
		goto bh
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hP
	if hP != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bh:
	mp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(mp)+112))
	ae = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ae != 0 {
		goto dM
	}
	ja = 0
	goto aO
r:
	hN = 0
	b3 = bS
	b4 = a8
	b5 = l
	b6 = hN
	b7 = hN
	goto p
dJ:
	y = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if y != 0 {
		goto dL
	}
	bS = dc
	goto r
bd:
	*(*int32)(unsafe.Add(a, uint32(dg))) = hJ + 1
	ba = dg
	bb = hK
	goto be
dN:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	hH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hH + 1
dO:
	df = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741824 <= hI {
		ba = df
		bb = bR
		goto be
	}
	dg = df
	hJ = hI
	hK = bR
	goto bd
bc:
	if a9 < 3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mi = m.G1
	mj = m.G39
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, mi+98481, b+96)
	a = m.M
	bS = dc
	goto r
dI:
	hE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hE == 2 {
		goto dN
	}
	a9 = hE
	goto bc
dP:
	de = 0
	if a9 < de {
		bS = de
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	hF = m.G1
	if a9 == 1 {
		goto dQ
	}
	hG = 26280
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hF + hG
	mm = m.G39
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, hF+49410, b+112)
	a = m.M
	bS = de
	goto r
dQ:
	hG = 99017
	goto dR
dM:
	bc = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bc == 0 {
		ja = 1
		goto aO
	}
	hQ = 0
	mq = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	mr = Fn1266(m, mq, 2)
	a = m.M
	if !(hQ <= mr) {
		b3 = y
		b4 = a8
		b5 = hQ
		b6 = bc
		b7 = ae
		goto p
	}
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		bd = bc
		be = ae
		goto q
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hS
	if hS != 0 {
		bd = bc
		be = ae
		goto q
	}
	hT = bc
	hU = y
	hV = ae
	goto bf
bi:
	T = d
	G = i6
	U = g
	H = i7
	V = n
	ah = i8
	I = i9
	J = 0
	goto d
a:
	i5 = 0
	i6 = i5
	i7 = p
	i8 = q
	i9 = i5
	goto bi
bj:
	p = i4
	q = 1407
	goto a
bV:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	dj = 0
	bU = m.Env.PyObject_VectorcallMethod(m, mA, b+312, int32(-2147483646), dj)
	a = m.M
	if bU == dj {
		i4 = dj
		goto bj
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h1 {
		goto o
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = h2
	if h2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto o
as:
	h0 = 0
	my = m.Env.PyList_Append(m, d, n)
	a = m.M
	if h0 <= my {
		goto o
	}
	i4 = h0
	goto bj
bX:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if h3 <= h4 {
		h5 = h4
		goto bY
	}
	p = h3
	q = 1408
	goto a
dS:
	dv = 0
	T = d
	G = dv
	U = iZ
	H = iY
	V = aE
	ah = 1410
	I = dv
	J = dv
	goto d
bZ:
	bf = 0
	aB = Fn1176(m, g, bf, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aB
	bV = 1408
	if aB == bf {
		p = bf
		q = bV
		goto a
	}
	h6 = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[1])))
	dk = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[2])))
	mG = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, mF, dk, mG)
	a = m.M
	if bg == 0 {
		goto dT
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h7 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = h7 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bg
	bh = bg
dV:
	ia = 0
	ib = m.Env.PySequence_Contains(m, bh, aB)
	a = m.M
	if ib < ia {
		p = ia
		q = bV
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ic {
		goto bk
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = id
	if id != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ie {
		goto bl
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ig
	if ig != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	if ib == 1 {
		goto dW
	}
	am = g
	b0 = n
	goto au
dT:
	h8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h8 == 0 {
		goto bm
	}
	mH = m.G8
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_GivenExceptionMatches(m, h8, mI)
	a = m.M
	if mJ != 0 {
		goto dX
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h9
	p = h9
	q = bV
	goto a
bm:
	dl = Fn1012(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dl
	if dl == 0 {
		p = bf
		q = bV
		goto a
	}
	bh = dl
	goto dV
dX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dW:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ih
	ii = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
	dm = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[7])))
	mL = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, mK, dm, mL)
	a = m.M
	if bi == ih {
		goto dY
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ij {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ij + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bi
	af = bi
d0:
	mP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mQ = m.G32
	if mP == mQ {
		goto d1
	}
	bj = af
	aC = 0
	iq = b + 316
	ir = -2147483647
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aC
	o = Fn1001(m, bj, iq, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	if aC == 0 {
		goto ad
	}
	is = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < is {
		goto ad
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = it
	if it != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bY
	iu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iu {
		goto bn
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iv
	if iv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bn:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iw
	ag = 1409
	if o == iw {
		p = bY
		q = ag
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mR = m.G16
	if ix == mR {
		goto d3
	}
	mS = m.G22
	if ix != mS {
		goto d4
	}
	iy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iy != 2 {
		bk = iy
		goto bo
	}
	iz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iA {
		iB = iz
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iA + 1
	mT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	iB = mT
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bZ
	do = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iC {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = iC + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = do
	dr = bZ
bp:
	iI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iI {
		goto bq
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iJ
	if iJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	aE = dr
ae:
	iW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iW {
		goto br
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iX
	if iX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
br:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i0 {
		goto bs
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i1
	if i1 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	m8 = Fn1254(m, d, aE)
	a = m.M
	if m8 == -1 {
		goto dS
	}
	am = iZ
	b0 = aE
	goto au
dY:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto bt
	}
	mM = m.G8
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, ik, mN)
	a = m.M
	if mO != 0 {
		goto d7
	}
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = il
	p = il
	q = 1409
	goto a
bt:
	dn = Fn1012(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dn
	if dn != 0 {
		af = dn
		goto d0
	}
	p = 0
	q = 1409
	goto a
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
d1:
	bW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	im = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < im {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = im + 1
d8:
	in = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < in {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = in + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bX
	io = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < io {
		goto bu
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ip
	if ip != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bu:
	bj = bX
	aC = bW
	iq = b + 312
	ir = 2
	goto d2
d4:
	z = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if z == 0 {
		p = bY
		q = ag
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iK {
		goto bv
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iL
	if iL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bv:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ds
	m1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(m1)+112))
	aD = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
	if aD == ds {
		iN = ds
		goto ea
	}
	iM = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	if iM != 0 {
		goto eb
	}
	iN = 1
ea:
	iO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iO {
		goto bw
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iP
	if iP != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bw:
	iQ = 0
	m2 = Fn1263(m)
	a = m.M
	if m2 != 0 {
		p = iQ
		q = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iN
	iR = m.G1
	if aD != 0 {
		goto ec
	}
	iS = 26280
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iR + iS
	m3 = m.G39
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, iR+49410, b+32)
	a = m.M
	p = iQ
	q = ag
	goto a
ee:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bl
	iG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iG {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iG + 1
ef:
	dq = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dq
	iH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iH {
		dr = bl
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = iH + 1
	dr = bl
	goto bp
bo:
	if bk < 3 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mU = m.G1
	mV = m.G39
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+98481, b)
	a = m.M
	p = bY
	q = ag
	goto a
d3:
	iD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iD == 2 {
		goto ee
	}
	bk = iD
	goto bo
eg:
	dp = 0
	if bk < dp {
		p = dp
		q = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bk
	iE = m.G1
	if bk == 1 {
		goto eh
	}
	iF = 26280
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iE + iF
	mY = m.G39
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, iE+49410, b+16)
	a = m.M
	p = dp
	q = ag
	goto a
eh:
	iF = 99017
	goto ei
eb:
	iT = 0
	m6 = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	m7 = Fn1266(m, m6, 2)
	a = m.M
	if iT <= m7 {
		goto ej
	}
	i6 = 0
	i7 = iT
	i8 = ag
	i9 = z
	goto bi
ec:
	iS = 99017
	goto ed
ej:
	iU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iU {
		aE = aD
		goto ae
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iV
	if iV != 0 {
		aE = aD
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aE = aD
	goto ae
b0:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i2 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i2 + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = d
	i3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i3 {
		du = b1
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = i3 + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	du = m9
el:
	*(*int32)(unsafe.Add(a, uint32(du)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	cd = d
	ce = du
	cf = am
	cg = b0
	goto ah
cB:
	jf = 99017
	goto cC
}
func Fn1341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dq, j4, b, j5, ct, cu, dr, cv, j6, j7, ak, bJ, j8, j9, ka, bK int32
	var ds, d, dt, du, kb, cw, kc, a2, dv, bL, kd, ke, kf, dw, dx, dy int32
	var kg, kh, ki, dz, L, kj, kk, cx, cy, dA, dB, dC, dD, aB, a3, dE int32
	var dF, dG, l, dH, dI, dJ, dK, kl, dL, km, kn, ko, kp, kq, dM, dN int32
	var kr, dO, dP, ks, kt, ku, U, kv, dQ, kw, dR, kx, ky, C, kz, dS int32
	var dT, kA, aC, dU, kB, kC, dV, V, dW, dX, kD, dY, kE, kF, dZ, kG int32
	var kH, kI, kJ, d0, kK, kL, kM, cz, cA, d1, d2, d3, d4, cB, a4, d5 int32
	var d6, a5, d7, d8, d9, ea, eb, kN, cC, ec, ed, kO, ee, ef, cD, eg int32
	var cE, kP, al, eh, kQ, cF, kR, a6, ei, ej, kS, kT, kU, kV, kW, ek int32
	var am, el, em, kX, en, eo, ep, eq, kY, er, kZ, cG, k0, a7, es, et int32
	var k1, k2, k3, k4, k5, eu, N, k6, k7, cH, cI, ev, ew, ex, ey, a8 int32
	var ez, aD, eA, p, eB, eC, eD, eE, eF, k8, eG, k9, la, eH, eI, bM int32
	var eJ, lb, eK, cJ, eL, eM, a9, lc, ld, le, lf, lg, cK, lh, eN, eO int32
	var eP, li, lj, lk, ll, bN, eQ, cL, eR, cM, eS, eT, ba, bb, eU, eV int32
	var lm, y, eW, eX, eY, ln, cN, W, bc, eZ, lo, lp, lq, e0, e1, e2 int32
	var e3, e4, r, x, lr, e5, ls, e6, lt, e7, e8, lu, lv, lw, lx, e9 int32
	var fa, g, c, cO, s, ly, lz, X, lA, fb, lB, fc, lC, lD, D, cP int32
	var fd, fe, lE, aE, ff, lF, lG, fg, Y, fh, fi, fj, lH, lI, fk, lJ int32
	var lK, lL, lM, fl, lN, lO, cQ, cR, fm, fn, fo, fp, fq, cS, fr, bd int32
	var be, fs, ft, fu, fv, fw, cT, fx, fy, cU, cV, fz, lP, fA, lQ, lR int32
	var lS, lT, bf, cW, fB, fC, lU, fD, lV, lW, lX, lY, lZ, fE, l4, fF int32
	var l5, bg, fG, l6, fH, bh, fI, fJ, cX, an, fK, l7, cY, l8, bi, fL int32
	var fM, l9, ma, mb, fN, ao, fO, fP, fQ, fR, fS, fT, mc, md, Z, me int32
	var fU, mf, fV, mg, mh, E, fW, fX, mi, aF, fY, mj, mk, cZ, aa, fZ int32
	var f0, f1, f2, ml, mm, f3, mn, mo, mp, mq, mr, ms, c0, c1, f4, f5 int32
	var f6, f7, bj, c2, f8, f9, bk, ga, gb, gc, gd, ge, c3, gf, gg, gh int32
	var gi, c4, gj, mt, c5, mu, bl, gk, gl, mv, mw, mx, gm, O, my, mz int32
	var c6, c7, gn, gp, gq, gr, aG, bm, gs, gt, q, gu, gv, gw, gx, gy int32
	var mA, mB, gz, gA, bO, gB, mC, gC, c8, gD, gE, bn, mD, mE, mF, mG int32
	var c9, gF, gG, gH, mH, mI, mJ, bP, gI, da, gJ, db, gK, gL, bo, bp int32
	var gM, gN, z, gO, gP, mK, dc, ab, bq, gQ, mL, mM, gR, gS, gT, gU int32
	var gV, f, e, gW, gX, mN, mO, mP, mQ, gY, gZ, g0, g1, g2, mR, mS int32
	var ac, mT, g3, mU, g4, mV, mW, F, g5, g6, g7, mX, aH, g8, mY, mZ int32
	var ad, g9, ha, hb, m0, m1, hc, m2, m3, m4, m5, m6, m7, dd, de, hd int32
	var he, hf, hg, df, br, hh, hi, bs, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, m8, hs, ap, ht, m9, dg, na, bt, hu, hv, nb, nc, nd, hw, aq int32
	var hx, hy, hz, hA, hB, t, hC, ne, hD, ae, hE, hF, hG, nf, ng, nh int32
	var ni, nj, nk, nl, nm, hH, hI, hJ, hK, hL, nn, hM, hN, hO, no, np int32
	var nq, nr, ns, nt, nu, nv, hP, hQ, nw, hR, nx, hS, hT, ny, nz, hU int32
	var bQ, hV, nA, nB, hW, nC, nD, hX, bR, nE, hY, nF, hZ, nG, nH, v int32
	var n, w, h0, nI, dh, nJ, bu, h1, h2, nK, nL, nM, h3, P, nN, nO int32
	var di, dj, h4, h5, h6, h7, bv, h8, aI, h9, o, ia, ib, ic, id, ie int32
	var nP, nQ, ig, ih, bS, ii, nR, ij, dk, ik, il, bw, nS, nT, nU, nV int32
	var im, in, io, nW, nX, nY, bT, ip, dl, iq, dm, ir, is, bx, by, it int32
	var iu, A, iv, iw, nZ, dn, ar, bz, ix, n0, n1, iy, iz, iA, iB, iC int32
	var B, u, iD, iE, iF, iG, n2, as, iH, n3, iI, iJ, iK, n4, n5, n6 int32
	var n7, n8, n9, oa, ob, iL, iM, oc, od, iN, bU, iO, oe, of, og, oh int32
	var iP, bV, iQ, iR, bW, iS, iT, bX, bY, bZ, b0, b1, iU, iV, iW, oi int32
	var iX, iY, oj, ok, ol, af, ag, ah, ai, aj, iZ, b2, b3, b4, Q, R int32
	var S, T, i0, i1, i2, i3, i4, om, i5, i6, on, oo, op, b5, b6, b7 int32
	var b8, b9, i7, i8, i9, ja, jb, oq, or, jc, jd, os, ot, ou, ov, ca int32
	var cb, cc, cd, ce, je, jf, h, i, j, k, jg, jh, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, aJ int32
	var cf, cg, ch, ci, cj, ck, cl, jB, jC, at, au, av, aw, ax, ay, az int32
	var jD, jE, jF, jG, jH, jI, aK, aL, aM, aN, aO, aP, aQ, jJ, jK, bA int32
	var bB, bC, bD, bE, bF, aR, aS, aT, aU, aV, aW, jL, jM, aX, aY, aZ int32
	var a0, a1, G, H, I, J, K, jN, jO, cm, cn, co, cp, jP, jQ, jR int32
	var jS, do, dp, bG, bH, jT, jU, jV, jW, jX, jY, cq, cr, jZ, j0, aA int32
	var cs, j1, j2, j3, bI int32
	var ow int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ka, kf, kJ, lf, lk, lM, mq, mG, mJ, m5, nj, ns, nV, nY, n8, ol
	_, _ = op, ou
	dq = 0
	j4 = m.G0
	b = j4 - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dq
	j5 = m.G1
	ow = *(*int64)(unsafe.Add(a, uint32(j5)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ow
	if l3 == dq {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ct < 0 {
		goto e
	}
	if ct == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto bw
	default:
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b+272))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bL + 40524
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bL + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL + 99017
	kd = m.G26
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, bL+98397, b+256)
	a = m.M
e:
	j3 = m.G1
	Fn1009(m, j3+40497, 1806, j3+2354)
	a = m.M
	bI = 0
j:
	m.G0 = b + 320
	return bI
k:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cs == 0 {
		bI = aA
		goto j
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j1 {
		bI = aA
		goto j
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = j2
	if j2 != 0 {
		bI = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bI = aA
	goto j
Q:
	jZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jZ {
		aA = cr
		goto k
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j0
	if j0 != 0 {
		aA = cr
		goto k
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	aA = cr
	goto k
R:
	jT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jT {
		goto S
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jU
	if jU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if bG == 0 {
		goto C
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jV {
		goto C
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jW
	if jW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	if bH == 0 {
		goto D
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jX {
		goto D
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jY
	if jY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	if do == 0 {
		aA = dp
		goto k
	}
	cq = do
	cr = dp
	goto Q
T:
	do = jQ
	dp = 0
	bG = jR
	bH = jS
	goto R
l:
	jP = m.G1
	Fn1009(m, jP+40497, cp, jP+2354)
	a = m.M
	jQ = cm
	jR = cn
	jS = co
	goto T
c:
	jN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jN {
		cm = G
		cn = I
		co = J
		cp = K
		goto l
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jO
	if jO != 0 {
		cm = G
		cn = I
		co = J
		cp = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cm = G
	cn = I
	co = J
	cp = K
	goto l
g:
	if aY == 0 {
		cm = aX
		cn = aZ
		co = a0
		cp = a1
		goto l
	}
	G = aX
	H = aY
	I = aZ
	J = a0
	K = a1
	goto c
m:
	jL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jL {
		aX = aR
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		goto g
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jM
	if jM != 0 {
		aX = aR
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aX = aR
	aY = aS
	aZ = aT
	a0 = aV
	a1 = aW
	goto g
n:
	if bD == 0 {
		aX = bA
		aY = bB
		aZ = bC
		a0 = bE
		a1 = bF
		goto g
	}
	aR = bA
	aS = bB
	aT = bC
	aU = bD
	aV = bE
	aW = bF
	goto m
o:
	jJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jJ {
		bA = aK
		bB = aL
		bC = aM
		bD = aN
		bE = aO
		bF = aQ
		goto n
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jK
	if jK != 0 {
		bA = aK
		bB = aL
		bC = aM
		bD = aN
		bE = aO
		bF = aQ
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bA = aK
	bB = aL
	bC = aM
	bD = aN
	bE = aO
	bF = aQ
	goto n
U:
	jI = 0
	aK = jD
	aL = jE
	aM = jF
	aN = jI
	aO = jI
	aP = jG
	aQ = jH
	goto o
f:
	if ay == 0 {
		bA = at
		bB = au
		bC = av
		bD = aw
		bE = ax
		bF = az
		goto n
	}
	aK = at
	aL = au
	aM = av
	aN = aw
	aO = ax
	aP = ay
	aQ = az
	goto o
p:
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jB {
		goto V
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jC
	if jC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	at = ci
	au = cf
	av = cg
	aw = ch
	ax = cl
	ay = ck
	az = cj
	goto f
W:
	jA = 0
	aJ = ju
	cf = jA
	cg = jv
	ch = jA
	ci = jw
	cj = jx
	ck = jy
	cl = jz
	goto p
X:
	ju = jq
	jv = jr
	jw = jp
	jx = js
	jy = 0
	jz = jt
	goto W
Y:
	jp = d
	jq = al
	jr = jo
	js = 1816
	jt = 0
	goto X
Z:
	aJ = jh
	cf = ji
	cg = jj
	ch = 0
	ci = jk
	cj = jl
	ck = jm
	cl = jn
	goto p
a:
	jg = m.G1
	Fn1009(m, jg+40497, i, jg+2354)
	a = m.M
	jQ = h
	jR = j
	jS = k
	goto T
aa:
	if dP != 0 {
		goto by
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[9])))
	ku = m.G5
	U = Fn998(m, kt)
	a = m.M
	if U != 0 {
		goto bz
	}
	h = d
	i = 1814
	j = ku
	k = 0
	goto a
E:
	dO = m.G1
	Fn1009(m, dO+40497, 1810, dO+2354)
	a = m.M
	cq = d
	cr = 0
	goto Q
F:
	kj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kk = m.G32
	if kj == kk {
		goto bA
	}
	aB = 0
	a3 = L
	dE = b + 316
	dF = -2147483648
bB:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aB
	l = Fn1001(m, a3, dE, dF)
	a = m.M
	if aB == dG {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto ab
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dK
	if dK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ab:
	if l == 0 {
		goto E
	}
	kl = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < dL {
		goto bC
	}
	km = m.G5
	*(*int32)(unsafe.Add(a, uint32(km))) = dL + 1
bC:
	kn = m.G33
	if d == kn {
		goto ac
	}
	ko = m.G34
	if d == ko {
		goto ac
	}
	kp = m.G5
	if d != kp {
		goto bD
	}
ac:
	kq = m.G33
	dP = base.B2i32(d == kq)
	goto aa
bE:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bF
	}
	kg = m.G8
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, dy, kh)
	a = m.M
	if ki == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dz = Fn1012(m, cw)
	a = m.M
	if dz == 0 {
		goto E
	}
	L = dz
	goto F
bG:
	if ak == 0 {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dw {
		goto e
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dx
	if dx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
H:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dt + 1
bH:
	du = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	cw = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[12])))
	kc = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kb, cw, kc)
	a = m.M
	if a2 == 0 {
		goto bE
	}
	dv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dv {
		L = a2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dv + 1
	L = a2
	goto F
O:
	if l2 != 1 {
		goto bx
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ds {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ds + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bK
	d = bK
	goto H
P:
	cv = 0
	j6 = m.G1
	j7 = Fn1155(m, l3, l1+l2<<2, b+312, cv, b+308, l2, ct, j6+40524, cv)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if j7 < cv {
		goto bG
	}
	if l2 != 0 {
		d = ak
		goto H
	}
	if ak != 0 {
		d = ak
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+304))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bJ + 40524
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bJ + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bJ + 99017
	j8 = m.G26
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, bJ+98397, b+288)
	a = m.M
	goto e
bw:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dr {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dr + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cu
	goto P
bA:
	cx = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dA + 1
bK:
	dB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dB + 1
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	aB = cy
	a3 = cx
	dE = b + 312
	dF = 1
	goto bB
bD:
	dM = 0
	dN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	kr = m.G5
	if dM <= dN {
		dP = dN
		goto aa
	}
	h = d
	i = 1813
	j = kr
	k = dM
	goto a
ae:
	h = d
	i = 1817
	j = jf
	k = 0
	goto a
q:
	je = 0
	at = ca
	au = je
	av = cb
	aw = je
	ax = cc
	ay = ce
	az = cd
	goto f
af:
	i8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i8 {
		goto ag
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i9
	if i9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	ja = 1817
	jb = 0
	oq = m.G5
	or = Fn1263(m)
	a = m.M
	if or != 0 {
		ca = d
		cb = oq
		cc = jb
		cd = ja
		ce = W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = i7
	jc = m.G1
	if W != 0 {
		goto bM
	}
	jd = 26280
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jc + jd
	os = m.G39
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, jc+49410, b+240)
	a = m.M
	ov = m.G5
	ca = d
	cb = ov
	cc = jb
	cd = ja
	ce = W
	goto q
ah:
	G = g
	H = an
	I = c
	J = 0
	K = 1822
	goto c
I:
	h = g
	i = 1825
	j = c
	k = 0
	goto a
r:
	aR = b5
	aS = 0
	aT = b6
	aU = b7
	aV = b8
	aW = b9
	goto m
ai:
	i1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i1 {
		goto aj
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i2
	if i2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	i3 = 1825
	i4 = 0
	om = Fn1263(m)
	a = m.M
	if om != 0 {
		ca = g
		cb = c
		cc = i4
		cd = i3
		ce = ab
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i0
	i5 = m.G1
	if ab != 0 {
		goto bO
	}
	i6 = 26280
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i5 + i6
	on = m.G39
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, i5+49410, b+192)
	a = m.M
	ca = g
	cb = c
	cc = i4
	cd = i3
	ce = ab
	goto q
b:
	h = Q
	i = R
	j = S
	k = T
	goto a
s:
	aR = f
	aS = b2
	aT = c
	aU = b3
	aV = e
	aW = b4
	goto m
ak:
	b2 = 0
	b3 = ap
	b4 = 1830
	goto s
al:
	Q = f
	R = 1835
	S = iZ
	T = e
	goto b
J:
	Q = v
	R = 1836
	S = n
	T = w
	goto b
d:
	G = af
	H = ag
	I = ah
	J = aj
	K = ai
	goto c
am:
	iV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iV {
		goto an
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iW
	if iW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	oi = Fn1263(m)
	a = m.M
	if oi != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iU
	iX = m.G1
	if ar != 0 {
		goto bR
	}
	iY = 26280
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iX + iY
	oj = m.G39
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_Format(m, ok, iX+49410, b+80)
	a = m.M
bQ:
	at = v
	au = 0
	av = n
	aw = 0
	ax = w
	ay = ar
	az = 1836
	goto f
ao:
	h = B
	i = 1839
	j = n
	k = u
	goto a
t:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	h = bX
	i = bY
	j = bZ
	k = b0
	goto a
by:
	cE = 0
	kP = m.G5
	al = Fn1176(m, d, cE, cE)
	a = m.M
	if al != 0 {
		goto bT
	}
	h = d
	i = 1816
	j = kP
	k = cE
	goto a
bz:
	kv = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[10])))
	kw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if dR == 0 {
		goto bU
	}
	kx = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, U, dQ)
	a = m.M
	C = kx
bV:
	kz = m.G5
	if C != 0 {
		goto bW
	}
	jD = d
	jE = 0
	jF = kz
	jG = U
	jH = 1814
	goto U
bU:
	ky = m.Env.PyObject_GetAttr(m, U, dQ)
	a = m.M
	C = ky
	goto bV
bW:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	kA = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[13])))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dU {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aC
	dV = 0
	V = m.Env.PyObject_VectorcallMethod(m, kC, b+312, int32(-2147483646), dV)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto aq
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	kD = m.G5
	if V == 0 {
		G = d
		H = C
		I = kD
		J = dV
		K = 1815
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kE = m.G15
	if dY == kE {
		goto bY
	}
	kF = m.G5
	if V != kF {
		dZ = m.G1
		kG = *(*int32)(unsafe.Add(a, uint32(dY)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = dZ + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kG
		kH = m.G26
		kI = *(*int32)(unsafe.Add(a, uint32(kH)))
		kJ = m.Env.PyErr_Format(m, kI, dZ+26051, b)
		a = m.M
		d0 = 0
		kK = m.G5
		at = d
		au = C
		av = kK
		aw = d0
		ax = d0
		ay = V
		az = 1815
		goto f
	}
bY:
	kL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kM = m.G32
	if kL == kM {
		goto bZ
	}
	cB = 0
	a4 = C
	d5 = b + 316
	d6 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = V
	a5 = Fn1001(m, a4, d5, d6)
	a = m.M
	Fn975(m, cB)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d7 {
		goto ar
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d8
	if d8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	d9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d9 {
		goto as
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ea
	if ea != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
as:
	eb = 1814
	kN = m.G5
	cC = 0
	if a5 == cC {
		h = d
		i = eb
		j = kN
		k = cC
		goto a
	}
	ec = 0
	Fn1044(m, a5, ec, ec)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(a5)))
	kO = m.G5
	if 1073741823 < ed {
		h = d
		i = eb
		j = kO
		k = cC
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ee
	ef = 1814
	cD = 0
	eg = m.G5
	if ee == cD {
		bX = d
		bY = ef
		bZ = eg
		b0 = cD
		b1 = a5
		goto t
	}
	h = d
	i = ef
	j = eg
	k = cD
	goto a
bZ:
	cz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < d1 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = d1 + 1
b1:
	d2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < d2 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = d2 + 1
b2:
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	cB = cA
	a4 = cz
	d5 = b + 312
	d6 = 2
	goto b0
bT:
	eh = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	cF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[2])))
	kR = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, cF, kR)
	a = m.M
	if a6 == 0 {
		goto b3
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ei {
		am = a6
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ei + 1
	am = a6
au:
	el = 0
	em = m.Env.PySequence_Contains(m, am, al)
	a = m.M
	kX = m.G5
	if el <= em {
		goto b4
	}
	jh = al
	ji = am
	jj = kX
	jk = d
	jl = 1816
	jm = 0
	jn = el
	goto Z
b3:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto b5
	}
	kS = m.G8
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.G5
	kV = m.Env.PyErr_GivenExceptionMatches(m, ej, kT)
	a = m.M
	if kV == 0 {
		jo = kU
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	kW = m.G5
	ek = Fn1012(m, cF)
	a = m.M
	if ek == 0 {
		jo = kW
		goto Y
	}
	am = ek
	goto au
b4:
	en = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	ep = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aw:
	kY = m.G5
	if em != 1 {
		g = d
		c = kY
		goto ax
	}
	er = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	cG = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[7])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cG, k0)
	a = m.M
	if a7 == 0 {
		goto b6
	}
	es = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < es {
		N = a7
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = es + 1
	N = a7
ay:
	k6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k7 = m.G32
	if k6 == k7 {
		goto b7
	}
	a8 = N
	ez = b + 316
	aD = 0
	eA = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aD
	p = Fn1001(m, a8, ez, eA)
	a = m.M
	if aD == 0 {
		goto K
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eC
	if eC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
K:
	eD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eD {
		goto az
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eE
	if eE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
az:
	eF = 0
	k8 = m.G5
	if p != 0 {
		goto b9
	}
	h = d
	i = 1817
	j = k8
	k = eF
	goto a
h:
	h0 = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[1])))
	dh = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[15])))
	nJ = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, nI, dh, nJ)
	a = m.M
	if bu == 0 {
		goto ca
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h1 {
		P = bu
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = h1 + 1
	P = bu
aA:
	nN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nO = m.G32
	if nN == nO {
		goto cb
	}
	bv = P
	h8 = b + 316
	aI = 0
	h9 = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aI
	o = Fn1001(m, bv, h8, h9)
	a = m.M
	if aI == 0 {
		goto L
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ia {
		goto L
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ib
	if ib != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	ic = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ic {
		goto aB
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = id
	if id != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aB:
	if o == 0 {
		goto J
	}
	ie = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nP = m.G16
	if ie == nP {
		goto cd
	}
	nQ = m.G22
	if ie != nQ {
		goto ce
	}
	ig = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ig != 2 {
		bw = ig
		goto aC
	}
	ih = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ii {
		ij = ih
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ii + 1
	nR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ij = nR
cf:
	dk = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ik <= 1073741823 {
		dm = dk
		ir = ik
		is = bS
		goto aD
	}
	bx = dk
	by = bS
aE:
	it = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < it {
		B = bx
		u = by
		goto u
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iu
	if iu == 0 {
		iA = bx
		iB = o
		iC = by
		goto aF
	}
	B = bx
	u = by
u:
	if w == 0 {
		goto M
	}
	iD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iD {
		goto M
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iE
	if iE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	iF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iF {
		goto aG
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iG
	if iG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	n2 = m.G5
	if n == n2 {
		goto v
	}
	as = m.Env.PyList_New(m, int32(1))
	a = m.M
	if as != 0 {
		goto cg
	}
	h = B
	i = 1838
	j = n
	k = u
	goto a
aH:
	if g2 != 0 {
		goto ch
	}
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[9])))
	ac = Fn998(m, mS)
	a = m.M
	if ac != 0 {
		goto ci
	}
	Q = f
	R = 1827
	S = c
	T = e
	goto b
cj:
	gZ = fy + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gZ
	g0 = 1819
	g1 = 0
	if gZ != 0 {
		h = r
		i = g0
		j = x
		k = g1
		goto a
	}
	bX = r
	bY = g0
	bZ = x
	b0 = g1
	b1 = be
	goto t
ck:
	fz = 0
	lP = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[16])))
	if s == fA {
		bh = fz
		goto w
	}
	lQ = m.G5
	if s != lQ {
		goto cl
	}
	bh = 1
w:
	fI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fI {
		goto aI
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fJ
	if fJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	if bh != 0 {
		goto cm
	}
	v = g
	n = c
	w = 0
	goto h
cn:
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[9])))
	X = Fn998(m, lz)
	a = m.M
	if X != 0 {
		goto co
	}
	cU = 1819
	cV = eF
aJ:
	h = r
	i = cU
	j = x
	k = cV
	goto a
ax:
	cO = 0
	s = Fn1176(m, g, cO, cO)
	a = m.M
	if s != 0 {
		goto ck
	}
	h = g
	i = 1821
	j = c
	k = cO
	goto a
b6:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto cp
	}
	k1 = m.G8
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.G5
	k4 = m.Env.PyErr_GivenExceptionMatches(m, et, k2)
	a = m.M
	if k4 == 0 {
		jf = k3
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	k5 = m.G5
	eu = Fn1012(m, cG)
	a = m.M
	if eu == 0 {
		jf = k5
		goto ae
	}
	N = eu
	goto ay
b7:
	cH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ev {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ev + 1
cq:
	ew = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ew {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ew + 1
cr:
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto aK
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aK:
	a8 = cH
	ez = b + 312
	aD = cI
	eA = 2
	goto b8
b9:
	eG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k9 = m.G16
	if eG == k9 {
		goto cs
	}
	la = m.G22
	if eG != la {
		goto ct
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eH != 2 {
		a9 = eH
		goto aL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eJ {
		eK = eI
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eJ + 1
	lb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eK = lb
cu:
	cJ = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if eL <= 1073741823 {
		cM = cJ
		eS = eL
		eT = bM
		goto aM
	}
	ba = cJ
	bb = bM
aN:
	eU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eU {
		r = ba
		x = bb
		goto x
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eV
	if eV == 0 {
		e2 = ba
		e3 = p
		e4 = bb
		goto aO
	}
	r = ba
	x = bb
x:
	lr = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < e5 {
		goto aP
	}
	ls = m.G5
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = e6
	if e6 != 0 {
		goto aP
	}
	lt = m.G5
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
aP:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e7 {
		goto aQ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e8
	if e8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	lu = m.G33
	if r == lu {
		goto aR
	}
	lv = m.G34
	if r == lv {
		goto aR
	}
	lw = m.G5
	if r != lw {
		goto cv
	}
aR:
	lx = m.G33
	fa = base.B2i32(r == lx)
cw:
	if fa == 0 {
		goto cn
	}
	g = r
	c = x
	goto ax
aO:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	r = e2
	x = e4
	goto x
cx:
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eX {
		goto aS
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eY
	if eY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	ln = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ln)+112))
	W = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if W != 0 {
		goto cy
	}
	i7 = 0
	goto af
aT:
	G = d
	H = p
	I = eW
	J = 0
	K = 1817
	goto c
ct:
	lm = m.G5
	y = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if y != 0 {
		goto cx
	}
	eW = lm
	goto aT
aM:
	*(*int32)(unsafe.Add(a, uint32(cM))) = eS + 1
	ba = cM
	bb = eT
	goto aN
cz:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eQ {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eQ + 1
cA:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741824 <= eR {
		ba = cL
		bb = bN
		goto aN
	}
	cM = cL
	eS = eR
	eT = bN
	goto aM
aL:
	if a9 < 3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	lc = m.G1
	ld = m.G39
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, lc+98481, b+208)
	a = m.M
	lg = m.G5
	eW = lg
	goto aT
cs:
	eM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eM == 2 {
		goto cz
	}
	a9 = eM
	goto aL
cB:
	cK = 0
	lh = m.G5
	eN = 1817
	if a9 < cK {
		G = d
		H = p
		I = lh
		J = cK
		K = eN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a9
	eO = m.G1
	if a9 == 1 {
		goto cC
	}
	eP = 26280
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eO + eP
	li = m.G39
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, eO+49410, b+224)
	a = m.M
	ll = m.G5
	G = d
	H = p
	I = ll
	J = cK
	K = eN
	goto c
cC:
	eP = 99017
	goto cD
cy:
	bc = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bc == 0 {
		i7 = 1
		goto af
	}
	eZ = 0
	lo = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	lp = Fn1266(m, lo, 2)
	a = m.M
	lq = m.G5
	if !(eZ <= lp) {
		aJ = bc
		cf = 0
		cg = lq
		ch = y
		ci = d
		cj = 1817
		ck = W
		cl = eZ
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		r = bc
		x = W
		goto x
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		r = bc
		x = W
		goto x
	}
	e2 = bc
	e3 = y
	e4 = W
	goto aO
cv:
	e9 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= e9 {
		fa = e9
		goto cw
	}
	h = r
	i = 1818
	j = x
	k = 0
	goto a
co:
	lA = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[10])))
	lB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if fc == 0 {
		goto cE
	}
	lC = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, X, fb)
	a = m.M
	D = lC
cF:
	if D != 0 {
		goto cG
	}
	cP = 0
	aK = r
	aL = cP
	aM = x
	aN = cP
	aO = cP
	aP = X
	aQ = 1819
	goto o
cE:
	lD = m.Env.PyObject_GetAttr(m, X, fb)
	a = m.M
	D = lD
	goto cF
cG:
	fd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fd {
		goto aU
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fe
	if fe != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	lE = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[13])))
	ff = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ff {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ff + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = x
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aE
	fg = 0
	Y = m.Env.PyObject_VectorcallMethod(m, lG, b+312, int32(-2147483646), fg)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fh {
		goto aV
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fi
	if fi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	if Y == 0 {
		b5 = r
		b6 = x
		b7 = D
		b8 = fg
		b9 = 1820
		goto r
	}
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lH = m.G15
	if fj == lH {
		goto cI
	}
	lI = m.G5
	if Y != lI {
		fk = m.G1
		lJ = *(*int32)(unsafe.Add(a, uint32(fj)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = fk + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = lJ
		lK = m.G26
		lL = *(*int32)(unsafe.Add(a, uint32(lK)))
		lM = m.Env.PyErr_Format(m, lL, fk+26051, b+16)
		a = m.M
		fl = 0
		at = r
		au = fl
		av = x
		aw = D
		ax = fl
		ay = Y
		az = 1820
		goto f
	}
cI:
	lN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lO = m.G32
	if lN == lO {
		goto cJ
	}
	fq = b + 316
	cS = 0
	fr = -2147483647
	bd = D
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = Y
	be = Fn1001(m, bd, fq, fr)
	a = m.M
	Fn975(m, cS)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto aW
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aW:
	fu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fu {
		goto aX
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fv
	if fv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aX:
	fw = 1819
	cT = 0
	if be == cT {
		cU = fw
		cV = cT
		goto aJ
	}
	fx = 0
	Fn1044(m, be, fx, fx)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(be)))
	if fy <= 1073741823 {
		goto cj
	}
	cU = fw
	cV = cT
	goto aJ
cJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fm {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fm + 1
cL:
	fn = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fn {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fn + 1
cM:
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fo {
		goto aY
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aY:
	fq = b + 312
	cS = cR
	fr = 2
	bd = cQ
	goto cK
cl:
	lR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lS = m.G15
	if lR != lS {
		goto cN
	}
	lT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if lT != 1 {
		goto cO
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cW = bf & 32
	fB = int32(uint32(bf)>>2) & 7
	if fB == 1 {
		goto cP
	}
	if fB != 2 {
		goto cQ
	}
	if cW == 0 {
		goto cR
	}
	if bf&64 != 0 {
		goto cS
	}
	fC = 28
cT:
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(s+fC))))
	bg = lU
y:
	if bg == 60 {
		bh = fz
		goto w
	}
cO:
	bh = 1
	goto w
cN:
	fG = 0
	l6 = m.Env.PyObject_RichCompare(m, s, fA, int32(3))
	a = m.M
	fH = Fn1191(m, l6)
	a = m.M
	if fH < fG {
		aX = g
		aY = s
		aZ = c
		a0 = fG
		a1 = 1821
		goto g
	}
	bh = fH
	goto w
cQ:
	if cW == 0 {
		goto cU
	}
	if bf&64 != 0 {
		goto cV
	}
	fE = 28
cW:
	fF = s + fE
cX:
	l5 = *(*int32)(unsafe.Add(a, uint32(fF)))
	bg = l5
	goto y
cR:
	lY = *(*int32)(unsafe.Add(a, uint32(s)+28))
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(lY))))
	bg = lZ
	goto y
cP:
	if cW == 0 {
		goto cY
	}
	if bf&64 != 0 {
		goto cZ
	}
	fD = 28
c0:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(s+fD))))
	bg = lV
	goto y
cS:
	fC = 20
	goto cT
cY:
	lW = *(*int32)(unsafe.Add(a, uint32(s)+28))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	bg = lX
	goto y
cZ:
	fD = 20
	goto c0
cU:
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fF = l4
	goto cX
cV:
	fE = 20
	goto cW
cm:
	cX = 0
	an = Fn1176(m, g, cX, cX)
	a = m.M
	if an == 0 {
		h = g
		i = 1822
		j = c
		k = cX
		goto a
	}
	fK = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[1])))
	cY = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[17])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, l7, cY, l8)
	a = m.M
	if bi == 0 {
		goto c1
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fL {
		ao = bi
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fL + 1
	ao = bi
aZ:
	fO = 0
	fP = m.Env.PySequence_Contains(m, ao, an)
	a = m.M
	if fO <= fP {
		goto c2
	}
	aR = g
	aS = an
	aT = c
	aU = ao
	aV = fO
	aW = 1822
	goto m
c1:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto c3
	}
	l9 = m.G8
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_GivenExceptionMatches(m, fM, ma)
	a = m.M
	if mb == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fN = Fn1012(m, cY)
	a = m.M
	if fN == 0 {
		goto ah
	}
	ao = fN
	goto aZ
c2:
	fQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fQ {
		goto a0
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fR
	if fR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a0:
	fS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a1:
	if fP != 1 {
		goto c4
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[9])))
	Z = Fn998(m, md)
	a = m.M
	if Z != 0 {
		goto c5
	}
	h = g
	i = 1823
	j = c
	k = 0
	goto a
c4:
	gj = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	c5 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[18])))
	mu = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mt, c5, mu)
	a = m.M
	if bl == 0 {
		goto c6
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gk {
		O = bl
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gk + 1
	O = bl
a2:
	my = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mz = m.G32
	if my == mz {
		goto c7
	}
	aG = 0
	bm = O
	gs = b + 316
	gt = -2147483647
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aG
	q = Fn1001(m, bm, gs, gt)
	a = m.M
	if aG == 0 {
		goto N
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gu {
		goto N
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gv
	if gv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	gw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gw {
		goto a3
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gx
	if gx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a3:
	if q == 0 {
		goto I
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mA = m.G16
	if gy == mA {
		goto c9
	}
	mB = m.G22
	if gy != mB {
		goto da
	}
	gz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gz != 2 {
		bn = gz
		goto a4
	}
	gA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gB {
		gC = gA
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gB + 1
	mC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gC = mC
db:
	c8 = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(c8)))
	if gD <= 1073741823 {
		db = c8
		gK = gD
		gL = bO
		goto a5
	}
	bo = c8
	bp = bO
a6:
	gM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gM {
		f = bo
		e = bp
		goto z
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gN
	if gN == 0 {
		gT = bo
		gU = q
		gV = bp
		goto a7
	}
	f = bo
	e = bp
z:
	gW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gW {
		goto a8
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gX
	if gX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a8:
	mN = m.G33
	if f == mN {
		goto a9
	}
	mO = m.G34
	if f == mO {
		goto a9
	}
	mP = m.G5
	if f != mP {
		goto dc
	}
a9:
	mQ = m.G33
	g2 = base.B2i32(f == mQ)
	goto aH
c5:
	me = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[10])))
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if fV == 0 {
		goto dd
	}
	mg = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, Z, fU)
	a = m.M
	E = mg
de:
	if E != 0 {
		goto df
	}
	jD = g
	jE = 0
	jF = c
	jG = Z
	jH = 1823
	goto U
dd:
	mh = m.Env.PyObject_GetAttr(m, Z, fU)
	a = m.M
	E = mh
	goto de
df:
	fW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fW {
		goto ba
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fX
	if fX != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	mi = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[13])))
	fY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fY {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fY + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aF
	cZ = 0
	aa = m.Env.PyObject_VectorcallMethod(m, mk, b+312, int32(-2147483646), cZ)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fZ {
		goto bb
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f0
	if f0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bb:
	f1 = 1824
	if aa == 0 {
		jp = g
		jq = E
		jr = c
		js = f1
		jt = cZ
		goto X
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ml = m.G15
	if f2 == ml {
		goto dh
	}
	mm = m.G5
	if aa != mm {
		f3 = m.G1
		mn = *(*int32)(unsafe.Add(a, uint32(f2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f3 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = mn
		mo = m.G26
		mp = *(*int32)(unsafe.Add(a, uint32(mo)))
		mq = m.Env.PyErr_Format(m, mp, f3+26051, b+96)
		a = m.M
		ju = E
		jv = c
		jw = g
		jx = f1
		jy = aa
		jz = cZ
		goto W
	}
dh:
	mr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ms = m.G32
	if mr == ms {
		goto di
	}
	bj = E
	c2 = 0
	f8 = b + 316
	f9 = -2147483647
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aa
	bk = Fn1001(m, bj, f8, f9)
	a = m.M
	Fn975(m, c2)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ga {
		goto bc
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gb
	if gb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bc:
	gc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gc {
		goto bd
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gd
	if gd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bd:
	ge = 1823
	c3 = 0
	if bk == c3 {
		h = g
		i = ge
		j = c
		k = c3
		goto a
	}
	gf = 0
	Fn1044(m, bk, gf, gf)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gg {
		h = g
		i = ge
		j = c
		k = c3
		goto a
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gh
	gi = 1823
	c4 = 0
	if gh == c4 {
		bX = g
		bY = gi
		bZ = c
		b0 = c4
		b1 = bk
		goto t
	}
	h = g
	i = gi
	j = c
	k = c4
	goto a
di:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < f4 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = f4 + 1
dk:
	f5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f5 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f5 + 1
dl:
	f6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f6 {
		goto be
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f7
	if f7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	bj = c0
	c2 = c1
	f8 = b + 312
	f9 = 2
	goto dj
c6:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto dm
	}
	mv = m.G8
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_GivenExceptionMatches(m, gl, mw)
	a = m.M
	if mx == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	gm = Fn1012(m, c5)
	a = m.M
	if gm == 0 {
		goto I
	}
	O = gm
	goto a2
c7:
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gn {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gn + 1
dn:
	gp = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gp {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gp + 1
do:
	gq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gq {
		goto bf
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gr
	if gr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bf:
	aG = c7
	bm = c6
	gs = b + 312
	gt = 2
	goto c8
a7:
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
	f = gT
	e = gV
	goto z
dp:
	gO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gO {
		goto bg
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gP
	if gP != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bg:
	mK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(mK)+112))
	ab = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if ab != 0 {
		goto dq
	}
	i0 = 0
	goto ai
bh:
	b5 = g
	b6 = c
	b7 = q
	b8 = 0
	b9 = 1825
	goto r
da:
	z = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if z != 0 {
		goto dp
	}
	goto bh
a5:
	*(*int32)(unsafe.Add(a, uint32(db))) = gK + 1
	bo = db
	bp = gL
	goto a6
dr:
	bP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gI {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gI + 1
ds:
	da = *(*int32)(unsafe.Add(a, uint32(q)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741824 <= gJ {
		bo = da
		bp = bP
		goto a6
	}
	db = da
	gK = gJ
	gL = bP
	goto a5
a4:
	if bn < 3 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	mD = m.G1
	mE = m.G39
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_Format(m, mF, mD+98481, b+160)
	a = m.M
	goto bh
c9:
	gE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gE == 2 {
		goto dr
	}
	bn = gE
	goto a4
dt:
	c9 = 0
	gF = 1825
	if bn < c9 {
		b5 = g
		b6 = c
		b7 = q
		b8 = c9
		b9 = gF
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bn
	gG = m.G1
	if bn == 1 {
		goto du
	}
	gH = 26280
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gG + gH
	mH = m.G39
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, gG+49410, b+176)
	a = m.M
	b5 = g
	b6 = c
	b7 = q
	b8 = c9
	b9 = gF
	goto r
du:
	gH = 99017
	goto dv
dq:
	bq = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bq == 0 {
		i0 = 1
		goto ai
	}
	gQ = 0
	mL = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	mM = Fn1266(m, mL, 2)
	a = m.M
	if !(gQ <= mM) {
		jh = bq
		ji = z
		jj = c
		jk = g
		jl = 1825
		jm = ab
		jn = gQ
		goto Z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		f = bq
		e = ab
		goto z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		f = bq
		e = ab
		goto z
	}
	gT = bq
	gU = z
	gV = ab
	goto a7
dc:
	gY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= gY {
		g2 = gY
		goto aH
	}
	Q = f
	R = 1826
	S = c
	T = e
	goto b
ch:
	m8 = m.G5
	if c == m8 {
		goto A
	}
	hs = 0
	ap = Fn1176(m, e, hs, hs)
	a = m.M
	if ap != 0 {
		goto dw
	}
	Q = f
	R = 1830
	S = c
	T = e
	goto b
ci:
	mT = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[10])))
	mU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if g4 == 0 {
		goto dx
	}
	mV = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, ac, g3)
	a = m.M
	F = mV
dy:
	if F != 0 {
		goto dz
	}
	g5 = 0
	aK = f
	aL = g5
	aM = c
	aN = g5
	aO = e
	aP = ac
	aQ = 1827
	goto o
dx:
	mW = m.Env.PyObject_GetAttr(m, ac, g3)
	a = m.M
	F = mW
	goto dy
dz:
	g6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g6 {
		goto bi
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g7
	if g7 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bi:
	mX = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[13])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g8 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = g8 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
	ad = m.Env.PyObject_VectorcallMethod(m, mZ, b+312, int32(-2147483646), int32(0))
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g9 {
		goto bj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ha
	if ha != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bj:
	if ad == 0 {
		af = f
		ag = F
		ah = c
		ai = 1828
		aj = e
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m0 = m.G15
	if hb == m0 {
		goto dB
	}
	m1 = m.G5
	if ad != m1 {
		hc = m.G1
		m2 = *(*int32)(unsafe.Add(a, uint32(hb)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = hc + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = m2
		m3 = m.G26
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
		m5 = m.Env.PyErr_Format(m, m4, hc+26051, b+112)
		a = m.M
		at = f
		au = F
		av = c
		aw = 0
		ax = e
		ay = ad
		az = 1828
		goto f
	}
dB:
	m6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m7 = m.G32
	if m6 == m7 {
		goto dC
	}
	df = 0
	br = F
	hh = b + 316
	hi = -2147483647
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ad
	bs = Fn1001(m, br, hh, hi)
	a = m.M
	Fn975(m, df)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hj {
		goto bk
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hk
	if hk != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bk:
	hl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hl {
		goto bl
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hm
	if hm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bl:
	hn = 1827
	if bs == 0 {
		Q = f
		R = hn
		S = c
		T = e
		goto b
	}
	ho = 0
	Fn1044(m, bs, ho, ho)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hp {
		Q = f
		R = hn
		S = c
		T = e
		goto b
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hq
	hr = 1827
	if hq == 0 {
		bX = f
		bY = hr
		bZ = c
		b0 = e
		b1 = bs
		goto t
	}
	h = f
	i = hr
	j = c
	k = e
	goto a
dC:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	de = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hd {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = hd + 1
dE:
	he = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < he {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = he + 1
dF:
	hf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hf {
		goto bm
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hg
	if hg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bm:
	df = de
	br = dd
	hh = b + 312
	hi = 2
	goto dD
A:
	ny = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nz = m.G22
	if ny != nz {
		goto dG
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hU <= bQ {
		goto bn
	}
	if bQ <= hU>>1 {
		goto bn
	}
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hV {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hV + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bQ + 1
	nA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(nA+bQ<<2))) = e
dI:
	nH = m.G5
	v = f
	n = nH
	w = e
	goto h
dw:
	ht = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[1])))
	dg = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[19])))
	na = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, m9, dg, na)
	a = m.M
	if bt == 0 {
		goto dJ
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hu {
		aq = bt
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hu + 1
	aq = bt
bo:
	hx = m.Env.PyObject_IsInstance(m, ap, aq)
	a = m.M
	if hx != -1 {
		goto dK
	}
	b2 = aq
	b3 = ap
	b4 = 1830
	goto s
dJ:
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto dL
	}
	nb = m.G8
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, hv, nc)
	a = m.M
	if nd == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	hw = Fn1012(m, dg)
	a = m.M
	if hw == 0 {
		goto ak
	}
	aq = hw
	goto bo
dK:
	hy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hy {
		goto bp
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hz
	if hz != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bp:
	hA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hA {
		goto bq
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hB
	if hB != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if hx == 0 {
		goto dM
	}
	if t != 0 {
		goto dN
	}
	Q = f
	R = 1831
	S = c
	T = e
	goto b
i:
	nw = m.G5
	hR = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < hR {
		goto dO
	}
	nx = m.G5
	*(*int32)(unsafe.Add(a, uint32(nx))) = hR + 1
dO:
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hS {
		goto A
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hT
	if hT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto A
br:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto i
dM:
	if t != 0 {
		goto dP
	}
	Q = f
	R = 1833
	S = c
	T = e
	goto b
dN:
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hC {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hC + 1
dQ:
	ne = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(ne))) = c
	hD = 0
	ae = Fn1176(m, e, hD, hD)
	a = m.M
	if ae == 0 {
		af = f
		ag = t
		ah = c
		ai = 1831
		aj = e
		goto d
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+56))
	if hF == 0 {
		goto dR
	}
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	if hG != 0 {
		goto dS
	}
dR:
	nf = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nf
	ng = m.G1
	nh = m.G26
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, ng+9702, b+144)
	a = m.M
	b2 = t
	b3 = ae
	b4 = 1831
	goto s
dS:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[20])))
	nm = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, ae, nl, t)
	a = m.M
	if !(0 <= nm) {
		b2 = t
		b3 = ae
		b4 = 1831
		goto s
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hH {
		goto bs
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hI
	if hI != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bs:
	hJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hJ {
		goto i
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hK
	if hK == 0 {
		goto br
	}
	goto i
dP:
	hL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hL {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hL + 1
dT:
	nn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(nn))) = c
	hM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+56))
	if hN == 0 {
		goto dU
	}
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	if hO != 0 {
		goto dV
	}
dU:
	no = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = no
	np = m.G1
	nq = m.G26
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, np+9702, b+128)
	a = m.M
	af = f
	ag = t
	ah = c
	ai = 1833
	aj = e
	goto d
dV:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[20])))
	nv = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, e, nu, t)
	a = m.M
	if !(0 <= nv) {
		af = f
		ag = t
		ah = c
		ai = 1833
		aj = e
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hP {
		goto i
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hQ
	if hQ != 0 {
		goto i
	}
	goto br
dG:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	hX = 0
	bR = m.Env.PyObject_VectorcallMethod(m, nD, b+312, int32(-2147483646), hX)
	a = m.M
	nE = m.G5
	if bR == hX {
		iZ = nE
		goto al
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bR)))
	nF = m.G5
	if 1073741823 < hY {
		v = f
		n = nF
		w = e
		goto h
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hZ
	nG = m.G5
	if hZ != 0 {
		v = f
		n = nG
		w = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto dI
bn:
	nB = m.Env.PyList_Append(m, l, e)
	a = m.M
	hW = m.G5
	if 0 <= nB {
		v = f
		n = hW
		w = e
		goto h
	}
	iZ = hW
	goto al
ca:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto dW
	}
	nK = m.G8
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_GivenExceptionMatches(m, h2, nL)
	a = m.M
	if nM == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	h3 = Fn1012(m, dh)
	a = m.M
	if h3 == 0 {
		goto J
	}
	P = h3
	goto aA
cb:
	di = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < h4 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = h4 + 1
dX:
	h5 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < h5 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = h5 + 1
dY:
	h6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h6 {
		goto bt
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h7
	if h7 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bt:
	bv = di
	h8 = b + 312
	aI = dj
	h9 = 2
	goto cc
aF:
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	B = iA
	u = iC
	goto u
ce:
	A = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if A != 0 {
		goto dZ
	}
	af = v
	ag = o
	ah = n
	ai = 1836
	aj = w
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(dm))) = ir + 1
	bx = dm
	by = is
	goto aE
d0:
	bT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ip {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ip + 1
d1:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741824 <= iq {
		bx = dl
		by = bT
		goto aE
	}
	dm = dl
	ir = iq
	is = bT
	goto aD
aC:
	if bw < 3 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	nS = m.G1
	nT = m.G39
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+98481, b+48)
	a = m.M
	af = v
	ag = o
	ah = n
	ai = 1836
	aj = w
	goto d
cd:
	il = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if il == 2 {
		goto d0
	}
	bw = il
	goto aC
d2:
	im = 1836
	if bw < 0 {
		af = v
		ag = o
		ah = n
		ai = im
		aj = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	in = m.G1
	if bw == 1 {
		goto d3
	}
	io = 26280
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = in + io
	nW = m.G39
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, in+49410, b+64)
	a = m.M
	af = v
	ag = o
	ah = n
	ai = im
	aj = w
	goto d
d3:
	io = 99017
	goto d4
dZ:
	iv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iv {
		goto bu
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iw
	if iw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bu:
	nZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	ar = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ar == 0 {
		iU = 0
		goto am
	}
	bz = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bz == 0 {
		iU = 1
		goto am
	}
	ix = 0
	n0 = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	n1 = Fn1266(m, n0, 2)
	a = m.M
	if !(ix <= n1) {
		aJ = A
		cf = ix
		cg = n
		ch = bz
		ci = v
		cj = 1836
		ck = ar
		cl = w
		goto p
	}
	iy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iy {
		B = bz
		u = ar
		goto u
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iz
	if iz != 0 {
		B = bz
		u = ar
		goto u
	}
	iA = bz
	iB = A
	iC = ar
	goto aF
v:
	oc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	od = m.G22
	if oc != od {
		goto d5
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iN <= bU {
		goto bv
	}
	if bU <= iN>>1 {
		goto bv
	}
	iO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iO {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = iO + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bU + 1
	oe = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(oe+bU<<2))) = u
B:
	bW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bW != 0 {
		goto d7
	}
	h = B
	i = 1840
	j = n
	k = u
	goto a
cg:
	iH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iH {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iH + 1
d8:
	n3 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n
	iI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+56))
	if iJ == 0 {
		goto d9
	}
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+8))
	if iK != 0 {
		goto ea
	}
d9:
	n4 = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n4
	n5 = m.G1
	n6 = m.G26
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_Format(m, n7, n5+9702, b+32)
	a = m.M
eb:
	G = B
	H = as
	I = n
	J = u
	K = 1838
	goto c
ec:
	iL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iL {
		goto v
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iM
	if iM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto v
ea:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[20])))
	ob = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, u, oa, as)
	a = m.M
	if 0 <= ob {
		goto ec
	}
	goto eb
d5:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	iP = 0
	bV = m.Env.PyObject_VectorcallMethod(m, oh, b+312, int32(-2147483646), iP)
	a = m.M
	if bV == iP {
		goto ao
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iQ {
		goto B
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iR
	if iR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto B
bv:
	of = m.Env.PyList_Append(m, l, u)
	a = m.M
	if 0 <= of {
		goto B
	}
	goto ao
d7:
	iS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iS {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = iS + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = l
	iT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iT {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iT + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = B
	do = B
	dp = bW
	bG = n
	bH = u
	goto R
bR:
	iY = 99017
	goto bS
bO:
	i6 = 99017
	goto bP
bM:
	jd = 99017
	goto bN
}
func Fn2949(m *base.Module, l0 int32) int32 {
	a := m.M
	var a4, kG, b, z, d7, bF, kH, kI, aK, d8, d9, ea, eb, ec, H, C int32
	var q, ed, ee, ef, eg, kJ, kK, eh, ei, bG, bH, kL, ej, cK, ek, el int32
	var em, en, a5, bI, f, cL, cM, bJ, I, D, J, K, L, kM, kN, eo int32
	var kO, cN, ep, cO, eq, cP, er, bK, cQ, es, kP, kQ, kR, bL, et, eu int32
	var bM, kS, kT, kU, kV, a6, a7, ev, ew, bN, bO, ex, ey, ez, eA, eB int32
	var eC, d, aL, eD, eE, eF, eG, kW, kX, N, eH, eI, cR, eJ, kY, kZ int32
	var k0, k1, eK, eL, eM, eN, eO, eP, eQ, eR, k2, k3, E, eS, eT, cS int32
	var S, eU, eV, k4, k5, g, eW, cT, eX, eY, eZ, T, e0, k6, k7, e1 int32
	var e2, bP, e3, k8, cU, cV, e4, k9, e5, cW, e6, e7, a8, la, lb, lc int32
	var ld, cX, e8, e9, le, lf, lg, a9, fa, cY, fb, cZ, fc, c0, fd, fe int32
	var r, ff, fg, fh, lh, bQ, ba, li, fi, lj, fj, lk, fk, ll, lm, fl int32
	var fm, fn, k, fo, fp, fq, s, fr, fs, ft, t, fu, fv, aM, ln, c1 int32
	var ae, lo, fw, c2, fx, c3, fy, lp, u, v, bR, fz, fA, lq, af, fB int32
	var lr, bS, fC, fD, fE, fF, fG, fH, bT, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, ls, lt, fS, fT, fU, bU, fV, fW, c4, bV, fX, fY, c5 int32
	var fZ, lu, ag, Y, lv, f0, lw, lx, ly, lz, lA, c6, f1, f2, c7, lB int32
	var f3, c8, f4, lC, lD, c9, f5, da, f6, f7, db, f8, f9, ga, bW, gb int32
	var gc, gd, bX, ge, gf, gg, gh, gi, gj, gk, gl, bY, gm, gn, gp, gq int32
	var bZ, gr, gs, gt, gu, b0, bb, lE, gv, dc, l, b1, gw, U, e, Z int32
	var h, lF, lG, gx, lH, dd, gy, de, gz, df, gA, b2, dg, gB, lI, lJ int32
	var lK, dh, gC, gD, c, di, gE, gF, lL, lM, lN, lO, gG, gH, gI, bc int32
	var lP, lQ, lR, lS, aN, gJ, dj, gK, gL, gM, gN, lT, lU, w, gO, gP int32
	var dk, dl, lV, ah, lW, lX, dm, lY, lZ, l1, dn, l2, l3, l4, do, gQ int32
	var l5, V, l6, l7, l8, l9, ma, dp, gR, gS, gT, b3, b4, gU, ai, gV int32
	var gW, aa, mb, dq, aj, mc, gX, dr, gY, ds, gZ, md, ak, x, A, g0 int32
	var g1, me, dt, mf, bd, g2, g3, mg, mh, mi, du, ab, mj, g4, mk, g5 int32
	var ml, mm, O, g6, g7, g8, mn, mo, aO, aP, g9, ha, dv, dw, hb, hc int32
	var ac, al, b5, b6, aQ, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, b7, hs, ht, hu, b8, hv, hw, b9, hx, hy, ca, hz int32
	var hA, ad, dx, hB, aR, hC, aS, hD, W, i, hE, mp, dy, mq, be, hF int32
	var hG, mr, ms, mt, hH, dz, hI, hJ, hK, aT, mu, mv, hL, cb, am, mw int32
	var hM, mx, hN, my, mz, n, hO, hP, mA, mB, mC, mD, hQ, mE, hR, dA int32
	var hS, dB, dC, hT, hU, dD, hV, mF, bf, hW, dE, dF, hX, mG, hY, dG int32
	var aU, mH, mI, mJ, cc, dH, hZ, dI, h0, mK, h1, dJ, h2, mL, h3, bg int32
	var dK, mM, cd, h4, h5, mN, mO, ce, h6, h7, h8, h9, ia, ib, cf, ic int32
	var bh, cg, y, id, mP, mQ, ie, dL, mR, ig, ih, mS, mT, mU, mV, mW int32
	var mX, mY, mZ, ii, ij, m0, j, ik, il, im, m1, m2, in, io, ip, iq int32
	var ir, m3, m4, m5, m6, dM, m7, dN, ch, is, p, it, m8, m9, iu, dO int32
	var iv, iw, ix, na, nb, nc, nd, ne, nf, ng, nh, bi, iy, iz, iA, F int32
	var iB, ni, nj, aV, dP, iC, iD, iE, nk, nl, nm, nn, no, np, nq, nr int32
	var iF, iG, ns, aW, o, iH, iI, nt, nu, nv, iJ, dQ, iK, iL, iM, nw int32
	var nx, ny, nz, nA, nB, iN, dR, iO, nC, aX, iP, G, iQ, iR, iS, iT int32
	var iU, iV, nD, dS, nE, bj, iW, iX, nF, nG, nH, iY, X, nI, iZ, nJ int32
	var i0, nK, nL, B, bk, i1, i2, i3, dT, nM, i4, bl, nN, bm, i5, i6 int32
	var nO, nP, dU, dV, i7, i8, i9, ja, aY, bn, jb, jc, nQ, jd, je, jf int32
	var jg, jh, ji, ci, jj, jk, jl, cj, jm, jn, jo, ck, jp, jq, jr, cl int32
	var js, jt, ju, cm, jv, jw, jx, jy, jz, jA, jB, nR, nS, nT, nU, nV int32
	var bo, bp, bq, jC, jD, jE, jF, jG, jH, jI, an, ao, ap, aq, ar, jJ int32
	var cn, jK, jL, jM, jN, jO, jP, jQ, jR, dW, dX, aZ, P, jS, co, jT int32
	var nW, nX, dY, dZ, d0, jU, br, bs, bt, cp, d1, d2, jV, jW, jX, nY int32
	var nZ, n0, n1, n2, Q, R, d3, jY, jZ, j0, j1, j2, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, cq, d4, cr, a0, a1, a2, a3, cs, ct, cu, cv, cw, cx, j3 int32
	var j4, j5, j6, cy, j7, j8, cz, j9, ka, cA, kb, kc, kd, ke, kf, kg int32
	var kh, ki, kj, d5, cB, cC, cD, cE, cF, cG, cH, cI, kk, kl, aD, aE int32
	var cJ, aF, aG, aH, aI, aJ, km, kn, ko, kp, kq, kr, ks, kt, ku, kv int32
	var kw, kx, ky, kz int32
	var n3, n4, kA, kB, n5, n6, kC, kD, n7, n8, kE, d6, kF int64
	var n9, oa, ob float64
	_, _, _, _, _ = ld, lg, mO, nV, n2
	a4 = 0
	kG = m.G0
	b = kG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	z = m.Env.PyList_New(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z != 0 {
		goto bS
	}
	eb = a4
	ec = 112
bT:
	H = 0
	cq = eb
	d4 = ec
	cr = H
	a0 = H
	a1 = H
	a2 = H
	a3 = H
	cs = H
	ct = H
	cu = H
	cv = H
	cw = H
aK:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cx == 0 {
		goto x
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < j3 {
		goto x
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = j4
	if j4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
x:
	if a3 == 0 {
		goto y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < j5 {
		goto y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = j6
	if j6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cy == 0 {
		goto z
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < j7 {
		goto z
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = j8
	if j8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
z:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cz == 0 {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < j9 {
		goto A
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ka
	if ka != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
A:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cA == 0 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kb {
		goto B
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kc
	if kc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
B:
	if a2 == 0 {
		goto C
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kd {
		goto C
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ke
	if ke != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	kf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kf {
		goto D
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kg
	if kg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if a0 == 0 {
		goto E
	}
	kh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kh {
		goto E
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ki
	if ki != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
E:
	kj = m.G1
	Fn2814(m, kj+5751, d4, kj+3024)
	a = m.M
	d5 = 0
	if z == d5 {
		aD = cq
		aE = cr
		cJ = d5
		aF = cs
		aG = ct
		aH = cu
		aI = cv
		aJ = cw
		goto F
	}
	cB = cq
	cC = cr
	cD = d5
	cE = cs
	cF = ct
	cG = cu
	cH = cv
	cI = cw
bU:
	kk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kk {
		aD = cB
		aE = cC
		cJ = cD
		aF = cE
		aG = cF
		aH = cG
		aI = cH
		aJ = cI
		goto F
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kl
	if kl != 0 {
		aD = cB
		aE = cC
		cJ = cD
		aF = cE
		aG = cF
		aH = cG
		aI = cH
		aJ = cI
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aD = cB
	aE = cC
	cJ = cD
	aF = cE
	aG = cF
	aH = cG
	aI = cH
	aJ = cI
F:
	if aJ == 0 {
		goto G
	}
	km = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < km {
		goto G
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kn
	if kn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
G:
	if aE == 0 {
		goto H
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ko {
		goto H
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kp
	if kp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	if aI == 0 {
		goto I
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kq {
		goto I
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kr
	if kr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ks {
		goto J
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kt
	if kt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if aG == 0 {
		goto K
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ku {
		goto K
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kv
	if kv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	if aF == 0 {
		goto L
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kw {
		goto L
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kx
	if kx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	if aD == 0 {
		goto M
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ky {
		goto M
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kz
	if kz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	m.G0 = b + 96
	return cJ
bV:
	C = 0
	q = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	if q == C {
		cq = bF
		d4 = ea
		cr = C
		a0 = C
		a1 = C
		a2 = C
		a3 = C
		cs = C
		ct = C
		cu = C
		cv = C
		cw = C
		goto aK
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ed {
		goto aL
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee
	if ee != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kJ = m.G22
	if eg == kJ {
		goto bW
	}
	kK = m.G16
	if eg != kK {
		goto bX
	}
bW:
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eh {
		bI = ef
		f = q
		cL = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eh + 1
	ei = 0
	bI = ei
	f = q
	cL = ei
aM:
	cM = b + 72
	bJ = 0
	I = bJ
	D = cL
	J = bJ
	K = bJ
	L = bJ
f:
	if bI != 0 {
		goto bY
	}
	kM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kN = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if kM != kN {
		goto bZ
	}
	if eo <= D {
		goto q
	}
	kO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(kO+D<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cN)))
	if ep < 1073741824 {
		cP = cN
		er = ep
		goto aN
	}
	bK = cN
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	d = bK
	aL = D + 1
b0:
	if I == 0 {
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eD {
		goto N
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eE
	if eE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
b1:
	eG = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	N = m.Env.PyObject_VectorcallMethod(m, kX, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto aP
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eI
	if eI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	eJ = 115
	if N == cR {
		Q = cR
		R = eJ
		goto a
	}
	kY = m.G33
	if N == kY {
		goto aQ
	}
	kZ = m.G34
	if N == kZ {
		goto aQ
	}
	k0 = m.G5
	if N != k0 {
		goto b2
	}
aQ:
	k1 = m.G33
	eM = base.B2i32(N == k1)
b3:
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto aR
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aR:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eP
	if eM == eP {
		I = d
		D = aL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ + 1
b4:
	eR = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	E = m.Env.PyObject_VectorcallMethod(m, k3, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto aS
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	S = 116
	if E == cS {
		Q = cS
		R = S
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eU {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eU + 1
b5:
	eV = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	g = m.Env.PyObject_VectorcallMethod(m, k5, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	eW = *(*int32)(unsafe.Add(a, uint32(E)))
	if eW < 1073741824 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
O:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	if g == T {
		Q = T
		R = S
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k6 = m.G16
	if e0 == k6 {
		goto b7
	}
	k7 = m.G22
	if e0 != k7 {
		goto b8
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e1 != 3 {
		a8 = e1
		goto aT
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e3 {
		cU = e2
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = e3 + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cU = k8
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < e4 {
		e5 = cU
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = e4 + 1
	k9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e5 = k9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < e6 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = e6 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	c0 = bP
aU:
	fd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fd {
		goto aV
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fe
	if fe != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	k = c0
P:
	if L == 0 {
		goto Q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fo {
		goto Q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fp
	if fp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fq
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == fq {
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fr {
		goto R
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fs
	if fs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == ft {
		goto S
	}
	fu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fu {
		goto S
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fv
	if fv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	c1 = ln
cc:
	ae = *(*int32)(unsafe.Add(a, uint32(c1)))
	if ae == 0 {
		goto cd
	}
	lo = m.G5
	if ae != lo {
		goto ce
	}
cd:
	fw = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if fw != 0 {
		c1 = fw
		goto cc
	}
	c2 = 0
	u = c2
	v = c2
	bR = c2
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	fA = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lq
	af = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[27])))
	if af == fz {
		goto cg
	}
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fB + 1
ch:
	lr = m.G11
	bS = m.Env.PyObject_Vectorcall(m, lr, cM, int32(-2147483647), af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fC {
		goto aW
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fD
	if fD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aW:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fE
	if bS == fE {
		goto g
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fF {
		goto aX
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fG
	if fG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aX:
	fH = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bR
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fI
	if bT == fI {
		goto T
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fJ {
		goto T
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fK
	if fK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
T:
	if u == 0 {
		goto U
	}
	fL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fL {
		goto U
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fM
	if fM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if v == 0 {
		goto V
	}
	fN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fN {
		goto V
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fO
	if fO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto aY
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aY:
	fR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ls = m.G22
	if fR == ls {
		goto ci
	}
	lt = m.G16
	if fR != lt {
		goto cj
	}
ci:
	fS = 0
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fT {
		dc = fS
		l = q
		b1 = fS
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fT + 1
	fU = 0
	dc = fU
	l = q
	b1 = fU
aZ:
	gw = 0
	U = d
	e = gw
	Z = dc
	h = gw
a0:
	if b1 != 0 {
		goto ck
	}
	lF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lG = m.G22
	gx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lF != lG {
		goto cl
	}
	if gx <= Z {
		goto r
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(lH+Z<<2)))
	gy = *(*int32)(unsafe.Add(a, uint32(dd)))
	if gy < 1073741824 {
		df = dd
		gA = gy
		goto a1
	}
	b2 = dd
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	c = b2
	di = Z + 1
cm:
	gE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gE {
		goto a3
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gF
	if gF != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	lL = m.G33
	if c == lL {
		goto a4
	}
	lM = m.G34
	if c == lM {
		goto a4
	}
	lN = m.G5
	if c != lN {
		goto cn
	}
a4:
	lO = m.G33
	gI = base.B2i32(c == lO)
co:
	if gI != 0 {
		goto cp
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lQ
	lR = m.G39
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	aN = Fn2806(m, lS, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn2790(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	gJ = 127
	if aN == bc {
		b3 = gJ
		b4 = bc
		goto W
	}
	dj = 0
	Fn2849(m, aN, dj, dj)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gK {
		goto a5
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gL
	if gL != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	b3 = gJ
	b4 = dj
W:
	gU = 0
	as = e
	at = b3
	au = c
	av = b4
	aw = gU
	ax = gU
	ay = l
	az = h
	aA = t
	aB = s
	aC = k
c:
	cq = as
	d4 = at
	cr = au
	a0 = av
	a1 = aw
	a2 = ax
	a3 = ay
	cs = az
	ct = aA
	cu = aB
	cv = aC
	cw = q
	goto aK
bS:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d7 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d7 + 1
cq:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	aK = m.Env.PyObject_VectorcallMethod(m, kI, b+68, int32(-2147483647), bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d8 {
		goto a6
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d9
	if d9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a6:
	ea = 113
	if aK != 0 {
		goto bV
	}
	eb = bF
	ec = ea
	goto bT
bX:
	bG = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if bG != 0 {
		goto cr
	}
	bH = 0
	ek = bH
	el = bH
	em = bH
	en = bH
cs:
	a5 = 0
	as = 0
	at = 114
	au = a5
	av = ek
	aw = el
	ax = em
	ay = en
	az = a5
	aA = a5
	aB = a5
	aC = a5
	goto c
cr:
	kL = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kL)+112))
	if ej != 0 {
		bI = ej
		f = bG
		cL = -1
		goto aM
	}
	cK = 0
	ek = cK
	el = cK
	em = cK
	en = bG
	goto cs
h:
	as = bv
	at = bw
	au = bu
	av = bx
	aw = by
	ax = bz
	ay = bA
	az = bB
	aA = bC
	aB = bD
	aC = bE
	goto c
a7:
	bu = d
	bv = jY
	bw = jZ
	bx = j0
	by = j1
	bz = j2
	bA = f
	bB = 0
	bC = J
	bD = K
	bE = L
	goto h
a:
	d3 = 0
	jY = Q
	jZ = R
	j0 = d3
	j1 = d3
	j2 = d3
	goto a7
X:
	jV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jV {
		goto a8
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jW
	if jW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a8:
	jX = 0
	nY = Fn2951(m)
	a = m.M
	if nY != 0 {
		Q = jX
		R = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d2
	nZ = m.G1
	n0 = m.G39
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_Format(m, n1, nZ+49410, b+48)
	a = m.M
	Q = jX
	R = S
	goto a
i:
	cp = 0
	bu = d
	bv = br
	bw = bs
	bx = cp
	by = cp
	bz = cp
	bA = bt
	bB = cp
	bC = t
	bD = s
	bE = k
	goto h
cj:
	gt = 125
	gu = 0
	b0 = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if b0 != 0 {
		goto ct
	}
	bb = 0
	bu = d
	bv = gu
	bw = gt
	bx = bb
	by = bb
	bz = bb
	bA = bb
	bB = bb
	bC = t
	bD = s
	bE = k
	goto h
cu:
	gl = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bR
	if bY == 0 {
		goto Y
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gm {
		goto Y
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gn
	if gn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Y:
	if u == 0 {
		goto Z
	}
	gp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gp {
		goto Z
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gq
	if gq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	bZ = 118
	if v == 0 {
		br = T
		bs = bZ
		bt = f
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gr {
		br = T
		bs = bZ
		bt = f
		goto i
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gs
	if gs != 0 {
		br = T
		bs = bZ
		bt = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	br = T
	bs = bZ
	bt = f
	goto i
a9:
	as = ex
	at = ey
	au = I
	av = ez
	aw = eA
	ax = eB
	ay = eC
	az = 0
	aA = J
	aB = K
	aC = L
	goto c
q:
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < et {
		goto ba
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eu
	if eu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ba:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kT
	kU = m.G39
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	a6 = Fn2806(m, kV, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	if a6 == bM {
		bN = bM
		goto aa
	}
	a7 = 0
	Fn2849(m, a6, a7, a7)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ev {
		bN = a7
		goto aa
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ew
	if ew != 0 {
		bN = a7
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	bN = a7
aa:
	bO = 0
	ex = bN
	ey = 124
	ez = bO
	eA = bO
	eB = bO
	eC = bO
	goto a9
bY:
	cQ = m.T0[bI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	if cQ != 0 {
		d = cQ
		aL = D
		goto b0
	}
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto q
	}
	kP = m.G37
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn2838(m, es, kQ)
	a = m.M
	if kR != 0 {
		goto cv
	}
	bL = 0
	ex = bL
	ey = 114
	ez = bL
	eA = bL
	eB = bL
	eC = f
	goto a9
aN:
	*(*int32)(unsafe.Add(a, uint32(cP))) = er + 1
	bK = cP
	goto aO
bZ:
	if eo <= D {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f+16+D<<2)))
	eq = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eq {
		bK = cO
		goto aO
	}
	cP = cO
	er = eq
	goto aN
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b2:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if eL < eK {
		Q = eK
		R = eJ
		goto a
	}
	eM = eL
	goto b3
b6:
	cT = eW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cT
	if cT == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eY = cT
cx:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eZ
	if eZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto O
cw:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto O
	}
	eY = eX
	goto cx
b8:
	r = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if r == 0 {
		Q = T
		R = S
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ff {
		goto bb
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fg
	if fg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bb:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fh
	lh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(lh)+112))
	ba = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	li = m.G1
	if ba != 0 {
		goto cy
	}
	d1 = fh
	d2 = li + 26280
	goto X
cz:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	fa = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fa {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fa + 1
cA:
	cY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cY
	fb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fb {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fb + 1
cB:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cZ
	fc = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fc {
		c0 = a9
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fc + 1
	c0 = a9
	goto aU
aT:
	if a8 < 4 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	la = m.G1
	lb = m.G39
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, la+98481, b+16)
	a = m.M
	Q = T
	R = S
	goto a
b7:
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e7 == 3 {
		goto cz
	}
	a8 = e7
	goto aT
cC:
	cX = 0
	if a8 < cX {
		Q = cX
		R = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	e8 = m.G1
	if a8 == 1 {
		goto cD
	}
	e9 = 26280
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e8 + e9
	le = m.G39
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, e8+49410, b+32)
	a = m.M
	Q = cX
	R = S
	goto a
cD:
	e9 = 99017
	goto cE
cy:
	fi = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fi
	lj = m.G1
	if fi == 0 {
		d1 = 1
		d2 = lj + 99017
		goto X
	}
	fj = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fj
	lk = m.G1
	if fj == 0 {
		d1 = 2
		d2 = lk + 26280
		goto X
	}
	fk = 0
	ll = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	lm = Fn2950(m, ll, 3)
	a = m.M
	if !(fk <= lm) {
		fl = 0
		jY = fl
		jZ = S
		j0 = fk
		j1 = fl
		j2 = r
		goto a7
	}
	fm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fm {
		k = ba
		goto P
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fn
	if fn != 0 {
		k = ba
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = ba
	goto P
ce:
	fx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fx + 1
cF:
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fy {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fy + 1
cG:
	lp = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	u = c3
	v = lp
	bR = ae
	goto cf
g:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c4
	bV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bV == c4 {
		goto ab
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fX {
		goto ab
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fY
	if fY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ab:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	fZ = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	lu = m.G39
	if fZ == c5 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(lu)))
	if ag == Y {
		goto ac
	}
	lv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lv)+84))
	if f0&67108864 == 0 {
		goto cH
	}
	lw = Fn2926(m, ag, Y)
	a = m.M
	c9 = lw
bc:
	if c9 == 0 {
		goto s
	}
ac:
	f5 = m.G1
	Fn2814(m, f5+5751, 118, f5+3024)
	a = m.M
	Fn2927(m, aM, b+92, b+88, b+80)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f6 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < f6 {
		goto bd
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = f7
	if f7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < f8 {
		goto be
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = f9
	if f9 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
be:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ga
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bW == ga {
		goto ad
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gb {
		goto ad
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gc
	if gc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ad:
	gd = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = bR
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ge
	if bX == ge {
		goto ae
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gf {
		goto ae
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gg
	if gg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ae:
	if u == 0 {
		goto af
	}
	gh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gh {
		goto af
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gi
	if gi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if v == 0 {
		I = d
		D = aL
		J = t
		K = s
		L = k
		goto f
	}
	gj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gj {
		I = d
		D = aL
		J = t
		K = s
		L = k
		goto f
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gk
	if gk != 0 {
		I = d
		D = aL
		J = t
		K = s
		L = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	I = d
	D = aL
	J = t
	K = s
	L = k
	goto f
cg:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bU == 0 {
		goto g
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fV {
		goto g
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fW
	if fW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto g
s:
	goto cu
cH:
	lx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+84))
	if -1 < ly {
		goto t
	}
	if -1 < f0 {
		goto t
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if lz&1073741824 == 0 {
		goto t
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if lA&64 == 0 {
		goto t
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if c6 == 0 {
		goto cI
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if f1 < 1 {
		goto s
	}
	f2 = f1
	c7 = c6 + 16
cJ:
	lB = *(*int32)(unsafe.Add(a, uint32(c7)))
	if lB == Y {
		goto ac
	}
	f3 = f2 + -1
	if f3 == 0 {
		goto s
	}
	f2 = f3
	c7 = c7 + 4
	goto cJ
t:
	lD = m.Env.PyErr_GivenExceptionMatches(m, ag, Y)
	a = m.M
	c9 = lD
	goto bc
cI:
	c8 = ag
cK:
	if c8 == 0 {
		goto cL
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c8)+128))
	if f4 != Y {
		c8 = f4
		goto cK
	}
	goto ac
cL:
	lC = m.G30
	c9 = base.B2i32(Y == lC)
	goto bc
ct:
	lE = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(lE)+112))
	if gv == 0 {
		br = gu
		bs = gt
		bt = b0
		goto i
	}
	dc = -1
	l = b0
	b1 = gv
	goto aZ
ag:
	jU = 0
	as = dY
	at = dZ
	au = c
	av = jU
	aw = dk
	ax = jU
	ay = l
	az = d0
	aA = t
	aB = s
	aC = k
	goto c
bf:
	dY = aZ
	dZ = 136
	d0 = P
	goto ag
u:
	jS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	co = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if jS <= co {
		goto bg
	}
	if co <= jS>>1 {
		goto bg
	}
	jT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jT {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = jT + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = co + 1
	nW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(nW+co<<2))) = P
	U = c
	e = aZ
	Z = di
	h = P
	goto a0
ah:
	aZ = dW
	P = dX
	goto u
bh:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	dW = jQ
	dX = jR
	goto ah
d:
	jJ = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cn = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = ak
	if cn == 0 {
		goto ai
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jK {
		goto ai
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jL
	if jL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ai:
	if x == 0 {
		goto aj
	}
	jM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jM {
		goto aj
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jN
	if jN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if A == 0 {
		goto ak
	}
	jO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jO {
		goto ak
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jP
	if jP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	as = ar
	at = an
	au = c
	av = ao
	aw = ap
	ax = aq
	ay = l
	az = h
	aA = t
	aB = s
	aC = k
	goto c
bi:
	jI = 0
	an = jF
	ao = jG
	ap = jI
	aq = jI
	ar = jH
	goto d
bj:
	jF = jD
	jG = jE
	jH = e
	goto bi
bk:
	jD = 132
	jE = jC
	goto bj
bl:
	jC = 0
	goto bk
bm:
	mw = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[31])))
	mx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if hN == 0 {
		goto cN
	}
	my = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, am, hM)
	a = m.M
	n = my
cO:
	if n == 0 {
		goto bl
	}
	hO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hO {
		goto bn
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hP
	if hP != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if i == n {
		cd = 1
		goto al
	}
	mA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+84))
	if -1 < mB {
		goto am
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if mC&64 == 0 {
		goto am
	}
	mD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(mD)+84))
	if -1 < hQ {
		goto bo
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if mE&64 == 0 {
		goto bo
	}
	hR = 1
	if i == n {
		bf = hR
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if dA == 0 {
		goto cP
	}
	hS = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	if 1 <= hS {
		goto cQ
	}
	hW = 0
cR:
	cd = hW
al:
	h4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h4 {
		goto bp
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h5
	if h5 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bp:
	if ad == 0 {
		goto bq
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if mN == W {
		goto bq
	}
	mO = m.Env.PyException_SetTraceback(m, ad, W)
	a = m.M
bq:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = ad
	if ce == 0 {
		goto an
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h6 {
		goto an
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h7
	if h7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
an:
	if i == 0 {
		goto ao
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h8 {
		goto ao
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h9
	if h9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	if W == 0 {
		goto ap
	}
	ia = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ia {
		goto ap
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ib
	if ib != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ap:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	if cd != 0 {
		goto cS
	}
	jD = 131
	jE = cf
	goto bj
k:
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[32])))
	hL = m.Env.PyBytes_Join(m, mv, z)
	a = m.M
	if hL == 0 {
		goto cT
	}
	cB = e
	cC = aT
	cD = hL
	cE = h
	cF = t
	cG = s
	cH = k
	cI = q
	goto bU
br:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aT = hK
	goto k
r:
	gC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gC {
		aT = U
		goto k
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gD
	if gD == 0 {
		hK = U
		goto br
	}
	aT = U
	goto k
ck:
	dg = m.T0[b1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg
	if dg != 0 {
		c = dg
		di = Z
		goto cm
	}
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto r
	}
	lI = m.G37
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = Fn2838(m, gB, lJ)
	a = m.M
	if lK != 0 {
		goto cU
	}
	dh = 0
	bu = U
	bv = e
	bw = 125
	bx = dh
	by = dh
	bz = dh
	bA = l
	bB = h
	bC = t
	bD = s
	bE = k
	goto h
a1:
	*(*int32)(unsafe.Add(a, uint32(df))) = gA + 1
	b2 = df
	goto a2
cl:
	if gx <= Z {
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(l+16+Z<<2)))
	gz = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gz {
		b2 = de
		goto a2
	}
	df = de
	gA = gz
	goto a1
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
b:
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gV {
		goto bs
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	if gW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if ai != 0 {
		goto cV
	}
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	dq = mb
cW:
	aj = *(*int32)(unsafe.Add(a, uint32(dq)))
	if aj == 0 {
		goto cX
	}
	mc = m.G5
	if aj != mc {
		goto cY
	}
cX:
	gX = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if gX != 0 {
		dq = gX
		goto cW
	}
	dr = 0
	ak = dr
	x = dr
	A = dr
cZ:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g0
	g1 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[33])))
	dt = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[34])))
	mf = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, me, dt, mf)
	a = m.M
	if bd == g0 {
		goto c0
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g2 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = g2 + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	ab = bd
c2:
	mj = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[35])))
	mk = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if g5 == 0 {
		goto c3
	}
	ml = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, ab, g4)
	a = m.M
	O = ml
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	if O == 0 {
		b7 = ab
		goto bt
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g6 {
		goto bu
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g7
	if g7 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bu:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g8
	mn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mo = m.G32
	if mn == mo {
		goto c5
	}
	ac = g8
	al = O
	b5 = -2147483647
	b6 = cM
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	aQ = Fn2806(m, al, b6, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	if ac == 0 {
		goto ar
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hd {
		goto ar
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = he
	if he != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hf {
		goto bv
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hg
	if hg != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bv:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hh
	if aQ == hh {
		goto c6
	}
	if h == 0 {
		goto as
	}
	hi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hi {
		goto as
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hj
	if hj != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hk
	if x == hk {
		goto at
	}
	hl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hl {
		goto at
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hm
	if hm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	if ak == 0 {
		goto au
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hn {
		goto au
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ho
	if ho != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
au:
	if A == 0 {
		dW = e
		dX = aQ
		goto ah
	}
	hp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hp {
		dW = e
		dX = aQ
		goto ah
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hq
	if hq != 0 {
		aZ = e
		P = aQ
		goto u
	}
	jQ = e
	jR = aQ
	goto bh
cn:
	gG = 0
	gH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gG <= gH {
		gI = gH
		goto co
	}
	b3 = 126
	b4 = gG
	goto W
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gM {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gM + 1
c7:
	gN = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	w = m.Env.PyObject_VectorcallMethod(m, lU, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gO {
		goto bw
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gP
	if gP != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = 128
	if w == dk {
		dY = e
		dZ = dl
		d0 = h
		goto ag
	}
	lV = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[38])))
	lW = m.G5
	if ah != lW {
		goto c8
	}
	lX = m.G5
	if w == lX {
		ai = 1
		goto b
	}
av:
	V = m.Env.PyObject_RichCompare(m, w, ah, int32(2))
	a = m.M
	if V == 0 {
		dY = e
		dZ = dl
		d0 = h
		goto ag
	}
	l6 = m.G33
	if V == l6 {
		goto bx
	}
	l7 = m.G34
	if V == l7 {
		goto bx
	}
	l8 = m.G5
	if V != l8 {
		goto c9
	}
bx:
	l9 = m.G33
	dp = base.B2i32(V == l9)
da:
	gR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gR {
		goto by
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gS
	if gS != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
by:
	gT = 0
	if gT <= dp {
		ai = dp
		goto b
	}
	b3 = dl
	b4 = gT
	goto W
c8:
	dm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lY = m.G12
	if dm == lY {
		goto av
	}
	lZ = m.G11
	if dm != lZ {
		goto db
	}
	if w != ah {
		goto av
	}
	ai = 1
	goto b
db:
	l1 = m.G17
	if dm != l1 {
		goto av
	}
	if w == ah {
		ai = 1
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	l2 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if dn != l2 {
		goto bz
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if l3 != l4 {
		goto bz
	}
	do = 1
	if dn == do {
		ai = do
		goto b
	}
	gQ = 16
	l5 = m.Env.Memcmp(m, w+gQ, ah+gQ, dn)
	a = m.M
	if l5 == 0 {
		ai = do
		goto b
	}
bz:
	ai = 0
	goto b
c9:
	ma = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	dp = ma
	goto da
cV:
	hI = *(*int32)(unsafe.Add(a, uint32(l)))
	if hI <= 1073741823 {
		goto dc
	}
	aT = c
	goto k
cY:
	gY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gY {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gY + 1
dd:
	ds = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gZ {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gZ + 1
de:
	md = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	ak = aj
	x = ds
	A = md
	goto cZ
e:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hu
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b8 == hu {
		goto aw
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hv {
		goto aw
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hw
	if hw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b9 == 0 {
		goto ax
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hx {
		goto ax
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hy
	if hy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ax:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ca == 0 {
		goto ay
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hz {
		goto ay
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hA
	if hA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ay:
	ad = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	if ad != 0 {
		goto df
	}
	hB = 0
	W = hB
	i = hB
az:
	hE = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[33])))
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[34])))
	mq = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, mp, dy, mq)
	a = m.M
	if be == 0 {
		goto dg
	}
	hF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hF {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hF + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	am = be
	goto bm
c0:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto di
	}
	mg = m.G8
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_GivenExceptionMatches(m, g3, mh)
	a = m.M
	if mi == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	du = Fn2817(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = du
	if du == 0 {
		goto e
	}
	ab = du
	goto c2
c3:
	mm = m.Env.PyObject_GetAttr(m, ab, g4)
	a = m.M
	O = mm
	goto c4
bt:
	hs = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hs {
		goto e
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ht
	if ht != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto e
c5:
	aO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < g9 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = g9 + 1
dj:
	ha = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ha {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ha + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	dv = 2
	dw = b + 68
	hb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hb {
		ac = aO
		al = aP
		b5 = dv
		b6 = dw
		goto aq
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hc
	if hc != 0 {
		ac = aO
		al = aP
		b5 = dv
		b6 = dw
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ac = aO
	al = aP
	b5 = dv
	b6 = dw
	goto aq
c6:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if hr == 0 {
		goto e
	}
	b7 = hr
	goto bt
df:
	aR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	hC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hC + 1
dl:
	aS = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	if aS == 0 {
		W = 0
		i = aR
		goto az
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hD {
		W = aS
		i = aR
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hD + 1
	W = aS
	i = aR
	goto az
dg:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto bA
	}
	mr = m.G8
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, hG, ms)
	a = m.M
	if mt != 0 {
		goto dm
	}
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hH
	jC = hH
	goto bk
bA:
	dz = Fn2817(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dz
	if dz != 0 {
		am = dz
		goto bm
	}
	goto bl
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
dc:
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hJ
	if hJ != 0 {
		aT = c
		goto k
	}
	hK = c
	goto br
cT:
	cb = 0
	bu = aT
	bv = e
	bw = 138
	bx = cb
	by = cb
	bz = cb
	bA = cb
	bB = h
	bC = t
	bD = s
	bE = k
	goto h
cN:
	mz = m.Env.PyObject_GetAttr(m, am, hM)
	a = m.M
	n = mz
	goto cO
am:
	mM = m.Env.PyErr_GivenExceptionMatches(m, i, n)
	a = m.M
	cd = mM
	goto al
bo:
	if hQ&67108864 == 0 {
		goto am
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= dE {
		goto dn
	}
	dK = 0
bB:
	cd = dK
	goto al
j:
	hW = bf
	goto cR
cP:
	dD = i
do:
	if dD == 0 {
		goto dp
	}
	hV = *(*int32)(unsafe.Add(a, uint32(dD)+128))
	if hV != n {
		dD = hV
		goto do
	}
	bf = hR
	goto j
cQ:
	dB = dA + 16
	dC = hS + -1
dq:
	hT = *(*int32)(unsafe.Add(a, uint32(dB)))
	hU = base.B2i32(hT == n)
	if hT == n {
		bf = hU
		goto j
	}
	if dC != 0 {
		dB = dB + 4
		dC = dC + -1
		goto dq
	}
	bf = hU
	goto j
dp:
	mF = m.G30
	bf = base.B2i32(n == mF)
	goto j
dn:
	dF = n + 16
	hX = dE
dr:
	mG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if i == mG {
		goto ds
	}
	hY = hX + -1
	if hY != 0 {
		dF = dF + 4
		hX = hY
		goto dr
	}
	dG = 0
dt:
	aU = *(*int32)(unsafe.Add(a, uint32(n+16+dG<<2)))
	mH = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+84))
	if -1 < mI {
		goto l
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if mJ&64 == 0 {
		goto l
	}
	cc = 1
	if i == aU {
		bg = cc
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if dH == 0 {
		goto du
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	if hZ < 1 {
		goto l
	}
	dI = dH + 16
	h0 = hZ
dv:
	mK = *(*int32)(unsafe.Add(a, uint32(dI)))
	if mK == aU {
		bg = cc
		goto m
	}
	h1 = h0 + -1
	if h1 == 0 {
		goto l
	}
	dI = dI + 4
	h0 = h1
	goto dv
ds:
	dK = 1
	goto bB
m:
	dK = bg
	goto bB
dw:
	bg = 0
	goto m
l:
	h3 = dG + 1
	if h3 != dE {
		dG = h3
		goto dt
	}
	goto dw
du:
	dJ = i
dx:
	if dJ == 0 {
		goto dy
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(dJ)+128))
	if h2 != aU {
		dJ = h2
		goto dx
	}
	bg = cc
	goto m
dy:
	mL = m.G30
	if aU == mL {
		bg = cc
		goto m
	}
	goto l
cS:
	ic = m.G1
	Fn2814(m, ic+5751, 131, ic+3024)
	a = m.M
	Fn2927(m, aa, b+88, b+84, b+80)
	a = m.M
	bh = 0
	cg = 134
	y = Fn2930(m, c, bh, bh)
	a = m.M
	if y == bh {
		goto aA
	}
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mP = m.G11
	mQ = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[39])))
	if id != mP {
		goto dz
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dL&1 == 0 {
		goto dA
	}
	mR = m.Env.PyLong_FromLong(m, int32(-32))
	a = m.M
	j = mR
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto dB
	}
	ik = 0
	an = cg
	ao = ik
	ap = ik
	aq = y
	ar = e
	goto d
o:
	an = bo
	ao = bp
	ap = 0
	aq = bh
	ar = bq
	goto d
aA:
	bo = cg
	bp = 0
	bq = e
	goto o
dC:
	ii = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ig != 0 {
		goto dD
	}
	ij = ii
dE:
	m0 = m.Env.PyLong_FromLong(m, ij+-32)
	a = m.M
	j = m0
	goto n
dz:
	mX = m.G12
	if id != mX {
		goto dF
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(y)+8))
	mY = m.Env.PyFloat_FromDouble(m, base.F64_add(n9, float64(-32)))
	a = m.M
	j = mY
	goto n
dA:
	ig = dL & 2
	ih = int32(uint32(dL) >> 3)
	if ih == 1 {
		goto dC
	}
	if ih != 2 {
		goto dG
	}
	n3 = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	n4 = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	kA = n3<<30 | n4
	if ig != 0 {
		goto dH
	}
	kB = kA
dI:
	mS = m.Env.PyLong_FromLongLong(m, kB+-32)
	a = m.M
	j = mS
	goto n
dG:
	mT = m.G11
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+48))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+4))
	mW = m.T0[mV].(func(*base.Module, int32, int32) int32)(m, y, ie)
	a = m.M
	j = mW
	goto n
dH:
	kB = 0 - kA
	goto dI
dF:
	mZ = m.Env.PyNumber_Subtract(m, y, ie)
	a = m.M
	j = mZ
	goto n
dD:
	ij = 0 - ii
	goto dE
dB:
	il = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < il {
		goto bC
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = im
	if im != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bC:
	m1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m2 = m.G11
	if m1 != m2 {
		goto dJ
	}
	in = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if in&1 == 0 {
		goto dK
	}
	io = *(*int32)(unsafe.Add(a, uint32(j)))
	if io <= 1073741823 {
		goto dL
	}
	p = j
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m8 = m.G11
	m9 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[40])))
	if it != m8 {
		goto dM
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dO&1 == 0 {
		goto dN
	}
	iv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iv {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = iv + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
dP:
	iz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iz {
		goto bD
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iA
	if iA != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bD:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ni = m.G11
	nj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[41])))
	if iB != ni {
		goto dQ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dP&1 == 0 {
		goto dR
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iC {
		o = aV
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = iC + 1
	o = aV
bE:
	iH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iH {
		goto bF
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iI
	if iI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	nt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nu = m.G11
	nv = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[42])))
	if nt != nu {
		goto dS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dQ&1 == 0 {
		goto dT
	}
	iK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iK {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = iK + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	G = o
dV:
	iQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iQ {
		goto bG
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iR
	if iR != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bG:
	if e == 0 {
		goto aC
	}
	iS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iS {
		goto aC
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iT
	if iT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aC:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iU
	iV = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[33])))
	dS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[34])))
	nE = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, nD, dS, nE)
	a = m.M
	if bj == iU {
		goto dW
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iW {
		X = bj
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iW + 1
	X = bj
bH:
	nI = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[35])))
	nJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if i0 == 0 {
		goto dX
	}
	nK = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, X, iZ)
	a = m.M
	B = nK
dY:
	bk = 135
	if B != 0 {
		goto dZ
	}
	an = bk
	ao = 0
	ap = X
	aq = bh
	ar = G
	goto d
bI:
	if 1073741823 < dN {
		p = ch
		goto aB
	}
	is = dN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = is
	if is != 0 {
		p = ch
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = ch
	goto aB
bJ:
	if dM == 0 {
		goto aA
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(j)))
	dN = m7
	ch = dM
	goto bI
dJ:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[43])))
	m6 = m.Env.PyNumber_And(m, j, m5)
	a = m.M
	dM = m6
	goto bJ
dK:
	iq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if in&2 == 0 {
		ir = iq
		goto d0
	}
	ir = 1073741824 - iq
d0:
	m3 = m.Env.PyLong_FromLong(m, ir&63)
	a = m.M
	dM = m3
	goto bJ
dL:
	ip = io + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ip
	dN = ip
	ch = j
	goto bI
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	if bi != 0 {
		goto dP
	}
	iy = 0
	an = cg
	ao = iy
	ap = iy
	aq = p
	ar = e
	goto d
d1:
	ne = m.G11
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+48))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+8))
	nh = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, p, iu)
	a = m.M
	bi = nh
	goto v
dM:
	nb = m.G12
	if it != nb {
		goto d2
	}
	oa = *(*float64)(unsafe.Add(a, uint32(p)+8))
	nc = m.Env.PyFloat_FromDouble(m, base.F64_mul(oa, float64(4)))
	a = m.M
	bi = nc
	goto v
dN:
	if dO&-8 != 8 {
		goto d1
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if dO&2 != 0 {
		goto d3
	}
	ix = iw
d4:
	na = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ix)<<2)
	a = m.M
	bi = na
	goto v
d3:
	ix = 0 - iw
	goto d4
d2:
	nd = m.Env.PyNumber_Multiply(m, p, iu)
	a = m.M
	bi = nd
	goto v
p:
	if aW == 0 {
		goto aA
	}
	o = aW
	goto bE
d5:
	iF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if iD != 0 {
		goto d6
	}
	iG = iF
d7:
	ns = m.Env.PyLong_FromLong(m, iG+5)
	a = m.M
	aW = ns
	goto p
dQ:
	np = m.G12
	if iB != np {
		goto d8
	}
	ob = *(*float64)(unsafe.Add(a, uint32(F)+8))
	nq = m.Env.PyFloat_FromDouble(m, base.F64_add(ob, float64(5)))
	a = m.M
	aW = nq
	goto p
dR:
	iD = dP & 2
	iE = int32(uint32(dP) >> 3)
	if iE == 1 {
		goto d5
	}
	if iE != 2 {
		goto d9
	}
	n5 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	n6 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	kC = n5<<30 | n6
	if iD != 0 {
		goto ea
	}
	kD = kC
eb:
	nk = m.Env.PyLong_FromLongLong(m, kD+5)
	a = m.M
	aW = nk
	goto p
d9:
	nl = m.G11
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+48))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, F, aV)
	a = m.M
	aW = no
	goto p
ea:
	kD = 0 - kC
	goto eb
d8:
	nr = m.Env.PyNumber_Add(m, F, aV)
	a = m.M
	aW = nr
	goto p
d6:
	iG = 0 - iF
	goto d7
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	if aX != 0 {
		G = aX
		goto dV
	}
	iP = 0
	an = cg
	ao = iP
	ap = iP
	aq = o
	ar = e
	goto d
ec:
	iN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if iL != 0 {
		goto ed
	}
	dR = iN
ee:
	iO = base.I32_div_s(dR, int32(3))
	nC = m.Env.PyLong_FromLong(m, (iO*-3+dR)>>31+iO)
	a = m.M
	aX = nC
	goto w
dS:
	nB = m.Env.PyNumber_FloorDivide(m, o, iJ)
	a = m.M
	aX = nB
	goto w
dT:
	iL = dQ & 2
	iM = int32(uint32(dQ) >> 3)
	if iM == 1 {
		goto ec
	}
	if iM != 2 {
		goto ef
	}
	n7 = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	n8 = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	kE = n7<<30 | n8
	if iL != 0 {
		goto eg
	}
	d6 = kE
eh:
	kF = base.I64_div_s(d6, int64(3))
	nw = m.Env.PyLong_FromLongLong(m, (kF*-3+d6)>>63+kF)
	a = m.M
	aX = nw
	goto w
ef:
	nx = m.G11
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+48))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+116))
	nA = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, o, iJ)
	a = m.M
	aX = nA
	goto w
eg:
	d6 = 0 - kE
	goto eh
ed:
	dR = 0 - iN
	goto ee
bK:
	bo = 135
	bp = 0
	bq = G
	goto o
dW:
	iX = m.Env.PyErr_Occurred(m)
	a = m.M
	if iX == 0 {
		goto ei
	}
	nF = m.G8
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, iX, nG)
	a = m.M
	if nH == 0 {
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	iY = Fn2817(m, dS)
	a = m.M
	if iY == 0 {
		goto bK
	}
	X = iY
	goto bH
dX:
	nL = m.Env.PyObject_GetAttr(m, X, iZ)
	a = m.M
	B = nL
	goto dY
dZ:
	i1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < i1 {
		goto bL
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = i2
	if i2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bL:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(i3)+56))
	if dT == 0 {
		goto bM
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if nM == 0 {
		goto bM
	}
	i4 = m.G5
	bl = m.Env.PySlice_New(m, i4, G, i4)
	a = m.M
	if bl == 0 {
		bo = bk
		bp = B
		bq = G
		goto o
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bm = m.T0[nN].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < i5 {
		goto bN
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = i6
	if i6 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bN:
	if bm == 0 {
		bo = bk
		bp = B
		bq = G
		goto o
	}
	nO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nP = m.G32
	if nO == nP {
		goto ej
	}
	aY = 0
	bn = B
	jb = -2147483647
	jc = cM
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	nQ = Fn2806(m, bn, jc, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nQ
	if aY == 0 {
		goto aD
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jd {
		goto aD
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = je
	if je != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aD:
	jf = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jf {
		goto bO
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jg
	if jg != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bO:
	jh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jh {
		goto bP
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ji
	if ji != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bP:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci != 0 {
		goto el
	}
	jF = bk
	jG = 0
	jH = G
	goto bi
bQ:
	aZ = G
	P = ci
	goto u
bM:
	nR = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nR
	nS = m.G1
	nT = m.G26
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+62991, b)
	a = m.M
	bo = bk
	bp = B
	bq = G
	goto o
ej:
	dU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < i7 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = i7 + 1
em:
	i8 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < i8 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = i8 + 1
en:
	i9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i9 {
		goto bR
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ja
	if ja != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bR:
	aY = dV
	bn = dU
	jb = 2
	jc = b + 68
	goto ek
el:
	if h == 0 {
		goto aE
	}
	jj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jj {
		goto aE
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jk
	if jk != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jl
	cj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cj == jl {
		goto aF
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jm {
		goto aF
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jn
	if jn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aF:
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jo
	ck = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ck == jo {
		goto aG
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jp {
		goto aG
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jq
	if jq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aG:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jr
	cl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cl == jr {
		goto aH
	}
	js = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < js {
		goto aH
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jt
	if jt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aH:
	ju = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = ak
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jv
	if cm == jv {
		goto aI
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jw {
		goto aI
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jx
	if jx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aI:
	if x == 0 {
		goto aJ
	}
	jy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jy {
		goto aJ
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jz
	if jz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	if A == 0 {
		goto bQ
	}
	jA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jA {
		goto bQ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jB
	if jB == 0 {
		jQ = G
		jR = ci
		goto bh
	}
	aZ = G
	P = ci
	goto u
ak:
	as = ar
	at = an
	au = c
	av = ao
	aw = ap
	ax = aq
	ay = l
	az = h
	aA = t
	aB = s
	aC = k
	goto c
bg:
	nX = m.Env.PyList_Append(m, z, P)
	a = m.M
	if nX != -1 {
		U = c
		e = aZ
		Z = di
		h = P
		goto a0
	}
	goto bf
	goto bf
}
func Fn7453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kU, b, eo, kV, cl, ep, dj, eq, dk, er, kW, kX, dl, es, dm, et int32
	var cm, kY, kZ, k0, k1, k2, eu, dn, do, ev, k3, ew, ex, dp, aM, aN int32
	var k4, k5, k6, k7, ey, k8, k, aO, k9, ez, la, eA, lb, lc, D, eB int32
	var eC, eD, ld, le, cn, eE, dq, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var lf, dr, lg, bu, eO, eP, lh, li, lj, eQ, N, lk, eR, ll, eS, lm int32
	var ln, O, co, eT, eU, lo, lp, ds, dt, eV, eW, eX, eY, eZ, e0, aP int32
	var bv, e1, l, e2, e3, e4, e5, e6, lq, lr, e7, e8, cp, e9, ls, du int32
	var cq, fa, lt, fb, dv, fc, fd, bw, lu, lv, lw, lx, dw, fe, ff, fg int32
	var ly, lz, lA, cr, fh, cs, fi, dx, fj, fk, dy, fl, fm, bx, by, bz int32
	var fn, fo, x, fp, fq, lB, lC, ct, aQ, fr, lD, aR, lE, bA, fs, lF int32
	var lG, ft, fu, fv, fw, fx, fy, bB, fz, fA, fB, fC, fD, fE, c, h int32
	var g, lH, lI, lJ, lK, fF, fG, fH, fI, lL, dz, lM, bC, fJ, fK, lN int32
	var lO, lP, fL, P, lQ, fM, lR, fN, lS, lT, w, fO, fP, fQ, lU, lV int32
	var aS, dA, fR, fS, fT, lW, lX, lY, lZ, l4, l5, l6, l7, fU, fV, fW int32
	var fX, fY, l8, aT, aU, I, fZ, dB, l9, bD, ma, bE, f0, f1, mb, bF int32
	var f2, f3, f4, f5, mc, md, dC, dD, f6, f7, f8, f9, aV, ga, bG, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, d, gk, me, mf, aW, dE, gl, gm int32
	var gn, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, gp, gq int32
	var mt, aX, cu, ah, gr, dF, mu, gs, gt, bH, mv, e, gu, gv, gw, gx int32
	var dG, mw, mx, gy, gz, my, dH, mz, bI, gA, gB, mA, mB, mC, gC, Q int32
	var mD, mE, dI, dJ, gD, gE, gF, gG, bJ, aY, gH, gI, dK, i, gJ, gK int32
	var gL, gM, mF, gN, mG, gO, mH, mI, an, mJ, gP, gQ, gR, gS, bK, mK int32
	var gT, mL, gU, mM, mN, p, gV, gW, C, gX, gY, gZ, mO, mP, mQ, dL int32
	var mR, mS, mT, g0, mU, mV, g1, mW, mX, mY, ao, g2, mZ, m0, m1, g3 int32
	var g4, m2, m3, cv, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, m4, m5 int32
	var ai, m6, hf, m7, hg, m8, m9, R, cw, hh, hi, na, nb, dM, dN, hj int32
	var hk, hl, hm, bL, dO, hn, ho, hp, E, hq, hr, hs, ht, nc, nd, hu int32
	var bM, hv, hw, ne, nf, n, hx, hy, hz, hA, hB, hC, dP, ng, hD, nh int32
	var hE, ni, nj, F, hF, hG, nk, nl, hH, cx, hI, dQ, hJ, hK, hL, hM int32
	var hN, hO, nm, hP, nn, hQ, no, np, S, hR, hS, hT, nq, hU, nr, hV int32
	var ns, nt, aZ, hW, hX, nu, nv, cy, hY, hZ, h0, h1, h2, h3, dR, cz int32
	var nw, nx, h4, h5, ny, dS, nz, bN, h6, h7, nA, nB, nC, h8, T, nD int32
	var h9, nE, ia, nF, nG, U, bO, ib, ic, nH, nI, dT, dU, id, ie, ig int32
	var ih, a0, ii, bP, ij, nJ, ik, j, il, im, in, io, ip, iq, ir, dV int32
	var nK, nL, J, is, it, nM, nN, nO, nP, iu, iv, iw, dW, bQ, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, ix, iy, iz, nQ, iA, nR, iB, nS, nT int32
	var G, iC, iD, nU, nV, iE, f, iF, d6, iG, iH, iI, bR, iJ, iK, iL int32
	var iM, iN, iO, cA, nW, nX, iP, nY, cB, nZ, iQ, n0, n1, o, iR, d7 int32
	var K, iS, iT, n2, n3, n4, d8, n5, n6, n7, iU, n8, n9, iV, oa, ob int32
	var oc, ap, iW, od, oe, of, iX, iY, og, oh, cC, iZ, i0, i1, i2, i3 int32
	var i4, i5, i6, bS, oi, i7, oj, ok, H, i8, i9, cD, ol, om, cE, ja int32
	var d9, jb, jc, jd, je, jf, on, jg, oo, jh, op, oq, y, ji, aq, ea int32
	var jj, jk, or, os, ot, ou, ov, cF, jl, jm, jn, jo, jp, jq, jr, js int32
	var cG, ow, ox, oy, oz, oA, jt, ju, jv, jw, jx, eb, jy, jz, jA, jB int32
	var jC, ar, jD, jE, jF, oB, oC, cH, jG, jH, jI, jJ, jK, jL, jM, cI int32
	var cJ, cK, cL, cM, jN, z, A, B, jO, jP, jQ, jR, jS, jT, ec, jU int32
	var ed, cN, cO, aj, ak, jV, bT, bU, bV, jW, cP, q, r, s, t, u int32
	var v, jX, ee, ef, eg, jY, jZ, oD, oE, oF, oG, oH, al, eh, ei, ej int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, cQ int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ek, kf, kg, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, kh, ki, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, el, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, kj, kk, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, kl, km, bd, be, bf, ci, bg int32
	var bh, bi, bj, bk, am, kn, ko, kp, em, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, kq, kr, aE, aF, aG, aH, aI, aJ, aK, aL, ks, kt, ku, kv int32
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, en, kG, L, de, kH, kI int32
	var df, kJ, kK, cj, dg, oI, oJ, oK, dh, kL, kM, di, kN, kO, kP, ck int32
	var oL, oM, oN, kQ, kR, oO, oP, kS, kT int64
	var oQ, oR float64
	_, _, _, _, _, _, _ = k0, lx, lA, ms, oA, oH, oK
	kU = m.G0
	b = kU - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	eo = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kV
	oL = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oL
	if l3 == 0 {
		goto aa
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cl < 0 {
		goto k
	}
	if cl == 0 {
		goto aa
	}
	ep = l1 + l2<<2
	switch l2 {
	case 0:
		goto bt
	case 1:
		goto ab
	case 2:
		goto bu
	default:
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm + 60805
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm + 26280
	kY = m.G26
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, cm+98397, b+80)
	a = m.M
l:
	di = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if di == 0 {
		goto t
	}
	kN = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kN {
		goto t
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kO
	if kO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
t:
	kP = m.G1
	Fn7271(m, kP+60782, 111, kP+1091)
	a = m.M
	ck = 0
m:
	m.G0 = b + 160
	return ck
k:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dh == 0 {
		goto l
	}
	kL = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < kL {
		goto l
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = kM
	if kM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg + 60805
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dg + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg + 26280
	oI = m.G26
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_Format(m, oJ, dg+98397, b+112)
	a = m.M
	goto k
bw:
	cj = aM + 2
	goto f
bx:
	cj = aM + 3
	goto f
n:
	k8 = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if k8 != aO {
		goto by
	}
	k9 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[46])))
	la = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if eA == 0 {
		goto bz
	}
	lb = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, k, ez)
	a = m.M
	D = lb
bA:
	eB = 113
	if D == 0 {
		en = eB
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eC + 1
bB:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eD
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = D
	cn = m.Env.PyObject_VectorcallMethod(m, le, b+144, int32(-2147483647), eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		goto v
	}
	dq = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dq
	if dq != 0 {
		eG = dq
		goto bC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto v
	}
	eG = eF
bC:
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eH
	if eH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if cn == 0 {
		en = eB
		goto u
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eI {
		goto ac
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = eJ
	if eJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ac:
	eK = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < eL {
		L = eK
		goto e
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	L = eM
e:
	de = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if de == 0 {
		goto w
	}
	kH = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kH {
		goto w
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kI
	if kI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
w:
	df = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if df == 0 {
		ck = L
		goto m
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kJ {
		ck = L
		goto m
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kK
	if kK != 0 {
		ck = L
		goto m
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	ck = L
	goto m
ad:
	eu = (2 - l2) & 3
	if eu == 0 {
		dp = l2
		goto bD
	}
	dn = l2
	do = b + 136 + l2<<2
	ev = eu
bE:
	k3 = *(*int32)(unsafe.Add(a, uint32(do)))
	if k3 == 0 {
		cj = dn
		goto f
	}
	ew = dn + 1
	ex = ev + -1
	if ex != 0 {
		dn = ew
		do = do + 4
		ev = ex
		goto bE
	}
	dp = ew
bD:
	if uint32(l2+1) < 3 {
		goto n
	}
	aM = dp
	aN = b + 136 + dp<<2
bF:
	k4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if k4 == 0 {
		cj = aM
		goto f
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	if k5 != 0 {
		goto bG
	}
	cj = aM + 1
	goto f
bt:
	k1 = m.G1
	k2 = Fn7424(m, l3, ep, b+144, b+136, l2, cl, k1+60805)
	a = m.M
	if k2 < 0 {
		goto k
	}
	goto ad
aa:
	if l2 != 2 {
		goto bv
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < es {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = es + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < et {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = et + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	goto n
ab:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < er {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = er + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dk
	kW = m.G1
	kX = Fn7424(m, l3, ep, b+144, b+136, l2, cl, kW+60805)
	a = m.M
	if kX < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto ad
bu:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < eq {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = eq + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dj
	goto ab
bG:
	k6 = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	if k6 == 0 {
		goto bw
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	if k7 == 0 {
		goto bx
	}
	ey = aM + 4
	if ey != 2 {
		aM = ey
		aN = aN + 16
		goto bF
	}
	goto n
u:
	kG = m.G1
	Fn7271(m, kG+60782, en, kG+1091)
	a = m.M
	L = 0
	goto e
by:
	eN = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[48])))
	dr = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[49])))
	lg = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, lf, dr, lg)
	a = m.M
	if bu == 0 {
		goto bL
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eO {
		N = bu
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eO + 1
	N = bu
ae:
	lk = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[50])))
	ll = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if eS == 0 {
		goto bM
	}
	lm = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, N, eR)
	a = m.M
	O = lm
bN:
	if O != 0 {
		goto bO
	}
	co = 0
	ft = co
	fu = N
	fv = co
	fw = 115
	fx = co
	fy = co
bP:
	bB = 0
	dW = ft
	bQ = fu
	dX = bB
	dY = bB
	dZ = fv
	d0 = fw
	d1 = fx
	d2 = fy
	d3 = bB
	d4 = bB
	d5 = bB
af:
	ix = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ix {
		goto ag
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iy
	if iy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ag:
	iz = 0
	a1 = dW
	a2 = iz
	a3 = dX
	a4 = dY
	a5 = dZ
	a6 = d0
	a7 = d1
	a8 = d2
	a9 = d3
	ba = d4
	bb = d5
	bc = iz
o:
	if a7 == 0 {
		bW = a1
		bX = a2
		bY = a3
		bZ = a4
		b0 = a5
		b1 = a6
		b2 = a8
		b3 = a9
		b4 = ba
		b5 = bb
		b6 = bc
		goto x
	}
	cR = a1
	cS = a2
	cT = a3
	cU = a4
	cV = a5
	cW = a6
	cX = a7
	cY = a8
	cZ = a9
	c0 = ba
	c1 = bb
	c2 = bc
bQ:
	kh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kh {
		bW = cR
		bX = cS
		bY = cT
		bZ = cU
		b0 = cV
		b1 = cW
		b2 = cY
		b3 = cZ
		b4 = c0
		b5 = c1
		b6 = c2
		goto x
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ki
	if ki != 0 {
		bW = cR
		bX = cS
		bY = cT
		bZ = cU
		b0 = cV
		b1 = cW
		b2 = cY
		b3 = cZ
		b4 = c0
		b5 = c1
		b6 = c2
		goto x
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	bW = cR
	bX = cS
	bY = cT
	bZ = cU
	b0 = cV
	b1 = cW
	b2 = cY
	b3 = cZ
	b4 = c0
	b5 = c1
	b6 = c2
x:
	el = 0
	if bW == el {
		b7 = bX
		b8 = bY
		b9 = bZ
		ca = b0
		cb = b1
		cc = el
		cd = b2
		ce = b3
		cf = b4
		cg = b5
		ch = b6
		goto y
	}
	as = bW
	at = bX
	au = bY
	av = bZ
	aw = b0
	ax = b1
	ay = el
	az = b2
	aA = b3
	aB = b4
	aC = b5
	aD = b6
p:
	kj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kj {
		b7 = at
		b8 = au
		b9 = av
		ca = aw
		cb = ax
		cc = ay
		cd = az
		ce = aA
		cf = aB
		cg = aC
		ch = aD
		goto y
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kk
	if kk != 0 {
		b7 = at
		b8 = au
		b9 = av
		ca = aw
		cb = ax
		cc = ay
		cd = az
		ce = aA
		cf = aB
		cg = aC
		ch = aD
		goto y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	b7 = at
	b8 = au
	b9 = av
	ca = aw
	cb = ax
	cc = ay
	cd = az
	ce = aA
	cf = aB
	cg = aC
	ch = aD
y:
	if ca == 0 {
		bd = b7
		be = b8
		bf = b9
		ci = cb
		bg = cc
		bh = cd
		bi = ce
		bj = cf
		bk = cg
		am = ch
		goto q
	}
	c3 = b7
	c4 = b8
	c5 = b9
	c6 = ca
	c7 = cb
	c8 = cc
	c9 = cd
	da = ce
	db = cf
	dc = cg
	dd = ch
bR:
	kl = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kl {
		bd = c3
		be = c4
		bf = c5
		ci = c7
		bg = c8
		bh = c9
		bi = da
		bj = db
		bk = dc
		am = dd
		goto q
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = km
	if km != 0 {
		bd = c3
		be = c4
		bf = c5
		ci = c7
		bg = c8
		bh = c9
		bi = da
		bj = db
		bk = dc
		am = dd
		goto q
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	bd = c3
	be = c4
	bf = c5
	ci = c7
	bg = c8
	bh = c9
	bi = da
	bj = db
	bk = dc
	am = dd
q:
	if am == 0 {
		goto z
	}
	kn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kn {
		goto z
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ko
	if ko != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	kp = m.G1
	Fn7271(m, kp+60782, ci, kp+1091)
	a = m.M
	em = 0
	if bi == em {
		aE = em
		aF = bd
		aG = be
		aH = bf
		aI = bg
		aJ = bh
		aK = bj
		aL = bk
		goto A
	}
	bl = em
	bm = bd
	bn = be
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
B:
	kq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kq {
		aE = bl
		aF = bm
		aG = bn
		aH = bo
		aI = bp
		aJ = bq
		aK = bs
		aL = bt
		goto A
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kr
	if kr != 0 {
		aE = bl
		aF = bm
		aG = bn
		aH = bo
		aI = bp
		aJ = bq
		aK = bs
		aL = bt
		goto A
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aE = bl
	aF = bm
	aG = bn
	aH = bo
	aI = bp
	aJ = bq
	aK = bs
	aL = bt
A:
	if aK == 0 {
		goto C
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ks {
		goto C
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kt
	if kt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	if aG == 0 {
		goto D
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ku {
		goto D
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kv
	if kv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
D:
	if aL == 0 {
		goto E
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kw {
		goto E
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kx
	if kx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
E:
	if aH == 0 {
		goto F
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ky {
		goto F
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kz
	if kz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
F:
	if aF == 0 {
		goto G
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kA {
		goto G
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kB
	if kB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
G:
	if aI == 0 {
		goto H
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kC {
		goto H
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kD
	if kD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	if aJ == 0 {
		L = aE
		goto e
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kE {
		L = aE
		goto e
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kF
	if kF != 0 {
		L = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	L = aE
	goto e
bz:
	lc = m.Env.PyObject_GetAttr(m, k, ez)
	a = m.M
	D = lc
	goto bA
I:
	en = 115
	goto u
bL:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto bS
	}
	lh = m.G8
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, eP, li)
	a = m.M
	if lj == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	eQ = Fn7274(m, dr)
	a = m.M
	if eQ == 0 {
		goto I
	}
	N = eQ
	goto ae
bM:
	ln = m.Env.PyObject_GetAttr(m, N, eR)
	a = m.M
	O = ln
	goto bN
d:
	ek = 0
	kf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kf {
		a1 = W
		a2 = X
		a3 = Y
		a4 = Z
		a5 = aa
		a6 = ab
		a7 = ac
		a8 = ek
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		goto o
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kg
	if kg != 0 {
		a1 = W
		a2 = X
		a3 = Y
		a4 = Z
		a5 = aa
		a6 = ab
		a7 = ac
		a8 = ek
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	a1 = W
	a2 = X
	a3 = Y
	a4 = Z
	a5 = aa
	a6 = ab
	a7 = ac
	a8 = ek
	a9 = ad
	ba = ae
	bb = af
	bc = ag
	goto o
ah:
	cQ = 0
	V = j7
	W = cQ
	X = j8
	Y = j9
	Z = ka
	aa = cQ
	ab = kb
	ac = cQ
	ad = kc
	ae = kd
	af = ke
	ag = cQ
	goto d
ai:
	j6 = 0
	j7 = j0
	j8 = j6
	j9 = j1
	ka = j6
	kb = j2
	kc = j3
	kd = j4
	ke = j5
	goto ah
J:
	ej = 0
	j0 = l
	j1 = ej
	j2 = eh
	j3 = ei
	j4 = ej
	j5 = ej
	goto ai
K:
	jY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jY {
		goto aj
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jZ
	if jZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	oD = Fn7457(m)
	a = m.M
	if oD != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	oE = m.G1
	oF = m.G39
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, oE+49410, b+64)
	a = m.M
bT:
	al = 0
	a1 = aQ
	a2 = al
	a3 = al
	a4 = al
	a5 = al
	a6 = 115
	a7 = eg
	a8 = al
	a9 = al
	ba = al
	bb = al
	bc = 0
	goto o
a:
	jX = m.G1
	Fn7271(m, jX+60782, q, jX+1091)
	a = m.M
	bl = 0
	bm = r
	bn = c
	bo = s
	bp = t
	bq = u
	br = h
	bs = g
	bt = v
	goto B
ak:
	cP = 0
	q = 116
	r = cP
	s = cP
	t = cP
	u = jW
	v = cP
	goto a
L:
	jW = 0
	goto ak
g:
	bV = 0
	as = bT
	at = bV
	au = c
	av = bV
	aw = bU
	ax = 116
	ay = bV
	az = bV
	aA = h
	aB = g
	aC = bV
	aD = 0
	goto p
al:
	j7 = ah
	j8 = gs
	j9 = c
	ka = 0
	kb = 117
	kc = h
	kd = g
	ke = d
	goto ah
c:
	jV = 0
	q = aj
	r = jV
	s = e
	t = jV
	u = ak
	v = d
	goto a
am:
	aj = 119
	ak = dG
	goto c
r:
	V = p
	W = 0
	X = i
	Y = c
	Z = e
	aa = p
	ab = gW
	ac = cN
	ad = h
	ae = g
	af = d
	ag = cO
	goto d
M:
	q = 121
	r = i
	s = e
	t = 0
	u = ed
	v = d
	goto a
an:
	jU = 0
	V = ec
	W = jU
	X = jR
	Y = c
	Z = e
	aa = jU
	ab = jS
	ac = jT
	ad = h
	ae = g
	af = d
	ag = ec
	goto d
ao:
	aj = 125
	ak = cz
	goto c
b:
	jO = m.G5
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < jP {
		bl = jO
		bm = z
		bn = c
		bo = e
		bp = A
		bq = B
		br = h
		bs = g
		bt = d
		goto B
	}
	jQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jP + 1
	bl = jQ
	bm = z
	bn = c
	bo = e
	bp = A
	bq = B
	br = h
	bs = g
	bt = d
	goto B
ap:
	jN = 0
	z = jN
	A = jN
	B = j
	goto b
s:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	z = cK
	A = cL
	B = cM
	goto b
aq:
	jA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jA {
		goto ar
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jB
	if jB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	if jz != 0 {
		goto ap
	}
	jC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = jC + 1
bU:
	ar = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ar != 0 {
		goto bV
	}
	jD = 0
	bd = jD
	be = c
	bf = e
	ci = 127
	bg = jD
	bh = j
	bi = h
	bj = g
	bk = d
	am = j
	goto q
as:
	q = 130
	r = f
	s = e
	t = 0
	u = jy
	v = d
	goto a
N:
	V = o
	W = K
	X = f
	Y = c
	Z = e
	aa = 0
	ab = d7
	ac = eb
	ad = h
	ae = g
	af = d
	ag = o
	goto d
at:
	jx = 0
	z = f
	A = jx
	B = jx
	goto b
au:
	q = 133
	r = f
	s = e
	t = 0
	u = jw
	v = d
	goto a
av:
	V = y
	W = y
	X = f
	Y = c
	Z = e
	aa = jt
	ab = 133
	ac = ju
	ad = h
	ae = g
	af = d
	ag = jv
	goto d
aw:
	ow = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ow
	ox = m.G1
	oy = m.G26
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_Format(m, oz, ox+62991, b)
	a = m.M
	j0 = ah
	j1 = c
	j2 = 117
	j3 = h
	j4 = g
	j5 = d
	goto ai
bW:
	nQ = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[51])))
	nR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if iB == 0 {
		goto bX
	}
	nS = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, k, iA)
	a = m.M
	G = nS
bY:
	iC = 128
	if G == 0 {
		aj = iC
		ak = cz
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iD {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = iD + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = G
	iE = 0
	f = m.Env.PyObject_VectorcallMethod(m, nV, b+144, int32(-2147483646), iE)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iF {
		goto O
	}
	d6 = iF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d6
	if d6 != 0 {
		iH = d6
		goto b0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iG {
		goto O
	}
	iH = iG
b0:
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iI
	if iI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if f == 0 {
		aj = iC
		ak = iE
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR < 1073741824 {
		goto b1
	}
	iJ = m.G5
	if f != iJ {
		goto P
	}
	iK = 0
	z = iJ
	A = iK
	B = iK
	goto b
h:
	lH = m.G33
	if c == lH {
		goto ax
	}
	lI = m.G34
	if c == lI {
		goto ax
	}
	lJ = m.G5
	if c != lJ {
		goto b2
	}
ax:
	lK = m.G33
	fH = base.B2i32(c == lK)
b3:
	if fH == 0 {
		goto b4
	}
	fI = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[48])))
	dz = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[53])))
	lM = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, lL, dz, lM)
	a = m.M
	if bC == 0 {
		goto b5
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fJ {
		P = bC
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fJ + 1
	P = bC
ay:
	lQ = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[54])))
	lR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if fN == 0 {
		goto b6
	}
	lS = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, P, fM)
	a = m.M
	w = lS
b7:
	if w != 0 {
		goto b8
	}
	bT = P
	bU = 0
	goto g
az:
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
	c = fC
	h = fD
	g = fE
	goto h
b9:
	fz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fz {
		c = bA
		h = aQ
		g = aR
		goto h
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fA
	if fA != 0 {
		c = bA
		h = aQ
		g = aR
		goto h
	}
	fB = x
	fC = bA
	fD = aQ
	fE = aR
	goto az
bO:
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto aA
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	lo = *(*int32)(unsafe.Add(a, uint32(O)+4))
	lp = m.G32
	if lo == lp {
		goto ca
	}
	eZ = b + 148
	e0 = -2147483647
	aP = 0
	bv = O
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	e1 = 0
	l = Fn7264(m, bv, eZ, e0, e1)
	a = m.M
	if aP == e1 {
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e2 {
		goto Q
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e3
	if e3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	e4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e4 {
		goto aB
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = e5
	if e5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aB:
	if l == 0 {
		goto I
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lq = m.G16
	if e6 == lq {
		goto cc
	}
	lr = m.G22
	if e6 != lr {
		goto cd
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e7 != 3 {
		bw = e7
		goto aC
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e9 {
		du = e8
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e9 + 1
	ls = *(*int32)(unsafe.Add(a, uint32(l)+12))
	du = ls
ce:
	cq = *(*int32)(unsafe.Add(a, uint32(du)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fa {
		fb = du
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fa + 1
	lt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fb = lt
cf:
	dv = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(dv)))
	if fc <= 1073741823 {
		fk = fc
		dy = dv
		fl = cp
		fm = cq
		goto aD
	}
	bx = dv
	by = cp
	bz = cq
aE:
	fn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fn {
		c = bx
		h = by
		g = bz
		goto h
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fo
	if fo == 0 {
		fB = l
		fC = bx
		fD = by
		fE = bz
		goto az
	}
	c = bx
	h = by
	g = bz
	goto h
ca:
	ds = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eV + 1
cg:
	eW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < eW {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = eW + 1
ch:
	eX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eX {
		goto aF
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eY
	if eY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	eZ = b + 144
	e0 = 2
	aP = dt
	bv = ds
	goto cb
ci:
	fp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fp {
		goto aG
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fq
	if fq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aG:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(lC)+112))
	aQ = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aQ != 0 {
		goto cj
	}
	fr = 0
	ee = lB + 26280
	ef = fr
	eg = fr
	goto K
aH:
	eh = 115
	ei = 0
	goto J
cd:
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto ci
	}
	goto aH
aD:
	*(*int32)(unsafe.Add(a, uint32(dy))) = fk + 1
	bx = dy
	by = fl
	bz = fm
	goto aE
ck:
	cr = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fh + 1
cl:
	cs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fi = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fi {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fi + 1
cm:
	dx = *(*int32)(unsafe.Add(a, uint32(l)+24))
	fj = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741824 <= fj {
		bx = dx
		by = cr
		bz = cs
		goto aE
	}
	fk = fj
	dy = dx
	fl = cr
	fm = cs
	goto aD
aC:
	if bw < 4 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	lu = m.G1
	lv = m.G39
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, lu+98481, b+32)
	a = m.M
	goto aH
cc:
	fd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fd == 3 {
		goto ck
	}
	bw = fd
	goto aC
cn:
	dw = 0
	fe = 115
	if bw < dw {
		eh = fe
		ei = dw
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	ff = m.G1
	if bw == 1 {
		goto co
	}
	fg = 26280
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff + fg
	ly = m.G39
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, ff+49410, b+48)
	a = m.M
	eh = fe
	ei = dw
	goto J
co:
	fg = 99017
	goto cp
cj:
	lD = m.G1
	aR = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aR == 0 {
		ee = lD + 99017
		ef = 1
		eg = 0
		goto K
	}
	lE = m.G1
	bA = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bA == 0 {
		ee = lE + 26280
		ef = 2
		eg = aR
		goto K
	}
	fs = 0
	lF = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	lG = Fn7454(m, lF, 3)
	a = m.M
	if fs <= lG {
		goto b9
	}
	ft = aQ
	fu = bA
	fv = x
	fw = 115
	fx = aR
	fy = fs
	goto bP
b2:
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fG < fF {
		jW = fF
		goto ak
	}
	fH = fG
	goto b3
R:
	gr = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gr)+56))
	if dF == 0 {
		goto aw
	}
	mu = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if mu == 0 {
		goto aw
	}
	gs = 0
	gt = m.G5
	bH = m.Env.PySlice_New(m, ah, gt, gt)
	a = m.M
	if bH == gs {
		goto al
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	e = m.T0[mv].(func(*base.Module, int32, int32) int32)(m, aO, bH)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gu {
		goto aI
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gv
	if gv != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aI:
	if e == 0 {
		goto al
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gw {
		goto aJ
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gx
	if gx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aJ:
	dG = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[55])))
	gy = Fn7455(m, h, mx)
	a = m.M
	if dG <= gy {
		goto cq
	}
	aj = 118
	ak = dG
	goto c
i:
	if aX != 0 {
		ah = aX
		goto R
	}
	cu = 0
	q = 117
	r = cu
	s = cu
	t = cu
	u = cu
	v = d
	goto a
cr:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gm != 0 {
		goto cs
	}
	gq = gp
ct:
	mt = m.Env.PyLong_FromLong(m, gq+9)
	a = m.M
	aX = mt
	goto i
aK:
	mo = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mo
	mp = m.G1
	mq = m.G26
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_Format(m, mr, mp+62991, b+16)
	a = m.M
	bT = I
	bU = w
	goto g
S:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	me = m.G11
	mf = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[56])))
	if gk != me {
		goto cu
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dE&1 == 0 {
		goto cv
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gl {
		ah = aW
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gl + 1
	ah = aW
	goto R
T:
	fZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(fZ)+56))
	if dB == 0 {
		goto aK
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if l9 == 0 {
		goto aK
	}
	bD = m.Env.PyLong_FromSsize_t(m, int32(9))
	a = m.M
	if bD == 0 {
		bT = I
		bU = w
		goto g
	}
	ma = m.G5
	bE = m.Env.PySlice_New(m, bD, I, ma)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f0 {
		goto aL
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f1
	if f1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aL:
	if bE == 0 {
		bT = I
		bU = w
		goto g
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bF = m.T0[mb].(func(*base.Module, int32, int32) int32)(m, aO, bE)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f2 {
		goto aM
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f3
	if f3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aM:
	if bF == 0 {
		bT = I
		bU = w
		goto g
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f4 {
		goto aN
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f5
	if f5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aN:
	mc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	md = m.G32
	if mc == md {
		goto cw
	}
	aV = 0
	ga = b + 148
	bG = w
	gb = -2147483647
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	gc = 0
	gd = Fn7264(m, bG, ga, gb, gc)
	a = m.M
	if aV == gc {
		goto U
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ge {
		goto U
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gf
	if gf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
U:
	gg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gg {
		goto aO
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gh
	if gh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	gi = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gi {
		goto aP
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gj
	if gj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aP:
	if gd == 0 {
		goto L
	}
	d = gd
	goto S
j:
	if aT != 0 {
		I = aT
		goto T
	}
	aU = 0
	c3 = aU
	c4 = c
	c5 = aU
	c6 = w
	c7 = 116
	c8 = aU
	c9 = aU
	da = h
	db = g
	dc = aU
	dd = aU
	goto bR
cy:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fS != 0 {
		goto cz
	}
	fY = fX
cA:
	l8 = m.Env.PyLong_FromLong(m, fY+9)
	a = m.M
	aT = l8
	goto j
b4:
	fU = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < fV {
		d = fU
		goto S
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV + 1
	d = fW
	goto S
b5:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto cB
	}
	lN = m.G8
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, fK, lO)
	a = m.M
	if lP == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fL = Fn7274(m, dz)
	a = m.M
	if fL == 0 {
		goto L
	}
	P = fL
	goto ay
b6:
	lT = m.Env.PyObject_GetAttr(m, P, fM)
	a = m.M
	w = lT
	goto b7
b8:
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fO {
		goto aQ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fP
	if fP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lU = m.G11
	lV = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[56])))
	if fQ != lU {
		goto cC
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dA&1 == 0 {
		goto cD
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fR {
		I = aS
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR + 1
	I = aS
	goto T
cC:
	l5 = m.G12
	if fQ != l5 {
		goto cE
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l6 = m.Env.PyFloat_FromDouble(m, base.F64_add(oQ, float64(9)))
	a = m.M
	aT = l6
	goto j
cD:
	fS = dA & 2
	fT = int32(uint32(dA) >> 3)
	if fT == 1 {
		goto cy
	}
	if fT != 2 {
		goto cF
	}
	oM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	oN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kQ = oM<<30 | oN
	if fS != 0 {
		goto cG
	}
	kR = kQ
cH:
	lW = m.Env.PyLong_FromLongLong(m, kR+9)
	a = m.M
	aT = lW
	goto j
cF:
	lX = m.G11
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+48))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.T0[lZ].(func(*base.Module, int32, int32) int32)(m, aS, c)
	a = m.M
	aT = l4
	goto j
cG:
	kR = 0 - kQ
	goto cH
cE:
	l7 = m.Env.PyNumber_Add(m, aS, c)
	a = m.M
	aT = l7
	goto j
cz:
	fY = 0 - fX
	goto cA
cw:
	dC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < f6 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = f6 + 1
cI:
	f7 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < f7 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = f7 + 1
cJ:
	f8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f8 {
		goto aR
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f9
	if f9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aR:
	aV = dD
	ga = b + 144
	bG = dC
	gb = 2
	goto cx
cu:
	ml = m.G12
	if gk != ml {
		goto cK
	}
	oR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mm = m.Env.PyFloat_FromDouble(m, base.F64_add(oR, float64(9)))
	a = m.M
	aX = mm
	goto i
cv:
	gm = dE & 2
	gn = int32(uint32(dE) >> 3)
	if gn == 1 {
		goto cr
	}
	if gn != 2 {
		goto cL
	}
	oO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	oP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kS = oO<<30 | oP
	if gm != 0 {
		goto cM
	}
	kT = kS
cN:
	mg = m.Env.PyLong_FromLongLong(m, kT+9)
	a = m.M
	aX = mg
	goto i
cL:
	mh = m.G11
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+48))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, aW, c)
	a = m.M
	aX = mk
	goto i
cM:
	kT = 0 - kS
	goto cN
cK:
	mn = m.Env.PyNumber_Add(m, aW, c)
	a = m.M
	aX = mn
	goto i
cs:
	gq = 0 - gp
	goto ct
cq:
	if gy == 0 {
		goto cO
	}
	gz = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[48])))
	dH = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[57])))
	mz = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, my, dH, mz)
	a = m.M
	if bI == 0 {
		goto cP
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gA {
		Q = bI
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gA + 1
	Q = bI
aS:
	mD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mE = m.G32
	if mD == mE {
		goto cQ
	}
	bJ = Q
	aY = 0
	gH = b + 148
	gI = -2147483648
cR:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	i = Fn7264(m, bJ, gH, gI, dK)
	a = m.M
	if aY == dK {
		goto V
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gJ {
		goto V
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gK
	if gK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
V:
	gL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gL {
		goto aT
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gM
	if gM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aT:
	if i != 0 {
		goto cS
	}
	aj = 119
	ak = 0
	goto c
cO:
	cz = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[58])))
	h4 = Fn7455(m, h, nx)
	a = m.M
	if cz <= h4 {
		goto cT
	}
	aj = 124
	ak = cz
	goto c
cP:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto cU
	}
	mA = m.G8
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, gB, mB)
	a = m.M
	if mC == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	gC = Fn7274(m, dH)
	a = m.M
	if gC == 0 {
		goto am
	}
	Q = gC
	goto aS
cQ:
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gD {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gD + 1
cV:
	gE = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < gE {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = gE + 1
cW:
	gF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gF {
		goto aU
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gG
	if gG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	bJ = dI
	aY = dJ
	gH = b + 144
	gI = 1
	goto cR
cS:
	mF = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[51])))
	mG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gO == 0 {
		goto cX
	}
	mH = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, k, gN)
	a = m.M
	an = mH
cY:
	if an != 0 {
		goto cZ
	}
	gP = 0
c0:
	gQ = 0
	dW = 0
	bQ = i
	dX = c
	dY = e
	dZ = gP
	d0 = 119
	d1 = gQ
	d2 = gQ
	d3 = h
	d4 = g
	d5 = d
	goto af
cX:
	mI = m.Env.PyObject_GetAttr(m, k, gN)
	a = m.M
	an = mI
	goto cY
c1:
	gR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gR {
		goto aV
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gS
	if gS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
	if bK == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	mK = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[59])))
	mL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if gU == 0 {
		goto c2
	}
	mM = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, i, gT)
	a = m.M
	p = mM
c3:
	if p != 0 {
		goto c4
	}
	hc = 0
c5:
	q = 120
	r = i
	s = e
	t = 0
	u = hc
	v = d
	goto a
cZ:
	mJ = m.Env.PyObject_SetItem(m, an, g, i)
	a = m.M
	if 0 <= mJ {
		goto c1
	}
	gP = an
	goto c0
c2:
	mN = m.Env.PyObject_GetAttr(m, i, gT)
	a = m.M
	p = mN
	goto c3
c6:
	hd = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hd {
		goto aW
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = he
	if he != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aW:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[60])))
	ai = Fn7263(m, m5)
	a = m.M
	if ai == 0 {
		ed = hb
		goto M
	}
	m6 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[61])))
	m7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hg == 0 {
		goto c7
	}
	m8 = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, ai, hf)
	a = m.M
	R = m8
c8:
	if R != 0 {
		goto c9
	}
	cw = 0
	cR = cw
	cS = i
	cT = c
	cU = e
	cV = cw
	cW = 121
	cX = ai
	cY = cw
	cZ = h
	c0 = g
	c1 = d
	c2 = cw
	goto bQ
c4:
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gV + 1
da:
	gW = 120
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		gX = 0
		cN = gX
		cO = gX
		goto r
	}
	gY = 0
	gZ = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[62])))
	mP = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[63])))
	mQ = m.Env.PyDict_SetItem(m, C, mO, mP)
	a = m.M
	if mQ < gY {
		cN = gY
		cO = C
		goto r
	}
	dL = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[64])))
	mT = m.Env.PyDict_SetItem(m, C, mS, e)
	a = m.M
	if mT < dL {
		cN = dL
		cO = C
		goto r
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mU = m.G23
	mV = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[65])))
	if g0 == mU {
		goto db
	}
	mW = m.G18
	if g0 != mW {
		goto dc
	}
db:
	mX = Fn7456(m, d, g1)
	a = m.M
	ao = mX
dd:
	if ao == 0 {
		cN = dL
		cO = C
		goto r
	}
	g2 = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[66])))
	m1 = m.Env.PyDict_SetItem(m, C, m0, ao)
	a = m.M
	if g2 <= m1 {
		goto de
	}
	V = p
	W = g2
	X = i
	Y = c
	Z = e
	aa = p
	ab = gW
	ac = ao
	ad = h
	ae = g
	af = d
	ag = C
	goto d
dc:
	mY = m.Env.PyObject_GetItem(m, d, g1)
	a = m.M
	ao = mY
	goto dd
de:
	g3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g3 {
		goto aX
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g4
	if g4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	cv = m.Env.PyObject_VectorcallMethod(m, m3, b+144, int32(-2147483646), int32(0))
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g5 {
		goto aY
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g6
	if g6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aY:
	g7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g7 {
		goto aZ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g8
	if g8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g9 {
		goto a0
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ha
	if ha != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	hb = 0
	if cv != 0 {
		goto c6
	}
	hc = hb
	goto c5
c7:
	m9 = m.Env.PyObject_GetAttr(m, ai, hf)
	a = m.M
	R = m9
	goto c8
c9:
	hh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hh {
		goto a1
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hi
	if hi != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a1:
	na = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nb = m.G32
	if na == nb {
		goto df
	}
	bL = R
	dO = 0
	hn = b + 148
	ho = -2147483648
dg:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dO
	E = Fn7264(m, bL, hn, ho, hp)
	a = m.M
	Fn7241(m, dO)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hq {
		goto a2
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hr
	if hr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
a2:
	if E != 0 {
		goto dh
	}
	ed = 0
	goto M
df:
	dM = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < hj {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = hj + 1
di:
	hk = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hk {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hk + 1
dj:
	hl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hl {
		goto a3
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hm
	if hm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a3:
	bL = dM
	dO = dN
	hn = b + 144
	ho = 1
	goto dg
dh:
	hs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hs {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hs + 1
dk:
	ht = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ht {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ht + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	hu = 0
	bM = m.Env.PyObject_VectorcallMethod(m, nd, b+144, int32(-2147483644), hu)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hv {
		goto a4
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hw
	if hw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	if bM == 0 {
		jR = i
		jS = 121
		jT = hu
		ec = E
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bM
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	n = m.Env.PyObject_VectorcallMethod(m, nf, b+144, int32(-2147483646), int32(0))
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hx {
		goto a5
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hy
	if hy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	hz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hz {
		goto a6
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hA
	if hA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a6:
	hB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hB {
		goto a7
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hC
	if hC != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a7:
	dP = 0
	if n == dP {
		ed = dP
		goto M
	}
	ng = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[70])))
	nh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if hE == 0 {
		goto dm
	}
	ni = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, k, hD)
	a = m.M
	F = ni
dn:
	hF = 122
	if F == 0 {
		q = hF
		r = i
		s = e
		t = n
		u = dP
		v = d
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hG {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hG + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	hH = 0
	cx = m.Env.PyObject_VectorcallMethod(m, nl, b+144, int32(-2147483646), hH)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hI {
		goto X
	}
	dQ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		hK = dQ
		goto dp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hJ {
		goto X
	}
	hK = hJ
dp:
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hL
	if hL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	if cx == 0 {
		q = hF
		r = i
		s = e
		t = n
		u = hH
		v = d
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hM {
		goto a8
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hN
	if hN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
a8:
	hO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hO {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hO + 1
dq:
	nm = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[70])))
	nn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if hQ == 0 {
		goto dr
	}
	no = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, k, hP)
	a = m.M
	S = no
ds:
	hR = 123
	hS = 0
	if S != 0 {
		goto dt
	}
	hT = 0
	as = n
	at = i
	au = c
	av = e
	aw = hS
	ax = hR
	ay = n
	az = hT
	aA = h
	aB = g
	aC = d
	aD = hT
	goto p
dm:
	nj = m.Env.PyObject_GetAttr(m, k, hD)
	a = m.M
	F = nj
	goto dn
dr:
	np = m.Env.PyObject_GetAttr(m, k, hP)
	a = m.M
	S = np
	goto ds
dt:
	nq = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[72])))
	nr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if hV == 0 {
		goto du
	}
	ns = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, S, hU)
	a = m.M
	aZ = ns
dv:
	if aZ != 0 {
		goto dw
	}
	as = n
	at = i
	au = c
	av = e
	aw = hS
	ax = hR
	ay = n
	az = 0
	aA = h
	aB = g
	aC = d
	aD = S
	goto p
du:
	nt = m.Env.PyObject_GetAttr(m, S, hU)
	a = m.M
	aZ = nt
	goto dv
dw:
	hW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hW {
		goto a9
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hX
	if hX != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	cy = m.Env.PyObject_VectorcallMethod(m, nv, b+144, int32(-2147483646), int32(0))
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hY {
		goto ba
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hZ
	if hZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ba:
	h0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h0 {
		goto bb
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h1
	if h1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bb:
	if cy == 0 {
		q = 123
		r = i
		s = e
		t = n
		u = 0
		v = d
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if !(h2 <= 1073741823) {
		z = i
		A = n
		B = 0
		goto b
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = h3
	dR = 0
	if h3 == dR {
		cJ = cy
		cK = i
		cL = n
		cM = dR
		goto s
	}
	z = i
	A = n
	B = dR
	goto b
cT:
	if h4 == 0 {
		goto bW
	}
	h5 = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[48])))
	dS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[74])))
	nz = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, ny, dS, nz)
	a = m.M
	if bN == 0 {
		goto dx
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h6 {
		T = bN
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = h6 + 1
	T = bN
bc:
	nD = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[75])))
	nE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if ia == 0 {
		goto dy
	}
	nF = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, T, h9)
	a = m.M
	U = nF
dz:
	if U != 0 {
		goto dA
	}
	bO = 0
	as = T
	at = bO
	au = c
	av = e
	aw = bO
	ax = 125
	ay = bO
	az = bO
	aA = h
	aB = g
	aC = d
	aD = bO
	goto p
dx:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 == 0 {
		goto dB
	}
	nA = m.G8
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_GivenExceptionMatches(m, h7, nB)
	a = m.M
	if nC == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	h8 = Fn7274(m, dS)
	a = m.M
	if h8 == 0 {
		goto ao
	}
	T = h8
	goto bc
dy:
	nG = m.Env.PyObject_GetAttr(m, T, h9)
	a = m.M
	U = nG
	goto dz
dA:
	ib = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ib {
		goto bd
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ic
	if ic != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bd:
	nH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nI = m.G32
	if nH == nI {
		goto dC
	}
	a0 = 0
	ii = b + 148
	bP = U
	ij = -2147483646
dD:
	nJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nJ
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	ik = 0
	j = Fn7264(m, bP, ii, ij, ik)
	a = m.M
	if a0 == ik {
		goto Y
	}
	il = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < il {
		goto Y
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = im
	if im != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	in = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < in {
		goto be
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = io
	if io != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
be:
	if j != 0 {
		goto dE
	}
	aj = 125
	ak = 0
	goto c
dC:
	dT = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(U)+12))
	id = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < id {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = id + 1
dF:
	ie = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ie {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = ie + 1
dG:
	ig = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ig {
		goto bf
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ih
	if ih != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bf:
	a0 = dU
	ii = b + 144
	bP = dT
	ij = 3
	goto dD
dE:
	ip = m.G5
	if j == ip {
		iq = 0
		z = iq
		A = iq
		B = ip
		goto b
	}
	ir = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ir {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ir + 1
dH:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	J = m.Env.PyObject_VectorcallMethod(m, nL, b+144, int32(-2147483647), dV)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < is {
		goto bg
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = it
	if it != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bg:
	if J == 0 {
		q = 126
		r = 0
		s = e
		t = dV
		u = j
		v = d
		goto a
	}
	nM = m.G33
	if J == nM {
		goto bh
	}
	nN = m.G34
	if J == nN {
		goto bh
	}
	nO = m.G5
	if J != nO {
		goto dI
	}
bh:
	nP = m.G33
	jz = base.B2i32(J == nP)
	goto aq
dI:
	iu = 0
	iv = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if iu <= iv {
		jz = iv
		goto aq
	}
	iw = 0
	dW = iu
	bQ = J
	dX = c
	dY = e
	dZ = iw
	d0 = 126
	d1 = iw
	d2 = j
	d3 = h
	d4 = g
	d5 = d
	goto af
bX:
	nT = m.Env.PyObject_GetAttr(m, k, iA)
	a = m.M
	G = nT
	goto bY
P:
	cA = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[77])))
	iP = Fn7455(m, h, nX)
	a = m.M
	if cA <= iP {
		goto dJ
	}
	q = 129
	r = f
	s = e
	t = 0
	u = cA
	v = d
	goto a
b1:
	*(*int32)(unsafe.Add(a, uint32(f))) = bR + 1
	if bR == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	iL = m.G5
	if f != iL {
		goto P
	}
	iM = 0
	z = iL
	A = iM
	B = iM
	goto b
bi:
	iN = m.G5
	if f != iN {
		goto P
	}
	iO = 0
	z = iN
	A = iO
	B = iO
	goto b
dJ:
	nY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if iP == 0 {
		goto dK
	}
	nZ = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[59])))
	if cB == 0 {
		goto dL
	}
	n0 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, f, iQ)
	a = m.M
	o = n0
dM:
	if o == 0 {
		jy = cA
		goto as
	}
	iR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iR {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = iR + 1
dN:
	d7 = 130
	K = m.Env.PyDict_New(m)
	a = m.M
	if K != 0 {
		goto dO
	}
	jR = f
	jS = d7
	jT = 0
	ec = o
	goto an
dK:
	oi = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[78])))
	if cB == 0 {
		goto dP
	}
	oj = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, f, i7)
	a = m.M
	H = oj
dQ:
	i8 = 132
	if H != 0 {
		goto dR
	}
	q = i8
	r = f
	s = e
	t = 0
	u = cA
	v = d
	goto a
dL:
	n1 = m.Env.PyObject_GetAttr(m, f, iQ)
	a = m.M
	o = n1
	goto dM
dO:
	iS = 0
	iT = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[62])))
	n3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[63])))
	n4 = m.Env.PyDict_SetItem(m, K, n2, n3)
	a = m.M
	if n4 < iS {
		eb = iS
		goto N
	}
	d8 = 0
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[64])))
	n7 = m.Env.PyDict_SetItem(m, K, n6, e)
	a = m.M
	if n7 < d8 {
		eb = d8
		goto N
	}
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n8 = m.G23
	n9 = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[65])))
	if iU == n8 {
		goto dS
	}
	oa = m.G18
	if iU != oa {
		goto dT
	}
dS:
	ob = Fn7456(m, d, iV)
	a = m.M
	ap = ob
dU:
	if ap == 0 {
		eb = d8
		goto N
	}
	iW = 0
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[66])))
	of = m.Env.PyDict_SetItem(m, K, oe, ap)
	a = m.M
	if iW <= of {
		goto dV
	}
	V = o
	W = K
	X = f
	Y = c
	Z = e
	aa = ap
	ab = d7
	ac = iW
	ad = h
	ae = g
	af = d
	ag = o
	goto d
dT:
	oc = m.Env.PyObject_GetItem(m, d, iV)
	a = m.M
	ap = oc
	goto dU
dV:
	iX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iX {
		goto bj
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iY
	if iY != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	cC = m.Env.PyObject_VectorcallMethod(m, oh, b+144, int32(-2147483646), int32(0))
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iZ {
		goto bk
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i0
	if i0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bk:
	i1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < i1 {
		goto bl
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = i2
	if i2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bl:
	i3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i3 {
		goto bm
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i4
	if i4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bm:
	if cC == 0 {
		jy = 0
		goto as
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i5 {
		goto at
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i6
	bS = 0
	if i6 == bS {
		cJ = cC
		cK = f
		cL = bS
		cM = bS
		goto s
	}
	z = f
	A = bS
	B = bS
	goto b
dP:
	ok = m.Env.PyObject_GetAttr(m, f, i7)
	a = m.M
	H = ok
	goto dQ
dR:
	i9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i9 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = i9 + 1
dW:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cD
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	cE = m.Env.PyObject_VectorcallMethod(m, om, b+144, int32(-2147483647), cD)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ja {
		goto Z
	}
	d9 = ja + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d9
	if d9 != 0 {
		jc = d9
		goto dX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jb {
		goto Z
	}
	jc = jb
dX:
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jd
	if jd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if cE == 0 {
		q = i8
		r = f
		s = e
		t = 0
		u = cD
		v = d
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < je {
		goto bn
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jf
	if jf != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bn:
	on = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[59])))
	oo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if jh == 0 {
		goto dY
	}
	op = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, f, jg)
	a = m.M
	y = op
dZ:
	if y == 0 {
		jw = cD
		goto au
	}
	ji = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ji {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ji + 1
d0:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq != 0 {
		goto d1
	}
	ea = 0
	jt = ea
	ju = ea
	jv = ea
	goto av
dY:
	oq = m.Env.PyObject_GetAttr(m, f, jg)
	a = m.M
	y = oq
	goto dZ
d1:
	jj = 0
	jk = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[62])))
	os = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[79])))
	ot = m.Env.PyDict_SetItem(m, aq, or, os)
	a = m.M
	if !(jj <= ot) {
		jt = 0
		ju = jj
		jv = aq
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
	cF = m.Env.PyObject_VectorcallMethod(m, ov, b+144, int32(-2147483646), int32(0))
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jl {
		goto bo
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jm
	if jm != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bo:
	jn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jn {
		goto bp
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jo
	if jo != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bp:
	jp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jp {
		goto bq
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jq
	if jq != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bq:
	if cF == 0 {
		jw = 0
		goto au
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jr {
		goto at
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = js
	cG = 0
	if js != 0 {
		z = f
		A = cG
		B = cG
		goto b
	}
	cJ = cF
	cK = f
	cL = cG
	cM = cG
	goto s
bV:
	jE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jE {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jE + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = d
	jF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jF {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jF + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ar
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	cH = m.Env.PyObject_VectorcallMethod(m, oC, b+144, int32(-2147483646), int32(0))
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jG {
		goto br
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jH
	if jH != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
br:
	jI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jI {
		goto bs
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jJ
	if jJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bs:
	if cH == 0 {
		jK = 0
		q = 127
		r = jK
		s = e
		t = jK
		u = j
		v = d
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jL {
		goto ap
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jM
	cI = 0
	if jM != 0 {
		z = cI
		A = cI
		B = j
		goto b
	}
	cJ = cH
	cK = cI
	cL = cI
	cM = j
	goto s
}
func Fn8191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bC, ji, b, c, bD, dC, jj, jk, jl, dD, jm, S, jn, dE, jo, jp int32
	var jq, jr, js, bE, bF, dF, dG, dH, dI, dJ, dK, dL, dM, jt, k, bG int32
	var dN, dO, bi, cw, dP, dQ, cx, T, cy, dR, ju, jv, jw, jx, dS, dT int32
	var aF, jy, dU, dV, jz, jA, dW, e, dX, jB, dY, dZ, d0, aG, d1, d2 int32
	var d3, bH, jC, aH, d4, jD, bI, bJ, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, bK, bL, ee, ef, cz, eg, eh, ei, ej, ek, cA, bj, jE, cB, aI int32
	var jF, el, cC, em, cD, en, jG, aa, s, t, eo, bM, ep, jH, jI, jJ int32
	var eq, jK, U, jL, jM, bN, bO, er, es, et, eu, ev, ew, ex, ey, d int32
	var bP, ez, eA, aT, cE, eB, eC, jN, eD, jO, jP, eE, eF, bQ, eG, jQ int32
	var cF, bk, eH, jR, cG, bl, eI, jS, eJ, bR, eK, eL, bm, jT, jU, jV int32
	var jW, cH, eM, eN, eO, jX, jY, jZ, bS, eP, bn, eQ, bo, eR, bT, eS int32
	var eT, v, j0, j1, bp, ab, j2, bq, j3, br, j4, bs, j5, j6, eU, eV int32
	var i, j, u, g, bt, j7, j8, cI, j9, ka, eW, eX, kb, kc, kd, ke int32
	var D, bU, cJ, kf, kg, eY, eZ, kh, ki, kj, e0, kk, kl, cK, km, kn int32
	var e1, e2, ko, kp, kq, cL, kr, ks, e3, V, e4, kt, ku, kv, e5, kw int32
	var kx, aU, cM, e6, e7, e8, ky, kz, kA, kB, kC, kD, kE, kF, W, e9 int32
	var kG, kH, kI, kJ, fa, kK, kL, aV, cN, fb, fc, fd, kM, kN, kO, kP int32
	var kQ, kR, kS, kT, kU, kV, cO, cP, fe, ff, fg, fh, kW, fi, fj, kX int32
	var aW, aX, ac, aJ, kY, cQ, bV, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var kZ, ft, k0, fu, k1, k2, k3, fv, k4, k5, k6, k7, aY, fw, fx, k8 int32
	var ad, fy, bu, k9, fz, O, fA, aK, cR, bW, fB, fC, fD, fE, bX, fF int32
	var fG, fH, fI, fJ, fK, la, fL, lb, fM, lc, ld, le, fN, lf, lg, lh int32
	var li, aZ, fO, fP, cS, fQ, fR, fS, bY, bZ, fT, fU, lj, lk, ll, lm int32
	var ln, fV, fW, fX, fY, fZ, f0, f1, f2, cT, ae, af, ag, bv, l, n int32
	var o, p, q, F, r, w, b0, f3, f4, f5, f6, f7, b1, f8, f9, b2 int32
	var ga, gb, gc, a0, a1, a2, a3, lo, gd, lp, lq, lr, ge, ls, lt, lu int32
	var lv, G, gf, gg, gh, gi, lw, lx, ly, lz, lA, cU, gj, gk, lB, cV int32
	var gl, b3, gm, gn, gp, gq, bw, b4, gr, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, b5, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, f, x, y, h, z, A, lC, gQ, lD, lE, lF, aL, cW, cX int32
	var cY, lG, gR, lH, lI, cZ, lJ, lK, lL, lM, gS, c0, E, gT, gU, gV int32
	var gW, gX, c1, gY, lN, lO, lP, lQ, gZ, g0, aM, lR, g1, g2, lS, lT int32
	var g3, B, g4, lU, g5, g6, g7, aN, g8, g9, ha, b6, lV, hb, aO, lW int32
	var b7, b8, hc, hd, he, hf, hg, hh, hi, hj, hk, bx, b9, hl, hm, c2 int32
	var hn, ho, hp, hq, hr, ca, lX, c3, aP, lY, hs, c4, ht, c5, hu, lZ int32
	var aQ, aR, aS, c6, hv, l3, l4, l5, l6, l7, l8, l9, hw, hx, hy, a4 int32
	var hz, ma, mb, mc, md, me, mf, mg, hA, hB, mh, mi, c7, c8, hC, hD int32
	var cb, cc, hE, hF, a5, hG, mj, mk, ml, hH, mm, C, hI, mn, mo, by int32
	var mp, mq, mr, c9, ms, mt, mu, P, mv, mw, ah, da, hJ, mx, my, mz int32
	var mA, cd, mB, mC, mD, mE, db, hK, mF, mG, mH, mI, mJ, mK, mL, ce int32
	var mM, dc, hL, mN, mO, mP, mQ, mR, mS, mT, hM, mU, hN, hO, hP, hQ int32
	var mV, mW, mX, mY, X, hR, mZ, hS, m0, m1, m2, H, dd, hT, hU, de int32
	var hV, m3, m4, df, hW, hX, m5, dg, hY, m6, hZ, cf, bz, m7, m8, h0 int32
	var h1, m9, na, nb, cg, nc, nd, dh, h2, ne, nf, ng, nh, ni, nj, nk int32
	var h3, nl, h4, ch, h5, nm, nn, no, h6, np, Y, nq, nr, a6, a7, h7 int32
	var h8, di, dj, h9, ia, ci, cj, ck, cl, ib, ai, ns, dk, ic, id, cm int32
	var dl, ie, ig, ih, ii, nt, nu, nv, dm, ij, ik, nw, bA, dn, do, dp int32
	var dq, dr, il, im, in, io, ip, iq, nx, ny, cn, ir, is, it, iu, iv int32
	var aj, ak, al, iw, ix, ds, co, cp, iy, cq, cr, cs, dt, I, J, K int32
	var L, Q, N, R, du, nz, nA, iz, dv, dw, dx, bB, Z, iA, iB, iC int32
	var iD, nB, nC, nD, nE, nF, dy, iE, iF, nG, dz, dA, iG, iH, iI, iJ int32
	var iK, iL, am, an, ao, ap, aq, ar, as, at, iM, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, ct, iN, iO, cu, iP, iQ, cv, iR, iS, iT int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, dB, iU, iV, iW, iX, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var nH, nI, je, jf, nJ, nK, jg, jh int64
	var nL, nM float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jl, jq, jw, jJ, jW, jZ, kd, kj, kq, kv, kI, ln, lF, lP, l5, mc
	_, _, _, _, _, _, _, _, _ = ml, mH, mP, mX, m2, nb, ng, no, nv
	bC = 0
	ji = m.G0
	b = ji - 432
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bC
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bD != 0 {
		goto bd
	}
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dC + 4092
	jj = m.G9
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, dC+59457, b)
	a = m.M
	cx = bC
ao:
	T = 0
	au = T
	av = T
	aw = T
	ax = cx
	ay = T
	az = T
	aA = T
	aB = T
	aC = 654
	aD = T
	aE = T
f:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if ct == 0 {
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iN {
		goto p
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iO
	if iO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
p:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if cu == 0 {
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iP {
		goto q
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iQ
	if iQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
q:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if cv == 0 {
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iR {
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iS
	if iS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
r:
	iT = m.G1
	Fn7935(m, iT+38052, aC, iT+1860)
	a = m.M
	a8 = au
	a9 = av
	ba = aw
	bb = ax
	bc = ay
	bd = az
	be = aA
	bf = aB
	bg = aD
	bh = aE
	dB = 0
ap:
	if bc == 0 {
		goto s
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iU {
		goto s
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iV
	if iV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	if a8 == 0 {
		goto t
	}
	iW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iW {
		goto t
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iX
	if iX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
t:
	if be == 0 {
		goto u
	}
	iY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iY {
		goto u
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iZ
	if iZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	if bf == 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < i0 {
		goto v
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = i1
	if i1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
v:
	if bh == 0 {
		goto w
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < i2 {
		goto w
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = i3
	if i3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
w:
	if bd == 0 {
		goto x
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < i4 {
		goto x
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = i5
	if i5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
x:
	if bg == 0 {
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i6 {
		goto y
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i7
	if i7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if ba == 0 {
		goto z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < i8 {
		goto z
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = i9
	if i9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	if a9 == 0 {
		goto A
	}
	ja = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ja {
		goto A
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jb
	if jb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	if bb == 0 {
		goto B
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jc {
		goto B
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jd
	if jd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
B:
	m.G0 = b + 432
	return dB
be:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cy != 0 {
		goto bf
	}
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR + 49366
	ju = m.G9
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, dR+59457, b+32)
	a = m.M
	aW = bi
	aX = 656
i:
	ac = 0
	au = ac
	av = ac
	aw = ac
	ax = aW
	ay = k
	az = ac
	aA = ac
	aB = ac
	aC = aX
	aD = ac
	aE = ac
	goto f
bd:
	dD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dD {
		S = bD
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dD + 1
	jm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	S = jm
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = S
	jn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if jn == 0 {
		dE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dE + 68681
		jo = m.G9
		jp = *(*int32)(unsafe.Add(a, uint32(jo)))
		jq = m.Env.PyErr_Format(m, jp, dE+59457, b+16)
		a = m.M
		cx = 0
		goto ao
	}
	jr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	js = m.G32
	if jr == js {
		goto bh
	}
	dJ = S
	dK = 0
	dL = b + 400 | 4
	dM = -2147483645
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dK
	jt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = jt
	k = Fn7923(m, dJ, dL, dM)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if bG == 0 {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bi
	cw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	dP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	if k != 0 {
		goto be
	}
	cx = bi
	goto ao
bh:
	bE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dF {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dF + 1
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dG + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bF
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ar:
	dJ = bF
	dK = bE
	dL = b + 400
	dM = 4
	goto bi
c:
	iM = 0
	au = am
	av = iM
	aw = iM
	ax = an
	ay = k
	az = at
	aA = ao
	aB = ap
	aC = aq
	aD = ar
	aE = as
	goto f
g:
	lC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if lC != 0 {
		goto bl
	}
	gQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gQ + 43304
	lD = m.G9
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_Format(m, lE, gQ+59457, b+48)
	a = m.M
	am = f
	an = 0
	ao = x
	ap = y
	aq = 671
	ar = h
	as = z
	at = A
	goto c
as:
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	f = gJ
	x = gK
	y = gL
	h = gM
	z = gN
	A = gP
	goto g
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if b0 == 0 {
		goto D
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < f3 {
		goto D
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = f4
	if f4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
D:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = f5
	if w == f5 {
		goto E
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f6 {
		goto E
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f7
	if f7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if b1 == 0 {
		goto F
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f8 {
		goto F
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = f9
	if f9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if b2 == 0 {
		goto G
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ga {
		goto G
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gb
	if gb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	gc = m.G1
	Fn7935(m, gc+38052, F, gc+1860)
	a = m.M
	Fn8146(m, bj, b+420, b+428, b+424)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = a2
	a3 = m.Env.PyTuple_FromArray(m, b+400, int32(3))
	a = m.M
	if a3 == 0 {
		goto H
	}
	lo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lo)+64))
	if gd != 0 {
		goto bm
	}
	lp = m.Env.PyObject_Call(m, e, a3, int32(0))
	a = m.M
	G = lp
at:
	gf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gf {
		goto au
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gg
	if gg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	gh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gh {
		goto av
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gi
	if gi != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	if G == 0 {
		goto H
	}
	lw = m.G33
	if G == lw {
		goto aw
	}
	lx = m.G34
	if G == lx {
		goto aw
	}
	ly = m.G5
	if G != ly {
		goto bn
	}
aw:
	lz = m.G33
	cU = base.B2i32(G == lz)
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto ax
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gk
	if gk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	if cU < 0 {
		goto H
	}
	if cU != 0 {
		goto bp
	}
	lB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7944(m, lB, a0, a1, a2)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cV
H:
	gl = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = aa
	if b3 == 0 {
		goto I
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gm {
		goto I
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gn
	if gn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
I:
	if s == 0 {
		goto J
	}
	gp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gp {
		goto J
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gq
	if gq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bw = 0
	b4 = 656
	if t == bw {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	am = l
	an = bw
	ao = n
	ap = o
	aq = b4
	ar = p
	as = q
	at = r
	goto c
d:
	bv = 0
	l = ae
	n = af
	o = bv
	p = bv
	q = bv
	F = ag
	r = bv
	w = bv
	goto a
ay:
	cT = 0
	l = d
	n = f0
	o = f1
	p = cT
	q = cT
	F = eT
	r = cT
	w = f2
	goto a
az:
	fY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fY {
		goto aA
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fZ
	if fZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	f0 = 0
	f1 = 0
	f2 = fX
	goto ay
l:
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fT {
		goto aB
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fU
	if fU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	lj = Fn8130(m)
	a = m.M
	if lj != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bY
	lk = m.G1
	ll = m.G39
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_Format(m, lm, lk+49410, b+384)
	a = m.M
bq:
	fV = 0
	if ab != 0 {
		fX = fV
		goto az
	}
	fW = 0
	f0 = fW
	f1 = fW
	f2 = fV
	goto ay
K:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cR
	if bW == 0 {
		goto L
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fB {
		goto L
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fC
	if fC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fD + 1
br:
	fE = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = aa
	if bX == 0 {
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fF {
		goto M
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fG
	if fG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
M:
	if s == 0 {
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto N
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	if t == 0 {
		goto O
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fJ {
		goto O
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fK
	if fK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	la = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[81])))
	lb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(lb)+64))
	if fM != 0 {
		goto bs
	}
	lc = m.Env.PyObject_Call(m, e, fL, int32(0))
	a = m.M
	aZ = lc
aC:
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fO {
		goto aD
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fP
	if fP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	if aZ != 0 {
		goto bt
	}
	cS = 0
	au = d
	av = cS
	aw = cS
	ax = cS
	ay = k
	az = g
	aA = i
	aB = j
	aC = 656
	aD = D
	aE = u
	goto f
aE:
	l = d
	n = i
	o = j
	p = D
	q = u
	F = 667
	r = g
	w = cL
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aK
	if aK != 0 {
		cR = aK
		goto K
	}
	goto aE
P:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cQ
	if bV == 0 {
		goto Q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fk {
		goto Q
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fl
	if fl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Q:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fm
	if s == fm {
		goto R
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		goto R
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if aa == 0 {
		goto S
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fp {
		goto S
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fq
	if fq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	if t == 0 {
		goto T
	}
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto T
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	kZ = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[81])))
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(k0)+64))
	if fu != 0 {
		goto bu
	}
	k1 = m.Env.PyObject_Call(m, e, ft, int32(0))
	a = m.M
	aY = k1
aF:
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fw {
		goto aG
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fx
	if fx != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	k8 = m.G5
	if aY != 0 {
		goto bv
	}
	ad = 0
	au = k8
	av = ad
	aw = ad
	ax = ad
	ay = k
	az = ad
	aA = ad
	aB = ad
	aC = 656
	aD = ad
	aE = ad
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aJ
	kY = m.G5
	if aJ != 0 {
		cQ = aJ
		goto P
	}
	ae = kY
	af = aT
	ag = 669
	goto d
bf:
	jx = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[82])))
	aF = m.Env.X_PyType_Lookup(m, dS, dT)
	a = m.M
	if aF == 0 {
		goto bw
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(jy)+136))
	if dU != 0 {
		goto bx
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dV {
		e = aF
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dV + 1
	e = aF
aH:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dX
	jB = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[83])))
	aG = m.Env.X_PyType_Lookup(m, dZ, d0)
	a = m.M
	if aG == dX {
		goto by
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+136))
	if d2 != 0 {
		goto bz
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aG
	aH = aG
	d4 = d1
bB:
	jD = m.G32
	if d4 == jD {
		goto bC
	}
	d9 = aH
	ea = 0
	eb = b + 404
	ec = -2147483648
bD:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ea
	bK = Fn7923(m, d9, eb, ec)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if bL == ed {
		goto U
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto U
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ef
	if ef != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+428))
	eg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eg {
		goto aI
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = eh
	if eh != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aI:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ei
	if bK == ei {
		goto V
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aJ:
	cA = b + 404
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	cB = jE
bE:
	aI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if aI == 0 {
		goto bF
	}
	jF = m.G5
	if aI != jF {
		goto bG
	}
bF:
	el = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if el != 0 {
		cB = el
		goto bE
	}
	cC = 0
	aa = cC
	s = cC
	t = cC
bH:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eo
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bM != 0 {
		goto bI
	}
	ep = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ep + 12122
	jH = m.G9
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_Format(m, jI, ep+59457, b+256)
	a = m.M
	ae = eo
	af = 0
	ag = 657
	goto d
bx:
	dW = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, aF, cy, dS)
	a = m.M
	if dW != 0 {
		e = dW
		goto aH
	}
	aW = bi
	aX = 656
	goto i
bw:
	jz = m.G4
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	m.Env.PyErr_SetObject(m, jA, dT)
	a = m.M
	aW = bi
	aX = 656
	goto i
bJ:
	fi = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if fc != 0 {
		goto bK
	}
	fj = fi
bL:
	kX = m.Env.PyLong_FromLong(m, fj+1)
	a = m.M
	aJ = kX
	goto k
bM:
	fg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if e7 != 0 {
		goto bN
	}
	fh = fg
bO:
	kW = m.Env.PyLong_FromLong(m, fh+1)
	a = m.M
	aK = kW
	goto j
V:
	cO = 0
	cP = 656
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		aW = cO
		aX = cP
		goto i
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ff
	if ff != 0 {
		aW = cO
		aX = cP
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aW = cO
	aX = cP
	goto i
by:
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	m.Env.PyErr_SetObject(m, kV, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	goto V
bz:
	bH = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, aG, dY, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bH
	if bH == 0 {
		goto V
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aH = bH
	d4 = jC
	goto bB
bC:
	bI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d5 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5 + 1
bP:
	d6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d6 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d6 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bJ
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto aK
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	d9 = bJ
	ea = bI
	eb = b + 400
	ec = 1
	goto bD
bG:
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = em + 1
bR:
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < en {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = en + 1
bS:
	jG = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aa = aI
	s = cD
	t = jG
	goto bH
bI:
	eq = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eq {
		U = bM
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eq + 1
	jK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = jK
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = U
	jL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jM = m.G32
	if jL == jM {
		goto bU
	}
	ev = 0
	ew = U
	ex = cA
	ey = -2147483647
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ev
	d = Fn7923(m, ew, ex, ey)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if bP == 0 {
		goto W
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ez {
		goto W
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eA
	if eA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
W:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aT
	cE = *(*int32)(unsafe.Add(a, uint32(b)+424))
	eB = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eB {
		goto aL
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = eC
	if eC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	if d != 0 {
		goto bW
	}
	ae = 0
	af = aT
	ag = 657
	goto d
bU:
	bN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	er = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < er {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = er + 1
bX:
	es = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < es {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = es + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bO
	et = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < et {
		goto aM
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eu
	if eu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	ev = bN
	ew = bO
	ex = b + 400
	ey = 2
	goto bV
bW:
	jN = m.G5
	if d == jN {
		goto bZ
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = m.G16
	if eD == jO {
		goto b0
	}
	jP = m.G22
	if eD != jP {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eE != 4 {
		bm = eE
		goto aN
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eG {
		cF = eF
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eG + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cF = jQ
b2:
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eH {
		cG = cF
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eH + 1
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cG = jR
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eI {
		eJ = cG
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eI + 1
	jS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eJ = jS
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bl
	bR = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eK {
		i = bQ
		j = bk
		u = bl
		g = bR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK + 1
	i = bQ
	j = bk
	u = bl
	g = bR
h:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bt
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j8 = Fn8192(m, i, j7, j)
	a = m.M
	if bt <= j8 {
		goto b5
	}
	l = d
	n = i
	o = j
	p = bt
	q = u
	F = 661
	r = g
	w = 0
	goto a
bZ:
	W = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if W != 0 {
		goto b6
	}
	e9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e9 + 22614
	kG = m.G9
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_Format(m, kH, e9+59457, b+272)
	a = m.M
	kJ = m.G5
	ae = kJ
	af = aT
	ag = 669
	goto d
b1:
	eT = 660
	v = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if v == 0 {
		ae = d
		af = aT
		ag = eT
		goto d
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(j1)+112))
	ab = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ab != 0 {
		goto b7
	}
	bY = j0 + 26280
	bZ = 0
	goto l
b8:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eP + 1
b9:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bn
	eQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eQ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eQ + 1
ca:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bo
	eR = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eR + 1
cb:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eS {
		i = bS
		j = bn
		u = bo
		g = bT
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eS + 1
	i = bS
	j = bn
	u = bo
	g = bT
	goto h
aN:
	if bm < 5 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 4
	jT = m.G1
	jU = m.G39
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, jT+98481, b+352)
	a = m.M
	ae = d
	af = aT
	ag = 660
	goto d
b0:
	eL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eL == 4 {
		goto b8
	}
	bm = eL
	goto aN
cc:
	cH = 0
	eM = 660
	if bm < cH {
		ae = d
		af = cH
		ag = eM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bm
	eN = m.G1
	if bm == 1 {
		goto cd
	}
	eO = 26280
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eN + eO
	jX = m.G39
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_Format(m, jY, eN+49410, b+368)
	a = m.M
	ae = d
	af = cH
	ag = eM
	goto d
cd:
	eO = 99017
	goto ce
b7:
	j2 = m.G1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bq == 0 {
		bY = j2 + 99017
		bZ = 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bq
	j3 = m.G1
	br = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if br == 0 {
		bY = j3 + 26280
		bZ = 2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = br
	j4 = m.G1
	bs = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bs == 0 {
		bY = j4 + 26280
		bZ = 3
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bs
	j5 = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	j6 = Fn8128(m, j5, 4)
	a = m.M
	if j6 < 0 {
		fX = v
		goto az
	}
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		i = ab
		j = bq
		u = br
		g = bs
		goto h
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		i = ab
		j = bq
		u = br
		g = bs
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = ab
	j = bq
	u = br
	g = bs
	goto h
b5:
	cI = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ka = Fn8192(m, j, j9, i)
	a = m.M
	if !(cI <= ka) {
		l = d
		n = i
		o = j
		p = cI
		q = u
		F = 662
		r = g
		w = 0
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eW != 0 {
		goto cf
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eX + 8281
	kb = m.G9
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, eX+59457, b+288)
	a = m.M
cg:
	l = d
	n = i
	o = j
	p = cI
	q = u
	F = 663
	r = g
	w = 0
	goto a
ch:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bU
	cJ = 664
	kf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kg = Fn8192(m, D, kf, d)
	a = m.M
	if bU <= kg {
		goto ci
	}
	l = d
	n = i
	o = j
	p = D
	q = u
	F = cJ
	r = g
	w = bU
	goto a
cf:
	ke = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = Fn8132(m, eW, ke, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = D
	if D != 0 {
		goto ch
	}
	goto cg
ci:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eY == 0 {
		eZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = eZ + 8281
		kh = m.G9
		ki = *(*int32)(unsafe.Add(a, uint32(kh)))
		kj = m.Env.PyErr_Format(m, ki, eZ+59457, b+304)
		a = m.M
		l = d
		n = i
		o = j
		p = D
		q = u
		F = cJ
		r = g
		w = bU
		goto a
	}
	e0 = 0
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kl = Fn8192(m, eY, kk, d)
	a = m.M
	if !(e0 <= kl) {
		l = d
		n = i
		o = j
		p = D
		q = u
		F = cJ
		r = g
		w = e0
		goto a
	}
	cK = 0
	km = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kn = Fn8192(m, d, km, D)
	a = m.M
	if !(cK <= kn) {
		l = d
		n = i
		o = j
		p = D
		q = u
		F = 665
		r = g
		w = cK
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if e1 != 0 {
		goto cj
	}
	e2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e2 + 8281
	ko = m.G9
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_Format(m, kp, e2+59457, b+320)
	a = m.M
	e3 = cK
ck:
	l = d
	n = i
	o = j
	p = D
	q = u
	F = 666
	r = g
	w = e3
	goto a
cl:
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if V != 0 {
		goto cm
	}
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e4 + 15822
	kt = m.G9
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, e4+59457, b+336)
	a = m.M
	goto aE
cj:
	cL = 0
	kr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ks = Fn8192(m, d, kr, e1)
	a = m.M
	if cL <= ks {
		goto cl
	}
	e3 = cL
	goto ck
cm:
	e5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kw = m.G11
	kx = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[84])))
	if e5 != kw {
		goto cn
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if cM&1 == 0 {
		goto co
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e6 {
		cR = aU
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e6 + 1
	cR = aU
	goto K
cn:
	kD = m.G12
	if e5 != kD {
		goto cp
	}
	nL = *(*float64)(unsafe.Add(a, uint32(V)+8))
	kE = m.Env.PyFloat_FromDouble(m, base.F64_add(nL, float64(1)))
	a = m.M
	aK = kE
	goto j
co:
	e7 = cM & 2
	e8 = int32(uint32(cM) >> 3)
	if e8 == 1 {
		goto bM
	}
	if e8 != 2 {
		goto cq
	}
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(V)+16)))
	nI = int64(*(*uint32)(unsafe.Add(a, uint32(V)+12)))
	je = nH<<30 | nI
	if e7 != 0 {
		goto cr
	}
	jf = je
cs:
	ky = m.Env.PyLong_FromLongLong(m, jf+1)
	a = m.M
	aK = ky
	goto j
cq:
	kz = m.G11
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+48))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, V, aU)
	a = m.M
	aK = kC
	goto j
cr:
	jf = 0 - je
	goto cs
cp:
	kF = m.Env.PyNumber_InPlaceAdd(m, V, aU)
	a = m.M
	aK = kF
	goto j
b6:
	fa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kK = m.G11
	kL = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[84])))
	if fa != kK {
		goto ct
	}
	cN = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cN&1 == 0 {
		goto cu
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fb {
		cQ = aV
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fb + 1
	cQ = aV
	goto P
ct:
	kR = m.G12
	if fa != kR {
		goto cv
	}
	nM = *(*float64)(unsafe.Add(a, uint32(W)+8))
	kS = m.Env.PyFloat_FromDouble(m, base.F64_add(nM, float64(1)))
	a = m.M
	aJ = kS
	goto k
cu:
	fc = cN & 2
	fd = int32(uint32(cN) >> 3)
	if fd == 1 {
		goto bJ
	}
	if fd != 2 {
		goto cw
	}
	nJ = int64(*(*uint32)(unsafe.Add(a, uint32(W)+16)))
	nK = int64(*(*uint32)(unsafe.Add(a, uint32(W)+12)))
	jg = nJ<<30 | nK
	if fc != 0 {
		goto cx
	}
	jh = jg
cy:
	kM = m.Env.PyLong_FromLongLong(m, jh+1)
	a = m.M
	aJ = kM
	goto k
cw:
	kN = m.G11
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+48))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, W, aV)
	a = m.M
	aJ = kQ
	goto k
cx:
	jh = 0 - jg
	goto cy
cv:
	kT = m.Env.PyNumber_InPlaceAdd(m, W, aV)
	a = m.M
	aJ = kT
	goto k
bN:
	fh = 0 - fg
	goto bO
bK:
	fj = 0 - fi
	goto bL
bu:
	k2 = m.G1
	k3 = m.Env.Py_EnterRecursiveCall(m, k2+12836)
	a = m.M
	if k3 != 0 {
		goto aO
	}
	fv = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, e, ft, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fv != 0 {
		aY = fv
		goto aF
	}
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 != 0 {
		goto aO
	}
	k5 = m.G1
	k6 = m.G28
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	m.Env.PyErr_SetString(m, k7, k5+47128)
	a = m.M
aO:
	aY = 0
	goto aF
bv:
	fy = *(*int32)(unsafe.Add(a, uint32(aY)))
	bu = 0
	k9 = m.G5
	if 1073741823 < fy {
		f = k9
		x = bu
		y = bu
		h = bu
		z = bu
		A = bu
		goto g
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fz
	O = 0
	fA = m.G5
	if fz != 0 {
		f = fA
		x = O
		y = O
		h = O
		z = O
		A = O
		goto g
	}
	gJ = fA
	gK = O
	gL = O
	gM = O
	gN = O
	gO = aY
	gP = O
	goto as
bs:
	ld = m.G1
	le = m.Env.Py_EnterRecursiveCall(m, ld+12836)
	a = m.M
	if le != 0 {
		goto aP
	}
	fN = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, e, fL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fN != 0 {
		aZ = fN
		goto aC
	}
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf != 0 {
		goto aP
	}
	lg = m.G1
	lh = m.G28
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	m.Env.PyErr_SetString(m, li, lg+47128)
	a = m.M
aP:
	aZ = 0
	goto aC
bt:
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto aQ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aQ:
	fS = 0
	a8 = d
	a9 = fS
	ba = fS
	bb = 0
	bc = k
	bd = g
	be = i
	bf = j
	bg = D
	bh = u
	dB = g
	goto ap
bp:
	if a0 == 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gt {
		goto X
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gu
	if gu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
X:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gv
	if a1 == gv {
		goto Y
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gw {
		goto Y
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx
	if gx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gy
	if a2 == gy {
		goto Z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gz {
		goto Z
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gA
	if gA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Z:
	gB = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	b5 = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = aa
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gC
	if b5 == gC {
		goto aa
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gD {
		goto aa
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gE
	if gE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aa:
	if s == 0 {
		goto ab
	}
	gF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gF {
		goto ab
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gG
	if gG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	if t == 0 {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gH {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gI
	if gI != 0 {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gJ = l
	gK = n
	gL = o
	gM = p
	gN = q
	gO = t
	gP = r
	goto as
bm:
	lq = m.G1
	lr = m.Env.Py_EnterRecursiveCall(m, lq+12836)
	a = m.M
	if lr != 0 {
		goto aR
	}
	ge = m.T0[gd].(func(*base.Module, int32, int32, int32) int32)(m, e, a3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ge != 0 {
		G = ge
		goto at
	}
	ls = m.Env.PyErr_Occurred(m)
	a = m.M
	if ls != 0 {
		goto aR
	}
	lt = m.G1
	lu = m.G28
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	m.Env.PyErr_SetString(m, lv, lt+47128)
	a = m.M
aR:
	G = 0
	goto at
bn:
	lA = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cU = lA
	goto bo
bl:
	aL = m.Env.PyDict_Copy(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aL
	cW = 0
	cX = 671
	if aL == cW {
		am = f
		an = cW
		ao = x
		ap = y
		aq = cX
		ar = h
		as = z
		at = A
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lG = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(lG)+64))
	if gR == 0 {
		goto cz
	}
	lH = m.G1
	lI = m.Env.Py_EnterRecursiveCall(m, lH+12836)
	a = m.M
	if lI != 0 {
		goto ac
	}
	cZ = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, cY, l1, aL)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cZ
	E = cZ
cB:
	gT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gT {
		goto aS
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gU
	if gU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aS:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gV
	if A == gV {
		goto ad
	}
	gW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gW {
		goto ad
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gX
	if gX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if c1 != 0 {
		goto cC
	}
	gY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY + 49366
	lN = m.G9
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, gY+59457, b+64)
	a = m.M
aT:
	cb = 0
	cc = 673
ae:
	hE = 0
	au = f
	av = hE
	aw = hE
	ax = cb
	ay = k
	az = E
	aA = x
	aB = y
	aC = cc
	aD = h
	aE = z
	goto f
cz:
	c0 = m.Env.PyObject_Call(m, cY, l1, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c0
	if c0 == 0 {
		am = f
		an = cW
		ao = x
		ap = y
		aq = cX
		ar = h
		as = z
		at = A
		goto c
	}
	E = c0
	goto cB
ac:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gS
	am = f
	an = gS
	ao = x
	ap = y
	aq = cX
	ar = h
	as = z
	at = A
	goto c
cA:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ != 0 {
		goto ac
	}
	lK = m.G1
	lL = m.G28
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	m.Env.PyErr_SetString(m, lM, lK+47128)
	a = m.M
	goto ac
aU:
	iL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iL {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iL + 1
cD:
	a8 = iG
	a9 = iH
	ba = iI
	bb = iJ
	bc = k
	bd = E
	be = x
	bf = y
	bg = iK
	bh = z
	dB = E
	goto ap
b:
	du = 0
	Fn7894(m, du)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn7894(m, nz)
	a = m.M
	Fn7894(m, du)
	a = m.M
	Fn7894(m, Q)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	Fn7894(m, nA)
	a = m.M
	iz = m.G1
	Fn7935(m, iz+38052, R, iz+1860)
	a = m.M
	Fn8146(m, ca, b+424, b+428, b+420)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dx
	bB = m.Env.PyTuple_FromArray(m, b+400, int32(3))
	a = m.M
	if bB == du {
		goto af
	}
	Z = Fn7932(m, B, bB, 0)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iA {
		goto aV
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iB
	if iB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aV:
	iC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iC {
		goto aW
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iD
	if iD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aW:
	if Z == 0 {
		goto af
	}
	nB = m.G33
	if Z == nB {
		goto aX
	}
	nC = m.G34
	if Z == nC {
		goto aX
	}
	nD = m.G5
	if Z != nD {
		goto cE
	}
aX:
	nE = m.G33
	dy = base.B2i32(Z == nE)
cF:
	iE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iE {
		goto aY
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iF
	if iF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aY:
	if dy < 0 {
		goto af
	}
	if dy != 0 {
		goto cG
	}
	nG = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7944(m, nG, dv, dw, dx)
	a = m.M
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dz
af:
	Fn7926(m, ca, aR, aQ, aS)
	a = m.M
	au = I
	av = J
	aw = K
	ax = L
	ay = k
	az = E
	aA = x
	aB = y
	aC = 673
	aD = N
	aE = z
	goto f
m:
	dt = 0
	I = f
	J = dt
	K = dt
	L = dt
	Q = cr
	N = h
	R = cs
	goto b
n:
	cr = 0
	cs = cq
	goto m
o:
	iy = 0
	I = f
	J = iy
	K = C
	L = iy
	Q = co
	N = h
	R = cp
	goto b
ag:
	I = f
	J = P
	K = C
	L = ah
	Q = ds
	N = h
	R = 699
	goto b
aZ:
	I = f
	J = P
	K = C
	L = ah
	Q = ix
	N = h
	R = 704
	goto b
e:
	iw = 0
	I = H
	J = iw
	K = iw
	L = aj
	Q = ak
	N = X
	R = al
	goto b
a0:
	aj = 0
	ak = iv
	al = bz
	goto e
a1:
	if aR == 0 {
		goto ah
	}
	il = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < il {
		goto ah
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = im
	if im != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ah:
	if aQ == 0 {
		goto ai
	}
	in = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < in {
		goto ai
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = io
	if io != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ai:
	if aS == 0 {
		goto aj
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ip {
		goto aj
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iq
	if iq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aj:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[81])))
	cn = Fn7932(m, B, ny, 0)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ir {
		goto a2
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = is
	if is != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a2:
	if cn != 0 {
		goto cH
	}
	au = dr
	av = dn
	aw = do
	ax = dp
	ay = k
	az = E
	aA = x
	aB = y
	aC = 673
	aD = dq
	aE = z
	goto f
cI:
	if a5 != 0 {
		goto cJ
	}
	hQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hQ + 8281
	mV = m.G9
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, hQ+59457, b+112)
	a = m.M
	cq = 708
	goto n
a3:
	dn = hN
	do = hO
	dp = hP
	dq = h
	dr = f
	goto a1
a4:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if hF == 0 {
		goto cI
	}
	if a5 != 0 {
		goto cK
	}
	hG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hG + 8281
	mj = m.G9
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, hG+59457, b+208)
	a = m.M
	cq = 683
	goto n
ak:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = g4
	lU = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[83])))
	aN = m.Env.X_PyType_Lookup(m, g6, g7)
	a = m.M
	if aN == g4 {
		goto cL
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+136))
	if g9 != 0 {
		goto cM
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ha {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ha + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aN
	hb = g8
	aO = aN
cO:
	lW = m.G32
	if hb == lW {
		goto cP
	}
	hg = -2147483648
	hh = aO
	hi = cA
	hj = 0
cQ:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hj
	bx = Fn7923(m, hh, hi, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bx
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if b9 == hk {
		goto al
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hl {
		goto al
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hm
	if hm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	hn = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hn {
		goto a5
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ho
	if ho != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
a5:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hp
	if bx == hp {
		goto am
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hq {
		goto a6
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hr
	if hr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	ca = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(ca)+92))
	c3 = lX
cR:
	aP = *(*int32)(unsafe.Add(a, uint32(c3)))
	if aP == 0 {
		goto cS
	}
	lY = m.G5
	if aP != lY {
		goto cT
	}
cS:
	hs = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if hs != 0 {
		c3 = hs
		goto cR
	}
	c4 = 0
	aQ = c4
	aR = c4
	aS = c4
cU:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if c6 != 0 {
		goto cV
	}
	hv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hv + 63614
	l3 = m.G9
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_Format(m, l4, hv+59457, b+80)
	a = m.M
cW:
	cq = 674
	goto n
cC:
	lQ = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[82])))
	aM = m.Env.X_PyType_Lookup(m, gZ, g0)
	a = m.M
	if aM == 0 {
		goto cX
	}
	lR = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(lR)+136))
	if g1 != 0 {
		goto cY
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g2 {
		B = aM
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = g2 + 1
	B = aM
	goto ak
cY:
	g3 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, aM, c1, gZ)
	a = m.M
	if g3 != 0 {
		B = g3
		goto ak
	}
	goto aT
cX:
	lS = m.G4
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	m.Env.PyErr_SetObject(m, lT, g0)
	a = m.M
	goto aT
am:
	c7 = 0
	c8 = 673
	hC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hC {
		cb = c7
		cc = c8
		goto ae
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hD
	if hD != 0 {
		cb = c7
		cc = c8
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cb = c7
	cc = c8
	goto ae
cL:
	mh = m.G4
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	m.Env.PyErr_SetObject(m, mi, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	goto am
cM:
	b6 = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, aN, g5, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b6
	if b6 == 0 {
		goto am
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	hb = lV
	aO = b6
	goto cO
cP:
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hc {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hc + 1
cZ:
	hd = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hd {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hd + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b8
	he = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < he {
		goto a7
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hf
	if hf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a7:
	hg = 1
	hh = b8
	hi = b + 400
	hj = b7
	goto cQ
cT:
	ht = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ht {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ht + 1
c1:
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hu {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hu + 1
c2:
	lZ = m.Env.PyException_GetTraceback(m, aP)
	a = m.M
	aQ = aP
	aR = c5
	aS = lZ
	goto cU
c3:
	hw = 0
	hx = m.Env.PyDict_Contains(m, c6, k)
	a = m.M
	if hw <= hx {
		goto c4
	}
	cr = hw
	cs = 674
	goto m
cV:
	l6 = m.G5
	if c6 != l6 {
		goto c3
	}
	l7 = m.G1
	l8 = m.G26
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, l9, l7+62766)
	a = m.M
	goto cW
c4:
	if hx == 1 {
		hy = 0
		hN = hy
		hO = hy
		hP = 0
		goto a3
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a4 == 0 {
		hz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = hz + 46924
		ma = m.G9
		mb = *(*int32)(unsafe.Add(a, uint32(ma)))
		mc = m.Env.PyErr_Format(m, mb, hz+59457, b+96)
		a = m.M
		cq = 681
		goto n
	}
	md = m.G33
	if a4 == md {
		goto a8
	}
	me = m.G34
	if a4 == me {
		goto a8
	}
	mf = m.G5
	if a4 != mf {
		goto c5
	}
a8:
	mg = m.G33
	hF = base.B2i32(a4 == mg)
	goto a4
c5:
	hA = 0
	hB = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	if hA <= hB {
		hF = hB
		goto a4
	}
	cr = hA
	cs = 681
	goto m
cK:
	hH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hH {
		C = a5
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hH + 1
	mm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	C = mm
c6:
	hI = 0
	mn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mo = Fn8192(m, C, mn, k)
	a = m.M
	if !(hI <= mo) {
		co = hI
		cp = 684
		goto o
	}
	by = 0
	mp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mq = Fn8192(m, C, mp, E)
	a = m.M
	if !(by <= mq) {
		co = by
		cp = 685
		goto o
	}
	mr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c9 = Fn8132(m, C, mr, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c9
	if c9 == 0 {
		co = by
		cp = 693
		goto o
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c9
	Fn7894(m, ms)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = Fn8132(m, mt, mu, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = P
	if P == 0 {
		co = by
		cp = 694
		goto o
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = Fn8132(m, mv, mw, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ah
	if ah == 0 {
		I = f
		J = P
		K = C
		L = 0
		Q = by
		N = h
		R = 695
		goto b
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = da
	hJ = 696
	mx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	my = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mz = m.G5
	mA = Fn8192(m, mx, my, mz)
	a = m.M
	if mA < da {
		I = f
		J = P
		K = C
		L = ah
		Q = da
		N = h
		R = hJ
		goto b
	}
	cd = 0
	mB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mD = m.G5
	mE = Fn8192(m, mB, mC, mD)
	a = m.M
	if mE < cd {
		I = f
		J = P
		K = C
		L = ah
		Q = cd
		N = h
		R = hJ
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if db == 0 {
		hK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = hK + 63614
		mF = m.G9
		mG = *(*int32)(unsafe.Add(a, uint32(mF)))
		mH = m.Env.PyErr_Format(m, mG, hK+59457, b+224)
		a = m.M
		ds = cd
		goto ag
	}
	mI = m.G5
	if db == mI {
		mJ = m.G1
		mK = m.G26
		mL = *(*int32)(unsafe.Add(a, uint32(mK)))
		m.Env.PyErr_SetString(m, mL, mJ+62618)
		a = m.M
		ds = cd
		goto ag
	}
	ce = 0
	mM = m.Env.PyDict_DelItem(m, db, P)
	a = m.M
	if mM < ce {
		ds = ce
		goto ag
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dc == 0 {
		hL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = hL + 63614
		mN = m.G9
		mO = *(*int32)(unsafe.Add(a, uint32(mN)))
		mP = m.Env.PyErr_Format(m, mO, hL+59457, b+240)
		a = m.M
		I = f
		J = P
		K = C
		L = ah
		Q = ce
		N = h
		R = 704
		goto b
	}
	mQ = m.G5
	if dc == mQ {
		mR = m.G1
		mS = m.G26
		mT = *(*int32)(unsafe.Add(a, uint32(mS)))
		m.Env.PyErr_SetString(m, mT, mR+62618)
		a = m.M
		ix = ce
		goto aZ
	}
	hM = 0
	mU = m.Env.PyDict_SetItem(m, dc, k, C)
	a = m.M
	if mU < hM {
		ix = hM
		goto aZ
	}
	hN = P
	hO = C
	hP = ah
	goto a3
cJ:
	mY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = Fn8132(m, a5, mY, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = X
	hR = 0
	if X == 0 {
		cr = hR
		cs = 708
		goto m
	}
	Fn7894(m, h)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if mZ != 0 {
		goto c7
	}
	hS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hS + 8281
	m0 = m.G9
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_Format(m, m1, hS+59457, b+128)
	a = m.M
c8:
	dd = 0
	I = f
	J = dd
	K = dd
	L = dd
	Q = hR
	N = X
	R = 709
	goto b
c9:
	hT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hT {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = hT + 1
da:
	hU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(hU))) = X
	de = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hV {
		df = hU
		hW = de
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = hV + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	df = m3
	hW = m4
db:
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hX {
		dg = df
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hX + 1
	m5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dg = m5
dc:
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = k
	hY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hY {
		hZ = dg
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hY + 1
	m6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hZ = m6
dd:
	*(*int32)(unsafe.Add(a, uint32(hZ)+12)) = E
	Fn7894(m, f)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cf
	bz = 710
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m8 = Fn8192(m, X, m7, H)
	a = m.M
	if m8 < cf {
		iv = cf
		goto a0
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if h0 != 0 {
		goto de
	}
	h1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h1 + 8281
	m9 = m.G9
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_Format(m, na, h1+59457, b+144)
	a = m.M
	aj = 0
	ak = cf
	al = bz
	goto e
c7:
	H = m.Env.PyList_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = H
	if H != 0 {
		goto c9
	}
	goto c8
de:
	cg = 0
	nc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nd = Fn8192(m, h0, nc, H)
	a = m.M
	if nd < cg {
		iv = cg
		goto a0
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dh == 0 {
		h2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = h2 + 63614
		ne = m.G9
		nf = *(*int32)(unsafe.Add(a, uint32(ne)))
		ng = m.Env.PyErr_Format(m, nf, h2+59457, b+160)
		a = m.M
		aj = 0
		ak = cg
		al = bz
		goto e
	}
	nh = m.G5
	if dh == nh {
		ni = m.G1
		nj = m.G26
		nk = *(*int32)(unsafe.Add(a, uint32(nj)))
		m.Env.PyErr_SetString(m, nk, ni+62618)
		a = m.M
		aj = 0
		ak = cg
		al = bz
		goto e
	}
	h3 = 0
	nl = m.Env.PyDict_SetItem(m, dh, k, H)
	a = m.M
	if nl < h3 {
		ie = h3
		ig = bz
		goto a9
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = h4
	ch = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ch != 0 {
		goto df
	}
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h5 + 45511
	nm = m.G9
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, h5+59457, b+176)
	a = m.M
	aj = 0
	ak = h4
	al = 714
	goto e
dg:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ih != 0 {
		goto dh
	}
	ii = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ii + 52601
	nt = m.G9
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_Format(m, nu, ii+59457, b+192)
	a = m.M
	aj = cm
	ak = ai
	al = dl
	goto e
a9:
	aj = ie
	ak = 0
	al = ig
	goto e
df:
	h6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < h6 {
		Y = ch
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = h6 + 1
	np = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = np
di:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = Y
	nq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	nr = m.G32
	if nq == nr {
		goto dj
	}
	ci = -2147483648
	cj = Y
	ck = 0
	cl = cA
an:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ck
	ai = Fn7923(m, cj, cl, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ai
	ns = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn7894(m, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ib
	dk = *(*int32)(unsafe.Add(a, uint32(b)+424))
	ic = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ic {
		goto ba
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = id
	if id != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ba:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cm
	dl = 714
	if ai != 0 {
		goto dg
	}
	ie = cm
	ig = dl
	goto a9
dj:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h7 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = h7 + 1
dk:
	h8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h8 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = h8 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = a7
	di = 1
	dj = b + 400
	h9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h9 {
		ci = di
		cj = a7
		ck = a6
		cl = dj
		goto an
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ia
	if ia != 0 {
		ci = di
		cj = a7
		ck = a6
		cl = dj
		goto an
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ci = di
	cj = a7
	ck = a6
	cl = dj
	goto an
dh:
	dm = Fn8193(m, ai, ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dm
	if dm == 0 {
		aj = cm
		ak = ai
		al = dl
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bb:
	nw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dm
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bA
	Fn7894(m, nw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bA
	dn = bA
	do = bA
	dp = bA
	dq = X
	dr = H
	goto a1
cH:
	it = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < it {
		goto bc
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iu
	if iu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bc:
	iG = dr
	iH = dn
	iI = do
	iJ = dp
	iK = dq
	goto aU
cG:
	Fn7894(m, dv)
	a = m.M
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dA
	Fn7894(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dA
	Fn7894(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dA
	Fn7926(m, ca, aR, aQ, aS)
	a = m.M
	iG = I
	iH = J
	iI = K
	iJ = L
	iK = N
	goto aU
cE:
	nF = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	dy = nF
	goto cF
}
func Fn11617(m *base.Module, l0 int32) int32 {
	a := m.M
	var cN, b, cO, aQ, cP, cQ, cR, aR, aS, O, P, aT, aU, aV, aW, aX int32
	var aY, ah, cS, cT, cU, cV, ai, aZ, aj, a0, cW, a1, ak, cX, al, cY int32
	var a2, am, a3, a4, an, a5, a6, H, a7, cZ, a8, c0, Q, ao, a9, c1 int32
	var ba, bb, bc, bd, c2, be, ap, c3, c4, c5, bf, c6, c7, aq, c8, c9 int32
	var da, db, h, ar, dc, dd, bg, de, df, R, as, at, au, av, u, S int32
	var bh, bi, bj, bk, bl, dg, dh, di, bm, bn, d, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, C, bo, du, dv, dw, bp, bq, T, dx, dy int32
	var dz, D, br, dA, dB, dC, bs, bt, dD, dE, i, dF, dG, bu, bv, bw int32
	var dH, aw, U, bx, n, dI, by, dJ, bz, dK, dL, v, bA, bB, bC, dM int32
	var dN, dO, bD, bE, dP, dQ, j, dR, dS, bF, bG, bH, dT, ax, V, bI int32
	var o, dU, bJ, dV, bK, dW, dX, w, bL, bM, bN, dY, dZ, d0, bO, bP int32
	var E, bQ, d1, d2, d3, bR, bS, W, X, bT, bU, p, q, bV, bW, bX int32
	var k, f, c, d4, d5, d6, d7, d8, I, J, d9, Y, bY, ea, Z, ay int32
	var K, az, aA, aB, eb, ec, ed, ee, ef, bZ, b0, aC, b1, eg, aa, b2 int32
	var r, aD, x, b3, l, b4, b5, aE, b6, b7, b8, b9, ca, cb, eh, ei int32
	var cc, cd, ce, F, e, G, ab, cf, cg, ch, ci, cj, ck, ej, y, ac int32
	var cl, cm, ek, s, cn, el, ad, aF, L, aG, aH, aI, em, co, cp, N int32
	var aJ, en, aK, cq, cr, cs, z, eo, ep, ct, aL, aM, eq, t, ae, aN int32
	var af, cu, cv, aO, A, cw, cx, cy, cz, cA, er, es, cB, et, cC, cD int32
	var g, eu, ev, cE, B, ew, cF, cG, cH, cI, cJ, ex, ag, ey, cK, cL int32
	var ez, eA, cM, aP int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS int64
	_, _, _ = cW, ei, ew
	cN = m.G0
	b = cN - 240
	m.G0 = b
	cO = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[85])))
	if aQ == 0 {
		goto F
	}
	if aQ != l0 {
		goto G
	}
	aP = 0
p:
	m.G0 = b + 240
	return aP
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR + 1
H:
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[85]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[86]))) = O
	P = 0
	if O == P {
		k = P
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aT + 1
I:
	aU = m.G1
	aV = m.Env.PyImport_AddModuleRef(m, aU+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[87]))) = aV
	if aV == 0 {
		k = P
		goto b
	}
	aW = m.G1
	aX = m.Env.PyImport_AddModuleRef(m, aW+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[88]))) = aX
	if aX == 0 {
		k = P
		goto b
	}
	aY = 0
	ah = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[85])))
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[87])))
	cU = m.Env.PyObject_SetAttrString(m, cS, ah+79331, cT)
	a = m.M
	if cU < aY {
		k = aY
		goto b
	}
	cV = m.G7
	ai = *(*int32)(unsafe.Add(a, uint32(cV)))
	if ai&-65536 == 51314688 {
		goto J
	}
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(b+aZ))) = int32(uint32(ai) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(ai)>>(uint(aZ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj + 65799
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 50919
	a0 = b + 32
	cW = m.Env.PyOS_snprintf(m, a0, int32(200), aj+70480, b)
	a = m.M
	a1 = 1
	ak = 0
	cX = m.Env.PyErr_WarnEx(m, ak, a0, a1)
	a = m.M
	if cX < ak {
		f = ak
		c = a1
		goto a
	}
J:
	al = 0
	cY = m.G1
	a2 = m.Env.PyTuple_New(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[89]))) = a2
	if a2 == al {
		k = al
		goto b
	}
	am = 0
	a3 = m.G1
	a4 = m.Env.PyBytes_FromStringAndSize(m, a3+99017, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[90]))) = a4
	if a4 == am {
		k = am
		goto b
	}
	an = 0
	a5 = m.G1
	a6 = m.Env.PyUnicode_FromStringAndSize(m, a5+99017, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[91]))) = a6
	if a6 == an {
		f = an
		c = 1
		goto a
	}
	H = 0
	a7 = 1
	cZ = m.G1
	a8 = m.Env.PyUnicode_DecodeUTF8(m, cZ+639808, a7, H)
	a = m.M
	if a8 == H {
		k = H
		goto b
	}
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[92]))) = a8
	Q = 28
	ao = a7
K:
	a9 = m.G1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a9+639584+Q+-24))))
	ba = c1 & 31
	bb = 0
	bc = m.Env.PyUnicode_DecodeUTF8(m, a9+639808+ao, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	if bc == bb {
		k = H
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bd == 0 {
		k = H
		goto b
	}
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c2+992612+Q))) = bd
	be = Q + 4
	if be != 240 {
		Q = be
		ao = ao + ba
		goto K
	}
	ap = 24
L:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+992612+ap)))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		goto M
	}
	bf = ap + 4
	if bf == 240 {
		goto N
	}
	ap = bf
	goto L
G:
	cP = m.G1
	cQ = m.G6
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+97285)
	a = m.M
	aP = -1
	goto p
d:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[85])))
	if eA != 0 {
		goto O
	}
	cM = -1
P:
	aP = cM
	goto p
a:
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[85])))
	if d5 == 0 {
		goto Q
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[86])))
	if f^1|base.B2i32(d7 == 0) != 0 {
		goto e
	}
	d8 = m.G1
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[93])))
	if J == 0 {
		goto g
	}
	d9 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[94])))
	if Y < 1 {
		goto q
	}
	bY = Y + -1
	ea = *(*int32)(unsafe.Add(a, uint32(J+bY<<3)+4))
	if ea < c {
		goto g
	}
	if Y == 1 {
		goto q
	}
	Z = 0
	ay = bY
R:
	K = int32(uint32(ay-Z)>>1) + Z
	az = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+4))
	if c < az {
		aA = Z
		aB = K
		goto S
	}
	if c <= az {
		aC = K
		goto T
	}
	aA = K + 1
	aB = ay
S:
	if aA < aB {
		Z = aA
		ay = aB
		goto R
	}
	bZ = K
	b0 = az
U:
	aC = bZ + base.B2i32(b0 < c)
T:
	if Y <= aC {
		goto g
	}
	b1 = J + aC<<3
	eg = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if eg != c {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		g = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b2 + 1
	g = aa
c:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[86])))
	cE = 0
	B = m.Env.PyFrame_New(m, I, g, ev, cE)
	a = m.M
	if B == cE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = c
	ew = m.Env.PyTraceBack_Here(m, B)
	a = m.M
V:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if B == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto e
	}
	cJ = B
W:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
e:
	ex = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[85])))
	if ag == 0 {
		goto d
	}
	ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[85]))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
b:
	f = k
	c = 1
	goto a
N:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[95])))
	if c7 == 0 {
		goto X
	}
	aq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[85])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[96])))
	da = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[97])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if db < 0 {
		goto h
	}
X:
	h = 1
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		k = h
		goto b
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, ar, dc+65799)
	a = m.M
	if dd != 0 {
		goto Y
	}
	bg = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[85])))
	df = m.Env.PyDict_SetItemString(m, ar, bg+65799, de)
	a = m.M
	if df < 0 {
		goto h
	}
Y:
	R = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[98])))
	at = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	au = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[100])))
	av = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[101])))
	u = m.Env.PyList_New(m, int32(4))
	a = m.M
	if u != 0 {
		goto Z
	}
	f = h
	c = 16
	goto a
M:
	k = 0
	goto b
h:
	bX = 1
	f = bX
	c = bX
	goto a
Z:
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(S))) = av
	bh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bh {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bh + 1
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bi {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bi + 1
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bj + 1
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bk {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bk + 1
ad:
	bl = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[86])))
	dh = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[102])))
	di = m.Env.PyDict_SetItem(m, dg, dh, u)
	a = m.M
	if 0 <= di {
		goto ae
	}
	p = 16
	q = u
f:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		f = h
		c = p
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		f = h
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = h
	c = p
	goto a
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	d = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dj
	eB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = eE
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	eF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	eH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	eL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eL
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	eM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = eM
	C = Fn11618(m, b+32, 35)
	a = m.M
	if C == 0 {
		f = h
		c = 18
		goto a
	}
	bo = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[86])))
	dv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[99])))
	dw = m.Env.PyDict_SetItem(m, du, dv, C)
	a = m.M
	if !(0 <= dw) {
		p = 18
		q = C
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	T = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy
	eN = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	dz = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	D = Fn11618(m, b+32, 5)
	a = m.M
	if D == 0 {
		f = h
		c = 56
		goto a
	}
	br = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[86])))
	dB = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[98])))
	dC = m.Env.PyDict_SetItem(m, dA, dB, D)
	a = m.M
	if !(0 <= dC) {
		p = 56
		q = D
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[99])))
	i = Fn11619(m, dE)
	a = m.M
	if i == 0 {
		f = h
		c = 64
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G19
	if dF != dG {
		goto af
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if bu <= 1073741823 {
		goto ag
	}
	n = i
i:
	dI = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[130])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bz == 0 {
		goto ah
	}
	dK = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, n, by)
	a = m.M
	v = dK
ai:
	if v != 0 {
		goto aj
	}
	W = 64
	X = n
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		f = h
		c = W
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		f = h
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	f = h
	c = W
	goto a
v:
	if 1073741823 < aw {
		n = U
		goto i
	}
	bx = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		n = U
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = U
	goto i
af:
	bw = m.Env.PyFrozenSet_New(m, i)
	a = m.M
	if bw != 0 {
		goto al
	}
	p = 64
	q = i
	goto f
ag:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	aw = bv
	U = i
	goto v
al:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = dH
	U = bw
	goto v
ah:
	dL = m.Env.PyObject_GetAttr(m, n, by)
	a = m.M
	v = dL
	goto ai
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[86])))
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[101])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, v)
	a = m.M
	if !(0 <= dO) {
		p = 64
		q = v
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[98])))
	j = Fn11619(m, dQ)
	a = m.M
	if j == 0 {
		f = h
		c = 65
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dS = m.G19
	if dR != dS {
		goto am
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if bF <= 1073741823 {
		goto an
	}
	o = j
j:
	dU = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[130])))
	dV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bK == 0 {
		goto ao
	}
	dW = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, o, bJ)
	a = m.M
	w = dW
ap:
	if w != 0 {
		goto aq
	}
	W = 65
	X = o
	goto ak
y:
	if 1073741823 < ax {
		o = V
		goto j
	}
	bI = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		o = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = V
	goto j
am:
	bH = m.Env.PyFrozenSet_New(m, j)
	a = m.M
	if bH != 0 {
		goto ar
	}
	p = 65
	q = j
	goto f
an:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	ax = bG
	V = j
	goto y
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = dT
	V = bH
	goto y
ao:
	dX = m.Env.PyObject_GetAttr(m, o, bJ)
	a = m.M
	w = dX
	goto ap
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	bN = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[86])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[100])))
	d0 = m.Env.PyDict_SetItem(m, dY, dZ, w)
	a = m.M
	if !(0 <= d0) {
		p = 65
		q = w
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		goto h
	}
	bQ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[86])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[131])))
	d3 = m.Env.PyDict_SetItem(m, d1, d2, E)
	a = m.M
	if !(0 <= d3) {
		p = 1
		q = E
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
g:
	r = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = aD
	if r == aD {
		goto as
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b3 + 1
at:
	l = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if l == 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b4 + 1
B:
	b5 = m.G1
	aE = m.Env.PyCode_NewEmpty(m, b5+3065, b5+65794, c)
	a = m.M
	if aE != 0 {
		goto au
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto C
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto D
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if l == 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb == 0 {
		cJ = l
		goto W
	}
	goto e
q:
	ef = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bZ = 0
	b0 = ef
	goto U
Q:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto d
	}
	ec = m.G1
	ed = m.G3
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+65794)
	a = m.M
	goto d
k:
	ab = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = r
	if ab == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	ej = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[93])))
	if y != 0 {
		goto av
	}
	ac = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ac == 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ac))) = e
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[93]))) = ac
	*(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[94]))) = 274877906945
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
	g = e
	goto c
as:
	cc = 0
	cd = m.G1
	ce = m.Env.PyCode_NewEmpty(m, cd+3065, cd+65794, c)
	a = m.M
	if ce == cc {
		goto e
	}
	F = cc
	e = ce
	G = aD
	goto k
au:
	eh = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if eh == l {
		F = l
		e = aE
		G = x
		goto k
	}
	ei = m.Env.PyException_SetTraceback(m, r, l)
	a = m.M
	F = l
	e = aE
	G = x
	goto k
av:
	ek = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[94])))
	if s < 1 {
		goto E
	}
	cn = s + -1
	el = *(*int32)(unsafe.Add(a, uint32(y+cn<<3)+4))
	if el < c {
		z = s
		goto o
	}
	if s == 1 {
		goto E
	}
	ad = 0
	aF = cn
aw:
	L = int32(uint32(aF-ad)>>1) + ad
	aG = *(*int32)(unsafe.Add(a, uint32(y+L<<3)+4))
	if c < aG {
		aH = ad
		aI = L
		goto ax
	}
	if c <= aG {
		N = L
		goto ay
	}
	aH = L + 1
	aI = aF
ax:
	if aH < aI {
		ad = aH
		aF = aI
		goto aw
	}
	co = L
	cp = aG
az:
	N = co + base.B2i32(cp < c)
ay:
	if s <= N {
		z = N
		goto o
	}
	aJ = y + N<<3
	en = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if en != c {
		z = N
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cr {
		g = e
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cs
	if cs != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	g = e
	goto c
o:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[132])))
	if s != ep {
		t = s
		ae = y
		goto aB
	}
	ct = s + 64
	aL = m.Env.PyMem_Realloc(m, y, ct<<3)
	a = m.M
	if aL == 0 {
		g = e
		goto c
	}
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[132]))) = ct
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[93]))) = aL
	eq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[94])))
	t = eq
	ae = aL
aB:
	if t <= z {
		cB = t
		goto aC
	}
	aN = (t - z) & 3
	if aN == 0 {
		aO = t
		goto aD
	}
	af = t<<3 + ae + -8
	cu = aN
aE:
	eO = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(af+8))) = eO
	cv = cu + -1
	if cv != 0 {
		af = af + -8
		cu = cv
		goto aE
	}
	aO = t - aN
aD:
	if 4294967292 < uint32(z-t) {
		goto aF
	}
	A = aO<<3 + ae + -32
	cw = aO
aG:
	cx = A + 24
	eP = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(A+32))) = eP
	cy = A + 16
	eQ = *(*int64)(unsafe.Add(a, uint32(cy)))
	cz = A + 8
	eR = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(cy))) = eR
	*(*int64)(unsafe.Add(a, uint32(cx))) = eQ
	eS = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(cz))) = eS
	cA = cw + -4
	if z < cA {
		A = A + -32
		cw = cA
		goto aG
	}
aF:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[94])))
	cB = es
aC:
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[94]))) = cB + 1
	cC = ae + z<<3
	*(*int32)(unsafe.Add(a, uint32(cC))) = e
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = c
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cD + 1
	g = e
	goto c
E:
	em = *(*int32)(unsafe.Add(a, uint32(y)+4))
	co = 0
	cp = em
	goto az
O:
	cM = 0
	goto P
}
